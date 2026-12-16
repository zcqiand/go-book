// Package suites — ch007 实测共享用例集（table-driven 单元层 + httptest 接口层）。
//
// 用例集按「正确合同」编写（对照仓码 v0.2.6-20261210 语义逐一对齐）：
// 对正确实现全绿（根包 bench），对注入缺陷的实现（defects 包）逐条暴露。
// 用例名按行为命名；用例与缺陷编号的映射见 results.json 捕获矩阵。
// fixture 固定种子，字典序 UpdatedAt 即时序（应用层 TEXT 列同口径）。
package suites

// CatalogRow 码表行内存版（替代 gorm SQL 层，列集对齐仓码 4 表同构面）。
type CatalogRow struct {
	Code       string
	Name       string
	ObjectCode string
	SortOrder  int
}

// RecordRow 检测记录行内存版。TenantID 收口保留：X-Tenant 头替代 Bearer
// claim 的 tenant_id（认证面不在本实测范围，如实标注）。
type RecordRow struct {
	ID        string
	TenantID  string
	SampleID  string
	Parameter string
	UpdatedAt string // ISO-8601 串，字典序即时序（对齐仓码应用层时间戳口径）
}

// CatalogListFn 对齐仓码 CatalogService.List(rows, kind, objectCode, keyword)。
type CatalogListFn func(rows []CatalogRow, kind, objectCode, keyword string) ([]CatalogRow, error)

// RecordListFn 对齐仓码 TestRecordService.ListTestRecords(rows, tenantID, sampleID)。
type RecordListFn func(rows []RecordRow, tenantID, sampleID string) []RecordRow

// CatalogFixture 码表种子：sort_order 打乱 + 双 objectCode + 大小写混排 code。
func CatalogFixture() []CatalogRow {
	return []CatalogRow{
		{Code: "md-a", Name: "回弹仪", ObjectCode: "obj-a", SortOrder: 2},
		{Code: "md-b", Name: "超声波仪", ObjectCode: "obj-a", SortOrder: 1},
		{Code: "md-c", Name: "钻芯机", ObjectCode: "obj-b", SortOrder: 1},
	}
}

// RecordFixture 检测记录种子：双租户 + 双 sampleId + updated_at 并列（tie 走 id asc）。
func RecordFixture() []RecordRow {
	return []RecordRow{
		{ID: "TR-1", TenantID: "T1", SampleID: "S-1", Parameter: "prm-a", UpdatedAt: "2026-12-01T10:00:00+00:00"},
		{ID: "TR-2", TenantID: "T1", SampleID: "S-2", Parameter: "prm-b", UpdatedAt: "2026-12-02T10:00:00+00:00"},
		{ID: "TR-3", TenantID: "T1", SampleID: "S-1", Parameter: "prm-c", UpdatedAt: "2026-12-01T10:00:00+00:00"},
		{ID: "TR-4", TenantID: "T2", SampleID: "S-9", Parameter: "prm-d", UpdatedAt: "2026-12-03T10:00:00+00:00"},
	}
}

// CatalogCodes 取 code 序列（断言排序/过滤辅助）。
func CatalogCodes(rows []CatalogRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Code)
	}
	return out
}

// RecordIDs 取 id 序列（断言排序/过滤辅助）。
func RecordIDs(rows []RecordRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.ID)
	}
	return out
}
