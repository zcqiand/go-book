package verify

// real_test.go — 真库路线：本机 PG 127.0.0.1:54321（postgres/postgres），隔离库
// x029_ch022_verify；两表级最小 DDL（列名/类型对齐 saas gen/entity 反推口径）。
// 对齐两仓真实测试形态（internal/testsupport/db.go：真 PG + DATABASE_URL，
// 本仓禁 migrate/seed → DDL/seed 全部 verify 工程内手建，写作期新增口径）。

import (
	"fmt"
	"os"
	"sync"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	verifyDSN  = "postgres://postgres:postgres@127.0.0.1:54321/x029_ch022_verify?sslmode=disable"
	adminDSN   = "postgres://postgres:postgres@127.0.0.1:54321/postgres?sslmode=disable"
	verifyName = "x029_ch022_verify"
)

const ddl = `
DROP TABLE IF EXISTS tenant_member;
DROP TABLE IF EXISTS sys_user;
CREATE TABLE sys_user (
  id uuid PRIMARY KEY,
  username text NOT NULL,
  password text NOT NULL DEFAULT '',
  email text,
  mobile text,
  status smallint NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL
);
CREATE TABLE tenant_member (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  user_id uuid NOT NULL,
  member_name text,
  is_owner boolean NOT NULL DEFAULT false,
  status smallint NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL
);`

var (
	realOnce  sync.Once
	realDB    *gorm.DB
	realErr   error
)

// openReal 确保隔离库存在并建最小 DDL（每次测试进程重建，幂等）。
func openReal(t *testing.T) *gorm.DB {
	t.Helper()
	realOnce.Do(func() {
		admin, err := gorm.Open(postgres.Open(adminDSN), &gorm.Config{Logger: logger.Discard})
		if err != nil {
			realErr = fmt.Errorf("连本机 PG(127.0.0.1:54321) 失败: %w", err)
			return
		}
		var cnt int64
		if err := admin.Raw("SELECT count(*) FROM pg_database WHERE datname = ?", verifyName).Scan(&cnt).Error; err != nil {
			realErr = fmt.Errorf("查 pg_database 失败: %w", err)
			return
		}
		if cnt == 0 {
			if err := admin.Exec("CREATE DATABASE " + verifyName).Error; err != nil {
				realErr = fmt.Errorf("建隔离库失败: %w", err)
				return
			}
		}
		if sqlDB, err := admin.DB(); err == nil {
			_ = sqlDB.Close()
		}
		db, err := gorm.Open(postgres.Open(verifyDSN), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
		if err != nil {
			realErr = fmt.Errorf("连隔离库失败: %w", err)
			return
		}
		if err := db.Exec(ddl).Error; err != nil {
			realErr = fmt.Errorf("建最小 DDL 失败: %w", err)
			return
		}
		realDB = db
	})
	if realErr != nil {
		t.Fatalf("真库路线初始化失败: %v", realErr)
	}
	t.Cleanup(func() {
		if sqlDB, err := realDB.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return realDB
}

type realHarness struct {
	dbh *gorm.DB
}

func (h *realHarness) db() *gorm.DB     { return h.dbh }
func (h *realHarness) suiteName() string { return "real" }

func (h *realHarness) install(t *testing.T, c testCase) {
	t.Helper()
	if err := h.dbh.Exec("TRUNCATE sys_user, tenant_member").Error; err != nil {
		t.Fatalf("TRUNCATE 失败: %v", err)
	}
	var members []TenantMember
	var userRows []SysUser
	switch c.fixture {
	case "empty":
		// 无数据
	case "tiebreak":
		members, userRows = tiebreakFixture()
	default:
		members, userRows = mainFixtureMembers()
	}
	for i := range userRows {
		if err := h.dbh.Create(&userRows[i]).Error; err != nil {
			t.Fatalf("seed sys_user 失败: %v", err)
		}
	}
	for i := range members {
		m := members[i]
		if err := h.dbh.Create(&m).Error; err != nil {
			t.Fatalf("seed tenant_member 失败: %v", err)
		}
	}
}

func TestRealSuite(t *testing.T) {
	if os.Getenv("CH022_SUITE") != "" && os.Getenv("CH022_SUITE") != "real" {
		t.Skip("CH022_SUITE 限定其它路线")
	}
	db := openReal(t)
	runSuite(t, &realHarness{dbh: db})
}
