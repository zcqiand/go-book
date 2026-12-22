// persistTokenPair 落库 token 对（镜像 springboot persistTokenPair）：access 行
// access_token="n/a"，refresh 行 "rt_<uuid>" 30 天，两行都带 tenantId（refresh
// rotate 继承 → 响应必有 tenantId；漏写 = normalize 剔 nil 后四方比对分叉）。
func (s *LoginService) persistTokenPair(user *entity.SysUser, tenantID string) (string, error) {
	now := time.Now()
	at := entity.OauthAccessToken{
		Id:          ids.NewUUID(),
		TokenId:     "at_" + ids.NewUUID(),
		AccessToken: "n/a",
		ClientId:    s.ClientID,
		UserId:      &user.Id,
		TenantId:    &tenantID,
		TokenType:   "Bearer",
		ExpiresAt:   now.Add(time.Hour),
		Revoked:     false,
		CreatedAt:   now,
	}
	if err := s.DB.Create(&at).Error; err != nil {
		return "", err
	}
	refreshToken := "rt_" + ids.NewUUID()
	rt := entity.OauthRefreshToken{
		Id:            ids.NewUUID(),
		RefreshToken:  refreshToken,
		AccessTokenId: at.Id,
		ClientId:      s.ClientID,
		UserId:        &user.Id,
		TenantId:      &tenantID,
		ExpiresAt:     now.Add(30 * 24 * time.Hour),
		Revoked:       false,
		CreatedAt:     now,
	}
	if err := s.DB.Create(&rt).Error; err != nil {
		return "", err
	}
	return refreshToken, nil
}

// ……（loginPayload 的 availableTenants 订阅过滤与成员组装段略，产出 available 列表）
func (s *LoginService) loginPayload(user *entity.SysUser, tenantID, refreshToken string) (map[string]any, error) {
	token, err := auth.Encode(map[string]any{"sub": user.Id, "tenant_id": tenantID})
	if err != nil {
		return nil, err
	}
	ttl, err := auth.TTLSeconds()
	if err != nil {
		return nil, err
	}
	// ……（availableTenants 组装段略）
	return map[string]any{
		"user": map[string]any{
			"id":       user.Id,
			"username": user.Username,
			"email":    user.Email,
		},
		"user_id":           user.Id,
		"current_tenant_id": tenantID,
		"access_token":      token,
		"refresh_token":     refreshToken,
		"token_type":        "Bearer",
		"expires_in":        ttl,
		"client_id":         s.ClientID,
		"available_tenants": available,
	}, nil
}