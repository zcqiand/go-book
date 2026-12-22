// —— 仓内段：saas-identity-platform-go@v0.2.6-20261215 + internal/impl/auth/tenant_guard.go（节选）——
// RequirePathTenant 校验路径 {tenantId} 与 claim tenant_id 一致，不一致 403
// （镜像 rails verify_path_tenant!）。claims 必须已由 Guard 注入。
func RequirePathTenant(r *http.Request) error {
	claims, ok := ClaimsFrom(r.Context())
	if !ok {
		return familyerrors.ErrInvalidCredentials()
	}
	current, _ := claims["tenant_id"].(string)
	if r.PathValue("tenantId") != current {
		return familyerrors.ErrForbidden("forbidden")
	}
	return nil
}

// —— 教学片段（非仓内文件）：同一租户缝写成链上中间件的标准签名形态 ——
// 进层解析租户并注入 context；列出我的租户成员关系（GET /api/v1/me/tenants）与
// 切换当前租户（POST /api/v1/me/tenants/{tenantId}/switch）等接口统一从 context 取租户。
type tenantKeyType struct{}

func ResolveTenant(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenantID := r.Header.Get("X-Tenant-Id")
		if tenantID == "" {
			tenantID = r.PathValue("tenantId")
		}
		ctx := context.WithValue(r.Context(), tenantKeyType{}, tenantID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// —— 仓内段（续）：saas-identity-platform-go@v0.2.6-20261215 + internal/impl/api/me_impl.go（节选）——
// s.auth 守卫入口薄包装（各 protected handler 首行调用）。
func (s *Server) auth(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	return auth.Authenticate(w, r)
}