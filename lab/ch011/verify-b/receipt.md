# ch011 实测臂 B 回执（2026-12-16）

## 工程与口径

- 工程：`lab/ch011/verify-b/`（独立 go.mod，`gorm.io/gorm v1.31.2 + gorm.io/driver/postgres v1.6.3 + pgx/v5 v5.10.0`，与 lab-baseline go.mod 钉版逐字一致；go1.27.3 工具链对 `go 1.26.0`）
- 运行：`go test -count=1 -run TestVerifyBAll -v`（-count=1 防缓存，终跑 PASS 0E）
- 库：`x029_ch011_verify@127.0.0.1:54321`（同 A 臂隔离库，种子态 98 行；未碰共享/远程 PG）
- 口径分离：ORM 侧=仓 catalog_service.go 同款构建器口径（`Table+Where+Find`，map DTO，对应 A 臂 F6「目录域零 struct 模型」）；原生侧=`database/sql + pgx/v5 stdlib`（与 ORM 底层驱动同源，仅差 GORM 层）+ struct 扫描。**ORM 侧=仓实码风格，原生侧=教学片段风格**，两侧扫描形态差异如实计入读数（见差异读数⑤）
- 对照组按仓实况调整（卡面①②③的仓实况映射）：契约无分页参数语义→Q1=全量列表+排序（98 行）；契约无单条 GET→Q2=按 code 点查（替代按 id）；仓内无聚合实码→Q3=grades 表 GROUP BY 真实种子数据（14 组）

## ORM vs 原生 SQL 对照（同库同种子同机器；n=300/组/侧，warmup 20 不计入）

| 组 | 实现 | avg ms | median ms | P95 ms | SQL 条/次 | 返回行 |
|---|---|---|---|---|---|---|
| Q1 全量列表+排序(98行) | ORM gorm.Table.Find | 0.395 | 0.510 | 0.682 | 1（Logger 差值实证） | 98 |
| Q1 同上 | 原生 struct scan | 0.228 | 0 | 0.588 | 1（单语句构造） | 98 |
| Q2 按 code 点查 | ORM Where.Find | 0.111 | 0 | 0.541 | 1 | 1 |
| Q2 同上 | 原生 QueryRow | 0.092 | 0 | 0.540 | 1 | 1 |
| Q3 聚合 GROUP BY(14组) | ORM Select.Group.Scan | 0.187 | 0 | 0.592 | 1 | 14 |
| Q3 同上 | 原生 Query | 0.161 | 0 | 0.631 | 1 | 14 |

- ORM 侧 SQL 条数=GORM 计数 Logger（sqlCountLogger）单次操作前后计数差实证，三组各=1 条，禁估算口径兑现；逐条 SQL 原文留 `raw/sql-orm-q{1,2,3}.txt`（含变量内联），原生侧语句留 `raw/sql-rawside-q{1,2,3}.txt`
- 两侧返回行数逐组相等（正确性门）：98/98、1/1、14/14

## 连接池对照（8 goroutine×25 次点查=200 操作/轮；预热 1 轮；3 轮交替取中位）

| 档 | 配置 | 3 轮 ms | median ms |
|---|---|---|---|
| 缺省池（仓实况=零配置） | `&gorm.Config{}`，database/sql 缺省 MaxIdleConns=2/无上限/无限期 | 57 / 135 / 48 | 57 |
| 显式池（教学片段） | SetMaxOpenConns(8)+SetMaxIdleConns(8)+SetConnMaxLifetime(30m) | 6 / 6 / 6 | 6 |

- 选型理由（教学片段口径）：open=并发 worker 数；idle=open 避免建连churn；lifetime 兜底陈旧连接
- 结论：**「连接池不配好，它比原生还慢」的章首钩子方向被实测证实**——代价不在 ORM 本身（稳态单操作 ORM/原生差 0.02~0.17ms），而在缺省池 MaxIdleConns=2 在 8 并发下的建连/断连churn（~9.5 倍轮耗时）；详见差异读数②

## 钩子触发实录（教学片段模型 hookProbe，独立表，AutoMigrate+Drop）

- A Create：BeforeCreate 内改字段（sort_order 1→7700、name 追加 `-hooked`）→**落库复核与钩子改写值一致**（hook_mutation_landed=true）；GORM 自动时间戳 created_at/updated_at 同帧填充；时序日志逐字留 `raw/hooks-log.txt`（BeforeCreate→INSERT→AfterCreate，毫秒时间戳序）
- B1 struct 更新 + B2 map 更新：BeforeUpdate 内 `tx.Statement.SetColumn("sort_order", 88)` 两场景**均落库生效**（setcolumn_landed=true×2）
- 时序判定：Before 钩子先于 SQL 执行（改写值进库实锤），After 钩子在 SQL 后

## 库态收尾

- 测毕复核：`inspection_models`=98、`inspection_grades`=386、public 表=27、`hook_probe` 已 DROP——**回种子态，种子表全程零写触碰**（钩子场景只在独立表）

## 差异读数（如实登记，正文引用需按此口径）

1. **计时器粒度限制**：本机 Windows 计时粒度下 min/median=0（大量单操作样本低于一个计时刻度），median/P95 只能当上界参考；**可信读数=avg（300 样本量化加权）**。正文禁引用 median/P95 作「典型耗时」，须用 avg 口径并注明精度限制。
2. **钩子句裁决**：章首钩子「连接池参数不配好它比原生还慢」方向成立（缺省池 200 操作 median 57ms vs 显式池 6ms，~9.5 倍，且缺省池轮间波动大 48~135ms）；但「GORM 查询本身比原生慢」在本机回环+稳态场景**不成立**（avg 差 0.02~0.17ms，量级不可感知）。正文引用实测时按此双句口径写，禁把 A 臂冷启动 SLOW SQL（481/251ms）当稳态数据（A 臂④同判）。
3. **After 钩子内 RowsAffected 恒 0**：`tx.RowsAffected`（修正后访问器）在 AfterCreate/AfterUpdate 内读数仍=0（日志逐字在案）——如需影响行数须操作返回后读 `db.RowsAffected`。教学片段写钩子示例时禁演示钩子内读影响行数。
4. **对照组形态按仓实况调整**（见口径节）：正文对照表须注明「契约无分页/无单条 GET，对照以仓实况映射」，不得写「分页对照」。
5. **两侧扫描形态不同**（ORM=map DTO 仓口径 / 原生=struct）：Q1 avg 差（0.395 vs 0.228）含 map 分配开销，正文不得表述为「GORM 生成 SQL 更慢」——单操作尺度上两者差异远小于池配置的影响。
6. **钩子 A 场景首条 INSERT ~66ms**（BeforeCreate→AfterCreate 间隔）：新表首条语句一次性成本，类 A 臂冷启动归因，非稳态读数，禁当性能数据。
7. **与 A 臂读数对照**：无冲突。A 臂⑥ timestamptz 实锤在本臂钩子场景再次复现（created_at 落库毫秒精度+读出本地偏移渲染）；A 臂④冷启动非稳态判定被本臂稳态读数量级差（0.4ms vs 481ms）反证成立。
8. **shared 仓依赖零触碰**：本臂全程只连既有隔离库，未跑迁移/种子，未读 shared 仓；仓工作树（lab-management-system-go）零触碰，实码参考全部走 lab-baseline 快照。

## 产出清单

- `verify-b/results.json`（三阶段全读数：orm_vs_raw 6 统计（各含 300 样本原文）+pool+hooks+seed_state 前后）
- `verify-b/raw/`（9 件：ORM SQL×3+原生 SQL×3+hooks-log.txt+pool-rounds.txt）
- `verify-b/receipt.md`（本件）
- 源码：`sqlcount_logger.go`（计数 Logger）、`helpers_test.go`、`ormraw_test.go`、`pool_test.go`、`hooks_test.go`、`main_test.go`（编排+组装）
- 过程件零遗留（构建走 module cache，工作目录仅源码+go.mod/go.sum+results.json+raw/+receipt.md）
