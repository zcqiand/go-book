-- 面 5：索引开销对照（tsvector GIN vs trgm GIN：体积 + 灌数写入耗时）
-- 体积读数：面 1/面 4 已建的 samples 两索引 + 表本体。
SELECT pg_size_pretty(pg_table_size('samples')) AS samples_table_size;
SELECT pg_size_pretty(pg_relation_size('idx_samples_name_trgm')) AS idx_name_trgm_size,
       pg_size_pretty(pg_relation_size('idx_samples_code_trgm')) AS idx_code_trgm_size;
SELECT pg_size_pretty(pg_relation_size('idx_samples_name_tsv')) AS idx_name_tsv_size;

-- 灌数写入耗时：三张探针表（无索引 / trgm GIN / tsvector GIN），各 2 轮 18000 行。
CREATE TABLE ins_plain (LIKE samples INCLUDING DEFAULTS);
CREATE TABLE ins_trgm (LIKE samples INCLUDING DEFAULTS);
CREATE TABLE ins_tsv (LIKE samples INCLUDING DEFAULTS);

CREATE INDEX idx_ins_trgm_name ON ins_trgm USING gin (sample_name gin_trgm_ops);
TIMEIT: CREATE INDEX idx_ins_tsv_name ON ins_tsv USING gin (to_tsvector('simple', sample_name));

-- 轮 1（plain -> trgm -> tsv）
TRUNCATE ins_plain;
EXPLAIN ANALYZE INSERT INTO ins_plain SELECT * FROM samples;
TRUNCATE ins_trgm;
EXPLAIN ANALYZE INSERT INTO ins_trgm SELECT * FROM samples;
TRUNCATE ins_tsv;
EXPLAIN ANALYZE INSERT INTO ins_tsv SELECT * FROM samples;

-- 轮 2
TRUNCATE ins_plain;
EXPLAIN ANALYZE INSERT INTO ins_plain SELECT * FROM samples;
TRUNCATE ins_trgm;
EXPLAIN ANALYZE INSERT INTO ins_trgm SELECT * FROM samples;
TRUNCATE ins_tsv;
EXPLAIN ANALYZE INSERT INTO ins_tsv SELECT * FROM samples;
