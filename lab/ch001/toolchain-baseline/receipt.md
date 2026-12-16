# ch001 工具链三件套首跑耗时实测回执（2026-12-16）

## 环境摘要

- **Go**：go1.27.3 windows/amd64（非 pitch 预期的 1.26.x，实测以本版为准，未改动工具链）
- **GOPROXY**：`https://goproxy.cn,direct`（国内镜像，非默认值，任务卡镜像对照条件不触发）
- **GOMODCACHE**：`C:\Users\Administrator\go\pkg\mod`（预热态，依赖零下载，故 `go mod download` 近零耗时）
- **案例仓**：lab-management-system-go @ v0.2.6-20261210（HEAD b6b2d7f，工作树 clean，检出副本原仓零接触）
- **数据库**：本机 PG `127.0.0.1:54321`（postgres/postgres）隔离库 `x029_ch001_verify`，按 shared 仓 `drizzle/0000_target_ddl.sql`（4bd07fc re-baseline，与 tag 同批）建表 26 张 + uuid-ossp 扩展；psql 缺席，经 psycopg2 灌 DDL（与 CI 同源同语句）

## 实测读数（go clean -cache 后首跑语义）

| 步骤 | exit | 耗时 |
|------|------|------|
| go mod download | 0 | 0.3s |
| go build ./... | 0 | 25.8s |
| go vet ./... | 0 | 10.4s |
| go test ./... | 0 | 50.8s |

测试结果：16 包 = 10 ok + 6 无测试文件，0 FAIL；`-v` 复核 130 顶层测试 + 9 子测试全 PASS，0 SKIP。

## 结论

初始化+检查总耗时 87.3s：`go mod download` 0.3s + `go build` 25.8s + `go vet` 10.4s + `go test` 50.8s。最慢一步是 `go test ./...`（50.8s，占 58%），其次 `go build`（25.8s）；模块下载因 GOMODCACHE 预热近零。注意口径：build cache 已 `go clean -cache` 清空（build/vet/test 为冷缓存首跑），仅模块缓存 GOMODCACHE 预热。，验证「零三方依赖、工具链自带命令」的工程基座主张成立。
