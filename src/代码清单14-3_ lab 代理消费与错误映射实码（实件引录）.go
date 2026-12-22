// 摘自 lab-management-system-go@v0.2.6-20261210 快照 auth_service.go（节选）；出站调用面 idp_client.go UserLogin 见下方分段注记。
// Login 密码登录（native-login 同口径，M01.F05.I06）：账密校验代理 saas IdP
// （REQ-2026-023，凭据真源=saas 库）。错误映射：saas 4xx → 401 INVALID_CREDENTIALS
// （不透传）；5xx/不可达 → 502 SAAS_UNAVAILABLE。
func (s *AuthService) Login(ctx context.Context, username, password string) (map[string]any, error) {
	username = trimSpace(username)
	if username == "" || password == "" {
		return nil, familyerrors.ErrBadRequest("username and password are required")
	}
	saasLogin, err := s.saas.UserLogin(ctx, username, password)
	if err != nil {
		switch {
		case errors.Is(err, saas.ErrUnauthorizedClient{}), errors.Is(err, saas.ErrInvalidGrant{}):
			return nil, familyerrors.ErrInvalidCredentials()
		case errors.Is(err, saas.ErrUpstreamUnavailable{}):
			return nil, familyerrors.ErrSaasUnavailable()
		default:
			return nil, err
		}
	}
	// ……（saas 登录响应水合段略：租户名富化、菜单快照、目录落地，非本章主线）
	return s.session(user, resolveTenantKey(current, nameBy), tenants, "")
}

// ── 以下为出站调用面节选：internal/impl/saas/idp_client.go ──

// UserLogin 原生登录账密校验代理——clientId 取 OAuth client_id（LAB_SAAS_CLIENT_ID，
// 与 nextjs/springboot/aspnetcore 出站语义对齐；服务账号路径用 service_client_id）。
func (c *HTTPClient) UserLogin(ctx context.Context, username, password string) (*LoginResponse, error) {
	h, err := c.postJSON(ctx, "/api/v1/auth/login", map[string]any{
		"username": username, "password": password, "clientId": c.clientID,
	})
	if err != nil {
		return nil, err
	}
	return &LoginResponse{
		User:             toMap(h["user"]),
		AvailableTenants: toSlice(h["availableTenants"]),
		AccessToken:      str(h["accessToken"]),
		RefreshToken:     str(h["refreshToken"]),
		UserID:           str(h["userId"]),
		CurrentTenantID:  str(h["currentTenantId"]),
	}, nil
}