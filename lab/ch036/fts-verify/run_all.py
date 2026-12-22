# -*- coding: utf-8 -*-
"""ch036 B1 臂：PG 全文搜索实测驱动（隔离库 x029_ch036_verify @ 127.0.0.1:54321）。

用途：DROP/CREATE 隔离库 -> 按序重放 sql/ 下脚本 -> 全部语句输出转录到 out/run_log.txt（UTF-8）。
输入：sql/01_init.sql ... 50_facet5_overhead.sql（顺序见 FILES）。
Output：out/run_log.txt（机器输出转录，回执唯一取数源）；控制台只打 ASCII 进度。
确定性：SQL 全部确定性（generate_series 语料）；EXPLAIN ANALYZE 耗时为实测值非确定值。
复用提示：改 DSN 常量即可换实例；sql 文件追加后同步 FILES 列表。

环境要求：psycopg 3.x；Python 3.x；本机 PG 实例 postgres/postgres@54321。
"""

import io
import os
import sys
import psycopg

DSN_ADMIN = "postgresql://postgres:postgres@127.0.0.1:54321/postgres"
DB_NAME = "x029_ch036_verify"
BASE = os.path.dirname(os.path.abspath(__file__))
SQL_DIR = os.path.join(BASE, "sql")
OUT_DIR = os.path.join(BASE, "out")

FILES = [
    "01_init.sql",
    "02_seed.sql",
    "05_facet4_cold_baseline.sql",
    "10_facet1_simple_zh.sql",
    "20_facet2_simple_en_code.sql",
    "30_facet3_trgm_recall.sql",
    "40_facet4_timing_indexed.sql",
    "50_facet5_overhead.sql",
]

MAX_ROWS_PRINT = 60


def split_statements(sql_text):
    """按行剥除 '--' 注释行后按 ';' 切分（本工程 SQL 无函数体/字符串内分号）。"""
    lines = [ln for ln in sql_text.splitlines() if not ln.lstrip().startswith("--")]
    joined = "\n".join(lines)
    stmts = []
    for part in joined.split(";"):
        part = part.strip()
        if part:
            stmts.append(part)
    return stmts


def main():
    os.makedirs(OUT_DIR, exist_ok=True)
    log_path = os.path.join(OUT_DIR, "run_log.txt")
    log = io.open(log_path, "w", encoding="utf-8")

    def w(line=""):
        log.write(line + "\n")

    # 管理连接：重建隔离库
    with psycopg.connect(DSN_ADMIN, autocommit=True) as admin:
        v = admin.execute("SELECT version()").fetchone()[0]
        w("=" * 78)
        w("[platform] driver=psycopg/%s python=%s" % (psycopg.__version__, sys.version.split()[0]))
        w("[platform] server=%s" % v)
        w("[platform] isolated_db=%s (fresh recreate)" % DB_NAME)
        w("[platform] started_at(local machine time, see file mtime for wall clock)")
        w("=" * 78)
        admin.execute('DROP DATABASE IF EXISTS "%s"' % DB_NAME)
        admin.execute('CREATE DATABASE "%s"' % DB_NAME)

    dsn_db = "postgresql://postgres:postgres@127.0.0.1:54321/%s" % DB_NAME
    print("db recreated, replaying %d sql files..." % len(FILES))

    with psycopg.connect(dsn_db, autocommit=True) as conn:
        ext = conn.execute(
            "SELECT extname, extversion FROM pg_extension ORDER BY extname"
        ).fetchall()
        w("[extensions] " + ", ".join("%s %s" % e for e in ext))

        for fname in FILES:
            w("")
            w("#" * 78)
            w("## FILE: %s" % fname)
            w("#" * 78)
            with io.open(os.path.join(SQL_DIR, fname), "r", encoding="utf-8") as f:
                stmts = split_statements(f.read())
            for i, stmt in enumerate(stmts, 1):
                first = stmt.splitlines()[0][:88]
                w("")
                w("-- [%s #%d] %s" % (fname, i, first))
                cur = conn.cursor()
                try:
                    timeit = False
                    if stmt.startswith("TIMEIT:"):
                        timeit = True
                        stmt = stmt[len("TIMEIT:"):].strip()
                    import time as _t
                    t0 = _t.perf_counter()
                    cur.execute(stmt)
                    if timeit:
                        w("TIMEIT (client wall clock): %.3f s  for: %s" % (_t.perf_counter() - t0, stmt[:80]))
                    if cur.description:
                        rows = cur.fetchall()
                        w("HEADER: " + " | ".join(d.name for d in cur.description))
                        for r in rows[:MAX_ROWS_PRINT]:
                            w(" | ".join("" if c is None else str(c) for c in r))
                        if len(rows) > MAX_ROWS_PRINT:
                            w("... (%d rows total, first %d transcribed)" % (len(rows), MAX_ROWS_PRINT))
                        w("ROWCOUNT: %d" % len(rows))
                    else:
                        w("OK (no result set)")
                except Exception as e:
                    w("ERROR: %r" % (e,))
                    raise
                finally:
                    cur.close()

    log.close()
    print("done, log written to %s" % log_path)


if __name__ == "__main__":
    main()
