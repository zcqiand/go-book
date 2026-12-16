# ch017 实测回执 B 臂：三次演进迁移重放 + 回滚演练全程实录（隔离库 live 验证）

- 日期：2026-12-16
- 执行：coder 实测臂 B（隔离库迁移逐语句重放 + 手工逆序回滚 + 回滚后重放 + 生成桩回归，全程 raw 逐字实录）
- 快照根：`code/go-book/lab/ch017/`（saas-baseline-b = go 仓 tag 快照；shared-baseline = shared 仓 tag 快照；verify-b = 本臂全部产出）
- 案例仓工作树零触达（仅 `git rev-parse` / `git ls-tree` / `git show` / `git archive` 只读对象）；共享 PG（100.79.128.25）零触达；快照目录零改写
- 本回执唯一事实源（live 面）；静态走读面见 receipt-a.md，两臂互补不互代
- **演练矩阵结论：全绿。重放 3/3 迁移成功（58+skip+2 语句）；手工逆序回滚后 schema 与 0001 态逐字段 IDENTICAL、样本数据保全 IDENTICAL；回滚后重放成功且 entity 再生成 12/12 字节 MATCH（护栏 exit 0）。**

## 0. 锚变更与快照（如实登记）

1. 本臂开工时按 exec 口径先行抽取 shared HEAD（47ad8c1c）迁移件；开工中途接编排层锚变更裁决：迁移真源=**shared 仓冻结 tag v0.3.9-20260924**（commit `1566a928b2f0ce36deb063818e6d1cfba16d37c7`），saas-go/lab-go 绑定仓零 SQL 零 migrations（A 臂全历史实锤，exec「手写 SQL 序列在 saas 仓」前提勘误候 planner）。
2. **重锚零返工实证**：drizzle 3 SQL + `_journal.json` 4 件 blob 对 tag v0.3.9 与 HEAD 47ad8c1c **逐字节 SAME**（git ls-tree 对拍，见 raw/00b）；tag 重抽件 sha256 与首抽件逐字一致（0000=d0f5c07f… / 0001=9397ef19… / 0002=99e3b632…）——已跑重放与冻结 tag 字节同源，重放证据有效。
3. 双快照独立重建（`git -c core.autocrlf=false archive | tar -x`，lessons/coder.md 第 9 条口径）+ blob 全树对拍：saas-baseline-b（go@v0.2.6-20261215）**152/152 TREE-MATCH**，go.mod sha256=`9074a1e6…` 与 ch016 回执三方一致；shared-baseline（shared@v0.3.9-20260924）**105/105 TREE-MATCH**。
4. shared v0.3.9 树 `scripts/migrate-db.mjs` 在盘（快照实况）；本臂未走其整包 apply——**工具面裁决=自写重放引擎（verify-b/ch017_drill.mjs）**：逐 `--> statement-breakpoint` 分解执行，才能给出卡面要求的「每迁移：文件名+开始时间+执行输出+受影响表清单」粒度（drizzle 整包 apply 无 per-step 实录面）。此为实录粒度取舍，非工具不可用，如实登记。

## 1. 隔离库

- 库名 `x029_ch017_verify`（本机 PG `127.0.0.1:54321`，postgres/postgres；node pg 驱动 CREATE DATABASE，本机无 psql.exe 同前章口径）——本轮新建，**pre-verified 该库此前不存在**（pg_database 0 行）；存续 x029_ch0XX_verify 库清单实录在 raw（ch001-016 十二个前章库，批末清理挂账编排层同前章口径）。
- PG 版本实录：`PostgreSQL 18.4 on x86_64-windows`。新库仅继承 plpgsql——**uuid-ossp 非自动继承**，故有迁移文件外前置一步：`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`（家族 migrate-db.mjs `ensureExtensions()` 同款 preamble，ADR-0025 D5 口径「drizzle-kit 不生成 CREATE EXTENSION」，实录 raw/01：duration_ms=8）。

## 2. 三次演进迁移重放（raw/02-04 逐语句逐字）

| 迁移 | 语句数 | 实测 | 受影响表 | 时间戳 |
|---|---|---|---|---|
| 0000_target_ddl | 58 | **58/58 OK**（12 CREATE TABLE + FK ALTER 段 + 索引段；零失败） | 12 表全建（oauth 4 + sys 3 + tenant 5） | 14:50:26.225Z 起 |
| 0001_colorful_sugar_man | 1 | **comment-only SKIP**（文件纯注释 no-op；工具如实判无可执行内容不虚报执行） | 零 | 14:50:26.831Z |
| 0002_typical_reaper | 2 | **2/2 OK**（`ALTER TABLE sys_user ADD COLUMN failed_attempts integer DEFAULT 0 NOT NULL` + `locked_until timestamptz`） | sys_user | 14:50:27.333Z 起 |

- 「三次演进」口径实录：tag 全序列恰 3 个迁移（0000 全量建表 → 0001 no-op → 0002 加列），全序重放=卡面「最后三个含 schema 变更迁移」的超集，0001 为 no-op 演进位。
- 0000 内有真实演进史注释（2026-09-13 修复：`uk_oauth_client_id` 被 6 表 FK 引用必须是 UNIQUE CONSTRAINT 且须在 FK ALTER 段之前建，否则从零 replay 必炸 42830）——与 0001 no-op 注释互证「迁移即演进史」写作素材，raw/migrations/ 逐字在案。
- S0→S3 schema 状态快照四件在 schema-diff/（S3=12 表全 0 行、sys_user 10 列含两新列）。

## 3. 回滚演练（raw/05-08 逐字）

- **该仓回滚形态=手工逆序**（如实登记：drizzle 迁移 forward-only、文件无自带 down 段；逆 SQL `rollback_0002.sql` 严格按 0002 语句序倒放——先 DROP `locked_until` 后 DROP `failed_attempts`）。
- 演练样本（seed_sample.sql，固定可读 UUID 家族口径）：oauth_client 1 / tenant 2 / sys_user 3（failed_attempts=2/0/5、carol 带 locked_until）/ sys_role 1。**首跑 sys_role 被 FK 拦**（client_id→oauth_client 未前置，error message 实录 raw/04b 邻件）——补 oauth_client 前置行清场重跑（清场实录 raw/04b：sys_user_deleted=3 tenant_deleted=2），单一起点叙事保住。
- 回滚执行：2/2 ALTER OK（25ms+10ms），执行后 diff：COLUMNS_REMOVED=["sys_user.failed_attempts","sys_user.locked_until"]，AFFECTED_TABLES=["sys_user"]。
- **回滚后 schema 对拍：S2 vs S4 = IDENTICAL（逐字段一致）**——手工逆序把 schema 完全还原到 0001 态（tables/columns_by_table/constraints_by_table 全等，schema_diff.mjs exit 0）。
- **数据保全对拍：pre(S3-seeded) vs post(S4) 行数逐表 IDENTICAL**（client 1 / role 1 / user 3 / tenant 2）——存活列值保全由行数+存活列清点覆盖；failed_attempts/locked_until 列值随 DROP COLUMN 消失属回滚预期语义（seed 注释明示）。

## 4. 回滚后重放（raw/09-10 逐字）

- 0002 对回滚后的库重新 apply：2/2 OK。
- **S3 vs S5 = DIFFERS，唯一差异=列序漂移**：failed_attempts ordinal_position 9→11、locked_until 10→12；类型/可空/默认逐字段不变。解读（写作素材）：DROP COLUMN 后重加列落表尾——逻辑 schema 等价、物理列序不还原；真实演进库里这体现为「列的 ordinal 位置不是稳定契约」。
- 该漂移对生成桩零影响（见 §5，相对顺序未变、生成确定性）。

## 5. 生成桩回归（raw/20-21 逐字）

- 跑法（快照脚本实况裁决）：scaffold-models.mjs `createRequire` 硬编码 sibling `../saas-identity-platform-nextjs` 借 pg 驱动——scratch 副本放 `verify-b/run/saas-identity-platform-go`（**禁改写快照正本**），造 sibling 目录 `verify-b/run/saas-identity-platform-nextjs`（package.json + `node_modules` junction 指真仓 node_modules，零 npm install 零案例仓写入）。
- 护栏语义：脚本尾部 git 漂移护栏（生成区 vs git HEAD diff+untracked）——scratch 内 `git init` + tag 原态 commit（`30e637749b330648c3da6a0b1b439eaed9de2522`）后跑，**护栏 exit 0「OK — 生成区与 HEAD 一致」**=再生成件与提交的 tag 原态逐字节同。
- 三方字节对拍（tag blob ↔ 快照实件 ↔ scratch 再生成件）：**ENTITY_MATCH 12/12**，sys_user.go sha256=`8959295f…` 全链一致。
- 回归输入=§4 的 S5 态演练库（含 6 样本行）——证明：样本数据与列序漂移均不影响 DB-First 反推生成，entity 稳定字节幂等成立。

## 6. 差异读数与写作口径（如实登记）

1. **exec 前提勘误候 planner**：「saas 仓手写 SQL 迁移序列」不成立——saas-go/lab-go 绑定仓全历史零 SQL 零 migrations；三次演进真源=shared 仓 drizzle/（schema SSOT 单一真源，ADR-0025）。正文锚 shared tag v0.3.9-20260924（version-lock 无 shared 条目=扩权登记候 planner，编排层已裁决）。
2. 迁移重放工具面双态：家族入口=migrate-db.mjs（drizzle-kit 整包+`__drizzle_migrations` tracking+ensureExtensions preamble）；本臂逐语句引擎为实录粒度取舍。正文若写「逐迁移 apply 输出」引本臂 raw；若写「家族工具面」引 migrate-db.mjs 头注与 drizzle.config.ts（PG_* env 契约）。
3. **回滚形态=手工逆序（drizzle 无 down 段）**——正文「回滚演练」段按此写，禁写「迁移自带回滚脚本」。回滚正确性证据=S2↔S4 IDENTICAL + 数据保全 IDENTICAL。
4. 真实演进史三则（raw/migrations 逐字在案，正文可引）：① 0000 内 2026-09-13 注释=uk_oauth_client_id 从 UNIQUE INDEX 换 CONSTRAINT 的 replay 必炸修复（42830）；② 0001 整文件 no-op=演进位保留史（journal 不删条目）；③ 0002 加列失败锁定字段（failed_attempts/locked_until）=登录安全演进的最小迁移形态。
5. 列序漂移判例（§4）：DROP→重加列 ordinal 不还原，逻辑等价物理不还原——「回滚后 schema 与迁移前逐字段一致」的严谨表述应限定「表/列/约束面」；列 ordinal 位置非稳定契约。
6. uuid-ossp 前置（§1）=「迁移文件不自带 CREATE EXTENSION」家族事实，正文写「从零重建库」时须带此步，禁省略。

## 7. 纪律自检

- 隔离库唯一=本机 127.0.0.1:54321/x029_ch017_verify；共享 PG 零连接（全程无 100.79.128.25 触点）。
- 案例仓工作树零触达：shared/go 两仓全程仅 git 只读对象操作；shared-baseline/saas-baseline-b 快照只读（生成桩写入面在 verify-b/run/ scratch 副本）。
- 劣化零复现：全程无写盘劣化征兆，无需触发第三次试跑条款。
- 实测读数逐字非约数（语句数/时长/行数/sha256 全实录）。
- 收口：本臂零常驻进程零端口占用（pg 客户端即连即断；junction 为目录链接非进程）；隔离库保留挂账批末清理（同 ch001-016 口径）。

## 8. 交付与挂账

- 交付：`lab/ch017/verify-b/`（ch017_drill.mjs + schema_diff.mjs + seed_sample.sql + rollback_0002.sql + results.json + schema-diff/S0-S5 七件 + raw/ 编号件 15+3 迁移抽取件）+ `lab/ch017/receipt-b.md` + 双快照（saas-baseline-b 152 件 / shared-baseline 105 件）。
- 挂账：① 隔离库 x029_ch017_verify 清理（批末，编排层）；② exec migration_tooling note 勘误 + fn note 勘误（候 planner，与 A 臂挂账同批）；③ version-lock 扩权登记 shared 条目（候 planner）；④ scratch 副本 verify-b/run/ 不入库（含 junction 与 .git，盘上留存可复现，重媒体/临时区口径）。
