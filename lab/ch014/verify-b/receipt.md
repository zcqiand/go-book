# ch014 实测任务卡 B 收执：bcrypt 成本因子-耗时实测曲线

- 日期：2026-12-16；执行臂：实测臂 B（claude 型）；预判 20 分钟。
- 工程位置：`output/xr-know-029/code/go-book/lab/ch014/verify-b/`（module `x029_ch014_verify_b`）。
- 零 DB 触达：本臂不连任何数据库、不触 saas/lab 案例仓运行态，纯库函数计时实测。

## 版本实锚（记 receipt）

- 直引 `golang.org/x/crypto/bcrypt`，版本 **v0.58.0**（go.sum 离线解析，GOPROXY=off，模块缓存命中）。
- 对照底料：`lab/ch014/saas-baseline/go.mod` 第 35 行 `golang.org/x/crypto v0.58.0 // indirect`——**实锚一致**。
- saas 实码用法对照：`saas-baseline/internal/impl/auth/password.go`（PasswordMatches = `plain:` 前缀直等 + `bcrypt.CompareHashAndPassword` 兜底），本章源码清单标注相对路径时以此为据。
- 快照来源：A 臂快照未落位，按卡面授权自行 `git archive v0.2.6-20261215`（saas-identity-platform-go@xr-code-suite，工作树零越态核验后导出）→ `lab/ch014/saas-baseline/`，未共用 ch013 目录。ch013 快照同 tag 同版本，双快照 go.mod x/crypto 均为 v0.58.0。

## 测试纪律

- `go test -run TestBcryptCostCurve -count=1`（ch010 判例），冷热身两遍各跑一次：
  - **冷身遍**（首跑，禁当稳态——ch012 判例）：raw/cold/，PASS 18.41s；
  - **热身遍**（稳态口径）：raw/warm/，PASS 18.56s；**results.json 取热身遍**。
- 采样轮数：cost 8-12 每值每相 7 轮；cost 13/14 每值每相 3 轮（单值秒级，轮数在卡面允许内如实登记）。
- 统计口径：**仅 avg**；median/P95 禁引（ch011 本机计时粒度判例）。
- 密码样本：正确 `measurement-password-014` / 错误 `measurement-password-015`（同长度，仅末位差 1 字符）。

## 因子-耗时曲线（热身遍 avg，ms）

| cost | rounds | GenerateFromPassword | Compare 正确密码 | Compare 错误密码 | 生成倍率 vs 前档 |
|-----:|-------:|---------------------:|-----------------:|-----------------:|----------------:|
| 8  | 7 | 12.281  | 12.437  | 12.211  | —     |
| 9  | 7 | 24.082  | 24.510  | 24.513  | 1.961 |
| 10 | 7 | 48.810  | 48.953  | 48.683  | 2.027 |
| 11 | 7 | 96.191  | 96.872  | 96.322  | 1.971 |
| 12 | 7 | 194.281 | 195.094 | 193.848 | 2.020 |
| 13 | 3 | 392.430 | 390.053 | 388.793 | 2.020 |
| 14 | 3 | 786.036 | 795.559 | 786.559 | 2.003 |

- 冷身遍同表（对照，禁当稳态）：12.02 / 24.88 / 47.92 / 97.22 / 195.40 / 387.12 / 777.15 ms（生成项），与热身遍同量级。
- cost=14 生成 avg 786ms < 1s，按实测登记（卡面「>1s 按实测登记」分支未触发，不禁跑不禁裁）。

## 选型读数（只写实测事实）

1. **倍增规律实测成立**：cost 9-14 相邻档生成耗时倍率 1.961-2.040，全部落在 2× ±4% 内；「bcrypt 成本因子每加 1，耗时翻倍」在本机实测为真（cost 8→14 总跨度 12.28→786.04ms，64 倍）。
2. **cost=10 本机 avg**：生成 48.81ms，校验 48.95ms（正确与错误同量级：48.95 vs 48.68ms，恒时面成立——错误密码不走短路，校验耗时由 cost 决定与对错无关）。单核串行折算登录吞吐 **20.4 次/秒**（1000ms ÷ 48.95ms；单 goroutine 顺序口径，未含并发并行度）。
3. **定量建议面（按实测读数）**：登录接口若需单核 ≥20 QPS，cost=10 校验耗时上限即 48.95ms；每上调 1 档吞吐减半（cost=11 → 10.3 次/秒，cost=12 → 5.1 次/秒）；cost=13/14 校验单次 0.39/0.80s，登录接口 P99 直接抬到秒级。注册侧 GenerateFromPassword 与校验同 cost 同量级，成本对称。具体选档结论归正文，本 receipt 只留数据。

## raw 与产物清单

- `raw/cold/`：measure.txt（逐样本逐字 ns/ms 行）+ samples.json + summary.json + console.txt（控制台副本；仓规 `lab/**/*.log` 不入库，raw 逐字件按 ch013 先例以 .txt 落库）
- `raw/warm/`：measure.txt + samples.json + summary.json（热身 console 副本因 tee 时目录未建缺一次，逐字 raw 三件不受影响）
- `results.json`：稳态结果表 + 元数据（go 版本 / 平台 / 实锚 / 轮数口径 / 倍率 / QPS 折算）
- `go.mod` / `go.sum`：v0.58.0 钉版

## 与 A 臂读数冲突

A 臂（JWT 实测）为本章另一独立实测线，本臂因子-耗时曲线无既有读数可比对，无冲突停笔点。
