// 摘自 lab/ch035/verify 验证工程 manager.go L62-114 与 L151-156 节选引录；演进里程碑·非冻结 tag 教学片段。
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

func (m *TwoLevelCache) WriteMenus(ctx context.Context, tenantID, roleID string, menuIDs []string) error {
	if err := m.db.SetRoleMenus(ctx, roleID, menuIDs); err != nil {
		return err
	}
	return m.rdb.Del(ctx, roleMenusKey(tenantID, roleID)).Err()
}