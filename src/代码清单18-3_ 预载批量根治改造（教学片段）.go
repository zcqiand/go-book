// 教学片段——非仓内文件：预载批量根治路线；改造对象=清单 18-2 的逐行循环段，
// locate/锁行/删不在集/touch/回读五个外层环节保持原样；
// 实测载体=随书仓 lab/ch018/verify-b（隔离库 x029_ch018_verify）。
// 每轮语句条数 7：locate 1 + 锁行 1 + 删不在集 1 + IN 预载 1 + 批量补插 1 + touch 1 + 回读 1。
func (s *TenantRoleMenusService) SetPreload(tenantID, roleID string, menuIDs []string) (map[string]any, error) {
	role, err := s.locateRole(tenantID, roleID)
	if err != nil {
		return nil, err
	}
	if menuIDs == nil {
		menuIDs = []string{}
	}
	requested := dedupeSorted(menuIDs)
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		var locked entity.SysRole
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", role.Id).First(&locked).Error; err != nil {
			return err
		}
		if len(requested) == 0 {
			return tx.Where("role_id = ?", locked.Id).Delete(&entity.SysRoleMenu{}).Error
		}
		if err := tx.Where("role_id = ? AND menu_id NOT IN ?", locked.Id, requested).
			Delete(&entity.SysRoleMenu{}).Error; err != nil {
			return err
		}
		// 一次集合探活：54 次 COUNT 换成 1 次按请求集的 IN 预载
		var existing []entity.SysRoleMenu
		if err := tx.Where("role_id = ? AND menu_id IN ?", locked.Id, requested).
			Find(&existing).Error; err != nil {
			return err
		}
		have := make(map[string]struct{}, len(existing))
		for _, g := range existing {
			have[g.MenuId] = struct{}{}
		}
		missing := make([]entity.SysRoleMenu, 0, len(requested))
		for _, mid := range requested {
			if _, ok := have[mid]; !ok {
				missing = append(missing, entity.SysRoleMenu{RoleId: locked.Id, MenuId: mid})
			}
		}
		if len(missing) > 0 { // 1 次批量补插：Create 收切片，GORM 生成一条多行 INSERT
			if err := tx.Create(&missing).Error; err != nil {
				return err
			}
		}
		return tx.Model(&entity.SysRole{}).Where("id = ?", locked.Id).
			Update("updated_at", time.Now()).Error
	})
	if err != nil {
		return nil, err
	}
	var reloaded entity.SysRole
	if err := s.DB.Where("id = ?", role.Id).First(&reloaded).Error; err != nil {
		return nil, err
	}
	return map[string]any{
		"role_id":    role.Id,
		"tenant_id":  tenantID,
		"menu_ids":   requested,
		"updated_at": reloaded.UpdatedAt,
	}, nil
}