# search-verify —— ch036 B2 实测：应用侧 bigram 分词搜索接入

> ch036 写作期引入的验证工程。**非** lab-management-system-go 冻结 tag `v0.2.6-20261210`
> 存量代码，正文引用须标注「写作期引入」。零 git commit（随书仓 commit 候用户）。

## 实测结论一句话

中文关键词走「应用侧 bigram 分词 + tsvector 生成列 + GIN + `<->` 短语 tsquery」，
命中数与 LIKE 地面真值逐场景完全一致（6000/9000/1428/1200），双向集合差 0/0，
耗时全面优于 `LOWER(col) LIKE` 顺序扫描基线（B1 面 1「simple 配置中文命中恒 0」的正面闭环）。

## 环境

- PostgreSQL 18.4（本机 Windows msvc 构建）@ `127.0.0.1:54321`，隔离库
  `x029_ch036_verify`（postgres/postgres）。**复用 B1 灌数，勿重建**（清理池收批末处置）。
- Go 1.27.3；依赖 pgx v5.13.0（database/sql stdlib 驱动）、gorm v1.31.2（仅接入片段），
  全部命中本地模块缓存，`go mod tidy` 零网络拉取。

## 目录

```
internal/bigram/    Go stdlib bigram 分词器 + tsquery 构造 + 单测（面 1）
db/bigram_schema.sql  同算法 plpgsql 函数（bigram_tokens/bigram_tsvector，生成列依赖）
cmd/verify/         实测 runner（面 2 命中恢复 / 面 3 耗时 / 全表对拍 / 降级路由）
snippet/gorm_search.go  三域接入片段（GORM Raw 形态，写作期引入标注，可编译）
out/                run_log.txt 全量转录 + timings.json 读数汇总（.gitignore）
```

## 重建 / 重跑步骤

1. 隔离库在位校验：`samples=18000 / contracts=12000 / sample_receipts=12000`。
2. `go test ./internal/bigram/ -v`（6 例全 PASS 为前置）。
3. `go build ./...` 零错误。
4. `go run ./cmd/verify`（幂等：自动 DROP 上轮生成列/索引/函数后重建重跑；
   全程转录 `out/run_log.txt`，带 `#N` 行号供回执对账）。
5. 核对四场景 `hits: like=N bigram=N` 与 `setdiff=0/0`、`#8` 三表 `mismatch=0`。

## 机制要点（写作素材锚）

- 分词规则：ASCII 字母数字串整词（小写化）；非 ASCII 连续段重叠二元（段长 1 退化单字）；
  其余 ASCII 字符为分隔符。Go 分词器与 DB 函数同算法，42k 行全表逐行对拍零失配。
- 中文子串语义还原：相邻 bigram 用 tsquery `<->` 短语算子串联，断点组用 `&`——
  与 `LIKE '%kw%'` 逐例等价（单测含性质测试 + DB 实测集合差双向 0）。
- 单字中文段降级：`NeedsFallback` 判真 → 回退 `LOWER(col) LIKE`（长段中间单字
  无法用 bigram 词元表达，硬查必漏）。
- 索引形态：tsvector 生成列（写路径零侵入）+ GIN；plan 全场景
  Bitmap Index Scan 精确产出、零 Recheck 剔除（对照 B1 trgm 中文「全表位图+Recheck 12000」）。
