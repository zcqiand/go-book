# -*- coding: utf-8 -*-
"""ch003 error-probe 建库脚本（一次性，绑定 x029_ch003_verify）

用途:   新建隔离库 x029_ch003_verify，灌 shared 0000_target_ddl.sql（4bd07fc）+ 种子行
输入:   本机 PG 127.0.0.1:54321 (postgres/postgres)；shared 仓 drizzle/0000_target_ddl.sql
Output: 隔离库含 26 张表 + inspection_specialties 1 行 + inspection_report_names 1 行
确定性: 是；复用提示: 换库名改 DB_NAME 即可，禁碰共享库/ch001/ch002 旧库
"""
import psycopg2

DB_NAME = "x029_ch003_verify"
DDL_PATH = r"D:\qiand-life\1-projects\xr-code-suite\output\lab-management-system-shared\drizzle\0000_target_ddl.sql"

conn = psycopg2.connect(
    host="127.0.0.1", port=54321, user="postgres", password="postgres", dbname="postgres"
)
conn.autocommit = True
cur = conn.cursor()
cur.execute("SELECT 1 FROM pg_database WHERE datname = %s", (DB_NAME,))
if cur.fetchone():
    raise SystemExit(f"库 {DB_NAME} 已存在，为保隔离禁复用，请先收口或换名")
cur.execute(f'CREATE DATABASE "{DB_NAME}"')
cur.close()
conn.close()

conn = psycopg2.connect(
    host="127.0.0.1", port=54321, user="postgres", password="postgres", dbname=DB_NAME
)
conn.autocommit = True
cur = conn.cursor()
with open(DDL_PATH, "r", encoding="utf-8") as f:
    ddl = f.read()
cur.execute(ddl)
cur.execute("SELECT count(*) FROM information_schema.tables WHERE table_schema='public'")
tables = cur.fetchone()[0]
# 种子：specialty（合同 FK 可选指向，镜像 catalogSeed 口径）+ report_names（sample_receipts FK 必指）
cur.execute(
    """INSERT INTO inspection_specialties (code, official_no, name)
       VALUES ('sp-ch003-seed', '01', 'ch003实测种子专项') RETURNING code"""
)
print("specialty seed:", cur.fetchone()[0])
cur.execute(
    """INSERT INTO inspection_report_names (code, name)
       VALUES ('rn-ch003-seed', 'ch003实测种子报告名称') RETURNING code"""
)
print("report_names seed:", cur.fetchone()[0])
cur.close()
conn.close()
print(f"DDL applied, public tables = {tables}")
