// Package bench — ch007 实测正确实现（对照实现基线）。
//
// 结构对齐复刻仓码 v0.2.6-20261210（lab-management-system-go，git show 逐字口径）：
//   - CatalogList ← internal/impl/service/catalog_service.go CatalogService.List
//     （kind 校验 400 + objectCode 等值过滤空串短路 + keyword code/name 大小写
//     不敏感 substring + sort_order asc, code asc）。仓内过滤在 gorm/SQL 层，
//     此处为内存同构版，过滤/排序语义逐一对齐，如实标注。
//   - RecordList ← internal/impl/service/sample_plane_service.go
//     TestRecordService.ListTestRecords（tenant 收口 + sampleId 过滤空串短路 +
//     updated_at desc, id asc）。
package bench

import (
	"sort"
	"strings"

	"test-bench/suites"
)

// BadRequestError 对齐仓码 familyerrors.ErrBadRequest（handler 映射 400）。
type BadRequestError struct{ Msg string }

func (e *BadRequestError) Error() string { return e.Msg }

// ErrBadRequest 构造 400 错误。
func ErrBadRequest(msg string) error { return &BadRequestError{Msg: msg} }

// 行类型别名指向 suites（fixture 与断言共用一套类型，缺陷注入版同构）。
type (
	CatalogRow = suites.CatalogRow
	RecordRow  = suites.RecordRow
)

// CatalogList 码表列表（对齐 CatalogService.List）。
func CatalogList(rows []CatalogRow, kind, objectCode, keyword string) ([]CatalogRow, error) {
	switch kind {
	case "brand", "model", "spec", "grade":
	default:
		return nil, ErrBadRequest("unknown catalog kind: " + kind)
	}
	out := make([]CatalogRow, 0, len(rows))
	for _, r := range rows {
		if objectCode != "" && r.ObjectCode != objectCode {
			continue
		}
		if keyword != "" {
			kw := strings.ToLower(keyword)
			if !strings.Contains(strings.ToLower(r.Code), kw) &&
				!strings.Contains(strings.ToLower(r.Name), kw) {
				continue
			}
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].Code < out[j].Code
	})
	return out, nil
}

// RecordList 检测记录列表（对齐 TestRecordService.ListTestRecords）。
func RecordList(rows []RecordRow, tenantID, sampleID string) []RecordRow {
	out := make([]RecordRow, 0, len(rows))
	for _, r := range rows {
		if r.TenantID != tenantID {
			continue
		}
		if sampleID != "" && r.SampleID != sampleID {
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		return out[i].ID < out[j].ID
	})
	return out
}
