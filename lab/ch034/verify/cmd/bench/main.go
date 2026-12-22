// ch034 段二实测面四 · 吞吐实测（发布+消费端到端 msgs/s，N>=1000）+ 端到端延迟 p50/p95。
// 口径（显著标出）: 本机回环 · 进程内嵌入 broker · 教学片段工程; 发布侧=逐条同步发布且每条等待 pub-ack
// （可靠发布全路径，非 fire-and-forget）; 延迟=发送时刻（Task.SendUnixNano）→ 消费端 handler 入口时刻，
// 覆盖 发布pub-ack往返+JetStream持久化+投递+消费 全链; 百分位 pXX=sorted[ceil(q*count)-1] 无插值（ch033 口径）。
// 本机单进程教学量级读数，跨机/公网/独立部署形态不可外推。
// 输入: -n 条数(默认 2000) / -store / -out 延迟全值 JSON 输出路径。
// Output: stdout 一行 BENCH_DONE JSON + -out 文件（stats+raw 全值）。
// 是否确定性: 否（吞吐读数随机器状态波动; 结构确定）。
// 复用提示: 面四专用; Percentile 来自 taskq。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"x029-ch034-verify/taskq"
)

func must(err error) {
	if err != nil {
		fmt.Printf("FATAL err=%v\n", err)
		os.Exit(1)
	}
}

func main() {
	n := flag.Int("n", 2000, "message count")
	store := flag.String("store", "", "JetStream file store dir (必填)")
	out := flag.String("out", "", "latency raw JSON output path")
	flag.Parse()
	if *store == "" {
		fmt.Println("FATAL err=-store required")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	srv, nc, err := taskq.StartEmbedded(*store)
	must(err)
	defer func() {
		nc.Close()
		srv.Shutdown()
	}()
	js, err := jetstream.New(nc)
	must(err)
	if _, err := taskq.EnsureTaskStream(ctx, js); err != nil {
		must(err)
	}
	cons, err := taskq.EnsureConsumer(ctx, js, "bench-worker", taskq.TaskSubjectPfx+">", 0, 0)
	must(err)

	var mu sync.Mutex
	latencies := []int64{}
	done := make(chan struct{})
	count := 0
	handler := func(msg jetstream.Msg) {
		tk, err := taskq.DecodeTask(msg.Data())
		if err != nil {
			fmt.Printf("FATAL err=decode: %v\n", err)
			os.Exit(1)
		}
		lat := time.Now().UnixNano() - tk.SendUnixNano
		mu.Lock()
		latencies = append(latencies, lat)
		count++
		if count >= *n {
			select {
			case <-done:
			default:
				close(done)
			}
		}
		mu.Unlock()
		if err := msg.Ack(); err != nil {
			fmt.Printf("FATAL err=ack: %v\n", err)
			os.Exit(1)
		}
	}
	cc, err := cons.Consume(handler)
	must(err)
	defer cc.Stop()

	pubStart := time.Now()
	for i := 1; i <= *n; i++ {
		tk := taskq.Task{
			ID:           fmt.Sprintf("issue-B%05d", i),
			Kind:         taskq.KindIssue,
			SendUnixNano: time.Now().UnixNano(),
		}
		if _, err := js.Publish(ctx, taskq.SubjectFor(tk.Kind), taskq.EncodeTask(tk)); err != nil {
			fmt.Printf("FATAL err=publish i=%d: %v\n", i, err)
			os.Exit(1)
		}
	}
	pubElapsed := time.Since(pubStart)

	select {
	case <-done:
	case <-time.After(60 * time.Second):
		mu.Lock()
		fmt.Printf("FATAL err=consume timeout consumed=%d/%d\n", count, *n)
		mu.Unlock()
		os.Exit(1)
	}
	e2eElapsed := time.Since(pubStart)

	mu.Lock()
	raw := append([]int64(nil), latencies...)
	mu.Unlock()
	sorted := taskq.SortedCopy(raw)
	e2eSec := e2eElapsed.Seconds()
	stats := map[string]interface{}{
		"n":                   *n,
		"published_acked":     *n,
		"consumed_acked":      len(raw),
		"publish_elapsed_ms":  float64(pubElapsed.Microseconds()) / 1000.0,
		"e2e_elapsed_ms":      float64(e2eElapsed.Microseconds()) / 1000.0,
		"throughput_msgs_sec": float64(*n) / e2eSec,
		"latency_p50_ms":      float64(taskq.Percentile(sorted, 0.50)) / 1e6,
		"latency_p90_ms":      float64(taskq.Percentile(sorted, 0.90)) / 1e6,
		"latency_p95_ms":      float64(taskq.Percentile(sorted, 0.95)) / 1e6,
		"latency_max_ms":      float64(sorted[len(sorted)-1]) / 1e6,
	}
	b, _ := json.Marshal(stats)
	fmt.Printf("BENCH_DONE %s\n", string(b))

	if *out != "" {
		full := map[string]interface{}{"stats": stats, "latency_ms_raw": raw}
		fb, _ := json.Marshal(full)
		if err := os.WriteFile(*out, fb, 0644); err != nil {
			fmt.Printf("FATAL err=write out: %v\n", err)
			os.Exit(1)
		}
	}
}
