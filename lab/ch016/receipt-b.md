# ch016 实测回执 B 臂：租户隔离双租户对照实录（隔离查询 live 验证）

- 日期：2026-12-16
- 执行：coder 实测臂 B（隔离库灌种子 + 快照起服 + 三域双租户对照探针 + 反面探针，HTTP 实录 raw 逐字）
- 快照根：`D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch016\`
- 源 tag：saas-identity-platform-go@v0.2.6-20261215（源 commit `acd71a740df7769f710baa144d102078efb3d4be`）
- 本回执唯一事实源（live 面）；静态走读面见 receipt-a.md（唯一事实源），两臂互补不互代
- 案例仓工作树零触达（只 `git rev-parse` / `git ls-tree` / `git archive` 只读对象）；共享 PG（100.79.128.25）零触达
- **隔离结论（按实录证据行裁决）：隔离成立，未发现跨租户越权可见，零 major。**

## 0. 快照重建与对拍

1. A 臂快照 `ch016/saas-baseline/` 已在盘（A 臂先行落盘）；本臂按卡面**独立重建** `ch016/saas-baseline-b/`（防撞 A 臂目录，未读写 A 臂快照任何文件）：
   `git -c core.autocrlf=false archive v0.2.6-20261215 | tar -x` fresh 导出（lessons/coder.md 第 9 条口径）。
2. 全树 blob 对拍（`git ls-tree -r` 第 3 列 vs `git hash-object` 逐文件）：**152/152 TREE-MATCH**（diff 零差异）。
3. go.mod sha256 = `9074a1e6330a59a7…` 与 A 臂快照实件、ch015 回执记录值三方逐字一致（同 tag 复抽稳定性旁证）。

## 1. 隔离库与种子（ch014 形态复用）

- 库名：`x029_ch016_verify`（本机 PG `127.0.0.1:54321`，postgres/postgres；node pg 驱动 CREATE DATABASE，本机无 psql.exe，ch010/ch012/ch013/ch014 同口径）——**本轮新建**，pre-verified 该库此前不存在。
- 迁移：shared 仓 `scripts/migrate-db.mjs`（PG_* env）drizzle 迁移 apply 成功。
- 种子：shared 仓 `scripts/seed-db.mjs --reset`（DATABASE_URL env；密码列=脚本内灌 `plain:dev123456` 家族 dev 约定）——**9 表 145 行与 ch014 种子形态完全同数**：tenant 3 / oauth_client 4 / sys_user 5 / sys_role 4 / tenant_member 6 / tenant_member_role 6 / tenant_application 3 / sys_menu 42 / sys_role_menu 72。
- shared 仓 HEAD=`47ad8c1`（与 ch014 回执登记同值，非冻结态口径沿用）。
- **双租户样本与卡面命名映射（如实登记）**：卡面写「tenant-002（beta）」，fixture 真值第二租户 tenant_key=**globex**（Globex Industries，…0002）——本臂按种子形态真值执行，卡面 beta 名映射 globex，正文写作以 globex 为准。双租户样本实况：
  - **alice 是双租户成员**（acme membership c…0001 admin + globex membership c…0006 member）——卡面「bob 双租户」与 fixture 真值有出入，实况以 fixture 为准（ch014 raw/02 登录实录同证 alice availableTenants=2）；bob 仅 acme（c…0002 member）。
  - dave 仅 globex（c…0004 admin）；carol acme invited；eve initech suspended。

## 2. 起服链（实测）

1. 快照目录构建：`GOFLAGS=-mod=readonly GOPROXY=off go build -o ../server-b.exe ./cmd/server`——**-mod=readonly（lessons/coder.md 第 8 条：快照目录禁 -mod=mod）**；构建后快照 go.mod 零漂移（git diff 空）。
2. env 全集（同 ch014 值）：`SERVER_PORT=5117` + `DATABASE_URL=…x029_ch016_verify` + JWT 四键 + `SAAS_CORS_ALLOWED_ORIGINS`。
3. `./server-b.exe` → `listening addr=:5117`（server.log 在 raw/）；`GET /health` → 200 `{"ok":true,"mode":"go"}`。
4. 收尾：探针完毕后服务进程即停（PID 20472 已 taskkill，端口 5117 已确认释放）；隔离库保留（批末清理挂账编排层，同 ch010/ch013/ch014 口径）。

## 3. 探针矩阵与逐对行集对照（17 发实录，raw/01-17 逐字）

raw 文件名自序（01 起）：01-health / 02-login-alice / 03-08 三域双 scope+反面 / 09-switch / 10-13 globex scope 三域+反面 / 14-login-bob / 15-17 反面 / 18-isolation-db-state.json（DB 侧）。

### 3.1 正向对照（同端点、双租户 scope，逐对行集）

| 域(fn) | acme scope 发数 | globex scope 发数 | 行集对照结论 |
|---|---|---|---|
| 成员列表 M00.F02.I01 | raw/03 →200 total=3：alice(a…0001 admin)+bob+carol，全行 tenantId=…0001 | raw/10 →200 total=2：alice(a…0002 member)+dave，全行 tenantId=…0002 | **行集不相交**（bob/carol 不出现在 globex 面、dave 不出现在 acme 面）；alice 双侧可见但成员行不同（roleId a…0001 vs a…0002、member 行各属各租户）——**按成员行隔离，非按用户隐藏** |
| 角色列表 M00.F03.I01 | raw/05 →200 total=2：admin(a…0001)+member(a…0002) | raw/12 →200 total=1：admin(a…0003)，tenantId=…0002 | 行集按租户隔离（acme 的 member 角色不出现在 globex 面） |
| 租户应用 M00.F05.I01 | raw/07 →200 total=1：id d…0001 | raw/13 →200 total=1：id d…0002 | 同 clientId(lab-management) 不同租户行 id 不同——行级隔离成立 |

### 3.2 反面探针（7 发：跨租户直取 5 + 非成员切换 1 + 无令牌 1，全按真实 API 契约：端点仅 {tenantId} 路径参数，无显式租户 query 参数可绕）

| 探针 | 发数 | 实测 | 证据行 |
|---|---|---|---|
| acme token 直取 globex members | raw/04 | **403** `{"code":"FORBIDDEN","message":"forbidden"}`，零数据体 | tenant_guard.go:60 RequirePathTenant |
| acme token 直取 globex roles | raw/06 | **403** 同 body | 同上 |
| acme token 直取 globex applications | raw/08 | **403** 同 body | 同上 |
| globex token 反方向直取 acme members | raw/11 | **403**（双向都拦） | 同上 |
| bob acme token 直取 globex members | raw/16 | **403**（第二用户面同拦） | 同上 |
| bob（非 globex 成员）切换 globex | raw/15 | **404** `{"code":"NOT_FOUND","message":"membership not found"}` | me_service.go:189 |
| 无 Authorization 头直取 | raw/17 | **401** + `WWW-Authenticate: Bearer realm="api"` | tenant_guard.go:47-50 |

- 403 与 404 语义分层（实录确认）：跨租户直取=403（路径租户≠令牌租户，**不回数据也不回存在性**）；非成员切换=404（membership 不存在）。403 body 无 tenantId 回显。

### 3.3 令牌面（JWT claim 逐字核验，jwt-claims.json 程序化提取）

- alice acme token：`sub=b…0001, tenant_id=…0001`；switch 换签后（raw/09，POST /api/v1/me/tenants/{globex}/switch →200）：`sub` 不变、`tenant_id=…0002`，响应体含 `"tenantId":"…0002"`。
- bob acme token：`sub=b…0002, tenant_id=…0001`，availableTenants 仅 1 条（acme）；alice 登录 availableTenants=2 条（acme+globex）——**租户可见面=membership 表投影，非全租户枚举**（raw/02/14 实录）。
- 隔离机制两件套（与 A 臂静态走读互证）：**守卫层 RequirePathTenant 路径租户≠claim 租户→403；查询层 `Where("tenant_id = ?")` 行级过滤**——两层缺一不可，live 探针证实两层都在生效（反面探针 403 说明守卫层拦；行集逐租户不同说明查询层滤）。

### 3.4 DB 侧旁证（raw/18-isolation-db-state.json，pg 查询原样落盘）

tenant_member 按 tenant_id 分组：…0001→3 行（alice,bob,carol）/ …0002→2 行（alice,dave）/ …0003→1 行（eve）——与 HTTP 行集逐一相符；sys_role / tenant_application 分组同相符。

## 4. 差异读数与写作口径（如实登记）

1. **卡面「tenant-002（beta）」实为 fixture globex**；卡面「bob 双租户」实为 **alice 双租户**（bob 仅 acme）——正文按 fixture 真值写，勿沿用卡面人名-租户配对。
2. API 契约**无显式租户参数面**（三域列表 query 仅 page/pageSize；租户寻址唯一入口=路径 {tenantId}+守卫）——「API 允许显式租户参数则测越权面」的前提不成立，按真实契约以路径直取为反面探针形态（已 5 发全覆盖三域+双 token 方向）。
3. 403/404/401 三层语义实录在案：跨租户读=403（不泄存在性）、非成员切换=404、无令牌=401+WWW-Authenticate——正文引错误语义按此分层。
4. alice 在两租户可见同一身份但角色不同（acme admin / globex member）——「同一用户跨租户角色独立」是成员行级隔离的天然推论，可作写作素材（raw/03 vs raw/10 逐字可引）。
5. A 臂已证角色详情是「取回后比对同 404」第二隔离形态（未 live 探针，本臂矩阵只覆盖 I01 列表面，与卡面一致）；两形态结论引用时锚 A 臂 receipt-a.md §2.2。
6. 本臂快照目录构建用 -mod=readonly，快照 go.mod 零漂移（ch014 的 -mod=mod 漂移坑未复现）；server-b.exe 是构建产物，落 lab/ch016/ 根（重媒体不入库口径同 ch014 server.exe）。

## 5. 纪律自检

- 案例仓两工作树零读零改（saas-identity-platform-go / lab-management-system-go 只 git 只读对象）。
- 共享 PG 零触达；隔离库只在本机 127.0.0.1:54321。
- raw 实录逐字保真（python http.client 字节读回；请求回显=脚本实发字节）；台账只登记读数与探针矩阵，实录行零手抄进台账。
- 劣化零次（写盘全部 Write 工具+读回验证通过）。

## 6. 产出物与挂账

- `saas-baseline-b/`（v0.2.6-20261215 只读快照，152 件，全树 blob 对拍 TREE-MATCH）+ `server-b.exe`（快照构建产物，-mod=readonly）
- `verify-b/probes.py`（探针脚本，确定性可复跑）+ `verify-b/raw/01-17`（HTTP 实录逐字）+ `raw/18-isolation-db-state.json`（DB 旁证）+ `verify-b/results.json` + `jwt-claims.json`
- `verify-b/receipt-b.md`（本件）
- **挂账（编排层）**：隔离库 `x029_ch016_verify` 批末清理；端口 5117 已本臂收口（无残留）。
