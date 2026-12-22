// AssignRoles body {roleIds}：先全删再插；只接受本租户 sys_role 的 roleId，
// 外来/未知静默忽略；返回扁平视图。
func (s *TenantMembersService) AssignRoles(tenantID, userID string, roleIDs []string) (map[string]any, error) {
	member, user, err := s.locateMember(tenantID, userID)
	if err != nil {
		return nil, err
	}
	if roleIDs == nil {
		roleIDs = []string{}
	}
	var validIDs []string
	if len(roleIDs) > 0 {
		if err := s.DB.Model(&entity.SysRole{}).Where("tenant_id = ? AND id IN ?", tenantID, roleIDs).
			Pluck("id", &validIDs).Error; err != nil {
			return nil, err
		}
	}
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("member_id = ?", member.Id).Delete(&entity.TenantMemberRole{}).Error; err != nil {
			return err
		}
		for _, rid := range validIDs {
			if err := tx.Create(&entity.TenantMemberRole{MemberId: member.Id, RoleId: rid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return family.FlatUserView(s.DB, member, user)
}