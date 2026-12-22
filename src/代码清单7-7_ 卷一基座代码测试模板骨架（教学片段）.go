package main

// store_test.go — 卷一基座代码测试模板骨架：table-driven 与 httptest 合一（教学片段）。
// 使用方式：新建空目录，执行 go mod init demo，把本文件存为 store_test.go，再执行 go test ./。
// 依赖只有标准库；其中 item、seed、filter、handler 是被测代码的最小替身，
// 实际使用时替换为卷一基座代码里的真实类型与函数，测试骨架原样保留。

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// item 为被测数据行替身：字段足够少，聚焦测试骨架本身。
type item struct {
	Code string
	Name string
}

// seed 返回固定种子数据。为什么固定：测试必须可重复，每次运行读到同一份数据，
// 失败才能归因到代码而不是数据漂移。
func seed() []item {
	return []item{
		{Code: "md-a", Name: "回弹仪"},
		{Code: "md-b", Name: "超声波仪"},
	}
}

// filter 是被测函数替身：keyword 大小写不敏感 substring，空 keyword 返回全量。
func filter(rows []item, keyword string) []item {
	kw := strings.ToLower(keyword)
	out := make([]item, 0, len(rows))
	for _, r := range rows {
		// 比较前先归一，保证大小写不敏感；归一缺失是缺陷高发点，测试先行锁住
		if kw == "" || strings.Contains(strings.ToLower(r.Code), kw) ||
			strings.Contains(strings.ToLower(r.Name), kw) {
			out = append(out, r)
		}
	}
	return out
}

// TestFilterTableDriven 表驱动骨架：用例表加循环断言。
// 为什么用表驱动：新增边界用例只需在表里加一行数据，断言逻辑零改动；
// 子测试名按行为命名，失败输出直接读出业务语义。
func TestFilterTableDriven(t *testing.T) {
	tests := []struct {
		name    string
		keyword string
		want    []string
	}{
		{name: "empty_keyword_returns_all", keyword: "", want: []string{"md-a", "md-b"}},
		{name: "keyword_case_insensitive", keyword: "MD-A", want: []string{"md-a"}},
		{name: "keyword_substring", keyword: "超声", want: []string{"md-b"}},
		{name: "keyword_no_hit_empty", keyword: "zz", want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filter(seed(), tt.keyword)
			codes := make([]string, 0, len(got))
			for _, r := range got {
				codes = append(codes, r.Code)
			}
			// 序列比较用 reflect.DeepEqual 逐元素判定，避免手写下标循环漏判长度差
			if !reflect.DeepEqual(codes, tt.want) {
				t.Fatalf("得 %v, 期望 %v", codes, tt.want)
			}
		})
	}
}

// handler 是被测入口替身：把 filter 包成 JSON 信封，page 缺省 1 是接口合同的
// 惯例约定。信封缺省值、状态码映射这类接口层缺陷只在 HTTP 入口可触达。
func handler(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{
		"page":  1,
		"items": filter(seed(), r.URL.Query().Get("keyword")),
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

// TestHandlerHTTPTest httptest 骨架：NewRequest 构造请求、NewRecorder 接住响应，
// 不监听端口即可打通入口层。为什么不用真服务器：真监听慢且占端口，
// httptest 在内存中走完同一条调用路径，接口用例才能进秒级回归。
func TestHandlerHTTPTest(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/items?keyword=MD-A", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	// 先断言状态码再解信封：状态码错了信封内容通常无意义，早失败早定位
	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200, 得 %d: %s", rec.Code, rec.Body.String())
	}
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("响应非 JSON 信封: %v; body=%s", err, rec.Body.String())
	}
	// 信封缺省字段逐个断言：覆盖率只证明代码被执行过，断言面才拦得住值错误
	if m["page"].(float64) != 1 {
		t.Fatalf("page 缺省应为 1, 得 %v", m["page"])
	}
	if got := len(m["items"].([]any)); got != 1 {
		t.Fatalf("keyword 过滤应命中 1 行, 得 %d 行", got)
	}
}