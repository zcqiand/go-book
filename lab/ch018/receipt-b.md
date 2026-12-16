# ch018 实测回执 B 臂：I03 Set 写路径 N+1 复现与根治压测对照全程实录（隔离库 live）

- 日期：2026-12-16
- 执行：coder 实测臂 B（快照抽取→隔离库迁移重放→四跳 seed→A 臂改锚后矩阵实测：I03 N+1 基线/根治两路线/规避形态参照，全程 raw 逐字实录）
- 快照根：`code/go-book/lab/ch018/`（saas-baseline-b = go 仓 tag v0.2.6-20261215 快照，B 臂独立重建；迁移件=shared tag v0.3.9-20260924 逐件 git show 抽取；A 臂 saas-baseline/ 零触达）
- 案例仓工作树零触达（仅 `git rev-parse` / `git ls-tree` / `git show` / `git archive` 只读对象）；共享 PG（100.79.128.25）零触达；快照目录零改写零构建
- 本回执唯一事实源（live 面）；静态裁决真源=receipt-a.md（A 臂），两臂互补不互代
- **结论：全绿。复现矩阵六实现语句条数断言全 PASS（113/7/6/4/2/4）、写路径语义等价全 PASS；N+1 基线 113 条 avg 24670.450µs vs 预载根治 7 条 3566.662µs vs 手写批量 6 条 3423.448µs vs 规避形态参照 I08 4 条 1029.780µs / I02 2 条 300.054µs。**

## 0. 隔离库与迁移重放

1. 双快照独立重建+对拍（verify_snapshot_b.py，ch017 工艺沿用）：`git -c core.autocrlf=false archive`（lessons/coder.md 第 9 条口径）抽 saas@v0.2.6-20261215 → **152/152 TREE-MATCH**；12 件 entity blob **12/12 MATCH**；3 件迁移 SQL（shared@v0.3.9-20260924 `git show` 逐件抽取）sha256 **3/3 MATCH**（0000=d0f5c07f… / 0001=9397ef19… / 0002=99e3b632…，与 ch017 回执三方一致）。
2. 隔离库 `x029_ch018_verify`（本机 PG 127.0.0.1:54321，postgres/postgres）——**新建成功**（pre-verified 此前不存在：首连即 `DB created`，raw/02）；共享 PG 零连接。
3. uuid-ossp 前置步实录：`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"` **OK 16ms**（迁移文件不自带，家族 ensureExtensions 同款 preamble）。
4. 三迁移逐语句重放（raw/02 逐字）：0000_target_ddl **58/58 OK**、0001_colorful_sugar_man **1 SKIP（纯注释 no-op）**、0002_typical_reaper **2/2 OK**。踩坑实录（本臂首跑）：迁移 0000 的 ADD CONSTRAINT 段不带 IF NOT EXISTS（非全幂等），带库重放第二遍即撞 42P07——据此新增 `-mode dropdb`（断连+DROP），重放一律回到空库单一起点；该事实与 ch017「迁移即演进史」素材互补（drizzle 迁移只保证从零 replay 幂等，不保证对已应用库重复 apply 幂等）。

## 1. seed（四跳关联样本，固定 UUID 家族）

- 规模（卡面口径 + A 臂改锚追加）：oauth_client 1 / **tenant 3**（acme 主样本 + beta/gamma 两空租户）/ sys_user 3 / **tenant_member 5**（alice×3 租户 + bob/carol×t1）/ sys_role 9（按成员独占：alice@t1→r01-03，bob→r04-06，carol→r07-09）/ tenant_member_role 9 / sys_menu 54（每角色独占 6 条）/ sys_role_menu 54。
- 行数验收（raw/03 逐字）：`1/3/3/5/9/9/54/54` 全对；四跳闭环核验 `SELECT count(*) ...WHERE m.user_id=alice AND m.tenant_id=t1` = **18（expect 3×6）**。
- 逐条 INSERT 实录：GORM Info logger 全量打印，**138 条 INSERT** 逐字在 raw/03。固定 UUID 全应用侧生成（不用 DEFAULT uuid_generate_v4()），关联键在 seed 与查询两侧可静态推演。
- 踩坑实录（首跑 raw 未保留，修复后重跑为 raw/03）：生成桩无 autoCreateTime/零值跳过，GORM Create 把零值字段全量入参，`Id=""` 撞 `22P02 invalid input syntax for type uuid`——修复=Id/时间戳/状态位全部显式赋值（已注释进 migrate_seed.go）；教训已追加 lessons/coder.md 候编排查。

## 2. N+1 复现读数（主样本：I03 Set 写路径）

- **形态锚（A 臂改锚裁决照录）**：exec「一条菜单树查询发了上百条 SQL」与两个绑定 fn（I08 恒 4 条分段 Pluck / I02 List 恒 2 条）实况不符（勘误候 planner）；真 N+1 现状=**I03 Set 写路径**（tenant_role_menus_service.go，非绑定 fn）：locate→锁行→删不在集→**逐行 COUNT+CREATE 循环**→touch→回读。源段逐字提取在 raw/14（script 提取禁手抄）。
- 复现形态按快照实码逐字镜像（bench.go runSetN1）：请求集=全 54 菜单（与 seed menuID 同源公式）；每轮测前 `DELETE FROM sys_role_menu WHERE role_id=r01` 复位（计时段外），保证「全 54 缺失→2N 循环」恒发生、轮间同一起点。
- 语句条数计数手段（方法登记）：**GORM logger Trace 逐条计数**——依 gorm v1.31.2 源码核实（module cache 内 Verify）：Create/Update/Delete/Query/Raw/Exec 全经 processor.Execute 调 Logger.Trace 恰一次，事务 Begin/Commit 不经 Trace；每轮条数断言（113≠实测值即中止）。
- **读数（raw/10 + results.json，warmup=5，runs=50）**：语句条数 **113**（断言 PASS；=1 locate+1 锁行+1 删不在集+54×(COUNT+CREATE)+1 touch+1 回读）；**avg=24670.450µs（24670450ns）**；写行结果语义验收 PASS（授权集==请求集 54 条升序逐位相等+updated_at 已 touch）。首轮 113 条语句逐字清单在 raw/12。

## 3. 根治两路线读数（改造对象=I03 N+1 形态；外层语义与基线逐字一致）

| 路线 | 形态 | 语句条数 | avg 耗时 | 语义验收 |
|---|---|---|---|---|
| ①预载批量（Preload 概念的写路径落地） | 逐行 COUNT×54 → 1 次「预载既有授权集」（SELECT WHERE menu_id IN 请求集）+ GORM 批量补插（教学片段级，如实标注：仓内 Set 无此形态） | **7**（断言 PASS） | **3566.662µs（3566662ns）** | PASS（授权集==请求集） |
| ②手写批量 upsert（仓内零 Joins 命中→同属教学片段级） | 逐行循环 → 1 条 `INSERT..VALUES 多行 ON CONFLICT DO NOTHING`（54 行×2 列=108 占位符，幂等与 count+create 等价） | **6**（断言 PASS） | **3423.448µs（3423448ns）** | PASS（授权集==请求集） |

- 等价性说明（正文口径）：两路线保留 locate/锁行/删不在集/touch/回读全部外层语义，仅把「N 次逐行探活+逐行插入」换成「一次集合探活+一次批量写入」——**写行结果一致**（两条路线 verifyGrants 逐位相等验收 PASS），差异只在语句条数与往返次数。

## 4. 压测对照表（四列；warmup=5 + runs=50，avg 口径，median/P95 禁引）

| | SQL 语句条数 | avg 耗时 | 样本量（实测轮×每轮语句） |
|---|---|---|---|
| I03 N+1 基线（Set 逐行 count+create） | **113** | **24670.450µs** | 50 轮×113 条（另 5 轮热身） |
| 预载批量根治 | **7** | **3566.662µs** | 50 轮×7 条（另 5 轮热身） |
| 手写批量 upsert 根治 | **6** | **3423.448µs** | 50 轮×6 条（另 5 轮热身） |
| 规避形态参照（I08 恒 4 条 / I02 恒 2 条） | **4 / 2** | **1029.780µs / 300.054µs** | 各 50 轮×4/2 条（另 5 轮热身） |

- 前后倍数（实测直除，全精度）：语句条数 113/7=**16.142857142857142**、113/6=**18.833333333333332**、113/4=**28.25**；耗时 24670.450/3566.662=**6.916957648355802**倍、24670.450/3423.448=**7.206316555706411**倍、对 I08 **23.957010235195867**倍、对 I02 **82.22003372726243**倍、对 ListMyTenants **42.04292151222239**倍。
- 稳定性重复轮（raw/11，同参数）：基线 avg 21707.200µs、预载 5914.262µs、手写 5565.562µs——耗时倍数在轮间漂移（重复轮 3.67x/3.90x vs 主轮 6.92x/7.21x），**语句条数维度（113→7/6→4/2）跨轮恒定**；对照表以主轮为准，重复轮作稳定性证据如实并列。写作口径建议：条数倍数作硬结论，耗时倍数只作量级表述（本机单实例 ms 级抖动内）。
- 对照样本 ListMyTenants（1+N，非主线）：**1+3=4 条**，avg **586.792µs**（members 1 条 + 每成员 role_ids 1 条×3 membership）。

## 5. 纪律自检

- 隔离库唯一=本机 127.0.0.1:54321/x029_ch018_verify；共享 PG 零连接；前章 x029_ch0XX_verify 库零触碰。
- 案例仓工作树零触达；快照目录零改写零构建（verify 工程独立 go.mod，gorm.io/gorm v1.31.2 + driver/postgres v1.6.3 全走本机 module cache，版本与 version-lock tech_stack 一致）。
- heredoc 转义坑两连击实锤（lessons/coder.md 第 7 条既录）：python 补丁经 heredoc 注入 `\n` 被实体化断 Go 字符串——改 chr(92) 绕开后修复；全程无第三次劣化。
- 实测读数全逐字非约数；median/P95 零引用；实录面零手抄（raw 全部命令/SQL 由程序或 script 提取产出）。
- 计数正则类风险零发生（计数走 logger Trace+逐轮断言，非正则）；lessons 第 10 条口径遵守。
- 收口：零常驻进程（每命令即连即断）；隔离库保留挂账批末清理（编排层）。

## 6. 偏差与挂账

1. **exec 前提勘误（A 臂已提，B 臂实测面确认）**：「一条菜单树查询发了上百条 SQL」与两个绑定 fn 实况不符——真形态=I03 Set 写路径（≈2N 逐行循环，非绑定 fn）+ListMyTenants 1+N（非绑定 fn）；I08/I02 为仓内已规避形态。候 planner 勘误 exec `dopamine_hook`/`code_requirements` 措辞。
2. 首跑 seed 失败件 raw 未保留（修复后重跑覆盖 raw/03）——失败事实与修复以回执 §1+源码注释留痕；lesson 候登记。
3. 迁移 0000 非全幂等（ADD CONSTRAINT 无 IF NOT EXISTS）→ 本臂新增 dropdb 前置纪律；写作面若讲「重放」须带「从零空库起点」限定。
4. 挂账：① 隔离库 x029_ch018_verify 清理（批末，编排层）；② results JSON 的 repeat 轮数字以 results.json 为准（raw/11 与其同源）；③ case-anchor-report.md 登记段（本臂后置交付，见该文件「ch018 实测形态读数登记（B 臂）」段）；④ go-book 仓 ch018 commit（ch018 标记本臂交付件 198 件，push 禁；hash 见臂回报）。
