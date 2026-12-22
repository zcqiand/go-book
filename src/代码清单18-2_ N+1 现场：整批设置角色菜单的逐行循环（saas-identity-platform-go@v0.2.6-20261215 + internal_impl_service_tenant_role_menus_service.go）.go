// Set 全量替换（差量实现镜像）：锁 role 行 → 删不在集合的 → 插缺失（幂等）→
// touch role。响应直接从请求集构造（去重排序），不回读。
func (s *TenantRoleMenusService) Set(tenantID, roleID string, menuIDs []string) (map[string]any, error) {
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
			if err := tx.Where("role_id = ?", locked.Id).Delete(&entity.SysRoleMenu{}).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Where("role_id = ? AND menu_id NOT IN ?", locked.Id, requested).
				Delete(&entity.SysRoleMenu{}).Error; err != nil {
				return err
			}
			for _, mid := range requested {
				var n int64
				if err := tx.Model(&entity.SysRoleMenu{}).
					Where("role_id = ? AND menu_id = ?", locked.Id, mid).Count(&n).Error; err != nil {
					return err
				}
				if n == 0 {
					if err := tx.Create(&entity.SysRoleMenu{RoleId: locked.Id, MenuId: mid}).Error; err != nil {
						return err
					}
				}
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