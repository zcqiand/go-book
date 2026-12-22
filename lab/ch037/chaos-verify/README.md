# chaos-verify — ch037 故障注入对照实测工程

> **写作期引入的教学验证工程，非冻结 tag v0.2.6-20261210 存量。**
> 治理件（超时分层/熔断/降级）为书稿 ch037 写作期片段；原生基线从 lab 仓
> `v0.2.6-20261210` 以 `git archive` 快照提取（零改仓），实测对拍见回执。

## 定位

- 原生基线（反面）：lab 仓 `internal/impl/saas/idp_client.go` 仅有
  `&http.Client{Timeout: 10s}` 一处超时；熔断/降级零实现。
- 本工程（治理）：stdlib 零新依赖，三件治理片段 + 可编程故障桩 + 四场景驱动器。

## 结构

```
cmd/faultstub/      故障注入桩（ok/hang/err500/delay 四模式，POST /control 运行期切换）
cmd/demo/           四场景对照实测驱动器（refused/hang/err500 连发/恢复）
internal/breaker/   连续失败型熔断器（closed→open→half-open→closed，N=3/冷却 5s 教学参数）
internal/govclient/ 治理版出站客户端（context.WithTimeout 2s + 熔断接入 + 主/次降级分支）
```

## 重建步骤（零依赖：仅需 Go ≥1.25 工具链）

```bash
cd chaos-verify
go build ./...          # 全量编译
go test ./...           # 熔断状态机 + 超时包装 + 降级分支单测

# 1) 起故障桩（默认 127.0.0.1:5399）
go run ./cmd/faultstub

# 2) 另开终端跑四场景驱动器（场景 1 用无人监听的 5499 端口制造 connection refused）
go run ./cmd/demo       # 读数逐行打印：耗时 ms | 错误类 | 熔断态
```

## 四场景对照口径（与原生基线的差异）

| 场景 | 原生（10s 超时单点） | 治理版 |
|------|----------------------|--------|
| refused（上游拒连） | 每发都真打上游，502 透传，无开闸 | 第 3 败开闸，后续 0ms 快速失败 |
| hang（上游挂死） | 每发挂满 10s（实测 10.001s） | 2s 超时快速失败（实测 ≈2000ms） |
| 500 连发 | 每发消耗一次上游调用，调用方持续 502 | 开阈后零上游消耗，0ms 拒绝 |
| 恢复 | 桩恢复即成功（无冷却/探测语义） | 冷却 5s → half-open 单发探测 → closed 放行 |

## 口径边界

- 故障注入全部为进程级/桩级（本机无容器，已实锤），禁写 tc/netem 容器演练。
- 熔断参数（N=3、冷却 5s、超时 2s）为教学演示口径，非生产推荐值。
- 桩对全部路径按当前模式响应（注入面=全上游），lab 只调
  `/api/v1/auth/login`、`/api/v1/oauth/token`、`/me` 系。
