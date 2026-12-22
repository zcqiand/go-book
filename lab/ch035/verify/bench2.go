package main

// bench2.go — 实验 2（一致性窗口）：
//   2A: ch20 三口径 a/b/c 在 L2 面复测（L2 平面纯观察，不经 manager 读、不涉 L1）：
//       a=写后 DEL TTL60s / b=FastForward TTL60s 独立实例(默认虚拟时钟，只随 FF 前进) /
//       c=TTL5s 真实挂钟独立实例 ClockTTL(true)，200ms 步进。
//       （miniredis 时钟语义判例：ClockTTL(true)=TTL 随真实挂钟递减；默认=TTL 只随
//         FastForward 递减。三口径各用独立实例，互不串钟——ch20 判例复用+铁律。）
//   2B: L1 新量纲（本章一致性窗口主读数）=写链(写库+L2 DEL)后 L1 陈旧供给窗口实测，
//       真实挂钟，逐轮原值，均值+最大。
// 每轮先把 L2 键重 SET 满 TTL（模拟「刚回填」最坏情形）。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

const (
	winRounds   = 10
	pollStep    = 200 * time.Millisecond
	windowGuard = 12 * time.Second // c 口径轮守卫上限
	l1WinGuard  = 45 * time.Second // L1 新量纲轮守卫上限（L1 TTL=30s）
)

// l2EnvelopeOf 读 L2 平面原始封套（不经 manager；观察面纯净）。
func l2EnvelopeOf(ctx context.Context, rdb *redis.Client, key string) (*l2Envelope, bool, error) {
	raw, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var env l2Envelope
	if e := json.Unmarshal([]byte(raw), &env); e != nil {
		return nil, false, e
	}
	return &env, true, nil
}

// seedOldEnvelope 把旧值封套以指定 TTL 直写 L2（模拟刚回填满 TTL 的最坏情形）。
func seedOldEnvelope(ctx context.Context, rdb *redis.Client, key string, p *GrantPayload, ttl time.Duration) error {
	buf, err := json.Marshal(&l2Envelope{Payload: p})
	if err != nil {
		return err
	}
	return rdb.Set(ctx, key, buf, ttl).Err()
}

// Exp2 一致性窗口·L2 面三口径复测（a/b/c × winRounds 轮）。
func Exp2(ctx context.Context, db GrantStore, rawDir string) (string, error) {
	w, err := newJSONL(rawDir + "/p03-exp2-l2-plane-window.jsonl")
	if err != nil {
		return "", err
	}
	defer w.close()

	modes := []struct {
		name      string
		ttl       time.Duration
		clock     string // "ff" = 默认虚拟时钟(FastForward) / "wall" = ClockTTL(true)
	}{
		{"a_write_then_del_l2", 60 * time.Second, "wall"},
		{"b_ttl60s_no_del_ffclock_l2", 60 * time.Second, "ff"},
		{"c_ttl5s_no_del_wallclock_l2", 5 * time.Second, "wall"},
	}
	roundIdx := 0
	for _, m := range modes {
		// 三口径独立实例，互不串钟（b=FF 虚拟时钟；a/c=ClockTTL(true) 挂钟）
		modeMR, err := miniredis.Run()
		if err != nil {
			return "", err
		}
		if m.clock == "wall" {
			modeMR.ClockTTL(true)
		}
		rdb := redis.NewClient(&redis.Options{Addr: modeMR.Addr()})

		for r := 0; r < winRounds; r++ {
			roundIdx++
			t := r % tenantN
			ro := r % rolesPerT
			tenantID := tenantUUID(t)
			roleID := roleUUID(t, ro)
			key := roleMenusKey(tenantID, roleID)

			// 1) 旧值（回源直查 DB 得当前授权集）
			oldMenus, oldUpdAt, err := db.RoleGrant(ctx, tenantID, roleID)
			if err != nil {
				return "", err
			}
			old := &GrantPayload{
				RoleID: roleID, TenantID: tenantID, MenuIDs: oldMenus,
				UpdatedAt: oldUpdAt.UTC().Format(time.RFC3339Nano),
			}
			if err := seedOldEnvelope(ctx, rdb, key, old, m.ttl); err != nil {
				return "", err
			}

			// 2) DB 写路径：换成另一签名菜单集（updated_at 随之 touch）
			newSig := (sigOfRole(t, ro) + 1) % sigN
			newIDs := make([]string, 0, 4)
			for _, mi := range sigMenus(newSig) {
				newIDs = append(newIDs, menuUUID(mi))
			}
			if err := db.SetRoleMenus(ctx, roleID, newIDs); err != nil {
				return "", err
			}
			tCommit := time.Now()

			// 3) 窗口：L2 平面持续供旧值（或键仍在）直到失效
			var window time.Duration
			var ffs float64
			staleGone := false
			if m.name == "a_write_then_del_l2" {
				// a 口径：写后精确 DEL——L2 平面应立即不再供旧值
				if err := rdb.Del(ctx, key).Err(); err != nil {
					return "", err
				}
				env, exists, err := l2EnvelopeOf(ctx, rdb, key)
				if err != nil {
					return "", err
				}
				if exists && env.Payload != nil && env.Payload.UpdatedAt == old.UpdatedAt {
					return "", fmt.Errorf("a 口径 round %d DEL 后 L2 仍供旧值", roundIdx)
				}
				window = time.Since(tCommit)
				staleGone = true
			} else if m.clock == "ff" {
				// b 口径：虚拟时钟 1s 步进推进，直到键过期消失
				for modeMR.Exists(key) {
					modeMR.FastForward(1 * time.Second)
					ffs++
					if ffs > 120 {
						return "", fmt.Errorf("b 口径 round %d 超守卫", roundIdx)
					}
				}
				window = time.Duration(ffs * float64(time.Second))
				staleGone = true
			} else {
				// c 口径：真实挂钟 200ms 步进轮询，直到键过期消失
				for {
					_, exists, err := l2EnvelopeOf(ctx, rdb, key)
					if err != nil {
						return "", err
					}
					if !exists {
						staleGone = true
						break
					}
					time.Sleep(pollStep)
					if time.Since(tCommit) > windowGuard {
						ttlRemain, _ := rdb.TTL(ctx, key).Result()
						return "", fmt.Errorf("c 口径 round %d 超守卫: ttl残留=%v", roundIdx, ttlRemain)
					}
				}
				window = time.Since(tCommit)
			}
			w.emit(map[string]any{
				"mode": m.name, "round": r + 1, "window_ms": round3(float64(window.Nanoseconds()) / 1e6),
				"ff_seconds":   ffs,
				"stale_gone":   staleGone,
				"clock_basis":  modeMRName(m.clock),
			})
			// 恢复该角色原菜单集（下轮复用同角色池）
			if err := db.SetRoleMenus(ctx, roleID, oldMenus); err != nil {
				return "", err
			}
			if m.clock == "ff" {
				modeMR.FastForward(24 * time.Hour) // FF 实例时钟手动推进清 TTL 残留
			} else {
				rdb.Del(ctx, key) // 挂钟实例直接清键
			}
		}
		rdb.Close()
		modeMR.Close()
	}
	return summarizeExp2(rawDir + "/p03-exp2-l2-plane-window.jsonl")
}

func modeMRName(clock string) string {
	if clock == "ff" {
		return "miniredis-simulated-clock"
	}
	return "wall-clock"
}

func summarizeExp2(path string) (string, error) {
	type rec struct {
		Mode     string  `json:"mode"`
		WindowMs float64 `json:"window_ms"`
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	agg := map[string]*[2]float64{} // mode → [sum, max]
	counts := map[string]int{}
	var order []string
	for _, line := range linesOf(data) {
		var r rec
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return "", err
		}
		if _, ok := agg[r.Mode]; !ok {
			agg[r.Mode] = &[2]float64{}
			order = append(order, r.Mode)
		}
		agg[r.Mode][0] += r.WindowMs
		if r.WindowMs > agg[r.Mode][1] {
			agg[r.Mode][1] = r.WindowMs
		}
		counts[r.Mode]++
	}
	out := "exp2(L2面复测):"
	for _, m := range order {
		out += fmt.Sprintf(" %s avg=%.3fms max=%.3fms(n=%d);", m, agg[m][0]/float64(counts[m]), agg[m][1], counts[m])
	}
	return out, nil
}

// Exp2L1 一致性窗口·L1 新量纲（本章主读数）：写链（写库+L2 DEL）后，
// L1 陈旧供给窗口实测。真实挂钟，逐轮原值，均值+最大。
// 预裁机制：WriteMenus 不碰 L1 → L1 供旧值直至自身 TTL(30s) 到期，
// 随后 L2 miss → 回源新值。窗口宽度≈L1 TTL（写时刷新形态：从 L1 Add 起算）。
func Exp2L1(ctx context.Context, db GrantStore, rawDir string) (string, error) {
	w, err := newJSONL(rawDir + "/p04-exp2-l1-stale-window.jsonl")
	if err != nil {
		return "", err
	}
	defer w.close()

	// L1 窗口全程真实挂钟：独立实例 ClockTTL(true)（与 c 口径同钟基）
	mr, err := miniredis.Run()
	if err != nil {
		return "", err
	}
	defer mr.Close()
	mr.ClockTTL(true)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	for r := 0; r < winRounds; r++ {
		t := r % tenantN
		ro := r % rolesPerT
		tenantID := tenantUUID(t)
		roleID := roleUUID(t, ro)
		key := roleMenusKey(tenantID, roleID)

		// 每轮全新 manager（L1 冷起点，保证窗口从本轮 L1 Add 起算）
		m := NewTwoLevelCache(rdb, db, nil)

		// 1) 冷读回源：L1+L2 双回填
		oldP, hit, err := m.Get(ctx, tenantID, roleID)
		if err != nil || hit {
			return "", fmt.Errorf("L1 窗口 round %d: 首读应回源, hit=%v err=%v", r+1, hit, err)
		}
		oldMenus := oldP.MenuIDs

		// 2) L2 键重 SET 满 TTL（模拟刚回填最坏情形）
		if err := seedOldEnvelope(ctx, rdb, key, oldP, l2TTLBase); err != nil {
			return "", err
		}
		// 3) 再读一次：L2 命中 → L1 Add 时刻≈now（写时刷新，窗口起点锚定）
		if _, hit, err := m.Get(ctx, tenantID, roleID); err != nil || !hit {
			return "", fmt.Errorf("L1 窗口 round %d: 二读应 L2 命中, hit=%v err=%v", r+1, hit, err)
		}

		// 4) 写链：写库 + L2 DEL（L1 刻意不动——预裁设计）
		newSig := (sigOfRole(t, ro) + 1) % sigN
		newIDs := make([]string, 0, 4)
		for _, mi := range sigMenus(newSig) {
			newIDs = append(newIDs, menuUUID(mi))
		}
		if err := m.WriteMenus(ctx, tenantID, roleID, newIDs); err != nil {
			return "", err
		}
		tCommit := time.Now()

		// 5) 窗口：L1 持续供旧值，直到 L1 TTL 到期 → L2 miss → 回源新值
		var window time.Duration
		for {
			p, _, err := m.Get(ctx, tenantID, roleID)
			if err != nil {
				return "", err
			}
			if p.UpdatedAt != oldP.UpdatedAt {
				window = time.Since(tCommit)
				break
			}
			time.Sleep(pollStep)
			if time.Since(tCommit) > l1WinGuard {
				return "", fmt.Errorf("L1 窗口 round %d 超守卫 %.0fs（L1 TTL=%v）",
					r+1, l1WinGuard.Seconds(), l1TTL)
			}
		}
		w.emit(map[string]any{
			"round": r + 1,
			"window_ms": round3(float64(window.Nanoseconds()) / 1e6),
			"stale_gone": true,
			"clock_basis": "wall-clock",
			"l1_ttl_s": l1TTL.Seconds(),
		})
		// 恢复原菜单集，清键（下轮新实例）
		if err := db.SetRoleMenus(ctx, roleID, oldMenus); err != nil {
			return "", err
		}
		rdb.Del(ctx, key)
	}
	return summarizeL1Window(rawDir + "/p04-exp2-l1-stale-window.jsonl")
}

func summarizeL1Window(path string) (string, error) {
	type rec struct {
		Round    int     `json:"round"`
		WindowMs float64 `json:"window_ms"`
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var sum, max float64
	n := 0
	for _, line := range linesOf(data) {
		var r rec
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return "", err
		}
		sum += r.WindowMs
		if r.WindowMs > max {
			max = r.WindowMs
		}
		n++
	}
	return fmt.Sprintf("exp2(L1新量纲): 陈旧供给窗口 avg=%.3fms max=%.3fms (rounds=%d, L1 TTL=%.0fs, 真实挂钟)",
		sum/float64(n), max, n, l1TTL.Seconds()), nil
}
