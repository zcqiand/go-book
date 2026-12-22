// 摘自 lab/ch034/verify 教学片段工程 taskq/taskq.go L181-248 逐字引录（写作期引入）。
// IdemProcessor 幂等消费处理器（业务去重键 = Task.ID）。
//   - PoisonKeys 内的 ID 永远 NakWithDelay 重投（毒消息，驱动 max-deliver 耗尽 → 死信 advisory）
//   - FailFirstDelivery: 每个键首次投递模拟处理失败（NakWithDelay），驱动「失败→延迟重投」序列
//   - 副作用面 = Effects 计数（真实场景为 PG 落库/通知联动；幂等判据 = 每键副作用恰好 1 次）
type IdemProcessor struct {
	mu                sync.Mutex
	PoisonKeys        map[string]bool
	FailFirstDelivery bool
	NakDelay          time.Duration
	Effects           map[string]int
	Deliveries        map[string]int
	Log               []string
}

func NewIdemProcessor(failFirstDelivery bool, nakDelay time.Duration) *IdemProcessor {
	return &IdemProcessor{
		PoisonKeys:        map[string]bool{},
		FailFirstDelivery: failFirstDelivery,
		NakDelay:          nakDelay,
		Effects:           map[string]int{},
		Deliveries:        map[string]int{},
	}
}

// Handle 消费一条消息。返回值交给调用方; 本工程内不吞错。
func (p *IdemProcessor) Handle(msg jetstream.Msg) error {
	t, err := DecodeTask(msg.Data())
	if err != nil {
		return err
	}
	p.mu.Lock()
	p.Deliveries[t.ID]++
	n := p.Deliveries[t.ID]
	var line string
	switch {
	case p.PoisonKeys[t.ID]:
		line = fmt.Sprintf("DELIVERY n=%d id=%s action=NAK_POISON", n, t.ID)
		p.Log = append(p.Log, line)
		p.mu.Unlock()
		return msg.NakWithDelay(p.NakDelay)
	case p.FailFirstDelivery && n == 1:
		line = fmt.Sprintf("DELIVERY n=%d id=%s action=NAK_RETRY first_fail=true delay_ms=%d", n, t.ID, p.NakDelay.Milliseconds())
		p.Log = append(p.Log, line)
		p.mu.Unlock()
		return msg.NakWithDelay(p.NakDelay)
	case p.Effects[t.ID] == 0:
		p.Effects[t.ID] = 1 // 副作用恰好发生一次
		line = fmt.Sprintf("DELIVERY n=%d id=%s action=PROCESS side_effect=1", n, t.ID)
	default:
		line = fmt.Sprintf("DELIVERY n=%d id=%s action=DEDUP_SKIP side_effect=0", n, t.ID)
	}
	p.Log = append(p.Log, line)
	p.mu.Unlock()
	return msg.Ack()
}

// Snapshot 返回（副作用总数, 投递总数）。
func (p *IdemProcessor) Snapshot() (effects int, deliveries int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, v := range p.Effects {
		effects += v
	}
	for _, v := range p.Deliveries {
		deliveries += v
	}
	return effects, deliveries
}