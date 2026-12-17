# loadprof — ch028 GOMAXPROCS 压测定参实测工程

对应书稿：xr-know-029 chapter-028「部署拓扑与进程模型」B 臂备料实测。

## 组成

- `main.go` — Go 自写并发压测器（ab/hey 不在盘上）：`loadprof.exe -url URL -c 并发 -d 时长 -token JWT`，输出一行 JSON（qps/avg_ms/total/errors/status）
- `seed_db.py` — 幂等建隔离库 `x029_ch028_verify` @ `127.0.0.1:54321`，灌 saas-identity-platform-shared drizzle 0000+0002 schema + 最小种子（bench 用户/client/20 租户/membership）
- `extract_token.py` — login 响体取 accessToken（兼容 camelize/snake 双键）
- `bench_run.sh` — 四档驱动：GOMAXPROCS={1,2,4,默认}，每档起 saas 服务(SERVER_PORT=5111 进程直起)→/health 逐字记录→login 取 token→/health(c=50,5s)与 GET /api/v1/admin/tenants?pageSize=10(c=20,5s)各 3 轮
- `bench-raw/` — 逐轮原始读数（.gitignore 排除，不入库）

## 复现

```bash
C:/ProgramData/anaconda3/python.exe seed_db.py   # 须带 psycopg2 的解释器
go build -o loadprof.exe .
# saas 服务 exe：cd xr-code-suite/output/saas-identity-platform-go && go build -o <本目录>/server.exe ./cmd/server
bash bench_run.sh
```

读数口径与完整数据见 `receipt-b1.md`（本目录副本）；正式 receipt 在
`xr-know-029/chapters/_work/receipts-ch028/receipt-b1.md`（临时区不入库）。

纪律：本机压测=相对比较非生产绝对吞吐；宿主无 Docker 全程进程直起；隔离库只准 127.0.0.1:54321。
