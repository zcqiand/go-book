// loadprof2 — ch029 P95/P99 基线压测器（Go 自写，ab/hey 不在盘上；ch028 loadprof 的延迟采样改造版）。
// 用途: 固定并发 -c 压 -url 到 -d 时长，逐请求延迟采样，排序取分位（nearest-rank），输出一行 JSON
//       （qps/avg_ms/p50_ms/p95_ms/p99_ms/total/errors/status 分布）。
// 输入: 命令行参数；目标须已起好。-method POST 时 -body 为模板，{N} 替换为请求序号（写入型端点数据隔离）。
// Output: stdout JSON 一行；无文件产物（raw 由外层脚本落盘）。
// 是否确定性: 否（性能测量）；同参可复跑（分位口径确定性：同批样本同结果）。
// 复用提示: xr-know-029 ch029 备料 B 臂；换端点改 -url/-method/-body/-token。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// percentile nearest-rank 法: 升序排序后取第 ceil(p*n) 个（下标 ceil(p*n)-1，最小 0）。
// 实算，禁估算：所有样本参与排序。
func percentile(sorted []int64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	// ceil(p*n) 手算避免 math.Ceil 浮点边界歧义
	rank := int(p * float64(n))
	if float64(rank) < p*float64(n) {
		rank++
	}
	if rank < 1 {
		rank = 1
	}
	if rank > n {
		rank = n
	}
	return float64(sorted[rank-1]) / 1e6
}

func main() {
	url := flag.String("url", "", "目标 URL")
	conc := flag.Int("c", 10, "并发连接数")
	dur := flag.Duration("d", 5*time.Second, "压测时长")
	method := flag.String("method", "GET", "HTTP 方法")
	body := flag.String("body", "", "请求体模板（{N}=请求序号；仅非 GET）")
	n0 := flag.Int64("n0", 0, "请求序号基址（{N} 从 n0 起数；多轮写入型压测用互斥区间做数据隔离）")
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
	var seq atomic.Int64
	seq.Store(*n0)
	// 每_worker 本地延迟切片（ns），收尾合并——避免热路径共享锁扭曲延迟
	lats := make([][]int64, *conc)
	statusCnt := struct {
		mu sync.Mutex
		m  map[string]int64
	}{m: map[string]int64{}}

	deadline := time.Now().Add(*dur)
	var wg sync.WaitGroup
	for w := 0; w < *conc; w++ {
		wg.Add(1)
		go func(wid int) {
			defer wg.Done()
			local := make([]int64, 0, 4096)
			for time.Now().Before(deadline) {
				var req *http.Request
				var err error
				if *method == http.MethodGet {
					req, err = http.NewRequest(http.MethodGet, *url, nil)
				} else {
					n := seq.Add(1)
					b := strings.ReplaceAll(*body, "{N}", fmt.Sprintf("%d", n))
					req, err = http.NewRequest(*method, *url, strings.NewReader(b))
					if err == nil {
						req.Header.Set("Content-Type", "application/json")
					}
				}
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
				local = append(local, int64(lat))
				total.Add(1)
				key := fmt.Sprintf("%d", resp.StatusCode)
				statusCnt.mu.Lock()
				statusCnt.m[key]++
				statusCnt.mu.Unlock()
			}
			lats[wid] = local
		}(w)
	}
	wg.Wait()

	// 合并全样本 → 升序排序 → 分位实算
	all := make([]int64, 0)
	for _, s := range lats {
		all = append(all, s...)
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	t := total.Load()
	n := len(all)
	var avgMs float64
	if n > 0 {
		var sum int64
		for _, v := range all {
			sum += v
		}
		avgMs = float64(sum) / float64(n) / 1e6
	}
	out := map[string]any{
		"url":       *url,
		"method":    *method,
		"c":         *conc,
		"d_s":       (*dur).Seconds(),
		"total":     t,
		"errors":    errs.Load(),
		"samples":   n,
		"qps":       float64(t) / (*dur).Seconds(),
		"avg_ms":    avgMs,
		"p50_ms":    percentile(all, 0.50),
		"p95_ms":    percentile(all, 0.95),
		"p99_ms":    percentile(all, 0.99),
		"status":    statusCnt.m,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
}
