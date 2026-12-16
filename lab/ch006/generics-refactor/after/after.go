// Package after — 泛型改造版：[T any] + 约束接口，一套工具函数服务两域。
// 对齐 before 包的同一批参数面逻辑（信封装配 / keyword 两列 LIKE / 可选
// 等值 guard / DTO 映射循环），每项唯一实现；两域各自只余薄装配与领域枚举。
package after

import "strings"

// deref 指针解引用（泛型版仅需一份；before 中 api/service 各持一份同型）。
func deref(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// ---------- 共享工具（每项唯一实现，服务两域乃至全仓 13 处信封点位） ----------

// PagePointers 页参数指针面（对齐 openapi 生成 Params 的 Page/PageSize *int32）。
type PagePointers struct {
	Page     *int32
	PageSize *int32
}

// Envelope Page 信封装配：唯一实现。defaultPageSize 各域自给
// （catalog=len(items)、contracts=20），分页语义 = 回显不切页（T11 live）。
func Envelope[T any](items []T, pq PagePointers, defaultPageSize int) map[string]any {
	p := 1
	if pq.Page != nil {
		p = int(*pq.Page)
	}
	ps := defaultPageSize
	if pq.PageSize != nil {
		ps = int(*pq.PageSize)
	}
	return map[string]any{
		"items": items, "page": p, "pageSize": ps, "total": len(items),
	}
}

// KeywordFields 约束接口：参与 keyword 两列 LIKE 过滤的元素类型实现。
type KeywordFields interface {
	KeywordText() (string, string)
}

// KeywordMatch 两列 LIKE 语义（%lower% substring、TrimSpace 短路）：唯一实现。
func KeywordMatch[T KeywordFields](items []T, keyword string) []T {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" {
		return items
	}
	var out []T
	for _, it := range items {
		a, b := it.KeywordText()
		if strings.Contains(strings.ToLower(a), kw) ||
			strings.Contains(strings.ToLower(b), kw) {
			out = append(out, it)
		}
	}
	return out
}

// EqField 可选等值过滤：空值短路全量（仓内 TrimSpace guard 形态泛型化）。
func EqField[T any](items []T, value string, get func(T) string) []T {
	v := strings.TrimSpace(value)
	if v == "" {
		return items
	}
	var out []T
	for _, it := range items {
		if get(it) == v {
			out = append(out, it)
		}
	}
	return out
}

// MapSlice DTO 映射：make+for append 循环的唯一实现。
func MapSlice[A, B any](items []A, fn func(A) B) []B {
	out := make([]B, 0, len(items))
	for _, it := range items {
		out = append(out, fn(it))
	}
	return out
}

// ---------- M04.F06.I01 目录谱系（薄装配） ----------

// CatalogEntry 目录条目（结构化，替代 before 的 map 直传）。
type CatalogEntry struct {
	Code             string
	Name             string
	InspectionObject string
	SortOrder        int
}

// KeywordText 约束接口实现：code/name 两列。
func (c CatalogEntry) KeywordText() (string, string) { return c.Code, c.Name }

// CatalogList 目录列表：过滤（EqField 等值 + KeywordMatch 两列 LIKE）→
// DTO 映射 → 信封（pageSize 缺省 = 过滤后条数）。
func CatalogList(rows []CatalogEntry, pq PagePointers, objectCode, keyword *string) map[string]any {
	items := EqField(rows, deref(objectCode),
		func(c CatalogEntry) string { return c.InspectionObject })
	items = KeywordMatch(items, deref(keyword))
	out := MapSlice(items, func(c CatalogEntry) map[string]any {
		return map[string]any{
			"code": c.Code, "name": c.Name,
			"inspection_object_code": c.InspectionObject, "sort_order": c.SortOrder,
		}
	})
	return Envelope(out, pq, len(out))
}

// ---------- M02.F01.I01 合同（薄装配 + 领域枚举） ----------

// Contract 合同条目。
type Contract struct {
	ContractCode string
	ProjectName  string
	Status       string
}

// KeywordText 约束接口实现：contract_code/project_name 两列。
func (c Contract) KeywordText() (string, string) { return c.ContractCode, c.ProjectName }

// ContractStatuses 枚举（领域逻辑，不属重复参数面，两版同集）。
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

// ContractsList 合同列表：枚举校验（非法 400 → ok=false）→ keyword 两列
// LIKE + status 等值 → DTO 映射 → 信封（pageSize 缺省 20）。
func ContractsList(rows []Contract, pq PagePointers, keyword, status *string) (map[string]any, bool) {
	st := deref(status)
	if st != "" && !ValidContractStatus(st) {
		return nil, false // 仓内此处 familyerrors 400
	}
	items := KeywordMatch(rows, deref(keyword))
	items = EqField(items, st, func(c Contract) string { return c.Status })
	out := MapSlice(items, func(c Contract) map[string]any {
		return map[string]any{
			"contractCode": c.ContractCode, "projectName": c.ProjectName,
			"status": c.Status,
		}
	})
	return Envelope(out, pq, 20), true
}
