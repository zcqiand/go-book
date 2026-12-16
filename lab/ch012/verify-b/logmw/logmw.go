// Package logmw — ch012 实测 B 臂：请求日志中间件（教学片段工程）。
//
// 口径：saas 仓内零请求日志中间件（A 臂全仓 grep 实锤，见 verify-a/receipt.md）。
// 本包是教学片段，禁写成 saas 仓内实码；其接合点（真实 harness.Assemble 装配链）
// 是仓内实码，标注 tag v0.2.6-20261215。
//
// 字段设计（exec 示例⑤）：method / path / status / duration / 可选 request id。
// duration 口径以实测为准：RequestLogger 用 defer 闭包（handler 返回后才求值
// time.Since，即洋葱出层位）；RequestLoggerEarlySince 是教学反例——defer 语句
// 直接求值 time.Since 参数，读到的是「进层瞬间」耗时（坑面对照，实测读数见
// results.json defer_forms 段）。
package logmw

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

// statusRecorder 捕获下游写出的状态码。默认 200：handler 从不显式
// WriteHeader 时由 net/http 隐式按 200 写出——该默认值是设计取舍点，
// 实测口径：本仓所有 handler（含 401/403 守卫）都显式 WriteHeader，
// 默认值不参与任何一条实测读数。
type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.wrote {
		r.status = code
		r.wrote = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if !r.wrote {
		r.wrote = true
	}
	return r.ResponseWriter.Write(b)
}

// RequestID：优先透传上游 X-Request-Id；缺则生成 8 字节随机 hex。
func RequestID(h http.Header) string {
	if v := h.Get("X-Request-Id"); v != "" {
		return v
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "unset"
	}
	return hex.EncodeToString(b[:])
}

func fields(r *http.Request, reqID string, status int, d time.Duration) []any {
	return []any{
		slog.String("request_id", reqID),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.Int("status", status),
		slog.String("duration", d.String()),
	}
}

// RequestLogger — 教学片段：请求日志中间件（正确 defer 位）。
// defer 闭包在 handler 返回（洋葱出层）后才执行，time.Since 求值点=出层。
func RequestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := RequestID(r.Header)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			logger.Info("http_request",
				append(fields(r, reqID, rec.status, time.Since(start)),
					slog.String("defer_form", "closure"))...)
		}()
		next.ServeHTTP(rec, r)
	})
}

// RequestLoggerEarlySince — 教学反例：defer 语句位即求值 time.Since。
// defer logEarly(logger, reqID, r, time.Since(start)) 的实参在 defer 语句
// 执行时就求值——即 next.ServeHTTP 之前，读数恒≈进层开销而非请求耗时。
func RequestLoggerEarlySince(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := RequestID(r.Header)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer logEarly(logger, reqID, r, rec.status, time.Since(start))
		next.ServeHTTP(rec, r)
	})
}

func logEarly(logger *slog.Logger, reqID string, r *http.Request, status int, d time.Duration) {
	logger.Info("http_request",
		append(fields(r, reqID, status, d),
			slog.String("defer_form", "early-eval"))...)
}
