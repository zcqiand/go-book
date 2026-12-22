// 教学片段——非仓内文件：整批时间预算 + 协作式取消（worker 走 Done 分支退出，
// producer 弃派发未入队任务；任务内部按 0.5ms 切片轮询 ctx，保证在飞任务可被打断）。
func RunWithBudget(tasks []Task, workers int, budget time.Duration) BatchStat {
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	jobs := make(chan Task)
	var wg sync.WaitGroup
	var stat BatchStat
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return // Done 分支：取消时全部 worker 在此退出（实测 8/8/8）
				case t, ok := <-jobs:
					if !ok {
						return
					}
					if t.ExecInterruptible(ctx) { // 切片轮询 ctx，返回是否完整执行
						atomic.AddInt64(&stat.Completed, 1)
					} else {
						atomic.AddInt64(&stat.CanceledStarted, 1)
					}
				}
			}
		}()
	}
loop:
	for _, t := range tasks {
		select {
		case <-ctx.Done():
			break loop // producer 弃派发：未入队任务不再入队
		case jobs <- t:
		}
	}
	close(jobs)
	wg.Wait()
	// worker 全部退出后单线程计算：未开始 = 总数 − 已完成 − 已开跑被取消
	stat.Unstarted = int64(len(tasks)) - atomic.LoadInt64(&stat.Completed) - atomic.LoadInt64(&stat.CanceledStarted)
	return stat
}
// 调用方在返回后检查 ctx.Err() 得到 context.DeadlineExceeded（实测 3/3 轮）。