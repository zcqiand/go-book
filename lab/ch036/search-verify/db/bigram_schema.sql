-- bigram_schema.sql —— ch036 B2 实测：应用侧 bigram 分词的 DB 侧落库形态。
-- 算法与 internal/bigram/bigram.go（Go stdlib 分词器）逐行同构：
--   ASCII [0-9A-Za-z] 连续串整词；非 ASCII 连续段重叠二元、段长 1 退化单字；
--   其余 ASCII 字符为分隔符。
-- 取舍：分词算法由应用侧定义（本文件是 Go 分词器的镜像实现，全表逐行对拍验证），
-- 落库用 IMMUTABLE 函数 + tsvector 生成列，写路径零侵入（INSERT/UPDATE 不感知）。
-- 替代形态（应用侧写路径：GORM BeforeCreate 钩子直接写 tsvector 列）见
-- snippet/gorm_search.go 注释，实测未采用，原因见 b2-bigram-receipt.md。

CREATE OR REPLACE FUNCTION bigram_tokens(txt text)
RETURNS text[]
LANGUAGE plpgsql
IMMUTABLE STRICT
PARALLEL SAFE
AS $fn$
DECLARE
    i int;
    n int;
    ch text;
    typ text;
    ptyp text := '';
    word text := '';
    run text := '';
    toks text[] := '{}';
    k int := 0;
    m int;
    j int;
BEGIN
    n := length(txt);
    FOR i IN 1..n LOOP
        ch := substring(txt FROM i FOR 1);
        IF octet_length(ch) > 1 THEN
            typ := 'c';                       -- 非 ASCII（UTF8 编码下多字节 = CJK 等宽字符段）
        ELSIF ch ~ '[0-9A-Za-z]' THEN
            typ := 'a';                       -- ASCII 字母数字
        ELSE
            typ := 's';                       -- 其余 ASCII：分隔符
        END IF;

        IF typ = 'a' THEN
            IF ptyp = 'c' THEN
                m := length(run);
                IF m = 1 THEN
                    k := k + 1; toks[k] := run;
                ELSE
                    FOR j IN 1..m-1 LOOP
                        k := k + 1; toks[k] := substring(run FROM j FOR 2);
                    END LOOP;
                END IF;
                run := '';
            END IF;
            word := word || ch;
        ELSIF typ = 'c' THEN
            IF ptyp = 'a' THEN
                k := k + 1; toks[k] := word; word := '';
            END IF;
            run := run || ch;
        ELSE
            IF ptyp = 'a' THEN
                k := k + 1; toks[k] := word; word := '';
            END IF;
            IF ptyp = 'c' THEN
                m := length(run);
                IF m = 1 THEN
                    k := k + 1; toks[k] := run;
                ELSE
                    FOR j IN 1..m-1 LOOP
                        k := k + 1; toks[k] := substring(run FROM j FOR 2);
                    END LOOP;
                END IF;
                run := '';
            END IF;
        END IF;
        ptyp := typ;
    END LOOP;

    IF ptyp = 'a' AND word <> '' THEN
        k := k + 1; toks[k] := word;
    END IF;
    IF ptyp = 'c' AND run <> '' THEN
        m := length(run);
        IF m = 1 THEN
            k := k + 1; toks[k] := run;
        ELSE
            FOR j IN 1..m-1 LOOP
                k := k + 1; toks[k] := substring(run FROM j FOR 2);
            END LOOP;
        END IF;
    END IF;
    RETURN toks;
END;
$fn$;

CREATE OR REPLACE FUNCTION bigram_tsvector(txt text)
RETURNS tsvector
LANGUAGE plpgsql
IMMUTABLE STRICT
PARALLEL SAFE
AS $fn$
DECLARE
    toks text[] := bigram_tokens(txt);
    parts text[] := '{}';
    k int := 0;
    t text;
BEGIN
    IF toks IS NULL OR array_length(toks, 1) IS NULL THEN
        RETURN ''::tsvector;
    END IF;
    FOREACH t IN ARRAY toks LOOP
        k := k + 1;
        parts[k] := lower(t) || ':' || k;
    END LOOP;
    RETURN array_to_string(parts, ' ')::tsvector;
END;
$fn$;
