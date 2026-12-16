# ch009 实测回执 A：契约源定位 + 基线生成复现

日期：2026-12-16 ｜ 结论：**passed=true，零 diff 成立** ｜ 明细见同目录 `results.json`

## 1. 契约源定位

- `gen-shared.sh`（lab tag v0.2.6-20261210）内 `SHARED_DIR="$(cd ../lab-management-system-shared && pwd)"`——按相邻目录解析，非 submodule。
- 契约源实位：`D:/qiand-life/1-projects/xr-code-suite/output/lab-management-system-shared/generated/openapi/openapi.yaml`（npm run emit:openapi 自 TypeSpec 产出；读时 206612 字节，master 6b5b6a4，工作树干净，全程只读）。
- baseline 检出核对：detached HEAD `b6b2d7f` == tag `v0.2.6-20261210`（git describe 一致），生成区 tracked 无改动。

## 2. 生成复现（零 diff 成立）

工程：本目录（contract-regen，纯生成实验，无 DB）。cfg 用 `git show v0.2.6-20261210:oapi-codegen.cfg.yaml` 原字节拷贝（cmp 验证）。

生成命令（与 gen-shared.sh step 2 逐字同口径）：

```bash
go tool oapi-codegen -config oapi-codegen.cfg.yaml frozen-contract-c60e586.yaml
```

三轮对照（sha256 逐字节比对 baseline `internal/gen/api/gen_api.go`）：

| 契约源 | 产物 | diff |
|---|---|---|
| shared master（6b5b6a4，2026-12-14） | 300090 B | +1949/-650，有 diff |
| shared a7fc88f（2026-12-01=baseline 打点时点态） | 294066 B | +1014/-243，有 diff |
| **shared c60e586（2026-10-11）** | 263872 B | **零 diff，sha256=7e3b17c0… 双侧一致** |

## 3. 关键发现（ch009 素材）

baseline（v0.2.6-20261210，打点 2026-12-10）生成区 gen_api.go 的真实生成时点是 **2026-10-27（5cd04d0 初代生成链）**，对应 shared 契约 **c60e586（2026-10-11）**——比 baseline 打点时点的 shared 契约（a7fc88f/4bd07fc 态，188716 B）**旧约两个月**：calc 公式求值段、报告名界面 CRUD、ExtFieldDef 摘除等都不在 baseline 生成区里。gen-shared.sh 的漂移护栏只查 lab 仓内 git 一致性（含 untracked），**不查 shared 契约新鲜度**，生成区滞后跑一遍 gen-shared.sh 会立刻 FATAL。这正是 ch009「契约漂移拦截」的实锤案例：量化=263872→300090 字节（+13.8%）。

## 4. 坑位注记

1. **go mod tidy 首跑解析到 oapi-codegen v2.9.0**（tool 指令不带版本时 tidy 取 latest）——必须 `go get <tool>@v2.8.1` 显式回钉后再 tidy。已修，`go tool oapi-codegen --version` 自报 v2.8.1。
2. **「baseline 打点时点的契约」≠「baseline 生成区的契约」**：按日期取 a7fc88f yaml 复跑仍 +1014/-243，被逼沿 `git log -- <gen_api.go 路径>` 找到生成区末次提交（2026-10-27）再回溯 shared yaml 历史（c60e586）才命中。教训：找生成物契约源要以**生成区文件的 git 末次提交时间**为锚，不以仓 tag 时间为锚。
3. 本机 go1.27.3 vs go.mod go 1.26.0：go 指令是下限，无 toolchain 行时用本地 1.27.3 构建；零 diff 结果证明生成字节不受此版本偏移影响（如实记录，未伪造 1.26.0）。
4. baseline 检出全程只读：未 checkout、未改文件；冻结 yaml 快照经 `git show` 落在本工程目录，不动 shared 仓。

## 5. 范围外（B 臂候选）

- docs/api-docs/openapi.json（手写区 step 3.5 产物）与 c60e586 的一致性未复推导。
- generated/api_manifest.json（genmanifest 步）未复现。

## 6. Git 建档

lab/ch009/contract-regen 全量（go.mod/go.sum/cfg/冻结契约快照/gen_api.go/results.json/receipt.md/.gitignore）随书仓 commit，push 候用户。
