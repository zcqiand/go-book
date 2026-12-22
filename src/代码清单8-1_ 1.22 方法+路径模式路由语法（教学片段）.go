package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
)

// newModelMux 把型号资源的四条路由集中注册在同一个 ServeMux 上，
// 返回独立函数是为了让 main 里的路由面与请求驱动面分开，各自可读
func newModelMux() *http.ServeMux {
	mux := http.NewServeMux()

	// 1.22 方法+路径模式把 HTTP 方法写进模式串开头：列表与创建共用同一路径，
	// 方法不同即路由不同，不必再在 handler 里按 r.Method 手写 switch 分支
	mux.HandleFunc("GET /api/catalog/models", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"items":[],"page":1,"pageSize":0,"total":0}`)
	})

	mux.HandleFunc("POST /api/catalog/models", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"code":"mdl-new","name":"新型号"}`)
	})

	// {code} 是路径参数通配段：模式里按名声明，handler 里用 PathValue 按名取值，
	// 路径参数的解析由路由器完成，免手工拆 URL 字符串
	mux.HandleFunc("PUT /api/catalog/models/{code}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"code":%q,"updated":true}`, r.PathValue("code"))
	})

	mux.HandleFunc("DELETE /api/catalog/models/{code}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	return mux
}

func main() {
	mux := newModelMux()

	// httptest.NewRequest 构造请求直接打 mux（第 7 章已立的请求构造法），
	// 不占端口即可验证路由命中与路径参数解析，四条路由各发一例
	cases := []struct {
		method string
		target string
	}{
		{http.MethodGet, "/api/catalog/models"},
		{http.MethodPost, "/api/catalog/models"},
		{http.MethodPut, "/api/catalog/models/mdl-100"},
		{http.MethodDelete, "/api/catalog/models/mdl-100"},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(c.method, c.target, nil)
		mux.ServeHTTP(rec, req)
		log.Printf("%-6s %-34s -> %d %s", c.method, c.target, rec.Code, rec.Body.String())
	}
}