# receipt-b2 · ch029 修复实录①③（alloc 侧两笔）+ 复测复画像（B 臂 · 第二阶段之一）

日期: 2026-12-18（执行 02:52-03:10 CST）
项目: xr-know-029 chapter-029「性能压测与 pprof 调优」
性质: 修复实录主锚——瓶颈候选①splitSegments 与③Camelize 两笔 alloc 侧修复+行为等价验证+同参复测+复画像。候选②GetMyMenus（B3 臂）与④menuNode（记读数事实不修）本卡不动。
三线交底: tag `v0.2.6-20261215` → 基线压测 @ `25e13b4`（receipt-b1）→ 画像态 @ `5b64e26`（+pprof patch）→ **修复① @ `ecc62d5`** → **修复③ @ `204dc06`**（本 receipt 全部复测/复画像出自 204dc06 构建）

## 1. 修复① splitSegments（saas 仓 commit `ecc62d5`）

### diff 全文（internal/impl/auth/jwt.go）

```diff
@@ -11,6 +11,7 @@ import (
 	"fmt"
 	"os"
 	"strconv"
+	"strings"
 	"time"
 )
@@ -126,18 +127,12 @@ func Verify(token string) (map[string]any, error) {
 	return claims, nil
 }
+// splitSegments 按 '.' 切 token 三段。旧实现逐 rune append 拼 []rune 再转 string，
+// 每次验签三段各一次 rune 切片扩张+转换（ch029 pprof 实测本函数 alloc_space 101.10MB flat，
+// 本仓源码单项最大）；标准库 strings.Split 语义逐点等价（'.' 只以单字节出现在合法 UTF-8 中）：
+// 空串→[""]、段数恒 ≥1、尾点→空尾段，Verify 的 len!=3 判定不受扰。
 func splitSegments(tok string) []string {
-	segs := []string{}
-	cur := []rune{}
-	for _, r := range tok {
-		if r == '.' {
-			segs = append(segs, string(cur))
-			cur = []rune{}
-			continue
-		}
-		cur = append(cur, r)
-	}
-	return append(segs, string(cur))
+	return strings.Split(tok, ".")
 }
```

语义等价论证（逐行读原实现后落笔，非猜测重写）：原实现对任意输入串按 '.' 切段、段数恒 ≥1（空串→`[""]`）、尾点产出空尾段；`strings.Split` 对以上每一边界行为逐点相同（'.' 在合法 UTF-8 中只以单字节出现，rune 迭代与字节迭代的切点一致）。**已知残余差异（如实交底）**：含非法 UTF-8 字节的垃圾 token，原实现会把坏字节循环改写为 U+FFFD 再切段，strings.Split 保留原字节——两者都落在 base64 解码失败→401 同一出口，仅错误文本里的字节偏移可能不同；压测/生产路径 token 全 ASCII，不复现此差异。

### 行为等价验证（同 token/同请求，响应逐字节 diff）

工装: `lab/ch029/loadprof2/resp_diff.sh`（捕获）+ `compare_resp.py`（比对）。捕获面 11 文件：双 login 响体（易变字段 accessToken/refreshToken 归一化后全字段比对+token 形状比对）、list 200（admin token）、menus 200（norm token）、create 400、unauth 401、badseg2/badseg4/badb64/badsig/algnone 五条验签错误路径。**prefix（5b64e26 构建）vs fix1（ecc62d5 构建）: 11/11 等价**；prefix 发行 token 对 fix1 构建同样有效（同 JWT_SIGNING_KEY），受保护端点 200 即验签路径全通过。

### test 结论

`go test ./...` 全量绿（9 包 ok，基线红名单=无）。commit: **`ecc62d5`**（jwt.go + CHANGELOG 记账一条，零夹带）。

## 2. 修复③ Camelize/camelKey（saas 仓 commit `204dc06`）

### diff 全文（internal/impl/render/camel.go）

```diff
@@ -10,6 +10,8 @@ import (
 	"encoding/json"
 	"net/http"
 	"strings"
+	"sync"
+	"sync/atomic"
 )
@@ -41,7 +43,36 @@ func Camelize(v any) any {
 	}
 }
+// camelKeyCache — camelKey 记忆化缓存（ch029 修复实录③）。camelKey 是纯函数（同输入恒同输出），
+// 键空间=service 层 map 字面量与 DTO 的固定 snake 键集合（有限集，无用户可控键路径），可安全缓存；
+// 护栏=总量 camelKeyCacheMax 封顶（超限只算不存，防动态路径意外混入任意键撑爆内存）。
+// pprof 实测 Camelize alloc cum 132.55MB，其中 camelKey 的 Split+ToUpper+Builder 分配为主，
+// 缓存后同键仅首次计算；map 重建本身是「不修改入参、丢 nil 键」契约的一部分，不在此消。
+var (
+	camelKeyCache     sync.Map // map[string]string（string→string）
+	camelKeyCacheSize atomic.Int64
+)
+
+const camelKeyCacheMax = 8192
+
 func camelKey(k string) string {
+	if c, ok := camelKeyCache.Load(k); ok {
+		return c.(string)
+	}
+	if !strings.Contains(k, "_") {
+		// 无下划线键旧实现 Builder 拼接结果与原串逐字节相同（i==0 原样写出），直返原串零分配
+		return k
+	}
+	c := camelKeyCompute(k)
+	if camelKeyCacheSize.Load() < camelKeyCacheMax {
+		if _, loaded := camelKeyCache.LoadOrStore(k, c); !loaded {
+			camelKeyCacheSize.Add(1)
+		}
+	}
+	return c
+}
+
+func camelKeyCompute(k string) string {
 	parts := strings.Split(k, "_")
 	var b strings.Builder
（camelKeyCompute 函数体=原 camelKey 函数体逐字未动，原逻辑上移为纯计算函数）
```

设计口径：缓存的是 **camelKey 纯函数结果**（卡面钦定方向），不是 Camelize 输出——Camelize「返回新值/不修改入参/丢 nil 键」的契约要求 map 重建，属契约内不可消。失效语义：无失效（纯函数+键空间有限+值恒定）；护栏：总量 8192 封顶，超限退化为直算不缓存（无用户可控键路径，纯防御）。无下划线键快路径直返原串（旧实现 Builder 拼接结果与原串逐字节相同，零分配）。

### 行为等价验证

**prefix（5b64e26）vs fix3（204dc06 构建，含①③两笔）: 11/11 等价**（同上 11 文件口径；menus 响应体逐字节等价同时证明 Camelize 输出形状未变）。

### test 结论

`go test ./...` 全量绿（render 包既有 4 测试含 TestCamelizeDropsNilKeys/TestCamelizeNestedAndSlice/TestCamelizeScalarsPassthrough/TestWriteJSONCamelizesAndSetsHeader 全过）。commit: **`204dc06`**（camel.go + CHANGELOG 记账一条，零夹带）。

## 3. 复测：三端点 × 3 轮（与 receipt-b1 §3 并排；同参同口径：隔离库 220 行种子态、GOMAXPROCS 默认、c/d 同值、逐请求延迟采样 nearest-rank 实算）

重灌种子记档：复压前 `seed_db.py` 幂等 drop 重建+灌 220 租户（receipt-b1 §7 记档的 create 基线 11,848 行 load-t-* 已随 drop 清除）；两笔行为等价捕获只产生 login token 行不写租户行，列表复压时库态=220 行种子态，与基线可比。

### M00.F01.I01 租户列表（GET, c=20, 5s, 220 租户种子）

| 轮 | total | QPS | avg ms | P50 | P95 | P99 | 基线 QPS（对照） |
|---|---|---|---|---|---|---|---|
| r1 | 5736 | 1147.2 | 17.54 | 0.52 | 162.78 | 307.36 | 524.4 |
| r2 | 2516 | 503.2 | 40.14 | 1.27 | 279.04 | 442.35 | 642.8 |
| r3 | 4023 | 804.6 | 25.38 | 1.11 | 190.29 | 317.38 | 840.6 |
| **avg** | — | **818.3** | **27.69** | **0.97** | **210.70** | **355.70** | **669.3** |

### M00.F01.I02 创建租户（POST, c=10, 5s，写入型，-n0 互斥区间同基线）

| 轮 | total | QPS | avg ms | P50 | P95 | P99 | 基线 QPS（对照） |
|---|---|---|---|---|---|---|---|
| r1 | 4108 | 821.6 | 12.23 | 1.69 | 80.38 | 192.44 | 856.8 |
| r2 | 5158 | 1031.6 | 9.72 | 1.65 | 78.98 | 189.71 | 974.6 |
| r3 | 4311 | 862.2 | 11.73 | 1.66 | 77.74 | 239.52 | 538.2 |
| **avg** | — | **905.1** | **11.23** | **1.67** | **79.03** | **207.22** | **789.9** |

### M04.F04.I08 当前用户有效菜单（GET, c=20, 5s, 多跳 join）

| 轮 | total | QPS | avg ms | P50 | P95 | P99 | 基线 QPS（对照） |
|---|---|---|---|---|---|---|---|
| r1 | 4279 | 855.8 | 23.65 | 1.03 | 193.03 | 368.70 | 626.4 |
| r2 | 3701 | 740.2 | 27.24 | 1.03 | 190.25 | 380.00 | 288.0 |
| r3 | 3250 | 650.0 | 31.25 | 1.70 | 202.62 | 351.51 | 795.2 |
| **avg** | — | **748.7** | **27.38** | **1.25** | **195.30** | **366.73** | **569.9** |

### 读数事实（如实交底，不下过头结论）

- **吞吐**：三端点 avg QPS 全面上行（list +22%、create +15%、menus +31%）；avg 延迟同步下行。方向与 alloc 侧修复一致，但本机 loadgen 与服务同机竞争（receipt-b1 §7 已记档噪声带：menus 轮间 QPS 288-795、本复测 list 轮间 503-1147），单轮波动大于端点间差异，数字按 receipt-b1 同口径只作相对比较。
- **尾部**：list P95/P99 均值高于基线（210.70/355.70 vs 186.18/306.22）——两笔修复目标是分配不触 DB 往返，尾部延迟第一现场仍是 gorm SLOW SQL/DB 往返（receipt-b1 §6.6），该上浮落在轮间波动带内，不作修复效果断言。create/menus 尾部均值下降（79.03/195.30 vs 99.72/245.01）同理不作断言。
- 9/9 轮全 200 零错误。

## 4. 复画像：cpu+heap 重采（负载=menus c=20 同 receipt-b1）

采集: server（204dc06 构建）起服→benchuser login→menus c=20 d=45s 负载（**38712 请求 QPS 860.3 零错误全 200**；基线画像期 26346 请求 QPS 585.5）→期间 cpu profile 30s+heap 快照。产物: `profiles/cpu_menus.pprof`(83,537B)、`profiles/heap.pprof`(29,501B)（gitignore 不入库）；读数归档 `bench-raw/pprof-tops-b2.txt`+`pprof-tops-b2-supplement.txt`。

### 三函数 alloc 前后对比（B1 基线=profiles-b1/heap.pprof @ 26346 请求；B2=本轮 @ 38712 请求；总量 B1 1.04GB / B2 1.32GB，**每请求归一化**为可比口径）

| 函数 | 口径 | B1 基线 | B2 复测 | 每请求归一化 | 降幅 |
|---|---|---|---|---|---|
| **splitSegments** | alloc_space | **101.10MB flat**（9.51%） | **~1MB cum**（0.074%，全部在 strings.Split 内部行） | 3.84KB→0.026KB/req | **−99.3%** |
| splitSegments | alloc_objects | 447,812（3.70%） | 21,846（0.13%） | 17.0→0.56/req | **−96.7%** |
| **camelKey** | alloc_space | 18MB cum（1.69%） | **0**（-list 空=函数已无分配点） | 0.68→0 | **−100%** |
| camelKey | alloc_objects | 1,048,590（8.66%） | **0** | 39.8→0 | **−100%** |
| **Camelize** | alloc_space cum | 132.55MB（12.47%，含 camelKey 18MB） | 221.10MB（16.35%，camelKey=0） | 5.03KB→5.71KB/req | 字节持平（±噪声带） |
| Camelize | alloc_objects cum | 2,645,213（21.84%，含 camelKey） | 1,901,667（11.48%） | 100.4→49.1/req | **−51%** |
| 全进程合计 | alloc_space | 1.04GB | 1.32GB | 40.4KB→34.9KB/req | **−13.5%** |
| GetMyMenus（候选②未修，对照位） | alloc_space cum | 737.24MB（69.34%） | 1018.41MB（75.29%） | 27.98→26.31KB/req | −6%（未修，占比升因其他项缩） |
| GetMyMenus | CPU cum | 42.41% | 44.69% | — | 同域持平（预期，②不在本卡） |
| inuse_space | 总驻留 | 7.2MB | 6.7MB | — | 无泄漏信号（两态同判） |

### 判读（只陈述读数事实）

- **修复①判读**：splitSegments 每请求 17 次对象分配→0.56 次（残余=strings.Split 内部的 []string/段串分配，3 段 token 段串必要分配），分配字节 −99.3%——热路径分配基本清零，读数干净无歧义。
- **修复③判读**：camelKey 函数对象分配**清零**（记忆化+快路径）；Camelize 全链（含 camelKey）每请求**对象数 −51%**——每键 4 类小对象（Split 切片/ToUpper 串/Builder 缓冲/结果串）消失，只余首次冷算。**每请求分配字节持平**是结构性的：字节数大头=map 重建（「不修改入参、丢 nil 键」契约内），被消的小字符串本就只占 B1 总量 1.69%——本笔收益形态=GC 扫描对象数下降（alloc_objects −51%），不是字节下降，正文叙述按此口径，禁写成「内存减半」。
- heap profile 逐行（line-level）读数两态间有 ±30% 级漂移（512KB 采样统计+两构建内联差异），函数级（ROUTINE）总额可靠，行级不比；上表全部函数级口径。
- CPU flat 大头仍在 runtime（cgocall 10.53s 28.83%/semasleep/osyield——Windows 网络栈+调度底噪，receipt-b1 §6.5 同形态），本仓代码 flat 无一进 CPU top15——形态未变。

## 5. limitation 交底

- **修复态=204dc06 工作树，非冻结 tag**：两笔修复已独立 commit（ecc62d5/204dc06）+ CHANGELOG 记账，未打 tag、未 push（内部 commit 允许 push 禁令遵守）；tag/回滚口径由编排层定。
- **每请求归一化假设**：以负载期请求总数归一，默认两态每请求工作集相同（menus 响应体逐字节等价实证成立）；login/health 等零星请求占比可忽略。
- **本机压测=相对比较**（承 receipt-b1 §7 第一条）：单宿主 loadgen 同机竞争，吞吐/延迟数字禁当绝对值引用；轮间波动带内不下修复效果断言，效果断言只落 pprof 函数级读数（−99%/−100%/−51% 均为超噪信号）。
- **尾部延迟上浮未断言**：list P95/P99 均值高于基线，落轮间波动带内且第一现场在 DB 侧，与两笔 alloc 修复无机理关联，如实记档不断言。
- **候选②④未动**：GetMyMenus 四跳四查（B3 臂）与 menuNode（记事实不修）读数已并列上表供 B3 接续；本 receipt 不含其修复。
- 行为等价验证覆盖面：三端点 200/400 形状+五条验签错误路径+login 响体（随机字段归一化）；未覆盖=写路径 200 响体逐字节比（含服务端 UUID/时间戳天然不可逐字节比，以 create 400+list DTO 形状覆盖其 Camelize 面）。
- 复测顺序：等价捕获（不写租户行）→列表压（220 行态）→创建压（写 load-t-2xxxxx 起 13,577 行）→菜单压→画像，列表读数与基线同为 220 行种子态可比；创建轮后续复跑需重灌种子（承 receipt-b1 §7）。

## 6. 产物清单

- 本 receipt: `chapters/_work/receipts-ch029/receipt-b2.md`（临时区不入库）；go-book 内副本: `lab/ch029/loadprof2/receipt-b2.md`
- saas 仓修复 commit: ① `ecc62d5`（perf(auth) splitSegments→strings.Split）③ `204dc06`（perf(render) camelKey 记忆化缓存）——各带 CHANGELOG [Unreleased] 记账一条，零夹带，未 push
- 新工装（入库 go-book 仓）: `lab/ch029/loadprof2/resp_diff.sh`（响应捕获）+ `compare_resp.py`（归一化比对）+ 本 receipt 副本；`.gitignore` 增补 `resp-prefix/ resp-fix1/ resp-fix3/`（捕获证据可由脚本再生，不入库）
- 基线原始件保全: `bench-raw-b1/`、`profiles-b1/`（receipt-b1 引用的原始件改名存档，未覆盖）；本阶段原始件在 `bench-raw/`（逐轮 JSON+login_prof+server log+pprof-tops-b2.txt 252 行+supplement）、`profiles/`（2 份 .pprof）、`resp-prefix/ resp-fix1/ resp-fix3/`（11 文件×3 态，不入库）
- 隔离库: `x029_ch029_verify` @ 127.0.0.1:54321（现态=220 种子行+13,577 行 load-t-100001 起写入行，-n0 基址 100000/200000/300000 互斥区间，可随时 drop 重建）
