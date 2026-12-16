package bench

// api.go — httptest 面（handler 薄层装配，对齐仓码 handler 合同）。
//
// - catalog 信封 ← internal/impl/api/inspection_catalog_impl.go catalogList：
//   page 缺省 1、pageSize 缺省 = len(items)——回显不切页（T11 live 语义）。
// - records 信封 ← internal/impl/api/samples_impl.go TestRecordsListTestRecords：
//   page/pageSize 缺省 1/20——回显不切页。
// - X-Tenant 头替代 Bearer claim 的 tenant_id（认证面不在本实测范围，如实标注）。
//   catalog 域为平台级全局共享、无租户过滤，与仓码一致。

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// Bench httptest 被测面：两域种子数据 + 两个列表端点。
type Bench struct {
	Catalog []CatalogRow
	Records []RecordRow
}

func (b *Bench) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if kind, ok := strings.CutPrefix(r.URL.Path, "/api/catalog/"); ok && kind != "" {
		b.catalogList(w, r, kind)
		return
	}
	if r.URL.Path == "/api/test-records" {
		b.recordList(w, r)
		return
	}
	http.NotFound(w, r)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// queryInt 查询参数取指针（缺省/非法 → nil，对齐 genapi.Params 可选指针形态）。
func queryInt(r *http.Request, key string) *int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return nil
	}
	return &n
}

func (b *Bench) catalogList(w http.ResponseWriter, r *http.Request, kind string) {
	q := r.URL.Query()
	items, err := CatalogList(b.Catalog, kind, q.Get("objectCode"), q.Get("keyword"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	page := 1
	if p := queryInt(r, "page"); p != nil {
		page = *p
	}
	pageSize := len(items)
	if ps := queryInt(r, "pageSize"); ps != nil {
		pageSize = *ps
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": page, "pageSize": pageSize, "total": len(items)})
}

func (b *Bench) recordList(w http.ResponseWriter, r *http.Request) {
	tenant := r.Header.Get("X-Tenant")
	items := RecordList(b.Records, tenant, r.URL.Query().Get("sampleId"))
	page, pageSize := 1, 20
	if p := queryInt(r, "page"); p != nil {
		page = *p
	}
	if ps := queryInt(r, "pageSize"); ps != nil {
		pageSize = *ps
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": page, "pageSize": pageSize, "total": len(items)})
}
