package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()

	// 读者在此挂自己的资源路由：示例以检测对象 /api/catalog/objects 为例，
	// 先挂列表路由，回显固定 JSON 占位，后续练习再把真数据接进来
	mux.HandleFunc("GET /api/catalog/objects", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"items":["obj-100","obj-101"],"page":1,"total":2}`)
	})

	// 再挂一条带路径参数的路由：{code} 通配段配合 PathValue 按名取值，
	// 读者照这个形态为自己的资源补齐查看、更新、删除路由
	mux.HandleFunc("GET /api/catalog/objects/{code}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"code":%q,"found":true}`, r.PathValue("code"))
	})

	// 配套契约文档骨架（OpenAPI 文档面，yaml 形态）与上面两条路由一一对应：
	// paths:
	//   /api/catalog/objects: {get: {operationId: Object_listObjects}}
	//   /api/catalog/objects/{code}: {get: {operationId: Object_getObject, parameters: [{name: code, in: path}]}}

	// httptest 直打 mux 验证两条路由命中，不占端口即可自查练习结果
	for _, target := range []string{"/api/catalog/objects", "/api/catalog/objects/obj-100"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		mux.ServeHTTP(rec, req)
		log.Printf("GET %s -> %d %s", target, rec.Code, rec.Body.String())
	}
}