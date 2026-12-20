# ch033 演进态服务补丁记录（演进里程碑·非冻结 tag 存量·写作期引入 2026-12-18）

- 基底: snap-ch031/lab（冻结 tag v0.2.6-20261210 快照，3/3 blob 对拍全等复用件）
- 副本: `xr-know-029/chapters/_work/evolved-ch033/lab/`（临时区，复制后 blob 抽样 6 件全等；副本上打补丁，快照原件零改动）
- 差异全集（快照 → 演进态）:
  1. 新增 `internal/wsx/{hub.go,client.go}` = verify 工程 wsx 包原样复制（教学片段同源）
  2. 新增 `internal/wsx/default.go` = 进程级默认 hub + PublishFlowEvent（单房广播+事件带 tenantId，订阅端过滤——写作期简化取舍，回执明示）
  3. 修改 `internal/impl/harness/app.go` = 挂 `GET /api/ws`（Bearer 守卫复用 auth.Authenticate，与 REST 对称）
  4. 修改 `internal/impl/service/report_flow_service.go` = actStageOne 中 TransitionTo 成功后、return 前插 wsx.PublishFlowEvent（A 臂 §4 首选挂接点；不加 stage 门=全阶段播，裁定理由见补丁注释）
  5. go.mod/go.sum = go mod tidy 引入 github.com/gorilla/websocket v1.5.3
- 构建: `go build -mod=readonly -o ../lab-server-ch033.exe ./cmd/server` → 26,279,424 bytes，vet 零告警
- 与冻结 tag 态分立: 本二进制仅存在于 _work 临时区，非冻结 tag 产物；正文引用一律标注「写作期引入」
=== diff: internal/impl/harness/app.go ===
diff --git a/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/snap-ch031/lab/internal/impl/harness/app.go b/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/evolved-ch033/lab/internal/impl/harness/app.go
index 071bfb66..cc1b8509 100644
--- a/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/snap-ch031/lab/internal/impl/harness/app.go
+++ b/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/evolved-ch033/lab/internal/impl/harness/app.go
@@ -16,7 +16,9 @@ import (
 
 	genapi "lab-management-system-go/internal/gen/api"
 	apiserver "lab-management-system-go/internal/impl/api"
+	"lab-management-system-go/internal/impl/auth"
 	"lab-management-system-go/internal/impl/service"
+	wsx "lab-management-system-go/internal/wsx"
 )
 
 //go:embed docs/api-docs
@@ -32,6 +34,10 @@ func Assemble(db *gorm.DB, authSvc *service.AuthService) http.Handler {
 func assembleMux(db *gorm.DB, authSvc *service.AuthService) *http.ServeMux {
 	mux := http.NewServeMux()
 	mux.HandleFunc("GET /health", handleHealth)
+	// ch033 写作期引入·演进态补丁：WebSocket 推送端点（非冻结 tag 存量；演进里程碑）。
+	// 握手要求 Bearer（auth.Authenticate 复用 REST 守卫，claim tenant_id），订阅维度
+	// 口径见 internal/wsx/default.go PublishFlowEvent 注释。
+	mux.HandleFunc("GET /api/ws", handleWS)
 	mountDocsFace(mux)
 	_ = genapi.HandlerFromMux(apiserver.NewServerWithAuth(db, authSvc), mux)
 	return mux
@@ -42,6 +48,15 @@ func handleHealth(w http.ResponseWriter, _ *http.Request) {
 	_, _ = w.Write([]byte(`{"ok":true,"mode":"go"}`))
 }
 
+// handleWS ch033 写作期引入·演进态补丁：Bearer 守卫过闸后升级 WebSocket
+// （复用 REST 同一 auth.Authenticate；无/坏 token → 401，与 REST 对称）。
+func handleWS(w http.ResponseWriter, r *http.Request) {
+	if _, ok := auth.Authenticate(w, r); !ok {
+		return // 401 已由 Authenticate 写出
+	}
+	wsx.Default().ServeWS(w, r)
+}
+
 // mountDocsFace 挂 Swagger 文档面（rails config/routes.rb 镜像：/api-docs 与根
 // 302 跳 index.html；静态件 go:embed 进单二进制，openapi.json 由 gen-shared
 // 从 shared 契约生成、servers 清空让 try-it-out 打本域）。

=== diff: internal/impl/service/report_flow_service.go ===
diff --git a/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/snap-ch031/lab/internal/impl/service/report_flow_service.go b/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/evolved-ch033/lab/internal/impl/service/report_flow_service.go
index 4f02fa9e..c8d33426 100644
--- a/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/snap-ch031/lab/internal/impl/service/report_flow_service.go
+++ b/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/evolved-ch033/lab/internal/impl/service/report_flow_service.go
@@ -12,6 +12,7 @@ package service
 
 import (
 	familyerrors "lab-management-system-go/internal/impl/errors"
+	wsx "lab-management-system-go/internal/wsx"
 )
 
 // SubmitNext submit 串行链。
@@ -101,6 +102,11 @@ func (s *ReportFlowService) actStageOne(stage, id, action, operator string,
 		From: current, To: target, Action: action, Operator: operator, Reason: reason}); err != nil {
 		return ActResult{ID: id, Message: err.Error()}
 	}
+	// ch033 写作期引入·演进态补丁（A 臂 §4 首选挂接点：TransitionTo 成功后、
+	// return 前）：状态变更已确认成功即广播，不播失败态；不加 stage 门（裁定=
+	// 教学叙事完整优先，全阶段 act 均播，订阅端按事件 type/tenantId 自行过滤）。
+	// 非冻结 tag 存量——冻结 v0.2.6-20261210 无任何 websocket 痕迹（A 臂实证）。
+	wsx.PublishFlowEvent(s.TenantID, id, current, target, action, operator)
 	return ActResult{ID: id, OK: true, FlowStatus: target}
 }
 

=== go.mod diff ===
diff --git a/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/snap-ch031/lab/go.mod b/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/evolved-ch033/lab/go.mod
index c305be27..83da0921 100644
--- a/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/snap-ch031/lab/go.mod
+++ b/D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/chapters/_work/evolved-ch033/lab/go.mod
@@ -5,6 +5,7 @@ go 1.26.0
 tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen
 
 require (
+	github.com/gorilla/websocket v1.5.3
 	github.com/oapi-codegen/runtime v1.8.0
 	gopkg.in/yaml.v3 v3.0.1
 	gorm.io/driver/postgres v1.6.3
