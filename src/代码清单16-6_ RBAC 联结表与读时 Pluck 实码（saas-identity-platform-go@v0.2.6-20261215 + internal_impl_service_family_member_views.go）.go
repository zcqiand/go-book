// 联结表模型（internal/gen/entity/tenant_member_role.go :15-18 节选）
type TenantMemberRole struct {
	MemberId string `gorm:"column:member_id;type:uuid;primaryKey"`
	RoleId   string `gorm:"column:role_id;type:uuid;primaryKey"`
}

// 读时 Pluck（internal/impl/service/family/member_views.go :13-26 逐字）
// RoleIds member 的角色 ID 列表（tenant_member_role join 原样，按 role_id 序）。
func RoleIds(db *gorm.DB, memberID string) ([]string, error) {
	var ids []string
	if err := db.Model(&entity.TenantMemberRole{}).
		Where("member_id = ?", memberID).
		Order("role_id").
		Pluck("role_id", &ids).Error; err != nil {
		return nil, err
	}
	if ids == nil {
		return []string{}, nil
	}
	return ids, nil
}