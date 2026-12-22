// 文件：internal/gen/entity/sys_user.go（节选）
// SysUser maps public.sys_user.
type SysUser struct {
	Id             string     `gorm:"column:id;type:uuid;primaryKey"`
	Username       string     `gorm:"column:username"`
	Password       string     `gorm:"column:password"`
	Email          *string    `gorm:"column:email"`
	Mobile         *string    `gorm:"column:mobile"`
	Status         int16      `gorm:"column:status"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
	FailedAttempts int32      `gorm:"column:failed_attempts"`
	LockedUntil    *time.Time `gorm:"column:locked_until"`
}

// TableName GORM 表名（默认蛇形复数会错，显式钉死）。
func (SysUser) TableName() string { return "sys_user" }

// 文件：internal/gen/entity/tenant_member.go（节选）
// TenantMember maps public.tenant_member.
type TenantMember struct {
	Id         string    `gorm:"column:id;type:uuid;primaryKey"`
	TenantId   string    `gorm:"column:tenant_id;type:uuid"`
	UserId     string    `gorm:"column:user_id;type:uuid"`
	MemberName *string   `gorm:"column:member_name"`
	IsOwner    bool      `gorm:"column:is_owner"`
	Status     int16     `gorm:"column:status"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

// 文件：internal/gen/entity/tenant_member_role.go（节选，复合主键件）
// TenantMemberRole maps public.tenant_member_role.
type TenantMemberRole struct {
	MemberId string `gorm:"column:member_id;type:uuid;primaryKey"`
	RoleId   string `gorm:"column:role_id;type:uuid;primaryKey"`
}