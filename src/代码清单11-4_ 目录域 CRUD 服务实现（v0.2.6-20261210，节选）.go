// catalogTables kind → 表名（rails CatalogService::KINDS 等价）。
var catalogTables = map[string]string{
	"brand": "inspection_brands",
	"model": "inspection_models",
	"spec":  "inspection_specs",
	"grade": "inspection_grades",
}

// List 全量列表（不切页，信封在 handler）：objectCode/keyword 可空。
func (s *CatalogService) List(kind, objectCode, keyword string) ([]map[string]any, error) {
	table, err := catalogTable(kind)
	if err != nil {
		return nil, err
	}
	q := s.DB.Table(table)
	if objectCode != "" {
		q = q.Where("inspection_object_code = ?", objectCode)
	}
	if keyword != "" {
		kw := "%" + strings.ToLower(keyword) + "%"
		q = q.Where("LOWER(code) LIKE ? OR LOWER(name) LIKE ?", kw, kw)
	}
	var rows []map[string]any
	if err := q.Order("sort_order asc, code asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// Create 新建（code+name 必填 → 400；唯一冲突 → 500 上抛）。
func (s *CatalogService) Create(kind, code, name string, objectCode, remark *string, sortOrder *int32) (map[string]any, error) {
	table, err := catalogTable(kind)
	if err != nil {
		return nil, err
	}
	if code == "" || name == "" {
		return nil, familyerrors.ErrBadRequest("code and name are required")
	}
	now := NowISO()
	entry := map[string]any{
		"code": code, "name": name,
		"created_at": now, "updated_at": now,
		"inspection_object_code": objectCode, "remark": remark,
		"sort_order": derefOr(sortOrder, 0),
	}
	if err := s.DB.Table(table).Create(entry).Error; err != nil {
		return nil, err
	}
	return s.find(table, code)
}

// Update 部分更新（nil 字段跳过，updated_at 恒刷新；未知 → 404）。
func (s *CatalogService) Update(kind, code string, objectCode, name, remark *string, sortOrder *int32) (map[string]any, error) {
	table, err := catalogTable(kind)
	if err != nil {
		return nil, err
	}
	if _, err := s.find(table, code); err != nil {
		return nil, err
	}
	updates := map[string]any{"updated_at": NowISO()}
	if objectCode != nil {
		updates["inspection_object_code"] = *objectCode
	}
	if name != nil {
		updates["name"] = *name
	}
	if remark != nil {
		updates["remark"] = *remark
	}
	if sortOrder != nil {
		updates["sort_order"] = *sortOrder
	}
	if err := s.DB.Table(table).Where("code = ?", code).
		Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.find(table, code)
}

// Delete 删除（未知 → 404）。
func (s *CatalogService) Delete(kind, code string) error {
	table, err := catalogTable(kind)
	if err != nil {
		return err
	}
	if _, err := s.find(table, code); err != nil {
		return err
	}
	return s.DB.Table(table).Where("code = ?", code).Delete(nil).Error
}

// find 按 code 寻址（唯一 DTO 出口；未知 → 404）。
func (s *CatalogService) find(table, code string) (map[string]any, error) {
	var rows []map[string]any
	err := s.DB.Table(table).Where("code = ?", code).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, familyerrors.ErrNotFound("record not found")
	}
	return rows[0], nil
}