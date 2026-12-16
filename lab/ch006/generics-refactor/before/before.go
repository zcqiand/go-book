// Package before — 非泛型基线：结构对齐复刻 baseline v0.2.6-20261210 两域
// 列表分页过滤参数面（M04.F06.I01 catalog / M02.F01.I01 contracts）。
//
// 结构对齐说明（如实标注）：仓内过滤发生在 gorm/SQL 层（LIKE 下推数据库），
// 本复刻为无 DB 的内存同构版——过滤逻辑（%lower% 两列 OR LIKE、可选参数
// guard、DTO 映射循环、Page 信封装配）逐一对齐仓码形态；分页语义对齐仓内
// T11 live 口径：page 缺省 1、pageSize 缺省各域不同（catalog=len(items)、
// contracts=20），均为回显不切页。业务细节（tenant 收口、排序键、DTO 全列）
// 以形态保留、不复刻全部字段。
package before

import "strings"

// derefStr 指针解引用（仓内 api 包 derefStr 形态；service 包另有 derefOr
// 同型——仓内即两份独立实现）。
func derefStr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// ---------- M04.F06.I01 目录谱系 ----------

// CatalogServiceList 对齐 CatalogService.List：objectCode 等值 + keyword
// 两列 LIKE（LOWER(code)/LOWER(name)，大小写不敏感）。
func CatalogServiceList(rows []map[string]any, objectCode, keyword string) []map[string]any {
	var out []map[string]any
	for _, r := range rows {
		if objectCode != "" && r["inspection_object_code"] != objectCode {
			continue
		}
		if keyword != "" {
			kw := strings.ToLower(keyword)
			code, _ := r["code"].(string)
			name, _ := r["name"].(string)
			if !strings.Contains(strings.ToLower(code), kw) &&
				!strings.Contains(strings.ToLower(name), kw) {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// CatalogListHandler 对齐 api.catalogList：信封在 handler 装配，page 缺省
// 1、pageSize 缺省 = len(items)（回显不切页）。
func CatalogListHandler(rows []map[string]any, page, pageSize *int32,
	objectCode, keyword *string) map[string]any {
	items := CatalogServiceList(rows, derefStr(objectCode), derefStr(keyword))
	p := 1
	if page != nil {
		p = int(*page)
	}
	ps := len(items)
	if pageSize != nil {
		ps = int(*pageSize)
	}
	return map[string]any{
		"items": items, "page": p, "pageSize": ps, "total": len(items),
	}
}

// ---------- M02.F01.I01 合同 ----------

// ContractStatuses 枚举（business 信封 enum_param! 同集）。
var ContractStatuses = []string{"active", "archived"}

// ValidContractStatus status 合法性。
func ValidContractStatus(status string) bool {
	for _, s := range ContractStatuses {
		if s == status {
			return true
		}
	}
	return false
}

// dtoContract DTO 映射（仓内全列蛇形→驼峰，此处对齐形态保留 3 列）。
func dtoContract(row map[string]any) map[string]any {
	return map[string]any{
		"contractCode": row["contract_code"], "projectName": row["project_name"],
		"status": row["status"],
	}
}

// ContractsListHandler 对齐 api.ContractsListContracts：status 枚举校验
// （非法 400 → ok=false），keyword LIKE contract_code/project_name +
// status 等值过滤，DTO 映射循环，信封 pageSize 缺省 20。
func ContractsListHandler(rows []map[string]any, page, pageSize *int32,
	keyword, status *string) (map[string]any, bool) {
	st := derefStr(status)
	if st != "" && !ValidContractStatus(st) {
		return nil, false // 仓内此处 familyerrors 400
	}
	var items []map[string]any
	kw := strings.ToLower(strings.TrimSpace(derefStr(keyword)))
	for _, r := range rows {
		if kw != "" {
			code, _ := r["contract_code"].(string)
			name, _ := r["project_name"].(string)
			if !strings.Contains(strings.ToLower(code), kw) &&
				!strings.Contains(strings.ToLower(name), kw) {
				continue
			}
		}
		if st != "" && r["status"] != st {
			continue
		}
		items = append(items, dtoContract(r))
	}
	pageN, psN := 1, 20
	if page != nil {
		pageN = int(*page)
	}
	if pageSize != nil {
		psN = int(*pageSize)
	}
	return map[string]any{
		"items": items, "page": pageN, "pageSize": psN, "total": len(items),
	}, true
}
