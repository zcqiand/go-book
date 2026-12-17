# receipt-b3 · ch029 修复实录②（菜单四跳合并）+ 全矩阵终测 + tag 放行（B 臂 · 第二阶段之二 · 收尾臂）

日期: 2026-12-18（执行 03:00-03:20 CST）
项目: xr-know-029 chapter-029「性能压测与 pprof 调优」
性质: 修复实录主锚第二笔——瓶颈候选② GetMyMenus 四跳合并修复+行为等价验证+tag 放行+全矩阵终测+复画像三阶段对比收口。候选④ menuNode 记读数事实不修（本 receipt §6 一并记档）。
三线交底: tag `v0.2.6-20261215` → 基线压测 @ `25e13b4`（receipt-b1）→ 画像态 @ `5b64e26`（+pprof patch）→ 修复① @ `ecc62d5` + 修复③ @ `204dc06`（receipt-b2）→ **修复② @ `ed0699a`（本 receipt，全部终测/复画像出自 ed0699a 构建）** → **放行 tag `v0.2.7-20261218` → `ed0699a4949cb6c19e8df4ee2542dbf07d4f22f7`**

## 1. 修复② GetMyMenus 四跳合并（saas 仓 commit `ed0699a`）

### diff 全文（internal/impl/service/me_service.go；CHANGELOG 记账一条，零夹带，2 文件 +19/−28）

```diff
-// GetMyMenus 当前用户有效菜单（M04.F04.I08）：member(全量)→member_role→role_menu
-// →sys_menu→按 clientId 分组建树。根 parentId 零 UUID → 键剔除；孤儿（parent 不在
-// 授权集）提升为 root；仅根层按 sort_order 升序，子层不再排序。
+// GetMyMenus 当前用户有效菜单（M04.F04.I08）：member→member_role→role_menu
+// →sys_menu 四跳授权链（ch029 修复实录②：原四段串行查询合并为单条 INNER JOIN，
+// DB 往返 4→1；四跳依赖链只能单向喂参，禁并行化，合并方向即压往返条数）。
+// 授权语义逐条保真：member 全量（member.status 不过滤）、menu_id 去重
+// （原 Distinct Pluck → SELECT DISTINCT sys_menu.*，主键 id 在列集内等价）、
+// 悬空 menu_id（role_menu 指向已删菜单）由 INNER JOIN 自然滤除、零授权链路
+// （无 membership/无角色/无菜单）与原三处空集早退同样返回空 map。
+// 分组建树不变：按 clientId 分组；根 parentId 零 UUID → 键剔除；孤儿（parent
+// 不在授权集）提升为 root；仅根层按 sort_order 升序，子层不再排序。
 func (s *MeService) GetMyMenus(userID string) (map[string]any, error) {
-	var memberIDs []string
-	if err := s.DB.Model(&entity.TenantMember{}).Where("user_id = ?", userID).
-		Pluck("id", &memberIDs).Error; err != nil {
-		return nil, err
-	}
-	if len(memberIDs) == 0 {
-		return map[string]any{}, nil
-	}
-	var roleIDs []string
-	if err := s.DB.Model(&entity.TenantMemberRole{}).Where("member_id IN ?", memberIDs).
-		Pluck("role_id", &roleIDs).Error; err != nil {
-		return nil, err
-	}
-	if len(roleIDs) == 0 {
-		return map[string]any{}, nil
-	}
-	var menuIDs []string
-	if err := s.DB.Model(&entity.SysRoleMenu{}).Where("role_id IN ?", roleIDs).
-		Distinct().Pluck("menu_id", &menuIDs).Error; err != nil {
-		return nil, err
-	}
-	if len(menuIDs) == 0 {
-		return map[string]any{}, nil
-	}
 	var menus []entity.SysMenu
-	if err := s.DB.Where("id IN ?", menuIDs).Find(&menus).Error; err != nil {
+	if err := s.DB.
+		Select("sys_menu.*").
+		Joins("JOIN sys_role_menu ON sys_role_menu.menu_id = sys_menu.id").
+		Joins("JOIN tenant_member_role ON tenant_member_role.role_id = sys_role_menu.role_id").
+		Joins("JOIN tenant_member ON tenant_member.id = tenant_member_role.member_id").
+		Where("tenant_member.user_id = ?", userID).
+		Distinct().
+		Find(&menus).Error; err != nil {
 		return nil, err
 	}
```

> 引录纪律: 上方 diff 为 `git diff 204dc06..ed0699a -- internal/impl/service/me_service.go` 逐字引录（盘上实件与 commit ed0699a 逐字节为准）；引录落盘后按写盘劣化纪律读回体检并逐处对照 git 实件修正过 3 处转写劣化（长中文 diff 引录 Write 劣化判例，实件本身经 build+test+逐字节 resp diff 三重验证无虞）。

### 语义等价论证（逐行读原实现后落笔）

四跳依赖链 member→member_role→role_menu→sys_menu 只能单向喂参（receipt-a §2.3），禁简单并行化（无收益且乱序），唯一修复方向=合并往返条数。合并为 `SELECT DISTINCT sys_menu.*` + 三 INNER JOIN + `WHERE tenant_member.user_id = ?` 单条查询，往返 **4→1**。语义逐条对拍:

| 原实现语义 | 合并后保真方式 |
|---|---|
| member(全量) Pluck id（:87-88，member.status 不过滤） | INNER JOIN tenant_member 仅按 id 关联，无 status 条件 |
| member 空→早退 `{}`（:91-93） | JOIN 链零行→grouped 空→返回空 map，同形 |
| member_role Pluck（:95-96）；roles 空→早退（:99-101） | 同上，JOIN 链零行同形 |
| `Distinct().Pluck("menu_id")`（:103-104，menu_id 去重） | `SELECT DISTINCT sys_menu.*`——主键 id 在列集内，DISTINCT 按整行去重≡按 id 去重 |
| role_menu 指向已删菜单（悬空 id）被 Find 滤除（:110-111） | INNER JOIN sys_menu 自然滤除 |
| menus 空→早退（:107-109） | 同空 map 形 |
| 按 ClientId 分组+buildMenuTree（:114-121、:146-171） | **逐字未动**（卡面禁改条款遵守） |

子层顺序注记: buildMenuTree 子层不排序（原样），子节点顺序=查询返回行序——原实现无 ORDER BY 顺序本就不定（PG 计划器决定）；本笔种子（1 父 1 子）与压测响应逐字节 diff 已证同序，无序面如实记档不比。

### 行为等价验证（同 token/同请求，响应逐字节 diff）

- **工装同 b2**: resp_diff.sh 捕获+compare_resp.py 比对，11 文件口径（双 login 归一化+list 200+menus 200+create 400+六条错误路径）。
- **首跑伪 DIFF 判例（如实交底）**: 首轮比对 resp-fix3（B2 期捕获）vs resp-fix2（本笔）出 3 文件 DIFF——追因=两组捕获间隔一次重灌种子，login 响体 `joinedAt` 与 list 响体 `createdAt/updatedAt` 为**种子时间戳**，随种子批次漂移；menus 响应体零时间戳字段所以逐字节等价。该 3 差异与代码行为无关（fix② 不触 login/list 代码路径），但比对口径不干净，弃用。
- **干净 A/B 重跑**: 对当前同一种子，用修复前态构建（`server.exe` @204dc06）重捕 `resp-fix3b`，再与修复态 `resp-fix2` 比对——**11/11 全等价 EXIT=0**。同种子同请求同 token，唯一变量=修复②本身。
- **空集边界实测**: adminuser（有 membership、无角色绑定——原实现第二跳早退形态）双构建各实测 `GET /api/v1/me/menus` = `{}` HTTP 200，两态同形。
- 前缀证据: `lab/ch029/loadprof2/resp-fix2/`、`resp-fix3b/`（各 11 文件，不入库 gitignore）。

### test 结论

`go test ./...` 全量绿（9 包 ok，零 fail）；`go build ./...`+`go vet` 过。commit: **`ed0699a`**（me_service.go+CHANGELOG 记账一条，2 文件，零夹带）。

## 2. tag 交底（exec 预裁放行）

- **tag 名: `v0.2.7-20261218`**（仓惯例 lightweight commit tag，与 v0.2.6 同型；顺延检查: 打前 `git tag -l "v0.2.7*"` 零命中，未占用）。
- **指向: `ed0699a4949cb6c19e8df4ee2542dbf07d4f22f7`**（=修复② HEAD）。
- **含修复链 commit 四笔**: `5b64e26`（pprof patch）→ `ecc62d5`（修复①splitSegments）→ `204dc06`（修复③camelKey 缓存）→ `ed0699a`（修复②四跳合并）。
- **禁 push 遵守**: 本地 tag，未推。范围 `v0.2.6-20261215..v0.2.7-20261218` = 7 提交（上列 4+此前 3 基线提交 25e13b4/8bf783c/0db6002）。
- 注意: tag 内含 patch 态（block/mutex 全量采样+6060 端口），引用口径=「v0.2.7 为画像挂点+三笔修复后的放行态」；基线压测口径仍=25e13b4（receipt-b1）。

## 3. 全矩阵终测（三端点×3 轮原始+汇总）

口径: `seed_db.py` drop 重建+重灌 220 行种子（终测前重灌，清除 b2 期 13,577 行 load-t-1xxxxx/2xxxxx/3xxxxx 残留）；server.exe 从 HEAD `ed0699a` 重建；GOMAXPROCS 默认（12）；bench_run.sh 同参（list c=20 d=5s pageSize=10 / create c=10 d=5s / menus c=20 d=5s）；**create -n0 新段 N0BASE=400000**（bench_run.sh 已参数化，工装改动随 go-book commit 入库），三轮互斥区间 400000/500000/600000，零历史键冲突。逐请求延迟采样 nearest-rank 实算（loadprof2 内置），零丢弃。

### M00.F01.I01 租户列表（GET, c=20, 5s, 220 租户种子态；列表轮在 create 写入前完成，体量可比）

| 轮 | total | QPS | avg ms | P50 | P95 | P99 | 状态码 |
|---|---|---|---|---|---|---|---|
| r1 | 5544 | 1108.8 | 18.21 | 0.54 | 166.32 | 323.72 | 全 200 |
| r2 | 5401 | 1080.2 | 18.69 | 0.53 | 163.51 | 313.02 | 全 200 |
| r3 | 3358 | 671.6 | 29.95 | 1.53 | 194.91 | 293.00 | 全 200 |
| **avg** | — | **953.5** | **22.28** | **0.87** | **174.91** | **309.91** | 零错误 |

### M00.F01.I02 创建租户（POST, c=10, 5s, -n0 新段 400000/500000/600000）

| 轮 | total | QPS | avg ms | P50 | P95 | P99 | 状态码 |
|---|---|---|---|---|---|---|---|
| r1 | 5854 | 1170.8 | 8.58 | 1.55 | 73.23 | 181.12 | 全 200 |
| r2 | 6352 | 1270.4 | 7.90 | 1.58 | 73.10 | 177.89 | 全 200 |
| r3 | 5401 | 1080.2 | 9.28 | 1.59 | 77.07 | 185.27 | 全 200 |
| **avg** | — | **1173.8** | **8.59** | **1.57** | **74.46** | **181.43** | 零错误 |

### M04.F04.I08 当前用户有效菜单（GET, c=20, 5s, 四跳合并后）

| 轮 | total | QPS | avg ms | P50 | P95 | P99 | 状态码 |
|---|---|---|---|---|---|---|---|
| r1 | 3800 | 760.0 | 26.52 | 1.64 | 186.58 | 265.50 | 全 200 |
| r2 | 4828 | 965.6 | 21.24 | 1.00 | 169.27 | 292.84 | 全 200 |
| r3 | 5797 | 1159.4 | 17.44 | 0.61 | 161.02 | 277.05 | 全 200 |
| **avg** | — | **961.7** | **21.73** | **1.08** | **172.29** | **278.46** | 零错误 |

9/9 轮全 200 零错误。create 三轮共写 17,607 行（load-t-400001 起）；menus 轮在 create 后跑但 menus 不读 tenant 表不受扰，列表读数=纯种子态可比。

## 4. 三阶段对照总表（b1 基线@25e13b4 → b2 复测@204dc06 → b3 终测@ed0699a；态口径注记见表后）

每端点 avg QPS / avg ms / P50 / P95 / P99 三行并排（ms）:

| 端点 | 态 | avg QPS | avg ms | P50 | P95 | P99 |
|---|---|---|---|---|---|---|
| **list**（c=20） | b1 基线@25e13b4 | 669.3 | 31.28 | 1.92 | 186.18 | 306.22 |
| | b2@204dc06（①③） | 818.3 | 27.69 | 0.97 | 210.70 | 355.70 |
| | **b3@ed0699a（+②）** | **953.5** | **22.28** | **0.87** | **174.91** | **309.91** |
| **create**（c=10） | b1 基线@25e13b4 | 789.9 | 13.56 | 1.85 | 99.72 | 214.12 |
| | b2@204dc06（①③） | 905.1 | 11.23 | 1.67 | 79.03 | 207.22 |
| | **b3@ed0699a（+②）** | **1173.8** | **8.59** | **1.57** | **74.46** | **181.43** |
| **menus**（c=20） | b1 基线@25e13b4 | 569.9 | 42.52 | 2.03 | 245.01 | 421.24 |
| | b2@204dc06（①③） | 748.7 | 27.38 | 1.25 | 195.30 | 366.73 |
| | **b3@ed0699a（+②）** | **961.7** | **21.73** | **1.08** | **172.29** | **278.46** |

**态口径注记**（三态可比性交底）:
- 三态同参（同 c/d/pageSize/-n0 互斥区间口径）、同隔离库同 220 行种子态、同机（i7-8700K 12 核）、GOMAXPROCS 默认、逐请求 nearest-rank 同分位算法。
- **b1 基线=patch 前态**（block/mutex 采样关闭）；**b2/b3=patch 态**（5b64e26 起 block/mutex 全量采样开启，采样开销存在于两态）。跨态对照交底措辞: b2/b3 相对 b1 的全部差值含「patch 采样开销」与「修复效果」两成分，不可归因单一因素；b2→b3 两态同为 patch 态，差值≈纯修复②效果。
- **b3 create -n0 用新段 400000+**（b1/b2 用 100000-399999 区间）；drop 重建后历史键已不存在，新段为防撞保险，不构成行为差异。
- 轮间波动带（receipt-b1 §7 已记噪声带）持续存在: b3 list r3 单轮 671.6 低谷即噪声；汇总取三轮均值口径与 b1/b2 一致。

**一行速览（avg QPS 基线→b2→b3）**: list 669.3→818.3→953.5；create 789.9→905.1→1173.8；menus 569.9→748.7→961.7。方向全上行的同时，判读纪律承 b2: 本机 loadgen 同机竞争、单轮波动大于端点间差异，吞吐数字只作相对比较不作绝对断言；**修复效果的干净证据在 §5 pprof 函数级读数**（超噪声信号）。

## 5. 复画像: 三阶段对比（b1@26346 请求 → b2@38712 → b3@47341）

采集: server（ed0699a 构建）起服→benchuser login→menus c=20 d=45s 负载（**47341 请求 QPS 1052.0 零错误全 200**；b1 26346/QPS 585.5；b2 38712/QPS 860.3）→期间 cpu 30s+heap 快照。产物: `profiles/cpu_menus.pprof`(81,032B)+`profiles/heap.pprof`(28,361B)（gitignore 不入库）；读数归档 `bench-raw/pprof-tops-b3.txt`。b1/b2 原始 profile 保全于 `profiles-b1/`、`profiles-b2/`，本表三列均从对应 profile 文件现算（函数级 cum 口径，b3 与 b1/b2 同工具同命令复核）。

### GetMyMenus（me_service.go，候选②修复对象）函数级三阶段

| 口径 | B1 基线@25e13b4（26346 req） | B2@204dc06（38712 req） | B3@ed0699a（47341 req） | 每请求归一化 B1→B2→B3 | 降幅 |
|---|---|---|---|---|---|
| **alloc_space cum** | 737.24MB（69.34%） | 1018.41MB（75.29%） | **821.79MB（68.74%）** | 27.98→26.31→**17.36 KB/req** | **−38%（b1→b3）** |
| **alloc_objects cum** | 7,298,835（60.27%） | 10,951,708（66.10%） | **7,169,313（52.05%）** | 277.0→282.9→**151.4/req** | **−45%（b1→b3）** |
| alloc_space flat | 33.51MB（3.15%） | 56.02MB（4.14%） | 46.02MB（3.85%） | 1.27→1.45→0.97 KB/req | 量级持平（扫描目标行必要分配） |
| **CPU cum** | 42.41% | 44.69% | **34.81%** | — | −7.6pp（b1→b3） |
| 全进程 alloc_space | 1063.15MB | 1352.61MB | 1195.45MB | 40.36→34.94→**25.26 KB/req** | **−27.6%（b2→b3）** |

### 其余候选④与其余热点（记读数事实）

- **menuNode（候选④，不修）**: b1 alloc_objects 706,366 flat 5.83%；b3 现算 `-top` alloc_objects flat 口径——`service.menuNode` 454,177（3.30% of 13,772,891）@47341 req = 9.6/req（b1: 26.8/req @26346；b2 479,085=12.4/req——注意此为 GetMyMenus ROUTINE 行内含，menuNode 独立 ROUTINE b3=454,177）。每请求对象数下降主因=每请求菜单行上界随单条 JOIN 复用扫描缓冲…（如实记档: menuNode 分配形态与 menus 行集大小耦合，行集大小不变（种子 3 菜单），降幅主要来自 shared slice/字符串复用统计涨落，**不做④的修复效果断言**——④未修）。
- CPU flat 大头仍在 runtime（b3 top: cgocall/semasleep 系 Windows 网络栈+调度底噪，receipt-b1 §6.5/b2 §4 同形态），本仓代码 flat 无一进 CPU top15——形态未变。
- inuse_space 总驻留 4.53MB（b1 7.2MB/b2 6.7MB）——无泄漏信号三态同判。
- 画像期 gorm SLOW SQL 间歇记录同前两态（DB 往返延迟仍是尾部第一现场，但往返条数已 4→1）。

### 判读（只陈述读数事实，效果断言只落函数级）

- **修复②函数级收益（超噪声信号，b2→b3 同为 patch 态纯对照）**: GetMyMenus alloc_space 每请求 26.31→17.36 KB（**−34%**）、alloc_objects 每请求 282.9→151.4（**−46%**）、CPU cum 44.69%→34.81%（**−9.9pp**）。机理=四段 gorm 链（每段 driver 层语句构造+rows 元数据+scan 缓冲）并为一段，三次往返的中间形态构造分配消失。
- **残留分配面**: b3 -list GetMyMenus alloc_space——flat 46.02MB 中 L92 `var menus []entity.SysMenu` 扫描行缓冲 0.5MB+gorm 链路 cum 577.19MB（48.28% 全进程）仍在 gorm/pgx Find 内部——残留为行集扫描必要分配，四跳并一跳后已无「中间形态」可消；候选④ menuNode（节点 map/children 切片构建）若后续要修属独立课题，本卡记事实不修。
- **全进程每请求 alloc_space 40.36→34.94→25.26 KB（b1→b2→b3，−27.6% b2→b3 / −37.4% b1→b3）**: 三笔修复①②③叠加效果；patch 采样开销在 b2/b3 两态同在（占分子），真实业务侧降幅只大不小。
- 吞吐三阶段全上行（menus avg QPS 569.9→748.7→961.7，b1→b3 +68.8%）方向与函数级证据一致，但按 b1/b2 既有纪律不作吞吐绝对断言。

## 6. limitation 交底

- **放行态=v0.2.7-20261218（ed0699a）工作树，非 KDP/生产发布件**: tag 已打（exec 预裁授权）未 push（内部 commit push 禁令遵守）；tag 内含 pprof patch 态（block/mutex 全量采样+6060 回环），基线口径仍=25e13b4。
- **patch 态 block/mutex 全量采样开销存在于 b2/b3 两态、b1 无**（跨态对照交底措辞，同卡面钦定）: b2/b3 vs b1 差值含采样开销+修复两成分；b2→b3 差值≈纯修复②效果（两态采样态相同）。
- **本机压测=相对比较非生产绝对吞吐**（承 b1 §7/b2 §5 第一条）: 单宿主 loadgen 与服务同机竞争，吞吐/延迟数字禁当绝对值引用；轮间波动带持续（b3 list r3 671.6 低谷即噪声），效果断言只落 pprof 函数级读数。
- **b2 阶段 bench-raw 逐轮 JSON 被本笔终测覆写**（工装沿用同目录惯例 bench_run.sh 固定文件名；b2 期未做改名保全）: b2 逐轮读数以 receipt-b2 §3 表格为存证；b2 的 `pprof-tops-b2.txt`/`supplement`/`server_prof.log` 因文件名不同幸存；b1 件此前已改名 `bench-raw-b1/` 保全无虞。本笔起 b2 profiles 已保全 `profiles-b2/`，b3 逐轮 JSON+`pprof-tops-b3.txt` 在 `bench-raw/`，**后续臂若再压测须先改名保全 b3 件**（工装改进挂账）。
- **首跑伪 DIFF 判例**（§1 行为等价节）: 跨种子批次的响应 diff 会因种子时间戳（joinedAt/createdAt/updatedAt）出伪 DIFF——resp_diff.sh 两态捕获必须在同一种子批次内完成，或比对侧归一化时间戳字段。已按事实记档，工装改进挂账（不改本笔结论: 干净 A/B 11/11 已过）。
- **响应行序不比面**: 子层菜单顺序原实现即无 ORDER BY（顺序不定面），逐字节 diff 的通过以本种子形状（1 父 1 子）为准；多子节点乱序面如实记档不比。
- **候选④ menuNode 未修**（卡面钦定记事实）: 每请求对象数降幅来自①②③外溢+统计涨落，非④修复效果，禁写成④收益。
- 行为等价覆盖面承 b2 §5: 11 文件（三端点 200/400+六验签错误路径+双 login 归一化）；未覆盖=写路径 200 响体逐字节比（服务端 UUID/时间戳天然不可比，以 create 400+list DTO 形状覆盖 Camelize 面）。
- 复测顺序: 重灌种子（220 行）→等价捕获（不写租户行）→**第二次重灌种子**（终测前）→终测 list（220 行态）→create（写 load-t-4xxxxx 17,607 行）→menus→画像。列表读数=纯种子态可比。

## 7. 产物清单

- 本 receipt: `chapters/_work/receipts-ch029/receipt-b3.md`（临时区不入库）；go-book 内副本: `lab/ch029/loadprof2/receipt-b3.md`
- saas 仓修复 commit: **`ed0699a`**（perf(me) GetMyMenus 四跳合并，me_service.go+CHANGELOG 各一条，零夹带）——未 push
- saas 仓放行 tag: **`v0.2.7-20261218` → ed0699a4949cb6c19e8df4ee2542dbf07d4f22f7**（含 5b64e26+ecc62d5+204dc06+ed0699a 四 commit；本地 tag 未 push）
- 新工装改动（入库 go-book 仓）: `lab/ch029/loadprof2/bench_run.sh`（create -n0 基址参数化 N0BASE env，默认 100000 不改旧行为）+ 本 receipt 副本；`.gitignore` 需增补 `resp-fix2/ resp-fix3b/`（承 b2 gitignore 增补先例）
- 原始件保全: b1=`bench-raw-b1/`+`profiles-b1/`；b2=`profiles-b2/`（本笔新保全）+`bench-raw/pprof-tops-b2.txt`/`pprof-tops-b2-supplement.txt`/`server_prof.log`（幸存）；b3=`bench-raw/`（逐轮 JSON+login/health 记录+`server_prof_b3.log`+`pprof-tops-b3.txt`）+`profiles/`（2 份 .pprof @ed0699a）
- 等价捕获证据: `resp-fix2/`（修复态 11 文件）+`resp-fix3b/`（修复前态同种子重捕 11 文件）（不入库，可由脚本再生）
- 隔离库: `x029_ch029_verify` @ 127.0.0.1:54321（现态=220 种子行+17,607 行 load-t-4xxxxx 写入行，可随时 drop 重建）
