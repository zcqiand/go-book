// Package gormlite — 模拟 gorm.Open 的连接语义。
//
// 每次 Open 返回一份全新连接，行存储为连接私有内存态、连接间不共享。
// 这保证了 before 形态「每个函数体内 gormlite.Open」的可观测缺陷：
// Create 写入的数据在下一次 Get（新连接）里不可见——用可复现的行为差异
// 替代真实数据库（零 DB 纪律：本实验不连接任何 PG 实例）。
package gormlite

import "errors"

// DB 模拟的数据库连接（私有内存行存储）。
type DB struct {
	dsn  string
	rows map[string]string
}

// Open 打开连接（模拟 gorm.Open(postgres.Open(dsn), &gorm.Config{}) 的
// 「每次调用新建连接」语义；空 DSN 返回错误以保留错误路径）。
func Open(dsn string) (*DB, error) {
	if dsn == "" {
		return nil, errors.New("gormlite: empty dsn")
	}
	return &DB{dsn: dsn, rows: map[string]string{}}, nil
}

// Set 写入键值。
func (db *DB) Set(key, value string) error {
	db.rows[key] = value
	return nil
}

// Get 读取键值。
func (db *DB) Get(key string) (string, bool) {
	v, ok := db.rows[key]
	return v, ok
}

// Ping 连接探活（内存实现恒成功；仅保留错误路径形态）。
func (db *DB) Ping() error { return nil }
