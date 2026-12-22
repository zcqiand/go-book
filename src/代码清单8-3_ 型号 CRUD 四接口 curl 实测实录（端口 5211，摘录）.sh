# 型号 CRUD 四接口在真实入口（端口 5211）的实测实录，响应 JSON 逐字照录。
# 令牌按仓内 token_service.go 的 IssueAccess 同 claim 形状本地铸造，
# 除第 1 例外各请求统一带 Authorization: Bearer 头。

# ① 无令牌访问受保护接口：错误信封统一 {code,message} 形状（沿用第 3 章错误映射口径）
$ curl -s -w "\n[HTTP %{http_code}]\n" http://127.0.0.1:5211/api/catalog/models
{"code":"INVALID_CREDENTIALS","message":"invalid credentials"}
[HTTP 401]

# ② 带令牌 GET 列表：种子 2 行，信封 page/pageSize/total 回显不切页
$ curl -s -w "\n[HTTP %{http_code}]\n" -H "Authorization: Bearer $TOKEN" http://127.0.0.1:5211/api/catalog/models
{"items":[{"code":"mdl-ch008-a","createdAt":"2026-12-16T11:43:53.875366+08:00","inspectionObjectCode":"obj-ch008-seed","name":"ch008实测种子型号A","remark":"seed row A","sortOrder":1,"updatedAt":"2026-12-16T11:43:53.875366+08:00"},{"code":"mdl-ch008-b","createdAt":"2026-12-16T11:43:53.875366+08:00","inspectionObjectCode":"obj-ch008-seed","name":"ch008实测种子型号B","sortOrder":2,"updatedAt":"2026-12-16T11:43:53.875366+08:00"}],"page":1,"pageSize":2,"total":2}
[HTTP 200]

# ③ POST 创建：请求体落 UTF-8 文件后用 --data-binary 直传字节。
# Windows 下 curl 命令行内嵌中文会被 ANSI 代码页转码落库（本章实测踩坑），
# 带中文请求体的 HTTP 实测一律走文件体
$ printf '%s' '{"code":"mdl-ch008-c","name":"ch008实测型号C","inspectionObjectCode":"obj-ch008-seed","remark":"ch008 I02 实测创建","sortOrder":3}' > body_create.json
$ curl -s -w "\n[HTTP %{http_code}]\n" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" --data-binary @body_create.json http://127.0.0.1:5211/api/catalog/models
{"code":"mdl-ch008-c","createdAt":"2026-12-16T11:45:41+08:00","inspectionObjectCode":"obj-ch008-seed","name":"ch008实测型号C","remark":"ch008 I02 实测创建","sortOrder":3,"updatedAt":"2026-12-16T11:45:41+08:00"}
[HTTP 200]

# ④ PUT 部分更新：请求只给 name 与 sortOrder，remark 与 inspectionObjectCode 原值保留
$ printf '%s' '{"name":"ch008实测型号C-改","sortOrder":30}' > body_update.json
$ curl -s -w "\n[HTTP %{http_code}]\n" -X PUT -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" --data-binary @body_update.json http://127.0.0.1:5211/api/catalog/models/mdl-ch008-c
{"code":"mdl-ch008-c","createdAt":"2026-12-16T11:45:41+08:00","inspectionObjectCode":"obj-ch008-seed","name":"ch008实测型号C-改","remark":"ch008 I02 实测创建","sortOrder":30,"updatedAt":"2026-12-16T11:45:41+08:00"}
[HTTP 200]

# ⑤ POST 缺必填 name：service 层校验拒绝，映射为 400
$ printf '%s' '{"code":"mdl-ch008-d"}' > body_invalid.json
$ curl -s -w "\n[HTTP %{http_code}]\n" -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" --data-binary @body_invalid.json http://127.0.0.1:5211/api/catalog/models
{"code":"BAD_REQUEST","message":"code and name are required"}
[HTTP 400]

# ⑥ PUT 未知 code：寻址不到记录，service 层统一 404 出口（请求体同样走文件体）
$ printf '%s' '{"name":"不存在目标"}' > body_missing.json
$ curl -s -w "\n[HTTP %{http_code}]\n" -X PUT -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" --data-binary @body_missing.json http://127.0.0.1:5211/api/catalog/models/mdl-ch008-nope
{"code":"NOT_FOUND","message":"record not found"}
[HTTP 404]

# ⑦ DELETE：契约约定删除 204 无体，实测无响应体；删后查库终态仅剩种子 2 行，链路闭合
$ curl -s -w "\n[HTTP %{http_code}]\n" -X DELETE -H "Authorization: Bearer $TOKEN" http://127.0.0.1:5211/api/catalog/models/mdl-ch008-c
[HTTP 204]