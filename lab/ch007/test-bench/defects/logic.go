// Package defects — ch007 实测缺陷注入版。
//
// 与根包 bench 同构（同一套类型别名 + 同一组函数签名），在正确实现上注入
// 8 个典型缺陷（D1-D8，标注 // DEFECT Dx），编译通过、govet 静默——模拟
// 「无测试状态下上线的业务逻辑缺陷」。每个缺陷一行式最小注入，类型与
// 注入方式见 results.json 捕获矩阵。
package defects

import (
	"sort"
	"strings"

	"test-bench/suites"
)

// BadRequestError 同构（缺陷版不再触发——D3 摘掉了唯一出口）。
type BadRequestError struct{ Msg string }

func (e *BadRequestError) Error() string { return e.Msg }

type (
	CatalogRow = suites.CatalogRow
	RecordRow  = suites.RecordRow
)

// CatalogList 码表列表（缺陷版）。
func CatalogList(rows []CatalogRow, kind, objectCode, keyword string) ([]CatalogRow, error) {
	switch kind {
	case "brand", "model", "spec", "grade":
	// DEFECT D3（参数校验缺失）：未知 kind 分支被摘空——静默返回空集 nil error，
	// handler 层失去 400 信号，调用方拿到「空列表」而非「参数错误」。
	default:
		return nil, nil
	}
	out := make([]CatalogRow, 0, len(rows))
	for _, r := range rows {
		// DEFECT D4（空值处理缺失）：objectCode 空串短路 guard 被摘——空串
		// 也参与等值过滤，无过滤请求变成「objectCode='' 精确匹配」，全量返回 0 行。
		if r.ObjectCode != objectCode {
			continue
		}
		if keyword != "" {
			// DEFECT D1（空值处理缺失/归一）：keyword 侧 ToLower 被摘——
			// 大写查询词对不上已归一的小写存量值，大小写不敏感合同静默失效。
			kw := keyword
			if !strings.Contains(strings.ToLower(r.Code), kw) &&
				!strings.Contains(strings.ToLower(r.Name), kw) {
				continue
			}
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			// DEFECT D2（边界条件）：排序方向翻转——sort_order asc 误为 desc。
			return out[i].SortOrder > out[j].SortOrder
		}
		return out[i].Code < out[j].Code
	})
	return out, nil
}

// RecordList 检测记录列表（缺陷版）。
func RecordList(rows []RecordRow, tenantID, sampleID string) []RecordRow {
	out := make([]RecordRow, 0, len(rows))
	for _, r := range rows {
		if r.TenantID != tenantID {
			continue
		}
		// DEFECT D8（参数校验缺失/过滤失效）：sampleId 过滤条件被摘——
		// 请求 A 样品的检测记录会静默返回租户内全部样品的记录（越权读面）。
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt != out[j].UpdatedAt {
			// DEFECT D5（边界条件）：updated_at desc 误为 asc——最新记录
			// 沉底，列表首屏不再是最近改判记录。
			return out[i].UpdatedAt < out[j].UpdatedAt
		}
		return out[i].ID < out[j].ID
	})
	return out
}
