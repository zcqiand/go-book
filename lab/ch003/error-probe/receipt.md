# ch003 M02 合同管理错误链路实测回执（2026-12-16）

## 环境摘要

- baseline @ v0.2.6-20261210（HEAD b6b2d7f，工作树 clean，收尾复核仍 0 改动；二进制落本目录，baseline 零接触）
- 服务：cmd/server 真进程 :5211，DATABASE_URL→隔离库 `x029_ch003_verify`（shared `drizzle/0000_target_ddl.sql` 4bd07fc 建表 26 张 + specialty/report_names 种子各 1 行；psql 缺席，psycopg2 灌 DDL，与 CI 同源）
- token：手签 HS256（sub/iat/exp/typ=access/iss/tenant_id=TENANT-001，无 aud，镜像 auth.TokenService.IssueAccess），/health 200 后注入
- 接口：M02.F01 I02/I03/I05 + I04 如实探测；逐条数据见 `results.json`（19 例：4 基线 + 10 必填/枚举 + 3 删除链 + 2 更新对照）

## 实测读数

| 场景 | 端点 | 状态码 | 响应体关键字段 | 错误链形状 |
|------|------|--------|----------------|-----------|
| 详情不存在 | GET /api/contracts/{id} | **404** | `{"code":"NOT_FOUND","message":"Contract not found"}` | 业务语义（service 显式 ErrNotFound） |
| 创建缺必填 ×7 组（缺一/全缺/空串） | POST /api/contracts | **400** | `{"code":"BAD_REQUEST","message":"contractCode/clientUnit/... are required"}` | 业务语义；六键集中单判断，message 合并不指明缺哪个字段 |
| 创建 status 非法枚举 | POST /api/contracts | **400** | `message:"unexpected status 'banana'"` | 业务语义，回显非法值 |
| 删除被接样引用合同（1 行 sample_receipts 引用） | DELETE /api/contracts/{id} | **500** | `{"code":"INTERNAL","message":"internal error"}` | **透传泛化**：PG `23001 RESTRICT`（`sample_receipts_contract_fk`）原始错误直返未包装 → handler 判型失败落 500；SQLSTATE 仅服务端日志可见，客户端零细节 |
| 删除无引用合同（对照） | DELETE | **204** | 空体 | 成功形状 |
| 删除不存在/已删（对照） | DELETE | **404** | NOT_FOUND | 业务语义 |
| 更新存在合同（功能树记「开发中」） | PUT /api/contracts/{id} | **200** | DTO 回显，projectName 改动复读落库确认 | **路由已注册且功能可用**（PATCH 语义+status 枚举校验+不存在 404 均同源生效）——与功能树「开发中」标注不符，实际已上线 |

## 结论（150 字内）

三态分明：应用层显式错误=业务语义 `{code,message}`（404/400，判型用 `err.(*E)` 断言、服务层零 wrap，`errors.As` 可判）；PG 约束违例=原始错误直返→泛化 500 INTERNAL 不泄露细节（错误包装层数 0，无 409/422 分型）；必填校验为六键集中单判断不指明字段。另：I04 更新接口功能树记「开发中」但实测已完整上线（200/404/400 全语义正确），写稿须按实测口径而非功能树。
