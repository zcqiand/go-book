# receipt-b1 · ch028 GOMAXPROCS 压测定参实测（B 臂）

日期: 2026-12-18（压测执行 02:11-02:13 CST）
项目: xr-know-029 chapter-028「部署拓扑与进程模型」

## 1. 环境口径

- CPU: Intel(R) Core(TM) i7-8700K CPU @ 3.70GHz，12 逻辑核（NUMBER_OF_PROCESSORS=12）
- 内存: 31.9 GB
- Go: 服务仓 go.mod `go 1.26.0`；工具链 go1.27.3 windows/amd64（build 与运行均此链）
- 服务: saas-identity-platform-go @ commit `25e13b4`（工作树干净）；进程直起单实例（无容器，宿主无 Docker 纪律）
- GOMAXPROCS 口径: 档位 {1, 2, 4, 默认}；默认=环境变量 unset，Go 1.26.0 container-aware 语义下本机无 cgroup CPU 配额 → 默认=宿主全核 12
- DB: 本机便携 PG `127.0.0.1:54321`（postgres/postgres），隔离库 `x029_ch028_verify`（12 表；schema=saas-identity-platform-shared/drizzle 0000+0002）；共享/远程 PG 零触碰
- 种子: bench 用户 1（password=`plain:` 前缀直等，家族 dev 种子约定）+ oauth_client 1 + 租户 20（分页有真实行）+ tenant_member 1
- 压测工具: Go 自写 loadgen（`loadprof.exe`，ab/hey 盘上均无）；keep-alive HTTP/1.1，统计全请求延迟算术平均

## 2. 命令全录（可复现）

工程: `D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch028\loadprof\`

```bash
# ① 建库+种子（幂等 drop 再建）
C:/ProgramData/anaconda3/python.exe seed_db.py
# ② build
go build -o loadprof.exe .                    # 压测器
cd saas-identity-platform-go && go build -o <loadprof>/server.exe ./cmd/server
# ③ 四档压测驱动（每档：起服务→/health 记录→login 取 token→两端点各 3 轮→kill）
bash bench_run.sh
```

服务 env（bench_run.sh 内注入）: `SERVER_PORT=5111`、`DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54321/x029_ch028_verify`、`JWT_SIGNING_KEY=dev-key-32-bytes-minimum-length!`、`JWT_ISSUER=saas-identity-platform`、`JWT_AUDIENCE=saas-identity-platform-clients`、`JWT_TTL_SECONDS=3600`、`SAAS_CORS_ALLOWED_ORIGINS=http://localhost:5101`、`GOMAXPROCS=<档位|unset>`

取 token 命令（每档起服后执行）:
```bash
curl -s -X POST -H 'Content-Type: application/json' \
  -d '{"username":"benchuser","password":"Passw0rd!23","clientId":"bench-client"}' \
  http://127.0.0.1:5111/api/v1/auth/login
# 响体键 camelize：取 .accessToken 为后续 Bearer token
```

压测参数（四档间严格同参）:
- /health: `-c 50 -d 5s`，3 轮
- GET /api/v1/admin/tenants?page=1&pageSize=10: `-c 20 -d 5s -token <上一步 token>`，3 轮（JWT 必需端点中选定的最轻读端点：契约 security=None 但实现走 authOrStop Bearer 守卫 + tenants 分页查询）

## 3. /health 200 实测记录（逐字）

每档起服后首 curl 逐字（四档相同）:

```
{"ok":true,"mode":"go"}
HTTP_CODE=200
```

## 4. worker 参数化盘点结论

双仓（saas-identity-platform-go / lab-management-system-go）全量 grep `worker|Worker|WORKER`（排除 _test）**零命中**：无 worker 数参数化实件（config/env/flag 均无 goroutine 池参数）。**本章压测只压 GOMAXPROCS 维度。**

## 5. 数据表（每档每轮原始 + avg；正文口径只收 avg QPS 与 avg 延迟）

### GET /health（c=50, d=5s）

| GOMAXPROCS | r1 QPS | r2 QPS | r3 QPS | avg QPS | avg 延迟 ms |
|---|---|---|---|---|---|
| 1 | 23871.2 | 23540.2 | 23739.0 | **23716.8** | **2.10** |
| 2 | 44717.8 | 43365.6 | 43830.2 | **43971.2** | **1.11** |
| 4 | 64495.4 | 66729.8 | 63339.0 | **64854.7** | **0.71** |
| 默认(12) | 57595.4 | 53461.8 | 57913.2 | **56323.5** | **0.82** |

每轮 avg_ms 原值: g1=[2.084,2.116,2.097] g2=[1.097,1.129,1.114] g4=[0.715,0.690,0.728] gdef=[0.804,0.865,0.803]
每轮 total 原值(请求数): g1=[119356,117701,118695] g2=[223589,216828,219151] g4=[322477,333649,316695] gdef=[287977,267309,289566]
错误数: 全档 0；状态码: 全 200。

### GET /api/v1/admin/tenants?page=1&pageSize=10（c=20, d=5s, Bearer token）

| GOMAXPROCS | r1 QPS | r2 QPS | r3 QPS | avg QPS | avg 延迟 ms |
|---|---|---|---|---|---|
| 1 | 349.6 | 287.2 | 560.2 | **399.0** | **54.82** |
| 2 | 359.8 | 402.8 | 366.4 | **376.3** | **53.77** |
| 4 | 478.8 | 336.2 | 296.6 | **370.5** | **57.04** |
| 默认(12) | 566.4 | 580.6 | 537.2 | **561.4** | **36.04** |

每轮 avg_ms 原值: g1=[57.728,70.709,36.031] g2=[56.143,50.035,55.143] g4=[42.384,60.063,68.674] gdef=[35.675,34.817,37.633]
每轮 total 原值: g1=[1748,1436,2801] g2=[1799,2014,1832] g4=[2394,1681,1483] gdef=[2832,2903,2686]
错误数: 全档 0；状态码: 全 200。

原始逐轮 JSON: `lab/ch028/loadprof/bench-raw/<档>_<端点>_r<N>.json` + `health_<档>.txt` + `login_<档>.json` + `server_<档>.log`（bench-raw/ 为产物不入库）。

## 6. 观察与 limitation 交底

- **/health 纯 CPU 路径**: QPS 随 GOMAXPROCS 近线性爬升（1→2→4 约 23.7k→44.0k→64.9k），默认档 56.3k 略低于 4 核档——12 核调度开销在无 DB 纯回显场景出现回落，属正常非对称。
- **轻业务端点（触 PG）**: g1-g4 档延迟 36-70ms 高波动且 QPS 基本持平（399/376/370），瓶颈在数据库串行化不在 CPU 并行度；默认档 561 QPS/36ms 明显占优。g1 档 server log 出现 gorm SLOW SQL(>=200ms) 记录，与轮内波动互证。
- **本机压测=相对比较非生产绝对吞吐**: 单宿主 loadgen 与服务同机竞争 CPU/网卡回环，数字只用于档间相对比较与正文定性叙述，禁当绝对吞吐引用。
- 压测期间宿主有常规后台进程（非独占机），未做 CPU 亲和绑定——档间同参，相对序可信，绝对值有噪声。
- median/P95 未采（loadgen 只算术平均）；按纪律 median/P95 不入正文口径。

## 7. 产物清单

- 本 receipt: `chapters/_work/receipts-ch028/receipt-b1.md`（临时区不入库）；go-book 内副本: `lab/ch028/loadprof/receipt-b1.md`
- 验证工程（入库）: `code/go-book/lab/ch028/loadprof/`（go.mod/main.go/seed_db.py/extract_token.py/bench_run.sh/.gitignore/README.md）
- 隔离库: `x029_ch028_verify` @ 127.0.0.1:54321（用后保留，可随时 drop 重建）
