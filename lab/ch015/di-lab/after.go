// after.go — ch015 重构对照实验 after 臂。
//
// 同一业务逻辑改为构造函数注入：四个出站端口全部收窄为 interface（照
// lab-baseline 的 SaasAPI 形态：interface + var _ Iface = (*Impl)(nil) 编译期
// 断言 + 测试可注入 fake），装配语句从各函数体收敛到唯一组合根
// NewSnapshotServiceFromConfig。业务方法体内零获取语句。
package dilab

import (
	"context"
	"strings"
	"time"

	"dilab/internal/auth"
	"dilab/internal/config"
	"dilab/internal/gormlite"
	"dilab/internal/saas"
)

// ---- 出站端口（DI 缝：测试注入 fake 用，照 lab SaasAPI 形态）----

// IDP saas IdP 出站端口。
type IDP interface {
	Endpoint() string
}

var _ IDP = (*saas.IDPClient)(nil)

// Store 快照存储出站端口。
type Store interface {
	Set(key, value string) error
	Get(key string) (string, bool)
	Ping() error
}

var _ Store = (*gormlite.DB)(nil)

// HTTPClient 出站 HTTP 端口。
type HTTPClient interface {
	Timeout() time.Duration
}

var _ HTTPClient = (*saas.HTTPClient)(nil)

// Cache 快照缓存出站端口。
type Cache interface {
	TTL() time.Duration
	Put(key, value string)
}

var _ Cache = (*auth.SnapshotCache)(nil)

// SnapshotService after 形态：依赖经构造函数一次性注入，业务方法零获取语句。
type SnapshotService struct {
	idp    IDP
	db     Store
	client HTTPClient
	cache  Cache
}

// NewSnapshotService 构造（DI 缝：四个出站端口均可注入 fake，照 lab NewAuthService 形态）。
func NewSnapshotService(idp IDP, db Store, client HTTPClient, cache Cache) *SnapshotService {
	return &SnapshotService{idp: idp, db: db, client: client, cache: cache}
}

// NewSnapshotServiceFromConfig 组合根：before 臂分散在 3 个函数体的 12 条
// 获取语句在此收敛为 4 条，且全仓仅此一份。
func NewSnapshotServiceFromConfig(cfg *config.Config, dsn string) (*SnapshotService, error) {
	idp := cfg.SaasIDP()
	db, err := gormlite.Open(dsn)
	if err != nil {
		return nil, err
	}
	client := saas.NewHTTPClient(cfg.IDPBase, cfg.ClientID, cfg.ClientSecret, cfg.DefaultTenantID, cfg.ServiceClientID)
	cache := auth.NewSnapshotCache(cfg.CacheTTL)
	return NewSnapshotService(idp, db, client, cache), nil
}

// Create 建快照记录（与 before 臂业务体逐字对齐，仅依赖来源不同）。
func (s *SnapshotService) Create(ctx context.Context, name string) (string, error) {
	value := snapshotValue(s.idp.Endpoint(), s.client.Timeout(), s.cache.TTL())
	key := "snapshot:" + name
	if err := s.db.Set(key, value); err != nil {
		return "", err
	}
	s.cache.Put(key, value)
	return key, nil
}

// Get 读快照。
func (s *SnapshotService) Get(ctx context.Context, name string) (string, bool) {
	value, ok := s.db.Get("snapshot:" + name)
	if !ok || !strings.HasPrefix(value, s.idp.Endpoint()) {
		return "", false
	}
	if s.client.Timeout() <= 0 {
		return "", false
	}
	s.cache.Put("snapshot:"+name, value)
	return value, true
}

// Ping 健康检查。
func (s *SnapshotService) Ping(ctx context.Context) error {
	if s.idp.Endpoint() == "" {
		return errIDPUnset
	}
	if s.client.Timeout() <= 0 || s.cache.TTL() <= 0 {
		return errBadDeps
	}
	return s.db.Ping()
}
