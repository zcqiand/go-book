// ch034 教学片段 · 发放/归档异步化任务队列公共库（nats-server v2.15.3 进程内嵌入 + JetStream 文件持久化）。
// 口径铁律: 演进里程碑·非冻结 tag 存量·写作期引入——依赖钉版见 version-lock.json
// planned_introductions.mq_client（nats-server/v2 v2.15.3 + nats.go v1.56.0，2026-12-22），
// 仅 lab/ch034/verify 教学片段工程用，不进两仓冻结依赖。
// 用途: B1 臂段二四面实测（可靠投递/死信/幂等/吞吐）与同步/异步对照的公共库。
// 输入: 调用方提供 storeDir / 连接 / Task 数据。
// Output: 嵌入式 server 连接、流/消费者句柄、Task 编解码、幂等处理器、死信转移工具。
// 是否确定性: 是（同输入同输出）。
// 复用提示: cmd/ 四工具与本库单测共用；工程形态对齐 lab/ch033/verify。
package taskq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	// StreamName 报告任务流（发放/归档动作消息）。
	StreamName = "REPORT_TASKS"
	// TaskSubjectPfx 任务 subject 前缀（task.issue / task.archive）。
	TaskSubjectPfx = "task."
	// DLQStreamName 死信流（自建隔离面: JetStream 无原生 DLQ）。
	DLQStreamName = "REPORT_DLQ"
	// DLQSubjectPfx 死信 subject 前缀（dlq.task.issue 形态，保留原 subject 便于溯源）。
	DLQSubjectPfx = "dlq."

	KindIssue   = "issue"
	KindArchive = "archive"

	HeaderDLQReason     = "X-DLQ-Reason"
	HeaderDLQDeliveries = "X-DLQ-Deliveries"
	HeaderDLQSource     = "X-DLQ-Source-Stream"
)

// Task 一条发放/归档任务消息。ID=业务去重键（发放/归档单据号），幂等消费以此判重。
type Task struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	SendUnixNano int64  `json:"send_unixnano"`
}

func SubjectFor(kind string) string { return TaskSubjectPfx + kind }

func EncodeTask(t Task) []byte {
	b, _ := json.Marshal(t)
	return b
}

func DecodeTask(b []byte) (Task, error) {
	var t Task
	err := json.Unmarshal(b, &t)
	return t, err
}

// StartEmbedded 进程内嵌入 nats-server: JetStream 开、随机端口(-1)、文件存储目录 storeDir。
// 同一 storeDir 重启即恢复全部持久化流状态（面一 kill 重启实测的基础）。
func StartEmbedded(storeDir string) (*server.Server, *nats.Conn, error) {
	srv, err := server.NewServer(&server.Options{
		JetStream: true,
		StoreDir:  storeDir,
		Port:      -1,
		NoLog:     true,
	})
	if err != nil {
		return nil, nil, err
	}
	go srv.Start()
	if !srv.ReadyForConnections(10 * time.Second) {
		srv.Shutdown()
		return nil, nil, fmt.Errorf("embedded nats-server not ready in 10s")
	}
	nc, err := nats.Connect(srv.ClientURL())
	if err != nil {
		srv.Shutdown()
		return nil, nil, err
	}
	return srv, nc, nil
}

// EnsureTaskStream 取或建 REPORT_TASKS 流（FileStorage 文件持久化，subject task.>）。
func EnsureTaskStream(ctx context.Context, js jetstream.JetStream) (jetstream.Stream, error) {
	st, err := js.Stream(ctx, StreamName)
	if err == nil {
		return st, nil
	}
	if !errors.Is(err, jetstream.ErrStreamNotFound) {
		return nil, err
	}
	return js.CreateStream(ctx, jetstream.StreamConfig{
		Name:     StreamName,
		Storage:  jetstream.FileStorage,
		Subjects: []string{TaskSubjectPfx + ">"},
	})
}

// EnsureDLQStream 取或建 REPORT_DLQ 死信流（FileStorage，subject dlq.>）。
func EnsureDLQStream(ctx context.Context, js jetstream.JetStream) (jetstream.Stream, error) {
	st, err := js.Stream(ctx, DLQStreamName)
	if err == nil {
		return st, nil
	}
	if !errors.Is(err, jetstream.ErrStreamNotFound) {
		return nil, err
	}
	return js.CreateStream(ctx, jetstream.StreamConfig{
		Name:     DLQStreamName,
		Storage:  jetstream.FileStorage,
		Subjects: []string{DLQSubjectPfx + ">"},
	})
}

// EnsureConsumer 取或建 durable 显式 ack 消费者（AckExplicit 是重试/死信/幂等三面的语义基础）。
func EnsureConsumer(ctx context.Context, js jetstream.JetStream, durable, filter string, maxDeliver int, ackWait time.Duration) (jetstream.Consumer, error) {
	return js.CreateOrUpdateConsumer(ctx, StreamName, jetstream.ConsumerConfig{
		Durable:       durable,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       ackWait,
		MaxDeliver:    maxDeliver,
		FilterSubject: filter,
	})
}

// DLQEvent NATS max_deliver advisory 载荷（原始 JSON 由调用方逐字留存）。
type DLQEvent struct {
	Type       string `json:"type"`
	Stream     string `json:"stream"`
	Consumer   string `json:"consumer"`
	StreamSeq  uint64 `json:"stream_seq"`
	Deliveries int    `json:"deliveries"`
	Subject    string `json:"subject"`
}

// SubscribeMaxDeliverAdvisory 订阅 max-deliver advisory（尾段通配，不依赖流/消费者名大小写形态）。
func SubscribeMaxDeliverAdvisory(nc *nats.Conn, onEvent func(raw []byte, ev DLQEvent)) (*nats.Subscription, error) {
	return nc.Subscribe("$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.>", func(m *nats.Msg) {
		var ev DLQEvent
		if err := json.Unmarshal(m.Data, &ev); err != nil {
			return
		}
		onEvent(m.Data, ev)
	})
}

// CopyToDLQ 按 advisory 把原消息复制进 REPORT_DLQ（自建死信隔离面）。
// 注意教学口径: 复制不是搬移——原消息仍留存源流（ack 是消费者层语义，不是删除）。
func CopyToDLQ(ctx context.Context, js jetstream.JetStream, ev DLQEvent, reason string) (*jetstream.RawStreamMsg, *jetstream.PubAck, error) {
	srcSt, err := js.Stream(ctx, ev.Stream)
	if err != nil {
		return nil, nil, err
	}
	orig, err := srcSt.GetMsg(ctx, ev.StreamSeq)
	if err != nil {
		return nil, nil, err
	}
	if _, err := EnsureDLQStream(ctx, js); err != nil {
		return nil, nil, err
	}
	hdr := nats.Header{}
	hdr.Set(HeaderDLQReason, reason)
	hdr.Set(HeaderDLQDeliveries, strconv.Itoa(ev.Deliveries))
	hdr.Set(HeaderDLQSource, ev.Stream)
	ack, err := js.PublishMsg(ctx, &nats.Msg{
		Subject: DLQSubjectPfx + orig.Subject,
		Data:    orig.Data,
		Header:  hdr,
	})
	return orig, ack, err
}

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

// Percentile 序列百分位: pXX=sorted[ceil(q*count)-1]（保守向上取，无插值；与 ch033 实测口径一致）。
func Percentile(sorted []int64, q float64) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(q*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// SortedCopy 升序副本（不改原序列）。
func SortedCopy(vs []int64) []int64 {
	c := append([]int64(nil), vs...)
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	return c
}
