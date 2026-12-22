// 摘自 lab-management-system-go@v0.2.6-20261210 快照 internal/impl/saas/idp_client.go L124-144，逐字引录。
// Token OAuth §4.1.3/§6 code 换 token 或 refresh_token 续（tenantId=default 租户）。
func (c *HTTPClient) Token(ctx context.Context, req TokenRequest) (*TokenResponse, error) {
	body := map[string]any{
		"grantType": req.GrantType, "clientId": c.clientID,
		"clientSecret": c.clientSecret, "tenantId": c.defaultTenantID,
	}
	if req.Code != "" {
		body["code"] = req.Code
	}
	if req.RefreshToken != "" {
		body["refreshToken"] = req.RefreshToken
	}
	if req.RedirectURI != "" {
		body["redirectUri"] = req.RedirectURI
	}
	h, err := c.postJSON(ctx, "/api/v1/oauth/token", body)
	if err != nil {
		return nil, err
	}
	return tokenResponse(h), nil
}