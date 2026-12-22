// 教学片段——非仓内文件：channel 分发 + 固定 worker 的 goroutine 池（演进里程碑·
// 写作期新增，saas 冻结 tag 无此类设施，本清单不属任何冻结 tag 文件）；语义与
// 21.2 节实测口径一致（100 任务×CPU 忙转 2ms，worker 数为 W 档可调参数）。
func RunPool(tasks []Task, workers int) (int64, error) {
	jobs := make(chan Task, len(tasks))
	var done atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var local int64 // 局部累加：多 worker 无锁写共享计数是真 race（21.3 节判例）
			for t := range jobs {
				t.Exec()
				local++
			}
			done.Add(local) // 收尾后一次性写回共享计数
		}()
	}
	for _, t := range tasks {
		jobs <- t
	}
	close(jobs)
	wg.Wait()
	return done.Load(), nil
}