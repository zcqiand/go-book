# ch006 泛型改造实测回执（2026-12-16）

## 环境摘要

- 独立工程 `lab/ch006/generics-refactor/`（go.mod 独立、零外部依赖、无 DB；沿 ch002/ch003/ch005 探针形态；源码 `before/before.go` + `after/after.go` + `main.go` + `generics_refactor_test.go`）
- 样本实码现场读 baseline 检出工作树（v0.2.6-20261210，零 checkout 零改动）：M04.F06.I01 `internal/impl/api/inspection_catalog_impl.go` + `internal/impl/service/catalog_service.go`；M02.F01.I01 `internal/impl/api/business_plane_impl.go` + `internal/impl/service/business_plane_service.go`
- before=非泛型结构对齐复刻（仓内过滤在 gorm/SQL 层，复刻为内存同构版并如实标注）；after=泛型 `[T any]`+约束接口 `KeywordFields`（Envelope/KeywordMatch/EqField/MapSlice 四件共享工具）

## 实测读数

| 项 | before | after | delta |
|----|--------|-------|-------|
| 信封装配 | 2 处内联 22 raw | Envelope 1 处 13 raw | -41%，2→1 |
| keyword 两列 LIKE | 2 处 19 raw | KeywordMatch 1 处 15 raw + 2 行适配 | 2→1 |
| 可选等值 guard | 2 处 6 raw | EqField 1 处 | 点位→1 行调用 |
| DTO 映射循环 | 1 处 7 raw | MapSlice 1 处 6 raw | 样板消失 |
| 两域装配行数 | 66 raw | 27 raw | **-59%** |
| 文件总行数 | 123 raw/90 code | 155 raw/112 code | **+32 raw（如实：更长）** |
| 第三域边际重复逻辑 | ≈22 raw | 0 | 22→0 |
| 全仓旁证点位 | 信封 13/LIKE 7/DTO 循环 12/TrimSpace guard 27（59 点位） | 各收敛 1 处实现 | 59→4 |

**行数口径**：raw=物理行含空行注释；code=非空非注释行；块行数 grep -n 定位含端点。明细见 `results.json`。

**等价证明**：go build/vet/test 全绿（go1.27.3）；14 等价性用例（缺省口径差异、显式分页、大小写/TrimSpace、双条件、无命中、非法 status 双拒）before/after 信封 `reflect.DeepEqual` 全等；`go run .` 演示两版信封 JSON 逐字相等。

## 结论（150 字内）

两域分页过滤参数面重复实测：信封装配 2 处 22 行→泛型 Envelope 1 处 13 行，keyword 两列 LIKE 2 处 19 行→KeywordMatch 1 处（约束接口 KeywordFields 让类型自报两列），两域装配 66→27 行（-59%）。全仓同类点位实测 59 处（信封 13/LIKE 7/DTO 循环 12/guard 27），泛型后各收敛 1 处。14 等价用例 DeepEqual 全等、build/vet/test 绿。如实记录：总行数 +32——泛型收益在重复度与边际成本（第三域重复逻辑 22→0），不在单文件行数。
