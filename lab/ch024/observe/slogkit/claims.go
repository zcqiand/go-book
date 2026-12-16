// Package slogkit — ch024 写作期教学片段：slog 结构化日志接入。
// 纯标准库（log/slog + net/http + encoding/base64 + encoding/json），零三方依赖。
package slogkit

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// DecodeJWTClaims 从 Authorization 头（"Bearer <jwt>"）解出 payload claims。
// 故意不验签：边缘日志层只做「可读化」，鉴权与租户判断永远在上游守卫
// （真源 = 演示服务的 TenantGuard / 生产框架的过滤器链）。token 不是标准
// 三段式（opaque token、缺 payload 段）时返回 nil——调用方降级为空字段，
// 不报错、不阻塞请求。
func DecodeJWTClaims(authHeader string) map[string]any {
	token := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(authHeader), "Bearer "))
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil
	}
	return claims
}
