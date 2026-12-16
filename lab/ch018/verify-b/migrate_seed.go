package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"x029ch018b/entity"
)

// runMigrate — uuid-ossp 前置步（迁移文件不自带，家族 ensureExtensions 同款）+ 三迁移逐语句重放。
// 逐语句而非整包 apply：每条语句的执行时长逐字留痕，重放证据粒度对齐 ch017 口径。
// 注：迁移 0000 的 ADD CONSTRAINT 段不带 IF NOT EXISTS（非全幂等），重放前必须 dropdb 回空库起点。
func runMigrate() error {
	db, err := targetOpen(silentLogger{})
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	t0 := time.Now()
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`).Error; err != nil {
		return fmt.Errorf("create extension uuid-ossp: %w", err)
	}
	fmt.Printf("[%s] preamble: CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\" OK (%dms)\n",
		nowMs(), time.Since(t0).Milliseconds())

	for _, file := range migrationFiles {
		raw, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}
		parts := strings.Split(string(raw), "--> statement-breakpoint")
		fmt.Printf("[%s] migration %s: %d statements\n", nowMs(), file, len(parts))
		ok, skip, fail := 0, 0, 0
		for i, p := range parts {
			// 注释行剥掉后再判空：drizzle 允许纯注释语句段，工具面如实判 no-op 不虚报执行
			stmt := stripComments(p)
			if strings.TrimSpace(stmt) == "" {
				skip++
				fmt.Printf("  [%02d] SKIP (comment-only)\n", i+1)
				continue
			}
			st := time.Now()
			if err := db.Exec(stmt).Error; err != nil {
				fail++
				fmt.Printf("  [%02d] FAIL (%dms): %v\n  SQL=%s\n", i+1, time.Since(st).Milliseconds(), err, firstLine(stmt))
				return fmt.Errorf("migration %s statement %d failed: %w", file, i+1, err)
			}
			ok++
			fmt.Printf("  [%02d] OK (%dms) %s\n", i+1, time.Since(st).Milliseconds(), firstLine(stmt))
		}
		fmt.Printf("  -> ok=%d skip=%d fail=%d\n", ok, skip, fail)
	}
	fmt.Printf("[%s] all migrations applied to %s\n", nowMs(), dbName)
	return nil
}

func stripComments(s string) string {
	var kept []string
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "--") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if t != "" {
			if len(t) > 100 {
				t = t[:100]
			}
			return t
		}
	}
	return ""
}

// seed 规模（卡面口径 1 租户 × 3 用户 × 每人 3 角色 × 每角色 6 菜单；另按 A 臂改锚
// 追加 2 个空租户 + alice 跨租户 membership，供 ListMyTenants 1+N 对照样本放大到 1+3）：
// oauth_client 1 / tenant 3 / sys_user 3 / tenant_member 5 / sys_role 9 /
// tenant_member_role 9 / sys_menu 54 / sys_role_menu 54。
//
// 口径说明：生成桩无 autoCreateTime 标签，GORM Create 会把零值字段全量入参——
// 因此 Id/时间戳/状态位全部应用侧显式赋值（零值 uuid 会撞 22P02，实测踩坑见 raw/03 首跑失败件）。
const (
	rolesPerMember = 3
	menusPerRole   = 6
)

var extraTenants = []struct{ id, key, name string }{
	{"11111111-1111-4111-8111-111111111802", "ch018-beta", "Beta ch018 verify"},
	{"11111111-1111-4111-8111-111111111803", "ch018-gamma", "Gamma ch018 verify"},
}

func runSeed() error {
	// Info 级：GORM 默认 logger 逐条打印 INSERT SQL，seed 实录直接落 raw（计数模式不用它，免 IO 污染耗时）
	db, err := targetOpen(logger.Default.LogMode(logger.Info))
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	now := time.Now()

	// 为什么在应用侧生成固定 UUID：不用 DEFAULT uuid_generate_v4()，让
	// member→role→menu 的关联键在 seed 与查询两侧可静态推演、逐条核对
	client := entity.OauthClient{
		Id:                   "99999999-9999-4999-8999-999999999801",
		ClientId:             "lab-ch018",
		ClientSecret:         "ch018-secret-not-real",
		ClientName:           "ch018 verify client",
		GrantTypes:           "client_credentials",
		RedirectUris:         "http://localhost/callback",
		AccessTokenValidity:  7200,   // 与 0000 DDL 默认值同口径
		RefreshTokenValidity: 2592000,
		Status:               1,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	mustCreate(db, &client)

	mustCreate(db, &entity.Tenant{Id: tenantID, TenantKey: "ch018-acme", Name: "ACME ch018 verify",
		Status: 1, CreatedAt: now, UpdatedAt: now})
	for _, t := range extraTenants {
		mustCreate(db, &entity.Tenant{Id: t.id, TenantKey: t.key, Name: t.name,
			Status: 1, CreatedAt: now, UpdatedAt: now})
	}

	userIDs := []string{
		"22222222-2222-4222-8222-222222222101", // alice
		"22222222-2222-4222-8222-222222222102", // bob
		"22222222-2222-4222-8222-222222222103", // carol
	}
	// alice 3 membership（t1 owner + t2 + t3 空），bob/carol 各 1（t1）
	memberIDs := []string{
		"44444444-4444-4444-8444-444444444101", // alice@t1 → r01-r03
		"44444444-4444-4444-8444-444444444102", // alice@t2（无角色，ListMyTenants 1+N 放大用）
		"44444444-4444-4444-8444-444444444103", // alice@t3（无角色）
		"44444444-4444-4444-8444-444444444104", // bob@t1 → r04-r06
		"44444444-4444-4444-8444-444444444105", // carol@t1 → r07-r09
	}
	names := []string{"ch018-alice", "ch018-bob", "ch018-carol"}
	for i, uid := range userIDs {
		mustCreate(db, &entity.SysUser{Id: uid, Username: names[i], Password: "pw-ch018-" + names[i],
			Status: 1, CreatedAt: now, UpdatedAt: now})
	}
	tenantsForMember := []string{tenantID, extraTenants[0].id, extraTenants[1].id, tenantID, tenantID}
	for i, mid := range memberIDs {
		name := names[0]
		if i == 3 {
			name = names[1]
		} else if i == 4 {
			name = names[2]
		}
		mustCreate(db, &entity.TenantMember{
			Id: mid, TenantId: tenantsForMember[i], UserId: userIDs[memberUser(i)],
			MemberName: strPtr(name), IsOwner: i == 0, Status: 1,
			CreatedAt: now, UpdatedAt: now,
		})
	}

	roleID := func(r int) string {
		return fmt.Sprintf("33333333-3333-4333-8333-333333333%02d2", r) // 末组 12 位 hex：33%02d2
	}
	menuID := func(r, k int) string {
		// 末组 12 位十六进制：5555 + r(2) + k(2) + 5555，全 hex 合法
		return fmt.Sprintf("55555555-5555-4555-8555-5555%02d%02d5555", r, k)
	}

	// 角色按成员独占：alice@t1→r01-03，bob→r04-06，carol→r07-09；
	// 菜单按角色独占（角色 r_i 独占 6 条），Set 主样本请求全 54 菜单集时逐行循环真实放大到 108 条
	memberOfRole := map[int]string{1: memberIDs[0], 2: memberIDs[0], 3: memberIDs[0],
		4: memberIDs[3], 5: memberIDs[3], 6: memberIDs[3],
		7: memberIDs[4], 8: memberIDs[4], 9: memberIDs[4]}
	for r := 1; r <= 9; r++ {
		mustCreate(db, &entity.SysRole{
			Id: roleID(r), TenantId: tenantID, ClientId: client.ClientId,
			RoleCode: fmt.Sprintf("role-r%02d", r), RoleName: fmt.Sprintf("ch018 role %02d", r),
			IsPreset: false, Status: 1, CreatedAt: now, UpdatedAt: now,
		})
		if memberOfRole[r] != "" {
			mustCreate(db, &entity.TenantMemberRole{MemberId: memberOfRole[r], RoleId: roleID(r)})
		}
		for k := 1; k <= menusPerRole; k++ {
			mustCreate(db, &entity.SysMenu{
				Id: menuID(r, k), ClientId: client.ClientId,
				ParentId:  "00000000-0000-0000-0000-000000000000",
				Title:     fmt.Sprintf("菜单-R%02d-%d", r, k),
				Type:      2, Path: strPtr(fmt.Sprintf("/r%02d/m%d", r, k)),
				SortOrder: int32(k), Status: 1, CreatedAt: now,
			})
			mustCreate(db, &entity.SysRoleMenu{RoleId: roleID(r), MenuId: menuID(r, k)})
		}
	}
	return runCounts()
}

func memberUser(i int) int {
	switch i {
	case 3:
		return 1
	case 4:
		return 2
	default:
		return 0
	}
}

func mustCreate(db *gorm.DB, v any) {
	if err := db.Create(v).Error; err != nil {
		fmt.Printf("FATAL: seed create %T failed: %v\n", v, err)
		os.Exit(1)
	}
}

func strPtr(s string) *string { return &s }

// runCounts — 逐表行数清点（seed 后验收，raw 实录）。
func runCounts() error {
	db, err := targetOpen(silentLogger{})
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	fmt.Println("--- row counts ---")
	for _, table := range []string{"oauth_client", "tenant", "sys_user", "tenant_member",
		"sys_role", "tenant_member_role", "sys_menu", "sys_role_menu"} {
		var n int64
		if err := db.Table(table).Count(&n).Error; err != nil {
			return err
		}
		fmt.Printf("%-20s %d\n", table, n)
	}
	// 关联基数核验：alice@t1 的 3 角色 × 6 菜单 = 18 条授权菜单（四跳闭环口径，读路径主样本）
	var joined int64
	if err := db.Raw(`SELECT count(*) FROM tenant_member m
		JOIN tenant_member_role mr ON mr.member_id = m.id
		JOIN sys_role r ON r.id = mr.role_id
		JOIN sys_role_menu rm ON rm.role_id = r.id
		JOIN sys_menu menu ON menu.id = rm.menu_id
		WHERE m.user_id = ? AND m.tenant_id = ?`, userID, tenantID).Scan(&joined).Error; err != nil {
		return err
	}
	fmt.Printf("four-hop joined rows for alice@t1: %d (expect 3*6 = 18)\n", joined)
	return nil
}
