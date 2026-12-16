# ch012 实测 A 臂回执 — saas-go 冻结快照 · 装配链底查 · 隔离库 · 起服+鉴权链+时序实录

- 日期：2026-12-16
- 快照源：`saas-identity-platform-go @ v0.2.6-20261215`（源 commit `acd71a740df7769f710baa144d102078efb3d4be`；`git archive | tar -x` 导出，零触碰工作树）
- 仓工作树实态：HEAD=`25e13b4`（tag+3 commit 越态，与本仓 ch010 批登记一致），全程未读未检未改
- 快照落位：`output/xr-know-029/code/go-book/lab/ch012/saas-baseline/`（只读底稿；探针 scratch 副本另放 `_work/snapshot-work`，正式快照零改动）
- 结果：装配链底查+fn 绑定面+鉴权链 13 探针+时序探针全 PASS，差异读数如实登记（见下）

## 库五件套

- 库名：`x029_ch012_verify`（本机 PG `127.0.0.1:54321`，postgres/postgres；建库走 node pg 驱动——本机无 psql.exe，ch010 实况同口径）
- 表数：public 13 张 = 12 业务表 + `__drizzle_migrations`
- 种子：145 行（tenant 3 / oauth_client 4 / sys_user 5 / sys_role 4 / tenant_member 6 / tenant_member_role 6 / tenant_application 3 / sys_menu 42 / sys_role_menu 72——与 ch010 同数）
- 迁移：shared 仓 `scripts/migrate-db.mjs`（PG_HOST/PG_PORT/PG_USER/PG_PASSWORD/PG_DATABASE env 指向隔离库），3 迁移 apply 成功
- 种子脚本：shared 仓 `scripts/seed-db.mjs`（**要 DATABASE_URL env 直传**，PG_* 不吃——与 migrate-db.mjs 入参不同，实况登记）；TRUNCATE 全量重灌语义
- shared 仓 HEAD=`47ad8c1`（非冻结态，如实登记）

## 起服链（实测）

1. env 全集（.env.test 镜像）：`SERVER_PORT=5113` + `DATABASE_URL=...x029_ch012_verify` + JWT 四键（HS256 key/issuer/audience/ttl=3600）+ `SAAS_CORS_ALLOWED_ORIGINS`（装配期 fail-fast 必需，缺则 panic）
2. 快照目录 `go run ./cmd/server` → `listening addr=:5113`
3. `GET /health` → 200 `{"ok":true,"mode":"go"}`

## 装配链底查结论（源码定位）

- **组合根** `cmd/server/main.go`：env → `gorm.Open(postgres)` → `harness.Assemble(db)` → `server.New(addr, handler)` → `ListenAndServe`
- **真实中间件链只有一层 CORS 壳**：`harness/app.go:27` `Assemble = withCORS(corsAllowedOrigins(), assembleMux(db))`；`assembleMux` = `/health` + `/api-docs`（go:embed）+ `genapi.HandlerFromMux(apiserver.NewServer(db), mux)`
- **鉴权/租户缝不在链上，在 handler 体内**：`auth/tenant_guard.go` 注释实锤「oapi-codegen 无中间件挂点→每个 protected handler 首行 s.auth(w, r)」；`me_impl.go:17-20` auth 薄包装；admin_/client_menus_/tenant_* 全域同款 `authOrStop`
- **签名两形**（教学素材，源码定位）：`withCORS(allowed, next http.Handler) http.Handler`（闭包捕配置）vs `Guard(next http.HandlerFunc) http.HandlerFunc`；claims 进 context 用私有 key type
- **请求日志中间件：仓内零存在**（全仓非测试 grep 唯一 slog=main.go listening 行）——正文引用一律教学片段口径，禁反写成仓内实码
- **生成层 `siw.HandlerMiddlewares` 机制在但零注册**（gen_api.go 循环在、无人 append）

## 鉴权链读数（13 探针，逐字在 raw/）

- 登录：`POST /api/v1/auth/login {username:alice,password:dev123456,clientId:lab-management}` → 200；accessToken=HS256（claims aud/iss/sub/tenant_id），**exp-iat=3600 TTL 实证**
- admin 面：无 token → 401 `INVALID_CREDENTIALS` + `Www-Authenticate: Bearer realm="api"`；带 token → 200
- M01.F03.I01 `GET /me/tenants` → 200 裸数组（alice 2 成员关系：tenant ...0001/...0002）
- M01.F03.I02 `POST /me/tenants/{tenantId}/switch` → 200 **换签新 JWT**（tenant_id claim 实证换成 ...0002）——切换语义=换签 token，非服务端会话态修改
- M00.F02.I01 `GET /tenants/{tenantId}/members`：本租户 200；跨租户（alice 非成员）→ 403 `FORBIDDEN`（租户缝校验先于行查询）
- 换签 token 打旧租户 → 403（`RequirePathTenant`：路径≠claim）；打新租户 → 200

## 中间件时序实测（独有素材，教学片段口径）

- **仓内无请求日志中间件**→ 探针壳（probeLayer 观测中间件）在快照 scratch 副本 `_work/snapshot-work/cmd/timingprobe` 构建，包真实 `harness.Assemble(db)`；正式快照零改动
- 洋葱序逐字打印（raw/timing-probe.log）：`outer IN → inner IN →（withCORS→ServeMux→handler→s.auth）→ inner OUT → outer OUT`
- 耗时读数：401 无 token total=0s（守卫拒绝零 DB）；跨租户 403 total=0s（**租户缝先于行查询的耗时层实证**）；admin 首查 16.5~20.8ms（冷）；me/tenants 暖查 1.1~2.9ms；health 首查 503.9µs
- GORM SLOW SQL 1 条（login INSERT 639.755ms，>=200ms Warn）=冷启动读数，禁当稳态性能数据（ch011 判例同口径）

## fn 绑定面核验（exec source_paths 逐字核在位）

| fn_id | source_paths | 结论 |
|---|---|---|
| M01.F03.I01 列出我的租户成员关系 | me_impl.go / me_service.go | 在位，fn-id 注释对上（me_impl.go:36） |
| M01.F03.I02 切换当前租户 | 同上 | 在位，注释对上（me_impl.go:66，「换签 JWT」） |
| M00.F02.I01 成员列表 | tenant_members_impl.go / tenant_members_service.go | 在位，注释对上（tenant_members_impl.go:73） |

无 ch010 式 note 对调；**无出入，不触发停笔条款**。

## 差异读数（如实登记，正文引用须避坑）

1. **请求日志中间件仓内不存在**——exec「请求日志中间件实现与字段设计」清单须按教学片段口径入稿并显式标注，装配链/租户解析清单可用仓内实码（标注 tag+相对路径）。
2. **中间件链措辞精确化**：真实链=CORS 一层壳；鉴权在 handler 体内首行（守卫不进链）；「中间件链」教学叙事与该实况的落差本身就是本章好素材（装配期只有 CORS，每域守卫在入口）。
3. 生成层 HandlerMiddlewares 机制在但零注册——禁写「仓内注册了中间件」。
4. shared 仓 HEAD=47ad8c1 非冻结态；seed-db.mjs 与 migrate-db.mjs 入参 env 不同（前者 DATABASE_URL，后者 PG_*）。
5. 换签后旧 token 对旧租户是否仍 200 未采样（未测点，登记）。
6. 探针壳非仓内实码：正文引用时序输出须标「教学片段」，禁锚进 saas 仓源码清单。

## 产出物

- `saas-baseline/`（v0.2.6-20261215 只读快照，源 commit acd71a74）
- `verify-a/results.json`（底查+库+鉴权链+时序全量读数）
- `verify-a/raw/*.txt`（01~14 探针原文含响应头）+ `raw/server.log`（逐字）+ `raw/timing-probe.log`（逐字）
- `verify-a/receipt.md`（本件）
- 探针源码在 `_work/snapshot-work/cmd/timingprobe/`（scratch，不入库）
- 隔离库 `x029_ch012_verify` 保留（批末清理挂账编排层，同 ch010 口径）
