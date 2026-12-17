# apiguard CI 集成形态（写作期新增教学片段）

> 本文件是**写作期新增教学片段**，不是两仓 `.github/workflows/ci.yml` 的已有实件；
> 两仓现有 CI 中并无 apiguard step。落地方式=把下面的 job 拷入契约消费仓的
> workflow，并把 `apiguard` 换成仓内实际可执行物（`go run` / 二进制 / go` tool` 指令）。

## 设计口径

- exit 家族与 029 书 gate 惯例一致：`0=全绿`、`2=ERROR/BREAK 命中（阻断）`、
  `1=运行错误（配置/IO/JSON 解析失败，CI 同样视为失败）`。
- lint 面跑**两份契约副本**（saas + lab），任一 `RESULT: FAIL` 即红——
  规范面是存量约束，不允许新契约把 WARN 面恶化成 ERROR。
- diff 面跑**三向比对**：上一次发布 tag 的 openapi.json（old）对
  当前生成产物 openapi.json（new）。契约 SSOT 是家族 shared 仓
  `generated/openapi/openapi.yaml`，仓内 `internal/impl/harness/docs/api-docs/
  openapi.json` 是生成产物副本（gen-shared.sh step 3.5 产出），CI 比对消费副本。
- WARN 不阻断（description 缺失是 TypeSpec emit 现状，硬拦会全红）；
  BREAK 一票阻断。

## GitHub Actions step（教学片段）

```yaml
# 写作期新增教学片段——非两仓现有 CI 实件
jobs:
  contract-guard:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0          # diff 面需要取上次发布 tag
      - uses: actions/setup-go@v5
        with:
          go-version: '1.26.x'

      - name: 契约 lint（两份副本，ERROR 阻断 / WARN 记录）
        run: |
          apiguard lint -spec internal/impl/harness/docs/api-docs/openapi.json

      - name: 破坏性变更检测（对上次发布 tag，BREAK 阻断）
        run: |
          OLD_TAG=$(git describe --tags --abbrev=0 --match='contract-*' || echo HEAD~1)
          git show "$OLD_TAG":internal/impl/harness/docs/api-docs/openapi.json > /tmp/openapi-old.json
          apiguard diff -old /tmp/openapi-old.json \
                        -new internal/impl/harness/docs/api-docs/openapi.json
```

## 家族口径备注

- `contract-*` tag 由 gen-shared.sh 收尾时打（教学片段假设；落地时随
  发布流程定名）。
- 本地复跑等价命令见 run-config.md 第 1-3 节；apiguard 本身零三方依赖，
  CI 无需额外装包。
