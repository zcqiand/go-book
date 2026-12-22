// 摘自 saas-identity-platform-go@v0.2.6-20261215 快照 internal/impl/service/oauth/authorize.go L32-64，逐字引录。
// Call 校验链 → 落 oauth_code → {code, state}。
func (s *AuthorizeService) Call() (map[string]any, error) {
	if s.ResponseType != "code" {
		return nil, familyerrors.ErrBadRequest(`responseType: must be "code"`)
	}
	var client entity.OauthClient
	err := s.DB.Where("client_id = ?", s.ClientID).First(&client).Error
	if err != nil {
		return nil, familyerrors.ErrBadRequest("INVALID_CLIENT: unknown clientId " + s.ClientID)
	}
	if !redirectAllowed(client.RedirectUris, s.RedirectURI) {
		return nil, familyerrors.ErrBadRequest("INVALID_REDIRECT_URI: " + s.RedirectURI)
	}
	code := "ac_" + ids.NewUUID()
	var scope *string
	if s.Scope != "" {
		scope = &s.Scope
	}
	if err := s.DB.Create(&entity.OauthCode{
		Id:          ids.NewUUID(),
		Code:        code,
		ClientId:    s.ClientID,
		UserId:      s.UserID,
		TenantId:    s.TenantID,
		RedirectUri: &s.RedirectURI,
		Scope:       scope,
		ExpiresAt:   time.Now().Add(5 * time.Minute),
		CreatedAt:   time.Now(),
	}).Error; err != nil {
		return nil, err
	}
	return map[string]any{"code": code, "state": s.State}, nil
}