// ch034 对照实测 · 发放/归档同步 vs 异步改造前后（独有素材，A 臂 receipt-a §4 口径）。
// 同步前态（冻结 tag 形态语义, TransitionTo receipts_service.go:382-413 逻辑对齐）:
//   直接函数调用 + 写库（flow_status+flow_history JSONB 整组重写）+ 全量回读 SELECT（GetReceipt 语义）。
//   即「操作者等全部完成才得到响应」的请求路径耗时来源（A 臂 §4 三源）。
// 异步后态（ch034 教学片段演进形态）: 入队即回 = publish + pub-ack 确认;
//   下游副作用由消费端另行消化（本工具同时测量消费端消化总耗时, 但请求者视角以入队即回为准）。
// 量纲口径（显著标出）: 本机 PG 127.0.0.1:54321/x029_ch034_verify + 进程内嵌入 broker +
//   教学片段工程; 单机回环; 两侧均为教学片段模拟载量（非冻结 tag 真服务）, 禁外推。
// 输入: -n 每侧条数(默认 200) / -store / -dsn / -out stats JSON。
// Output: stdout SYNC_*/ASYNC_* 逐行 + COMPARE_DONE JSON + -out 文件。
// 是否确定性: 否（耗时读数波动; 结构确定）。
// 复用提示: 对照实测专用; pgx v5.13.0（ch020 verify 已证版本, 台账 redis_client.test_only 在案）。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nats-io/nats.go/jetstream"

	"x029-ch034-verify/taskq"
)

func must(err error) {
	if err != nil {
		fmt.Printf("FATAL err=%v\n", err)
		os.Exit(1)
	}
}

const schema = `CREATE TABLE IF NOT EXISTS report_task_log(
  task_id text PRIMARY KEY,
  kind text NOT NULL,
  flow_status text NOT NULL,
  history jsonb NOT NULL,
  updated_at timestamptz NOT NULL
)`

// history JSON 模拟 flow_history JSONB 整组重写（A 臂 rs:396-401: 历史越长写越大）
const historyJSON = `[{"action":"submit","from":"approval","to":"issuance","operator":"alice","note":"async-evolution-demo"}]`

func main() {
	n := flag.Int("n", 200, "per-phase message count")
	store := flag.String("store", "", "JetStream file store dir (必填)")
	dsn := flag.String("dsn", "postgres://postgres:postgres@127.0.0.1:54321/x029_ch034_verify?sslmode=disable", "local PG dsn")
	out := flag.String("out", "", "stats JSON output path")
	flag.Parse()
	if *store == "" {
		fmt.Println("FATAL err=-store required")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// 隔离库自建（卡面口径: 只准本机 PG, 库名 x029_ch034_verify; 已存在则容忍 42P04）
	adminDsn := *dsn
	if i := len(adminDsn) - len("x029_ch034_verify?sslmode=disable"); i > 0 && adminDsn[i:] == "x029_ch034_verify?sslmode=disable" {
		adminDsn = adminDsn[:i] + "postgres?sslmode=disable"
	}
	admin, err := pgx.Connect(ctx, adminDsn)
	must(err)
	if _, err := admin.Exec(ctx, "CREATE DATABASE x029_ch034_verify"); err != nil {
		fmt.Printf("CREATE_DATABASE note=%v (已存在则忽略)\n", err)
	}
	admin.Close(ctx)

	conn, err := pgx.Connect(ctx, *dsn)
	must(err)
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, schema)
	must(err)

	// ---------- 同步前态: 写库 + 回读 ----------
	_, err = conn.Exec(ctx, "TRUNCATE report_task_log")
	must(err)
	syncLat := []int64{}
	for i := 1; i <= *n; i++ {
		id := fmt.Sprintf("issue-S%04d", i)
		t0 := time.Now()
		// 写库（对应 GORM Updates rs:408-409: flow_status+flow_history+updated_at）
		_, err := conn.Exec(ctx,
			`INSERT INTO report_task_log(task_id,kind,flow_status,history,updated_at)
			 VALUES($1,$2,$3,$4::jsonb,now())
			 ON CONFLICT (task_id) DO UPDATE SET flow_status=$3, history=$4::jsonb, updated_at=now()`,
			id, taskq.KindIssue, "issuance", historyJSON)
		must(err)
		// 全量回读（对应 GetReceipt rs:412）
		var tid, kind, status string
		var hist string
		var upd time.Time
		err = conn.QueryRow(ctx,
			`SELECT task_id,kind,flow_status,history,updated_at FROM report_task_log WHERE task_id=$1`,
			id).Scan(&tid, &kind, &status, &hist, &upd)
		must(err)
		syncLat = append(syncLat, time.Since(t0).Nanoseconds())
	}
	printPhase("SYNC", *n, syncLat)

	// ---------- 异步后态: 入队即回（publish + pub-ack） ----------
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
	// 清空旧流消息（上一轮残留）: 直接删除重建流保证口径干净
	if info, ierr := st.Info(ctx); ierr == nil && info.State.Msgs > 0 {
		_ = js.DeleteStream(ctx, taskq.StreamName)
		_, err = taskq.EnsureTaskStream(ctx, js)
		must(err)
	}
	asyncLat := []int64{}
	for i := 1; i <= *n; i++ {
		tk := taskq.Task{ID: fmt.Sprintf("issue-A%04d", i), Kind: taskq.KindIssue, SendUnixNano: time.Now().UnixNano()}
		t0 := time.Now()
		_, err := js.Publish(ctx, taskq.SubjectFor(tk.Kind), taskq.EncodeTask(tk))
		must(err)
		asyncLat = append(asyncLat, time.Since(t0).Nanoseconds())
	}
	printPhase("ASYNC", *n, asyncLat)

	// ---------- 消费端消化（下游副作用落库, 请求者视角之外的完整性读数） ----------
	cons, err := taskq.EnsureConsumer(ctx, js, "compare-worker", taskq.TaskSubjectPfx+">", 0, 0)
	must(err)
	drainStart := time.Now()
	processed := 0
	deadline := time.Now().Add(60 * time.Second)
	for processed < *n && time.Now().Before(deadline) {
		msg, err := cons.Next(jetstream.FetchMaxWait(2 * time.Second))
		if err != nil {
			continue
		}
		tk, err := taskq.DecodeTask(msg.Data())
		must(err)
		_, err = conn.Exec(ctx,
			`INSERT INTO report_task_log(task_id,kind,flow_status,history,updated_at)
			 VALUES($1,$2,$3,$4::jsonb,now())
			 ON CONFLICT (task_id) DO UPDATE SET flow_status=$3, history=$4::jsonb, updated_at=now()`,
			tk.ID, tk.Kind, "issuance", historyJSON)
		must(err)
		must(msg.Ack())
		processed++
	}
	drainMs := float64(time.Since(drainStart).Microseconds()) / 1000.0

	sAvg, s50, s95 := pct(syncLat)
	aAvg, a50, a95 := pct(asyncLat)
	stats := map[string]interface{}{
		"n":                        *n,
		"sync_avg_ms":              sAvg,
		"sync_p50_ms":              s50,
		"sync_p95_ms":              s95,
		"async_enqueue_avg_ms":     aAvg,
		"async_enqueue_p50_ms":     a50,
		"async_enqueue_p95_ms":     a95,
		"async_drain_total_ms":     drainMs,
		"async_drain_processed":    processed,
		"speedup_requester_view":   sAvg / aAvg,
		"口径_1":                    "sync=直接调用+本机PG写库+全量回读; async=入队即回(pub-ack); drain=消费端落库总耗时",
		"口径_2":                    "本机回环+进程内broker+教学片段模拟载量, 非冻结tag真服务, 禁外推",
	}
	b, _ := json.Marshal(stats)
	fmt.Printf("COMPARE_DONE %s\n", string(b))
	if *out != "" {
		fb, _ := json.Marshal(map[string]interface{}{"stats": stats,
			"sync_ns_raw": syncLat, "async_ns_raw": asyncLat})
		if err := os.WriteFile(*out, fb, 0644); err != nil {
			fmt.Printf("FATAL err=write out: %v\n", err)
			os.Exit(1)
		}
	}
}

func printPhase(name string, n int, lat []int64) {
	avg, p50, p95 := pct(lat)
	fmt.Printf("%s n=%d avg_ms=%.4f p50_ms=%.4f p95_ms=%.4f max_ms=%.4f\n",
		name+"_DONE", n, avg, p50, p95, float64(taskq.SortedCopy(lat)[len(lat)-1])/1e6)
}

func pct(lat []int64) (avgMs, p50Ms, p95Ms float64) {
	sorted := taskq.SortedCopy(lat)
	var sum int64
	for _, v := range sorted {
		sum += v
	}
	avgMs = float64(sum) / float64(len(sorted)) / 1e6
	p50Ms = float64(taskq.Percentile(sorted, 0.50)) / 1e6
	p95Ms = float64(taskq.Percentile(sorted, 0.95)) / 1e6
	return avgMs, p50Ms, p95Ms
}
