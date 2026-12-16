# ch010 实测 B 臂回执 — 契约快照测试落地 + 漂移拦截实测

- 日期：2026-12-16
- 任务卡：`_ch010_measure_card_B.md`（exec deliverable 第 5 项：契约快照测试样例与漂移拦截实测输出）
- 前置：A 臂 DONE（快照 + 隔离库 + 起服链全按其 receipt 口径复用）
- 结果：绿→红→复绿三读数全录，漂移拦截真实发生，禁伪造口径零违反

## 快照测试形态（verify-b/）

- Go 纯 stdlib 测试工程（`contract_test.go` + `golden/*.json`），零外部依赖
- 双层断言：
  1. **golden 逐字节快照**：响应体 compact 后与 golden 文件原文对照（漂移时 Fatalf 输出 golden/live 全文 diff）
  2. **信封键集断言**（非录制派生，防录制自证）：envelope 恰四键 `items/page/pageSize/total` + 列表项键集（租户 6 键 / 角色 10 键），键集断言源=A 臂读数
- 五个 golden：s1 租户列表(797B) / s2a 缺必填 400(52B) / s3a 角色列表(630B) / s3b 角色 404(49B) / s3c 跨租户 403(42B)
- 录制模式 `SNAPSHOT_UPDATE=1 go test`；断言模式 `go test -count=1`（**-count=1 是铁律**，见坑实录）
- 鉴权：测试内自登录 alice → accessToken，不依赖 A 臂 token

## 三读数实录

| 阶段 | 操作 | 读数 | 原文 |
|------|------|------|------|
| 绿 | 录制 golden 后断言跑 | `PASS ok verifyb`，5/5 snapshot match | `raw/raw_record.txt` + `raw/raw_green.txt` |
| 红 | 信封键 `page_size`→`page_limit` 注入快照源 + 重启 | live 信封键集实抓=`[items page pageLimit total]`；`TestS1 FAIL`：缺键 pageSize + golden/live 全文 diff；余四样本 PASS（拦截面精确） | `raw/raw_drift_red.txt` |
| 复绿 | Edit 还原 + git diff 零残留 + 重启 | `PASS ok verifyb 0.036s` 5/5（含 TestS1） | `raw/raw_restore_green.txt` |

- 注入点：`saas-baseline/internal/impl/service/admin_tenants_service.go` `List()` 信封 map 键（render/camel 转换后即 live 字段名）
- 还原铁证：`git -C go-book status/diff` 对 `lab/ch010/saas-baseline/` 零输出——快照逐字节回到 v0.2.6-20261215 原味，漂移演示零残留

## 坑实录（当场入账）

**go test 结果缓存重放旧绿**：漂移态首跑 `go test -v` 显示 `(cached)` 且重放 `snapshot match` 旧日志——不绕缓存则漂移完全不可见。快照/漂移类测试断言一律 `-count=1`。本臂红读数以 `-count=1` 重跑为准，缓存段未采信。

## 如实登记

- s1 golden `total=4`：A 臂 s2b 探针租户（tenantKey="a"）仍在隔离库——golden 反映库实态，非种子三行；漂移演示不触库，golden 全程有效
- 漂移演示确实瞬时修改了 saas-baseline 源码（任务卡明示「临时改→还原」即此语义）；已 Edit 还原 + git 零残留证明；saas 仓工作树全程零触碰
- `:5111` 服务现为 B 臂还原源重启实例（env 同 A 臂 receipt），留存运行；隔离库批末清理挂账沿 A 臂口径（编排层 pending）

## 产出物

- `verify-b/go.mod` + `verify-b/contract_test.go`（快照断言工程）
- `verify-b/golden/*.json`（五份形状基线）
- `verify-b/results.json`（三读数结构化全录）
- `verify-b/raw/{raw_record,raw_green,raw_drift_red,raw_restore_green}.txt`（四阶段 go test 原文）
- `verify-b/receipt.md`（本件）
