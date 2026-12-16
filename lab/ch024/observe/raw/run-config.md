# ch024 observe 复跑配置（逐条命令，2026-12-17 实测通过）

前置：本机 go（实测 go1.27.3，模块版本对齐 baseline go1.26.0 工具链）；隔离 PG 实例 `127.0.0.1:54321`（postgres/postgres）在跑；以下 `$OBS` = observe 工程根（本文件所在目录的上一级）。

## 0. 构建与单测（离线）

```bash
cd "$OBS"
GOFLAGS=-mod=readonly GOPROXY=off go build ./...
GOPROXY=off go vet ./...
GOPROXY=off go test ./...
```

## 1. 编译 baseline 真服与两个工具（快照目录禁 -mod=mod，二进制落 _work 不污染快照）

```bash
BL="$OBS/../saas-baseline"
cd "$BL" && GOFLAGS=-mod=readonly GOPROXY=off go build -o "$OBS/_work/saas-server.exe" ./cmd/server
cd "$OBS" && GOPROXY=off go build -o "$OBS/_work/seeddb.exe" ./cmd/seeddb
GOPROXY=off go build -o "$OBS/_work/drilld.exe" ./cmd/drilld
```

## 2. 隔离库准备（只准 x029_ch024_verify@127.0.0.1:54321；幂等，可反复重置）

```bash
"$OBS/_work/seeddb.exe"
# 行为：确认库存在（缺失 CREATE）→ DROP 全表 → AutoMigrate 11 表 → 固定键双租户种子
# 输出 JSON：user_id=c2400000-…-0001 / tenant_a=…0002(甲组订单租户) / tenant_b=…0003(乙组库存租户) / client=ch024-console
```

## 3. 起 baseline 真服（State1 载体）

```bash
cd "$OBS/_work" && \
SERVER_PORT=5111 \
DATABASE_URL="postgresql://postgres:postgres@127.0.0.1:54321/x029_ch024_verify" \
JWT_SIGNING_KEY="dev-key-32-bytes-minimum-length!" \
JWT_ISSUER=saas-identity-platform \
JWT_AUDIENCE=saas-identity-platform-clients \
JWT_TTL_SECONDS=3600 \
SAAS_CORS_ALLOWED_ORIGINS="http://localhost:5101" \
./saas-server.exe > "$OBS/raw/out-server-baseline.txt" 2>&1 &
curl -s http://127.0.0.1:5111/health   # {"ok":true,"mode":"go"}
```

## 4. State1 直连演练序列（无字段日志态）

```bash
bash "$OBS/run_state.sh" http://127.0.0.1:5111 state1 "$OBS/raw"
grep -c tenant_id "$OBS/raw/out-server-baseline.txt"   # 实测 0（日志仅 listening 一行）
```

## 5. 起观测代理 + State2（slog 结构化态）

```bash
cd "$OBS/_work" && ./drilld.exe > "$OBS/raw/out-slog.jsonl" 2>&1 &
curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:5214/health   # 200
bash "$OBS/run_state.sh" http://127.0.0.1:5214 state2 "$OBS/raw"
```

## 6. 检索读数（原值见 raw/out-grep-evidence.txt）

```bash
grep '"path":"/api/v1/me/menus"' "$OBS/raw/out-slog.jsonl" | grep "c2400000-0000-4000-8000-000000000002"   # 报障请求定位：命中 1 行
grep '"path":"/api/v1/me/menus"' "$OBS/raw/out-slog.jsonl" | grep "c2400000-0000-4000-8000-000000000003"   # 新 token 侧：命中 1 行
grep ed958d6ce9b6992f "$OBS/raw/out-slog.jsonl"   # request_id ↔ 响应头 X-Request-Id 对账
```

## 7. pprof 取证（形态 A 独立回环端口 5213）

```bash
curl -s http://127.0.0.1:5213/debug/pprof/                       # profile 列表
curl -s "http://127.0.0.1:5213/debug/pprof/goroutine?debug=1" > "$OBS/raw/out-pprof-goroutine.txt"
curl -s "http://127.0.0.1:5213/debug/pprof/heap" -o "$OBS/raw/heap.prof"
go tool pprof -top -nodecount=5 "$OBS/raw/heap.prof" > "$OBS/raw/out-pprof-heap-top.txt"
```

## 8. 收尾

```bash
# 停 drilld 与 saas-server（kill 后台任务）；演练 token 文件为临时产物，可删
```
