# ch036 B1 实测工程：PG 全文搜索（FTS / pg_trgm）隔离库真测

对应章节：xr-know-029 ch036（B1 臂）。回执（读数唯一事实源）：
`D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\chapters\_work\receipts-ch036\b1-pg-fts-receipt.md`

## 这是什么

对冻结 tag `v0.2.6-20261210`（lab-management-system-go）三域表（contracts / sample_receipts / samples）的
中文/编号/英文检索做五面实测：simple 中文零分词反面实证、simple 英文/编号正例、pg_trgm 中文召回、
LIKE 全表扫 vs trgm GIN 耗时、索引体积与写入开销。全部读数来自实跑转录，禁预估。

## 重建步骤

1. 前置：本机 PG 实例（127.0.0.1:54321，postgres/postgres）；Python 3.10+；`pip install psycopg`（实测 3.3.10）。
2. 全链重放（DROP/CREATE 隔离库 `x029_ch036_verify` → 建表 → 18000/12000/12000 行确定性语料 → 五面查询 → 全输出落 `out/run_log.txt`）：

   ```
   python run_all.py
   ```

3. 只重放单个面：`sql/` 下文件按序号手工执行（01→02→05→10→20→30→40→50 有依赖顺序：
   05 是 seed 后真 cold 基线段，必须在 10 之前；40 依赖 10/20 的 tsvector 索引存在与否不影响，但依赖 30 已建 contracts/receipts trgm 索引）。

## 结构与语料来源

- DDL = 冻结 tag `internal/gen/entity/{contracts,sample_receipts,samples}.go` 逐字段映射（仓内无迁移 SQL，DB-First 实体即结构依据）。
- 语料 = `sql/02_seed.sql` generate_series 确定性生成（同输入同输出），关键词覆盖「混凝土/防水/住宅小区/合同段/检测报告/实验室」。
- 查询形态 = 冻结 tag `internal/impl/service/*.go` 的 `LOWER(col) LIKE ?` 双列 OR 原样。

## 关键结论速览（细节以回执为准）

- 本机构建（PG 18.4 Windows msvc）pg_trgm 对 CJK **零三元组**（四组 locale/provider 全测空集）→
  中文关键词 trgm 索引零加速（反而 ~2x 慢）、similarity 排序恒 0；ASCII 编号列 trgm 加速 ~6x。
- simple FTS：中文子串查询命中恒 0；英文/编号字段命中与 LIKE 全等、毫秒级——PG FTS 够用面=拉丁/编号字段。

## 隔离库处置

`x029_ch036_verify` 用后**保留**（入批末清理池统一清理，勿手工删除）。
`out/`（机器日志）不入库；本工程无构建产物。
