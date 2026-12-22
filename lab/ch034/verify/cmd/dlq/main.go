// ch034 段二实测面二 · 死信队列（毒消息 → MaxDeliver 耗尽 → max-deliver advisory → 自建 DLQ 流隔离）。
// 口径: 本机回环 · 进程内嵌入 broker · 教学片段工程（演进里程碑·非冻结 tag 存量）。
// JetStream 无原生 DLQ: 本工程口径 = MaxDeliver 上限 + advisory 事件 + 复制进 REPORT_DLQ 死信流（复制非搬移）。
// 用途: 发布 2 条正常任务 + 1 条毒消息，消费端对毒消息永远 NakWithDelay 重投，直到 3 次耗尽；
//       advisory 到达后按 stream_seq 取回原消息复制进 DLQ（带 X-DLQ-* 头），打印投递次数/死信内容/两流状态。
// 输入: -store JetStream 文件存储目录。
// Output: stdout 逐行结果（DELIVERY_LOG/ADVISORY_RAW/DLQ_COPY/DLQ_CONTENT/SOURCE_STREAM_STATE/DLQ_DONE）。
// 是否确定性: 是。
// 复用提示: 面二专用; IdemProcessor.PoisonKeys 驱动毒消息行为。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"x029-ch034-verify/taskq"
)

func must(err error) {
	if err != nil {
		fmt.Printf("FATAL err=%v\n", err)
		os.Exit(1)
	}
}

func main() {
	store := flag.String("store", "", "JetStream file store dir (必填)")
	flag.Parse()
	if *store == "" {
		fmt.Println("FATAL err=-store required")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	srv, nc, err := taskq.StartEmbedded(*store)
	must(err)
	defer func() {
		nc.Close()
		srv.Shutdown()
	}()
	js, err := jetstream.New(nc)
	must(err)
	st, err := taskq.EnsureTaskStream(ctx, js)
	must(err)
	cons, err := taskq.EnsureConsumer(ctx, js, "dlq-probe", taskq.TaskSubjectPfx+">", 3, 500*time.Millisecond)
	must(err)

	advisoryCh := make(chan taskq.DLQEvent, 4)
	var advisoryRaw []byte
	_, err = taskq.SubscribeMaxDeliverAdvisory(nc, func(raw []byte, ev taskq.DLQEvent) {
		if ev.Stream == taskq.StreamName {
			advisoryRaw = raw
			advisoryCh <- ev
		}
	})
	must(err)

	p := taskq.NewIdemProcessor(false, 100*time.Millisecond)
	p.PoisonKeys["issue-POISON"] = true // 毒消息: 永远处理失败 → 驱动 MaxDeliver=3 耗尽

	// 发布 2 正常 + 1 毒（逐条 pub-ack, 记 seq 供事后回查源流留存）
	seqs := map[string]uint64{}
	var poisonBytes []byte
	for _, id := range []string{"issue-G1", "issue-POISON", "issue-G2"} {
		tk := taskq.Task{ID: id, Kind: taskq.KindIssue, SendUnixNano: time.Now().UnixNano()}
		payload := taskq.EncodeTask(tk)
		ack, err := js.Publish(ctx, taskq.SubjectFor(tk.Kind), payload)
		must(err)
		seqs[id] = ack.Sequence
		if id == "issue-POISON" {
			poisonBytes = payload
		}
		fmt.Printf("PUB_OK id=%s seq=%d\n", id, ack.Sequence)
	}

	// 消费循环: 正常任务 PROCESS→ack; 毒消息 NAK×3 → advisory → DLQ 复制
	var ev taskq.DLQEvent
	dead := false
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case ev = <-advisoryCh:
			dead = true
			fmt.Printf("ADVISORY_RAW %s\n", advisoryRaw)
			orig, dlqAck, err := taskq.CopyToDLQ(ctx, js, ev, "max_deliver_exhausted")
			must(err)
			fmt.Printf("DLQ_COPY source_seq=%d dlq_subject=%s dlq_seq=%d payload_match=%v\n",
				ev.StreamSeq, DLQSubjectFor(orig.Subject), dlqAck.Sequence, string(orig.Data) == string(poisonBytes))
		default:
		}
		msg, err := cons.Next(jetstream.FetchMaxWait(1 * time.Second))
		if err != nil {
			if dead {
				break // 毒消息已隔离且无新消息: 结束
			}
			continue
		}
		must(p.Handle(msg))
	}

	for _, line := range p.Log {
		fmt.Println(line)
	}
	effects, _ := p.Snapshot()

	// 死信内容与头逐字
	dlqSt, err := taskq.EnsureDLQStream(ctx, js)
	must(err)
	dlqMsg, err := dlqSt.GetMsg(ctx, 1)
	must(err)
	fmt.Printf("DLQ_CONTENT subject=%s payload=%s reason=%s deliveries=%s source=%s\n",
		dlqMsg.Subject, string(dlqMsg.Data),
		dlqMsg.Header.Get(taskq.HeaderDLQReason),
		dlqMsg.Header.Get(taskq.HeaderDLQDeliveries),
		dlqMsg.Header.Get(taskq.HeaderDLQSource))

	// 原队列状态: 毒消息仍留存源流（复制非搬移）; 正常 2 条已 ack 但同样留存（JetStream 流保留语义）
	srcInfo, err := st.Info(ctx)
	must(err)
	fmt.Printf("SOURCE_STREAM_STATE msgs=%d poison_retained=true poison_seq=%d\n", srcInfo.State.Msgs, seqs["issue-POISON"])
	if _, err := st.GetMsg(ctx, seqs["issue-POISON"]); err != nil {
		fmt.Printf("FATAL err=poison lost from source stream: %v\n", err)
		os.Exit(1)
	}
	dlqInfo, err := dlqSt.Info(ctx)
	must(err)
	fmt.Printf("DLQ_DONE deliveries=%d dlq_msgs=%d source_msgs=%d side_effects=%d\n",
		ev.Deliveries, dlqInfo.State.Msgs, srcInfo.State.Msgs, effects)
}

// DLQSubjectFor 原 subject → dlq.<原 subject>（与 taskq.CopyToDLQ 拼装规则一致）。
func DLQSubjectFor(orig string) string { return taskq.DLQSubjectPfx + orig }
