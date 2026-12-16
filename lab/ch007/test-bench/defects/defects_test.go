package defects

// defects_test.go — 缺陷注入版上跑同一套共享用例集（补测态）。
// 预期结果：单元层暴露 D1-D5、D8；接口层（httptest）暴露 D7；D6 因用例集
// 未断言 pageSize 字段而漏网——全部以 go test 实跑输出为准，见 results.json。

import (
	"testing"

	"test-bench/suites"
)

func TestCatalogListTableDriven(t *testing.T) {
	suites.CatalogTableSuite(t, CatalogList)
}

func TestRecordListTableDriven(t *testing.T) {
	suites.RecordTableSuite(t, RecordList)
}

func TestHTTPSuite(t *testing.T) {
	suites.HTTPSuite(t, &Bench{Catalog: suites.CatalogFixture(), Records: suites.RecordFixture()})
}
