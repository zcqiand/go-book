-- 面 1：simple 配置中文零分词（反面实证）
-- 量化目标：LIKE 地面真值命中 N>0，而 tsvector 子串查询命中=0，并转录 lexeme 形态。

-- 地面真值（LIKE 口径）
SELECT count(*) AS like_hits_hunningtu FROM samples WHERE LOWER(sample_name) LIKE '%混凝土%';
SELECT count(*) AS like_hits_shikuai FROM samples WHERE LOWER(sample_name) LIKE '%试块%';

-- 建 tsvector 表达式 GIN 索引（面 1/面 5 共用此索引读体积）
CREATE INDEX idx_samples_name_tsv ON samples USING gin (to_tsvector('simple', sample_name));

-- 子串查询（词 < 存储整句 token）→ 预期 0，实测转录
SELECT count(*) AS fts_hits_hunningtu FROM samples WHERE to_tsvector('simple', sample_name) @@ to_tsquery('simple', '混凝土');
SELECT count(*) AS fts_hits_shikuai FROM samples WHERE to_tsvector('simple', sample_name) @@ to_tsquery('simple', '试块');

-- 完整 han 段查询（词 = 存储整段 token）→ 实测转录（与子串查询对照）
SELECT count(*) AS fts_hits_fulltoken FROM samples WHERE to_tsvector('simple', sample_name) @@ to_tsquery('simple', '混凝土试块');

-- lexeme 形态转录（token 形态证据）
SELECT to_tsvector('simple', '建筑工程实验室管理系统')::text AS lexeme_whole_sentence;
SELECT to_tsvector('simple', sample_name)::text AS lexeme_row FROM samples WHERE id = 'spl-00000001';
SELECT count(*) AS like_hits_zhuzhai FROM contracts WHERE LOWER(project_name) LIKE '%住宅%';
SELECT count(*) AS fts_hits_zhuzhai FROM contracts WHERE to_tsvector('simple', project_name) @@ to_tsquery('simple', '住宅');
SELECT to_tsvector('simple', project_name)::text AS lexeme_contract FROM contracts WHERE id = 'ctr-00000001';

-- 执行计划摘录（子串查询命中=0 的 plan 级证据）
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE to_tsvector('simple', sample_name) @@ to_tsquery('simple', '混凝土');
EXPLAIN ANALYZE SELECT count(*) FROM contracts WHERE to_tsvector('simple', project_name) @@ to_tsquery('simple', '住宅');
