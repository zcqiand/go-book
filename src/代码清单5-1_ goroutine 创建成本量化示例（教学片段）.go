// goroutine 创建成本量化：runtime.MemStats 差值法（教学片段，可直接 go run）
package main

import (
	"fmt"
	"runtime"
	"time"
)

// benchGoroutineCost 批量 spawn n 个阻塞 goroutine，量创建耗时与堆增量。
// 用批量差值法的原因：单个 goroutine 初始栈只有 KB 级，逐个测量的噪声远大于
// 本体，批量 spawn 后取总量再除以 n 才能压掉调度器和 GC 的随机抖动。
func benchGoroutineCost(n int) (create time.Duration, heapDeltaKB float64, peak int) {
	// release 不关闭，则每个 goroutine 都阻塞在 channel 接收上：
	// 测量窗口内它们不执行任何业务代码，读数只反映创建成本本身
	release := make(chan struct{})
	runtime.GC() // 测前清一次堆，避免上一轮垃圾拉高 HeapAlloc 基线
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	base := runtime.NumGoroutine()
	start := time.Now()
	for i := 0; i < n; i++ {
		go func() { <-release }()
	}
	create = time.Since(start)
	// peak 取 spawn 后立即读的 NumGoroutine 差值：goroutine 退出有滞后，
	// 一旦放行再读就分不清新创建的和已死未回收的
	peak = runtime.NumGoroutine() - base
	runtime.ReadMemStats(&after)
	heapDeltaKB = float64(after.HeapAlloc-before.HeapAlloc) / 1024.0
	close(release) // 放行全部阻塞 goroutine，让它们走完接收分支后退出
	runtime.GC()   // 回收本轮 goroutine 残留，避免污染下一档测量
	return
}

func main() {
	// 1000 与 10000 两档对照：档距拉开 10 倍后若每档摊薄值接近，说明成本近似线性
	for _, n := range []int{1000, 10000} {
		create, heapKB, peak := benchGoroutineCost(n)
		fmt.Printf("spawn=%d create_ms=%.3f heap_delta_kb=%.1f peak_extra_goroutines=%d\n",
			n, float64(create.Microseconds())/1000.0, heapKB, peak)
	}
}