// 教学片段（非仓内文件）：net/http 中间件的两形签名。
// 中间件的本形是「接收 handler、返回 handler」的函数，逐层包裹即中间件链。

// 形态一：http.Handler 包 http.Handler，可带名字参数（12.5 节探针同形）。
func probeLayer(name string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		fmt.Printf("[probe] %s IN\n", name)                        // 进层动作
		next.ServeHTTP(w, r)
		fmt.Printf("[probe] %s OUT %v\n", name, time.Since(start)) // 出层动作
	})
}

// 形态二：http.HandlerFunc 包 http.HandlerFunc（auth 层守卫同形）。
// 守卫校验失败直接写响应并返回，不进 next；校验通过则放行。
func requireHeader(header string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(header) == "" {
			http.Error(w, "missing header", http.StatusBadRequest)
			return
		}
		next(w, r)
	}
}

// 逐层包裹组装成链：最外层最先入层、最后出层。
// var chain = probeLayer("outer", probeLayer("inner", requireHeader("X-Tenant-Id", mux)))