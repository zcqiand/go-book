# ch010 实测 A 臂回执 — saas-go 冻结快照起服 + 三样本实录

- 日期：2026-12-16
- 快照源：`saas-identity-platform-go @ v0.2.6-20261215`（`git archive | tar -x` 导出，零触碰工作树；工作树实态 tag+3 commit `25e13b4`）
- 快照落位：`output/xr-know-029/code/go-book/lab/ch010/saas-baseline/`（编排层勘误：exec 原文「落 saas 仓 lab/ch010/」改随书仓，此注记已按要求入 pending notes 口径）
- 结果：三样本全 PASS，两条差异读数如实登记（见下）

## 起服链（实测）

1. 隔离库：本机 PG `127.0.0.1:54321`（家族统一库），`CREATE DATABASE x029_ch010_verify`（node pg 驱动建库——本机盘上无 psql.exe，实况登记）
2. 建表：**快照内无迁移机制**——main.go 仅 `gorm.Open`，无 AutoMigrate、无 seed、仓内零 .sql。表结构真源在 `saas-identity-platform-shared` 仓 `drizzle/`（ADR-0025 drizzle journal，3 个迁移）。跑 shared 仓 `scripts/migrate-db.mjs`（DATABASE_URL 指向隔离库）→ 建表成功
3. 灌种：shared 仓 `scripts/seed-db.mjs`（TRUNCATE 全量重灌语义；dev 守卫只拦 `*_dev` 尾库名）→ 家族种子 9 表（tenant 3 / oauth_client 4 / sys_user 5 / sys_role 4 / tenant_member 6 / tenant_member_role 6 / tenant_application 3 / sys_menu 42 / sys_role_menu 72）
4. 起服：快照目录 `SERVER_PORT=5111 DATABASE_URL=...x029_ch010_verify go run ./cmd/server`，另带 .env.test 镜像的 JWT（HS256 key/issuer/audience/ttl）与 `SAAS_CORS_ALLOWED_ORIGINS`（装配期 fail-fast 必需）
5. 起服读数：`GET /health` → **200 `{"ok":true,"mode":"go"}`**（家族探活契约命中），日志 `listening addr=:5111`

## 鉴权链（实测）

- 登录：`POST /api/v1/auth/login {alice/dev123456/lab-management}` → 200 accessToken（HS256，claims=sub+tenant_id）+ refreshToken + currentTenantId
- admin 面（/admin/tenants）：JWT 必需（authOrStop），无 token → 401
- tenant 面（/tenants/{tenantId}/roles）：guardTenant——JWT + 路径租户与 token tenant_id claim 一致，不一致 → 403

## 三样本状态

| # | 样本 | 状态 | 关键读数 |
|---|------|------|---------|
| 1 | 租户列表（envelope 正样本） | PASS | 200 `{"items":[...],"page":0,"pageSize":20,"total":3}`，信封四键 |
| 2 | 创建租户 400 约束违规 | PASS | 缺必填 name → 400 `{"code":"BAD_REQUEST","message":"name: is required"}` |
| 3 | 角色详情 404 不泄露存在性 | PASS | 本租户不存在 id → 404 `{"code":"NOT_FOUND","message":"record not found"}`；跨租户越界对照 → 403 `{"code":"FORBIDDEN","message":"forbidden"}` |

## 差异读数（如实登记，正文引用须避坑）

1. **tenantKey 长度校验缺失**：契约 minLength=2，但快照口径 POST tenantKey="a" → **200 创建成功**（服务端未实现长度校验）。正文写校验示例只用 s2a 缺必填形态。
2. **唯一约束冲突=500**：重复 tenantKey "acme" → **500 `{"code":"INTERNAL","message":"internal error"}`** 而非 400/409。正文写「400 约束违规」只可用缺必填样本。
3. **存在性口径精确化**：404（不泄露存在性）只覆盖「本租户内查无此行」；跨租户访问存在资源=403（租户缝校验先于行查询），并非全用 404 掩护。
4. 工作树 vs tag 差异：快照已含 DTO status 两态映射行为（"active" 字符串）；工作树领先的 3 commit（25e13b4 等）不影响本次读数口径。

## 分层布局首访读数（internal/ 一层 + 一句话职责）

- `internal/config/` — env 装配：只读 SERVER_PORT / DATABASE_URL，缺失即 fail-fast（禁默认值兜底）
- `internal/gen/` — oapi 生成面：entity/api/gen types（openapi 契约生成代码，不手改）
- `internal/impl/api/` — HTTP handler 层：ServerInterface 落地，鉴权守卫（authOrStop/guardTenant）+ 状态码映射，语义下沉 service
- `internal/impl/service/` — 业务语义层：Login/AdminTenants/TenantRoles 等，触库查询在此
- `internal/impl/errors/` — 家族错误信封（BAD_REQUEST/NOT_FOUND/FORBIDDEN/INTERNAL）
- `internal/impl/render/` — 响应渲染（WriteJSON）
- `internal/impl/auth/` — JWT 编解码 + claims context + RequirePathTenant 租户缝
- `internal/impl/ids/` — ID 工具
- `internal/impl/harness/` — HTTP 装配根：路由挂载 + CORS 壳 + /health + /api-docs（go:embed）
- `internal/server/` — net/http server 封装
- `internal/testsupport/` — 测试真库 harness：saas_test + WithTx 事务回滚保种子（不在运行装配链内）
- `cmd/server/main.go` — 组合根：读 env → gorm.Open → harness.Assemble(db) → ListenAndServe

## 隔离库清理挂账

`x029_ch010_verify` 库批末清理（编排层 pending notes 记账；本臂不删，后续臂可能复用）。

## 产出物

- `saas-baseline/`（冻结快照，随书仓内建档）
- `verify-a/results.json`（三样本全量 request/response/status/timestamps）
- `verify-a/raw/*.txt`（curl 原文含响应头）+ `verify-a/server.log`（起服日志）
- `verify-a/receipt.md`（本件）
