# ch005 并发压测实测回执（2026-12-16）

## 环境摘要

- 独立工程 `lab/ch005/concurrency-bench/`（go.mod 独立，gorm v1.31.2 + driver/postgres v1.6.3，与 baseline 同版依赖；源码 `main.go` + `bench_test.go` + `db_setup.py`）
- 场景实码现场读：`baseline internal/impl/service/summary_service.go`（DashboardStats = 4 条独立查询 + 内存归约，基线检出零接触、零 checkout）
- 隔离库 `x029_ch005_verify`（本机 PG 127.0.0.1:54321，shared `0000_target_ddl.sql` 4bd07fc 建表 + 种子 **report_names 30 / contracts 300 / sample_receipts 8000 / samples 8000** 行，tenant TENANT-001；psycopg2 灌法沿 ch003 判例）
- 单次聚合实测约 30-32ms（8000 行全量 scope+排序是主成本），远超卡面 10ms 门槛，N=50 成立

## 实测读数（N=50，预热 3 次，两轮复跑）

| 版本 | workers | 总耗时 ms（轮1/轮2） | 吞吐 ops/s（轮1/轮2） | 单次均值 ms（轮1/轮2） | 加速比（轮2/对串行轮2） |
|------|---------|---------------------|----------------------|------------------------|------------------------|
| 串行 | 1 | 1603.4 / 1525.7 | 31.18 / 32.77 | 32.067 / 30.515 | 1.0x |
| worker pool | 4 | 747.1 / 569.7 | 66.93 / 87.77 | 14.941 / 11.394 | 2.7x |
| worker pool | 8 | 662.6 / 432.0 | 75.46 / **115.74** | 13.252 / 8.640 | **3.5x** |
| worker pool | 16 | 580.7 / 450.1 | 86.11 / 111.08 | 11.613 / 9.003 | 3.4x（较 8 档回落） |

校验和串行/并发全档一致（receipts=8000/contracts=300/samples=8000/bucketSum=7000/rateDenomSum=6133）——并发归约零错乱。

**goroutine 成本**（runtime.MemStats HeapAlloc 差值法，spawn 前 GC）：spawn 10,000 个阻塞 goroutine 创建耗时 11.5-11.6ms、堆增量 5.57-5.65MB → **约 0.55-0.57 KB/个**；spawn 1,000 对照 0.5-1.5ms / ~0.6MB。peak NumGoroutine 实测恰为 1000/10000。

**-race 实操**：本机原无 gcc——首跑 `go: -race requires cgo`，置 `CGO_ENABLED=1` 后 `cgo: C compiler "gcc" not found`（如实记录，未绕过）；经 scoop 装 gcc 15.2.0（每用户、可逆）后重跑 `go test -race -run TestWorkerPoolRace` → **PASS clean（3.45s，0 data race）**。

**可选增强（真实端点 5211 压测）跳过**：时间预算内已完成同构四查询隔离库实测，起服+token+HTTP 链路留待时间富余，未硬凑。

## 结论（150 字内）

四查询聚合 8000 行下串行 30.5ms/次，worker pool 并发收益 2.7x（w4）→3.5x（w8）→3.4x（w16 回落），拐点并发度≈8：本地 PG 单实例 + 扫描型全量排序查询使 16 档已饱和；写稿可给「小查询扇出收益大、单库扫描型查询拐点早」口径。goroutine 成本约 0.6KB/个、1 万个仅 11.6ms 创建——goroutine 便宜到可忽略，瓶颈永远在 IO 资源配额。-race 干净通过；本机缺 gcc 属环境坑，scoop 装 gcc 15.2.0 后解，写稿示例可照搬。
