# ch007 table-driven/httptest 补测与覆盖率/缺陷捕获对比实测回执（2026-12-16）

## 环境摘要

- 独立工程 `lab/ch007/test-bench/`（go.mod 独立、零三方依赖、无 DB；三包结构：`suites/` 共享用例集 + 根包 `bench` 正确实现 + `defects/` 缺陷注入版；源码引用一律 `git show v0.2.6-20261210:<path>`，baseline 检出只读零接触）
- 样本实码：M04.F06.I01 `catalog_service.go` List + `inspection_catalog_impl.go` catalogList 信封；M03.F03.I06 `sample_plane_service.go` ListTestRecords + `samples_impl.go` 信封；httptest 形态对齐 `catalog_feature_test.go`/`samples_feature_test.go`
- **DB 未使用**：内存复刻替代 gorm SQL 层（过滤/排序/信封语义逐一对齐，如实标注），卡中 PG 隔离库 `x029_ch007_verify` 方案未触发
- go1.27.3 windows/amd64；-race 需 CGO_ENABLED=1 + gcc 15.2.0（scoop，不在默认 PATH 手工注入）——默认环境 `-race` 直接 build failed，工具链前置如实记录

## 实测读数

| 项 | 读数 |
|----|------|
| 覆盖率（正确实现全绿态） | **82.1%** 语句覆盖（go cover 默认口径）；逐函数：CatalogList/RecordList 100%、catalogList 66.7%（400 分支未触达）、queryInt 42.9% |
| 覆盖率（缺陷版，失败态） | 79.7%——与正确版相近，漏网缺陷所在 recordList 缺省行**已被执行**（75.0%） |
| 无测试态·机检（编译器+govet） | **0/8**：8 缺陷全部 build/vet 静默通过（实跑 exit 0） |
| 无测试态·人工 review | 7/8 可发现（**判断性口径非机检**：D6 标难——缺省值无契约锚点） |
| 补测态·单元层（table-driven 10 用例） | **6/8 = 75%**（D1 归一缺失/D2 排序翻转/D3 未知 kind 静默/D4 空串 guard 摘除/D5 updated_at 翻转/D8 过滤失效越权读面） |
| 补测态·接口层（httptest 5 用例，单独计） | 4/8 = 50%（补 D7 信封 page 缺省 0；行序/非法 kind 未进接口断言面） |
| 补测态·双层合计 | **7/8 = 87.5%，漏网 1：D6**（records 信封 pageSize 缺省 20→10） |
| -race | 根包 PASS clean；defects exit 1 但 0 DATA RACE（失败全为缺陷断言） |
| 用例运行 | 根包 15/15 PASS；defects 15 用例 = 11 FAIL / 4 PASS |

## 关键判例

1. **覆盖率 ≠ 捕获率**：缺陷版覆盖率 79.7% 与正确版 82.1% 相近，漏网的 D6 代码路径被用例执行过（已覆盖未断言）——覆盖率门槛量「代码被执行」，拦不住「结果未被断言」。写稿口径：**覆盖率定档（如 80%）是底线不是目标，断言面评审才兜缺陷**。
2. **分层捕获**：单元层抓 service 层 6/6，接口层只补 handler 层信封缺省——两层断言面互补，单层都不足。
3. **漏网缺陷画像**：恰是「一行字面量 + 无契约锚点 + 接口用例未断言该字段」的组合（D6）；接口层未抓 D2/D3/D5 也是断言面缺口，如实记录未修饰。

## 结论（150 字内）

table-driven+httptest 补测实测：8 缺陷注入（编译/vet 全静默），单元层捕获 6/8，httptest 补 1 个达 7/8，漏网 1 个（信封 pageSize 缺省 20→10）恰在「已覆盖未断言」缝隙——缺陷版覆盖率 79.7% 与正确版 82.1% 相近。正确实现语句覆盖 82.1% 作门槛定档参照。判例：覆盖率是底线非目标，断言面评审才兜缺陷；-race 需 CGO_ENABLED=1+gcc 入 PATH。
