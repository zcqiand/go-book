// 摘自 saas-identity-platform-go@v0.2.6-20261215 快照 internal/impl/service/me_service.go L82-123 与 L146-171 逐字引录。
// GetMyMenus 当前用户有效菜单（M04.F04.I08）：member(全量)→member_role→role_menu
// →sys_menu→按 clientId 分组建树。根 parentId 零 UUID → 键剔除；孤儿（parent 不在
// 授权集）提升为 root；仅根层按 sort_order 升序，子层不再排序。
func (s *MeService) GetMyMenus(userID string) (map[string]any, error) {
	var memberIDs []string
	if err := s.DB.Model(&entity.TenantMember{}).Where("user_id = ?", userID).
		Pluck("id", &memberIDs).Error; err != nil {
		return nil, err
	}
	if len(memberIDs) == 0 {
		return map[string]any{}, nil
	}
	var roleIDs []string
	if err := s.DB.Model(&entity.TenantMemberRole{}).Where("member_id IN ?", memberIDs).
		Pluck("role_id", &roleIDs).Error; err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return map[string]any{}, nil
	}
	var menuIDs []string
	if err := s.DB.Model(&entity.SysRoleMenu{}).Where("role_id IN ?", roleIDs).
		Distinct().Pluck("menu_id", &menuIDs).Error; err != nil {
		return nil, err
	}
	if len(menuIDs) == 0 {
		return map[string]any{}, nil
	}
	var menus []entity.SysMenu
	if err := s.DB.Where("id IN ?", menuIDs).Find(&menus).Error; err != nil {
		return nil, err
	}
	grouped := map[string][]entity.SysMenu{}
	for _, m := range menus {
		grouped[m.ClientId] = append(grouped[m.ClientId], m)
	}
	out := map[string]any{}
	for clientID, rows := range grouped {
		out[clientID] = buildMenuTree(rows)
	}
	return out, nil
}

func buildMenuTree(rows []entity.SysMenu) []map[string]any {
	nodes := make(map[string]map[string]any, len(rows))
	for i := range rows {
		nodes[rows[i].Id] = menuNode(&rows[i])
	}
	roots := []map[string]any{}
	for i := range rows {
		m := &rows[i]
		if m.ParentId == rootMenuID {
			roots = append(roots, nodes[m.Id])
			continue
		}
		parent, ok := nodes[m.ParentId]
		if !ok { // 孤儿（parent 不在授权集）提升为 root
			roots = append(roots, nodes[m.Id])
			continue
		}
		parent["children"] = append(parent["children"].([]map[string]any), nodes[m.Id])
	}
	sort.SliceStable(roots, func(a, b int) bool {
		sa, _ := roots[a]["sort_order"].(int32)
		sb, _ := roots[b]["sort_order"].(int32)
		return sa < sb
	})
	return roots
}