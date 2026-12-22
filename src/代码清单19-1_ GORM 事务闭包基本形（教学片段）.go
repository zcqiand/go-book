// 教学片段——非仓内文件：GORM 事务闭包基本形，形态与验证工程 lab/ch019/verify-b
// tests_tx.go 的 setStatusTx 同名同形（含 failAt 注入位：等于 2 时在第二条写之前注入失败）；
// 实码对照=tenant_members_service.go 的 AssignRoles（L218-228）与 Delete（L172-177），
// 同为 s.DB.Transaction 闭包形态（saas-identity-platform-go@v0.2.6-20261215）。
func setStatusTx(db *gorm.DB, memberID, userID string, code int16, failAt int) error {
	return db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		// 写入一：tenant_member.status；失败则闭包返回 error，事务整体回滚
		if err := tx.Model(&entity.TenantMember{}).Where("id = ?", memberID).
			Updates(map[string]any{"status": code, "updated_at": now}).Error; err != nil {
			return err
		}
		// 注入位：failAt 等于 2 时在写入二之前返回 error，写一随事务回滚
		if failAt == 2 {
			return errInjected
		}
		// 写入二：sys_user.status；注入命中时执行不到这里，不存在半态
		return tx.Model(&entity.SysUser{}).Where("id = ?", userID).
			Updates(map[string]any{"status": code, "updated_at": now}).Error
	})
}