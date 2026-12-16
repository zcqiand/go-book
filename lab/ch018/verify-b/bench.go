package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"x029ch018b/entity"
)

// 语句条数预期（确定性断言口径；A 臂改锚后矩阵）：
//
//	set_n1         = 1(locate) + 1(lock) + 1(delete NOT IN) + 54×(count+create=2) + 1(touch) + 1(reload) = 113
//	cure_preload   = 1+1+1 + 1(预载既有授权集) + 1(批量补插) + 1+1 = 7
//	cure_raw       = 1+1+1 + 1(手写批量 upsert ON CONFLICT) + 1+1 = 6
//	avoid_i08      = 4（分段 Pluck 恒 4 条，仓内实码形态）
//	avoid_i02      = 2（locate + Pluck，仓内实码形态）
//	list_my_tenants= 1+3（1+N：members 1 条 + 每成员 role_ids 1 条 × 3 membership）
var expectedStmts = map[string]int{
	"set_n1": 113, "cure_preload": 7, "cure_raw": 6,
	"avoid_i08": 4, "avoid_i02": 2, "list_my_tenants": 4,
}

type benchResult struct {
	Impl          string    `json:"impl"`
	Shape         string    `json:"shape_note"`
	Warmup        int       `json:"warmup_runs"`
	Runs          int       `json:"measured_runs"`
	StmtCount     int       `json:"stmt_count"`
	StmtExpected  int       `json:"stmt_count_expected"`
	CountAssert   string    `json:"count_assert"`
	AvgNs         float64   `json:"avg_ns"`
	AvgUs         float64   `json:"avg_us"`
	PerRunMs      []float64 `json:"per_run_ms"`
	SQLFirstRun   []string  `json:"sql_sample_first_run"`
	SemanticCheck string    `json:"semantic_check"`
}

type implDef struct {
	note   string
	reset  func(*gorm.DB) error // 计时段外状态复位（写路径用：每轮测前清空授权集，保证 2N 循环恒发生）
	run    func(*gorm.DB) error
	verify func(*gorm.DB) error // 计时后语义等价性验收（写行结果一致）
}

func runBench() error {
	implFlag := flag.String("impl", "all", "comma list: set_n1,cure_preload,cure_raw,avoid_i08,avoid_i02,list_my_tenants")
	warmupN := flag.Int("warmup", 5, "warmup runs before measurement")
	runsN := flag.Int("runs", 50, "measured runs (avg basis)")
	out := flag.String("out", "", "write JSON per impl: <out>-<impl>.json")
	flag.Parse()

	names := strings.Split(*implFlag, ",")
	if len(names) == 1 && names[0] == "all" {
		names = []string{"set_n1", "cure_preload", "cure_raw", "avoid_i08", "avoid_i02", "list_my_tenants"}
	}
	for _, n := range names {
		if _, ok := implTable[n]; !ok {
			return fmt.Errorf("unknown impl %q", n)
		}
	}

	db, err := targetOpen(silentLogger{})
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	for _, name := range names {
		def := implTable[name]
		res := measure(db, name, def, *warmupN, *runsN)
		printResult(res)
		if *out != "" {
			path := fmt.Sprintf("%s-%s.json", *out, name)
			b, _ := json.MarshalIndent(res, "", "  ")
			if err := os.WriteFile(path, b, 0644); err != nil {
				return err
			}
			fmt.Printf("result written: %s\n", path)
		}
	}
	return nil
}

// measure — 固定口径：warmup 轮热身（丢弃读数、预热连接池与 PG 计划缓存），runs 轮计时取 avg。
// 禁 median/P95 进对照表（卡面口径）；每轮语句条数必须与预期一致，漂移即中止（确定性护栏）。
// 写路径 impl 每轮测前先复位状态（计时段外），保证逐行循环 2N 条恒发生、轮间状态同一起点。
func measure(base *gorm.DB, name string, def implDef, warmup, runs int) benchResult {
	counter := &statementCounter{}
	expect := expectedStmts[name]
	// 每 impl 一个 gorm 实例但共享同一底层连接池：池状态全 impl 等同且已预热，
	// 计数器作为该实例的 logger 生效（Trace 恰一次/语句，Begin/Commit 不经 Trace）
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: base.Statement.ConnPool}), &gorm.Config{Logger: counter})
	if err != nil {
		fmt.Printf("FATAL: open %s counted db: %v\n", name, err)
		os.Exit(1)
	}

	for i := 0; i < warmup; i++ {
		if def.reset != nil {
			if err := def.reset(db); err != nil {
				fmt.Printf("FATAL: reset %s warmup %d: %v\n", name, i+1, err)
				os.Exit(1)
			}
		}
		counter.reset()
		if err := def.run(db); err != nil {
			fmt.Printf("FATAL: warmup %s run %d: %v\n", name, i+1, err)
			os.Exit(1)
		}
		if counter.count() != expect {
			fmt.Printf("FATAL: %s warmup stmt count %d != expected %d\n", name, counter.count(), expect)
			dumpStmts(counter)
			os.Exit(1)
		}
	}

	res := benchResult{Impl: name, Shape: def.note, Warmup: warmup, Runs: runs, StmtExpected: expect}
	var total time.Duration
	for i := 0; i < runs; i++ {
		if def.reset != nil {
			if err := def.reset(db); err != nil {
				fmt.Printf("FATAL: reset %s run %d: %v\n", name, i+1, err)
				os.Exit(1)
			}
		}
		counter.reset()
		t0 := time.Now()
		if err := def.run(db); err != nil {
			fmt.Printf("FATAL: measured %s run %d: %v\n", name, i+1, err)
			os.Exit(1)
		}
		d := time.Since(t0)
		if counter.count() != expect {
			fmt.Printf("FATAL: %s measured run %d stmt count %d != expected %d\n", name, i+1, counter.count(), expect)
			os.Exit(1)
		}
		if i == 0 {
			res.StmtCount = counter.count()
			res.SQLFirstRun = counter.sqlSnapshot()
		}
		total += d
		res.PerRunMs = append(res.PerRunMs, float64(d.Nanoseconds())/1e6)
	}
	res.AvgNs = float64(total.Nanoseconds()) / float64(runs)
	res.AvgUs = res.AvgNs / 1000
	res.CountAssert = "PASS"
	if def.verify != nil {
		if err := def.verify(db); err != nil {
			res.SemanticCheck = "FAIL: " + err.Error()
			fmt.Printf("FATAL: semantic check %s: %v\n", name, err)
			os.Exit(1)
		}
		res.SemanticCheck = "PASS"
	}
	return res
}

func dumpStmts(c *statementCounter) {
	sqls := c.sqlSnapshot()
	for i, s := range sqls {
		if i >= 20 && i < len(sqls)-5 {
			continue
		}
		fmt.Printf("  [%02d] %s\n", i+1, firstLine(s))
	}
}

func printResult(r benchResult) {
	fmt.Printf("=== impl=%s shape=%q warmup=%d runs=%d stmts=%d (expect %d, %s) avg=%.3fus (%.0fns) semantic=%s\n",
		r.Impl, r.Shape, r.Warmup, r.Runs, r.StmtCount, r.StmtExpected, r.CountAssert,
		r.AvgUs, r.AvgNs, r.SemanticCheck)
}

// requestedMenus — Set 主样本请求集 = 全 54 菜单（与 seed menuID 同源公式，升序去重后一致）。
func requestedMenus() []string {
	out := make([]string, 0, 54)
	for r := 1; r <= 9; r++ {
		for k := 1; k <= menusPerRole; k++ {
			out = append(out, fmt.Sprintf("55555555-5555-4555-8555-5555%02d%02d5555", r, k))
		}
	}
	return out
}

// resetGrants — 写路径每轮测前复位：清空主样本角色授权集，使「全 54 缺失 → 2N 循环」恒发生。
func resetGrants(db *gorm.DB) error {
	return db.Where("role_id = ?", roleIDN1).Delete(&entity.SysRoleMenu{}).Error
}

// verifyGrants — 语义等价性验收：授权集 == 请求集（写行结果一致），updated_at 已 touch。
func verifyGrants(db *gorm.DB) error {
	var got []string
	if err := db.Model(&entity.SysRoleMenu{}).Where("role_id = ?", roleIDN1).
		Order("menu_id").Pluck("menu_id", &got).Error; err != nil {
		return err
	}
	want := requestedMenus()
	if len(got) != len(want) {
		return fmt.Errorf("grants %d != requested %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			return fmt.Errorf("grants mismatch at %d: got %s want %s", i, got[i], want[i])
		}
	}
	var role entity.SysRole
	if err := db.Where("id = ?", roleIDN1).First(&role).Error; err != nil {
		return err
	}
	if role.UpdatedAt.IsZero() {
		return fmt.Errorf("updated_at not touched")
	}
	return nil
}

// locateRole — I03 Set 语义的第一跳（镜像仓内 locateRole：First + 跨租户 404 语义）。
func locateRole(db *gorm.DB) (*entity.SysRole, error) {
	var role entity.SysRole
	if err := db.Where("id = ?", roleIDN1).First(&role).Error; err != nil {
		return nil, err
	}
	if role.TenantId != tenantID {
		return nil, fmt.Errorf("role not in tenant")
	}
	return &role, nil
}

var implTable = map[string]implDef{
	"set_n1": {note: "I03 Set 写路径 N+1 基线（仓内实码形态：逐行 count+create 循环）",
		reset: resetGrants, run: runSetN1, verify: verifyGrants},
	"cure_preload": {note: "根治路线①预载批量：一次预载既有授权集替代 N 次逐行 COUNT + GORM 批量补插（教学片段级）",
		reset: resetGrants, run: runCurePreload, verify: verifyGrants},
	"cure_raw": {note: "根治路线②手写批量 upsert：单条 INSERT..ON CONFLICT DO NOTHING 替代逐行循环（教学片段级）",
		reset: resetGrants, run: runCureRaw, verify: verifyGrants},
	"avoid_i08": {note: "规避形态参照 I08 GetMyMenus：分段 Pluck 恒 4 条（仓内实码形态）",
		run: runAvoidI08},
	"avoid_i02": {note: "规避形态参照 I02 List：locate + Pluck 恒 2 条（仓内实码形态）",
		run: runAvoidI02},
	"list_my_tenants": {note: "对照样本 ListMyTenants 1+N：members 1 条 + 每成员 role_ids 1 条（仓内实码形态）",
		run: runListMyTenants},
}

// runSetN1 — I03 Set 写路径基线：镜像仓内 tenant_role_menus_service.go Set 形态
// （快照 v0.2.6-20261215 逐字形态：locate→锁行→删不在集→逐行 COUNT+CREATE→touch→回读）。
func runSetN1(db *gorm.DB) error {
	requested := requestedMenus()
	role, err := locateRole(db)
	if err != nil {
		return err
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		var locked entity.SysRole
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", role.Id).First(&locked).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ? AND menu_id NOT IN ?", locked.Id, requested).
			Delete(&entity.SysRoleMenu{}).Error; err != nil {
			return err
		}
		for _, mid := range requested {
			var n int64
			if err := tx.Model(&entity.SysRoleMenu{}).
				Where("role_id = ? AND menu_id = ?", locked.Id, mid).Count(&n).Error; err != nil {
				return err
			}
			if n == 0 {
				if err := tx.Create(&entity.SysRoleMenu{RoleId: locked.Id, MenuId: mid}).Error; err != nil {
					return err
				}
			}
		}
		return tx.Model(&entity.SysRole{}).Where("id = ?", locked.Id).
			Update("updated_at", time.Now()).Error
	})
	if err != nil {
		return err
	}
	var reloaded entity.SysRole
	if err := db.Where("id = ?", role.Id).First(&reloaded).Error; err != nil {
		return err
	}
	return nil
}

// runCurePreload — 根治路线①：写路径的「预加载」语义——逐行 COUNT×N 换成一次
// 「预载既有授权集」（SELECT WHERE menu_id IN 请求集），缺口一次性批量 Create。
// 外层语义（锁行/删不在集/touch/回读）与基线逐字一致，写行结果等价（verifyGrants 验收）。
func runCurePreload(db *gorm.DB) error {
	requested := requestedMenus()
	role, err := locateRole(db)
	if err != nil {
		return err
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		var locked entity.SysRole
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", role.Id).First(&locked).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ? AND menu_id NOT IN ?", locked.Id, requested).
			Delete(&entity.SysRoleMenu{}).Error; err != nil {
			return err
		}
		// 一次预载既有授权（替代 N 次逐行 COUNT）
		var existing []string
		if err := tx.Model(&entity.SysRoleMenu{}).
			Where("role_id = ? AND menu_id IN ?", locked.Id, requested).
			Pluck("menu_id", &existing).Error; err != nil {
			return err
		}
		existingSet := map[string]bool{}
		for _, id := range existing {
			existingSet[id] = true
		}
		missing := make([]entity.SysRoleMenu, 0, len(requested))
		for _, mid := range requested {
			if !existingSet[mid] {
				missing = append(missing, entity.SysRoleMenu{RoleId: locked.Id, MenuId: mid})
			}
		}
		if len(missing) > 0 {
			if err := tx.Create(&missing).Error; err != nil { // 批量补插：一条 INSERT 多 VALUES
				return err
			}
		}
		return tx.Model(&entity.SysRole{}).Where("id = ?", locked.Id).
			Update("updated_at", time.Now()).Error
	})
	if err != nil {
		return err
	}
	var reloaded entity.SysRole
	if err := db.Where("id = ?", role.Id).First(&reloaded).Error; err != nil {
		return err
	}
	return nil
}

// runCureRaw — 根治路线②：手写单条批量 upsert（INSERT..VALUES 多行 ON CONFLICT DO NOTHING），
// 幂等与逐行 count+create 语义等价（已存在即跳过），一条 SQL 消化整个循环。
func runCureRaw(db *gorm.DB) error {
	requested := requestedMenus()
	role, err := locateRole(db)
	if err != nil {
		return err
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		var locked entity.SysRole
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", role.Id).First(&locked).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ? AND menu_id NOT IN ?", locked.Id, requested).
			Delete(&entity.SysRoleMenu{}).Error; err != nil {
			return err
		}
		// 手写批量 upsert：占位符按行展开（54 行 × 2 列 = 108 个占位参数）
		var sb strings.Builder
		sb.WriteString("INSERT INTO sys_role_menu (role_id, menu_id) VALUES ")
		args := make([]interface{}, 0, len(requested)*2)
		for i, mid := range requested {
			if i > 0 {
				sb.WriteString(",")
			}
			sb.WriteString("(?, ?)")
			args = append(args, locked.Id, mid)
		}
		sb.WriteString(" ON CONFLICT DO NOTHING")
		if err := tx.Exec(sb.String(), args...).Error; err != nil {
			return err
		}
		return tx.Model(&entity.SysRole{}).Where("id = ?", locked.Id).
			Update("updated_at", time.Now()).Error
	})
	if err != nil {
		return err
	}
	var reloaded entity.SysRole
	if err := db.Where("id = ?", role.Id).First(&reloaded).Error; err != nil {
		return err
	}
	return nil
}

// runAvoidI08 — I08 GetMyMenus 仓内实码形态：member→member_role→role_menu→sys_menu
// 四段式 Pluck/Find，恒 4 条（多跳 join 以 IN 集合分段消化，仓内已规避 N+1）。
func runAvoidI08(db *gorm.DB) error {
	var memberIDs []string
	if err := db.Model(&entity.TenantMember{}).Where("user_id = ?", userID).
		Pluck("id", &memberIDs).Error; err != nil {
		return err
	}
	var roleIDs []string
	if err := db.Model(&entity.TenantMemberRole{}).Where("member_id IN ?", memberIDs).
		Pluck("role_id", &roleIDs).Error; err != nil {
		return err
	}
	var menuIDs []string
	if err := db.Model(&entity.SysRoleMenu{}).Where("role_id IN ?", roleIDs).
		Distinct().Pluck("menu_id", &menuIDs).Error; err != nil {
		return err
	}
	var menus []entity.SysMenu
	if err := db.Where("id IN ?", menuIDs).Find(&menus).Error; err != nil {
		return err
	}
	return nil
}

// runAvoidI02 — I02 List 仓内实码形态：locate（First）+ Pluck 授权集，恒 2 条。
func runAvoidI02(db *gorm.DB) error {
	role, err := locateRole(db)
	if err != nil {
		return err
	}
	var menuIDs []string
	if err := db.Model(&entity.SysRoleMenu{}).Where("role_id = ?", role.Id).
		Order("menu_id").Pluck("menu_id", &menuIDs).Error; err != nil {
		return err
	}
	return nil
}

// runListMyTenants — ListMyTenants 仓内实码形态（1+N 对照样本）：
// members 一条 + 每成员一条 role_ids Pluck（family.Membership 内联展开）。
func runListMyTenants(db *gorm.DB) error {
	var members []entity.TenantMember
	if err := db.Where("user_id = ? AND status = ?", userID, 1).
		Order("created_at").Find(&members).Error; err != nil {
		return err
	}
	for i := range members {
		var roleIds []string
		if err := db.Model(&entity.TenantMemberRole{}).
			Where("member_id = ?", members[i].Id).
			Order("role_id").
			Pluck("role_id", &roleIds).Error; err != nil {
			return err
		}
	}
	return nil
}
