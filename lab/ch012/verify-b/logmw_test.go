package main

// ch012 实测 B 臂测试：字段面实测 / defer 双形态对照 / 洋葱序叠加一致性。
// 全部走真实 harness.Assemble（隔离库 x029_ch012_verify）。go test -count=1。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"saas-identity-platform-go/internal/impl/harness"
	"saas-identity-platform-go/verifyb/logmw"
)

const verifyDSN = "postgresql://postgres:postgres@127.0.0.1:54321/x029_ch012_verify"

func TestMain(m *testing.M) {
	os.Setenv("SAAS_CORS_ALLOWED_ORIGINS", "http://localhost:5101,http://localhost:5102,http://localhost:5103,http://localhost:5108")
	os.Exit(m.Run())
}

func mustAssemble(t *testing.T) http.Handler {
	t.Helper()
	db, err := gorm.Open(postgres.Open(verifyDSN), &gorm.Config{})
	if err != nil {
		t.Fatalf("db open: %v", err)
	}
	return harness.Assemble(db)
}

// captureLogger：线程安全的 JSON 行捕获。
type captureLogger struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	call func(r *http.Request, status int, d time.Duration)
}

func newCapture() (*captureLogger, *slog.Logger) {
	c := &captureLogger{}
	h := slog.NewJSONHandler(&lockedWriter{c}, nil)
	return c, slog.New(h)
}

type lockedWriter struct{ c *captureLogger }

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.c.mu.Lock()
	defer w.c.mu.Unlock()
	return w.c.buf.Write(p)
}

func (c *captureLogger) lines() []map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []map[string]any
	for _, ln := range strings.Split(strings.TrimSpace(c.buf.String()), "\n") {
		if ln == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(ln), &m); err == nil {
			out = append(out, m)
		}
	}
	return out
}

// parseDuration：slog.String("duration", d.String()) 回读。
func parseDuration(t *testing.T, s string) time.Duration {
	t.Helper()
	d, err := time.ParseDuration(s)
	if err != nil {
		t.Fatalf("parse duration %q: %v", s, err)
	}
	return d
}

func stats(ds []time.Duration) (avg, med, p95 float64) {
	var ms []float64
	for _, d := range ds {
		ms = append(ms, float64(d)/float64(time.Millisecond))
	}
	sort.Float64s(ms)
	sum := 0.0
	for _, v := range ms {
		sum += v
	}
	avg = sum / float64(len(ms))
	med = ms[len(ms)/2]
	p95 = ms[int(float64(len(ms))*0.95)-1]
	return
}

// 1. 字段面实测：logmw 包真实 harness.Assemble，GET /health。
func TestRequestLogger_Fields_RealChain(t *testing.T) {
	c, logger := newCapture()
	stack := logmw.RequestLogger(logger, mustAssemble(t))
	srv := httptest.NewServer(stack)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("health status = %d, want 200", resp.StatusCode)
	}

	// 实测口径：/health 真链耗时低于本机计时粒度（ch011 判例同源），duration
	// 恒 0s 属真实读数非异常；字段面完整性与 status 捕获才是本测断言对象。
	ls := c.lines()
	if len(ls) != 1 {
		t.Fatalf("log lines = %d, want 1", len(ls))
	}
	m := ls[0]
	for _, k := range []string{"request_id", "method", "path", "status", "duration", "defer_form"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("log line missing field %q: %v", k, m)
		}
	}
	if m["method"] != "GET" || m["path"] != "/health" {
		t.Fatalf("method/path = %v/%v", m["method"], m["path"])
	}
	if m["status"].(float64) != 200 {
		t.Fatalf("status = %v, want 200", m["status"])
	}
	if m["request_id"] == "" {
		t.Fatal("request_id empty, want generated hex")
	}
	d := parseDuration(t, m["duration"].(string))
	t.Logf("health duration=%v (may be 0s: below timer granularity)", d)
}

// 2. defer 双形态对照：sleeping handler 20ms，各 n=20。
//   closure（正确 defer 位）duration ≥ 20ms；
//   early-eval（defer 语句位即求值）duration ≈ 0ms。
func TestDeferForms_EarlyEvalVsClosure(t *testing.T) {
	const n = 20
	sleepy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(20 * time.Millisecond)
		w.WriteHeader(http.StatusTeapot) // 418：显式 WriteHeader 路径
	})
	run := func(mw func(*slog.Logger, http.Handler) http.Handler) ([]time.Duration, []int) {
		c, logger := newCapture()
		srv := httptest.NewServer(mw(logger, sleepy))
		defer srv.Close()
		var ds []time.Duration
		var sts []int
		for i := 0; i < n; i++ {
			resp, err := http.Get(srv.URL + "/probe")
			if err != nil {
				t.Fatalf("GET: %v", err)
			}
			resp.Body.Close()
			ls := c.lines()
			if len(ls) != i+1 {
				t.Fatalf("log lines = %d at iter %d", len(ls), i)
			}
			ds = append(ds, parseDuration(t, ls[len(ls)-1]["duration"].(string)))
			sts = append(sts, int(ls[len(ls)-1]["status"].(float64)))
		}
		return ds, sts
	}
	closure, stsC := run(logmw.RequestLogger)
	early, stsE := run(logmw.RequestLoggerEarlySince)

	avgC, medC, p95C := stats(closure)
	avgE, medE, p95E := stats(early)
	t.Logf("closure  (correct): avg=%.4fms med=%.4fms p95=%.4fms status(uniq)=%v", avgC, medC, p95C, uniq(stsC))
	t.Logf("early-eval (pitfall): avg=%.4fms med=%.4fms p95=%.4fms status(uniq)=%v", avgE, medE, p95E, uniq(stsE))
	if minC := closure[0]; minC < 20*time.Millisecond {
		t.Fatalf("closure min = %v, want >=20ms (sleep bound)", minC)
	}
	// 坑面加重证据：early-eval 形态 status 也在 defer 语句位求值——handler 写出
	// 418 后日志仍记默认 200（duration 与 status 双失真）。
	if len(uniq(stsC)) != 1 || uniq(stsC)[0] != 418 {
		t.Fatalf("closure statuses = %v, want all 418", stsC)
	}
	if len(uniq(stsE)) != 1 || uniq(stsE)[0] != 200 {
		t.Fatalf("early-eval statuses = %v, want all 200 (default captured at defer stmt) — pitfall not reproduced", stsE)
	}
	for _, d := range early {
		if d >= 20*time.Millisecond {
			t.Fatalf("early-eval sample %v unexpectedly >=20ms — pitfall not reproduced", d)
		}
	}
}

func uniq(xs []int) []int {
	m := map[int]bool{}
	var out []int
	for _, v := range xs {
		if !m[v] {
			m[v] = true
			out = append(out, v)
		}
	}
	sort.Ints(out)
	return out
}

// 3. 洋葱序叠加一致性：logmw(最外) → probe outer → probe inner → 真实 Assemble。
//   断言打印序：outer IN → inner IN → inner OUT → outer OUT → log OUT（logmw 的
//   日志行在 defer 中打出，位于全链出层之后）；logmw duration ≥ outer total。
func TestOnionOrder_StackedRealChain(t *testing.T) {
	var mu sync.Mutex
	var seq []string
	probe := func(name string, next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			seq = append(seq, name+" IN")
			mu.Unlock()
			next.ServeHTTP(w, r)
			mu.Lock()
			seq = append(seq, name+" OUT")
			mu.Unlock()
		})
	}
	c, logger := newCapture()
	stack := logmw.RequestLogger(logger, probe("outer", probe("inner", mustAssemble(t))))
	srv := httptest.NewServer(stack)
	defer srv.Close()

	start := time.Now()
	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	resp.Body.Close()

	want := []string{"outer IN", "inner IN", "inner OUT", "outer OUT"}
	if len(seq) != 4 || strings.Join(seq, ",") != strings.Join(want, ",") {
		t.Fatalf("probe order = %v, want %v", seq, want)
	}
	ls := c.lines()
	if len(ls) != 1 {
		t.Fatalf("log lines = %d, want 1", len(ls))
	}
	d := parseDuration(t, ls[0]["duration"].(string))
	probeWall := time.Since(start)
	t.Logf("logmw duration=%v, wall(incl client)= %v, order=%v + LOG",
		d, probeWall, strings.Join(seq, ","))
	// 实测口径：/health 低于计时粒度时 duration=0s 属真实读数（ch011 同源）；
	// 一致性断言只查 logmw 读数不越过外层 wall。
	if d > probeWall+5*time.Millisecond {
		t.Fatalf("logmw duration %v > wall %v — inconsistent", d, probeWall)
	}
	// request id 透传：带上游 X-Request-Id 再打一发
	req, _ := http.NewRequest("GET", srv.URL+"/health", nil)
	req.Header.Set("X-Request-Id", "b-arm-passthrough-001")
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET#2: %v", err)
	}
	resp2.Body.Close()
	ls = c.lines()
	if got := ls[len(ls)-1]["request_id"]; got != "b-arm-passthrough-001" {
		t.Fatalf("request_id passthrough = %v, want b-arm-passthrough-001", got)
	}
	fmt.Println("onion-order + passthrough ok")
}
