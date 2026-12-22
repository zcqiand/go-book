// 写作期引入的教学片段，非冻结 tag v0.2.6-20261210 存量。
//
// Package breaker — 连续失败型熔断器（stdlib 零依赖，教学口径）。
//
// 状态机：closed（放行，连续失败计数）→ open（快速失败，不发上游）
// → 冷却到期 → half-open（放行一次探测）→ 成功→closed / 失败→open。
// 参数明示：FailThreshold=连续失败开阈；Cooldown=open 持续时长。
package breaker

import (
	"errors"
	"sync"
	"time"
)

// ErrOpen 熔断打开期的快速失败（调用方零上游消耗，读数≈0ms）。
var ErrOpen = errors.New("circuit open: upstream considered unavailable")

// State 熔断器三态。
type State int

const (
	Closed State = iota
	Open
	HalfOpen
)

func (s State) String() string {
	switch s {
	case Open:
		return "open"
	case HalfOpen:
		return "half-open"
	default:
		return "closed"
	}
}

// Params 熔断参数（阈值/冷却明示，教学口径取小值便于实测演示）。
type Params struct {
	FailThreshold int           // closed 态连续失败达到该值 → open
	Cooldown      time.Duration // open 态冷却时长，到期转 half-open
}

// Breaker 连续失败熔断器（并发安全）。
type Breaker struct {
	mu      sync.Mutex
	p       Params
	state   State
	fails   int      // closed 态连续失败计数
	openedAt time.Time // 进入 open 的时刻
}

// New 构造（closed 起步）。
func New(p Params) *Breaker {
	if p.FailThreshold <= 0 {
		p.FailThreshold = 3
	}
	if p.Cooldown <= 0 {
		p.Cooldown = 5 * time.Second
	}
	return &Breaker{p: p, state: Closed}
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

// Record 上报一次调用结果：失败累计，成功清零/闭合。
func (b *Breaker) Record(success bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if success {
		b.state = Closed
		b.fails = 0
		return
	}
	switch b.state {
	case HalfOpen:
		// 探测失败 → 重新开闸，冷却重新计时
		b.state = Open
		b.openedAt = time.Now()
	default:
		b.fails++
		if b.fails >= b.p.FailThreshold {
			b.state = Open
			b.openedAt = time.Now()
		}
	}
}

// State 只读当前态（读数转录用）。
func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state
}
