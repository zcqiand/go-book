package slogkit

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func fakeJWT(claims map[string]any) string {
	head := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256"}`))
	body, _ := json.Marshal(claims)
	return head + "." + base64.RawURLEncoding.EncodeToString(body) + ".sig"
}

func TestRequestLoggerFields(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	h := RequestLogger(logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("ok"))
	}))
	req := httptest.NewRequest("POST", "/api/v1/me/tenants/t-2/switch", nil)
	req.Header.Set("Authorization", "Bearer "+fakeJWT(map[string]any{"sub": "u-1", "tenant_id": "t-2"}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatalf("响应头缺 X-Request-Id")
	}
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("日志行不是合法 JSON: %v\n%s", err, buf.String())
	}
	want := map[string]any{
		"msg":       "http_request",
		"tenant_id": "t-2",
		"user_id":   "u-1",
		"method":    "POST",
		"path":      "/api/v1/me/tenants/t-2/switch",
		"status":    float64(418),
		"level":     "INFO",
	}
	for k, v := range want {
		if line[k] != v {
			t.Fatalf("字段 %s = %v, 期望 %v\n日志行: %s", k, line[k], v, buf.String())
		}
	}
	if d, ok := line["duration_ms"].(float64); !ok || d < 0 {
		t.Fatalf("duration_ms 缺失或 <0: %v", line["duration_ms"])
	}
	if line["request_id"] != rec.Header().Get("X-Request-Id") {
		t.Fatalf("request_id 与响应头 X-Request-Id 不一致")
	}
}

func TestRequestLoggerOpaqueToken(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	h := RequestLogger(logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	req := httptest.NewRequest("GET", "/api/v1/me", nil) // 无 Authorization 头
	h.ServeHTTP(httptest.NewRecorder(), req)
	var line map[string]any
	_ = json.Unmarshal(buf.Bytes(), &line)
	if line["tenant_id"] != "" || line["user_id"] != "" {
		t.Fatalf("opaque token 应降级为空字段: %v", line)
	}
	if line["status"] != float64(http.StatusOK) {
		t.Fatalf("默认状态应为 200: %v", line["status"])
	}
}

func TestDecodeJWTClaims(t *testing.T) {
	if got := DecodeJWTClaims(""); got != nil {
		t.Fatalf("空头应得 nil, got %v", got)
	}
	if got := DecodeJWTClaims("Bearer not-a-jwt"); got != nil {
		t.Fatalf("非 JWT 应得 nil, got %v", got)
	}
	claims := DecodeJWTClaims("Bearer " + fakeJWT(map[string]any{"sub": "u-9", "tenant_id": "t-9"}))
	if claims == nil || claims["sub"] != "u-9" || claims["tenant_id"] != "t-9" {
		t.Fatalf("claims 解析错误: %v", claims)
	}
}
