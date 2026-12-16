// exp4 批处理三件套画像 + exp5 context 超时取消；供 main.go 与 -race 测试共用。
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

// sink 防 CPU 忙循环被编译器优化消除；atomic 读写（多 worker 并发写，-race 判例）。
var sink int64

// cpuBusy：轻量 CPU 任务，忙转 dur（口径 2ms），非 sleep。
func cpuBusy(dur time.Duration) {
	deadline := time.Now().Add(dur)
	var acc int64
	for time.Now().Before(deadline) {
		for i := 0; i < 2000; i++ {
			acc += int64(i) * 3
		}
	}
	atomic.StoreInt64(&sink, acc)
}

// cpuBusyCtx：可被 ctx 打断的轻量 CPU 任务；0.5ms 切片轮询 ctx，超时返回 ctx.Err()。
// 累加走局部变量、退出时一次写回 sink（-race 判例：共享 sink 多 worker 无锁写即真 race）。
func cpuBusyCtx(ctx context.Context, dur time.Duration) error {
	deadline := time.Now().Add(dur)
	var acc int64
	defer func() { atomic.AddInt64(&sink, acc) }()
	for time.Now().Before(deadline) {
		sliceEnd := time.Now().Add(500 * time.Microsecond)
		for time.Now().Before(sliceEnd) {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			acc += 7
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}
	return nil
}

// runUnbounded：①无界 goroutine 直发（每任务一个 goroutine，100 并发）。
func runUnbounded(n int, taskDur time.Duration) (int, time.Duration) {
	start := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	completed := 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cpuBusy(taskDur)
			mu.Lock()
			completed++
			mu.Unlock()
		}()
	}
	wg.Wait()
	return completed, time.Since(start)
}

// runPool：②固定 worker 池（channel 派发 + W worker 顺序消费）。
func runPool(n, workers int, taskDur time.Duration) (int, time.Duration) {
	start := time.Now()
	jobs := make(chan int)
	var mu sync.Mutex
	completed := 0
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				cpuBusy(taskDur)
				mu.Lock()
				completed++
				mu.Unlock()
			}
		}()
	}
	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return completed, time.Since(start)
}

// runErrgroup：③errgroup+SetLimit(W)，g.Go 派发，限流语义与池不同（无 channel 中转）。
func runErrgroup(n, limit int, taskDur time.Duration) (int, time.Duration) {
	start := time.Now()
	g := &errgroup.Group{}
	g.SetLimit(limit)
	var mu sync.Mutex
	completed := 0
	for i := 0; i < n; i++ {
		g.Go(func() error {
			cpuBusy(taskDur)
			mu.Lock()
			completed++
			mu.Unlock()
			return nil
		})
	}
	must(g.Wait())
	return completed, time.Since(start)
}

// exp4：三件套同负载画像，逐轮 jsonl（unbounded + pool W=4/8/16 + errgroup W=4/8/16）。
func exp4(rawDir string, rounds int) {
	path := filepath.Join(rawDir, "exp4-batch-profile.jsonl")
	const n = 100
	const taskDur = 2 * time.Millisecond
	type mode struct {
		name    string
		run     func(n, w int, d time.Duration) (int, time.Duration)
		workers int
	}
	modes := []mode{
		{"unbounded_goroutine", func(n, w int, d time.Duration) (int, time.Duration) { return runUnbounded(n, d) }, 0},
		{"worker_pool", runPool, 4},
		{"worker_pool", runPool, 8},
		{"worker_pool", runPool, 16},
		{"errgroup_setlimit", runErrgroup, 4},
		{"errgroup_setlimit", runErrgroup, 8},
		{"errgroup_setlimit", runErrgroup, 16},
	}
	for _, m := range modes {
		for r := 1; r <= rounds; r++ {
			completed, dur := m.run(n, m.workers, taskDur)
			ok := completed == n
			appendJSONL(path, map[string]any{
				"exp": "exp4_batch_profile", "mode": m.name, "workers": m.workers,
				"round": r, "tasks": n, "completed": completed,
				"duration_ms": float64(dur.Microseconds()) / 1000.0,
				"assert_pass": ok,
			})
			if !ok {
				panic(fmt.Sprintf("exp4 %s w=%d round %d: completed=%d != %d", m.name, m.workers, r, completed, n))
			}
		}
	}
}

// runCtxTimeout：exp5 核心。批量任务挂 context.WithTimeout，超时后 worker 收 ctx.Done 返回。
// 返回：completed（完整跑完的任务数）/canceled（已开始但被 ctx 打断的任务数）/
// workersOnCtxDone（在 ctx.Done 分支返回的 worker 数，含一次出槽未取任务形态）/elapsed。
// rawDir 为空则只跑不落盘（-race 测试口径）。
func runCtxTimeout(rawDir string, n, workers int, taskDur, budget time.Duration) (completed, canceled, workersOnCtxDone int, elapsed time.Duration, ctxErr error) {
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	jobs := make(chan int)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					mu.Lock()
					workersOnCtxDone++
					mu.Unlock()
					return
				case <-jobs:
					if err := cpuBusyCtx(ctx, taskDur); err == nil {
						mu.Lock()
						completed++
						mu.Unlock()
					} else {
						mu.Lock()
						canceled++
						workersOnCtxDone++
						mu.Unlock()
						return
					}
				}
			}
		}()
	}
	start := time.Now()
	sent := 0
	for i := 0; i < n; i++ {
		select {
		case jobs <- i:
			sent++
		case <-ctx.Done():
			// 丢弃未派发任务（批量任务超时的典型取消形态）
		}
	}
	close(jobs)
	wg.Wait()
	elapsed = time.Since(start)
	unstarted := n - sent
	ctxErr = ctx.Err()
	ok := ctxErr == context.DeadlineExceeded && completed+canceled+unstarted == n
	rec := map[string]any{
		"exp": "exp5_ctx_timeout", "tasks": n, "workers": workers,
		"task_dur_ms": float64(taskDur.Microseconds()) / 1000.0,
		"budget_ms":   float64(budget.Microseconds()) / 1000.0,
		"completed": completed, "canceled_started": canceled, "unstarted": unstarted,
		"workers_on_ctx_done": workersOnCtxDone,
		"elapsed_ms":          float64(elapsed.Microseconds()) / 1000.0,
		"ctx_err":             fmt.Sprint(ctxErr),
		"assert_pass":         ok,
	}
	if rawDir != "" {
		b, err := json.Marshal(rec)
		must(err)
		f, ferr := os.OpenFile(filepath.Join(rawDir, "exp5-ctx-timeout.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		must(ferr)
		defer f.Close()
		_, ferr = f.Write(append(b, '\n'))
		must(ferr)
	}
	if !ok {
		panic(fmt.Sprintf("exp5 断言失败: ctxErr=%v completed=%d canceled=%d unstarted=%d",
			ctxErr, completed, canceled, unstarted))
	}
	return completed, canceled, workersOnCtxDone, elapsed, ctxErr
}

// exp5run：跑 rounds 轮 exp5。
func exp5run(rawDir string, rounds int) {
	for r := 1; r <= rounds; r++ {
		runCtxTimeout(rawDir, 100, 8, 5*time.Millisecond, 20*time.Millisecond)
	}
}
