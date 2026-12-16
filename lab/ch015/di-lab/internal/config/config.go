// Package config — 模拟 lab 仓配置对象。
//
// SaasIDP() 每次调用新建 IdP 客户端：刻意复刻 lab 仓「函数体内 config.SaasIDP()
// 现取」的重复获取形态，使 before 臂的计数有真实语义对应。
package config

import (
	"time"

	"dilab/internal/saas"
)

// Config 应用配置。
type Config struct {
	IDPEndpoint     string
	IDPBase         string
	ClientID        string
	ClientSecret    string
	DefaultTenantID string
	ServiceClientID string
	CacheTTL        time.Duration
}

// SaasIDP 现取 IdP 客户端（每次新建实例，模拟重复获取）。
func (c *Config) SaasIDP() *saas.IDPClient { return &saas.IDPClient{Base: c.IDPEndpoint} }
