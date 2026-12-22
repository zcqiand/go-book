// 写作期引入的教学片段，非冻结 tag v0.2.6-20261210 存量。
//
// demo — 治理版四场景对照实测驱动器（对第二层实录读数）。
//
// 用途：对 faultstub 编排四场景演练，逐请求打印实测耗时与熔断状态。
// 场景间熔断器各自重建（每次演练独立）；场景 1 refused 用无人监听端口
// （STUB_REFUSED_ADDR，默认 127.0.0.1:5499），主桩（STUB_ADDR，5399）
// 由本程序经 /control 在场景间自动切换模式。
// 输入：env STUB_ADDR / STUB_REFUSED_ADDR
// Output：stdout 场景读数行（场景 | 耗时 ms | 错误类 | 熔断态）
// 是否确定性：状态转移确定；耗时为实测值逐次转录。
package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"chaos-verify/internal/breaker"
	"chaos-verify/internal/govclient"
)

func main() {
	base := envOr("STUB_ADDR", "http://127.0.0.1:5399")
	refused := envOr("STUB_REFUSED_ADDR", "http://127.0.0.1:5499")
	ctx := context.Background()

	fmt.Println("== 场景1 refused（无人监听端口，connection refused；熔断参数 N=3/冷却5s）")
	scn(ctx, refused, 5, breaker.New(breaker.Params{FailThreshold: 3, Cooldown: 5 * time.Second}))

	setMode(base, "hang")
	fmt.Println("== 场景2 hang（桩模式 hang；治理超时=2s）")
	scn(ctx, base, 3, breaker.New(breaker.Params{FailThreshold: 100, Cooldown: 5 * time.Second})) // 高开阈：只观察超时不观察熔断

	setMode(base, "err500")
	fmt.Println("== 场景3 err500 连发（第 3 败达开阈）")
	brRecover := breaker.New(breaker.Params{FailThreshold: 3, Cooldown: 5 * time.Second}) // S3→S3b→S4 共享（恢复时间线须同一熔断器）
	scn(ctx, base, 3, brRecover)

	fmt.Println("== 场景3b open 期调用方读数（应零上游消耗快速失败，熔断态不重建）")
	scn(ctx, base, 3, brRecover)

	setMode(base, "ok")
	fmt.Println("== 场景4 恢复（桩已切 ok；等冷却 5.2s → half-open 探测 → closed，同一熔断器）")
	time.Sleep(5200 * time.Millisecond)
	scn(ctx, base, 2, brRecover)
}

// scn 用传入熔断器跑 n 发治理调用并打印读数（场景间是否共享由调用方定）。
func scn(ctx context.Context, base string, n int, br *breaker.Breaker) {
	c := govclient.New(base, 2*time.Second, br)
	for i := 1; i <= n; i++ {
		t0 := time.Now()
		_, err := c.Call(ctx, "/api/v1/auth/login", []byte(`{}`))
		fmt.Printf("  req%d | %8.1fms | %-14s | breaker=%s\n", i,
			float64(time.Since(t0).Microseconds())/1000, errKind(err), br.State())
	}
}

func setMode(base, mode string) {
	resp, err := http.Post(base+"/control", "application/json", bytes.NewReader([]byte(`{"mode":"`+mode+`"}`)))
	if err != nil {
		fmt.Printf("  (control switch to %s failed: %v)\n", mode, err)
		return
	}
	resp.Body.Close()
	fmt.Printf("  (stub mode -> %s)\n", mode)
}

func errKind(err error) string {
	if err == nil {
		return "ok"
	}
	return "ErrUnavailable"
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
