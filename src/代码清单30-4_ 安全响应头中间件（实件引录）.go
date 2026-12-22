// 摘自写作期补齐提交 a782b6c 后形态 internal/impl/harness/security_headers.go L22-40，节选引录。
const docsFaceCSP = "default-src 'self'; script-src 'self' 'unsafe-inline'; " +
	"style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"object-src 'none'; base-uri 'self'"

// withSecurityHeaders 安全响应头中间件（Assemble 最外层；头在进 next 前落位，
// 404/302/204 等全部出口统一带）。CSP 仅限 /api-docs 前缀路由面，API JSON 面
// 不加（文档面专属指令，非全域语义）。
func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api-docs") {
			h.Set("Content-Security-Policy", docsFaceCSP)
		}
		next.ServeHTTP(w, r)
	})
}