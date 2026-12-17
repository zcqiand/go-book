// ch033 延迟探针：N 并发连接 × K 条广播，逐帧端到端延迟实录。
//
// 演进里程碑·非冻结 tag 存量·写作期引入（2026-12-18，ch033 B1 臂）。
//
// 计时口径（正文引用须原样交代）：
//   发送时刻 = 服务端 hub.Broadcast() 调用前取样 time.Now()（消息已构造、
//              含 channel 入队 → hub 扇出 → 各 writePump 写帧 → 本机回环网络 →
//              客户端 readPump 解帧全过程）；
//   收到时刻 = 客户端 goroutine 读到帧并解出 seq 后取样 time.Now()。
//   服务端与全部客户端同进程同机，同一 wall clock，无跨机时钟问题。
//
// 用法: go run ./cmd/latprobe -n 10 -k 100 -out out.json
// 输出 JSON: 统计（min/p50/p90/p95/max/sum/count，单位 ms，由 ns 原值导出）+
//            raw 数组 = 全部逐帧延迟原值（纳秒 int64，未排序，接收顺序）。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"

	"x029-ch033-verify/wsx"

	"github.com/gorilla/websocket"
)

type probeResult struct {
	N       int       `json:"n"`
	K       int       `json:"k"`
	Samples int       `json:"samples"`
	CountMs float64   `json:"min_ms"`
	P50Ms   float64   `json:"p50_ms"`
	P90Ms   float64   `json:"p90_ms"`
	P95Ms   float64   `json:"p95_ms"`
	MaxMs   float64   `json:"max_ms"`
	SumNs   int64     `json:"sum_ns"`
	RawNs   []int64   `json:"raw_ns"`
	Errors  []string  `json:"errors,omitempty"`
	Started time.Time `json:"started_at"`
	Ended   time.Time `json:"ended_at"`
}

func main() {
	n := flag.Int("n", 10, "concurrent connections")
	k := flag.Int("k", 100, "broadcast messages")
	gapMs := flag.Int("gap-ms", 5, "send interval between broadcasts (ms)")
	out := flag.String("out", "", "output json path (default stdout)")
	flag.Parse()

	res := runProbe(*n, *k, time.Duration(*gapMs)*time.Millisecond)
	var b []byte
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal:", err)
		os.Exit(1)
	}
	if *out == "" {
		os.Stdout.Write(b)
		fmt.Println()
	} else {
		if err := os.WriteFile(*out, b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "written %s: samples=%d min=%.3fms p50=%.3fms p95=%.3fms max=%.3fms\n",
			*out, res.Samples, res.CountMs, res.P50Ms, res.P95Ms, res.MaxMs)
	}
}

func runProbe(n, k int, gap time.Duration) probeResult {
	res := probeResult{N: n, K: k, Started: time.Now()}

	hub := wsx.NewHub(wsx.DefaultConfig())
	go hub.Run()
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", hub.ServeWS)
	srv := &http.Server{Handler: mux}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("listen: %v", err))
		return res
	}
	go srv.Serve(listener)
	defer func() { srv.Close(); hub.Close() }()
	url := "ws://" + listener.Addr().String() + "/ws"

	// N 个客户端各自收集 (seq → 收到时刻)。
	recv := make([]map[int]int64, n)
	for i := range recv {
		recv[i] = make(map[int]int64, k)
	}
	var counts []syncCounter = make([]syncCounter, n)
	conns := make([]*websocket.Conn, n)
	for i := 0; i < n; i++ {
		conn, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("dial client %d: %v", i, err))
			return res
		}
		conns[i] = conn
		i := i
		go func() {
			for {
				conn.SetReadDeadline(time.Now().Add(30 * time.Second))
				_, msg, err := conn.ReadMessage()
				if err != nil {
					return
				}
				var m struct {
					Seq int   `json:"seq"`
					Ts  int64 `json:"ts"`
				}
				if jsonErr := json.Unmarshal(msg, &m); jsonErr != nil {
					return
				}
				recv[i][m.Seq] = time.Now().UnixNano()
				counts[i].Add()
			}
		}()
	}
	// 等全部注册完成。
	deadline := time.Now().Add(10 * time.Second)
	for hub.Count() < n && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if hub.Count() != n {
		res.Errors = append(res.Errors, fmt.Sprintf("only %d/%d registered", hub.Count(), n))
		return res
	}

	// 发送侧：先记 ts 再广播，条间 gap 模拟业务节奏（审核推送非全速突发；
	// 全速突发的丢帧形态见首跑实测，正文如实记）。
	ts := make([]int64, k)
	for i := 0; i < k; i++ {
		ts[i] = time.Now().UnixNano()
		payload, _ := json.Marshal(map[string]any{"seq": i, "ts": ts[i]})
		hub.Broadcast(payload)
		time.Sleep(gap)
	}

	// 等全部客户端收满 k 条。
	deadline = time.Now().Add(30 * time.Second)
	total := 0
	for time.Now().Before(deadline) {
		total = 0
		for i := range counts {
			total += counts[i].Load()
		}
		if total >= n*k {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	res.Samples = total
	res.Ended = time.Now()

	// 配对：latency = recv[i][seq] - ts[seq]（仅收到的帧计入）。
	for i := 0; i < n; i++ {
		for seq, tRecv := range recv[i] {
			if seq >= 0 && seq < k {
				res.RawNs = append(res.RawNs, tRecv-ts[seq])
				res.SumNs += tRecv - ts[seq]
			}
		}
	}
	sort.Slice(res.RawNs, func(a, b int) bool { return res.RawNs[a] < res.RawNs[b] })
	sorted := res.RawNs
	count := len(sorted)
	if count > 0 {
		res.CountMs = nsToMs(sorted[0])
		res.P50Ms = nsToMs(sorted[pctIndex(count, 0.50)])
		res.P90Ms = nsToMs(sorted[pctIndex(count, 0.90)])
		res.P95Ms = nsToMs(sorted[pctIndex(count, 0.95)])
		res.MaxMs = nsToMs(sorted[count-1])
	}
	return res
}

// pctIndex 百分位取序：p = sorted[ceil(q*count)-1]（保守向上取，无插值）。
func pctIndex(count int, q float64) int {
	idx := int(math.Ceil(q * float64(count)))
	if idx < 1 {
		idx = 1
	}
	if idx > count {
		idx = count
	}
	return idx - 1
}

func nsToMs(v int64) float64 { return float64(v) / 1e6 }

type syncCounter struct {
	mu sync.Mutex
	v  int
}

func (c *syncCounter) Add()      { c.mu.Lock(); c.v++; c.mu.Unlock() }
func (c *syncCounter) Load() int { c.mu.Lock(); defer c.mu.Unlock(); return c.v }
