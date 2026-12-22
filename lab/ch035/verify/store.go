package main

// store.go — PG 回源查询面（ch20 verify store.go 逐字承接，隔离库改名 x029_ch035_verify）。
// 等价简化自 saas-baseline internal/impl/service/tenant_role_menus_service.go 的 List：
//   baseline: locateRole(先查 role 行校验 tenant) → pluck sys_role_menu.menu_id 升序
//   本工程  : 单条 SQL 完成 role 行+租户校验，再 pluck 菜单（两次往返合一，语义等价）

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// 隔离库口径（禁碰共享实例；禁自清，批末清理池统一处置）。
const (
	verifyDB  = "x029_ch035_verify"
	adminDSN  = "postgres://postgres:postgres@127.0.0.1:54321/postgres"
	verifyDSN = "postgres://postgres:postgres@127.0.0.1:54321/x029_ch035_verify"
)

// Store PG 访问面。
type Store struct {
	pool *pgxpool.Pool
}

func newStore(ctx context.Context, dsn string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 4
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

// RoleGrant 回源读角色菜单授权集（等价 baseline List 聚合视图 RoleMenuGrant）。
// found=false / tenant 不匹配 → ErrNotFound（与 baseline locateRole 同口径）。
func (s *Store) RoleGrant(ctx context.Context, tenantID, roleID string) ([]string, time.Time, error) {
	var updatedAt time.Time
	err := s.pool.QueryRow(ctx,
		"SELECT updated_at FROM sys_role WHERE id=$1 AND tenant_id=$2",
		roleID, tenantID).Scan(&updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, time.Time{}, ErrNotFound
	}
	if err != nil {
		return nil, time.Time{}, err
	}
	rows, err := s.pool.Query(ctx,
		"SELECT menu_id FROM sys_role_menu WHERE role_id=$1 ORDER BY menu_id", roleID)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer rows.Close()
	menuIDs := []string{}
	for rows.Next() {
		var mid string
		if err := rows.Scan(&mid); err != nil {
			return nil, time.Time{}, err
		}
		menuIDs = append(menuIDs, mid)
	}
	if err := rows.Err(); err != nil {
		return nil, time.Time{}, err
	}
	sort.Strings(menuIDs)
	return menuIDs, updatedAt, nil
}

// SetRoleMenus 写路径（角色菜单变更）：全量替换 role 的菜单集 + touch updated_at。
// 简化自 baseline Set 的事务语义（锁行/差量换成 delete+insert，验证目的等价；
// baseline 的逐 menu_id Count 探活循环=N+1 病灶，本章失效设计绕开此循环语义）。
func (s *Store) SetRoleMenus(ctx context.Context, roleID string, menuIDs []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "DELETE FROM sys_role_menu WHERE role_id=$1", roleID); err != nil {
		return err
	}
	for _, mid := range menuIDs {
		if _, err := tx.Exec(ctx,
			"INSERT INTO sys_role_menu (role_id, menu_id) VALUES ($1,$2)", roleID, mid); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx,
		"UPDATE sys_role SET updated_at=now() WHERE id=$1", roleID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RoleUpdatedAt 读角色 updated_at（段二b 窗口实测校验写入提交点用）。
func (s *Store) RoleUpdatedAt(ctx context.Context, roleID string) (time.Time, error) {
	var updatedAt time.Time
	err := s.pool.QueryRow(ctx,
		"SELECT updated_at FROM sys_role WHERE id=$1", roleID).Scan(&updatedAt)
	return updatedAt, err
}
