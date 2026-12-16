# probes.py — ch016 B 臂：租户隔离双租户对照探针（HTTP 实录 raw 逐字保真）
# 用途：对 saas-baseline-b server(:5117) 按真实 API 契约发三域双租户对照探针+反面探针，
#       每发探针落一个 raw 编号实录（请求回显+响应原始字节）。
# 输入：server 127.0.0.1:5117（隔离库 x029_ch016_verify，seed 9 表 145 行）
# Output：raw/NN-*.txt（逐字）+ results.json（读数摘要，行集对照由 receipt 按证据行裁决）
# 确定性：同库同服同序可复跑（token 为时效件，逐字字节每次不同，形状恒定）
# 复用提示：改 HOST/PORT 与探针矩阵即可复用于其他章对照实录
import http.client
import json
import os

HOST = "127.0.0.1"
PORT = 5117
RAW_DIR = os.path.join(os.path.dirname(os.path.abspath(__file__)), "raw")
os.makedirs(RAW_DIR, exist_ok=True)

ACME = "00000000-0000-0000-0000-000000000001"
GLOBEX = "00000000-0000-0000-0000-000000000002"
ALICE = "00000000-0000-0000-0000-b00000000001"
BOB = "00000000-0000-0000-0000-b00000000002"

conn = http.client.HTTPConnection(HOST, PORT, timeout=10)
seq = 0
results = {}
tokens = {}


def probe(name, method, path, body=None, headers=None, token_key=None, note=""):
    """发一发探针：请求回显 + 响应原始字节落 raw/NN-<name>.txt；返回 (status, body_obj)。"""
    global seq
    seq += 1
    fn = "%02d-%s.txt" % (seq, name)
    hdrs = {"Accept": "application/json"}
    if headers:
        hdrs.update(headers)
    if token_key:
        hdrs["Authorization"] = "Bearer " + tokens[token_key]
    payload = None
    if body is not None:
        payload = json.dumps(body)
        hdrs["Content-Type"] = "application/json"
    conn.request(method, path, body=payload, headers=hdrs)
    resp = conn.getresponse()
    raw_body = resp.read()
    status = resp.status
    lines = []
    lines.append("### REQUEST (script echo, exact bytes sent)")
    lines.append("%s %s HTTP/1.1" % (method, path))
    lines.append("Host: %s:%d" % (HOST, PORT))
    for k, v in hdrs.items():
        if k == "Authorization":
            # token 原样进实录（实录是隔离证据件，本目录重媒体不入库口径与 ch014 一致）
            lines.append("Authorization: Bearer %s" % tokens[token_key] if token_key else "Authorization: <none>")
        else:
            lines.append("%s: %s" % (k, v))
    if payload is not None:
        lines.append("")
        lines.append(payload)
    lines.append("")
    lines.append("### RESPONSE (verbatim)")
    lines.append("HTTP/1.1 %d %s" % (resp.status, resp.reason))
    for k, v in resp.getheaders():
        lines.append("%s: %s" % (k, v))
    lines.append("")
    lines.append(raw_body.decode("utf-8", errors="replace"))
    if note:
        lines.append("")
        lines.append("### NOTE (probe intent, not evidence)")
        lines.append(note)
    with open(os.path.join(RAW_DIR, fn), "w", encoding="utf-8", newline="\n") as f:
        f.write("\n".join(lines) + "\n")
    try:
        obj = json.loads(raw_body.decode("utf-8"))
    except Exception:
        obj = None
    return status, obj


def rowids(obj, field="userId"):
    if isinstance(obj, list):
        return [r.get(field) for r in obj]
    if isinstance(obj, dict):
        items = obj.get("items") or obj.get("data") or obj.get("list")
        if isinstance(items, list):
            return [r.get(field) for r in items]
        if isinstance(obj.get("users"), list):
            return [r.get(field) for r in obj["users"]]
    return None


# 00 health
s, o = probe("health", "GET", "/health")
results["00-health"] = {"status": s, "body": o}

# 01 alice login → acme token T1
s, o = probe("login-alice", "POST", "/api/v1/auth/login",
             body={"username": "alice", "password": "dev123456", "clientId": "lab-management"},
             note="alice fixture=acme+globex 双租户（c00000001+c00000006）；期望 availableTenants 2 条")
results["01-login-alice"] = {
    "status": s,
    "currentTenantId": (o or {}).get("currentTenantId"),
    "availableTenants_n": len((o or {}).get("availableTenants") or []),
    "availableTenantIds": [t.get("tenantId") for t in (o or {}).get("availableTenants") or []],
}
tokens["alice_acme"] = (o or {}).get("accessToken", "")

# 02 members acme（alice/acme token）
s, o = probe("members-acme-aliceAcme", "GET", "/api/v1/tenants/%s/members" % ACME,
             token_key="alice_acme")
results["02-members-acme"] = {"status": s, "rows": rowids(o), "shape": list((o or {}).keys()) if isinstance(o, dict) else type(o).__name__}

# 03 members globex 用 acme token（反面探针：跨租户直取，期望 403 RequirePathTenant）
s, o = probe("members-globex-with-acmeToken-NEG", "GET", "/api/v1/tenants/%s/members" % GLOBEX,
             token_key="alice_acme", note="反面探针：acme token 直取 globex 路径；tenant_guard.go:60 RequirePathTenant 期望 403")
results["03-members-globex-neg"] = {"status": s, "body": o}

# 04 roles acme
s, o = probe("roles-acme-aliceAcme", "GET", "/api/v1/tenants/%s/roles" % ACME, token_key="alice_acme")
results["04-roles-acme"] = {"status": s, "shape": list((o or {}).keys()) if isinstance(o, dict) else type(o).__name__,
                            "codes": [r.get("roleCode") for r in (o if isinstance(o, list) else (o or {}).get("items") or [])]}

# 05 roles globex 用 acme token（反面）
s, o = probe("roles-globex-with-acmeToken-NEG", "GET", "/api/v1/tenants/%s/roles" % GLOBEX, token_key="alice_acme")
results["05-roles-globex-neg"] = {"status": s, "body": o}

# 06 applications acme
s, o = probe("apps-acme-aliceAcme", "GET", "/api/v1/tenants/%s/applications" % ACME, token_key="alice_acme")
results["06-apps-acme"] = {"status": s, "shape": list((o or {}).keys()) if isinstance(o, dict) else type(o).__name__,
                           "clientIds": [r.get("clientId") for r in (o if isinstance(o, list) else (o or {}).get("items") or [])]}

# 07 applications globex 用 acme token（反面）
s, o = probe("apps-globex-with-acmeToken-NEG", "GET", "/api/v1/tenants/%s/applications" % GLOBEX, token_key="alice_acme")
results["07-apps-globex-neg"] = {"status": s, "body": o}

# 08 alice switch to globex（正向切换：alice 是 globex 成员，期望 200 换签 globex token）
s, o = probe("switch-alice-to-globex", "POST", "/api/v1/me/tenants/%s/switch" % GLOBEX,
             token_key="alice_acme", note="正向：alice 在 globex 有 membership c000000006；期望换签 token tenant_id=globex")
results["08-switch-alice-globex"] = {"status": s, "currentTenantId": (o or {}).get("currentTenantId")}
tokens["alice_globex"] = (o or {}).get("accessToken", "")

# 09 members globex（globex token）— 对照 02 的行集
s, o = probe("members-globex-aliceGlobex", "GET", "/api/v1/tenants/%s/members" % GLOBEX, token_key="alice_globex")
results["09-members-globex"] = {"status": s, "rows": rowids(o)}

# 10 members acme 用 globex token（反面：反方向直取，期望 403）
s, o = probe("members-acme-with-globexToken-NEG", "GET", "/api/v1/tenants/%s/members" % ACME, token_key="alice_globex")
results["10-members-acme-neg"] = {"status": s, "body": o}

# 11 roles globex（globex token）
s, o = probe("roles-globex-aliceGlobex", "GET", "/api/v1/tenants/%s/roles" % GLOBEX, token_key="alice_globex")
results["11-roles-globex"] = {"status": s, "codes": [r.get("roleCode") for r in (o if isinstance(o, list) else (o or {}).get("items") or [])]}

# 12 applications globex（globex token）— 对照 06
s, o = probe("apps-globex-aliceGlobex", "GET", "/api/v1/tenants/%s/applications" % GLOBEX, token_key="alice_globex")
results["12-apps-globex"] = {"status": s, "clientIds": [r.get("clientId") for r in (o if isinstance(o, list) else (o or {}).get("items") or [])]}

# 13 bob login → acme token（bob fixture=仅 acme）
s, o = probe("login-bob", "POST", "/api/v1/auth/login",
             body={"username": "bob", "password": "dev123456", "clientId": "lab-management"},
             note="bob fixture=仅 acme（c00000002）；期望 availableTenants 1 条")
results["13-login-bob"] = {"status": s, "availableTenantIds": [t.get("tenantId") for t in (o or {}).get("availableTenants") or []]}
tokens["bob_acme"] = (o or {}).get("accessToken", "")

# 14 bob switch to globex（反面：非成员切换，me_service.go:189 期望 404）
s, o = probe("switch-bob-to-globex-NEG", "POST", "/api/v1/me/tenants/%s/switch" % GLOBEX, token_key="bob_acme",
             note="反面探针：bob 非 globex 成员仍发切换；期望 404 membership not found")
results["14-switch-bob-globex-neg"] = {"status": s, "body": o}

# 15 bob 用 acme token 直取 globex members（第二用户面反面探针，期望 403）
s, o = probe("members-globex-with-bobAcmeToken-NEG", "GET", "/api/v1/tenants/%s/members" % GLOBEX, token_key="bob_acme")
results["15-members-globex-bob-neg"] = {"status": s, "body": o}

# 16 无 token 直取（守卫面对照，期望 401）
s, o = probe("members-acme-noToken-NEG", "GET", "/api/v1/tenants/%s/members" % ACME,
             note="守卫面：无 Authorization 头；期望 401 + WWW-Authenticate")
results["16-members-no-token-neg"] = {"status": s, "body": o}

conn.close()
with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "results.json"), "w", encoding="utf-8") as f:
    json.dump(results, f, ensure_ascii=False, indent=2)
print(json.dumps(results, ensure_ascii=False, indent=2))
