// 摘自 lab-management-system-go@v0.2.6-20261210 快照 internal/impl/service/auth_service.go L262-276，逐字引录。
func (s *AuthService) SsoAuthorize(businessRedirect, frontendState string) (map[string]any, error) {
	if businessRedirect == "" {
		return nil, familyerrors.ErrBadRequest("missing redirect_uri")
	}
	loginURL := os.Getenv("LAB_SSO_LOGIN_URL")
	clientID := os.Getenv("LAB_SAAS_CLIENT_ID")
	if loginURL == "" || clientID == "" {
		return nil, fmt.Errorf("缺少环境变量 LAB_SSO_LOGIN_URL / LAB_SAAS_CLIENT_ID（禁默认值兜底）")
	}
	authorizeURL := loginURL + "/login" +
		"?redirect_uri=" + url.QueryEscape(businessRedirect) +
		"&state=" + url.QueryEscape(frontendState) +
		"&client_id=" + url.QueryEscape(clientID)
	return map[string]any{"authorizeUrl": authorizeURL, "state": frontendState}, nil
}