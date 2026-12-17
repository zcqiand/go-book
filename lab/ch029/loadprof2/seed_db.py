# 用途: ch029 P95/P99 基线压测臂——在 127.0.0.1:54321 重建隔离库 x029_ch029_verify 并灌 saas 家族 schema+压测种子
# 输入: saas-identity-platform-shared/drizzle/0000_target_ddl.sql + 0002(锁列加列; 0001=no-op 不灌)
# Output: stdout 打印建库/建表/种子计数;无文件产物
# 是否确定性: 是(幂等=先 drop 再建;固定 UUID 种子)
# 复用提示: xr-know-029 ch029 备料 B 臂;运行须用带 psycopg2 的解释器(本机=C:/ProgramData/anaconda3/python.exe)
import psycopg2

DDL0 = r"D:/qiand-life/1-projects/xr-code-suite/output/saas-identity-platform-shared/drizzle/0000_target_ddl.sql"
DDL2 = r"D:/qiand-life/1-projects/xr-code-suite/output/saas-identity-platform-shared/drizzle/0002_typical_reaper.sql"
DB = "x029_ch029_verify"
N_EXTRA_TENANTS = 219  # 主租户+219=220 行，租户列表页有真实体量(卡面要求 ≥200)

USER_ADMIN_ID = "11111111-1111-4111-8111-111111111111"      # admin 用户（租户端点 token）
USER_NORM_ID = "11111111-1111-4111-8111-222222222222"       # 普通用户（me/menus token）
TENANT0_ID = "22222222-2222-4222-8222-222222222222"
MEMBER_NORM_ID = "33333333-3333-4333-8333-333333333333"
CLIENT_ROW_ID = "44444444-4444-4444-8444-444444444444"
ROLE_ID = "55555555-5555-4555-8555-000000000000"

admin = psycopg2.connect(host="127.0.0.1", port=54321, user="postgres",
                         password="postgres", dbname="postgres")
admin.autocommit = True
cur = admin.cursor()
cur.execute(f"DROP DATABASE IF EXISTS {DB} WITH (FORCE)")
cur.execute(f"CREATE DATABASE {DB}")
cur.close()
admin.close()

conn = psycopg2.connect(host="127.0.0.1", port=54321, user="postgres",
                        password="postgres", dbname=DB)
conn.autocommit = True
cur = conn.cursor()
cur.execute('CREATE EXTENSION IF NOT EXISTS "uuid-ossp"')
cur.execute(open(DDL0, "r", encoding="utf-8").read())
cur.execute(open(DDL2, "r", encoding="utf-8").read())

# oauth client（双用户共用 clientId=bench-client）
cur.execute("""INSERT INTO oauth_client
  (id, client_id, client_secret, client_name, grant_types, redirect_uris, scopes, status)
  VALUES (%s, 'bench-client', 'bench-secret', 'Bench Client',
          'password refresh_token', 'http://localhost:5101', '*', 1)""",
        (CLIENT_ROW_ID,))
# admin 用户 + 普通用户（plain: 前缀直等=家族 dev 种子约定）
cur.execute("""INSERT INTO sys_user (id, username, password, email, status)
  VALUES (%s, 'adminuser', 'plain:Passw0rd!23', 'admin@example.com', 1)""", (USER_ADMIN_ID,))
cur.execute("""INSERT INTO sys_user (id, username, password, email, status)
  VALUES (%s, 'benchuser', 'plain:Passw0rd!23', 'bench@example.com', 1)""", (USER_NORM_ID,))
# 主租户 + 219 附加租户（列表分页真实体量）
cur.execute("""INSERT INTO tenant (id, tenant_key, name, status)
  VALUES (%s, 'bench-t0', 'Bench Tenant 0', 1)""", (TENANT0_ID,))
for i in range(1, N_EXTRA_TENANTS + 1):
    cur.execute("""INSERT INTO tenant (id, tenant_key, name, status)
      VALUES (%s, %s, %s, 1)""",
                (f"55555555-5555-4555-8555-{i:012d}", f"bench-t{i}", f"Bench Tenant {i}"))
# 双用户 → 租户成员（login 服务要求活跃 membership，缺行即 FORBIDDEN no active tenant membership）
cur.execute("""INSERT INTO tenant_member (id, tenant_id, user_id, member_name, is_owner, status)
  VALUES (%s, %s, %s, 'adminuser', true, 1)""",
            ("33333333-3333-4333-8333-111111111111", TENANT0_ID, USER_ADMIN_ID))
cur.execute("""INSERT INTO tenant_member (id, tenant_id, user_id, member_name, is_owner, status)
  VALUES (%s, %s, %s, 'benchuser', false, 1)""", (MEMBER_NORM_ID, TENANT0_ID, USER_NORM_ID))
# 角色 + 成员-角色绑定 + 菜单 3 条(含 1 子节点) + 角色-菜单绑定——me/menus 多跳 join 真实数据
cur.execute("""INSERT INTO sys_role (id, tenant_id, client_id, role_code, role_name, status)
  VALUES (%s, %s, 'bench-client', 'bench_role', 'Bench Role', 1)""", (ROLE_ID, TENANT0_ID))
cur.execute("""INSERT INTO tenant_member_role (member_id, role_id) VALUES (%s, %s)""",
            (MEMBER_NORM_ID, ROLE_ID))
MENUS = [
    ("55555555-5555-4555-8555-100000000000", "00000000-0000-0000-0000-000000000000", "仪表盘", "/dashboard", 0),
    ("55555555-5555-4555-8555-200000000000", "00000000-0000-0000-0000-000000000000", "用户管理", "/users", 1),
    ("55555555-5555-4555-8555-300000000000", "55555555-5555-4555-8555-200000000000", "用户列表", "/users/list", 2),
]
for mid, pid, title, path, sort in MENUS:
    cur.execute("""INSERT INTO sys_menu (id, client_id, parent_id, title, type, path, sort_order, status)
      VALUES (%s, 'bench-client', %s, %s, 1, %s, %s, 1)""", (mid, pid, title, path, sort))
for mid, _, _, _, _ in MENUS:
    cur.execute("""INSERT INTO sys_role_menu (role_id, menu_id) VALUES (%s, %s)""", (ROLE_ID, mid))

cur.execute("SELECT count(*) FROM information_schema.tables WHERE table_schema='public'")
print("tables:", cur.fetchone()[0])
cur.execute("SELECT count(*) FROM tenant")
print("tenants:", cur.fetchone()[0])
cur.execute("SELECT count(*) FROM sys_user")
print("users:", cur.fetchone()[0])
cur.execute("SELECT count(*) FROM sys_menu")
print("menus:", cur.fetchone()[0])
cur.execute("SELECT count(*) FROM tenant_member")
print("members:", cur.fetchone()[0])
cur.close()
conn.close()
print("seed done")
