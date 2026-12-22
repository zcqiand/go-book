-- 面 4（cold 基线段）：seed 落盘后、任何其他读操作之前执行——
-- 本文件的每一轮都是数据页首次触达（真 cold），随后 40 号文件的 warm 轮与之外推对比。
-- 查询形态对齐冻结 tag 现状（internal/impl/service/*.go）：
--   LOWER(col) LIKE '%kw%'（单列）与 LOWER(col_a) LIKE '%kw%' OR LOWER(col_b) LIKE '%kw%'（仓内 OR 双列形态）

-- === 场景 A：kw=混凝土（sample_name 侧高频词），单列基线，3 轮（本轮=第 1 轮 cold） ===
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_name) LIKE '%混凝土%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_name) LIKE '%混凝土%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_name) LIKE '%混凝土%';

-- === 场景 B：kw=防水（sample_name 侧低频词），仓内 OR 双列形态基线 ===
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%防水%' OR LOWER(sample_name) LIKE '%防水%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%防水%' OR LOWER(sample_name) LIKE '%防水%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%防水%' OR LOWER(sample_name) LIKE '%防水%';

-- === 场景 C：kw=YP-2026-0012（编号侧，ASCII），仓内 OR 双列形态基线 ===
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%yp-2026-0012%' OR LOWER(sample_name) LIKE '%yp-2026-0012%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%yp-2026-0012%' OR LOWER(sample_name) LIKE '%yp-2026-0012%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%yp-2026-0012%' OR LOWER(sample_name) LIKE '%yp-2026-0012%';
