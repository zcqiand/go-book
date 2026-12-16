// -race 检测入口：三件套并发形态 + context 超时取消路径全跑一遍，零 data race 即绿。
package main

import (
	"context"
	"testing"
	"time"
)

func TestBatchModesRace(t *testing.T) {
	const n = 100
	d := 2 * time.Millisecond
	if c, _ := runUnbounded(n, d); c != n {
		t.Fatalf("unbounded completed=%d", c)
	}
	for _, w := range []int{4, 8, 16} {
		if c, _ := runPool(n, w, d); c != n {
			t.Fatalf("pool w=%d completed=%d", w, c)
		}
		if c, _ := runErrgroup(n, w, d); c != n {
			t.Fatalf("errgroup w=%d completed=%d", w, c)
		}
	}
}

func TestCtxTimeoutRace(t *testing.T) {
	completed, canceled, workersOnCtxDone, _, ctxErr := runCtxTimeout("", 100, 8, 5*time.Millisecond, 20*time.Millisecond)
	if ctxErr != context.DeadlineExceeded {
		t.Fatalf("ctxErr=%v", ctxErr)
	}
	if completed+canceled > 100 || workersOnCtxDone < 1 {
		t.Fatalf("completed=%d canceled=%d workersOnCtxDone=%d", completed, canceled, workersOnCtxDone)
	}
}
