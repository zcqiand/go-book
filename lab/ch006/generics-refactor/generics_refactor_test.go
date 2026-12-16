package main

// 等价性单测：同输入下 before（非泛型复刻）与 after（泛型版）产生相同
// 分页信封与过滤结果。口径：items 空 nil 切片与空非 nil 切片视为等价
// （len 相同、JSON 渲染语义一致），比较前统一。

import (
	"reflect"
	"testing"

	"generics-refactor/after"
	"generics-refactor/before"
)

func i32(v int32) *int32 { return &v }
func str(v string) *string { return &v }

// envEq 信封等价（items nil/空归一后深比较）。
func envEq(t *testing.T, name string, a, b map[string]any) {
	t.Helper()
	na, nb := normalize(a), normalize(b)
	if !reflect.DeepEqual(na, nb) {
		t.Fatalf("%s 不等价:\n before=%v\n after=%v", name, na, nb)
	}
}

func normalize(env map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range env {
		if k == "items" {
			if s, ok := v.([]map[string]any); ok && len(s) == 0 {
				out[k] = []map[string]any{}
				continue
			}
		}
		out[k] = v
	}
	return out
}

var catalogRows = []map[string]any{
	{"code": "EQ-001", "name": "显微镜", "inspection_object_code": "OBJ-A", "sort_order": 1},
	{"code": "EQ-002", "name": "离心机", "inspection_object_code": "OBJ-B", "sort_order": 2},
	{"code": "R-001", "name": "试剂A", "inspection_object_code": "OBJ-A", "sort_order": 3},
}

var afterCatalogRows = []after.CatalogEntry{
	{Code: "EQ-001", Name: "显微镜", InspectionObject: "OBJ-A", SortOrder: 1},
	{Code: "EQ-002", Name: "离心机", InspectionObject: "OBJ-B", SortOrder: 2},
	{Code: "R-001", Name: "试剂A", InspectionObject: "OBJ-A", SortOrder: 3},
}

var contractRows = []map[string]any{
	{"contract_code": "C-001", "project_name": "市政水厂", "status": "active"},
	{"contract_code": "C-002", "project_name": "医院门诊楼", "status": "archived"},
	{"contract_code": "C-003", "project_name": "水厂二期", "status": "active"},
}

var afterContractRows = []after.Contract{
	{ContractCode: "C-001", ProjectName: "市政水厂", Status: "active"},
	{ContractCode: "C-002", ProjectName: "医院门诊楼", Status: "archived"},
	{ContractCode: "C-003", ProjectName: "水厂二期", Status: "active"},
}

func TestCatalogEquivalence(t *testing.T) {
	cases := []struct {
		name       string
		page       *int32
		pageSize   *int32
		objectCode *string
		keyword    *string
	}{
		{"无参缺省", nil, nil, nil, nil},
		{"objectCode 过滤", nil, nil, str("OBJ-A"), nil},
		{"keyword 过滤", nil, nil, nil, str("eq")},
		{"keyword 大小写不敏感", nil, nil, nil, str("EQ")},
		{"双条件", i32(1), nil, str("OBJ-A"), str("试剂")},
		{"显式分页", i32(2), i32(2), nil, nil},
		{"keyword 无命中", nil, nil, nil, str("zzz")},
	}
	for _, c := range cases {
		b := before.CatalogListHandler(catalogRows, c.page, c.pageSize, c.objectCode, c.keyword)
		a := after.CatalogList(afterCatalogRows, after.PagePointers{Page: c.page, PageSize: c.pageSize}, c.objectCode, c.keyword)
		envEq(t, "catalog/"+c.name, b, a)
	}
	// 缺省口径：page=1、pageSize=过滤后条数（T11 live 回显不切页）。
	b := before.CatalogListHandler(catalogRows, nil, nil, str("OBJ-A"), nil)
	if b["page"] != 1 || b["pageSize"] != 2 || b["total"] != 2 {
		t.Fatalf("catalog 缺省口径不符: %v", b)
	}
}

func TestContractsEquivalence(t *testing.T) {
	cases := []struct {
		name     string
		page     *int32
		pageSize *int32
		keyword  *string
		status   *string
		wantOK   bool
	}{
		{"无参缺省", nil, nil, nil, nil, true},
		{"keyword 过滤", nil, nil, str("水厂"), nil, true},
		{"keyword TrimSpace", nil, nil, str("  水厂 "), nil, true},
		{"status 过滤", nil, nil, nil, str("archived"), true},
		{"keyword+status", i32(1), i32(10), str("水厂"), str("active"), true},
		{"显式分页", i32(2), i32(2), nil, nil, true},
		{"keyword 无命中", nil, nil, str("zzz"), nil, true},
		{"非法 status", nil, nil, nil, str("bogus"), false},
	}
	for _, c := range cases {
		bEnv, bOK := before.ContractsListHandler(contractRows, c.page, c.pageSize, c.keyword, c.status)
		aEnv, aOK := after.ContractsList(afterContractRows, after.PagePointers{Page: c.page, PageSize: c.pageSize}, c.keyword, c.status)
		if bOK != c.wantOK || aOK != c.wantOK {
			t.Fatalf("contracts/%s ok 口径: before=%v after=%v want=%v", c.name, bOK, aOK, c.wantOK)
		}
		if !c.wantOK {
			continue // 非法 status 两版均拒，信封不比较
		}
		envEq(t, "contracts/"+c.name, bEnv, aEnv)
	}
	// 缺省口径：page=1、pageSize=20（与 catalog 不同缺省，均由调用方声明）。
	bEnv, _ := before.ContractsListHandler(contractRows, nil, nil, nil, nil)
	if bEnv["page"] != 1 || bEnv["pageSize"] != 20 || bEnv["total"] != 3 {
		t.Fatalf("contracts 缺省口径不符: %v", bEnv)
	}
}

func TestStatusValidation(t *testing.T) {
	for _, s := range []string{"active", "archived"} {
		if !before.ValidContractStatus(s) || !after.ValidContractStatus(s) {
			t.Fatalf("合法 status 判定不一致: %s", s)
		}
	}
	if before.ValidContractStatus("x") || after.ValidContractStatus("x") {
		t.Fatal("非法 status 判定不一致")
	}
}
