// ch021 B 臂实测（xr-know-029 投递可靠性与重放）。
// 用途：exp1 consumer group 投递可靠性 / exp2 崩溃未 ack 重投 / exp3 重放 / exp4 批处理三件套 / exp5 context 超时。
// 输入：无外部依赖；Redis 语义走 miniredis v2.41.0 进程内实现（本机无 redis-server/memurai/docker）。
// Output：raw/expN.jsonl 逐轮读数 + stdout 汇总。确定性：读数为实测时延/计数，同环境可复跑对账。
// 复用提示：仅本书 ch021 用；口径=version-lock.json（go-redis v9.24.1 / miniredis v2.41.0 / go.mod go 1.26.0）。
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

const (
	streamKey = "invite:events"
	group     = "invite-projector"
	exp1N     = 100
	exp2M     = 30
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

// newRedis：每轮独立 miniredis 实例；ClockTTL(true) 为 ch020 判例口径（本轮无 TTL 实验，仍统一开启留痕）。
func newRedis() (*miniredis.Miniredis, *redis.Client) {
	mr, err := miniredis.Run()
	must(err)
	mr.ClockTTL(true)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return mr, rdb
}

func appendJSONL(path string, v any) {
	b, err := json.Marshal(v)
	must(err)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	must(err)
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	must(err)
}

// addInviteEvents：生产者写入 N 条邀请成员领域事件（教学口径 payload，非仓内真实事件）。
func addInviteEvents(ctx context.Context, rdb *redis.Client, key string, n int) []string {
	ids := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		ev := map[string]any{
			"event":       "member.invited",
			"invite_id":   fmt.Sprintf("inv-%04d", i),
			"space_id":    "sp-100",
			"role":        "editor",
			"occurred_at": "2026-12-17T00:00:00Z",
		}
		b, err := json.Marshal(ev)
		must(err)
		id, err := rdb.XAdd(ctx, &redis.XAddArgs{
			Stream: key,
			Values: map[string]any{"payload": string(b)},
		}).Result()
		must(err)
		ids = append(ids, id)
	}
	return ids
}

// exp1：consumer group 全链路：XGROUP CREATE → XADD 100 → XREADGROUP(count=10) → 逐条 XACK。
// 断言：delivered==100==acked==produced，XPENDING==0；XLEN 如实记录（ack 不删除条目，stream 保留）。
func exp1(ctx context.Context, rdb *redis.Client, rawDir string, rounds int) {
	path := filepath.Join(rawDir, "exp1-group-reliability.jsonl")
	for r := 1; r <= rounds; r++ {
		key := fmt.Sprintf("%s:e1r%d", streamKey, r)
		// miniredis v2.41.0 不支持 XGROUP … MKSTREAM：先产事件后建组（id=0），组内全量视为未投递，语义等价
		produced := len(addInviteEvents(ctx, rdb, key, exp1N))
		must(rdb.Do(ctx, "XGROUP", "CREATE", key, group, "0").Err())
		delivered, acked := 0, 0
		for {
			res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group: group, Consumer: "c1", Count: 10, Block: -1, // 非阻塞；Block 零值=BLOCK 0 无限阻塞
				Streams: []string{key, ">"},
			}).Result()
			if err == redis.Nil {
				break
			}
			must(err)
			for _, s := range res {
				for _, m := range s.Messages {
					delivered++
					must(rdb.XAck(ctx, key, group, m.ID).Err())
					acked++
				}
			}
		}
		xlen, err := rdb.XLen(ctx, key).Result()
		must(err)
		pending, err := rdb.XPending(ctx, key, group).Result()
		must(err)
		ok := produced == exp1N && delivered == exp1N && acked == exp1N && pending.Count == 0
		appendJSONL(path, map[string]any{
			"exp": "exp1_group_reliability", "round": r, "produced": produced,
			"delivered": delivered, "acked": acked, "xlen_after": xlen,
			"pending_after": pending.Count, "assert_pass": ok,
			"clock_basis": "wall (无 TTL 实验；miniredis ClockTTL=true 统一开启)",
		})
		if !ok {
			panic(fmt.Sprintf("exp1 round %d 断言失败: produced=%d delivered=%d acked=%d pending=%d",
				r, produced, delivered, acked, pending.Count))
		}
	}
}

// exp2：消费者崩溃未 ack → XPENDING 计数 → 新消费者 XAUTOCLAIM 接手重投 → 二次消费全 ack。
// miniredis 若不支持 XAUTOCLAIM 则降级 XCLAIM 并留痕。
func exp2(ctx context.Context, rdb *redis.Client, rawDir string, rounds int) {
	path := filepath.Join(rawDir, "exp2-crash-redelivery.jsonl")
	for r := 1; r <= rounds; r++ {
		key := fmt.Sprintf("%s:e2r%d", streamKey, r)
		produced := len(addInviteEvents(ctx, rdb, key, exp2M))
		must(rdb.Do(ctx, "XGROUP", "CREATE", key, group, "0").Err())
		// 消费者 A 读满 M 条，不 ack（模拟崩溃）
		res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group: group, Consumer: "crashed-worker", Count: exp2M, Block: -1,
			Streams: []string{key, ">"},
		}).Result()
		must(err)
		readUnacked := 0
		idSet := map[string]bool{}
		for _, s := range res {
			for _, m := range s.Messages {
				readUnacked++
				idSet[m.ID] = true
			}
		}
		pending, err := rdb.XPending(ctx, key, group).Result()
		must(err)
		// 消费者 B 接手
		xautoclaimOK := true
		claimed := 0
		start := "0"
		for {
			cres, next, err := rdb.XAutoClaim(ctx, &redis.XAutoClaimArgs{
				Stream: key, Group: group, Consumer: "recovery-worker",
				MinIdle: 0, Start: start, Count: exp2M,
			}).Result()
			if err != nil {
				xautoclaimOK = false
				break
			}
			for _, m := range cres {
				if !idSet[m.ID] {
					panic(fmt.Sprintf("exp2 round %d XAUTOCLAIM 返回未读过的 ID %s", r, m.ID))
				}
				claimed++
				must(rdb.XAck(ctx, key, group, m.ID).Err())
			}
			if next == "0" || len(cres) == 0 {
				break
			}
			start = next
		}
		if !xautoclaimOK {
			// 降级：XPendingExt 列 pending ID → XCLAIM 逐条接手
			ext, err := rdb.XPendingExt(ctx, &redis.XPendingExtArgs{
				Stream: key, Group: group, Idle: 0, Start: "-", End: "+", Count: exp2M,
			}).Result()
			must(err)
			var ids []string
			for _, p := range ext {
				ids = append(ids, p.ID)
			}
			msgs, err := rdb.XClaim(ctx, &redis.XClaimArgs{
				Stream: key, Group: group, Consumer: "recovery-worker",
				MinIdle: 0, Messages: ids,
			}).Result()
			must(err)
			for _, m := range msgs {
				if !idSet[m.ID] {
					panic(fmt.Sprintf("exp2 round %d XCLAIM 返回未读过的 ID %s", r, m.ID))
				}
				claimed++
				must(rdb.XAck(ctx, key, group, m.ID).Err())
			}
		}
		pendingAfter, err := rdb.XPending(ctx, key, group).Result()
		must(err)
		ok := produced == exp2M && readUnacked == exp2M && pending.Count == exp2M &&
			claimed == exp2M && pendingAfter.Count == 0
		appendJSONL(path, map[string]any{
			"exp": "exp2_crash_redelivery", "round": r, "produced": produced,
			"read_unacked": readUnacked, "pending_before": pending.Count,
			"claimed_and_acked": claimed, "pending_after": pendingAfter.Count,
			"xautoclaim_used": xautoclaimOK, "assert_pass": ok,
			"clock_basis": "wall (无 TTL 实验；miniredis ClockTTL=true 统一开启)",
		})
		if !ok {
			panic(fmt.Sprintf("exp2 round %d 断言失败: produced=%d read=%d pending=%d claimed=%d after=%d",
				r, produced, readUnacked, pending.Count, claimed, pendingAfter.Count))
		}
	}
}

// exp3：重放：XGROUP DESTROY 后 XGROUP CREATE … 0 从头重放全量 N 条。
func exp3(ctx context.Context, rdb *redis.Client, rawDir string, rounds int) {
	path := filepath.Join(rawDir, "exp3-replay.jsonl")
	for r := 1; r <= rounds; r++ {
		key := fmt.Sprintf("%s:e3r%d", streamKey, r)
		addInviteEvents(ctx, rdb, key, exp1N)
		start := time.Now()
		must(rdb.Do(ctx, "XGROUP", "DESTROY", key, group).Err())
		must(rdb.Do(ctx, "XGROUP", "CREATE", key, group, "0").Err())
		replayCount := 0
		for {
			res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group: group, Consumer: "replayer", Count: 20, Block: -1,
				Streams: []string{key, ">"},
			}).Result()
			if err == redis.Nil {
				break
			}
			must(err)
			for _, s := range res {
				for _, m := range s.Messages {
					replayCount++
					must(rdb.XAck(ctx, key, group, m.ID).Err())
				}
			}
		}
		dur := time.Since(start)
		ok := replayCount == exp1N
		appendJSONL(path, map[string]any{
			"exp": "exp3_replay", "round": r, "replayed": replayCount,
			"duration_ms": float64(dur.Microseconds()) / 1000.0,
			"assert_pass": ok,
			"clock_basis": "wall (无 TTL 实验；miniredis ClockTTL=true 统一开启)",
		})
		if !ok {
			panic(fmt.Sprintf("exp3 round %d 断言失败: replayed=%d expect=%d", r, replayCount, exp1N))
		}
	}
}

func main() {
	rawDir := "raw"
	must(os.MkdirAll(rawDir, 0755))
	mr, rdb := newRedis()
	defer mr.Close()
	ctx := context.Background()
	cfg := map[string]any{
		"measured_at":        time.Now().Format(time.RFC3339),
		"go_mod_go":          "1.26.0",
		"go_toolchain":       "go1.27.3 windows/amd64",
		"go_redis":           "github.com/redis/go-redis/v9 v9.24.1",
		"miniredis":          "github.com/alicebob/miniredis/v2 v2.41.0",
		"golang_x_sync":      "golang.org/x/sync v0.22.0 (errgroup)",
		"clock_basis":        "miniredis ClockTTL(true) 统一开启；全部实验无 TTL，时延均为真实挂钟",
		"exp4_load":          "100 任务 × cpuBusy 2ms 轻量 CPU 忙转（非 sleep），轮次 3/档",
		"exp5_load":          "100 任务 × cpuBusyCtx 5ms（0.5ms 切片可打断），W=8，预算 20ms，轮次 3",
		"stream_payload口径": "邀请成员领域事件 JSON（member.invited，教学口径，非冻结 tag 仓内文件）",
	}
	b, _ := json.Marshal(cfg)
	must(os.WriteFile(filepath.Join(rawDir, "run-config.json"), append(b, '\n'), 0644))

	exp1(ctx, rdb, rawDir, 5)
	exp2(ctx, rdb, rawDir, 3)
	exp3(ctx, rdb, rawDir, 5)
	exp4(rawDir, 3)
	exp5run(rawDir, 3)
	fmt.Println("ALL EXPERIMENTS DONE")
}
