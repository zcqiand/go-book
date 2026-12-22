-- 面 4（主时延段）：trgm GIN 索引版 vs 基线 warm 轮。
-- 本文件重建 samples 两列 trgm 索引（DROP 后 EXPLAIN ANALYZE CREATE 重建），
-- 重建后紧跟的第一轮查询 = 该索引路径的 cold 首轮（30 号文件触达的缓存被重建打断）。
-- 基线的 cold 第 1 轮在 05 号文件（seed 后真 cold）；本文件补基线 warm 第 2/3 轮。

DROP INDEX IF EXISTS idx_samples_code_trgm;
DROP INDEX IF EXISTS idx_samples_name_trgm;

TIMEIT: CREATE INDEX idx_samples_code_trgm ON samples USING gin (sample_code gin_trgm_ops);
TIMEIT: CREATE INDEX idx_samples_name_trgm ON samples USING gin (sample_name gin_trgm_ops);

-- === 场景 A：kw=混凝土 ===
-- 基线 warm 轮（r2/r3；r1=cold 见 05 文件）
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_name) LIKE '%混凝土%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_name) LIKE '%混凝土%';
-- 索引版 3 轮（r1=索引刚重建后的 cold）
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_name ILIKE '%混凝土%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_name ILIKE '%混凝土%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_name ILIKE '%混凝土%';

-- === 场景 B：kw=防水（OR 双列，仓内查询形态） ===
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%防水%' OR LOWER(sample_name) LIKE '%防水%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%防水%' OR LOWER(sample_name) LIKE '%防水%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_code ILIKE '%防水%' OR sample_name ILIKE '%防水%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_code ILIKE '%防水%' OR sample_name ILIKE '%防水%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_code ILIKE '%防水%' OR sample_name ILIKE '%防水%';

-- === 场景 C：kw=yp-2026-0012（编号侧 OR 双列） ===
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%yp-2026-0012%' OR LOWER(sample_name) LIKE '%yp-2026-0012%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE LOWER(sample_code) LIKE '%yp-2026-0012%' OR LOWER(sample_name) LIKE '%yp-2026-0012%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_code ILIKE '%yp-2026-0012%' OR sample_name ILIKE '%yp-2026-0012%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_code ILIKE '%yp-2026-0012%' OR sample_name ILIKE '%yp-2026-0012%';
EXPLAIN ANALYZE SELECT count(*) FROM samples WHERE sample_code ILIKE '%yp-2026-0012%' OR sample_name ILIKE '%yp-2026-0012%';

-- 命中数一致性核对（LIKE vs ILIKE 同 kw 命中应相等——中文无大小写）
SELECT count(*) AS like_cnt, (SELECT count(*) FROM samples WHERE sample_name ILIKE '%混凝土%') AS ilike_cnt
FROM samples WHERE LOWER(sample_name) LIKE '%混凝土%';
