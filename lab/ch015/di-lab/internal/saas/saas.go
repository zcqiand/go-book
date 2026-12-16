// Package saas — 模拟 lab 仓 saas 出站客户端。
//
// NewHTTPClient 签名照 lab-baseline v0.2.6 真实形态（五参：base/clientID/
// clientSecret/defaultTenantID/serviceClientID）。纯内存实现：本实验只量化
// 「依赖获取形态」差异，不发起任何真实网络请求（零 DB、零外呼纪律）。
package saas

import "time"

// IDPClient saas IdP 客户端（Config.SaasIDP 每次现取时新建实例）。
type IDPClient struct {
	Base string
}

// Endpoint IdP 端点。
func (c *IDPClient) Endpoint() string { return c.Base }

// HTTPClient saas 出站 HTTP 客户端。
type HTTPClient struct {
	base            string
	clientID        string
	clientSecret    string
	defaultTenantID string
	serviceClientID string
}

// NewHTTPClient 构造（签名与 lab-baseline v0.2.6 的 saas.NewHTTPClient 对齐）。
func NewHTTPClient(base, clientID, clientSecret, defaultTenantID, serviceClientID string) *HTTPClient {
	return &HTTPClient{
		base:            base,
		clientID:        clientID,
		clientSecret:    clientSecret,
		defaultTenantID: defaultTenantID,
		serviceClientID: serviceClientID,
	}
}

// Timeout 出站超时（真实仓为常量 30s 量级，这里保持同量级）。
func (c *HTTPClient) Timeout() time.Duration { return 30 * time.Second }
