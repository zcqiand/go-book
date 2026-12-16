package slogkit

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

// statusRecorder 捕获 WriteHeader 状态码（观察层不改响应语义）。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// RequestLogger 中间件：每请求一行 JSON（slog JSON handler）。
// 字段设计是「日志字段怎么设计决定了你能不能查到」的落点：
//
//	request_id —— 本层生成（或透传上游 X-Request-Id），并写回响应头，
//	             让用户反馈里的请求 ID 能直接对上日志行；
//	tenant_id / user_id —— 从 JWT claims 解（DecodeJWTClaims，不验签）；
//	method / path / status / duration_ms —— HTTP 观测四件。
//
// 演示口径：字段全部平铺在 JSON 顶层（不是塞进一个 message 字符串），
// 才能 `grep tenant_id=<值>` 一步命中。
func RequestLogger(base *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			requestID := r.Header.Get("X-Request-Id")
			if requestID == "" {
				requestID = newRequestID()
			}
			w.Header().Set("X-Request-Id", requestID)

			claims := DecodeJWTClaims(r.Header.Get("Authorization"))
			tenantID, _ := claims["tenant_id"].(string)
			userID, _ := claims["sub"].(string)

			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			base.Info("http_request",
				slog.String("request_id", requestID),
				slog.String("tenant_id", tenantID),
				slog.String("user_id", userID),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			)
		})
	}
}

func newRequestID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
