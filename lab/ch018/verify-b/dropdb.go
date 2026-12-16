package main

import "fmt"

// dropDatabase — 隔离库删除（重放单一起点纪律用：迁移 0000 的 ADD CONSTRAINT 段
// 不带 IF NOT EXISTS，非全幂等，重放前必须回到空库起点）。
func dropDatabase() error {
	adb, err := adminOpen()
	if err != nil {
		return fmt.Errorf("connect admin db: %w", err)
	}
	sqlDB, err := adb.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	var n int64
	adb.Raw("SELECT count(*) FROM pg_database WHERE datname = ?", dbName).Scan(&n)
	if n == 0 {
		fmt.Printf("DB absent (nothing to drop): %s\n", dbName)
		return nil
	}
	// 先断开目标库上的残留连接，否则 DROP DATABASE 会因活跃会话失败
	adb.Exec(`SELECT pg_terminate_backend(pid) FROM pg_stat_activity
		WHERE datname = ? AND pid <> pg_backend_pid()`, dbName)
	if err := adb.Exec(fmt.Sprintf(`DROP DATABASE %q`, dbName)).Error; err != nil {
		return fmt.Errorf("drop database: %w", err)
	}
	fmt.Printf("DB dropped: %s\n", dbName)
	return nil
}
