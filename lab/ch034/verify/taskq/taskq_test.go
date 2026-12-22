// taskq 单测三面（教学片段，演进里程碑·非冻结 tag 存量）:
// 1) 嵌入式 broker 进程内重启往返: 发布 3 条 → server 关停 → 同 storeDir 重启 → 消息全数还在
// 2) 幂等消费: 同一去重键重复投递 3 次 + 首投失败重投 → 副作用恰好 1 次
// 3) 毒消息: MaxDeliver 耗尽 → max-deliver advisory → 自建 DLQ 流隔离（deliveries=3 计数实证）
package taskq

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

// waitIdle 反复 Next 直到消费者连续两次取空（消息处理完毕的进程内判定）。
func waitIdle(t *testing.T, cons jetstream.Consumer, handle func(jetstream.Msg) error) {
	idle := 0
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		msg, err := cons.Next(jetstream.FetchMaxWait(300 * time.Millisecond))
		if err != nil {
			idle++
			if idle >= 2 {
				return
			}
			continue
		}
		idle = 0
		if err := handle(msg); err != nil {
			t.Fatalf("handle: %v", err)
		}
	}
	t.Fatalf("consumer not idle within deadline")
}

func TestEmbedRestartPersistence(t *testing.T) {
	ctx := context.Background()
	store := t.TempDir()

	srv1, nc1, err := StartEmbedded(store)
	if err != nil {
		t.Fatalf("embed1: %v", err)
	}
	js1, err := jetstream.New(nc1)
	if err != nil {
		t.Fatalf("js1: %v", err)
	}
	if _, err := EnsureTaskStream(ctx, js1); err != nil {
		t.Fatalf("ensure stream: %v", err)
	}
	want := []string{"issue-0001", "issue-0002", "archive-0001"}
	for _, id := range want {
		tk := Task{ID: id, Kind: KindIssue, SendUnixNano: time.Now().UnixNano()}
		if _, err := js1.Publish(ctx, SubjectFor(tk.Kind), EncodeTask(tk)); err != nil {
			t.Fatalf("publish %s: %v", id, err)
		}
	}
	nc1.Close()
	srv1.Shutdown() // 进程内关停（面一 cmd 版由外部强杀驱动, 本测用优雅停机验证同目录重启恢复）

	srv2, nc2, err := StartEmbedded(store)
	if err != nil {
		t.Fatalf("embed2: %v", err)
	}
	defer func() {
		nc2.Close()
		srv2.Shutdown()
	}()
	js2, err := jetstream.New(nc2)
	if err != nil {
		t.Fatalf("js2: %v", err)
	}
	st, err := EnsureTaskStream(ctx, js2)
	if err != nil {
		t.Fatalf("ensure stream2: %v", err)
	}
	info, err := st.Info(ctx)
	if err != nil {
		t.Fatalf("stream info: %v", err)
	}
	if info.State.Msgs != 3 {
		t.Fatalf("restart persisted msgs = %d, want 3", info.State.Msgs)
	}
	cons, err := EnsureConsumer(ctx, js2, "restart-test", TaskSubjectPfx+">", 0, 0)
	if err != nil {
		t.Fatalf("ensure consumer: %v", err)
	}
	got := map[string]bool{}
	waitIdle(t, cons, func(m jetstream.Msg) error {
		tk, err := DecodeTask(m.Data())
		if err != nil {
			return err
		}
		got[tk.ID] = true
		return m.Ack()
	})
	for _, id := range want {
		if !got[id] {
			t.Fatalf("restart lost message %s", id)
		}
	}
}

func TestIdempotentDedup(t *testing.T) {
	ctx := context.Background()
	srv, nc, err := StartEmbedded(t.TempDir())
	if err != nil {
		t.Fatalf("embed: %v", err)
	}
	defer func() {
		nc.Close()
		srv.Shutdown()
	}()
	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatalf("js: %v", err)
	}
	if _, err := EnsureTaskStream(ctx, js); err != nil {
		t.Fatalf("ensure stream: %v", err)
	}
	cons, err := EnsureConsumer(ctx, js, "idem-test", TaskSubjectPfx+">", 10, time.Second)
	if err != nil {
		t.Fatalf("ensure consumer: %v", err)
	}
	p := NewIdemProcessor(true, 50*time.Millisecond) // 首投失败→延迟重投
	// 同一业务去重键发布 3 条重复消息
	for i := 0; i < 3; i++ {
		tk := Task{ID: "issue-2026-0001", Kind: KindIssue, SendUnixNano: time.Now().UnixNano()}
		if _, err := js.Publish(ctx, SubjectFor(tk.Kind), EncodeTask(tk)); err != nil {
			t.Fatalf("publish dup %d: %v", i, err)
		}
	}
	waitIdle(t, cons, p.Handle)
	effects, deliveries := p.Snapshot()
	if effects != 1 {
		t.Fatalf("side effects = %d, want exactly 1 (幂等判据)", effects)
	}
	// 投递总数 = 首条 2 次(首投失败重投) + 重复 2 条各 1 次 = 4
	if deliveries != 4 {
		t.Fatalf("deliveries = %d, want 4", deliveries)
	}
}

func TestPoisonAdvisoryDLQ(t *testing.T) {
	ctx := context.Background()
	srv, nc, err := StartEmbedded(t.TempDir())
	if err != nil {
		t.Fatalf("embed: %v", err)
	}
	defer func() {
		nc.Close()
		srv.Shutdown()
	}()
	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatalf("js: %v", err)
	}
	if _, err := EnsureTaskStream(ctx, js); err != nil {
		t.Fatalf("ensure task stream: %v", err)
	}
	cons, err := EnsureConsumer(ctx, js, "dlq-test", TaskSubjectPfx+">", 3, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("ensure consumer: %v", err)
	}

	advisoryCh := make(chan DLQEvent, 4)
	if _, err := SubscribeMaxDeliverAdvisory(nc, func(raw []byte, ev DLQEvent) {
		if ev.Stream == StreamName {
			advisoryCh <- ev
		}
	}); err != nil {
		t.Fatalf("subscribe advisory: %v", err)
	}

	p := NewIdemProcessor(false, 50*time.Millisecond)
	p.PoisonKeys["issue-POISON"] = true // 毒消息: 永远处理失败

	tk := Task{ID: "issue-POISON", Kind: KindIssue, SendUnixNano: time.Now().UnixNano()}
	if _, err := js.Publish(ctx, SubjectFor(tk.Kind), EncodeTask(tk)); err != nil {
		t.Fatalf("publish poison: %v", err)
	}

	// 消费端拉取循环（后台）: 毒消息被投递→Nak→重投, 直到 advisory 到达
	stopPull := make(chan struct{})
	go func() {
		for {
			select {
			case <-stopPull:
				return
			default:
			}
			msg, err := cons.Next(jetstream.FetchMaxWait(200 * time.Millisecond))
			if err != nil {
				continue
			}
			_ = p.Handle(msg)
		}
	}()

	var ev DLQEvent
	select {
	case ev = <-advisoryCh:
	case <-time.After(10 * time.Second):
		close(stopPull)
		t.Fatalf("max-deliver advisory not received in 10s")
	}
	close(stopPull)
	if ev.Deliveries != 3 {
		t.Fatalf("advisory deliveries = %d, want 3 (MaxDeliver)", ev.Deliveries)
	}
	orig, dlqAck, err := CopyToDLQ(ctx, js, ev, "max_deliver_exhausted")
	if err != nil {
		t.Fatalf("copy to dlq: %v", err)
	}
	if string(orig.Data) != string(EncodeTask(tk)) {
		t.Fatalf("dlq copy payload mismatch")
	}
	if dlqAck == nil || dlqAck.Stream != DLQStreamName {
		t.Fatalf("dlq publish ack = %+v", dlqAck)
	}

	// 死信面读数: DLQ 流内 1 条, 毒消息仍留存源流（复制不是搬移, 教学口径）
	dlqSt, err := EnsureDLQStream(ctx, js)
	if err != nil {
		t.Fatalf("ensure dlq: %v", err)
	}
	dlqInfo, err := dlqSt.Info(ctx)
	if err != nil {
		t.Fatalf("dlq info: %v", err)
	}
	if dlqInfo.State.Msgs != 1 {
		t.Fatalf("dlq msgs = %d, want 1", dlqInfo.State.Msgs)
	}
	st, err := EnsureTaskStream(ctx, js)
	if err != nil {
		t.Fatalf("ensure task stream2: %v", err)
	}
	srcInfo, err := st.Info(ctx)
	if err != nil {
		t.Fatalf("source info: %v", err)
	}
	if srcInfo.State.Msgs != 1 {
		t.Fatalf("source msgs = %d, want 1 (毒消息留存源流)", srcInfo.State.Msgs)
	}
	effects, _ := p.Snapshot()
	if effects != 0 {
		t.Fatalf("poison side effects = %d, want 0 (毒消息不得产生副作用)", effects)
	}
}
