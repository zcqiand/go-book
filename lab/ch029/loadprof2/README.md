# loadprof2 — ch029 P95/P99 基线压测 + pprof 画像采集工程

对应章节: xr-know-029 chapter-029「性能压测与 pprof 调优」（独有素材主锚）
被测对象: `xr-code-suite/output/saas-identity-platform-go` @ `25e13b4` + ch029 pprof patch（patch 见 saas 仓 CHANGELOG「ch029 画像采集」）
隔离库: `x029_ch029_verify` @ 127.0.0.1:54321（postgres/postgres；非冻结 tag 压测交底见 receipt）

## 文件

- `main.go` — 自写压测器：逐请求延迟采样，nearest-rank 实算 P50/P95/P99（禁估算），支持 POST `{N}` 唯一后缀模板
- `seed_db.py` — 建库灌种子：220 租户 + admin/普通用户 + 角色-菜单 join 链（幂等 drop 重建）
- `extract_token.py` — login 响体取 accessToken
- `bench_run.sh` — 基线驱动：进程直起 saas@5111（GOMAXPROCS 默认），三端点各 3 轮
- `profiles/` — pprof 采集产物（gitignore，不入库）
- `bench-raw/` — 逐轮原始 JSON（gitignore，不入库）

## 复现

```bash
C:/ProgramData/anaconda3/python.exe seed_db.py     # 建库+种子
go build -o loadprof2.exe .                        # 压测器
# server.exe 由 saas 仓构建: go build -o <本目录>/server.exe ./cmd/server
bash bench_run.sh                                  # 基线三端点×3 轮
```

端点与参数：租户列表 GET `/api/v1/admin/tenants?page=1&pageSize=10`（c=20, 5s, admin token）；创建租户 POST 同路径（c=10, 5s, admin token，`{N}` 唯一名）；当前用户有效菜单 GET `/api/v1/me/menus?clientId=bench-client`（c=20, 5s, 普通用户 token）。
pprof patch：saas 仓 `cmd/server/main.go` 独立回环监听 `127.0.0.1:6060`，采集命令见 receipt-b1。
