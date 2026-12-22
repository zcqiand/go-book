package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// 第 1 步的契约段（openapi.yaml，读者在自己的契约文件里追加）：
// paths:
//   /api/equipment:
//     get:
//       operationId: Equipment_listEquipment
//       parameters:
//         - name: keyword
//           in: query
//           required: false
//           schema: {type: string}
//         - name: page
//           in: query
//           required: false
//           schema: {type: integer, format: int32}
//   配套 schema：EquipmentList 信封四字段 items/page/pageSize/total 全 required
//
// 第 2 步：go tool oapi-codegen -config oapi-codegen.cfg.yaml <契约文件>
//   生成物落生成区，先删后写；重生成会把生成区手改的任何一行覆盖还原（9.5 节方向一）
//
// 第 3 步：填手写层 handler（签名由生成接口机械提取，不改生成区文件）
//   下面是练习起点：照合同列表的形状返回缺省信封，读者在此基础上接入自己的业务

// EquipmentListEquipment 手写层薄壳，四段结构照清单 9-5 的合同列表同构展开
func EquipmentListEquipment(w http.ResponseWriter, r *http.Request) {
	keyword := r.URL.Query().Get("keyword")
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil {
			page = n
		}
	}
	resp := map[string]any{
		"items": []string{}, "keyword": keyword,
		"page": page, "pageSize": 20, "total": 0,
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
	log.Printf("equipment list keyword=%s page=%d", keyword, page)
}

func main() {
	mu := http.NewServeMux()
	// 路由装配本来由生成区的 HandlerFromMux 承担；此处仅示意本地自测挂法，
	// 真实工程里这段注册代码同样来自生成区
	mu.HandleFunc("GET /api/equipment", EquipmentListEquipment)
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mu))
}