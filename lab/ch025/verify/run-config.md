# ch025 verify — apiguard 复跑配置（run-config）

工程：`D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch025\verify\`
形态：单文件 Go 程序（main.go）+ 单元测试（main_test.go）；Go 1.26.0（go.mod 指令），
本机工具链 1.27.3 实测编译运行；**零三方依赖**（go.mod 无 require，无 go.sum）。

真值源口径：契约 SSOT=家族 shared 仓 `generated/openapi/openapi.yaml`（不在快照内）；
仓内实件 `internal/impl/harness/docs/api-docs/openapi.json` 为生成产物副本
（gen-shared.sh step 3.5 产出），本工具消费 **JSON 副本**（encoding/json 直读）。

## 0. 环境自检

```sh
cd "D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/code/go-book/lab/ch025/verify"
go version   # 期望 go1.27.3（工具链），go.mod 指令 go 1.26.0
go build ./... && go vet ./... && go test ./...   # 全绿为前置
go build -o apiguard.exe .
```

## 1. lint 对照（两仓快照，期望 exit=0，RESULT: PASS）

```sh
S=../saas-baseline/internal/impl/harness/docs/api-docs/openapi.json
L=../lab-baseline/internal/impl/harness/docs/api-docs/openapi.json
./apiguard.exe lint -spec "$S"; echo "exit=$?"   # 期望 ERROR=0 WARN=317 exit=0
./apiguard.exe lint -spec "$L"; echo "exit=$?"   # 期望 ERROR=0 WARN=878 exit=0
```

## 2. 漂移场景（期望全部 exit=2 拦截）

```sh
S=../saas-baseline/internal/impl/harness/docs/api-docs/openapi.json
for f in d1-delete-path d2-delete-operation d3-delete-response d4-type-change d5-required-added; do
  ./apiguard.exe diff -old "$S" -new "fixtures/$f.json"; echo "exit=$?"
done
# 期望：各恰一条 BREAK（D1..D5 一一对应），RESULT: BLOCKED，exit=2
```

## 3. 非破坏白名单对照（期望全部 exit=0，RESULT: CLEAN）

```sh
S=../saas-baseline/internal/impl/harness/docs/api-docs/openapi.json
for f in w1-add-path w2-add-response w3-optional-field; do
  ./apiguard.exe diff -old "$S" -new "fixtures/$f.json"; echo "exit=$?"
done
# 期望：零 BREAK，SAFE=1，RESULT: CLEAN，exit=0
```

clean 对照（old=new）：

```sh
./apiguard.exe diff -old "$S" -new "$S"; echo "exit=$?"   # 期望 BREAK=0 SAFE=0 WARN=0 exit=0
```

## 夹具来源（baseline 只读，改动只落 fixtures/ 副本）

生成脚本：`output/xr-know-029/_work/scripts/ch025/gen_fixtures_b.py`（临时区，
不入 go-book 仓）。每个夹具=saas 快照 openapi.json 深拷贝+单一变异：

| 夹具 | 变异 | 期望规则 |
|------|------|---------|
| d1-delete-path.json | 删 `/api/v1/oauth/authorize` 整条 path | D1 |
| d2-delete-operation.json | 删 `/api/v1/oauth/token` 的 post | D2 |
| d3-delete-response.json | 删 token post 的 200 响应 | D3 |
| d4-type-change.json | TokenRequest.code string→integer | D4 |
| d5-required-added.json | TokenRequest.code 追加进 required（原可选→必填） | D5 |
| w1-add-path.json | 增 `/api/v1/oauth/device-authorize`（operationId/响应面 lint 自洽） | W1 SAFE |
| w2-add-response.json | token post 增 429 响应 | W2 SAFE |
| w3-optional-field.json | TokenRequest 增可选 deviceCode | W3 SAFE |

重生成：`python -I output/xr-know-029/_work/scripts/ch025/gen_fixtures_b.py`

## 原值留痕

每场景逐次原始读数（完整输出+exit 码）在 `raw/runs/`，2026-12-18 实测批次：
toolchain.txt / s0-lint-saas.txt / s0-lint-lab.txt / s1-clean.txt /
s2-{d1..d5}-*.txt / s3-{w1..w3}-*.txt。重跑后按上节命令重定向覆盖。

## 判定口径要点（改动前先读 main.go 注释）

- lint 规则面 E-L1..E-L5 / W-L6..W-L9、diff 规则面 D1..D5 / W1..W2..W3
  全部在 main.go 头注释钉版；severity 决定 exit 码（ERROR/BREAK→2）。
- 钉版回归值（两仓快照 WARN 计数、各夹具命中规则）在 main_test.go，
  `go test` 内置全部回归（含白名单防误报、非请求侧 required 降级、lint/diff 不串扰）。
- 契约形态注意：path item 存在非方法键（x-fuzz，两仓各 1 处），
  解析器两段式分拣（loadDoc 注释）；`default` 计入错误响应（W-L6/D3）。
