package suites

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// HTTPSuite httptest 接口层用例集（对照仓码 handler 信封合同）。
//
// 断言面口径（如实标注，本缺口即实测设计的一部分）：
//   - catalog 信封：page 与 pageSize 均断言（对齐 catalogList 合同：page 缺省 1、
//     pageSize 缺省 = len(items)，回显不切页）。
//   - records 信封：只断言 page 与 total 与 items 长度——**不断言 pageSize 字段**。
//     真实项目的用例集常存在这类断言面缺口；缺陷 D6（pageSize 缺省 20→10）正是
//     从这个缺口漏网，用于支撑「覆盖率 ≠ 捕获率」教学叙事。
func HTTPSuite(t *testing.T, h http.Handler) {
	t.Helper()

	get := func(target string, headers map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	body := func(rec *httptest.ResponseRecorder) map[string]any {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatalf("响应非 JSON 信封: %v; body=%s", err, rec.Body.String())
		}
		return m
	}

	t.Run("catalog_envelope_defaults", func(t *testing.T) {
		rec := get("/api/catalog/model", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("list 期望 200，得 %d: %s", rec.Code, rec.Body.String())
		}
		m := body(rec)
		items := m["items"].([]any)
		if len(items) != 3 {
			t.Fatalf("无过滤应 3 行，得 %d", len(items))
		}
		if m["page"].(float64) != 1 {
			t.Fatalf("page 缺省应为 1，得 %v", m["page"])
		}
		if m["pageSize"].(float64) != 3 {
			t.Fatalf("pageSize 缺省应 = len(items)=3，得 %v", m["pageSize"])
		}
		if m["total"].(float64) != 3 {
			t.Fatalf("total 应 3，得 %v", m["total"])
		}
	})

	// 显式过滤路径上的信封缺省断言（绕开可空参数缺陷的干扰面，单独归因
	// page/pageSize 缺省值缺陷）。
	t.Run("catalog_envelope_explicit_filters", func(t *testing.T) {
		rec := get("/api/catalog/model?objectCode=obj-a&keyword=%E5%9B%9E%E5%BC%B9", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("list 期望 200，得 %d: %s", rec.Code, rec.Body.String())
		}
		m := body(rec)
		if got := len(m["items"].([]any)); got != 1 {
			t.Fatalf("双过滤应 1 行，得 %d", got)
		}
		if m["page"].(float64) != 1 {
			t.Fatalf("page 缺省应为 1，得 %v", m["page"])
		}
		if m["pageSize"].(float64) != 1 {
			t.Fatalf("pageSize 缺省应 = len(items)=1，得 %v", m["pageSize"])
		}
	})

	t.Run("catalog_filter_case_insensitive", func(t *testing.T) {
		rec := get("/api/catalog/model?keyword=MD-A", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("list 期望 200，得 %d: %s", rec.Code, rec.Body.String())
		}
		if got := len(body(rec)["items"].([]any)); got != 1 {
			t.Fatalf("keyword 大小写不敏感经 HTTP 应命中 1 行，得 %d", got)
		}
	})

	t.Run("records_envelope_defaults", func(t *testing.T) {
		rec := get("/api/test-records", map[string]string{"X-Tenant": "T1"})
		if rec.Code != http.StatusOK {
			t.Fatalf("list 期望 200，得 %d: %s", rec.Code, rec.Body.String())
		}
		m := body(rec)
		items := m["items"].([]any)
		// 断言面到此为止：page / total / items 数。pageSize 字段未断言（见函数头注释）。
		if m["page"].(float64) != 1 {
			t.Fatalf("page 缺省应为 1，得 %v", m["page"])
		}
		if m["total"].(float64) != 3 {
			t.Fatalf("total 应 3，得 %v", m["total"])
		}
		if len(items) != 3 {
			t.Fatalf("items 应 3 行，得 %d", len(items))
		}
	})

	t.Run("records_filter_via_http", func(t *testing.T) {
		rec := get("/api/test-records?sampleId=S-1", map[string]string{"X-Tenant": "T1"})
		if rec.Code != http.StatusOK {
			t.Fatalf("list 期望 200，得 %d: %s", rec.Code, rec.Body.String())
		}
		if got := len(body(rec)["items"].([]any)); got != 2 {
			t.Fatalf("sampleId=S-1 经 HTTP 过滤应 2 行，得 %d", got)
		}
	})
}
