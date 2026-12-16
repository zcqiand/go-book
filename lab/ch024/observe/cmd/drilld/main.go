// Command drilld — ch024 定位演练观测边缘：slog JSON 日志反向代理 + 独立 pprof 管理端口。
//
// 形态：127.0.0.1:5214（slog 代理，upstream=baseline 真服 127.0.0.1:5111）
//      127.0.0.1:5213（pprof 管理端口，形态 A，回环绑定）。
// 请求打 :5214 → 记一行 JSON（request_id/tenant_id/user_id/method/path/status/
// duration_ms）→ 转发真服。日志写 stdout，由演练脚本重定向到 raw/。
package main

import (
	"flag"
	"log"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"x029-ch024-observe/observeadmin"
	"x029-ch024-observe/slogkit"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:5214", "slog 代理监听地址（回环）")
	upstream := flag.String("upstream", "http://127.0.0.1:5111", "上游真服地址")
	admin := flag.String("admin", "127.0.0.1:5213", "pprof 管理监听地址（形态 A，回环）")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	target, err := url.Parse(*upstream)
	if err != nil {
		log.Fatalf("upstream 非法: %v", err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	handler := slogkit.RequestLogger(logger)(proxy)

	adminSrv := observeadmin.NewAdminServer(*admin)
	go func() {
		logger.Info("pprof admin listening", "addr", *admin)
		if err := adminSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("pprof admin 退出: %v", err)
		}
	}()

	logger.Info("drilld listening",
		"proxy_addr", *listen, "upstream", *upstream, "pprof_admin", *admin)
	if err := http.ListenAndServe(*listen, handler); err != nil {
		log.Fatalf("drilld 退出: %v", err)
	}
}
