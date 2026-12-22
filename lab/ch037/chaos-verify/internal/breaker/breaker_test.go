// 写作期引入的教学片段，非冻结 tag v0.2.6-20261210 存量。
package breaker

import (
	"errors"
	"testing"
	"time"
)

// 状态机全转移：closed 累计 3 败→open→冷却未到快速失败→冷却到→half-open
// →探测成功→closed / 探测失败→open。
func TestBreakerStateMachine(t *testing.T) {
	b := New(Params{FailThreshold: 3, Cooldown: 50 * time.Millisecond})
	if b.State() != Closed {
		t.Fatalf("init state = %s, want closed", b.State())
	}
	for i := 1; i <= 2; i++ {
		b.Record(false)
		if b.State() != Closed {
			t.Fatalf("after fail %d state = %s, want closed", i, b.State())
		}
	}
	b.Record(false) // 第 3 败 → open
	if b.State() != Open {
		t.Fatalf("after 3 fails state = %s, want open", b.State())
	}
	if err := b.Allow(); !errors.Is(err, ErrOpen) {
		t.Fatalf("Allow in open = %v, want ErrOpen", err)
	}
	time.Sleep(60 * time.Millisecond) // 冷却到期
	if err := b.Allow(); err != nil {
		t.Fatalf("Allow after cooldown = %v, want nil (half-open probe)", err)
	}
	if b.State() != HalfOpen {
		t.Fatalf("state = %s, want half-open", b.State())
	}
	b.Record(true)
	if b.State() != Closed {
		t.Fatalf("after probe success state = %s, want closed", b.State())
	}
}

// half-open 探测失败 → 重新 open。
func TestBreakerHalfOpenProbeFailReopens(t *testing.T) {
	b := New(Params{FailThreshold: 1, Cooldown: 30 * time.Millisecond})
	b.Record(false) // → open
	time.Sleep(40 * time.Millisecond)
	_ = b.Allow() // → half-open
	b.Record(false)
	if b.State() != Open {
		t.Fatalf("state = %s, want open (probe failed)", b.State())
	}
}

// 成功清零连续失败计数。
func TestBreakerSuccessResetsCounter(t *testing.T) {
	b := New(Params{FailThreshold: 2, Cooldown: time.Second})
	b.Record(false)
	b.Record(true) // 清零
	b.Record(false)
	if b.State() != Closed {
		t.Fatalf("state = %s, want closed (counter reset)", b.State())
	}
}
