func (s *TenantMembersService) Invite(tenantID string, email string, mobile *string) (map[string]any, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return nil, familyerrors.ErrBadRequest("email: is required")
	}
	now := time.Now()
	user := entity.SysUser{
		Id:        ids.NewUUID(),
		Username:  email,
		Password:  "",
		Email:     &email,
		Mobile:    mobile,
		Status:    2,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.DB.Create(&user).Error; err != nil {
		return nil, err
	}
	member := entity.TenantMember{
		Id:         ids.NewUUID(),
		TenantId:   tenantID,
		UserId:     user.Id,
		MemberName: &email,
		IsOwner:    false,
		Status:     1,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.DB.Create(&member).Error; err != nil {
		return nil, err
	}
	return family.NestedView(&member, &user), nil
}