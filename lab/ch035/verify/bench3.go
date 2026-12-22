package main

// bench3.go — 实验 3（击穿）/ 实验 4（穿透）/ 实验 5（雪崩）。
//   击穿：热键过期瞬间 N=100 并发读 → 回源次数断言=1（singleflight 合并）+
//         并发行耗时画像（首位/末位分记）。
//   穿透：不存在键 N=100 并发 + 序贯两态 → DB 查询次数=1 + 哨兵缓存命中验证
//         （后续读零回源）+ 哨兵 TTL 实读。
//   雪崩：同 TTL 100 键 vs 抖动 TTL 100 键两态 → 过期时间分布
//         （max-min 展宽 + 同刻过期键数对照）；抖动用可注入确定性 rand 源。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

const (
	burstConcurrency = 100
	burstRounds      = 5
	peneSeqReads     = 200
	avalanceKeys     = 100
)

// Exp3 击穿实测：热键（L1+L2 双层皆热）整体过期瞬间，100 并发读 →
// singleflight 合并回源恰好 1 次；全员同值同 hit=false；首位/末位耗时分记。
// 过期模拟：摘 L1 条目（容量淘汰同形态）+ miniredis FF 推进越过 L2 TTL（60~70s，
// FF 80s 全覆盖）——虚拟时钟实例独立，不与他口径串钟。
func Exp3(ctx context.Context, db GrantStore, rawDir string) (string, error) {
	w, err := newJSONL(rawDir + "/p05-exp3-breakdown.jsonl")
	if err != nil {
		return "", err
	}
	defer w.close()

	tenantID := tenantUUID(0)
	roleID := roleUUID(0, 0)
	key := roleMenusKey(tenantID, roleID)

	for round := 1; round <= burstRounds; round++ {
		mr, err := miniredis.Run()
		if err != nil {
			return "", err
		}
		rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
		cs := &countingStore{inner: db}
		m := NewTwoLevelCache(rdb, cs, rand.New(rand.NewSource(loadSeed)))

		// 预热：回源回填双层
		if _, _, err := m.Get(ctx, tenantID, roleID); err != nil {
			return "", err
		}
		baseCalls := cs.count()

		// 热键过期瞬间：L1 摘除 + L2 FF 越过 TTL 上界
		m.l1Pos.Remove(key)
		mr.FastForward(80 * time.Second)

		// 100 并发同瞬间读
		payloads, hits, durs, errs := concurrentGet(m, tenantID, roleID, burstConcurrency)
		for i := range errs {
			if errs[i] != nil {
				return "", fmt.Errorf("击穿 round %d 并发读 %d 报错: %w", round, i, errs[i])
			}
		}
		calls := cs.count() - baseCalls

		// 断言：回源恰好 1 次 + 全员同值 + 全员处于回源批次(hit=false)
		pass := calls == 1
		sameVal := true
		for i := 0; i < burstConcurrency; i++ {
			if hits[i] {
				pass = false
			}
			if payloads[i].UpdatedAt != payloads[0].UpdatedAt {
				sameVal = false
			}
		}
		if calls != 1 {
			return "", fmt.Errorf("击穿 round %d: 回源次数=%d 期望 1", round, calls)
		}
		if !sameVal {
			return "", fmt.Errorf("击穿 round %d: 并发读结果不一致", round)
		}

		// 耗时画像：首位/末位分记 + 均值
		var tot time.Duration
		first, last := durs[0], durs[0]
		for _, d := range durs {
			tot += d
			if d < first {
				first = d
			}
			if d > last {
				last = d
			}
		}
		w.emit(map[string]any{
			"round":          round,
			"concurrency":    burstConcurrency,
			"source_calls":   calls,
			"assert_pass":    pass,
			"all_same_value": sameVal,
			"first_us":       usOf(first),
			"last_us":        usOf(last),
			"avg_us":         usOf(tot / time.Duration(burstConcurrency)),
		})
		rdb.Close()
		mr.Close()
	}
	sum, err := summarizeBurst(rawDir + "/p05-exp3-breakdown.jsonl")
	if err != nil {
		return "", err
	}
	return sum, nil
}

func summarizeBurst(path string) (string, error) {
	type rec struct {
		Round    int64   `json:"round"`
		SourceCall int64 `json:"source_calls"`
		FirstUs  float64 `json:"first_us"`
		LastUs   float64 `json:"last_us"`
		AvgUs    float64 `json:"avg_us"`
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var sumF, sumL, sumA float64
	n := 0
	for _, line := range linesOf(data) {
		var r rec
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return "", err
		}
		if r.SourceCall != 1 {
			return "", fmt.Errorf("击穿汇总: round %d 回源次数=%d ≠ 1", r.Round, r.SourceCall)
		}
		sumF += r.FirstUs
		sumL += r.LastUs
		sumA += r.AvgUs
		n++
	}
	return fmt.Sprintf("exp3(击穿): %d 轮 × N=%d 并发全合并为 1 次回源(singleflight) | 首位 avg=%.3fµs 末位 avg=%.3fµs 行均 avg=%.3fµs",
		n, burstConcurrency, sumF/float64(n), sumL/float64(n), sumA/float64(n)), nil
}

// Exp4 穿透实测：不存在键（合法 UUID 形态、不在种子集）并发 100 读 + 序贯 200 读两态：
// DB 查询次数恒=1；哨兵（L2 封套 Negative 位+L1 负层）命中验证；哨兵 TTL 实读。
func Exp4(ctx context.Context, db GrantStore, rawDir string) (string, error) {
	w, err := newJSONL(rawDir + "/p06-exp4-penetration.jsonl")
	if err != nil {
		return "", err
	}
	defer w.close()

	// 哨兵 TTL=5s 真实挂钟语义：独立实例 ClockTTL(true)
	mr, err := miniredis.Run()
	if err != nil {
		return "", err
	}
	defer mr.Close()
	mr.ClockTTL(true)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	cs := &countingStore{inner: db}
	m := NewTwoLevelCache(rdb, cs, rand.New(rand.NewSource(loadSeed)))
	tenantID := tenantUUID(0)
	roleID := missingRoleUUID
	key := roleMenusKey(tenantID, roleID)

	// 态一：并发 100 读（双 miss → singleflight 合并判空一次）。
	// 断言口径：DB 查询恒=1；全员 err=ErrNotFound。hit 归属分记：
	//   hit=false=回源共享批次（singleflight 首批）；
	//   hit=true =哨兵命中（首批回填后到达的读，穿透防护已生效——合法形态，非失败）。
	_, hits, durs, errs := concurrentGet(m, tenantID, roleID, burstConcurrency)
	srcBatch, sentinelHit := 0, 0
	for i := range errs {
		if !errors.Is(errs[i], ErrNotFound) {
			return "", fmt.Errorf("穿透并发读 %d: 期望 ErrNotFound, got %v", i, errs[i])
		}
		if hits[i] {
			sentinelHit++
		} else {
			srcBatch++
		}
	}
	if srcBatch == 0 {
		return "", fmt.Errorf("穿透: 并发读无一处于回源批次（singleflight 首批缺失）")
	}
	concCalls := cs.count()
	var tot time.Duration
	for _, d := range durs {
		tot += d
	}

	// 态二：序贯 200 读（L1 负层命中，零回源）
	// 哨兵命中三态口径（manager.Get 语义面）：payload=nil hit=true err=ErrNotFound
	seqHit := 0
	for i := 0; i < peneSeqReads; i++ {
		_, hit, err := m.Get(ctx, tenantID, roleID)
		if !errors.Is(err, ErrNotFound) || !hit {
			return "", fmt.Errorf("穿透序贯读 %d: 应哨兵命中(hit=true err=ErrNotFound), hit=%v err=%v", i, hit, err)
		}
		seqHit++
	}
	seqCalls := cs.count() - concCalls

	// 哨兵验证：L1 负层持有 + L2 封套 Negative 位（不经 manager 直读）
	negHeld := layerOf(m, key) == "l1neg"
	env, l2Has, err := l2EnvelopeOf(ctx, rdb, key)
	if err != nil {
		return "", err
	}
	if !negHeld || !l2Has || env == nil || !env.Negative {
		return "", fmt.Errorf("哨兵验证失败: l1neg=%v l2存在=%v negative位=%v", negHeld, l2Has, env != nil && env.Negative)
	}

	// 哨兵 TTL 实读（真实挂钟口径）
	ttlRemain, err := rdb.TTL(ctx, key).Result()
	if err != nil {
		return "", err
	}
	w.emit(map[string]any{
		"concurrency":          burstConcurrency,
		"concurrent_reads":     burstConcurrency,
		"db_calls_concurrent":  concCalls,
		"assert_db_calls_eq_1": concCalls == 1,
		"source_batch_reads":   srcBatch,
		"sentinel_hit_reads":   sentinelHit,
		"avg_concurrent_us":    usOf(tot / time.Duration(burstConcurrency)),
		"sequential_reads":     peneSeqReads,
		"seq_cache_hits":       seqHit,
		"db_calls_sequential":  seqCalls,
		"l1_negative_held":     negHeld,
		"l2_sentinel_negative": env.Negative,
		"sentinel_ttl_read_s":  round3(ttlRemain.Seconds()),
		"sentinel_ttl_const_s": negativeTTL.Seconds(),
		"assert_pass":          concCalls == 1 && seqCalls == 0 && seqHit == peneSeqReads && negHeld && env.Negative,
	})
	if concCalls != 1 {
		return "", fmt.Errorf("穿透: 并发 DB 查询=%d 期望 1", concCalls)
	}
	if seqCalls != 0 {
		return "", fmt.Errorf("穿透: 序贯段出现额外回源 %d 次", seqCalls)
	}
	return fmt.Sprintf("exp4(穿透): 并发 N=%d DB 查询=1(singleflight 合并判空; 回源批次=%d 哨兵命中=%d 分记) + 序贯 %d 读零回源(哨兵命中) | 哨兵 TTL 实读=%.3fs(常量 %.0fs, 挂钟口径)",
		burstConcurrency, srcBatch, sentinelHit, peneSeqReads, round3(ttlRemain.Seconds()), negativeTTL.Seconds()), nil
}

// Exp5 雪崩实测：同 TTL 100 键 vs 抖动 TTL 100 键两态 → 过期时间分布。
// 抖动用可注入确定性 rand 源（NewSource(42)），两态分布可复现可对账。
// 时钟：miniredis 默认虚拟时钟 + FF 1s 步进推进至 100s，逐键记过期时刻。
func Exp5(ctx context.Context, rawDir string) (string, error) {
	w, err := newJSONL(rawDir + "/p07-exp5-avalanche.jsonl")
	if err != nil {
		return "", err
	}
	defer w.close()

	type keyTTL struct {
		key      string
		ttl      time.Duration
		expiryFF float64 // 过期时的 FF 推进量（秒）
	}

	runState := func(state string, ttl func(i int) time.Duration) ([]keyTTL, error) {
		mr, err := miniredis.Run()
		if err != nil {
			return nil, err
		}
		defer mr.Close()
		rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
		defer rdb.Close()

		keys := make([]keyTTL, avalanceKeys)
		for i := 0; i < avalanceKeys; i++ {
			k := fmt.Sprintf("rbac:bench:avalanche:%s:%03d", state, i)
			keys[i] = keyTTL{key: k, ttl: ttl(i)}
			if err := rdb.Set(ctx, k, "v", keys[i].ttl).Err(); err != nil {
				return nil, err
			}
			w.emit(map[string]any{
				"state": state, "key": k,
				"ttl_s": round3(keys[i].ttl.Seconds()),
			})
		}
		// FF 1s 步进推进，逐键记过期时刻
		for step := 1; step <= 100; step++ {
			mr.FastForward(1 * time.Second)
			for j := range keys {
				if keys[j].expiryFF == 0 && !mr.Exists(keys[j].key) {
					keys[j].expiryFF = float64(step)
				}
			}
			// 全部过期后提前收束
			done := true
			for j := range keys {
				if keys[j].expiryFF == 0 {
					done = false
					break
				}
			}
			if done {
				break
			}
		}
		for j := range keys {
			if keys[j].expiryFF == 0 {
				return nil, fmt.Errorf("雪崩 %s: 键 %s 在 100s FF 内未过期", state, keys[j].key)
			}
			w.emit(map[string]any{
				"state": state, "key": keys[j].key, "expiry_ff_s": keys[j].expiryFF,
			})
		}
		return keys, nil
	}

	// 态一：同 TTL（基值裸用，无抖动——雪崩原形态）
	sameKeys, err := runState("same", func(i int) time.Duration { return l2TTLBase })
	if err != nil {
		return "", err
	}
	// 态二：抖动 TTL（基值 + [0,10s) 确定性抖动——雪崩防护形态）
	jrng := rand.New(rand.NewSource(loadSeed)) // 可注入确定性源：全结果可复现
	jitterKeys, err := runState("jitter", func(i int) time.Duration {
		return jitterTTL(l2TTLBase, l2JitterSpread, jrng)
	})
	if err != nil {
		return "", err
	}

	distill := func(keys []keyTTL) (spread float64, maxSame int, firstMin float64) {
		minF, maxF := keys[0].expiryFF, keys[0].expiryFF
		counts := map[float64]int{}
		for _, k := range keys {
			if k.expiryFF < minF {
				minF = k.expiryFF
			}
			if k.expiryFF > maxF {
				maxF = k.expiryFF
			}
			counts[k.expiryFF]++
		}
		for _, c := range counts {
			if c > maxSame {
				maxSame = c
			}
		}
		return maxF - minF, maxSame, minF
	}
	sameSpread, sameMax, sameMin := distill(sameKeys)
	jitSpread, jitMax, jitMin := distill(jitterKeys)
	w.emit(map[string]any{
		"summary": true,
		"same_spread_s": sameSpread, "same_max_same_instant": sameMax, "same_first_expiry_s": sameMin,
		"jitter_spread_s": jitSpread, "jitter_max_same_instant": jitMax, "jitter_first_expiry_s": jitMin,
		"jitter_bounds_s": fmt.Sprintf("[%.0f,%.0f)", l2TTLBase.Seconds(), (l2TTLBase + l2JitterSpread).Seconds()),
	})
	return fmt.Sprintf("exp5(雪崩): 同TTL 展宽=%.0fs(首过期@%.0fs) 同刻过期峰值=%d 键 | 抖动TTL 展宽=%.0fs(首过期@%.0fs) 同刻过期峰值=%d 键(确定性源 seed=%d, 界 [%.0f,%.0f)s)",
		sameSpread, sameMin, sameMax, jitSpread, jitMin, jitMax, loadSeed, l2TTLBase.Seconds(), (l2TTLBase + l2JitterSpread).Seconds()), nil
}
