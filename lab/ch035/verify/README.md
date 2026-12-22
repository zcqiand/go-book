# ch035 验证工程 · 《多级缓存与失效策略》

- 用途: chapter-035 L1 本地缓存选型验证 + L2 Redis 面一致性窗口实测。**当前=实测态（备料臂 B1 段二b 产出）**：main.go 已替换为五面实测入口（exp1 命中率同口径 / exp1b 三层画像 / exp2 一致性窗口 L2 面三口径 + L1 新量纲 / exp3 击穿 / exp4 穿透 / exp5 雪崩），dbsetup.go 落地（计数一致则只读消费隔离库）；读数 raw 留痕于 `chapters/_work/receipts-ch035/raw/p01-p07`（程序 stdout 原样，禁手抄）。
- 工程归属: go-book 内部仓（随书仓），段二末 commit，不 push。

## 已定口径（编排层裁定，不可改）

| 项 | 口径 |
|----|------|
| Go 工具链 | 1.26.0 |
| L2 Redis 面 | go-redis/v9 v9.24.1 + miniredis v2.41.0（本机无 redis-server，进程内兼容实现，ch20 同口径）+ pgx/v5 v5.13.0（test_only，仅验证工程依赖） |
| 隔离库 | `x029_ch035_verify` @ `127.0.0.1:54321`（postgres/postgres；**只准本机 PG，禁碰共享实例**；禁自清，批末清理池统一处置） |
| 骨架纪律 | ~~require 留空占位~~ 段二a 已落钉版 require（见下段）；禁可编译半成品纪律在骨架期适用，实装期以三绿为准 |

## 钉版（编排层放行令落地，2026-12-22 段二a 实抓 directive 证据）

| 角色 | 模块@版本 | go directive（proxy.golang.org `.mod` 实抓原文） |
|------|-----------|--------------------------------------------------|
| L1 | `github.com/hashicorp/golang-lru/v2 v2.0.7` | `go 1.18` |
| L2 | `github.com/redis/go-redis/v9 v9.24.1` | `go 1.26.0` |
| L2 替身（test_only） | `github.com/alicebob/miniredis/v2 v2.41.0` | `go 1.17` |
| 回源（test_only） | `github.com/jackc/pgx/v5 v5.13.0` | `go 1.25.0` |
| 击穿防 | `golang.org/x/sync v0.25.0`（singleflight 子包） | `go 1.26.0` |

- singleflight 钉版规则执行实录：`@latest` 实抓 = v0.25.0（2026-10-15 发布），directive 恰为 1.26.0，≤1.26.0 合规，无需降档。
- 全部五件 directive ≤ 1.26.0，零降档。

## ch20 对照基线（实测脚本注释须带此段）

- 命中率口径: 200 读/轮 × 10 轮共享键负载
- 一致性窗口三口径: a=写后立即 DEL TTL60s / b=不清键 TTL60s miniredis FastForward / c=不清键 TTL5s 真实挂钟轮询 200ms 步进（ClockTTL(true)+独立实例）
- ch20 读数（对照锚）: 命中率 99.0%、命中均值 47.647µs、回源 185.120µs、窗口 a 均值 0.168ms

## 实测纪律

- 五口径分记禁混（ch034 纪律）；本机回环禁外推；正文引数只准从 `raw/` 原值面取。
- L1 选型三候选对照与推荐位见 receipts（`chapters/_work/receipts-ch035/receipt-b1-seg1.md`），**段一不落定**。

## L1 选型备料摘要（段一实抓证据，落定权在编排层）

| 候选 | 最新稳定版 | go directive | TTL 形态 | 维护态 |
|------|-----------|--------------|----------|--------|
| hashicorp/golang-lru/v2 | v2.0.7 (2023-09-21) | go 1.18 | expirable 子包内建（全局 TTL、惰性淘汰） | 未归档、repo 活跃但三年无发版；零依赖 |
| dgraph-io/ristretto/v2 | v2.4.2 (2026-07-07) | go 1.24.0 + toolchain go1.25.0 | 内建最全（全局+逐条 TTL、cost 容量） | v2 线活跃；5 直接依赖 |
| 自建 map+RWMutex/sync.Map + TTL 薄壳 | 无（stdlib） | 天然匹配 | 自实现薄壳 | stdlib |

- 两外库 directive 均 ≤ 1.26.0，无 ch034 式升超降档需求。

## 运行方式

- 三绿基座（段二a 验收口径，隔离库无关）:
  - `go build ./...` → exit 0
  - `go vet ./...` → exit 0
  - `go test -count=1 ./...` → exit 0（6 用例全绿，miniredis 进程内替身，不碰隔离库）
- 建库种子: `raw/schema.sql` 已就位；种子留痕 `raw/seed.sql`（段一已灌入隔离库并 SELECT 计数验物）。
- 实测入口: `go run . <raw目录>`（raw 目录须含 schema.sql；exp2 一致性窗口为真实挂钟口径，全程约 7 分钟，其中 L1 新量纲 10 轮 × ~30s 为主耗时）。
- 隔离库: `x029_ch035_verify` @ 127.0.0.1:54321（段一已建+灌种子；段二b 入口计数校验一致即跳过重灌只读消费，exp2 写链轮次内自恢复原菜单集；批末清理池统一处置）。
