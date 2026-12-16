// ch018 B 臂 N+1 复现与根治实测工程（隔离库 x029_ch018_verify，本机 PG 127.0.0.1:54321）
//
// 用途: 按 A 臂改锚后的复现矩阵——①迁移重放 ②四跳关联 seed ③I03 Set 写路径 N+1 复现
//
//	④根治两路线（预载批量/手写批量 upsert）⑤规避形态参照（I08/I02/ListMyTenants）。
//
// 输入: raw/migrations/ 下三件 drizzle 迁移 SQL（shared tag v0.3.9-20260924 抽取件，已对拍）
// Output: 控制台逐字实录（tee 进 raw/）；-mode bench -out results 结构化读数 JSON
// 是否确定性: 是（固定 UUID 家族 seed、固定 warmup/runs、语句条数断言、测前状态复位）
// 复用提示: 换章节改 dbName/UUID 常量与样本规模；换迁移改 migrationFiles
package main

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	pgHost   = "127.0.0.1"
	pgPort   = 54321
	pgUser   = "postgres"
	pgPass   = "postgres"
	pgAdmin  = "postgres" // 维护库：createdb 前置检查用
	dbName   = "x029_ch018_verify"
	tenantID = "11111111-1111-4111-8111-111111111801"
	userID   = "22222222-2222-4222-8222-222222222101" // ch018-alice
	roleIDN1 = "33333333-3333-4333-8333-333333333012" // role-r01：N+1 主样本角色
)

var migrationFiles = []string{
	"raw/migrations/0000_target_ddl.sql",
	"raw/migrations/0001_colorful_sugar_man.sql",
	"raw/migrations/0002_typical_reaper.sql",
}

func main() {
	mode := "bench"
	for i, a := range os.Args {
		if a == "-mode" && i+1 < len(os.Args) {
			mode = os.Args[i+1]
		}
	}
	var err error
	switch mode {
	case "dropdb":
		err = dropDatabase()
	case "migrate":
		err = runMigrate()
	case "seed":
		err = runSeed()
	case "counts":
		err = runCounts()
	case "bench":
		// -mode 对已由上方手工循环消费，flag.Parse 不认它——只剔除该对，其余 flag 交 bench 解析
		args := os.Args[:0]
		for i := 0; i < len(os.Args); i++ {
			if os.Args[i] == "-mode" && i+1 < len(os.Args) {
				i++
				continue
			}
			args = append(args, os.Args[i])
		}
		os.Args = args
		err = runBench()
	default:
		err = fmt.Errorf("unknown mode %q", mode)
	}
	if err != nil {
		fmt.Printf("FATAL: %v\n", err)
		os.Exit(1)
	}
}

func dsn(db string) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		pgHost, pgPort, pgUser, pgPass, db)
}

// adminOpen 连维护库 postgres，用于隔离库存在性检查与 CREATE DATABASE。
func adminOpen() (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn(pgAdmin)), &gorm.Config{
		Logger: silentLogger{},
	})
}

// ensureDatabase 若隔离库不存在则创建；存在则如实报告（pre-verified 语义）。
func ensureDatabase() (created bool, err error) {
	adb, err := adminOpen()
	if err != nil {
		return false, fmt.Errorf("connect admin db: %w", err)
	}
	sqlDB, err := adb.DB()
	if err != nil {
		return false, err
	}
	defer sqlDB.Close()
	var n int64
	adb.Raw("SELECT count(*) FROM pg_database WHERE datname = ?", dbName).Scan(&n)
	if n > 0 {
		fmt.Printf("DB exists (no create): %s\n", dbName)
		return false, nil
	}
	if err := adb.Exec(fmt.Sprintf(`CREATE DATABASE %q`, dbName)).Error; err != nil {
		return false, fmt.Errorf("create database: %w", err)
	}
	fmt.Printf("DB created: %s\n", dbName)
	return true, nil
}

// targetOpen 连隔离库；logger 由调用方定（seed=打印实录，bench=计数器不吃 IO 开销）。
func targetOpen(l logger.Interface) (*gorm.DB, error) {
	if _, err := ensureDatabase(); err != nil {
		return nil, err
	}
	return gorm.Open(postgres.Open(dsn(dbName)), &gorm.Config{Logger: l})
}

// statementCounter — 语句条数计数的确定性手段（方法登记：GORM logger Trace 逐条计数）。
// 依据（gorm v1.31.2 源码核verify）：Create/Update/Delete/Query/Raw/Exec 全部经
// processor.Execute 调用 Logger.Trace 恰一次；事务 Begin/Commit 不经 Trace——
// 计数即「应用侧下发到驱动的 SQL 语句数」，零噪声零漏计。
type statementCounter struct {
	mu   sync.Mutex
	n    int
	sqls []string
}

func (c *statementCounter) LogMode(logger.LogLevel) logger.Interface      { return c }
func (c *statementCounter) Info(context.Context, string, ...interface{})  {}
func (c *statementCounter) Warn(context.Context, string, ...interface{})  {}
func (c *statementCounter) Error(context.Context, string, ...interface{}) {}

func (c *statementCounter) Trace(_ context.Context, _ time.Time, fc func() (string, int64), err error) {
	sql, _ := fc()
	c.mu.Lock()
	if err != nil {
		c.n++ // 失败语句也计（失败即中止，计数仅用于诊断）
		c.sqls = append(c.sqls, "ERR: "+sql)
		c.mu.Unlock()
		return
	}
	c.n++
	c.sqls = append(c.sqls, sql)
	c.mu.Unlock()
}

func (c *statementCounter) reset() {
	c.mu.Lock()
	c.n = 0
	c.sqls = nil
	c.mu.Unlock()
}

func (c *statementCounter) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func (c *statementCounter) sqlSnapshot() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.sqls))
	copy(out, c.sqls)
	return out
}

type silentLogger struct{}

func (silentLogger) LogMode(logger.LogLevel) logger.Interface                        { return silentLogger{} }
func (silentLogger) Info(context.Context, string, ...interface{})                    {}
func (silentLogger) Warn(context.Context, string, ...interface{})                    {}
func (silentLogger) Error(context.Context, string, ...interface{})                   {}
func (silentLogger) Trace(context.Context, time.Time, func() (string, int64), error) {}

func nowMs() string { return time.Now().Format("15:04:05.000") }
