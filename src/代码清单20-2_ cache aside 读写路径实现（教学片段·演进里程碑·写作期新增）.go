// 教学片段——非仓内文件：cache aside 读写路径实现（演进里程碑·写作期新增，两仓冻结
// tag 无缓存层，本清单不属任何冻结 tag 文件）；形态对齐验证工程 lab/ch020/verify
// cache.go 真实实现（go-redis/v9 客户端 + miniredis 兼容实现），键段与回填/清键
// 入口语义保留。
// roleMenusKey 分段键（逐段显式，租户段必须存在）。
func roleMenusKey(tenantID, roleID string) string {
	return fmt.Sprintf("rbac:role_menus:tenant:%s:role:%s", tenantID, roleID)
}

// Get 读角色菜单授权：命中返回 (payload,true)；未命中回源加回填返回 (payload,false)。
func (c *MenuCache) Get(ctx context.Context, tenantID, roleID string) (*GrantPayload, bool, error) {
	key := roleMenusKey(tenantID, roleID)
	raw, err := c.rdb.Get(ctx, key).Result()
	if err == nil {
		var p GrantPayload
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			return nil, false, fmt.Errorf("缓存值反序列化失败: %w", err)
		}
		return &p, true, nil
	}
	if err != redis.Nil {
		return nil, false, err
	}
	// miss：回源（等价 saas List 的两条 SQL 形态），回填是全函数唯一的写缓存入口
	menuIDs, updatedAt, err := c.db.RoleGrant(ctx, tenantID, roleID)
	if err != nil {
		return nil, false, err
	}
	p := &GrantPayload{RoleID: roleID, TenantID: tenantID, MenuIDs: menuIDs,
		UpdatedAt: updatedAt.UTC().Format(time.RFC3339Nano)}
	buf, err := json.Marshal(p)
	if err != nil {
		return nil, false, err
	}
	if err := c.rdb.Set(ctx, key, buf, c.ttl).Err(); err != nil {
		return nil, false, err
	}
	return p, false, nil
}

// Invalidate 写路径清键：角色菜单变更提交后调用，租户维度精确 DEL。
func (c *MenuCache) Invalidate(ctx context.Context, tenantID, roleID string) error {
	return c.rdb.Del(ctx, roleMenusKey(tenantID, roleID)).Err()
}