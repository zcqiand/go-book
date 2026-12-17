# ch013 实测 B 臂回执 — 手写实现 vs golang-jwt/v5 行为对照表实测

- 日期：2026-12-16
- 任务卡：`chapters/_work/_ch013_measure_card_B.md`（对照组数 ≥9 要求，实际 9 组 15 探针）
- 手写实现源：`saas-baseline/internal/impl/auth/jwt.go`（快照 saas-identity-platform-go @ v0.2.6-20261215，源 commit acd71a74）**逐字节复制**进本工程 `auth/jwt.go`（`cmp` 零差异核验，package auth 原样，禁改源条款遵守；快照本体零触碰）
- 三方库：`github.com/golang-jwt/jwt/v5` **v5.4.0**（`go get @latest` 实取，版本记于此；只进本验证工程，未入快照/未入 saas-go、lab-go 两案例仓，案例仓工作树零触碰）
- 运行：`go test -count=1 ./...` PASS（verifyb ok 0.081s；-count=1 遵 ch010 判例）
- 隔离库：**本臂零 DB 触达**（x029_ch013_verify 未连接未触碰，对照实测纯内存/纯字符串面）
- 工程文件面：`go.mod`（module verifyb, go 1.26.0，require golang-jwt/jwt/v5 v5.4.0）/ `auth/jwt.go`（快照复制件）/ `compare_test.go`（对照矩阵）/ `results.json`（机器可读结果）/ `raw/01-09`（九组实测输出逐字）/ 本回执

## 行为对照表（正文档底料；每组输入/手写行为/库行为/差异定性，实测读数逐字）

### 01 互验面（双向）

| 项 | 读数 |
|---|---|
| 手写 Encode → 库 Parse | 库以 `WithValidMethods([HS256])+WithIssuer+WithAudience+WithExpirationRequired` 完整解析校验通过（err=nil，六 claim 逐字一致） |
| 库 Sign → 手写 Verify | 通过（err=nil，六 claim 逐字一致） |
| **重磅读数** | 两侧对**同 claim 集**产出**逐字节相同 token**（raw/01 探针 a 与 b 的 token 串完全相同）——手写与库的 header/claim 序列化（map 键排序）/HMAC-SHA256/b64url 无填充形态完全一致 |

差异定性：互验本质=token 形态层零差异；全部真实差异在校验语义层（02-06）。正文可放心写「同钥同 claim 下两侧 token 逐字节相同」——这是实测读数非推断。

### 02 过期分支

| 侧 | 实测错误 |
|---|---|
| 手写 Verify | `token 已过期`（`now >= exp` 含边界，jwt.go:117） |
| 库 Parse | `token has invalid claims: token is expired by 1h0m0s`（errors.Is(ErrTokenExpired)=true） |

差异定性：语义等价、形态与信息量不同——手写带语义中文短句；库是哨兵组合错误且**带过期时长读数**（by 1h0m0s）。

### 03 篡改分支（payload 等长单字节翻转 e→f）

| 侧 | 实测错误 |
|---|---|
| 手写 Verify | `签名校验失败`（签名校验先于 payload 解码，jwt.go:106 在 unmarshal 之前） |
| 库 Parse | `token is malformed: could not JSON decode claim: invalid character '\x7f' looking for beginning of value`（errors.Is(ErrTokenSignatureInvalid)=**false** 实测） |

差异定性：**校验序差异直接可见**——本例翻转恰把 JSON 首字节打成 0x7f，库 claims 先行先撞 JSON 错、报 malformed 而非签名错；手写保证任何篡改统一落在签名错（攻击面错误信息更收敛）。库并非不查签名，是检查顺序不同。

### 04 aud 校验（g-077 对照面）

| 输入 | 手写 | 库 |
|---|---|---|
| aud=other-app | `aud "other-app" 不符`（回显 token 内值） | `token has invalid claims: token has invalid audience`（errors.Is=true，不回显值） |
| 无 aud | `aud "" 不符`（回显空值） | `token has invalid claims: token is missing required claim: aud claim is required`（errors.Is(ErrTokenInvalidAudience)=**false**——缺 aud 落 ErrTokenRequiredClaimMissing） |

差异定性：两侧都拒；库的 aud 校验是**可选配置**（不配 WithAudience 即放行），手写是硬编码分支必验——g-077 面：saas 快照必验 aud，lab 家族 verifier 不读 aud（A 臂已登记），本章正文同口径。

### 05 算法面（none / RS256 混淆）

| 输入 | 手写 | 库 |
|---|---|---|
| alg=none 空签名 | `alg "none" 非法（仅接受 HS256）` | default 解析器：`token signature is invalid: token is unverifiable: 'none' signature type is not allowed`；限 HS256 解析器：`signing method none is invalid` |
| alg=RS256（签名段保持 HMAC 值） | `alg "RS256" 非法（仅接受 HS256）` | 限 HS256：`signing method RS256 is invalid`；default：`token signature is invalid: key is of invalid type: RSA verify expects *rsa.PublicKey` |

差异定性：两侧安全基线一致（none 与算法混淆全拒）；结构差异=手写在 header 即截断（单分支），库有两条防线（算法白名单+key 类型匹配）。

### 06 错误暴露面（安全对照）

| 输入 | 手写 | 库 |
|---|---|---|
| iss=`attacker-<script>alert(1)</script>` | `iss "attacker-<script>alert(1)</script>" 不符`——**攻击者可控值逐字回显进错误串** | `token has invalid claims: token has invalid issuer`——泛化哨兵，零值回显 |
| 签名合法+payload 非法 b64(###) | `payload 解码失败: illegal base64 data at input byte 0` | `token is malformed: could not base64 decode claim: illegal base64 data at input byte 0` |

差异定性：**手写 fmt.Errorf("iss %q 不符")把 token 内攻击者可控 claim 值原样回显进错误信息**（日志注入/日志泄露面）——已入 results.json unexpected；库统一泛化错误。定位信息面：非法 b64 两侧同文案（手写多「payload 解码失败:」前缀），不回显 payload 内容。

### 07 钥长（短钥 <32B）

- 14 字节钥 `short-key-16b!`：手写 Encode/Verify 闭环通过（jwtEnv 仅查非空）；库签发+解析通过（HMAC 对钥长无约束）。
- 差异定性：**两侧都接受 <32B 短钥**——≥32B 硬约束（MinSigningKeyLength）只存在于 lab 家族实码（g-077 已登记），既非 saas 快照约束也非库约束；「32 字节最小长度」若入稿必须标 lab 侧约束（A 臂差异读数 5 同口径）。

### 08 claim 自由度（自定义 claim 保留面）

- 手写 map 直通：`{role:admin, login_count:3}` 全保留（数值落 float64）。
- 库 MapClaims：同 token 全保留（数值同落 float64）。
- 库 RegisteredClaims 结构化：同 token 解析进结构 → **role/login_count 被丢弃**（claims={"sub","exp","iat"}）。
- 差异定性：类型安全换自由度——库结构化面丢弃未声明字段，手写 map 直通无丢失面也无类型保护。

### 09 恒时比较

- 源码面：手写 jwt.go:106 `hmac.Equal([]byte(hs256(key,si)), []byte(parts[2]))`；库 v5.4.0 hmac.go:75 `hmac.Equal(sig, hasher.Sum(nil))`——**两侧同为 crypto/hmac 恒时比较**，差异不在比较算法。
- 计时面（全链路 avg，n=2000，warmup 100）：hw.Verify=10989.0 ns/op vs lib.Parse=6953.1 ns/op——手写反而更慢，**主因=Verify 每次调用重读四件 JWT_* env（jwtEnv per-call os.Getenv）**，非签名比较本身；恒时比较耗时差低于本机计时粒度不可分离（ch011 判例：仅 avg 可信）。正文若引耗时须按此归因口径，禁单句归因签名校验。

## 差异读数（如实登记，正文引用避坑）

1. **本臂零 DB 触达**：全部对照纯内存/纯字符串面，隔离库 x029_ch013_verify 未连接（与卡面「不触碰则记 receipt」条款对应）。
2. **同 claim 集两侧 token 逐字节相同**（组01 重磅读数）——「手写与库形态一致」可写实测，非推断。
3. **exp 缺失行为分歧**（unexpected）：手写对 exp 缺失 token **放行**（jwt.go:117 exp 分支仅 ok 时检查）；库 WithExpirationRequired 拒「exp claim is required」。快照以「所有签发点必注 exp」纪律兜底，库以解析器配置兜底——正文讲校验完备性时须按此双句口径，禁写「手写 exp 必验」。
4. **篡改错误面分歧**：库 claims 先行，篡改字节破坏 JSON 时报 malformed 而非签名错（errors.Is(ErrTokenSignatureInvalid)=false 实测）；手写统一落签名错——校验序是真实语义差异非实现细节。
5. **手写错误回显攻击者可控 claim 值**（unexpected，组06）：`iss "attacker-<script>alert(1)</script>" 不符` 逐字实录——若正文讲错误设计可作「手写实现的改进点」素材，禁写成库行为。
6. **库缺 aud 哨兵=ErrTokenRequiredClaimMissing** 非 ErrTokenInvalidAudience（errors.Is=false 实测）——正文引库错误族须按实测哨兵，禁凭文档推断。
7. **恒时比较两侧同源**（双 hmac.Equal）——「手写恒时 vs 库不恒时」为伪命题，禁写。
8. **计时读数归因**：手写全链路更慢系 jwtEnv per-call 读 env，禁归因签名比较；数值禁当稳态性能数据引用（ch011/ch012 耗时纪律同源）。
9. 手写源=快照复制件（cmp 零差异）与三方库 v5.4.0 **分项标注**：`auth/jwt.go` 为 saas 快照家族手写实现面；`compare_test.go`/`go.mod` 的 jwt 引用为验证工程三方库面——两者在本工程内共存但身份分离，卡面第 4 条收尾要求满足。

## 产出物

- `auth/jwt.go`（快照逐字节复制件，cmp 验证）
- `go.mod` / `go.sum`（golang-jwt/jwt/v5 v5.4.0，只进本工程）
- `compare_test.go`（9 组 15 探针对照矩阵）
- `results.json`（机器可读：组/输入/手写/库/差异定性 + unexpected 2 条）
- `raw/01-09`（九组实测输出逐字，禁手抄口径的提取源）
- `receipt.md`（本件）
- 随书仓 commit（禁 push）

> 勘误（2026-12-16 编排层）：本文件上方「hw.Verify=10989.0 ns/op vs lib.Parse=6953.1 ns/op」为转录失真；实测真值以 raw/09-constant-time.txt 与 results.json group-09 为准：hw.Verify avg=10609.9 ns/op，lib.Parse avg=9377.3 ns/op。归因口径（jwtEnv per-call 读 env，禁归因签名比较）不变。
