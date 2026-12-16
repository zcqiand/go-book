// Package verify — ch022 B 臂实测：真库 vs mock 缺陷捕获对比。
//
// chain.go：成员列表查询链（对齐 saas-identity-platform-go 冻结 tag
// v0.2.6-20261215 的 TenantMembersService.List 主查询链，两表级最小口径：
// sys_user / tenant_member；视图装配去 roles 化——真仓 FlatUserView 另查
// tenant_member_role，本工程按卡上「两表级」口径裁掉，链查询形状逐句保真）。
// 依赖版本 = xr-know-029/version-lock.json tech_stack 口径（gorm v1.31.2 /
// driver postgres v1.6.3）；sqlmock 仅 verify 工程用，不进两仓冻结依赖。
package verify

import (
	"time"

	"gorm.io/gorm"
)

// SysUser maps public.sys_user（最小列集；列名/类型对齐 gen/entity/sys_user.go）。
type SysUser struct {
	Id        string    `gorm:"column:id;type:uuid;primaryKey"`
	Username  string    `gorm:"column:username"`
	Password  string    `gorm:"column:password"`
	Email     *string   `gorm:"column:email"`
	Mobile    *string   `gorm:"column:mobile"`
	Status    int16     `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (SysUser) TableName() string { return "sys_user" }

// TenantMember maps public.tenant_member（最小列集；列名/类型对齐
// gen/entity/tenant_member.go；真仓实体无 DeletedAt——软删除不在链上）。
type TenantMember struct {
	Id         string    `gorm:"column:id;type:uuid;primaryKey"`
	TenantId   string    `gorm:"column:tenant_id;type:uuid"`
	UserId     string    `gorm:"column:user_id;type:uuid"`
	MemberName *string   `gorm:"column:member_name"`
	IsOwner    bool      `gorm:"column:is_owner"`
	Status     int16     `gorm:"column:status"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (TenantMember) TableName() string { return "tenant_member" }

// MemberStatus / MemberStatusCode 对齐 family/dicts.go（smallint 枚举映射）。
func MemberStatus(v int16) string {
	switch v {
	case 1:
		return "active"
	case 2:
		return "invited"
	case 3:
		return "suspended"
	default:
		return "disabled"
	}
}

func MemberStatusCode(s string) int16 {
	switch s {
	case "active":
		return 1
	case "invited":
		return 2
	case "suspended":
		return 3
	default:
		return 0
	}
}

// SUT 被测函数签名（List 原型；缺陷变体同签名，测试经 SUTFor 换装）。
type SUT func(db *gorm.DB, tenantID, status string, page, pageSize int) (map[string]any, error)

// flatView 扁平视图（去 roles 化的 FlatUserView 最小面）。user 为 nil（孤儿
// member 行）时 username 落空串——真仓语义是「缺行条目整条滤掉」（见 List 的
// continue），本函数只为缺陷变体 D2 提供不 panic 的兜底渲染。
func flatView(m *TenantMember, u *SysUser) map[string]any {
	username := ""
	if u != nil {
		username = u.Username
	}
	return map[string]any{
		"id":        m.Id,
		"user_id":   m.UserId,
		"tenant_id": m.TenantId,
		"username":  username,
		"status":    MemberStatus(m.Status),
		"joined_at": m.CreatedAt,
	}
}

// List 成员列表：status 过滤 DB 级（total=过滤后计数）；createdAt DESC,id ASC；
// member 无对应 user 行的条目被滤掉。逐句移植真仓 TenantMembersService.List
// （v0.2.6-20261215），仅视图装配去 roles 化。
func List(db *gorm.DB, tenantID, status string, page, pageSize int) (map[string]any, error) {
	q := db.Where("tenant_id = ?", tenantID)
	if status != "" {
		q = q.Where("status = ?", MemberStatusCode(status))
	}
	var total int64
	if err := q.Model(&TenantMember{}).Count(&total).Error; err != nil {
		return nil, err
	}
	var window []TenantMember
	if err := q.Order("created_at DESC, id ASC").
		Limit(pageSize).Offset(page*pageSize).Find(&window).Error; err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(window))
	for i := range window {
		userIDs = append(userIDs, window[i].UserId)
	}
	var users []SysUser
	if len(userIDs) > 0 {
		if err := db.Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			return nil, err
		}
	}
	byID := make(map[string]*SysUser, len(users))
	for i := range users {
		byID[users[i].Id] = &users[i]
	}
	items := []map[string]any{}
	for i := range window {
		user, ok := byID[window[i].UserId]
		if !ok {
			continue
		}
		items = append(items, flatView(&window[i], user))
	}
	return map[string]any{
		"items":     items,
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	}, nil
}

// ListD1 缺陷①：跨租户泄漏——tenant_id WHERE 双双漏掉（count 与 window 同漏）。
func ListD1(db *gorm.DB, tenantID, status string, page, pageSize int) (map[string]any, error) {
	q := db // [D1] 真仓: db.Where("tenant_id = ?", tenantID)——租户过滤被漏
	if status != "" {
		q = q.Where("status = ?", MemberStatusCode(status))
	}
	var total int64
	if err := q.Model(&TenantMember{}).Count(&total).Error; err != nil {
		return nil, err
	}
	var window []TenantMember
	if err := q.Order("created_at DESC, id ASC").
		Limit(pageSize).Offset(page*pageSize).Find(&window).Error; err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(window))
	for i := range window {
		userIDs = append(userIDs, window[i].UserId)
	}
	var users []SysUser
	if len(userIDs) > 0 {
		if err := db.Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			return nil, err
		}
	}
	byID := make(map[string]*SysUser, len(users))
	for i := range users {
		byID[users[i].Id] = &users[i]
	}
	items := []map[string]any{}
	for i := range window {
		user, ok := byID[window[i].UserId]
		if !ok {
			continue
		}
		items = append(items, flatView(&window[i], user))
	}
	return map[string]any{
		"items":     items,
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	}, nil
}

// ListD2 缺陷②：NULL/缺行语义偏差——孤儿 member 行（无 user 行）不再滤除，
// 以空视图混入条目（真仓语义：continue 跳过）。
func ListD2(db *gorm.DB, tenantID, status string, page, pageSize int) (map[string]any, error) {
	q := db.Where("tenant_id = ?", tenantID)
	if status != "" {
		q = q.Where("status = ?", MemberStatusCode(status))
	}
	var total int64
	if err := q.Model(&TenantMember{}).Count(&total).Error; err != nil {
		return nil, err
	}
	var window []TenantMember
	if err := q.Order("created_at DESC, id ASC").
		Limit(pageSize).Offset(page*pageSize).Find(&window).Error; err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(window))
	for i := range window {
		userIDs = append(userIDs, window[i].UserId)
	}
	var users []SysUser
	if len(userIDs) > 0 {
		if err := db.Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			return nil, err
		}
	}
	byID := make(map[string]*SysUser, len(users))
	for i := range users {
		byID[users[i].Id] = &users[i]
	}
	items := []map[string]any{}
	for i := range window {
		user := byID[window[i].UserId] // [D2] 真仓: ok 判定 + continue 滤掉缺行
		items = append(items, flatView(&window[i], user))
	}
	return map[string]any{
		"items":     items,
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	}, nil
}

// ListD3 缺陷③：分页 count 与 limit 口径不一致——total 在 status 过滤应用前
// 计数（count 漏 status 过滤，window 口径不变）。
func ListD3(db *gorm.DB, tenantID, status string, page, pageSize int) (map[string]any, error) {
	var total int64
	// [D3] 真仓: total 在 q（含 status 过滤）上计数——此处漏掉 status
	if err := db.Where("tenant_id = ?", tenantID).Model(&TenantMember{}).Count(&total).Error; err != nil {
		return nil, err
	}
	q := db.Where("tenant_id = ?", tenantID)
	if status != "" {
		q = q.Where("status = ?", MemberStatusCode(status))
	}
	var window []TenantMember
	if err := q.Order("created_at DESC, id ASC").
		Limit(pageSize).Offset(page*pageSize).Find(&window).Error; err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(window))
	for i := range window {
		userIDs = append(userIDs, window[i].UserId)
	}
	var users []SysUser
	if len(userIDs) > 0 {
		if err := db.Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			return nil, err
		}
	}
	byID := make(map[string]*SysUser, len(users))
	for i := range users {
		byID[users[i].Id] = &users[i]
	}
	items := []map[string]any{}
	for i := range window {
		user, ok := byID[window[i].UserId]
		if !ok {
			continue
		}
		items = append(items, flatView(&window[i], user))
	}
	return map[string]any{
		"items":     items,
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	}, nil
}

// ListD4 缺陷④：分页 Offset 口径缺陷——Offset(page)（漏乘 pageSize），窗口
// 错位。
func ListD4(db *gorm.DB, tenantID, status string, page, pageSize int) (map[string]any, error) {
	q := db.Where("tenant_id = ?", tenantID)
	if status != "" {
		q = q.Where("status = ?", MemberStatusCode(status))
	}
	var total int64
	if err := q.Model(&TenantMember{}).Count(&total).Error; err != nil {
		return nil, err
	}
	var window []TenantMember
	if err := q.Order("created_at DESC, id ASC").
		Limit(pageSize).Offset(page).Find(&window).Error; err != nil { // [D4] 真仓: Offset(page*pageSize)
		return nil, err
	}
	userIDs := make([]string, 0, len(window))
	for i := range window {
		userIDs = append(userIDs, window[i].UserId)
	}
	var users []SysUser
	if len(userIDs) > 0 {
		if err := db.Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			return nil, err
		}
	}
	byID := make(map[string]*SysUser, len(users))
	for i := range users {
		byID[users[i].Id] = &users[i]
	}
	items := []map[string]any{}
	for i := range window {
		user, ok := byID[window[i].UserId]
		if !ok {
			continue
		}
		items = append(items, flatView(&window[i], user))
	}
	return map[string]any{
		"items":     items,
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	}, nil
}

// sutRegistry 缺陷换装登记（base=无缺陷基线）。
var sutRegistry = map[string]SUT{
	"base": List,
	"d1":   ListD1,
	"d2":   ListD2,
	"d3":   ListD3,
	"d4":   ListD4,
}

// SUTFor 按 CH022_SUT 取被测函数；未知名回退 base。
func SUTFor(name string) SUT {
	if sut, ok := sutRegistry[name]; ok {
		return sut
	}
	return List
}
