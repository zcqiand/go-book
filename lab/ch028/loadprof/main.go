// loadprof — ch028 GOMAXPROCS 压测定参实测用并发压测器（Go 自写，ab/hey 不在盘上）。
// 用途: 固定并发 -c 压 -url 到 -d 时长，输出一行 JSON（qps/avg_ms/total/errors/status 分布）。
// 输入: 命令行参数；目标须已起好。
// Output: stdout JSON 一行；无文件产物（raw 由外层脚本落盘）。
// 是否确定性: 否（性能测量）；同参可复跑。
// 复用提示: 仅 xr-know-029 ch028 备料 B 臂；换端点改 -url/-token。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	url := flag.String("url", "", "目标 URL")
	conc := flag.Int("c", 10, "并发连接数")
	dur := flag.Duration("d", 5*time.Second, "压测时长")
	token := flag.String("token", "", "Bearer token（可空）")
	flag.Parse()
	if *url == "" || *conc <= 0 {
		fmt.Fprintln(os.Stderr, "须给 -url 与 -c>0")
		os.Exit(2)
	}

	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConnsPerHost: *conc,
			MaxConnsPerHost:     0,
		},
		Timeout: 30 * time.Second,
	}

	var total, errs atomic.Int64
	var latSum atomic.Int64 // 纳秒累计
	statusCnt := struct {
		mu sync.Mutex
		m  map[string]int64
	}{m: map[string]int64{}}

	deadline := time.Now().Add(*dur)
	var wg sync.WaitGroup
	for i := 0; i < *conc; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for time.Now().Before(deadline) {
				req, err := http.NewRequest(http.MethodGet, *url, nil)
				if err != nil {
					errs.Add(1)
					continue
				}
				if *token != "" {
					req.Header.Set("Authorization", "Bearer "+*token)
				}
				t0 := time.Now()
				resp, err := client.Do(req)
				lat := time.Since(t0)
				if err != nil {
					errs.Add(1)
					continue
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				total.Add(1)
				latSum.Add(int64(lat))
				key := fmt.Sprintf("%d", resp.StatusCode)
				statusCnt.mu.Lock()
				statusCnt.m[key]++
				statusCnt.mu.Unlock()
			}
		}()
	}
	wg.Wait()

	elapsed := *dur
	t := total.Load()
	qps := float64(t) / elapsed.Seconds()
	avgMs := 0.0
	if t > 0 {
		avgMs = float64(latSum.Load()) / float64(t) / 1e6
	}
	out := map[string]any{
		"url":       *url,
		"c":         *conc,
		"d_s":       elapsed.Seconds(),
		"total":     t,
		"errors":    errs.Load(),
		"qps":       qps,
		"avg_ms":    avgMs,
		"status":    statusCnt.m,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
}
