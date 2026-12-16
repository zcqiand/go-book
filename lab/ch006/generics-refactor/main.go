// ch006 泛型改造实测演示入口：同一样本场景分别过 before（非泛型复刻）
// 与 after（泛型版），打印两版信封 JSON 与等价判定。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"

	"generics-refactor/after"
	"generics-refactor/before"
)

func main() {
	catalogRows := []map[string]any{
		{"code": "EQ-001", "name": "显微镜", "inspection_object_code": "OBJ-A", "sort_order": 1},
		{"code": "EQ-002", "name": "离心机", "inspection_object_code": "OBJ-B", "sort_order": 2},
		{"code": "R-001", "name": "试剂A", "inspection_object_code": "OBJ-A", "sort_order": 3},
	}
	afterRows := []after.CatalogEntry{
		{Code: "EQ-001", Name: "显微镜", InspectionObject: "OBJ-A", SortOrder: 1},
		{Code: "EQ-002", Name: "离心机", InspectionObject: "OBJ-B", SortOrder: 2},
		{Code: "R-001", Name: "试剂A", InspectionObject: "OBJ-A", SortOrder: 3},
	}
	obj := "OBJ-A"
	kw := "eq"

	bEnv := before.CatalogListHandler(catalogRows, nil, nil, &obj, &kw)
	aEnv := after.CatalogList(afterRows, after.PagePointers{}, &obj, &kw)
	bJSON, _ := json.Marshal(bEnv)
	aJSON, _ := json.Marshal(aEnv)
	fmt.Printf("before: %s\nafter:  %s\nequal:  %v\n", bJSON, aJSON, reflect.DeepEqual(bEnv, aEnv))

	if !reflect.DeepEqual(bEnv, aEnv) {
		os.Exit(1)
	}
}
