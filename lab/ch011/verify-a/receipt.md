# ch011 实测臂 A 回执（2026-12-16）

## 快照源

- 仓：`D:\qiand-life\1-projects\xr-code-suite\output\lab-management-system-go`
- tag：`v0.2.6-20261210`；tag commit hash：`b6b2d7f2c87e3010b62b1f68f6d92703382e4b76`
- 导出方式：`git archive v0.2.6-20261210 | tar -x` → `code/go-book/lab/ch011/lab-baseline/`（只读快照，零触碰仓工作树、零 checkout）
- 导出前仓工作树状态：porcelain 空（clean），树在 v0.2.7-20261215（tag+2 commit 越态，与 ch006 偏差登记一致）——全程未读工作树源码
- 绑定面 sha256 留底：`verify-a/binding-files-sha256.txt`（impl/service/go.mod 三件）

## 库五件套

| 项 | 读数 |
|---|---|
| host:port | 127.0.0.1:54321（本机 PG 18.4，未碰共享/远程） |
| user | postgres |
| 库名 | x029_ch011_verify（本臂新建隔离库） |
| 建库方式 | node pg 驱动（本机无 psql.exe，ch010 同款先例） |
| 表数 | 27（26 种子表 + __drizzle_migrations） |

## 迁移/种子实况

- 迁移：shared 仓 `scripts/migrate-db.mjs`（PG_* env → drizzle-kit migrate）→ `migrations applied successfully`；shared HEAD=`6b5b6a4`（REQ-2026-044 批④ SSOT 回归，**非冻结态**，工作树仅 `.state/alignment.json` 脏——如实登记）
- 种子：shared 仓 `scripts/seed-db.mjs`（DATABASE_URL 入口，**upsert 幂等**，非 saas 家族 TRUNCATE 语义）→ 26 表 4377 行（snapshot dumped_at=2026-08-23，source=lab_dev）
- 目标表读数：`inspection_models`=98 行（`inspection_brands`=51 / `inspection_specs`=125 / `inspection_grades`=386）

## 起服链

1. `go build ./cmd/server`（go1.27.3 工具链对 go.mod `go 1.26.0`，编译零报错）→ `_work/server-run/lab-server.exe`（快照内零构建产物，快照保持纯净）
2. env：`SERVER_PORT=5112`（卡面 ≥5112 避开 ：5111）+ `DATABASE_URL` 指隔离库 + JWT 三键（取仓 `.env.example` dev 键值）+ `LAB_SAAS_*` 五键（模板值，本轮未走登录端点故 IdP 未触达）+ `LAB_CORS_ALLOWED_ORIGINS`
3. `INFO listening addr=:5112` 即健康；无 token → 401 守卫在位
4. token：按仓 `jwt.go Encode` 同口径手签 HS256 access token（`_work/mint_token.mjs`），与起服 env 同 `JWT_SIGNING_KEY`——服务端 `Verify` 是本地 HMAC 验签（guard.go），不依赖 saas IdP；**登录端点（AuthLogin→saas UserLogin）本轮未实测**，涉登录链读数归零

## CRUD 基线读数（M04.F06 型号，详 results.json + raw/）

- list 200（items=98/page=1/pageSize=98/total=98，page 缺省 1、pageSize 缺省=items.size 的 live 语义在位）
- create 200 → PG 复核行在位（98→99）；update 200（nil 跳过+updated_at 恒刷新，createdAt 不变）；delete 204 无体 → PG 复核 0 行（99→98）
- 负例：update 未知 code→404 `{NOT_FOUND,record not found}`；缺 name→400 `{BAD_REQUEST,code and name are required}`；无 token→401+`WWW-Authenticate: Bearer realm="api"`
- GORM SQL 日志：默认 `&gorm.Config{}` → 默认 logger **Warn 级**（慢查询 ≥200ms+错误）；本轮仅 2 条 SLOW SQL 行（481.161ms/rows:98 全表 SELECT、251.061ms/rows:1 keyword LIKE），逐字存 `raw/server-log.txt`；常规 CRUD SQL 无日志行

## 差异读数（如实登记，正文禁反写）

1. **连接池=零配置**：全仓零 `SetMaxOpenConns/SetMaxIdleConns/SetConnMaxLifetime/SetConnMaxIdleTime`；main.go `&gorm.Config{}` 默认——走 database/sql 缺省（MaxIdleConns=2、MaxOpenConns 无上限、lifetime 无限）。exec 交付物写「连接池配置」时须按「仓内未配置、参数模板属教学片段」口径，禁写「已配置」。
2. **钩子零使用**：全仓零 BeforeCreate/BeforeUpdate 等；时间戳=service 层 NowISO() 应用层维护。exec 的「钩子示例」只能标「教学片段」，禁标仓内实码。
3. **目录域零 struct 模型**：catalog_service 走 `Table(name)` 动态表+`map[string]any` DTO（四表同构）——「GORM 模型标签」在 M04 绑定面无实码对应，同教学片段口径。
4. **契约无单条 GET**：`/api/catalog/models` 仅 GET 列表/POST/PUT/DELETE；单条寻址=service.find()（update/delete 前置）+list keyword。
5. **注释失准（TEXT 列）**：catalog_service.go 注释称 created_at/updated_at 是 TEXT 列；实库 information_schema+drizzle DDL 实证=`timestamp with time zone`。实测时区行为：NowISO 写 UTC+00:00 串→pgx 入 timestamptz→读出 time.Time→json.Marshal 出本地偏移（响应 `2026-12-16T13:42:51+08:00`，UTC 时刻 05:42:51Z）。正文禁引 TEXT 口径（ch010 c03 注释失准同款判例）。
6. **迁移/种子在仓外**：快照内零 .sql、零 AutoMigrate；建表=shared 仓 drizzle、灌种=shared 仓 seed-db.mjs（upsert）。正文「迁移」表述按「schema 真源在 shared 仓」口径。
7. **shared 仓非冻结态**：迁移/种子取自 shared HEAD 6b5b6a4（tag 之后的提交）——与「lab 冻结 tag」口径的边界如实在此登记；drizzle DDL 的 inspection_* 表面与 lab tag v0.2.6-20261210 语义一致（零 descope 痕迹），本轮未深比对逐列。
8. **登录链未实测**：AuthLogin 走 saas IdP 出站（LAB_SAAS_BASE_URL），本轮 IdP 未起；鉴权面读数=直签 token 过守卫（本地 HS256 验签实锤）。禁写「登录接口实测通过」。
9. **慢查询读数归因**：两条 SLOW SQL 首查冷连接所致（第一条建连+查询 481ms，第二条 251ms），非稳态性能数据——正文「ORM vs 原生 SQL 对照实测」的耗时数字须另跑稳态（非本臂范围，禁引用本臂冷启动数字当稳态）。

## 产出清单

- `verify-a/results.json`（8 样本 + 10 findings）
- `verify-a/raw/`（16 件：8 样本请求/响应原文逐字 + server-log.txt）
- `verify-a/receipt.md`（本件）
- `verify-a/binding-files-sha256.txt`（绑定面三件 sha256）
- `lab-baseline/`（v0.2.6-20261210 只读快照）
- 过程件：`_work/dbsetup.mjs`、`_work/mint_token.mjs`、`_work/crud_run.mjs`、`_work/server-run/`（exe/token/log，不入库）
