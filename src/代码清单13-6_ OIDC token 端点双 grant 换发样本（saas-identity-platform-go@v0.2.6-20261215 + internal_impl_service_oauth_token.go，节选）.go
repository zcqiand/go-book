// Call 按 grantType 分派。
func (s *TokenService) Call() (map[string]any, error) {
	var client entity.OauthClient
	err := s.DB.Where("client_id = ?", s.ClientID).First(&client).Error
	if err != nil {
		return nil, invalid("INVALID_CLIENT", "unknown clientId")
	}
	switch s.GrantType {
	case "authorization_code":
		return s.exchangeCode()
	case "refresh_token":
		return s.rotateRefresh()
	default:
		return nil, invalid("UNSUPPORTED_GRANT_TYPE", "unsupported grantType "+s.GrantType)
	}
}

// ……（exchangeCode 与 discardCode 段略：授权码一次性消费面，非本章主线）

func (s *TokenService) rotateRefresh() (map[string]any, error) {
	if s.RefreshToken == "" {
		return nil, invalid("INVALID_REQUEST", "refreshToken is required")
	}
	var row entity.OauthRefreshToken
	err := s.DB.Where("refresh_token = ?", s.RefreshToken).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, invalid("INVALID_GRANT", "refresh token 不存在")
	}
	if err != nil {
		return nil, err
	}
	if row.Revoked {
		return nil, invalid("INVALID_GRANT", "revoked refresh_token")
	}
	scope := ""
	var access entity.OauthAccessToken
	if err := s.DB.Where("id = ?", row.AccessTokenId).First(&access).Error; err == nil && access.Scope != nil {
		scope = *access.Scope
	}
	userID, tenantID := "", ""
	if row.UserId != nil {
		userID = *row.UserId
	}
	if row.TenantId != nil {
		tenantID = *row.TenantId
	}
	// 轮换段原子性（5.123②）：撤销旧行与签发新对同事务——签发段失败回滚，
	// 旧行 revoked 还原，refresh 可重试；禁止「旧废新未落」半态
	var out map[string]any
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if terr := tx.Model(&entity.OauthRefreshToken{}).Where("id = ?", row.Id).
			Update("revoked", true).Error; terr != nil {
			return terr
		}
		var terr error
		out, terr = s.issue(tx, row.ClientId, userID, tenantID, scope)
		return terr
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// issue 新 refresh 落库（"rt_<uuid>" 30 天）+ HS256 access JWT（镜像 persistTokenPair）。
// db 句柄入参：轮换路径传事务句柄（5.123②），exchange 路径传 s.DB。
func (s *TokenService) issue(db *gorm.DB, clientID, userID, tenantID, scope string) (map[string]any, error) {
	accessToken, err := auth.Encode(map[string]any{"sub": userID, "tenant_id": tenantID})
	if err != nil {
		return nil, err
	}
	now := time.Now()
	access := entity.OauthAccessToken{
		Id:          ids.NewUUID(),
		TokenId:     "at_" + ids.NewUUID(),
		AccessToken: "n/a",
		ClientId:    clientID,
		UserId:      strPtr(userID),
		TenantId:    strPtr(tenantID),
		Scope:       strPtrNonEmpty(scope),
		TokenType:   "Bearer",
		ExpiresAt:   now.Add(time.Hour),
		Revoked:     false,
		CreatedAt:   now,
	}
	if err := db.Create(&access).Error; err != nil {
		return nil, err
	}
	refresh := "rt_" + ids.NewUUID()
	if err := db.Create(&entity.OauthRefreshToken{
		Id:            ids.NewUUID(),
		RefreshToken:  refresh,
		AccessTokenId: access.Id,
		ClientId:      clientID,
		UserId:        strPtr(userID),
		TenantId:      strPtr(tenantID),
		ExpiresAt:     now.Add(30 * 24 * time.Hour),
		Revoked:       false,
		CreatedAt:     now,
	}).Error; err != nil {
		return nil, err
	}
	ttl, err := auth.TTLSeconds()
	if err != nil {
		return nil, err
	}
	// scope 逗号转空格（rails split(',').join(' ') 镜像）
	outScope := ""
	for i, part := range strings.Split(scope, ",") {
		if i > 0 {
			outScope += " "
		}
		outScope += part
	}
	return map[string]any{
		"access_token":  accessToken,
		"refresh_token": refresh,
		"token_type":    "Bearer",
		"expires_in":    ttl,
		"scope":         outScope,
		"user_id":       userID,
		"client_id":     clientID,
		"tenant_id":     tenantID,
	}, nil
}

func strPtr(s string) *string { return &s }

func strPtrNonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}