package main

// bench.go — 实验 1（两级命中率同口径，对齐 ch20 单级基线）与实验 1b（三层耗时画像）。
// 全部真实跑、逐轮留痕 raw/（JSONL 程序直写，禁手抄）；耗时只记 avg 原值（µs，三位小数），
// median/P95 禁记（ch20 同纪律）。
// 对照基线（ch20 verify 判例值，两代口径同机同法）：单级命中率 99.0% /
// avg_cache_hit=47.647µs / avg_miss_source=185.120µs。

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	hitReadsPerRound = 200
	hitRounds        = 10
	profileIters     = 200
	loadSeed         = 42
)

func round3(x float64) float64 { return math.Round(x*1000) / 1000 }

func usOf(d time.Duration) float64 { return round3(float64(d.Nanoseconds()) / 1000.0) }

type jsonlWriter struct{ f *os.File }

func newJSONL(path string) (*jsonlWriter, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &jsonlWriter{f: f}, nil
}

func (w *jsonlWriter) emit(v any) {
	buf, _ := json.Marshal(v)
	w.f.Write(append(buf, '\n'))
}

func (w *jsonlWriter) close() { w.f.Close() }

func linesOf(b []byte) []string {
	var out []string
	start := 0
	for i, c := range b {
		if c == '\n' {
			if i > start {
				out = append(out, string(b[start:i]))
			}
			start = i + 1
		}
	}
	if start < len(b) {
		out = append(out, string(b[start:]))
	}
	return out
}

// countingStore 回源计数替身：包真实 Store，只数 RoleGrant 次数（击穿/穿透断言用）。
type countingStore struct {
	inner GrantStore
	calls atomic.Int64
}

func (c *countingStore) RoleGrant(ctx context.Context, tenantID, roleID string) ([]string, time.Time, error) {
	c.calls.Add(1)
	return c.inner.RoleGrant(ctx, tenantID, roleID)
}

func (c *countingStore) SetRoleMenus(ctx context.Context, roleID string, menuIDs []string) error {
	return c.inner.SetRoleMenus(ctx, roleID, menuIDs)
}

func (c *countingStore) count() int64 { return c.calls.Load() }

// userSlotUsernames 负载模型（ch20 bench.go 逐字承接）：每租户 usersPerT 个用户槽，
// 槽 u 映射本租户角色 u%rolesPerT。共享键负载：不同用户读同一批角色键。
func userSlotUsernames() [][2]int { // [tenant][role]
	slots := make([][2]int, 0, tenantN*usersPerT)
	for t := 0; t < tenantN; t++ {
		for u := 0; u < usersPerT; u++ {
			slots = append(slots, [2]int{t, u % rolesPerT})
		}
	}
	return slots
}

// layerOf 段二b 实测辅助（不进正文清单）：读前判读 L1 是否持有该键。
// Peek 不动 LRU 淘汰序；l1Neg 命中亦归 L1 层供给。返回 "" 表示 L1 无键（读将走 L2/回源）。
func layerOf(m *TwoLevelCache, key string) string {
	if _, ok := m.l1Pos.Peek(key); ok {
		return "l1"
	}
	if _, ok := m.l1Neg.Peek(key); ok {
		return "l1neg"
	}
	return ""
}

// Exp1 两级命中率实测：200 读/轮 × 10 轮，共享键负载，两级链 L1→L2→回源。
// 逐轮命中数 + 逐轮均值耗时三值分记（L1 命中/L2 命中/回源）。
// 注意：Get 返回值 hit=true 覆盖 L1 与 L2 两层，层归属用 layerOf 读前判读
// （逐读串行，判读与读之间无并发干扰）。
func Exp1(ctx context.Context, rdb *redis.Client, db GrantStore, rawDir string) (string, error) {
	w, err := newJSONL(rawDir + "/p01-exp1-hit-rate.jsonl")
	if err != nil {
		return "", err
	}
	defer w.close()

	m := NewTwoLevelCache(rdb, db, rand.New(rand.NewSource(loadSeed)))
	slots := userSlotUsernames()
	rng := rand.New(rand.NewSource(loadSeed))

	for round := 1; round <= hitRounds; round++ {
		var l1N, l2N, srcN int
		var l1Tot, l2Tot, srcTot time.Duration
		for i := 0; i < hitReadsPerRound; i++ {
			slot := slots[rng.Intn(len(slots))]
			tenantID := tenantUUID(slot[0])
			roleID := roleUUID(slot[0], slot[1])
			key := roleMenusKey(tenantID, roleID)
			layer := layerOf(m, key) // 读前判读（在计时段外）
			t0 := time.Now()
			_, hit, err := m.Get(ctx, tenantID, roleID)
			d := time.Since(t0)
			if err != nil {
				return "", fmt.Errorf("exp1 round %d op %d: %w", round, i, err)
			}
			switch {
			case !hit: // 双 miss 回源（含 singleflight 共享批次）
				srcN++
				srcTot += d
			case layer == "l1" || layer == "l1neg":
				l1N++
				l1Tot += d
			default:
				l2N++
				l2Tot += d
			}
		}
		rec := map[string]any{
			"round":            round,
			"reads":            hitReadsPerRound,
			"l1_hits":          l1N,
			"l2_hits":          l2N,
			"source_loads":     srcN,
			"hit_rate":         fmt.Sprintf("%d/%d", l1N+l2N, hitReadsPerRound),
			"avg_all_read_us":  usOf((l1Tot + l2Tot + srcTot) / time.Duration(hitReadsPerRound)),
			"avg_l1_hit_us":    avgOrZero(l1N, l1Tot),
			"avg_l2_hit_us":    avgOrZero(l2N, l2Tot),
			"avg_source_us":    avgOrZero(srcN, srcTot),
		}
		w.emit(rec)
	}
	return summarizeExp1(rawDir + "/p01-exp1-hit-rate.jsonl")
}

func avgOrZero(n int, tot time.Duration) float64 {
	if n == 0 {
		return 0
	}
	return usOf(tot / time.Duration(n))
}

func summarizeExp1(path string) (string, error) {
	type rec struct {
		Round        int     `json:"round"`
		L1Hits       int     `json:"l1_hits"`
		L2Hits       int     `json:"l2_hits"`
		SourceLoads  int     `json:"source_loads"`
		AvgL1HitUs   float64 `json:"avg_l1_hit_us"`
		AvgL2HitUs   float64 `json:"avg_l2_hit_us"`
		AvgSourceUs  float64 `json:"avg_source_us"`
		AvgAllReadUs float64 `json:"avg_all_read_us"`
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var totalL1, totalL2, totalSrc, totalReads int
	var l1Sum, l2Sum, srcSum, allSum float64
	n := 0
	for _, line := range linesOf(data) {
		var r rec
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return "", err
		}
		totalL1 += r.L1Hits
		totalL2 += r.L2Hits
		totalSrc += r.SourceLoads
		totalReads += r.L1Hits + r.L2Hits + r.SourceLoads
		if r.L1Hits > 0 {
			l1Sum += r.AvgL1HitUs
		}
		if r.L2Hits > 0 {
			l2Sum += r.AvgL2HitUs
		}
		if r.SourceLoads > 0 {
			srcSum += r.AvgSourceUs
		}
		allSum += r.AvgAllReadUs
		n++
	}
	hitTotal := totalL1 + totalL2
	return fmt.Sprintf(
		"exp1: 总读=%d 命中=%d(L1=%d L2=%d) 回源=%d 总命中率=%.1f%% | avg_l1_hit=%.3fµs avg_l2_hit=%.3fµs avg_source=%.3fµs avg_all=%.3fµs (rounds=%d) [对照基线 ch20 单级: 99.0%% / 47.647µs / 185.120µs 同机同法]",
		totalReads, hitTotal, totalL1, totalL2, totalSrc,
		float64(hitTotal)/float64(totalReads)*100,
		l1Sum/float64(n), l2Sum/float64(n), srcSum/float64(n), allSum/float64(n), n), nil
}

// Exp1b 三层耗时画像（ch20 Exp4 形态扩展到两级）：L1 纯命中 / L2 命中(含回填 L1) /
// 双 miss 回源(含双层回填) 三路径逐字 µs。L2 命中路径以 Remove L1 条目模拟 L1 已淘汰
// （容量淘汰的真实形态），回源路径再加 L2 DEL。
func Exp1b(ctx context.Context, rdb *redis.Client, db GrantStore, rawDir string) (string, error) {
	w, err := newJSONL(rawDir + "/p02-exp1b-layer-profile.jsonl")
	if err != nil {
		return "", err
	}
	defer w.close()

	m := NewTwoLevelCache(rdb, db, rand.New(rand.NewSource(loadSeed)))
	roles := make([][2]int, 0, tenantN*rolesPerT)
	for t := 0; t < tenantN; t++ {
		for r := 0; r < rolesPerT; r++ {
			roles = append(roles, [2]int{t, r})
			if _, _, err := m.Get(ctx, tenantUUID(t), roleUUID(t, r)); err != nil {
				return "", err
			}
		}
	}

	var l1Tot, l2Tot, srcTot time.Duration
	for i := 0; i < profileIters; i++ {
		slot := roles[i%len(roles)]
		tenantID := tenantUUID(slot[0])
		roleID := roleUUID(slot[0], slot[1])
		key := roleMenusKey(tenantID, roleID)

		// L1 纯命中（键三层皆热）
		t0 := time.Now()
		if _, hit, err := m.Get(ctx, tenantID, roleID); err != nil || !hit {
			return "", fmt.Errorf("exp1b iter %d: 预期 L1 hit, hit=%v err=%v", i, hit, err)
		}
		l1Tot += time.Since(t0)

		// L2 命中（摘 L1 条目模拟 L1 已淘汰 → 读走 L2 并回填）
		m.l1Pos.Remove(key)
		t1 := time.Now()
		if _, hit, err := m.Get(ctx, tenantID, roleID); err != nil || !hit {
			return "", fmt.Errorf("exp1b iter %d: 预期 L2 hit, hit=%v err=%v", i, hit, err)
		}
		l2Tot += time.Since(t1)

		// 双 miss 回源（再摘 L1 + DEL L2 → 回源+双层回填）
		m.l1Pos.Remove(key)
		if err := rdb.Del(ctx, key).Err(); err != nil {
			return "", err
		}
		t2 := time.Now()
		if _, hit, err := m.Get(ctx, tenantID, roleID); err != nil || hit {
			return "", fmt.Errorf("exp1b iter %d: 预期 miss 回源, hit=%v err=%v", i, hit, err)
		}
		srcTot += time.Since(t2)
	}
	rec := map[string]any{
		"iters":              profileIters,
		"avg_l1_hit_us":      usOf(l1Tot / time.Duration(profileIters)),
		"avg_l2_hit_us":      usOf(l2Tot / time.Duration(profileIters)),
		"avg_source_us":      usOf(srcTot / time.Duration(profileIters)),
	}
	w.emit(rec)
	return fmt.Sprintf("exp1b: avg_l1_hit=%.3fµs avg_l2_hit=%.3fµs avg_source=%.3fµs (iters=%d)",
		rec["avg_l1_hit_us"], rec["avg_l2_hit_us"], rec["avg_source_us"], profileIters), nil
}

// concurrentGet 并发读一键：并发度 n，返回全员 (payload, hit, 逐个耗时, 逐个 err)。
// 用 barrier 保证 N 个读在同一瞬间发出（击穿/穿透实测口径：热键过期瞬间 /
// 不存在键并发打点）。err 的裁决归调用方（击穿期望全 nil；穿透期望全 ErrNotFound）。
func concurrentGet(m *TwoLevelCache, tenantID, roleID string, n int) ([]*GrantPayload, []bool, []time.Duration, []error) {
	start := make(chan struct{})
	var wg sync.WaitGroup
	payloads := make([]*GrantPayload, n)
	hits := make([]bool, n)
	durs := make([]time.Duration, n)
	errs := make([]error, n)
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			t0 := time.Now()
			p, hit, err := m.Get(context.Background(), tenantID, roleID)
			durs[i] = time.Since(t0)
			payloads[i], hits[i], errs[i] = p, hit, err
		}(i)
	}
	close(start)
	wg.Wait()
	return payloads, hits, durs, errs
}
