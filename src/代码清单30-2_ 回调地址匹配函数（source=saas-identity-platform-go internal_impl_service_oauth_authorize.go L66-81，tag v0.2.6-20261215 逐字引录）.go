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