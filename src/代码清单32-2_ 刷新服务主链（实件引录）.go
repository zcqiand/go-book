// 摘自 lab-management-system-go@v0.2.6-20261210 快照 internal/impl/service/auth_service.go L112-147，逐字引录。
// Refresh 刷新 token（M01.F05.I04）：lab refresh 验签 → 内嵌 saas rt 续 → 水合会话。
// 1.B⑯② 租户保留链（nextjs 6517279 镜像）：修前只读 RT claim，每次刷新静默重置
// 回快照首租户（switch-tenant 已选租户被冲掉）；现走 ①Authorization 头 access
// claim（过期亦可，ignoreExpiration 验签）→ ②RT claim → ③快照校验 ∉ 弃用落首租户。
// saas 4xx → 401；saas 不可达 → 502 SAAS_UPSTREAM_ERROR（与登录链 SAAS_UNAVAILABLE 分叉）。
func (s *AuthService) Refresh(ctx context.Context, refreshToken, authzHeader string) (map[string]any, error) {
	if refreshToken == "" {
		return nil, familyerrors.ErrInvalidCredentials()
	}
	claims, err := s.tokens.VerifyTyp(refreshToken, auth.TypRefresh)
	if err != nil {
		return nil, familyerrors.ErrInvalidCredentials()
	}
	saasRefresh := strVal(claims["saas_refresh_token"])
	if saasRefresh == "" {
		return nil, familyerrors.ErrInvalidCredentials()
	}
	t, err := s.saas.Token(ctx, saas.TokenRequest{GrantType: "refresh_token", RefreshToken: saasRefresh})
	if err != nil {
		switch {
		case errors.Is(err, saas.ErrUnauthorizedClient{}), errors.Is(err, saas.ErrInvalidGrant{}):
			return nil, familyerrors.ErrInvalidCredentials()
		case errors.Is(err, saas.ErrUpstreamUnavailable{}):
			return nil, familyerrors.ErrSaasUpstream()
		default:
			return nil, err
		}
	}
	// refresh 路径经保留链裁决（头链 claim 优先，快照校验在水合段）；水合阶段 saas 错误
	// 与 Token 阶段同款分流（final review Important#3：sentinel 原样上抛会落 500）
	out, err := s.hydrateAndSession(ctx, s.retainedTenant(claims, authzHeader), t, false)
	if err != nil {
		return nil, s.mapSaasErr(err, familyerrors.ErrInvalidCredentials())
	}
	return out, nil
}