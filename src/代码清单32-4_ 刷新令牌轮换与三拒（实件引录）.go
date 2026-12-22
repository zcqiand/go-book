// 摘自 saas-identity-platform-go@v0.2.6-20261215 快照 internal/impl/service/oauth/token.go L111-154，逐字引录。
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