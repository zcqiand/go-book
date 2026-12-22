// 教学片段——非仓内文件：乐观锁版本号校验的最小实现，从验证工程 lab/ch019/verify-b
// tests_conc.go 的 runT5OptLock 内同名闭包独立成函数，语义保留（清单在版本读回处补了错误检查，验证工程闭包原样忽略该错误）；
// version 列由 ALTER TABLE 在验证库加入（教学片段级，非仓内迁移，正式演进按第 17 章迁移链走）。
var errVersionConflict = errors.New("optimistic lock conflict: version mismatch (RowsAffected=0)")

func updateWithVersion(db *gorm.DB, memberID string, expectVer int64, code int16) (int64, int64, error) {
	res := db.Exec(`UPDATE tenant_member
		SET status = ?, version = version + 1, updated_at = ?
		WHERE id = ? AND version = ?
		RETURNING version`, code, time.Now(), memberID, expectVer)
	if res.Error != nil {
		return 0, 0, res.Error
	}
	// 版本不一致：期间已有其他提交推进 version，影响行数为 0，拒绝本次写入
	if res.RowsAffected == 0 {
		return 0, 0, errVersionConflict
	}
	var newVer int64
	if err := db.Raw(`SELECT version FROM tenant_member WHERE id = ?`, memberID).Scan(&newVer).Error; err != nil {
		return res.RowsAffected, 0, err
	}
	return res.RowsAffected, newVer, nil
}