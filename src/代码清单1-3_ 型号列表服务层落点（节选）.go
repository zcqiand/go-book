// CatalogService 码表面。
type CatalogService struct {
	DB *gorm.DB
}

// NewCatalogService 构造。
func NewCatalogService(db *gorm.DB) *CatalogService { return &CatalogService{DB: db} }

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