// 摘自 lab-management-system-go@v0.2.6-20261210 快照 internal/impl/auth/token_service.go L84-101，逐字引录。
// IssueRefresh 签发 refresh token（内嵌 saas_refresh_token，rotate-once 载体；
// 1.B⑯② 增 tenantID 可变参——非空嵌 tenant_id claim，刷新链保留已选租户用，
// 两参旧形不嵌存量兼容）。
func (TokenService) IssueRefresh(userID, saasRefreshToken string, tenantID ...string) (string, error) {
	e, err := tokenEnvRead()
	if err != nil {
		return "", err
	}
	now := time.Now().Unix()
	claims := map[string]any{
		"sub": userID, "saas_refresh_token": saasRefreshToken,
		"iat": now, "exp": now + e.refreshTTL, "typ": TypRefresh, "iss": e.issuer,
	}
	if len(tenantID) > 0 && tenantID[0] != "" {
		claims["tenant_id"] = tenantID[0]
	}
	return signClaims(e.key, claims)
}