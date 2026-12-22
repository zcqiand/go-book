package suites

import (
	"reflect"
	"testing"
)

// CatalogTableSuite 码表列表 table-driven 用例集（单元层，对照仓码
// CatalogService.List 合同：kind 校验 400 + objectCode 等值过滤（可空短路）+
// keyword code/name 大小写不敏感 substring + sort_order asc, code asc）。
func CatalogTableSuite(t *testing.T, list CatalogListFn) {
	t.Helper()

	t.Run("unknown_kind_rejected", func(t *testing.T) {
		_, err := list(CatalogFixture(), "widget", "", "")
		if err == nil {
			t.Fatal("未知 kind 应返回错误（handler 映射 400），得 nil error")
		}
	})

	t.Run("keyword_case_insensitive", func(t *testing.T) {
		rows, err := list(CatalogFixture(), "model", "obj-a", "MD-A")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if got := CatalogCodes(rows); !reflect.DeepEqual(got, []string{"md-a"}) {
			t.Fatalf("keyword 大小写不敏感应命中 md-a 1 行，得 %v", got)
		}
	})

	t.Run("keyword_substring", func(t *testing.T) {
		rows, err := list(CatalogFixture(), "model", "obj-a", "超声")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if got := CatalogCodes(rows); !reflect.DeepEqual(got, []string{"md-b"}) {
			t.Fatalf("keyword substring 应命中 md-b 1 行，得 %v", got)
		}
	})

	t.Run("sort_order_then_code_asc", func(t *testing.T) {
		rows, err := list(CatalogFixture(), "model", "obj-a", "")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		// obj-a 两行 sort_order asc：md-b(1) 在前 md-a(2) 在后
		want := []string{"md-b", "md-a"}
		if got := CatalogCodes(rows); !reflect.DeepEqual(got, want) {
			t.Fatalf("排序应 sort_order asc %v，得 %v", want, got)
		}
	})

	t.Run("no_filter_returns_all", func(t *testing.T) {
		rows, err := list(CatalogFixture(), "model", "", "")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if got := len(rows); got != 3 {
			t.Fatalf("无过滤（可空参数缺省）应返回全量 3 行，得 %d", got)
		}
	})

	t.Run("combined_filters", func(t *testing.T) {
		rows, err := list(CatalogFixture(), "model", "obj-a", "回弹")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if got := CatalogCodes(rows); !reflect.DeepEqual(got, []string{"md-a"}) {
			t.Fatalf("双过滤应命中 md-a，得 %v", got)
		}
	})
}