// 摘自 saas-identity-platform-go@v0.2.6-20261215 快照 internal/impl/service/oauth/authorize.go L66-81，逐字引录。
// redirectAllowed 精确相等 或 前缀+? 边界（子路径不算）。
func redirectAllowed(redirectUris, uri string) bool {
	if uri == "" {
		return false
	}
	for _, allowed := range strings.Split(redirectUris, ",") {
		allowed = strings.TrimSpace(allowed)
		if uri == allowed {
			return true
		}
		if strings.HasPrefix(uri, allowed) && len(uri) > len(allowed) && uri[len(allowed)] == '?' {
			return true
		}
	}
	return false
}