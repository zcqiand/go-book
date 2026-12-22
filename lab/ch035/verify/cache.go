package main

// cache.go — 键形 / 缓存载荷 / TTL 与抖动常量（ch35 两级缓存的公共底座）。
// 键形沿用 ch20 verify 逐字口径：rbac:role_menus:tenant:<tenantId>:role:<roleId>
// （租户段前置，防串租户；分段键构造器是隔离的第一道闸）。

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrNotFound 回源判定「查无此角色」（与 ch20/ saas-baseline locateRole 同口径）。
var ErrNotFound = errors.New("role not found in tenant")

// TTL 与容量常量（ch20 侧 TTL 是注入参数+调用点字面量；ch35 升级为具名常量，
// 每个常量对应一种防护语义，段二b 实测口径按此引用）。
const (
	// l1Capacity 正向 L1 容量（条目数；expirable.LRU 容量淘汰与 TTL 双限并存）。
	l1Capacity = 256
	// l1NegCapacity 负缓存 L1 容量（空值哨兵独立一层，容量独立）。
	l1NegCapacity = 64
	// l1TTL L1 正向条目 TTL（expirable 全局形态：写时刷新、读不续期、惰性淘汰）。
	l1TTL = 30 * time.Second
	// l1NegTTL L1 负条目 TTL。负条目单独一层：expirable 全局 TTL 形态受限，
	// 正负共用一层会让哨兵吃到正向长 TTL，语义失真——分两层各自持 TTL。
	l1NegTTL = 5 * time.Second
	// l2TTLBase L2 TTL 基值（ch20 基线 60s 口径承接）。
	l2TTLBase = 60 * time.Second
	// l2JitterSpread L2 TTL 随机抖动幅度（雪崩防护：真实 TTL=l2TTLBase+[0,spread)，
	// 防大量键同刻写入导致同刻集中到期、回源洪峰）。
	l2JitterSpread = 10 * time.Second
	// negativeTTL L2 空值哨兵 TTL（穿透防护：查无此角色也缓存，短 TTL 压住穿透洪峰）。
	negativeTTL = 5 * time.Second
)

// roleMenusKey 分段键（逐段显式，租户段必须存在）——ch20 verify cache.go L21-23 逐字承接。
func roleMenusKey(tenantID, roleID string) string {
	return fmt.Sprintf("rbac:role_menus:tenant:%s:role:%s", tenantID, roleID)
}

// roleMenusKeyMissingTenant 负测用的错误键形态：漏带租户段（模拟键拼写 bug），ch20 同名承接。
func roleMenusKeyMissingTenant(roleID string) string {
	return fmt.Sprintf("rbac:role_menus:role:%s", roleID)
}

// GrantPayload 缓存值（镜像 saas-baseline List 聚合视图 RoleMenuGrant，ch20 同形）。
type GrantPayload struct {
	RoleID    string   `json:"role_id"`
	TenantID  string   `json:"tenant_id"`
	MenuIDs   []string `json:"menu_ids"`
	UpdatedAt string   `json:"updated_at"`
}

// l2Envelope L2 存储封套：正向载荷与空值哨兵共用一个键空间，靠 Negative 位区分。
// （哨兵不另立键形，写链 DEL 一个键同时清掉两种语义——失效面不膨胀。）
type l2Envelope struct {
	Negative bool          `json:"negative"`
	Payload  *GrantPayload `json:"payload,omitempty"`
}

// GrantSource 回源查询面（*Store 满足；测试用替身亦可，ch20 同口径）。
type GrantSource interface {
	RoleGrant(ctx context.Context, tenantID, roleID string) ([]string, time.Time, error)
}

// GrantSink 写面（*Store 满足）：角色菜单整批替换（写链的 DB 段）。
type GrantSink interface {
	SetRoleMenus(ctx context.Context, roleID string, menuIDs []string) error
}

// GrantStore manager 依赖的完整 DB 面。
type GrantStore interface {
	GrantSource
	GrantSink
}

// randSource 抖动随机源抽象（*rand.Rand 天然满足）。抽成接口是为了测试注入
// 确定性源：雪崩防护的抖动必须可断言分布界，不能靠真实挂钟碰运气。
type randSource interface {
	Int63n(n int64) int64
}

// jitterTTL TTL 基值 + [0, spread) 随机抖动（雪崩防护，具名函数）。
// spread<=0 或无随机源时退化为裸基值（测试可借此断言退化分支）。
func jitterTTL(base, spread time.Duration, rng randSource) time.Duration {
	if spread <= 0 || rng == nil {
		return base
	}
	return base + time.Duration(rng.Int63n(int64(spread)))
}
