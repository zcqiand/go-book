# 用途: ch028 GOMAXPROCS 压测臂——在 127.0.0.1:54321 重建隔离库 x029_ch028_verify 并灌 saas 家族 schema+最小种子
# 输入: saas-identity-platform-shared/drizzle/0000_target_ddl.sql + 0002(锁列加列; 0001=no-op 不灌)
# Output: stdout 打印建库/建表/种子计数;无文件产物
# 是否确定性: 是(幂等=先 drop 再建;固定 UUID 种子)
# 复用提示: 仅 xr-know-029 ch028 备料 B 臂;运行须用带 psycopg2 的解释器(本机=C:/ProgramData/anaconda3/python.exe)
import psycopg2

DDL0 = r"D:/qiand-life/1-projects/xr-code-suite/output/saas-identity-platform-shared/drizzle/0000_target_ddl.sql"
DDL2 = r"D:/qiand-life/1-projects/xr-code-suite/output/saas-identity-platform-shared/drizzle/0002_typical_reaper.sql"
DB = "x029_ch028_verify"

USER_ID = "11111111-1111-4111-8111-111111111111"
TENANT0_ID = "22222222-2222-4222-8222-222222222222"
MEMBER_ID = "33333333-3333-4333-8333-333333333333"
CLIENT_ROW_ID = "44444444-4444-4444-8444-444444444444"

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

# 种子：bench 用户(plain: 前缀直等=家族 dev 种子约定)+client+主租户+membership
cur.execute("""INSERT INTO oauth_client
  (id, client_id, client_secret, client_name, grant_types, redirect_uris, scopes, status)
  VALUES (%s, 'bench-client', 'bench-secret', 'Bench Client',
          'password refresh_token', 'http://localhost:5101', '*', 1)""",
        (CLIENT_ROW_ID,))
cur.execute("""INSERT INTO sys_user (id, username, password, email, status)
  VALUES (%s, 'benchuser', 'plain:Passw0rd!23', 'bench@example.com', 1)""", (USER_ID,))
cur.execute("""INSERT INTO tenant (id, tenant_key, name, status)
  VALUES (%s, 'bench-t0', 'Bench Tenant 0', 1)""", (TENANT0_ID,))
cur.execute("""INSERT INTO tenant_member (id, tenant_id, user_id, member_name, is_owner, status)
  VALUES (%s, %s, %s, 'benchuser', true, 1)""", (MEMBER_ID, TENANT0_ID, USER_ID))
# 附加 19 个租户：让 GET /api/v1/admin/tenants 分页有真实行数（共 20 行）
for i in range(1, 20):
    cur.execute("""INSERT INTO tenant (id, tenant_key, name, status)
      VALUES (%s, %s, %s, 1)""",
                (f"55555555-5555-4555-8555-{i:012d}", f"bench-t{i}", f"Bench Tenant {i}"))

cur.execute("SELECT count(*) FROM information_schema.tables WHERE table_schema='public'")
print("tables:", cur.fetchone()[0])
cur.execute("SELECT count(*) FROM tenant")
print("tenants:", cur.fetchone()[0])
cur.execute("SELECT count(*) FROM sys_user")
print("users:", cur.fetchone()[0])
cur.close()
conn.close()
print("seed done")
