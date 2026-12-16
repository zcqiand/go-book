# ch013 实测 A 臂回执 — 手写 JWT：快照底查 · 隔离库 · 起服令牌对实录

- 日期：2026-12-16
- 快照源：`saas-identity-platform-go @ v0.2.6-20261215`（源 commit `acd71a740df7769f710baa144d102078efb3d4be`；`git archive | tar -x` fresh 导出，零触碰工作树）
- lab 快照源（g-077 底料）：`lab-management-system-go @ v0.2.6-20261210`（源 commit `b6b2d7f2c87e3010b62b1f68f6d92703382e4b76`；仓工作树 v0.2.7 越态**禁读**，全程走快照；落 `ch013/_work/lab-baseline/` scratch 不入库）
- 仓工作树实态：saas HEAD=`25e13b4`（tag+3 commit 越态），全程未读未检未改
- 快照落位：`output/xr-know-029/code/go-book/lab/ch013/saas-baseline/`（fresh 导出未复用 ch012 快照：导出成本低，避免完整性判定负担；正式快照零改动）
- 结果：源码底查+fn 绑定面+隔离库+令牌对实录全 PASS；差异读数如实登记（见下）

## 库五件套

- 库名：`x029_ch013_verify`（本机 PG `127.0.0.1:54321`，postgres/postgres；node pg 驱动建库，本机无 psql.exe，ch010/ch012 同口径）
- 表数：public 13 张 = 12 业务表 + `__drizzle_migrations`
- 种子：145 行（tenant 3 / oauth_client 4 / sys_user 5 / sys_role 4 / tenant_member 6 / tenant_member_role 6 / tenant_application 3 / sys_menu 42 / sys_role_menu 72——与 ch010/ch012 同数）
- 迁移：shared 仓 `scripts/migrate-db.mjs`（PG_* env），3 迁移 apply 成功
- 种子脚本：shared 仓 `scripts/seed-db.mjs`（DATABASE_URL env；TRUNCATE 全量重灌）
- shared 仓 HEAD=`47ad8c1`（非冻结态，与 ch012 同 HEAD，如实登记）

## 起服链（实测）

1. env 全集（.env.test 键面镜像）：`SERVER_PORT=5115` + `DATABASE_URL=...x029_ch013_verify` + JWT 四键（JWT_SIGNING_KEY=dev-key-32-bytes-minimum-length! / JWT_ISSUER=saas-identity-platform / JWT_AUDIENCE=saas-identity-platform-clients / JWT_TTL_SECONDS=3600）+ `SAAS_CORS_ALLOWED_ORIGINS`
2. 快照目录 `go run ./cmd/server` → `listening addr=:5115`
3. `GET /health` → 200 `{"ok":true,"mode":"go"}`
4. 收尾：起服进程本臂结束即停（防端口残留，ch012 :5113/:5114 挂账判例）；隔离库保留（批末清理挂账编排层）

## 手写 JWT 源码底查结论（唯一实码位=internal/impl/auth/jwt.go）

- 全仓唯一 `hmac.New` 命中=jwt.go；依赖面 crypto/hmac+crypto/sha256+encoding/base64(RawURLEncoding)+encoding/json，零三方 JWT 库（家族「禁三方 JWT 库」约定实码对上）
- **签发** Encode（jwt.go:53-79）：payload 注入 iat/exp/iss/aud 四 claim；header 固定 `{alg:HS256,typ:JWT}`（json.Marshal map 键序=alg,typ）；签名输入=`b64url(header).b64url(payload)`；hs256=hmac.New(sha256.New,key) 输出 b64url 无填充（32B→43 字符）
- **校验** Verify（81-127）十错误分支：段数非3 / header 解码 / header 解析 / alg 非 HS256（alg 混淆拒）/ **签名校验失败（hmac.Equal 恒时比较，且先于 payload 解码）** / payload 解码 / payload 解析 / 已过期（`now >= exp` 含边界）/ iss 不符 / aud 不符
- **登录签发链**（M01.F04.I01）：auth_impl.go:17 SessionsLogin → login_service.go:34 Call → loginPayload:157 `auth.Encode({"sub":user.Id,"tenant_id":tenantID})`=access JWT 唯一登录生成点；persistTokenPair(121-154)=refresh 落库点：`"rt_"+uuid` 30 天，**AccessToken 列="n/a"（JWT 不入库=无状态校验实锤，与 ch012 B 臂 claim 校验零 DB 读数互证）**
- **token 端点签发链**（M04.F03.I02）：oauth/token.go rotateRefresh(111-154)：旧 rt 行 revoked=true + issue 新对**同事务**（注释 5.123② 轮换原子性：签发失败回滚、旧行还原）；issue(158-216) 同款 Encode({sub,tenant_id})+新 rt 30 天+scope 逗号转空格
- **双 grant 分支定位**：token.go:58-65 switch grantType——authorization_code→exchangeCode（code 一次性原子消费 5.123①）/ refresh_token→rotateRefresh / default→UNSUPPORTED_GRANT_TYPE
- saas jwtEnv 只查 key 非空（**无 ≥32B 约束**）；lab token_service 有 MinSigningKeyLength=32——两仓差异登记

## fn 绑定面核验（exec source_paths 逐字核在位）

| fn_id | source_paths | 结论 |
|---|---|---|
| M01.F04.I01 密码登录 | auth_impl.go / login_service.go | 在位，fn-id 注释对上（auth_impl.go:17；login_service.go:24） |
| M04.F03.I02 OIDC token 端点（双 grant） | oauth_impl.go / oauth/token.go | 在位，fn-id 注释对上（oauth_impl.go:49；token.go:3） |

无出入，不触发停笔条款。

## 令牌对实录读数（raw/ 逐字）

- **登录**：`POST /api/v1/auth/login` → 200；access=HS256 JWT（claims 六键 aud/iss/sub/tenant_id/iat/exp，exp-iat=3600，签名段 43 字符）+refresh=`rt_2207c438-...`（opaque 非 JWT 形态实录）
- **换发**：`POST /api/v1/oauth/token` `{grantType:refresh_token,clientId,refreshToken}` → 200 新 access（claim 六键同形同值仅 iat/exp 前移 256s+签名段不同）+新 rt（轮换）+tenantId 继承+scope 空
- **旧 rt 复用** → 400 `{"code":"INVALID_GRANT","message":"revoked refresh_token"}`（rotate-once 实证，与 token.go:123-125 分支逐字对上）
- **过期 token**（同钥重签 iat=now-7200/exp=now-3600，键序与 Encode 同形）→ 401 `INVALID_CREDENTIALS` + `Www-Authenticate: Bearer realm="api"`
- **篡改 token**（payload b64 等长单字节翻转：位 11，268→268 字符，签名段原样）→ 401 同上
- **JWT 无关对照**：`GET /health` 无 token → 200 `{"ok":true,"mode":"go"}`（public 面）
- 实测响应与源码分支预期**一致**：细分错误语义（已过期/签名失败）不透出 HTTP 层，上层统一转 401 INVALID_CREDENTIALS（auth 注释「上层统一转 401」实锤）

## g-077 lab 无 aud 家族差异（两仓快照实件逐字对照，raw/11+raw/12）

| 维度 | saas v0.2.6-20261215 | lab v0.2.6-20261210 |
|---|---|---|
| access claims | sub, tenant_id, iat, exp, iss, **aud** | sub, tenant_id?, **typ=access**, iss, iat, exp（**无 aud**） |
| refresh 形态 | opaque `rt_<uuid>` 落库行（非 JWT） | **自签 JWT**：sub, **saas_refresh_token**, typ=refresh, iss, iat, exp（可嵌 tenant_id，rotate-once 载体） |
| env 面 | 四件含 JWT_AUDIENCE | 三件无 JWT_AUDIENCE，另需 JWT_REFRESH_TTL_SECONDS |
| 校验面 | exp/iss/aud 全验 | exp/iss 全验**不读 aud**；多 `ignoreExpiration ...bool` 可变参（refresh 头链消费过期 access tenant_id 用，saas 无此能力）；VerifyTyp 加 typ 校验 |
| 钥长约束 | 仅非空 | ≥32B 硬约束（MinSigningKeyLength） |
| 差异定性 | — | lab jwt.go 包注释逐字：「lab 家族有意差异（REQ-2026-004，镜像 rails token_service L6-8）：lab 契约 token **不带 audience claim**，验签也不读 aud——与 saas 家族 verifier 分叉」 |

## 差异读数（如实登记，正文引用须避坑）

1. **细分错误语义不进 HTTP 层**：实测过期/篡改响应均为统一 401 INVALID_CREDENTIALS+WWW-Authenticate——正文写错误分支必须按源码错误值（「token 已过期」/「签名校验失败」）讲代码内语义，禁写成「响应不同」；响应面差异只有状态码 401。
2. **token 端点真路径=`/api/v1/oauth/token`**（首探 `/oauth/token` 404 实录在 `_work/`）；exec 散文与清单引用须带 /api/v1 前缀。
3. **本轮 server.log 仅 listening 一行、零 GORM SLOW SQL**——ch012 冷启动慢查询读数不可迁移到本章；正文若需耗时素材按 ch012/ch011 禁引口径。
4. **refresh 双形态是两仓真差异**（saas opaque rt_uuid vs lab 自签 JWT）：g-077 正文严禁把 lab refresh 形态反写成 saas 实现。
5. **saas 无 ≥32B 钥长约束**（lab 有）——「32 字节最小长度」若入稿须标 lab 侧约束，禁写成两仓同款。
6. **过期边界语义=`now >= exp`**（jwt.go:117，含等号即到点即过期）——教学措辞可精确引用。
7. 换发响应 `expiresIn=3600` 与登录一致；换发前后 claim 六键同形同值（仅 iat/exp）——「换发=同身份重签」口径在案。
8. shared 仓 HEAD=47ad8c1 非冻结态（迁移/种子脚本来源），如实登记。
9. 篡改探针签名段先于 payload 解码被拒——但 HTTP 层无法区分「签名失败 vs payload 损坏」（同 401），校验序细节只有源码可证。

## 产出物

- `saas-baseline/`（v0.2.6-20261215 只读快照，源 commit acd71a74）
- `verify-a/results.json`（三值读数+全量探针读数）
- `verify-a/raw/*`（01-12 探针与底料逐字 + server.log；实录行全部 python 从 raw 源件逐字提取，禁手抄口径）
- `verify-a/receipt.md`（本件）
- g-077 底料 scratch：`ch013/_work/lab-baseline/`（不入库）+提取脚本 6 件（不入库）
- 隔离库 `x029_ch013_verify` 保留（批末清理挂账编排层，同 ch010/ch012 口径）
