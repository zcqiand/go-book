// channel 派发与结果归约最小实作：求 1..total 的整数和（教学片段，可直接 go run）
package main

import (
	"fmt"
	"sync"
)

func main() {
	const total = 1000000 // 待求和区间 1..total
	const workers = 4     // 固定 worker 数：goroutine 数量只随并发档变化，不随任务量失控

	// 派发通道：缓冲量取 workers 同档即可，任务只有 workers 个区间，缓冲再大也无收益
	jobs := make(chan int, workers)
	// 回收通道：worker 把局部和交回主协程，缓冲设为 workers 可让 worker 归约前不互相阻塞
	results := make(chan int, workers)
	var wg sync.WaitGroup

	// 启动固定数量 worker：每个 worker 只写自己的局部变量 local，
	// 跨协程交接全部经过 channel，因此无共享变量写入，也就无需互斥锁
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for seg := range jobs { // jobs 关闭且取空后 range 自然退出，worker 随之收工
				local := 0
				lo := (seg-1)*total/workers + 1
				hi := seg * total / workers
				for i := lo; i <= hi; i++ {
					local += i
				}
				results <- local
			}
		}()
	}

	// 派发：把区间编号 1..workers 投进 jobs，区间边界按编号均分，保证不重不漏
	for seg := 1; seg <= workers; seg++ {
		jobs <- seg
	}
	close(jobs) // 派发完毕必须关闭：不关闭则 worker 的 range 永远等不到结束信号

	// 收尾协程：等全部 worker 退出后关闭 results，主协程的归约 range 才有终止条件
	// 这一步放在独立协程，是因为主协程此刻还要阻塞在归约上，腾不出手做 Wait
	go func() {
		wg.Wait()
		close(results)
	}()

	// 归约：主协程独占汇总变量 sum，worker 只交局部和，零共享写入即无锁归约
	sum := 0
	for local := range results {
		sum += local
	}

	// 比对：等差数列公式 n*(n+1)/2 是已知正确答案，用来验证归约不丢不重
	want := total * (total + 1) / 2
	fmt.Printf("workers=%d sum=%d want=%d match=%v\n", workers, sum, want, sum == want)
}