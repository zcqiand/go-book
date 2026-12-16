package defects

// api.go — 缺陷版 httptest 面（与 bench/api.go 同构，信封合同注入 D6/D7）。

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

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
	// DEFECT D7（边界条件）：catalog 信封 page 缺省 1 误写 0——缺省请求的
	// 前端翻页组件从 0 起翻，第一页被跳过或翻页态错乱（回显不切页，值仍回显）。
	page := 0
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
	// DEFECT D6（边界条件）：records 信封 pageSize 缺省 20 误写 10——大数据量
	// 时前端按信封 pageSize 分页会静默丢行。本实测用例集对该字段无断言，
	// D6 是「已覆盖未断言」的漏网对照点（见 results.json 捕获矩阵）。
	page, pageSize := 1, 10
	if p := queryInt(r, "page"); p != nil {
		page = *p
	}
	if ps := queryInt(r, "pageSize"); ps != nil {
		pageSize = *ps
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": page, "pageSize": pageSize, "total": len(items)})
}
