-- 面 2：simple 配置英文/编号字段（正面：PG FTS 够用面）
-- 编号字段 contract_code（'HT-2026-NNNNNN'）+ 英文设备字段 main_equipment。

-- 编号：lexeme 形态（parser 对连字符编号的切分证据）
SELECT to_tsvector('simple', 'HT-2026-000123')::text AS lexeme_code;

CREATE INDEX idx_contracts_code_tsv ON contracts USING gin (to_tsvector('simple', contract_code));

-- 地面真值 vs FTS：精确编号
SELECT count(*) AS like_hits_exact_code FROM contracts WHERE LOWER(contract_code) LIKE '%ht-2026-000123%';
SELECT count(*) AS fts_hits_exact_code FROM contracts WHERE to_tsvector('simple', contract_code) @@ to_tsquery('simple', 'ht-2026-000123');

-- 编号前缀查询（FTS 前缀匹配 vs LIKE 地面真值）
SELECT count(*) AS like_hits_prefix FROM contracts WHERE LOWER(contract_code) LIKE '%ht-2026-0001%';
SELECT count(*) AS fts_hits_prefix FROM contracts WHERE to_tsvector('simple', contract_code) @@ to_tsquery('simple', 'ht-2026-0001:*');

-- 英文文本字段：设备名
CREATE INDEX idx_receipts_equipment_tsv ON sample_receipts USING gin (to_tsvector('simple', main_equipment));

SELECT count(*) AS like_hits_universal FROM sample_receipts WHERE LOWER(main_equipment) LIKE '%universal testing%';
SELECT count(*) AS fts_hits_universal FROM sample_receipts WHERE to_tsvector('simple', main_equipment) @@ plainto_tsquery('simple', 'universal testing');
SELECT count(*) AS fts_hits_pressing FROM sample_receipts WHERE to_tsvector('simple', main_equipment) @@ plainto_tsquery('simple', 'compression testing');

-- 命中样例 + 执行计划（索引走没走、耗时）
SELECT commission_code, main_equipment FROM sample_receipts
WHERE to_tsvector('simple', main_equipment) @@ plainto_tsquery('simple', 'universal testing')
LIMIT 3;
EXPLAIN ANALYZE SELECT count(*) FROM sample_receipts
WHERE to_tsvector('simple', main_equipment) @@ plainto_tsquery('simple', 'universal testing');
EXPLAIN ANALYZE SELECT count(*) FROM contracts
WHERE to_tsvector('simple', contract_code) @@ to_tsquery('simple', 'ht-2026-0001:*');
