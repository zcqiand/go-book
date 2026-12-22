-- 面 3：pg_trgm 中文召回质量（GIN trgm 索引 + ILIKE 与 similarity 两式）

-- 建 trgm GIN 索引（各检索列；同时是面 4 索引版前置——建在 40 号文件之前完成则 40 首轮非 cold，
-- 因此主时延索引建在 40 文件内；本文件只建面 3 专属列索引：remark/project_name 已含其中）
CREATE INDEX idx_contracts_project_trgm ON contracts USING gin (project_name gin_trgm_ops);
CREATE INDEX idx_receipts_remark_trgm ON sample_receipts USING gin (remark gin_trgm_ops);

-- === 关键词 1：混凝土（samples.sample_name）===
SELECT count(*) AS ilike_hits FROM samples WHERE sample_name ILIKE '%混凝土%';
SELECT sample_name, round(similarity(sample_name, '混凝土')::numeric, 4) AS sim
FROM samples WHERE sample_name ILIKE '%混凝土%'
ORDER BY similarity(sample_name, '混凝土') DESC, sample_name LIMIT 5;

-- === 关键词 2：防水（samples.sample_name）===
SELECT count(*) AS ilike_hits FROM samples WHERE sample_name ILIKE '%防水%';
SELECT sample_name, round(similarity(sample_name, '防水')::numeric, 4) AS sim
FROM samples WHERE sample_name ILIKE '%防水%'
ORDER BY similarity(sample_name, '防水') DESC, sample_name LIMIT 5;

-- === 关键词 3：住宅小区（contracts.project_name）===
SELECT count(*) AS ilike_hits FROM contracts WHERE project_name ILIKE '%住宅小区%';
SELECT project_name, round(similarity(project_name, '住宅小区')::numeric, 4) AS sim
FROM contracts WHERE project_name ILIKE '%住宅小区%'
ORDER BY similarity(project_name, '住宅小区') DESC, project_name LIMIT 5;

-- === 关键词 4：合同段（contracts.project_name）===
SELECT count(*) AS ilike_hits FROM contracts WHERE project_name ILIKE '%合同段%';
SELECT project_name, round(similarity(project_name, '合同段')::numeric, 4) AS sim
FROM contracts WHERE project_name ILIKE '%合同段%'
ORDER BY similarity(project_name, '合同段') DESC, project_name LIMIT 5;

-- === 关键词 5：检测报告（sample_receipts.remark，稀疏命中面）===
SELECT count(*) AS ilike_hits FROM sample_receipts WHERE remark ILIKE '%检测报告%';
SELECT remark, round(similarity(remark, '检测报告')::numeric, 4) AS sim
FROM sample_receipts WHERE remark ILIKE '%检测报告%'
ORDER BY similarity(remark, '检测报告') DESC LIMIT 5;

-- === 关键词 6：实验室（contracts.witness_unit）===
SELECT count(*) AS ilike_hits FROM contracts WHERE witness_unit ILIKE '%实验室%';
SELECT witness_unit, count(*) AS cnt FROM contracts WHERE witness_unit ILIKE '%实验室%'
GROUP BY witness_unit ORDER BY cnt DESC LIMIT 5;

-- ILIKE 走索引的计划证据（样例一条）
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_name ILIKE '%混凝土%';
