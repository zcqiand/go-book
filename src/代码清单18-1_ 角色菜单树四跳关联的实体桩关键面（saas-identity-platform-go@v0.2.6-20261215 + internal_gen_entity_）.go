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

// TableName GORM 表名（默认蛇形复数会错，显式钉死）。
func (TenantMember) TableName() string { return "tenant_member" }

// 文件：internal/gen/entity/tenant_member_role.go（节选，头注逐字）
// 复合主键（member_id + role_id）：GORM 多 primaryKey 字段即联合主键；
// 手写层 upsert/delete 按两列定位（link=整行覆盖，unlink=幂等 no-op）。
type TenantMemberRole struct {
	MemberId string `gorm:"column:member_id;type:uuid;primaryKey"`
	RoleId   string `gorm:"column:role_id;type:uuid;primaryKey"`
}

// 文件：internal/gen/entity/sys_role_menu.go（节选）
type SysRoleMenu struct {
	RoleId string `gorm:"column:role_id;type:uuid;primaryKey"`
	MenuId string `gorm:"column:menu_id;type:uuid;primaryKey"`
}

// 文件：internal/gen/entity/sys_menu.go（节选）
// 注（本书整理）：无 UpdatedAt 列；无 depth/level/path 层级物化字段。
type SysMenu struct {
	Id        string    `gorm:"column:id;type:uuid;primaryKey"`
	ClientId  string    `gorm:"column:client_id"`
	ParentId  string    `gorm:"column:parent_id;type:uuid"`
	Title     string    `gorm:"column:title"`
	Type      int16     `gorm:"column:type"`
	Path      *string   `gorm:"column:path"`
	SortOrder int32     `gorm:"column:sort_order"`
	Status    int16     `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
}