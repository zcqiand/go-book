package seeder

import (
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// 固定演练键（c240xxxx 形式合法 UUID；同输入同结果，可反复重置）。
const (
	UserID     = "c2400000-0000-4000-8000-000000000001"
	TenantAID  = "c2400000-0000-4000-8000-000000000002" // 租户甲（订单）
	TenantBID  = "c2400000-0000-4000-8000-000000000003" // 租户乙（库存）
	MemberAID  = "c2400000-0000-4000-8000-000000000004"
	MemberBID  = "c2400000-0000-4000-8000-000000000005"
	ClientRow  = "c2400000-0000-4000-8000-000000000006"
	RoleAID    = "c2400000-0000-4000-8000-000000000007"
	RoleBID    = "c2400000-0000-4000-8000-000000000008"
	MenuAID    = "c2400000-0000-4000-8000-000000000009" // 「订单管理」
	MenuBID    = "c2400000-0000-4000-8000-00000000000a" // 「库存管理」
	Username   = "ch024_bob"
	Password   = "dev123456"
	ClientID   = "ch024-console"
	ClientSec  = "ch024-secret"
	RootMenuID = "00000000-0000-0000-0000-000000000000"
)

// Result 种子结果（打印给演练脚本对账）。
type Result struct {
	Database         string `json:"database"`
	UserID           string `json:"user_id"`
	Username         string `json:"username"`
	ClientID         string `json:"client_id"`
	TenantAID        string `json:"tenant_a_id"`
	TenantAName      string `json:"tenant_a_name"`
	TenantBID        string `json:"tenant_b_id"`
	TenantBName      string `json:"tenant_b_name"`
	TablesMigrated   int    `json:"tables_migrated"`
}

// EnsureDatabase 连 admin DSN（库 postgres）检查目标库，缺失则 CREATE。
// 只在调用方给定的 DSN 上执行；本演练 DSN 固定 127.0.0.1:54321。
func EnsureDatabase(adminDSN, dbname string) error {
	admin, err := open(adminDSN)
	if err != nil {
		return fmt.Errorf("连 admin 库失败: %w", err)
	}
	sqlDB, _ := admin.DB()
	defer func() { _ = sqlDB.Close() }()
	var n int64
	if err := admin.Raw("SELECT count(*) FROM pg_database WHERE datname = ?", dbname).Scan(&n).Error; err != nil {
		return fmt.Errorf("查 pg_database 失败: %w", err)
	}
	if n > 0 {
		return nil
	}
	if err := admin.Exec(fmt.Sprintf("CREATE DATABASE %q ENCODING 'UTF8'", dbname)).Error; err != nil {
		return fmt.Errorf("CREATE DATABASE 失败: %w", err)
	}
	slog.Info("database created", "name", dbname)
	return nil
}

// Reset 重置并种子化演练库：DROP 全表 → AutoMigrate → 固定键种子。
func Reset(dsn string) (*Result, error) {
	db, err := open(dsn)
	if err != nil {
		return nil, err
	}
	sqlDB, _ := db.DB()
	defer func() { _ = sqlDB.Close() }()

	for _, t := range []string{
		"tenant_member_role", "sys_role_menu", "sys_role", "sys_menu",
		"tenant_application", "oauth_refresh_token", "oauth_access_token",
		"oauth_client", "tenant_member", "sys_user", "tenant",
	} {
		if err := db.Exec("DROP TABLE IF EXISTS " + t + " CASCADE").Error; err != nil {
			return nil, fmt.Errorf("DROP %s 失败: %w", t, err)
		}
	}
	if err := migration(db); err != nil {
		return nil, fmt.Errorf("AutoMigrate 失败: %w", err)
	}
	if err := seed(db); err != nil {
		return nil, err
	}
	return &Result{
		Database:       "x029_ch024_verify",
		UserID:         UserID,
		Username:       Username,
		ClientID:       ClientID,
		TenantAID:      TenantAID,
		TenantAName:    "甲组订单租户",
		TenantBID:      TenantBID,
		TenantBName:    "乙组库存租户",
		TablesMigrated: len(allEntities()),
	}, nil
}

func seed(db *gorm.DB) error {
	now := time.Now()
	email := "ch024_bob@drill.local"
	pathA := "/orders"
	pathB := "/stock"
	rows := []func() *gorm.DB{
		func() *gorm.DB { return db.Create(&SysUser{
			Id: UserID, Username: Username, Password: "plain:" + Password,
			Email: &email, Status: 1, FailedAttempts: 0,
			CreatedAt: now, UpdatedAt: now,
		}) },
		func() *gorm.DB { return db.Create(&Tenant{
			Id: TenantAID, TenantKey: "ch024_t_a", Name: "甲组订单租户",
			Status: 1, CreatedAt: now, UpdatedAt: now,
		}) },
		func() *gorm.DB { return db.Create(&Tenant{
			Id: TenantBID, TenantKey: "ch024_t_b", Name: "乙组库存租户",
			Status: 1, CreatedAt: now, UpdatedAt: now,
		}) },
		func() *gorm.DB { return db.Create(&OauthClient{
			Id: ClientRow, ClientId: ClientID, ClientSecret: ClientSec,
			ClientName: "ch024 演练控制台",
			GrantTypes: "password authorization_code refresh_token",
			RedirectUris: "http://localhost/callback",
			AccessTokenValidity: 3600, RefreshTokenValidity: 2592000,
			AutoApprove: false, Status: 1, CreatedAt: now, UpdatedAt: now,
		}) },
		// 甲 membership 先建（登录链取 Order(created_at) 首条为当前租户）
		func() *gorm.DB { return db.Create(&TenantMember{
			Id: MemberAID, TenantId: TenantAID, UserId: UserID,
			IsOwner: true, Status: 1, CreatedAt: now, UpdatedAt: now,
		}) },
		// 乙 membership 晚 1 秒（ch022 fixtures 口径：created_at 定序）
		func() *gorm.DB { return db.Create(&TenantMember{
			Id: MemberBID, TenantId: TenantBID, UserId: UserID,
			IsOwner: false, Status: 1, CreatedAt: now.Add(time.Second), UpdatedAt: now,
		}) },
		func() *gorm.DB { return db.Create(&SysRole{
			Id: RoleAID, TenantId: TenantAID, ClientId: ClientID,
			RoleCode: "ch024_role_a", RoleName: "甲组角色", IsPreset: false,
			Status: 1, CreatedAt: now, UpdatedAt: now,
		}) },
		func() *gorm.DB { return db.Create(&SysRole{
			Id: RoleBID, TenantId: TenantBID, ClientId: ClientID,
			RoleCode: "ch024_role_b", RoleName: "乙组角色", IsPreset: false,
			Status: 1, CreatedAt: now, UpdatedAt: now,
		}) },
		func() *gorm.DB { return db.Create(&SysMenu{
			Id: MenuAID, ClientId: ClientID, ParentId: RootMenuID,
			Title: "订单管理", Type: 2, Path: &pathA, SortOrder: 1,
			Status: 1, CreatedAt: now,
		}) },
		func() *gorm.DB { return db.Create(&SysMenu{
			Id: MenuBID, ClientId: ClientID, ParentId: RootMenuID,
			Title: "库存管理", Type: 2, Path: &pathB, SortOrder: 1,
			Status: 1, CreatedAt: now,
		}) },
		func() *gorm.DB { return db.Create(&TenantMemberRole{MemberId: MemberAID, RoleId: RoleAID}) },
		func() *gorm.DB { return db.Create(&TenantMemberRole{MemberId: MemberBID, RoleId: RoleBID}) },
		func() *gorm.DB { return db.Create(&SysRoleMenu{RoleId: RoleAID, MenuId: MenuAID}) },
		func() *gorm.DB { return db.Create(&SysRoleMenu{RoleId: RoleBID, MenuId: MenuBID}) },
	}
	for _, r := range rows {
		if err := r().Error; err != nil {
			return fmt.Errorf("种子写入失败: %w", err)
		}
	}
	return nil
}

func open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
}
