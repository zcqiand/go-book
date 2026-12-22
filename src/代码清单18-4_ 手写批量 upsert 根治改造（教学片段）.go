// 教学片段——非仓内文件：手写批量 upsert 根治路线；把「逐行 COUNT 探活 + 逐行 CREATE」
// 整段换成一条多行 INSERT ... ON CONFLICT DO NOTHING（54 行×2 列=108 占位符），
// 冲突即跳过，幂等语义与探活加插入等价；实测载体=随书仓 lab/ch018/verify-b。
// locate/锁行/删不在集/touch/回读保持原样。
// 每轮语句条数 6：locate 1 + 锁行 1 + 删不在集 1 + 批量 upsert 1 + touch 1 + 回读 1。
func (s *TenantRoleMenusService) SetUpsert(tenantID, roleID string, menuIDs []string) (map[string]any, error) {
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
		if len(requested) > 0 {
			if err := tx.Where("role_id = ? AND menu_id NOT IN ?", locked.Id, requested).
				Delete(&entity.SysRoleMenu{}).Error; err != nil {
				return err
			}
			batch := make([]entity.SysRoleMenu, 0, len(requested))
			for _, mid := range requested {
				batch = append(batch, entity.SysRoleMenu{RoleId: locked.Id, MenuId: mid})
			}
			// 一条语句吞掉全部插入：冲突行跳过，无冲突行写入
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Where("role_id = ?", locked.Id).
				Delete(&entity.SysRoleMenu{}).Error; err != nil {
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