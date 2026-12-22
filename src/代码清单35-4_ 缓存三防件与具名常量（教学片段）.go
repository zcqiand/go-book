// 摘自 lab/ch035/verify 验证工程：manager.go L116-145 与 L158-165、cache.go L19-36 与 L56-61 与 L85-92 节选引录，段间以空行分隔；演进里程碑·非冻结 tag 教学片段。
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

// writeL2 写一条封套进 L2（正向与哨兵共用；TTL 由调用方按语义给定）。
func (m *TwoLevelCache) writeL2(ctx context.Context, key string, env *l2Envelope, ttl time.Duration) error {
	buf, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return m.rdb.Set(ctx, key, buf, ttl).Err()
}

const (
	// l1Capacity 正向 L1 容量（条目数；expirable.LRU 容量淘汰与 TTL 双限并存）。
	l1Capacity = 256
	// l1NegCapacity 负缓存 L1 容量（空值哨兵独立一层，容量独立）。
	l1NegCapacity = 64
	// l1TTL L1 正向条目 TTL（expirable 全局形态：写时刷新、读不续期、惰性淘汰）。
	l1TTL = 30 * time.Second
	// l1NegTTL L1 负条目 TTL。负条目单独一层：expirable 全局 TTL 形态受限，
	// 正负共用一层会让哨兵吃到正向长 TTL，语义失真——分两层各自持 TTL。
	l1NegTTL = 5 * time.Second
	// l2TTLBase L2 TTL 基值（ch20 基线 60s 口径承接）。
	l2TTLBase = 60 * time.Second
	// l2JitterSpread L2 TTL 随机抖动幅度（雪崩防护：真实 TTL=l2TTLBase+[0,spread)，
	// 防大量键同刻写入导致同刻集中到期、回源洪峰）。
	l2JitterSpread = 10 * time.Second
	// negativeTTL L2 空值哨兵 TTL（穿透防护：查无此角色也缓存，短 TTL 压住穿透洪峰）。
	negativeTTL = 5 * time.Second
)

// l2Envelope L2 存储封套：正向载荷与空值哨兵共用一个键空间，靠 Negative 位区分。
// （哨兵不另立键形，写链 DEL 一个键同时清掉两种语义——失效面不膨胀。）
type l2Envelope struct {
	Negative bool          `json:"negative"`
	Payload  *GrantPayload `json:"payload,omitempty"`
}

// jitterTTL TTL 基值 + [0, spread) 随机抖动（雪崩防护，具名函数）。
// spread<=0 或无随机源时退化为裸基值（测试可借此断言退化分支）。
func jitterTTL(base, spread time.Duration, rng randSource) time.Duration {
	if spread <= 0 || rng == nil {
		return base
	}
	return base + time.Duration(rng.Int63n(int64(spread)))
}