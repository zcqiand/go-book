// Package seeder — ch024 定位演练隔离库准备（只准 x029_ch024_verify@127.0.0.1:54321）。
//
// entities.go：复制自 saas-baseline/internal/gen/entity 的 L4 codegen 产物
// （DB-First scaffold，禁手改口径随复制迁移——本复制件只做演练库表结构对齐，
// 正式 schema SSOT 仍是 baseline 仓 scaffold 件）。
// seed 口径=ch022 fixtures（用户+租户+active membership+oauth client+第二租户），
// 但键全部固定值；每次执行先 DROP 全表后重建，同输入同结果（可复跑）。
// lesson 对齐：种子一律应用侧显式赋 Id/时间戳/状态位，不依赖 DB DEFAULT。
package seeder

import (
	"time"

	"gorm.io/gorm"
)

// Tenant maps public.tenant.
type Tenant struct {
	Id        string    `gorm:"column:id;type:uuid;primaryKey"`
	TenantKey string    `gorm:"column:tenant_key"`
	Name      string    `gorm:"column:name"`
	Status    int16     `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (Tenant) TableName() string { return "tenant" }

// SysUser maps public.sys_user.
type SysUser struct {
	Id             string     `gorm:"column:id;type:uuid;primaryKey"`
	Username       string     `gorm:"column:username"`
	Password       string     `gorm:"column:password"`
	Email          *string    `gorm:"column:email"`
	Mobile         *string    `gorm:"column:mobile"`
	Status         int16      `gorm:"column:status"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
	FailedAttempts int32      `gorm:"column:failed_attempts"`
	LockedUntil    *time.Time `gorm:"column:locked_until"`
}

func (SysUser) TableName() string { return "sys_user" }

// TenantMember maps public.tenant_member.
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

// OauthClient maps public.oauth_client.
type OauthClient struct {
	Id                   string    `gorm:"column:id;type:uuid;primaryKey"`
	ClientId             string    `gorm:"column:client_id"`
	ClientSecret         string    `gorm:"column:client_secret"`
	ClientName           string    `gorm:"column:client_name"`
	GrantTypes           string    `gorm:"column:grant_types"`
	RedirectUris         string    `gorm:"column:redirect_uris"`
	Scopes               *string   `gorm:"column:scopes"`
	AccessTokenValidity  int32     `gorm:"column:access_token_validity"`
	RefreshTokenValidity int32     `gorm:"column:refresh_token_validity"`
	AutoApprove          bool      `gorm:"column:auto_approve"`
	Status               int16     `gorm:"column:status"`
	CreatedAt            time.Time `gorm:"column:created_at"`
	UpdatedAt            time.Time `gorm:"column:updated_at"`
}

func (OauthClient) TableName() string { return "oauth_client" }

// OauthAccessToken maps public.oauth_access_token.
type OauthAccessToken struct {
	Id          string    `gorm:"column:id;type:uuid;primaryKey"`
	TokenId     string    `gorm:"column:token_id"`
	AccessToken string    `gorm:"column:access_token"`
	ClientId    string    `gorm:"column:client_id"`
	UserId      *string   `gorm:"column:user_id;type:uuid"`
	TenantId    *string   `gorm:"column:tenant_id;type:uuid"`
	Scope       *string   `gorm:"column:scope"`
	TokenType   string    `gorm:"column:token_type"`
	ExpiresAt   time.Time `gorm:"column:expires_at"`
	Revoked     bool      `gorm:"column:revoked"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

func (OauthAccessToken) TableName() string { return "oauth_access_token" }

// OauthRefreshToken maps public.oauth_refresh_token.
type OauthRefreshToken struct {
	Id            string    `gorm:"column:id;type:uuid;primaryKey"`
	RefreshToken  string    `gorm:"column:refresh_token"`
	AccessTokenId string    `gorm:"column:access_token_id;type:uuid"`
	ClientId      string    `gorm:"column:client_id"`
	UserId        *string   `gorm:"column:user_id;type:uuid"`
	TenantId      *string   `gorm:"column:tenant_id;type:uuid"`
	ExpiresAt     time.Time `gorm:"column:expires_at"`
	Revoked       bool      `gorm:"column:revoked"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

func (OauthRefreshToken) TableName() string { return "oauth_refresh_token" }

// TenantApplication maps public.tenant_application.
type TenantApplication struct {
	Id         string     `gorm:"column:id;type:uuid;primaryKey"`
	TenantId   string     `gorm:"column:tenant_id;type:uuid"`
	ClientId   string     `gorm:"column:client_id"`
	Status     int16      `gorm:"column:status"`
	ExpireTime *time.Time `gorm:"column:expire_time"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
}

func (TenantApplication) TableName() string { return "tenant_application" }

// SysMenu maps public.sys_menu.
type SysMenu struct {
	Id        string    `gorm:"column:id;type:uuid;primaryKey"`
	ClientId  string    `gorm:"column:client_id"`
	ParentId  string    `gorm:"column:parent_id;type:uuid"`
	Title     string    `gorm:"column:title"`
	Type      int16     `gorm:"column:type"`
	Path      *string   `gorm:"column:path"`
	Component *string   `gorm:"column:component"`
	Perms     *string   `gorm:"column:perms"`
	Icon      *string   `gorm:"column:icon"`
	SortOrder int32     `gorm:"column:sort_order"`
	Status    int16     `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (SysMenu) TableName() string { return "sys_menu" }

// SysRole maps public.sys_role.
type SysRole struct {
	Id          string    `gorm:"column:id;type:uuid;primaryKey"`
	TenantId    string    `gorm:"column:tenant_id;type:uuid"`
	ClientId    string    `gorm:"column:client_id"`
	RoleCode    string    `gorm:"column:role_code"`
	RoleName    string    `gorm:"column:role_name"`
	Description *string   `gorm:"column:description"`
	IsPreset    bool      `gorm:"column:is_preset"`
	Status      int16     `gorm:"column:status"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (SysRole) TableName() string { return "sys_role" }

// SysRoleMenu maps public.sys_role_menu（复合主键）。
type SysRoleMenu struct {
	RoleId string `gorm:"column:role_id;type:uuid;primaryKey"`
	MenuId string `gorm:"column:menu_id;type:uuid;primaryKey"`
}

func (SysRoleMenu) TableName() string { return "sys_role_menu" }

// TenantMemberRole maps public.tenant_member_role（复合主键）。
type TenantMemberRole struct {
	MemberId string `gorm:"column:member_id;type:uuid;primaryKey"`
	RoleId   string `gorm:"column:role_id;type:uuid;primaryKey"`
}

func (TenantMemberRole) TableName() string { return "tenant_member_role" }

// allEntities AutoMigrate 全集（登录链 + me 链 + 菜单授权链全部触表）。
func allEntities() []any {
	return []any{
		&Tenant{}, &SysUser{}, &TenantMember{}, &OauthClient{},
		&OauthAccessToken{}, &OauthRefreshToken{}, &TenantApplication{},
		&SysMenu{}, &SysRole{}, &SysRoleMenu{}, &TenantMemberRole{},
	}
}

// migration GORM 建表/种子共用。
func migration(db *gorm.DB) error {
	return db.AutoMigrate(allEntities()...)
}
