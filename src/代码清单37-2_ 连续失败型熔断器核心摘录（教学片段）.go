// 摘自 lab/ch037/chaos-verify/internal/breaker/breaker.go L39-43 与 L65-80 摘录；写作期引入，非冻结 tag v0.2.6-20261210 存量。
// Params 熔断参数（阈值/冷却明示，教学口径取小值便于实测演示）。
type Params struct {
	FailThreshold int           // closed 态连续失败达到该值 → open
	Cooldown      time.Duration // open 态冷却时长，到期转 half-open
}

// Allow 判定当前是否放行；open 期冷却未到 → ErrOpen；
// 冷却到期就地转 half-open 并放行本次探测（探测名额=1，由调用方串行语义保证）。
func (b *Breaker) Allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case Open:
		if time.Since(b.openedAt) >= b.p.Cooldown {
			b.state = HalfOpen // 冷却到期，放行探测
			return nil
		}
		return ErrOpen
	default: // Closed / HalfOpen 都放行
		return nil
	}
}