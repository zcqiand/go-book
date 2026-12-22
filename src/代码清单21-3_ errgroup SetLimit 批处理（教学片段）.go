// 教学片段——非仓内文件：errgroup 分组并发（golang.org/x/sync v0.22.0，仅验证
// 工程与教学片段使用，不进两仓冻结依赖）；SetLimit 限制同时在飞的子任务数量。
func RunErrGroup(tasks []Task, limit int) (int64, error) {
	var done atomic.Int64
	g, ctx := errgroup.WithContext(context.Background())
	g.SetLimit(limit)
	for _, t := range tasks {
		t := t
		g.Go(func() error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			t.Exec()
			done.Add(1)
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return done.Load(), err
	}
	return done.Load(), nil
}