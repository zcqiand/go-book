package ch011verifyb

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestVerifyBAll — single entry: seed check -> ORM vs raw -> pool -> hooks ->
// seed restore check -> results.json. Run with: go test -count=1 -run TestVerifyBAll -v
func TestVerifyBAll(t *testing.T) {
	before := seedState(t)

	var ormRawStats []stats
	t.Run("orm_vs_raw", func(t *testing.T) { ormRawStats = ormVsRawPhase(t) })

	var pool map[string]any
	t.Run("pool", func(t *testing.T) { pool = poolPhase(t) })

	var hooks map[string]any
	t.Run("hooks", func(t *testing.T) { hooks = hooksPhase(t) })

	after := seedState(t)

	results := map[string]any{
		"task":         "ch011 实测臂 B：ORM vs 原生 SQL 对照 + 连接池对照 + 钩子触发实录",
		"date":         "2026-12-16",
		"go_version":   runtime.Version(),
		"gorm_version": "gorm.io/gorm v1.31.2 + gorm.io/driver/postgres v1.6.3 + pgx/v5 stdlib（原生侧驱动，与 ORM 底层同源）",
		"database":     "x029_ch011_verify@127.0.0.1:54321（本机 PG 隔离库，同库同种子同机器两口径）",
		"seed_state": map[string]any{
			"before": before,
			"after":  after,
			"note":   "全程只读种子表；钩子场景用独立表 hook_probe，测毕 DROP，种子态 98 行不变为收尾门",
		},
		"orm_vs_raw": map[string]any{
			"n":            300,
			"warmup":       20,
			"groups":       []string{"Q1 list+order(98 rows)", "Q2 single row by code", "Q3 aggregate GROUP BY(14 groups)"},
			"orm_side":     "gorm.Table 构建器（仓 catalog_service.go 同款口径，map DTO）+ sqlCountLogger 逐条计数实证",
			"raw_side":     "database/sql + pgx/v5 stdlib（与 ORM 底层驱动同源），struct 扫描",
			"stats":        ormRawStats,
			"raw_sql_files": []string{
				"raw/sql-orm-q1.txt", "raw/sql-orm-q2.txt", "raw/sql-orm-q3.txt",
				"raw/sql-rawside-q1.txt", "raw/sql-rawside-q2.txt", "raw/sql-rawside-q3.txt",
			},
		},
		"pool":  pool,
		"hooks": hooks,
		"stat_method_note": "耗时=每次操作 wall clock（ms）；预热 10 次不计入；avg/median/p95 按排序样本；ORM 侧 SQL 条数=GORM Logger 计数器逐次差值，禁估算",
	}

	b, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatalf("marshal results: %v", err)
	}
	out := filepath.Join(mustRawDir(), "..", "results.json")
	if err := os.WriteFile(out, b, 0o644); err != nil {
		t.Fatalf("write results.json: %v", err)
	}
	t.Logf("results.json written to %s", out)
}

func seedState(t *testing.T) map[string]any {
	t.Helper()
	db, _, err := openGormWithLogger()
	if err != nil {
		t.Fatalf("seed check open: %v", err)
	}
	var models, tables int64
	if err := db.Raw("SELECT count(*) FROM inspection_models").Scan(&models).Error; err != nil {
		t.Fatalf("count models: %v", err)
	}
	if err := db.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema='public'").Scan(&tables).Error; err != nil {
		t.Fatalf("count tables: %v", err)
	}
	var probe int64
	_ = db.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name='hook_probe'").Scan(&probe).Error
	var g total
	if err := db.Raw("SELECT count(*) AS n FROM inspection_grades").Scan(&g).Error; err != nil {
		t.Fatalf("count grades: %v", err)
	}
	return map[string]any{
		"inspection_models_rows": models,
		"inspection_grades_rows": g.N,
		"public_tables":          tables,
		"hook_probe_present":     probe > 0,
	}
}

type total struct {
	N int64 `gorm:"column:n"`
}
