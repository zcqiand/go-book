// 写作期引入的教学片段，非冻结 tag v0.2.6-20261210 存量。
//
// Package govclient — 治理版出站客户端：超时包装 + 熔断接入 + 降级路径。
//
// 对照基线（lab 冻结 tag v0.2.6-20261210 原生 idp_client.go）：
// 仅 &http.Client{Timeout: 10s} 一处超时，熔断/降级零实现。
// 治理口径（stdlib 零新依赖）：
//  1. 超时分层：context.WithTimeout 2s 级（< 原生 10s，hang 场景快速失败）；
//  2. 熔断：连续失败达阈值 → open，open 期请求不发上游（ErrOpen 快速失败）；
//  3. 降级：上游不可用（含 ErrOpen）时次要功能放弃、主功能走兜底值保持可用。
package govclient

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"chaos-verify/internal/breaker"
)

// Client 治理版客户端（形态对齐 idp_client：单一出站入口）。
type Client struct {
	base    string
	http    *http.Client
	br      *breaker.Breaker
	timeout time.Duration // 单次调用超时（context.WithTimeout）
}

// New 构造。timeout 建议 2s 级（教学口径，<原生 10s）。
func New(base string, timeout time.Duration, br *breaker.Breaker) *Client {
	return &Client{
		base:    base,
		http:    &http.Client{}, // 无 Client.Timeout，超时全靠 ctx deadline（分层可控）
		br:      br,
		timeout: timeout,
	}
}

// ErrUnavailable 上游不可用的统一归并（对齐原生 ErrUpstreamUnavailable 语义）。
type ErrUnavailable struct{ Cause error }

func (e ErrUnavailable) Error() string { return "upstream unavailable: " + e.Cause.Error() }
func (e ErrUnavailable) Unwrap() error { return e.Cause }

// Call 单次上游调用：熔断判定 → 2s 级超时包装 → 结果回灌熔断器。
func (c *Client) Call(ctx context.Context, path string, body []byte) (json.RawMessage, error) {
	if err := c.br.Allow(); err != nil {
		return nil, ErrUnavailable{Cause: err} // open 期：零上游消耗快速失败
	}
	cctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodPost, c.base+path, bytesReader(body))
	if err != nil {
		return nil, ErrUnavailable{Cause: err}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.br.Record(false)
		return nil, ErrUnavailable{Cause: err} // 网络/超时 → 失败计数+1
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		c.br.Record(false)
		return nil, ErrUnavailable{Cause: err5xx(resp.StatusCode)}
	}
	var out json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		c.br.Record(false)
		return nil, ErrUnavailable{Cause: err}
	}
	c.br.Record(true)
	return out, nil
}

// Feature 降级形态示例：主功能=读租户名（兜底默认值保持可用），
// 次要功能=读上游个性化横幅（失败即放弃，返回 nil 不影响主流程）。
type Feature struct{ c *Client }

func NewFeature(c *Client) *Feature { return &Feature{c: c} }

// TenantName 主功能：上游不可用时降级为默认租户名（主功能保持）。
func (f *Feature) TenantName(ctx context.Context, id string) string {
	raw, err := f.c.Call(ctx, "/api/v1/tenants/"+id, nil)
	if err != nil {
		return "default-tenant" // 降级兜底值
	}
	var m map[string]string
	if json.Unmarshal(raw, &m) == nil && m["name"] != "" {
		return m["name"]
	}
	return "default-tenant"
}

// Banner 次要功能：上游不可用时直接放弃（nil），主流程不受影响。
func (f *Feature) Banner(ctx context.Context) *string {
	raw, err := f.c.Call(ctx, "/api/v1/banner", nil)
	if err != nil {
		return nil // 次要功能放弃
	}
	s := string(raw)
	return &s
}

type err5xx int

func (e err5xx) Error() string { return "upstream 5xx" }
