// 教学片段——非仓内文件：串租户查询反例；正确写法见清单 16-3 的两形态
func GetRoleUnsafe(db *gorm.DB, roleID, tokenTenantID string) (*entity.SysRole, error) {
	var role entity.SysRole
	// 反例：只按主键查询。tokenTenantID 参数收下未用，租户条件缺失
	err := db.Where("id = ?", roleID).First(&role).Error
	if err != nil {
		return nil, err
	}
	// 后果：他租户角色行直接返回，存在性与数据同时泄露，且无错误可告警
	return &role, nil
}