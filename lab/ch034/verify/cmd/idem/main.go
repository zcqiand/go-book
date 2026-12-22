// ch034 段二实测面三 · 重试与幂等消费（失败→延迟重投序列; 同一去重键重复投递 N 次 → 副作用仅 1 次）。
// 口径: 本机回环 · 进程内嵌入 broker · 教学片段工程（演进里程碑·非冻结 tag 存量）。
// 用途: 以同一业务去重键 issue-2026-0001 发布 5 条重复消息; 消费端首投模拟处理失败（NakWithDelay 延迟重投），
//       后续投递按去重键判重——首次 PROCESS 产生副作用, 其余 DEDUP_SKIP。
//       raw 读数 = 投递总次数 vs 副作用计数（预期 6:1）。
// 输入: -store JetStream 文件存储目录; -dup 重复条数(默认 5)。
// Output: stdout 逐行结果（PUB_OK ×N / DELIVERY_LOG / IDEM_DONE）。
// 是否确定性: 是。
// 复用提示: 面三专用; 幂等逻辑在 taskq.IdemProcessor（有单测覆盖）。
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
	dup := flag.Int("dup", 5, "duplicate message count (same dedup key)")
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
	if _, err := taskq.EnsureTaskStream(ctx, js); err != nil {
		must(err)
	}
	cons, err := taskq.EnsureConsumer(ctx, js, "idem-worker", taskq.TaskSubjectPfx+">", 10, time.Second)
	must(err)

	p := taskq.NewIdemProcessor(true, 100*time.Millisecond) // 首投失败→100ms 延迟重投
	const key = "issue-2026-0001"

	for i := 1; i <= *dup; i++ {
		tk := taskq.Task{ID: key, Kind: taskq.KindIssue, SendUnixNano: time.Now().UnixNano()}
		ack, err := js.Publish(ctx, taskq.SubjectFor(tk.Kind), taskq.EncodeTask(tk))
		must(err)
		fmt.Printf("PUB_OK dup=%d id=%s seq=%d (同一业务去重键)\n", i, tk.ID, ack.Sequence)
	}

	// 消费循环: 连续两次取空即收尾
	idle := 0
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) && idle < 2 {
		msg, err := cons.Next(jetstream.FetchMaxWait(1 * time.Second))
		if err != nil {
			idle++
			continue
		}
		idle = 0
		must(p.Handle(msg))
	}

	for _, line := range p.Log {
		fmt.Println(line)
	}
	effects, deliveries := p.Snapshot()
	fmt.Printf("IDEM_DONE unique_msgs=%d deliveries_total=%d side_effects=%d (幂等判据: side_effects==1)\n",
		*dup, deliveries, effects)
}
