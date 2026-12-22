// ch034 段二实测面一 · 可靠投递（发布端 pub-ack + 文件持久化 + kill 进程重启消息不丢）。
// 口径: 本机回环 · 进程内嵌入 broker · 教学片段工程（演进里程碑·非冻结 tag 存量）。
// 用途: -phase=pub 发布 N 条逐条等待 pub-ack 后驻留等待外部 taskkill 强杀;
//       -phase=consume 同一 -store 重启，消费前先报流内持久化消息数（重启前消息仍在的机器读数），
//       再建消费者收取全部并打印 ID 清单（与 pub 阶段清单对账）。
// 输入: -phase pub|consume / -n 条数 / -store JetStream 文件存储目录（两 phase 必须同目录）。
// Output: stdout 逐行结果（PUB_DONE/PUB_IDS/READY_FOR_KILL / RESTART_STREAM_STATE/CONSUME_DONE/CONSUME_IDS）。
// 是否确定性: 是（同输入同输出; ID 序列固定）。
// 复用提示: 面一专用; 消费循环模式与 bench/idem/dlq 同族。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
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
	phase := flag.String("phase", "pub", "pub|consume")
	n := flag.Int("n", 50, "publish count (pub phase)")
	store := flag.String("store", "", "JetStream file store dir (必填, 两 phase 同目录)")
	flag.Parse()
	if *store == "" {
		fmt.Println("FATAL err=-store required")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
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

	switch *phase {
	case "pub":
		ids := make([]string, 0, *n)
		for i := 1; i <= *n; i++ {
			tk := taskq.Task{
				ID:           fmt.Sprintf("issue-%04d", i),
				Kind:         taskq.KindIssue,
				SendUnixNano: time.Now().UnixNano(),
			}
			ack, err := js.Publish(ctx, taskq.SubjectFor(tk.Kind), taskq.EncodeTask(tk))
			must(err)
			ids = append(ids, fmt.Sprintf("%s@seq%d", tk.ID, ack.Sequence))
		}
		info, err := st.Info(ctx)
		must(err)
		fmt.Printf("PUB_DONE n=%d puback_all=true stream_msgs=%d\n", *n, info.State.Msgs)
		fmt.Printf("PUB_IDS %s\n", strings.Join(ids, ","))
		fmt.Printf("READY_FOR_KILL pid=%d\n", os.Getpid())
		select {} // 驻留等待外部 taskkill /F 强杀（持久化耐杀实测; 优雅退出会走 Shutdown 而非强杀）
	case "consume":
		info, err := st.Info(ctx)
		must(err)
		fmt.Printf("RESTART_STREAM_STATE msgs=%d first_seq=%d last_seq=%d\n",
			info.State.Msgs, info.State.FirstSeq, info.State.LastSeq)
		cons, err := taskq.EnsureConsumer(ctx, js, "relay-worker", taskq.TaskSubjectPfx+">", 0, 0)
		must(err)
		got := []string{}
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			msg, err := cons.Next(jetstream.FetchMaxWait(2 * time.Second))
			if err != nil {
				break // 连续取空: 持久化消息收取完毕
			}
			tk, err := taskq.DecodeTask(msg.Data())
			must(err)
			got = append(got, tk.ID)
			must(msg.Ack())
		}
		sort.Strings(got)
		fmt.Printf("CONSUME_DONE received=%d\n", len(got))
		fmt.Printf("CONSUME_IDS %s\n", strings.Join(got, ","))
		info2, err := st.Info(ctx)
		must(err)
		fmt.Printf("POST_CONSUME_STREAM_STATE msgs=%d\n", info2.State.Msgs)
	default:
		fmt.Printf("FATAL err=unknown phase %s\n", *phase)
		os.Exit(1)
	}
}
