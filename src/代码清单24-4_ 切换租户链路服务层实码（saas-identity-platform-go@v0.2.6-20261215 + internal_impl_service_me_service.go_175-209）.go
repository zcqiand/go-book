func (s *MeService) SwitchTenant(userID, tenantID string) (map[string]any, error) {
	if !ids.IsValidUUID(tenantID) {
		return nil, familyerrors.ErrBadRequest("malformed uuid: " + tenantID)
	}
	var tenant entity.Tenant
	err := s.DB.Where("id = ?", tenantID).First(&tenant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, familyerrors.ErrNotFound("tenant not found")
	}
	if err != nil {
		return nil, err
	}
	var member entity.TenantMember
	err = s.DB.Where("user_id = ? AND tenant_id = ?", userID, tenant.Id).First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && member.Status == 0) {
		return nil, familyerrors.ErrNotFound("membership not found")
	}
	if err != nil {
		return nil, err
	}
	token, err := auth.Encode(map[string]any{"sub": userID, "tenant_id": tenant.Id})
	if err != nil {
		return nil, err
	}
	ttl, err := auth.TTLSeconds()
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"access_token":  token,
		"refresh_token": family.EphemeralRefreshToken(userID),
		"expires_at":    time.Now().Add(time.Duration(ttl) * time.Second),
		"tenant_id":     tenant.Id,
	}, nil
}