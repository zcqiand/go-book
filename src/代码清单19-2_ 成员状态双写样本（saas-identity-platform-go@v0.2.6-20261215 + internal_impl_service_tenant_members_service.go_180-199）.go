// ChangeStatus 双写 member.status 与 user.status 同值。
func (s *TenantMembersService) ChangeStatus(tenantID, userID, status string) (map[string]any, error) {
	member, user, err := s.locateMember(tenantID, userID)
	if err != nil {
		return nil, err
	}
	code := family.MemberStatusCode(status)
	now := time.Now()
	if err := s.DB.Model(&entity.TenantMember{}).Where("id = ?", member.Id).
		Updates(map[string]any{"status": code, "updated_at": now}).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Model(&entity.SysUser{}).Where("id = ?", user.Id).
		Updates(map[string]any{"status": code, "updated_at": now}).Error; err != nil {
		return nil, err
	}
	member.Status = code
	user.Status = code
	return family.FlatUserView(s.DB, member, user)
}