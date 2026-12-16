// before.go — ch015 重构对照实验 before 臂。
//
// 刻意模拟 lab 仓真实痛点形态：依赖不经过构造函数进入服务，而是在每个业务
// 函数体内现取（cfg.SaasIDP / gormlite.Open≈gorm.Open / saas.NewHTTPClient /
// auth.NewSnapshotCache）。后果有三，均由本工程脚本与测试实证：
//  1. 同一装配语句在 N 个函数体重复（量纲 1/2，count_dup.py 计数）；
//  2. 依赖被焊死为实现类型，测试没有任何缝可替换（量纲 3，before=0）；
//  3. 装配语句分散在各函数体，每次调用新开一份连接/缓存，跨调用状态不共享
//     （量纲 4 + fake_test.go 行为对照）。
//
// 业务方法与 after.go 逐字对齐（除依赖获取方式外），保证对照公平。
package dilab

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"dilab/internal/auth"
	"dilab/internal/config"
	"dilab/internal/gormlite"
	"dilab/internal/saas"
)

// 两臂共用的业务错误与取值格式化（保持业务逻辑一字不差，只变依赖来源）。
var (
	errIDPUnset = errors.New("di-lab: idp endpoint not configured")
	errBadDeps  = errors.New("di-lab: bad dependency parameters")
)

func snapshotValue(endpoint string, timeout, ttl time.Duration) string {
	return fmt.Sprintf("%s|%d|%s", endpoint, int(timeout.Seconds()), ttl)
}

// BeforeSnapshotService before 形态：只持有配置原语，不持有任何依赖实例。
type BeforeSnapshotService struct {
	cfg *config.Config
	dsn string
}

// NewBeforeSnapshotService before 形态的"构造"：只透传配置，装配被推迟到
// 每个业务函数体内（这正是重复装配的起点）。
func NewBeforeSnapshotService(cfg *config.Config, dsn string) *BeforeSnapshotService {
	return &BeforeSnapshotService{cfg: cfg, dsn: dsn}
}

// Create 建快照记录。
func (s *BeforeSnapshotService) Create(ctx context.Context, name string) (string, error) {
	idp := s.cfg.SaasIDP()
	db, err := gormlite.Open(s.dsn)
	if err != nil {
		return "", err
	}
	client := saas.NewHTTPClient(s.cfg.IDPBase, s.cfg.ClientID, s.cfg.ClientSecret, s.cfg.DefaultTenantID, s.cfg.ServiceClientID)
	cache := auth.NewSnapshotCache(s.cfg.CacheTTL)
	value := snapshotValue(idp.Endpoint(), client.Timeout(), cache.TTL())
	key := "snapshot:" + name
	if err := db.Set(key, value); err != nil {
		return "", err
	}
	cache.Put(key, value)
	return key, nil
}

// Get 读快照（读路径同样全量现取：拿不到注入的依赖，只能重开一份）。
func (s *BeforeSnapshotService) Get(ctx context.Context, name string) (string, bool) {
	idp := s.cfg.SaasIDP()
	db, err := gormlite.Open(s.dsn)
	if err != nil {
		return "", false
	}
	client := saas.NewHTTPClient(s.cfg.IDPBase, s.cfg.ClientID, s.cfg.ClientSecret, s.cfg.DefaultTenantID, s.cfg.ServiceClientID)
	cache := auth.NewSnapshotCache(s.cfg.CacheTTL)
	value, ok := db.Get("snapshot:" + name)
	if !ok || !strings.HasPrefix(value, idp.Endpoint()) {
		return "", false
	}
	if client.Timeout() <= 0 {
		return "", false
	}
	cache.Put("snapshot:"+name, value)
	return value, true
}

// Ping 健康检查（同样四依赖现取）。
func (s *BeforeSnapshotService) Ping(ctx context.Context) error {
	idp := s.cfg.SaasIDP()
	db, err := gormlite.Open(s.dsn)
	if err != nil {
		return err
	}
	client := saas.NewHTTPClient(s.cfg.IDPBase, s.cfg.ClientID, s.cfg.ClientSecret, s.cfg.DefaultTenantID, s.cfg.ServiceClientID)
	cache := auth.NewSnapshotCache(s.cfg.CacheTTL)
	if idp.Endpoint() == "" {
		return errIDPUnset
	}
	if client.Timeout() <= 0 || cache.TTL() <= 0 {
		return errBadDeps
	}
	return db.Ping()
}
