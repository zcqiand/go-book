// List 当前授权集（menu_id 升序）。
func (s *TenantRoleMenusService) List(tenantID, roleID string) (map[string]any, error) {
	role, err := s.locateRole(tenantID, roleID)
	if err != nil {
		return nil, err
	}
	var menuIDs []string
	if err := s.DB.Model(&entity.SysRoleMenu{}).Where("role_id = ?", role.Id).
		Order("menu_id").Pluck("menu_id", &menuIDs).Error; err != nil {
		return nil, err
	}
	if menuIDs == nil {
		menuIDs = []string{}
	}
	return map[string]any{
		"role_id":    role.Id,
		"tenant_id":  tenantID,
		"menu_ids":   menuIDs,
		"updated_at": role.UpdatedAt,
	}, nil
}