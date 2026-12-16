# -*- coding: utf-8 -*-
"""ch005 concurrency-bench 建库脚本（一次性，绑定 x029_ch005_verify）

用途:   新建隔离库 x029_ch005_verify，灌 shared 0000_target_ddl.sql（4bd07fc）+ 聚合压测种子
输入:   本机 PG 127.0.0.1:54321 (postgres/postgres)；shared 仓 drizzle/0000_target_ddl.sql
Output: 隔离库 26 张表；种子 = report_names 30 行 / contracts 300 行 /
        sample_receipts 8000 行 / samples 8000 行（全部 tenant TENANT-001，
        供 DashboardStats 同款四查询聚合用，行数按实测打印为准）
确定性: 是；复用提示: 换库名改 DB_NAME 即可，禁碰共享库/前章旧库
"""
import psycopg2
from psycopg2.extras import execute_values

DB_NAME = "x029_ch005_verify"
DDL_PATH = r"D:\qiand-life\1-projects\xr-code-suite\output\lab-management-system-shared\drizzle\0000_target_ddl.sql"

TENANT = "TENANT-001"
N_CONTRACTS = 300
N_RECEIPTS = 8000
FLOW = ["receiving", "task_assignment", "data_entry", "review", "approval", "issuance", "archived", "completed"]
# 30 个码表行，summary_name 关键词三分（混凝土/钢筋/砂）+ 部分未命中（归空类）
MATS = {
    "concrete": ["普通混凝土强度检验", "抗渗混凝土", "水泥物理性能检验", "混凝土试块抗压"],
    "rebar": ["钢筋原材力学性能", "钢筋焊接接头", "机械连接接头检验", "钢材化学分析"],
    "sand": ["砂颗粒级配", "碎（卵）石颗粒级配", "轻集料检验", "砂含泥量"],
}
NONE_MAT = ["防水卷材性能", "瓷砖胶检验", "门窗三性检测", "涂料环保检测"]
STATUSES = ["draft", "issued", "pass", "fail"]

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
    cur.execute(f.read())

# --- inspection_report_names 30 行（三分关键词轮转 + 未命中类）---
names = []
i = 0
while len(names) < 30:
    for grp in (MATS["concrete"], MATS["rebar"], MATS["sand"], NONE_MAT):
        if len(names) >= 30:
            break
        names.append(grp[i % len(grp)])
    i += 1
rows = [(f"CAT-{k:04d}", n, n) for k, n in enumerate(names, 1)]
execute_values(cur, "INSERT INTO inspection_report_names (code, name, summary_name) VALUES %s", rows)

# --- specialty 种子（contracts FK 可选指向）+ contracts 300 行 ---
cur.execute(
    """INSERT INTO inspection_specialties (code, official_no, name)
       VALUES ('sp-ch005-seed', '05', 'ch005实测种子专项')"""
)
cat_codes = [r[0] for r in rows]
contracts = [
    (f"CT-{j:06d}", f"HT-{j:06d}", f"委托单位{j:04d}", f"压测工程{j:04d}",
     f"施工单位{j:04d}", "sp-ch005-seed", f"见证单位{j:04d}", f"见证人{j:04d}", TENANT)
    for j in range(1, N_CONTRACTS + 1)
]
execute_values(
    cur,
    """INSERT INTO contracts (id, contract_code, client_unit, project_name,
       construction_unit, inspection_specialty_code, witness_unit, witness, tenant_id)
       VALUES %s""",
    contracts,
)

# --- sample_receipts 8000 行 ---
receipts = []
for j in range(1, N_RECEIPTS + 1):
    cat = cat_codes[j % len(cat_codes)]
    flow = FLOW[j % len(FLOW)]
    # result：前 6 状态按 70% pass 分布；issued/archived 全 pass
    result = "pass" if j % 10 != 3 else "fail"
    has_report = flow in ("data_entry", "review", "approval", "issuance", "archived", "completed") and j % 7 != 5
    receipts.append((
        f"RC-{j:08d}", f"CT-{(j % N_CONTRACTS) + 1:06d}", f"WT-{j:08d}",
        f"2025-{1 + j % 12:02d}-{1 + j % 28:02d}", cat, f"压测工程{j % N_CONTRACTS + 1:04d}",
        flow, result, (f"RP-{j:08d}" if has_report else None),
        f"2025-{1 + j % 12:02d}-{2 + j % 26:02d}", TENANT,
        f"收样员{j % 5 + 1}", "site", "常规检验",
    ))
execute_values(
    cur,
    """INSERT INTO sample_receipts (id, contract_id, commission_code, commission_date,
       category_code, project_name, flow_status, result, report_code,
       test_start_date, tenant_id, received_by, sample_source, test_category)
       VALUES %s""",
    receipts,
)

# --- samples 8000 行（1 接样 1 样）---
samples = [(f"SM-{j:08d}", f"RC-{j:08d}", f"YP-{j:08d}", TENANT) for j in range(1, N_RECEIPTS + 1)]
execute_values(
    cur,
    "INSERT INTO samples (id, receipt_id, sample_code, tenant_id) VALUES %s",
    samples,
)

for t in ("inspection_report_names", "contracts", "sample_receipts", "samples"):
    cur.execute(f"SELECT count(*) FROM {t}")
    print(f"{t}: {cur.fetchone()[0]} rows")
cur.close()
conn.close()
print("DDL + seed done")
