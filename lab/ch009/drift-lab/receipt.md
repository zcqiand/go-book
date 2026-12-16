# ch009 实测回执 B1：契约漂移拦截两方向实测

日期：2026-12-16 ｜ 结论：**passed=true** ｜ 方向一=还原，方向二=编译失败 ｜ 明细见同目录 `results.json`

## 1. 实验设置

- 工程=本目录（drift-lab，contract-regen 副本，module 同名改名）；**单一事实源=本目录**，未并入 contract-regen。
- 基线：gen_api.go sha256 `7e3b17c0…`（A 臂零 diff 基线），cfg/models+std-http-server，oapi-codegen v2.8.1 钉版（--version 自报核对），契约输入=冻结快照 frozen-contract-c60e586.yaml。
- 契约原件 / shared 仓 / baseline 检出全程只读；禁改项零触碰。
- 设置期补装 `github.com/oapi-codegen/runtime` v1.10.0（生成代码运行时依赖，A 臂只生成未构建故未踩）；补后 pristine build 通过。

## 2. 方向一：手改漂移被重生成消除 → **还原**

1. 手改：`HandlerFromMux` → `HandlerFromMuxTampered`（sed 词边界，2 处：doc 注释+函数定义；`HandlerFromMuxWithBaseURL` 未误伤）。
2. `go build ./...` **通过**——生成区无任何护栏拦截手改。
3. 重生成（与 A 臂同命令）→ sha256 `044022ba…` → **`7e3b17c0…`**（逐字节回基线），手改被完整覆盖。
4. 读数：改前 7e3b17c0… → 改后 044022ba507aa95f35d3fee17bbe8ae133a0a7d5f343326d82eed3c38f4523b8 → 重生成后 7e3b17c0…（还原）。

## 3. 方向二：契约变更强制上游跟进 → **编译失败**

- 契约副本 contract-broken.yaml 一行变更：`CreateContractRequest.projectLocation`（既有可选 string）移入 required。
- 重生成：gen_api.go sha256 7e3b17c0… → `d062c44f…`，生成面 diff **恰 1 行**（ProjectLocation `*string`→`string`）；ServerInterface 120 方法零变化（破坏经模型类型传播，不动方法集）。
- 手写实现层（internal/impl/handwritten_impl.go，120 方法机械提取，与 baseline internal/impl/api 壳同款工艺、方法数 120 互证）：
  - 对基线生成物 build **通过**（变更前上游为绿）；
  - 对漂移生成物 build **exit 1**，两报错（全文实录于 build_err.txt）：
    - `268:28: invalid operation: req.ProjectLocation != nil (mismatched types string and untyped nil)`
    - `269:10: invalid operation: cannot indirect req.ProjectLocation (variable of type string)`
  - 跟进闭环：手写层改值类型处理后重编译 **exit 0**——上游跟进即复绿。

## 4. 合并结论

漂移拦截机制实证：**手改不拦（build 照过）、由重生成还原（sha256 回基线）；契约一变（1 行 required 化）、上游必须跟（手写消费点 exit 1），跟完才绿**。与 A 臂互补：gen-shared.sh 护栏不查契约新鲜度（生成区滞后无告警），但契约真变时编译门让上游无路可逃——「先删后写 + 编译期接口断言」即该工程契约漂移治理的全部机制。

## 5. 坑位注记

1. heredoc 内 `\\n` 被 shell 吃掉一层反斜杠，生成的 Go 字符串字面量断行报 `newline in string`——python 写码避免依赖转义层，改字符串拼接绕开。
2. `go build ./... | head` 管道会污染 `$?`（取到 head 的 0）——真实退出码必须独立重跑重定向取。
3. 方向二字面示例（**新增**必填字段）是加性变更，打不红签名壳；编译可观测的必填化=把**既有可选字段**移入 required（指针→值）。正文引用读数时注意口径。

## 6. Git 建档

drift-lab 全量（go.mod/go.sum/cfg/冻结契约/破坏版契约/broken 生成物/手写实现层/build_err.txt/results.json/receipt.md/.gitignore）随书仓 commit，push 候用户。
