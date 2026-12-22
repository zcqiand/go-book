// DB 连 saas_test 并登记连接清理。DATABASE_URL 从进程 env 或仓根 .env.test
// 补载（go test 无 dotenv），仍缺则 Fatal——禁默认值兜底（suite-hard-rules §1）。
func DB(t *testing.T) *gorm.DB {
	t.Helper()
	loadEnvTest(t)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Fatal("缺少 DATABASE_URL（进程 env 与仓根 .env.test 均未提供），禁默认值兜底")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("连接测试库失败: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

// Tx 开真事务并登记 Cleanup 强制 Rollback，返回 tx 供测试直接用
// （Feature 测试把它作为 Server 的 DB 注入，被测面所有写入随之整体回滚）。
func Tx(t *testing.T) *gorm.DB {
	t.Helper()
	tx := DB(t).Begin()
	if tx.Error != nil {
		t.Fatalf("开启事务失败: %v", tx.Error)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	return tx
}