// 摘自 saas-identity-platform-go@v0.2.6-20261215 快照 internal/impl/service/oauth/token.go L68-103，逐字引录。
func (s *TokenService) exchangeCode() (map[string]any, error) {
	if s.Code == "" {
		return nil, invalid("INVALID_REQUEST", "code is required")
	}
	if s.RedirectURI == "" {
		return nil, invalid("INVALID_REQUEST", "redirectUri is required")
	}
	var row entity.OauthCode
	err := s.DB.Where("code = ?", s.Code).First(&row).Error
	if err != nil || row.ClientId != s.ClientID {
		// code 不存在或绑错 client → 400（不删行，rails find_by nil 分支镜像）
		return nil, invalid("INVALID_GRANT", "code 不存在或已被使用")
	}
	if !row.ExpiresAt.After(time.Now()) {
		_, _ = discardCode(s.DB, s.Code)
		return nil, invalid("INVALID_GRANT", "expired code")
	}
	if row.RedirectUri == nil || *row.RedirectUri != s.RedirectURI {
		_, _ = discardCode(s.DB, s.Code)
		return nil, invalid("INVALID_GRANT", "redirectUri mismatch")
	}
	// 一次性消费 claim 原子化（5.123①）：按 code 谓词整行删并校验影响行数
	// ——「读到行但删除未生效」（deleted=0）的输家必须拒签，禁止 read-then-delete 裸删
	n, err := discardCode(s.DB, s.Code)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, invalid("INVALID_GRANT", "code 不存在或已被使用")
	}
	scope := ""
	if row.Scope != nil {
		scope = *row.Scope
	}
	return s.issue(s.DB, row.ClientId, row.UserId, row.TenantId, scope)
}