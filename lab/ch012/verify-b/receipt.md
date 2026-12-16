# ch012 实测 B 臂回执 — 请求日志中间件教学片段实测 · defer 双形态对照 · 补采样 · 库态收尾

- 日期：2026-12-16
- 快照源：`saas-identity-platform-go @ v0.2.6-20261215`（源 commit `acd71a74`；A 臂同底稿）
- 引用方式：verify-b/go.mod `replace saas-identity-platform-go => ../saas-baseline`（只读直引，**快照零改动**；与 A 臂 scratch 副本路线不同）；模块路径声明 `saas-identity-platform-go/verifyb`（与仓同根前缀，internal 引用合法）
- 隔离库：`x029_ch012_verify`（本机 PG 127.0.0.1:54321，禁碰共享/远程 PG）；起服前 seed 重灌
- 结果：go test -count=1 PASS 3/3 + 起服实测 10 请求全带真实日志行 + 补采样读数落袋；库回种子态（145 行）复核通过

## 一、请求日志中间件教学片段（exec 示例⑤）

- **口径**：仓内零请求日志中间件（A 臂全仓 grep 实锤）——`logmw/logmw.go` 为教学片段工程，禁写成仓内实码；其接合点 `harness.Assemble(db)` 是仓内实码（tag v0.2.6-20261215）
- **字段面（实测逐字）**：`request_id / method / path / status / duration / defer_form`（slog 文本行，raw/server-b.log 每请求一条）；request_id 透传上游 `X-Request-Id`，缺则 crypto/rand 8B hex
- **status 捕获**：statusRecorder 包装 ResponseWriter；默认 200（本仓全部 handler 显式 WriteHeader，默认值未参与读数）；401/403 均捕获正确（server-b.log 逐字）
- **duration 口径（实测裁决）**：`time.Since` 必须放 defer **闭包**里（出层求值）——放 defer 语句位即求值是坑（见 §二）；正确形态下 logmw duration 与洋葱序 probe outer total **逐请求相等**（327.03ms/50.7598ms/503µs/1.2733ms 四例逐字一致）
- **洋葱序叠加（与 A 臂兼容）**：logmw（最外）→ probe outer → probe inner → 真实 Assemble；打印序 `outer IN → inner IN → inner OUT → outer OUT → LOG`——与 A 臂 raw/timing-probe.log 时序读数一致，零冲突

## 二、defer 双形态对照（教学坑面实测，n=20/形态，sleep 20ms + WriteHeader(418)）

| 形态 | duration avg/median/p95 (ms) | status 记录 | 结论 |
|---|---|---|---|
| `defer func(){log(time.Since(start))}()`（正确） | 20.6275 / 20.6001 / 20.8510 | 418（真值） | 出层求值，读数=请求耗时 |
| `defer log(..., time.Since(start), rec.status)`（反例） | 0.0000 / 0.0000 / 0.0000 | 200（默认） | **双失真**：实参在 defer 语句位求值，duration 恒 0 且 status 恒默认 |

教学措辞硬口径：坑面不止 duration 一项——status 同样失真（20/20 全记 200），「defer 记日志要整体包闭包」而非「只包 time.Since」。

## 三、起服实测（:5114，env=.env.test 镜像）

10 请求逐字在 raw/server-b.log + raw/01~10-*.txt。代表性读数：

- GET /health → 200，duration=0s（真链耗时低于本机计时粒度，ch011 判例同源；68.8µs 亦出现过——**教学示例的耗时行禁用 /health 当素材**，须取 DB 触达请求）
- POST login → 200，327.03ms（含 GORM SLOW SQL 295.784ms 冷启动读数，禁当稳态）
- GET t1 members 首查 → 200，50.7598ms（冷）；同端点暖查 1.0728ms/1.2733ms（同 A 臂 1.1~2.9ms 暖查带）
- 401/403 → duration=0s（与 A 臂「拒绝路径零 DB 触达」同口径）

## 四、补采样（A 臂未测点闭合）

- **换签后旧 token 对旧租户 → 200**（raw/07 逐字：完整返回 t1 成员列表 3 行）
- JWT claim 面如实：token A/B 均 HS256，exp-iat=3600；唯一差异=tenant_id（...0001→...0002）；旧 token 不因换签失效（无状态 JWT，服务端无吊销/会话校验）
- 对称读数：旧 token 打新租户 → 403（RequirePathTenant，与 A 臂换签 token 打旧租户 403 对称成立）
- 库面旁证：login INSERT oauth_access_token 1 行；**switch 未增 oauth 行**（503µs 纯换签语义再获库面旁证）

## 五、库态收尾

- 起服前：seed 重灌（清 A 臂 oauth 残留 2 行）
- 实测后：13 表 / 种子 9 表 145 行 / oauth_access_token=1（唯一实测副作用）
- **回种子态复核：seed 重灌后 145 行 / oauth=0 —— 通过**（seed-db.mjs DATABASE_URL 直传，A 臂同口径）

## 六、差异读数（如实登记）

1. defer 反例形态双失真（duration+status），教学措辞见 §二硬口径。
2. /health 真链 duration 低于计时粒度（0s 属真实读数）——耗时示例禁用 /health 素材。
3. logmw duration == probe outer total 逐请求相等（同一出层时刻求值），与 A 臂零冲突。
4. 旧 token 补采样=200：换签不吊销旧 token；正文写「切换租户」语义时可引用（claim 面无 revoked/版本号字段，实库 oauth_access_token 有 revoked 列但鉴权链不查它——claim 校验路径 zero DB）。
5. 教学片段（logmw/probeLayer）与仓内实码（harness.Assemble 及 rest 全部）分项标注如 §一。
6. go test 首跑暴露的「health duration=0s 判 >0 失败」与「early-eval status=200 判 418 失败」均系按实测口径改断言，非工程错——实测读数先行，断言服从实测。

## 产出物

- `verify-b/go.mod` + `logmw/logmw.go` + `main.go` + `logmw_test.go`（go test -count=1 PASS 3/3）
- `verify-b/results.json`（全量读数三值格式）
- `verify-b/raw/server-b.log`（逐字）+ `raw/01~10-*.txt` + `raw/03/06-token-decoded.txt` + `raw/tokenA/tokenB.txt`
- `verify-b/receipt.md`（本件）
- 隔离库回种子态（145 行），库保留（批末清理挂账编排层）
