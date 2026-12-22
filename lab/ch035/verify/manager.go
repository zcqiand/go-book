package main

// manager.go — 两级缓存 manager（ch35 教学核心件，段二b 清单摘录对象）。
//
// 形态：L1 = golang-lru/v2 expirable（进程内，全局 TTL、惰性淘汰、零后台协程）
//       L2 = go-redis（单测走 miniredis 兼容实现；真机口径归段二b 实测）
// 读链：L1 → L2 → 回源（pgx 查 x029_ch035_verify 真实表）→ 双层回填。
// 写链：写库 + L2 DEL；L1 不动、等自身 TTL 到期。
//
// 失效设计预裁（编排层钉版，不可改）：
//   L2 DEL 之后 L1 仍可能供旧值直至 L1 TTL 到期——这个窗口宽度就是本章
//   一致性窗口的新量纲（段二b 实测对象）。管理器对窗口不做任何掩盖：
//   WriteMenus 不碰 L1，TestWriteChainL2DelL1StaleWindow 白盒复现这一点。
//
// Redis pub/sub 广播失效（ch30 先例）本工程不实做。注释级清单（仅说明取舍）：
//   1) 订阅端：go-redis Subscribe("rbac:invalidate")，回调里 L1 双层 Remove(key)；
//   2) 发布端：WriteMenus 提交后 PUBLISH "rbac:invalidate" <key>；
//   3) 消息形态：至少带完整分段键；重复投递对 L1.Remove 天然幂等；
//   4) 断线补偿：重连 Resubscribe 后全量清 L1（或带版本号比对）兜底，
//      否则断连窗口内的失效消息丢失会退化为「纯 TTL 等待」。
//   ——以上不构成实码；实做与否的取舍论证在正文，不在本工程。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

// TwoLevelCache 两级缓存管理器。
//   l1Pos 正向层 / l1Neg 负层（空值哨兵）：分两层各自持 TTL，见 cache.go l1NegTTL 注。
//   sf    singleflight 组：键维度的回源合并（击穿防护），同键并发只放一个进 DB。
type TwoLevelCache struct {
	l1Pos *expirable.LRU[string, *GrantPayload]
	l1Neg *expirable.LRU[string, struct{}]
	rdb   *redis.Client
	db    GrantStore
	rng   randSource
	sf    singleflight.Group
}

// NewTwoLevelCache 组装两级缓存。rng 可注入确定性源（测试）；nil 取真实时钟种子。
func NewTwoLevelCache(rdb *redis.Client, db GrantStore, rng randSource) *TwoLevelCache {
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	return &TwoLevelCache{
		l1Pos: expirable.NewLRU[string, *GrantPayload](l1Capacity, nil, l1TTL),
		l1Neg: expirable.NewLRU[string, struct{}](l1NegCapacity, nil, l1NegTTL),
		rdb:   rdb,
		db:    db,
		rng:   rng,
	}
}

// Get 两级读链。返回值口径（教学面，三态必读）：
//   payload != nil, hit=true,  err=nil        → 正向缓存命中（L1 或 L2，零回源）
//   payload == nil, hit=true,  err=ErrNotFound → 负缓存命中（穿透防护生效，零回源）
//   payload != nil, hit=false, err=nil        → 双 miss 回源（含 singleflight 共享批次）
func (m *TwoLevelCache) Get(ctx context.Context, tenantID, roleID string) (*GrantPayload, bool, error) {
	key := roleMenusKey(tenantID, roleID)

	// L1 正向命中
	if p, ok := m.l1Pos.Get(key); ok {
		return p, true, nil
	}
	// L1 负向命中（哨兵）
	if _, ok := m.l1Neg.Get(key); ok {
		return nil, true, ErrNotFound
	}

	// L2
	raw, err := m.rdb.Get(ctx, key).Result()
	if err == nil {
		var env l2Envelope
		if e := json.Unmarshal([]byte(raw), &env); e != nil {
			return nil, false, fmt.Errorf("L2 缓存值反序列化失败: %w", e)
		}
		if env.Negative {
			m.l1Neg.Add(key, struct{}{}) // L2 负值回填 L1 负层
			return nil, true, ErrNotFound
		}
		m.l1Pos.Add(key, env.Payload) // L2 正值回填 L1
		return env.Payload, true, nil
	}
	if !errors.Is(err, redis.Nil) {
		return nil, false, err
	}

	// 双 miss：singleflight 包回源。同键并发只有首个调用真正进 DB，
	// 其余阻塞等首个结果共享——击穿防护的核心形态（100 并发 1 回源，见单测）。
	// 注：回源 ctx 取首个调用方；生产面可考虑 context.WithoutCancel
	// 防首调方取消牵连整批共享者，本工程保持直白形态不引入。
	v, err, _ := m.sf.Do(key, func() (any, error) {
		return m.loadAndBackfill(ctx, tenantID, roleID)
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, false, ErrNotFound
		}
		return nil, false, err
	}
	p, ok := v.(*GrantPayload)
	if !ok {
		return nil, false, fmt.Errorf("singleflight 结果类型异常: %T", v)
	}
	return p, false, nil
}

// loadAndBackfill 双 miss 后的回源段：查 DB → 判空哨兵/正向 → 双层回填。
// singleflight 保证同键并发下本函数只执行一次。
func (m *TwoLevelCache) loadAndBackfill(ctx context.Context, tenantID, roleID string) (any, error) {
	key := roleMenusKey(tenantID, roleID)
	menuIDs, updatedAt, err := m.db.RoleGrant(ctx, tenantID, roleID)
	if errors.Is(err, ErrNotFound) {
		// 穿透防护：查无此角色也缓存哨兵（L2 短 TTL + L1 负层短 TTL），
		// 后续同键读零回源，压住恶意/反复 miss 打穿 DB 的洪峰。
		if werr := m.writeL2(ctx, key, &l2Envelope{Negative: true}, negativeTTL); werr != nil {
			return nil, err // 哨兵写失败不掩盖原判，返回真实 ErrNotFound
		}
		m.l1Neg.Add(key, struct{}{})
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	p := &GrantPayload{
		RoleID:    roleID,
		TenantID:  tenantID,
		MenuIDs:   menuIDs,
		UpdatedAt: updatedAt.UTC().Format(time.RFC3339Nano),
	}
	// 正向回填 L2：TTL = 基值 + 随机抖动（雪崩防护，具名常量可实测）
	if werr := m.writeL2(ctx, key, &l2Envelope{Payload: p}, jitterTTL(l2TTLBase, l2JitterSpread, m.rng)); werr != nil {
		return nil, werr
	}
	m.l1Pos.Add(key, p)
	return p, nil
}

// WriteMenus 写链：DB 整批替换 + L2 精确 DEL。L1 刻意不动（预裁设计）——
// L2 清键后，旧值仍可能从 L1 供出直至 L1 TTL 到期，这段窗口就是本章
// 一致性窗口的新量纲，段二b 用五口径实测其宽度。
// DEL 作用于正向与哨兵共用的键：负缓存不会拦住合法的新读。
func (m *TwoLevelCache) WriteMenus(ctx context.Context, tenantID, roleID string, menuIDs []string) error {
	if err := m.db.SetRoleMenus(ctx, roleID, menuIDs); err != nil {
		return err
	}
	return m.rdb.Del(ctx, roleMenusKey(tenantID, roleID)).Err()
}

// writeL2 写一条封套进 L2（正向与哨兵共用；TTL 由调用方按语义给定）。
func (m *TwoLevelCache) writeL2(ctx context.Context, key string, env *l2Envelope, ttl time.Duration) error {
	buf, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return m.rdb.Set(ctx, key, buf, ttl).Err()
}
