package bench

// bench_test.go — 正确实现上的补测态：table-driven 单元层 + httptest 接口层，
// 共享用例集对正确实现应全绿（对照基线，也是覆盖率实测对象）。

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
