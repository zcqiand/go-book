# receipt-b1 · ch029 P95/P99 基线压测 + pprof 画像采集（B 臂 · 第一阶段）

日期: 2026-12-18（执行 02:36-02:52 CST）
项目: xr-know-029 chapter-029「性能压测与 pprof 调优」
性质: 独有素材主锚第一阶段（只测只采，不做修复；修复实录属第二阶段另行派单）

## 1. 环境口径

- CPU: Intel(R) Core(TM) i7-8700K CPU @ 3.70GHz，12 逻辑核（NUMBER_OF_PROCESSORS=12）
- 内存: 31.9 GB
- Go: 服务仓 go.mod `go 1.26.0`；工具链 go1.27.3 windows/amd64（build 与运行均此链）
- 服务: saas-identity-platform-go；进程直起单实例（宿主无 Docker 纪律，禁容器路线）
- **三线交底（非冻结 tag 压测）**: tag `v0.2.6-20261215` → 基线压测 @ `25e13b4`（tag 后 3 提交：8bf783c admin-tenants DTO status 回填、0db6002 oauth authorize 缺 scope 400、acd71a7 README 英文化；working tree clean 已核）→ 画像采集 @ `5b64e26`（25e13b4 + pprof patch 单 commit）
- DB: 本机便携 PG `127.0.0.1:54321`（postgres/postgres，PID 11096 在听），隔离库 `x029_ch029_verify`（全新建，勿复用 ch028 库；12 表；schema=saas-identity-platform-shared/drizzle 0000+0002）；共享 PG（100.79.128.25 等）零触碰
- 种子: 220 租户（≥200 卡面要求）+ admin 用户(adminuser)+普通用户(benchuser) 各 1（均带活跃 tenant_member——login 服务要求，缺行 FORBIDDEN）+ oauth_client 1 + 角色 1 + 菜单 3（含 1 子节点）+ 成员-角色/角色-菜单绑定；me/menus 多跳 join 真实数据
- GOMAXPROCS: 默认档（unset；Go 1.26.0 container-aware 语义本机无 cgroup 配额 → 12）

## 2. 命令全录（可复现）

工程: `D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch029\loadprof2\`

```bash
# ① 建库+种子（幂等 drop 再建）
C:/ProgramData/anaconda3/python.exe seed_db.py
# ② build（loadprof2=延迟采样压测器；server=saas 主程序）
go build -o loadprof2.exe .
cd xr-code-suite/output/saas-identity-platform-go && go build -o <loadprof2>/server.exe ./cmd/server
# ③ 基线压测（patch 前态 @25e13b4：起服→/health→双 login→三端点各 3 轮）
bash bench_run.sh
# ④ 打 pprof patch 后重编译 server.exe，起服验证
curl -s -w '\nHTTP_CODE=%{http_code}\n' "http://127.0.0.1:6060/debug/pprof/"   # → HTTP_CODE=200
# ⑤ 画像采集（menus 负载 c=20 d=45s 零错误全 200 期间）:
curl -s -o profiles/cpu_menus.pprof "http://127.0.0.1:6060/debug/pprof/profile?seconds=30"
curl -s -o profiles/heap.pprof   "http://127.0.0.1:6060/debug/pprof/heap"
curl -s -o profiles/block.pprof  "http://127.0.0.1:6060/debug/pprof/block"
curl -s -o profiles/mutex.pprof  "http://127.0.0.1:6060/debug/pprof/mutex"
# ⑥ 读数（4 类 profile × -top15；自有热点 -list）
go tool pprof -top -nodecount=15 profiles/cpu_menus.pprof
go tool pprof -top -cum -nodecount=15 profiles/cpu_menus.pprof
go tool pprof -top -nodecount=15 -sample_index=alloc_objects profiles/heap.pprof
go tool pprof -top -nodecount=15 -sample_index=alloc_space  profiles/heap.pprof
go tool pprof -top -nodecount=15 -sample_index=inuse_space  profiles/heap.pprof
go tool pprof -top -nodecount=15 profiles/block.pprof
go tool pprof -top -nodecount=15 profiles/mutex.pprof
go tool pprof -list 'auth.splitSegments' -sample_index=alloc_space profiles/heap.pprof
# （全部输出归档 bench-raw/pprof-tops.txt，453 行）
```

服务 env（bench_run.sh 内注入，同 ch028 receipt-b1 口径）: `SERVER_PORT=5111`、`DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54321/x029_ch029_verify`、`JWT_SIGNING_KEY=dev-key-32-bytes-minimum-length!`、`JWT_ISSUER=saas-identity-platform`、`JWT_AUDIENCE=saas-identity-platform-clients`、`JWT_TTL_SECONDS=3600`、`SAAS_CORS_ALLOWED_ORIGINS=http://localhost:5101`、`GOMAXPROCS=unset`（默认 12）

压测参数:
- M00.F01.I01 租户列表 GET `/api/v1/admin/tenants?page=1&pageSize=10` — c=20, d=5s, admin token, 3 轮（pageSize=10 与 ch028 同参可横比）
- M00.F01.I02 创建租户 POST `/api/v1/admin/tenants` — c=10, d=5s, admin token, 3 轮，body 模板 `{"tenantKey":"load-t-{N}","name":"Load Tenant {N}"}`，`-n0` 每轮互斥区间（r1/r2/r3 = 100000/200000/300000 起）做数据隔离
- M04.F04.I08 当前用户有效菜单 GET `/api/v1/me/menus?clientId=bench-client` — c=20, d=5s, 普通用户 token, 3 轮

## 3. 三端点 × 3 轮原始读数（逐请求延迟采样，nearest-rank 实算分位；非估算）

分位口径: 全样本升序排序取第 ceil(p·n) 个（下标 ceil(p·n)−1）；samples=参与排序的完整请求样本数（等于 total，零丢弃）。

### M00.F01.I01 租户列表（GET, c=20, 5s, 220 租户种子）

| 轮 | total | QPS | avg ms | P50 | P95 | P99 | 状态码 |
|---|---|---|---|---|---|---|---|
| r1 | 2622 | 524.4 | 38.49 | 2.21 | 196.29 | 382.60 | 全 200 |
| r2 | 3214 | 642.8 | 31.30 | 2.09 | 184.23 | 274.10 | 全 200 |
| r3 | 4203 | 840.6 | 24.06 | 1.45 | 178.00 | 261.96 | 全 200 |
| **avg** | — | **669.3** | **31.28** | **1.92** | **186.18** | **306.22** | 零错误 |

### M00.F01.I02 创建租户（POST, c=10, 5s，写入型）

| 轮 | total | QPS | avg ms | P50 | P95 | P99 | 状态码 |
|---|---|---|---|---|---|---|---|
| r1 | 4284 | 856.8 | 11.73 | 1.73 | 82.66 | 211.11 | 全 200 |
| r2 | 4873 | 974.6 | 10.32 | 1.70 | 82.42 | 195.63 | 全 200 |
| r3 | 2691 | 538.2 | 18.62 | 2.12 | 134.09 | 235.64 | 全 200 |
| **avg** | — | **789.9** | **13.56** | **1.85** | **99.72** | **214.12** | 零错误 |

> 工装事故记档（如实交底）: 首跑 create r2/r3 全量 500——压测器 `{N}` 序号每轮进程重启从 0 重数，撞 `uk_tenant_key` 唯一约束（SQLSTATE 23505，server.log 实录）。属压测工装跨轮数据隔离缺陷，非服务缺陷；已修（`-n0` 基址参数）并重跑三轮全 200。首跑原始件存证: `bench-raw/create_r{1,2,3}_seqclash500.json`。该事故本身可作正文素材（写入型端点压测必须唯一键隔离）。

### M04.F04.I08 当前用户有效菜单（GET, c=20, 5s, 多跳 join）

| 轮 | total | QPS | avg ms | P50 | P95 | P99 | 状态码 |
|---|---|---|---|---|---|---|---|
| r1 | 3132 | 626.4 | 32.17 | 1.98 | 218.86 | 336.33 | 全 200 |
| r2 | 1440 | 288.0 | 69.94 | 3.07 | 329.31 | 541.70 | 全 200 |
| r3 | 3976 | 795.2 | 25.44 | 1.03 | 186.85 | 385.71 | 全 200 |
| **avg** | — | **569.9** | **42.52** | **2.03** | **245.01** | **421.24** | 零错误 |

> 读数事实: 三端点 P50（1-3ms）与 P95（83-329ms）间落差两个数量级，尾部延迟呈重尾分布；菜单端点尾部最厚（P99 avg 421ms），且轮间波动最大（QPS 288-795）。压测期间 server log 间歇出现 gorm SLOW SQL 记录（承 ch028 同现象）。

## 4. pprof patch（单 commit @ saas 仓）

三线交底: tag `v0.2.6-20261215` → 基线 @ `25e13b4`（patch 前态，压测数字全部出自此态）→ 画像态 @ `5b64e26`（=25e13b4 + 本 patch）。
patch commit: `5b64e26`「chore(pprof): 最小 pprof 画像采集挂点——独立回环 127.0.0.1:6060 + block/mutex 采样显式开启（ch029 画像采集…）」，父提交 25e13b4，仅 `cmd/server/main.go`(+14 行) 与 `CHANGELOG.md`(+1 条)，零夹带。
patch 后 `/debug/pprof/` 实测 **HTTP_CODE=200**（逐字见 bench-raw 归档，profile 路由清单含 allocs/block/heap 等）。

### patch diff 全文（cmd/server/main.go；CHANGELOG 条目见 saas 仓 [Unreleased] 首条）

```diff
diff --git a/cmd/server/main.go b/cmd/server/main.go
index 902dccb..2c2e7d8 100644
--- a/cmd/server/main.go
+++ b/cmd/server/main.go
@@ -6,6 +6,9 @@ import (
 	"fmt"
 	"log"
 	"log/slog"
+	"net/http"
+	_ "net/http/pprof" // ch029 画像采集：handler 落 DefaultServeMux
+	"runtime"

 	"gorm.io/driver/postgres"
 	"gorm.io/gorm"
@@ -28,6 +31,17 @@ func main() {
 	if err != nil {
 		log.Fatalf("装配失败: 数据库连接不可用: %v", err)
 	}
+	// ch029 画像采集：pprof 独立回环端口，不触 API mux 面（route-parity 查表不受扰）。
+	// block/mutex 默认采样关闭（rate/fraction=0 采不到数），此处显式全量开启；
+	// 采样开销与 patch 态口径分立。
+	runtime.SetBlockProfileRate(1)
+	runtime.SetMutexProfileFraction(1)
+	go func() {
+		if err := http.ListenAndServe("127.0.0.1:6060", nil); err != nil {
+			log.Printf("pprof 监听退出: %v", err)
+		}
+	}()
+
 	// 绑全接口 ":port"（REQ-2026-002）：容器里绑 127.0.0.1 的话 host 端口映射
 	// 打不进容器回环，deploy 探针必 connection refused。ktor 先例：
 	// embeddedServer(Netty, port=…) 无 host 参数 = Netty 默认 0.0.0.0，dev/prod 同姿态。
```

### CHANGELOG 条目（记账确认）

saas 仓 `CHANGELOG.md` [Unreleased] 首条:「chore(pprof)：cmd/server 加最小 pprof 画像采集挂点（ch029 画像采集，xr-know-029 chapter-029 备料 B 臂）——独立回环端口 127.0.0.1:6060…仅画像用挂点，基线压测数字以 patch 前态为准（口径分立交底见 xr-know-029 receipt-b1）」。

## 5. profile 文件清单与 -top 摘录

文件（`lab/ch029/loadprof2/profiles/`，gitignore 不入库；采集期负载=menus c=20 全程零错误全 200，45s 共 26346 请求 QPS 585.5）:

| 文件 | 大小 | 说明 |
|---|---|---|
| cpu_menus.pprof | 79,518 B | CPU 30.04s（Duration 30.04s, Total samples=38.43s, 127.92%） |
| heap.pprof | 28,590 B | heap 快照（一份文件含 alloc_objects/alloc_space/inuse_* 全视图） |
| block.pprof | 8,804 B | block（SetBlockProfileRate(1) 全量采样态） |
| mutex.pprof | 32,633 B | mutex（SetMutexProfileFraction(1) 全量采样态） |

（-top15 全文 453 行归档 bench-raw/pprof-tops.txt；下为关键摘录）

**CPU flat Top5**: runtime.cgocall 9.28s 24.15% / runtime.semasleep 4.86s 12.65% / runtime.osyield.func1 4.14s 10.77% / runtime.preemptM 2.15s 5.59% / runtime.asyncPreempt 0.85s 2.21% —— 前 15 全为 runtime/框架内。
**CPU cum Top（本仓链路）**: http conn.serve 52.17% → withCORS.func1 48.04% → MeGetMyMenus wrapper 47.91% → (*Server).MeGetMyMenus 47.75% → **service.(*MeService).GetMyMenus 42.41%** → gorm processor.Execute 39.81% → database/sql QueryContext 29.77%。
**heap alloc_objects Top（本仓源码命中）**: service.menuNode 706,366 (5.83% flat) / MeService.GetMyMenus 535,882 (4.43% flat, cum 60.27%) / render.Camelize 242,149 (2.00% flat, cum 10.66%) / auth.splitSegments 447,812 (3.70% flat)；非本仓大头=reflect.unsafe_New 18.94%、pgx Rows.Next 5.10%。
**heap alloc_space Top（本仓源码命中）**: **auth.splitSegments 101.10MB flat（9.51%，jwt.go 逐 rune append 拼段）** / MeService.GetMyMenus cum 737.24MB (69.34%) / Camelize flat 36.52MB cum 132.55MB (12.47%) / menuNode 40.02MB；非本仓大头=pgx stmtcache.NewLRUCache 116.44MB（连接级缓存常驻）。
**heap inuse_space**: 总 7.2MB——服务内存驻留极小，无泄漏信号。
**block Top**: runtime.selectgo 30.03s 69.02% / sync.Cond.Wait 11.20s 25.73%——空闲等待形态（连接池取用/请求等待），非异常争用。
**mutex Top**: runtime.unlock 91.61%（runtime 内部锁）+ _LostContendedRuntimeLock 4.65% + sync.Mutex.Unlock 3.74%——大头在 runtime 自身，本仓代码无显著互斥热点。

**-list 逐行归因（本仓源码热点）**:
- `auth.splitSegments`（internal/impl/auth/jwt.go L129-141）: 101.10MB flat——L138 `cur = append(cur, r)` 91.60MB + L134 6MB：JWT 逐 rune append 拼三段，每请求 JWT 校验路径触发。
- `render.Camelize`（internal/impl/render/camel.go L16-42）: 132.55MB cum——L19 map 重建 29.01MB + L24 递归 54.02MB：响应键名转换全量重建 map。
- `MeService.GetMyMenus`（me_service.go L85-123）: alloc cum 737MB（69.34%）——四段 gorm Pluck/Find 链（L88/96/104/111），CPU cum 42.41% 同域；多跳 join 以 4 次独立往返实现。

## 6. 瓶颈候选初判（只陈述读数事实，不下修复结论；供修复阶段输入）

1. **JWT 校验路径的 splitSegments（auth/jwt.go）**: alloc_space 101.10MB flat（本仓源码单项最大 flat），每请求都过；-list 钉到 L138 rune append。落本仓源码。
2. **菜单端点四段串行查询链（me_service.go GetMyMenus）**: CPU cum 42.41% + alloc cum 69.34%，四次 DB 往返（Pluck×3+Find×1）串行；尾部延迟最厚（P99 avg 421ms）与此域重合。落本仓源码（查询组织方式），DB 往返部分与 gorm/pgx 框架行为耦合。
3. **响应键名 Camelize 全量 map 重建（render/camel.go）**: alloc cum 132.55MB，每响应触发。落本仓源码。
4. **菜单树构建 menuNode（me_service.go）**: alloc_objects 5.83% flat。落本仓源码。
5. **CPU flat 大头在 runtime（cgocall/semasleep/lock2 系 Windows 网络栈+调度底噪）**: 未列修复候选，记为环境形态；本仓代码 flat 无一进入 CPU top15。
6. **DB 层**: block/mutex 无本仓异常争用信号；inuse_space 7.2MB 无泄漏信号；gorm SLOW SQL 间歇记录与轮间波动互证，DB 往返延迟是尾部延迟的第一现场（非本仓代码 flat 主导）。

## 7. limitation 交底

- **本机压测=相对比较非生产绝对吞吐**: 单宿主 loadgen 与服务同机竞争 CPU/回环网卡，数字只用于端点间/章节间相对比较与正文定性叙述，禁当绝对吞吐引用。
- **patch 态与基线态分立**: 三端点基线数字全部出自 patch 前态 `25e13b4`；画像采集在 patch 态 `5b64e26` 进行（且 block/mutex 全量采样本身有开销）——两态数字不混用；画像态下 menus 负载 QPS 585.5（落在基线 menus 轮间波动带 288-795 内，未见 patch 显著扰动，但未做 A/B 断言）。
- **非冻结 tag 压测**: 25e13b4 = tag v0.2.6-20261215 后 3 提交（清单见 §1 三线交底），承 ch028 同口径。
- **写端点 DB 体量漂移**: create 三轮共写入 11,848 行租户（load-t-*），列表端点基线测量在其之前完成（220 行种子态）；若后续复跑列表需重新灌种子。
- 压测期间宿主有常规后台进程（非独占机），未做 CPU 亲和绑定——同参相对比较可信，绝对值有噪声（menus 轮间 QPS 288-795 波动即含此噪声）。

## 8. 产物清单

- 本 receipt: `chapters/_work/receipts-ch029/receipt-b1.md`（临时区不入库）；go-book 内副本: `lab/ch029/loadprof2/receipt-b1.md`
- 验证工程（入库）: `code/go-book/lab/ch029/loadprof2/`（main.go/go.mod/seed_db.py/extract_token.py/bench_run.sh/pprof-patch.diff/README.md/.gitignore）
- 产物（不入库，gitignore）: `bench-raw/`（逐轮 JSON+login/health 记录+server log+pprof-tops.txt 453 行）、`profiles/`（4 份 .pprof）
- saas 仓 patch commit: `5b64e26`（含 CHANGELOG 记账；push 禁令遵守，未推）
- 隔离库: `x029_ch029_verify` @ 127.0.0.1:54321（用后保留，可随时 drop 重建）
