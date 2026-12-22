// catalogTables kind → 表名（rails CatalogService::KINDS 等价）。
var catalogTables = map[string]string{
	"brand": "inspection_brands",
	"model": "inspection_models",
	"spec":  "inspection_specs",
	"grade": "inspection_grades",
}

// CatalogService 码表面。
type CatalogService struct {
	DB *gorm.DB
}

// NewCatalogService 构造。
func NewCatalogService(db *gorm.DB) *CatalogService { return &CatalogService{DB: db} }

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