# ch014 实测 A 臂回执 — 密码登录：双仓快照 · bcrypt 底查 · plain:/bcrypt 对照 · 隔离库起服实录

- 日期：2026-12-16
- saas 快照源：`saas-identity-platform-go @ v0.2.6-20261215`（源 commit `acd71a740df7769f710baa144d102078efb3d4be`；`git archive | tar -x` fresh 导出，零触碰工作树；卡面允许复制 ch013 快照，选 fresh 导出同 ch013 判例，未共用目录）
- lab 快照源：`lab-management-system-go @ v0.2.6-20261210`（源 commit `b6b2d7f2c87e3010b62b1f68f6d92703382e4b76`；仓工作树 v0.2.7 越态**禁读**，全程走快照；按卡面落 `ch014/lab-baseline/`，与 ch013 落 `_work` scratch 不同）
- 仓工作树实态：saas HEAD=`25e13b4`（tag+3 commit 越态），全程未读未检未改
- 快照完整性：文件数与 git tree 双对上（saas 152/152、lab 162/162）
- 结果：源码底查+fn 绑定面+隔离库+cost 曲线+起服实录全 PASS；**一处 exec 口径偏差登记**（lab 代理形态，见下）+差异读数如实登记

## 库五件套

- 库名：`x029_ch014_verify`（本机 PG `127.0.0.1:54321`，postgres/postgres；node pg 驱动建库，本机无 psql.exe，ch010/ch012/ch013 同口径）
- 表数：public 9 张（seed 验证口径 9 表 145 行，与 ch010/ch012/ch013 同数）
- 种子：145 行（tenant 3 / oauth_client 4 / sys_user 5 / sys_role 4 / tenant_member 6 / tenant_member_role 6 / tenant_application 3 / sys_menu 42 / sys_role_menu 72）
- 迁移：shared 仓（saas-identity-platform-shared）`scripts/migrate-db.mjs`（PG_* env），drizzle 3 迁移 apply 成功
- 种子脚本：shared 仓 `scripts/seed-db.mjs --reset`（DATABASE_URL env；密码列=脚本内灌 `plain:dev123456` 家族 dev 约定，seed-db.mjs:205）
- shared 仓 HEAD=`6b5b6a4`（**非冻结态**；ch013 时为 47ad8c1，HEAD 已前移，如实登记）
- 本轮库内变更：bob password 灌 bench 产物 bcrypt cost10 hash（`$2a$10$umSgmc19...KW9O`）供 bcrypt 分支实录；carol 留锁态（failed_attempts=5+locked_until）作锁定实证

## 起服链（实测）

1. env 全集（同 ch013 值）：`SERVER_PORT=5116` + `DATABASE_URL=...x029_ch014_verify` + JWT 四键 + `SAAS_CORS_ALLOWED_ORIGINS`
2. 快照目录 `go build -o server.exe ./cmd/server`（GOFLAGS=-mod=mod GOPROXY=off 离线）→ `./server.exe` → `listening addr=:5116`
3. `GET /health` → 200 `{"ok":true,"mode":"go"}`
4. 收尾：起服进程本臂结束即停（防端口残留）；隔离库保留（批末清理挂账编排层）

## bcrypt 源码底查结论（唯一实码位=saas internal/impl/auth/password.go）

- **校验全口径**（password.go:7-12，rails SysUser#password_matches? 同语义）：`if hash == "plain:"+raw → true`（plain: 前缀直等）→ 兜底 `bcrypt.CompareHashAndPassword(hash, raw) == nil`；非法 hash→false 不 panic
- **调用点**：login_service.go:74 `auth.PasswordMatches(user.Password, s.Password)`（verifyCredentials 内）
- **生成点：零**——saas 全仓非测试代码无 GenerateFromPassword，无注册/建户面；密码唯一来源=shared 种子灌 plain:dev123456；password_test.go 用 bcrypt.DefaultCost(=10) 隐含生成
- **cost 因子读数**：两仓均无代码级 cost 选参点；校验侧 cost 由存量 hash 字符串自带（`$2a$10$`=cost 10）；DefaultCost=10 是库常量非仓内显式
- **x/crypto**：saas go.mod:35 `v0.58.0 // indirect`（version-lock 口径实锚对上）；**lab go.mod 无 x/crypto**（仅 x/mod/net/sync/sys/text/tools）——禁冒述 lab 已引入

## fn 绑定面核验（exec source_paths 逐字核在位）

| fn_id | 仓 | source_paths | 结论 |
|---|---|---|---|
| M01.F04.I01 密码登录 | saas | auth_impl.go / login_service.go | 在位，fn-id 注释对上（auth_impl.go:17；login_service.go:24） |
| M01.F05.I06 原生登录 | lab | auth_impl.go / auth_service.go | 在位，fn-id 注释对上（auth_impl.go:53；auth_service.go:73） |

绑定面文件无出入，不触发停笔条款。**但 exec fn 备注「lab plain:/bcrypt 兜底双样本」与实况有出入 → 口径偏差登记候 planner 勘误**（非停笔级：ch013「实码在别处」同型判例）：

- 实况=lab 原生登录是**代理侧**：auth_service.go:76 Login → :81 `s.saas.UserLogin` → saas/idp_client.go:96 HTTPClient.UserLogin POST `<saas>/api/v1/auth/login`；plain:/bcrypt 校验实码只在 saas password.go **单点**
- 双仓对照的正确写作口径：**saas 实现 plain:/bcrypt 校验，lab 代理消费+错误映射**（ErrInvalidGrant/ErrUnauthorizedClient→401；ErrUpstreamUnavailable→503；空账密→400）
- 禁写成「lab 仓自带 plain:/bcrypt 校验代码」；禁反写

## 失败锁定实录读数（D3 口径素材，raw/05+raw/07）

- **行为本体在登录链内是存量已上线**（合并进 M01.F04.I01，非废弃）：错密 1-5 次→401；第 6 次请求起→**423 Locked 空体**；锁窗口内**正确密码也 423**（login_service.go:25 注释逐字实测对上）；成功登录清零（failed_attempts=0+locked_until=nil）
- 常量：LockoutThreshold=5 / LockoutMinutes=15（login_service.go:20-21）；库态实证：carol failed_attempts=5+locked_until 已置
- 无独立锁定端点（M01.F04.I02 已废弃口径与实况一致）；**无解锁端点**（全仓 Unlock 零命中；locked_until 仅登录链写+member_views.go:103-104 只读透出）
- 与 ch013 差异：锁定 423 是**独立状态码透出 HTTP 层**（401 有 body、423 空体）——不是「细分错误不进 HTTP 层」的统一 401 形态
- 未知用户对照：401 INVALID_CREDENTIALS 与错密**完全同 body**（HTTP 层不泄露存在性）；但服务日志层留 GORM `record not found`（server.log 实录）——日志层痕迹如实登记
- 代码读数：verifyCredentials 不检查 status 列（carol status=invited 未实测登录，不作行为断言）

## bcrypt 因子-耗时实测曲线（exec 独有素材，raw/00）

- 环境：x/crypto v0.58.0（模块缓存离线 GOPROXY=off）/ go1.27.3 windows/amd64 / pw=dev123456；verify 中位 5 次、gen 中位 3 次
- cost 8→14：verify 中位 ms = **12.6 / 25.7 / 50.7 / 102.7 / 204.3 / 406.6 / 807.7**；gen 中位 12.2→796.0；hash_len 恒 60
- 翻倍规律成立：cost 每 +1 耗时约 ×2（8→14 全程 ×64）
- HTTP 层透出实测：plain: 分支登录 6.6-8.2ms vs bcrypt cost10 登录 55.5-56.9ms（5 reps，raw/08+09）——bench 51ms 校验成本在真实请求中可见（+~48ms）

## plain: 回退实测对照（如实口径要求项）

- 存量样本=alice（种子灌 `plain:dev123456`）：正确密码→200（直等分支 live，零 bcrypt 开销，~7ms）；错误密码→401
- bcrypt 分支=bob（本轮灌真 cost10 hash）：正确密码→200（CompareHashAndPassword 分支 live）；错误密码路径同 401
- 源码分支预期与实测**一致**（双分支 200 面+错误面全对上）；分支细节（直等 vs 兜底）HTTP 层不可区分，仅源码可证——耗时差（~7ms vs ~56ms）是唯一外显信号

## 差异读数（如实登记，正文引用须避坑）

1. **lab 代理形态**（见上，候 planner 勘误的最高优先项）。
2. **saas 零 bcrypt 生成点**：正文若写「注册时用 bcrypt 生成」即为冒述；本 tag 密码唯一来源=dev 种子 plain: 约定，cost 选参只能以「hash 自带+DefaultCost 背景」讲。
3. **锁定在链内是存量行为**，正文按实况写（5 次/15min/423 空体/锁窗正确密码也 423/无解锁端点）；D3「不得表述为存量已上线」指的是独立端点（M01.F04.I02），行为本体在密码登录链内、本轮 423 实测在案。
4. **锁定 423 独立透出**：与 ch013「细分错误语义不进 HTTP 层」判例相反，锁定状态码独立——两章口径并存勿混。
5. **lab 无 x/crypto**：version-lock 口径实锚；「lab 已引入 bcrypt」为冒述。
6. 未知用户服务日志层留 record not found（HTTP 层不泄露）——「不泄露存在性」表述限于 HTTP 层。
7. shared 仓 HEAD=6b5b6a4 非冻结态（ch013 后已前移），如实登记。
8. token 响应九键形状与 ch013 逐字同形（accessToken/availableTenants/clientId/currentTenantId/expiresIn=3600/refreshToken rt_/tokenType=Bearer/user{email,id,username}/userId）——登录响应面两章一致。

## 产出物

- `saas-baseline/`（v0.2.6-20261215 只读快照，源 commit acd71a74）+ `lab-baseline/`（v0.2.6-20261210 只读快照，源 commit b6b2d7f2，按卡面入库）
- `verify-a/bcrypt-curve/`（独立 go 模块，x/crypto v0.58.0 离线可复跑）
- `verify-a/results.json`（三值读数+全探针读数）
- `verify-a/raw/*`（00-11 探针与曲线逐字 + server.log；关键行提取全部 python 从 raw 源件逐字提取，禁手抄口径）
- `verify-a/receipt.md`（本件）
- 隔离库 `x029_ch014_verify` 保留（批末清理挂账编排层，同 ch010/ch013 口径）

> 勘误（2026-12-16 编排层）：本文件如出现「ErrUpstreamUnavailable→503」类表述，以实码唯一事实源 internal/impl/errors/errors.go:72-73 为准：登录链 saas 不可达=**502 SAAS_UNAVAILABLE**（StatusBadGateway）；503 MENUS_UNAVAILABLE 系动态菜单链另一错误，与登录代理链无关。
