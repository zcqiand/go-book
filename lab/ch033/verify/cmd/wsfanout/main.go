// ch033 wsfanout —— 演进态服务 /api/ws 并发连接扇出探针（ch033 B1 臂段二·可选加项）。
//
// 演进里程碑·非冻结 tag 存量·写作期引入（2026-12-21，ch033 B1 臂段二）。
// 用法: go run ./cmd/wsfanout -url ws://127.0.0.1:5211/api/ws -token <JWT> -n 500 -wait 5 -out summary.json
// 流程: 并发拨号 N 条（Bearer 握手）→ 输出 CONNECTED_OK → 阻塞读 wait 秒（期间外部用 act 触发一次推送）
//       → 统计收到 type=receipt.flow 帧的连接数与帧数。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type summary struct {
	N               int      `json:"n"`
	Connected       int      `json:"connected"`
	Failed          int      `json:"failed"`
	HandshakeMS     int64    `json:"handshake_elapsed_ms"`
	WaitSec         int      `json:"wait_sec"`
	FramesTotal     int64    `json:"frames_total"`
	ConnsWithFrames int      `json:"conns_with_frames"`
	PerConnMin      int      `json:"per_conn_min_nonzero"`
	PerConnMax      int      `json:"per_conn_max"`
	ErrorsSample    []string `json:"errors_sample,omitempty"`
	StartedAt       string   `json:"started_at"`
	EndedAt         string   `json:"ended_at"`
}

func main() {
	url := flag.String("url", "", "ws url")
	token := flag.String("token", "", "bearer jwt")
	n := flag.Int("n", 500, "concurrent connections")
	waitSec := flag.Int("wait", 5, "read window seconds after connect (trigger push externally)")
	out := flag.String("out", "", "summary json path")
	flag.Parse()

	started := time.Now()
	conns := make([]*websocket.Conn, *n)
	var connected int64
	var failed int64
	var mu sync.Mutex
	var errs []string

	var wg sync.WaitGroup
	sem := make(chan struct{}, 100)
	for i := 0; i < *n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			hdr := http.Header{}
			hdr.Set("Authorization", "Bearer "+*token)
			d := websocket.Dialer{HandshakeTimeout: 15 * time.Second}
			c, _, err := d.Dial(*url, hdr)
			if err != nil {
				atomic.AddInt64(&failed, 1)
				mu.Lock()
				if len(errs) < 5 {
					errs = append(errs, err.Error())
				}
				mu.Unlock()
				return
			}
			conns[i] = c
			atomic.AddInt64(&connected, 1)
		}(i)
	}
	wg.Wait()
	hs := time.Since(started).Milliseconds()
	fmt.Printf("CONNECTED_OK connected=%d failed=%d elapsed_ms=%d\n", connected, failed, hs)

	deadline := time.Now().Add(time.Duration(*waitSec) * time.Second)
	perConn := make([]int, *n)
	var framesTotal int64
	var wg2 sync.WaitGroup
	for i := 0; i < *n; i++ {
		if conns[i] == nil {
			continue
		}
		wg2.Add(1)
		go func(i int, c *websocket.Conn) {
			defer wg2.Done()
			_ = c.SetReadDeadline(deadline)
			for {
				_, msg, err := c.ReadMessage()
				if err != nil {
					return
				}
				var obj map[string]any
				if json.Unmarshal(msg, &obj) == nil && obj["type"] == "receipt.flow" {
					perConn[i]++
					atomic.AddInt64(&framesTotal, 1)
				}
			}
		}(i, conns[i])
	}
	wg2.Wait()
	for _, c := range conns {
		if c != nil {
			_ = c.Close()
		}
	}
	withFrames := 0
	minNZ, maxC := 0, 0
	for _, v := range perConn {
		if v > 0 {
			withFrames++
			if minNZ == 0 || v < minNZ {
				minNZ = v
			}
			if v > maxC {
				maxC = v
			}
		}
	}
	res := summary{
		N: *n, Connected: int(connected), Failed: int(failed), HandshakeMS: hs,
		WaitSec: *waitSec, FramesTotal: framesTotal, ConnsWithFrames: withFrames,
		PerConnMin: minNZ, PerConnMax: maxC, ErrorsSample: errs,
		StartedAt: started.Format(time.RFC3339Nano), EndedAt: time.Now().Format(time.RFC3339Nano),
	}
	b, _ := json.MarshalIndent(res, "", "  ")
	if *out != "" {
		_ = os.WriteFile(*out, b, 0o644)
	}
	fmt.Printf("FANOUT_RESULT %s\n", string(b))
}
