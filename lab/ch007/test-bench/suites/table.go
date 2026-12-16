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

// RecordTableSuite 检测记录列表 table-driven 用例集（单元层，对照仓码
// TestRecordService.ListTestRecords 合同：tenant 收口 + sampleId 过滤（可空）+
// updated_at desc, id asc 排序）。
func RecordTableSuite(t *testing.T, list RecordListFn) {
	t.Helper()

	t.Run("tenant_scoped_order", func(t *testing.T) {
		rows := list(RecordFixture(), "T1", "")
		// updated_at desc：TR-2(12-02) 在前；并列 12-01 走 id asc：TR-1, TR-3
		want := []string{"TR-2", "TR-1", "TR-3"}
		if got := RecordIDs(rows); !reflect.DeepEqual(got, want) {
			t.Fatalf("tenant 收口+排序应 %v，得 %v", want, got)
		}
	})

	t.Run("sample_id_filter", func(t *testing.T) {
		rows := list(RecordFixture(), "T1", "S-1")
		want := []string{"TR-1", "TR-3"}
		if got := RecordIDs(rows); !reflect.DeepEqual(got, want) {
			t.Fatalf("sampleId=S-1 过滤应 %v，得 %v", want, got)
		}
	})

	t.Run("unknown_sample_empty", func(t *testing.T) {
		rows := list(RecordFixture(), "T1", "S-x")
		if got := len(rows); got != 0 {
			t.Fatalf("未知 sampleId 应空集，得 %d 行", got)
		}
	})

	t.Run("other_tenant_isolated", func(t *testing.T) {
		rows := list(RecordFixture(), "T2", "")
		want := []string{"TR-4"}
		if got := RecordIDs(rows); !reflect.DeepEqual(got, want) {
			t.Fatalf("T2 租户应只见本租户 %v，得 %v", want, got)
		}
	})
}
