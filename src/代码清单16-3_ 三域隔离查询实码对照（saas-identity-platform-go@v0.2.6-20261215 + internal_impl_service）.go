// 成员域详情：复合 Where 一步定位（tenant_members_service.go:26-31 节选）
func (s *TenantMembersService) locateMember(tenantID, userID string) (*entity.TenantMember, *entity.SysUser, error) {
	var member entity.TenantMember
	err := s.DB.Where("tenant_id = ? AND user_id = ?", tenantID, userID).First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, familyerrors.ErrNotFound("record not found")
	}
	// ……（继续取回 user 行，略）
}

// 成员域列表：隔离条件进 SQL，显式排序（tenant_members_service.go:49、:58-59 节选）
	q := s.DB.Where("tenant_id = ?", tenantID)
	……
	if err := q.Order("created_at DESC, id ASC").
		Limit(pageSize).Offset(page * pageSize).Find(&window).Error; err != nil {

// 角色域详情：先按 id 取回，再内存比对，跨租户与不存在同 404
// （tenant_roles_service.go:39-52 逐字，文件头注释：不泄露跨租户存在性）
func (s *TenantRolesService) locateRole(tenantID, roleID string) (*entity.SysRole, error) {
	var role entity.SysRole
	err := s.DB.Where("id = ?", roleID).First(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, familyerrors.ErrNotFound("record not found")
	}
	if err != nil {
		return nil, err
	}
	if role.TenantId != tenantID {
		return nil, familyerrors.ErrNotFound("role not in tenant")
	}
	return &role, nil
}

// 应用域：(tenant_id, client_id) 复合定位（tenant_applications_service.go:72-80 节选）
	var n int64
	if err := s.DB.Model(&entity.TenantApplication{}).
		Where("tenant_id = ? AND client_id = ?", tenantID, clientID).Count(&n).Error; err != nil {
		return nil, err
	}
	if n > 0 {
		return nil, familyerrors.ErrBadRequest(
			"subscription already exists: tenant=" + tenantID + " client=" + clientID)
	}