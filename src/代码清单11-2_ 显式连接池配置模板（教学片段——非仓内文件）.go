package main

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// openPooledDB 打开数据库并显式配置连接池。
// 仓内实况是零配置（main.go 在 gorm.Open 之后未做任何池参数设置），
// 本清单的参数档位取自 ch011 verify-b 实测工程的显式池对照档。
func openPooledDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	// gorm.DB 只是封装层，池参数真正生效在底层 *sql.DB 上，须先经 db.DB() 取出
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// MaxOpenConns 对齐并发 worker 数（实测场景为 8 个 goroutine），再大也只是让请求排队
	sqlDB.SetMaxOpenConns(8)
	// MaxIdleConns 与 open 取同值：闲时保留全部连接，避免下一轮请求重新建连。
	// 缺省值是 2，8 路并发下会反复建连断连（建连 churn），实测把 200 操作的轮耗时拉高到约 9.5 倍
	sqlDB.SetMaxIdleConns(8)
	// ConnMaxLifetime 兜底陈旧连接：存活超过 30 分钟的连接被替换，防对端断连后拿到死连接
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	// 可选：ConnMaxIdleTime 回收闲置过久的连接，进一步压缩对端空闲超时的风险面
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	return db, nil
}

func main() {
	if _, err := openPooledDB("postgres://postgres@127.0.0.1:54321/appdb"); err != nil {
		log.Fatalf("数据库连接不可用: %v", err)
	}
}