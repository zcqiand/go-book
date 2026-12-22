// 写作期引入的教学验证工具，非冻结 tag v0.2.6-20261210 存量。
//
// faultstub — 故障注入桩（双层实录共用注入源）。
//
// 用途：模拟 lab→saas 上游（IdP）四种故障形态，供原生 lab 进程与治理版
// 对照实测。模式经 POST /control 运行期切换，无需重启进程。
//
// 输入：env STUB_ADDR（默认 127.0.0.1:5399）
// Output：stdout 逐行上游命中日志（时间戳 + 模式 + 路径），供读数转录。
// 是否确定性：是（同模式同响应）。
// 复用提示：任何需要可编程故障上游的本地实测均可复用；
//   模式 ok / hang（accept 后 60s 不响应）/ err500 / delay（STUB_DELAY_MS 后 200）。
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

func main() {
	addr := os.Getenv("STUB_ADDR")
	if addr == "" {
		addr = "127.0.0.1:5399"
	}
	var mode atomic.Value // string
	mode.Store("ok")
	start := time.Now()

	mux := http.NewServeMux()
	mux.HandleFunc("/control", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Mode string `json:"mode"` }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Mode == "" {
			http.Error(w, `{"error":"body {\"mode\":\"ok|hang|err500|delay\"} required"}`, http.StatusBadRequest)
			return
		}
		switch body.Mode {
		case "ok", "hang", "err500", "delay":
			mode.Store(body.Mode)
			fmt.Fprintf(w, `{"mode":%q}`, body.Mode)
			log.Printf("CTRL mode=%s t=%.3fs", body.Mode, time.Since(start).Seconds())
		default:
			http.Error(w, "unknown mode", http.StatusBadRequest)
		}
	})
	// 业务面：lab 只打 POST /api/v1/auth/login、/api/v1/oauth/token、/me；
	// 这里不区分路径，一律按当前模式响应（注入面=全上游）。
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		m := mode.Load().(string)
		log.Printf("HIT  mode=%s path=%s t=%.3fs", m, r.URL.Path, time.Since(start).Seconds())
		switch m {
		case "hang":
			time.Sleep(60 * time.Second) // 远超 lab 原生 10s / 治理 2s 超时
			w.WriteHeader(http.StatusOK)
		case "err500":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error":"injected internal error"}`)
		case "delay":
			ms := 1500
			if v := os.Getenv("STUB_DELAY_MS"); v != "" {
				fmt.Sscanf(v, "%d", &ms)
			}
			time.Sleep(time.Duration(ms) * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"accessToken":"stub-ok"}`)
		default: // ok：最小合法登录响应（lab UserLogin 只取 accessToken 等键）
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"accessToken":"stub-ok","refreshToken":"stub-r","userId":"u-1","currentTenantId":"t-1","user":{"id":"u-1","username":"stub"},"availableTenants":[]}`)
		}
	})
	log.Printf("faultstub listening %s (mode=%s)", addr, mode.Load().(string))
	log.Fatal(http.ListenAndServe(addr, mux))
}
