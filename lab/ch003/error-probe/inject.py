# -*- coding: utf-8 -*-
"""ch003 error-probe 场景注入脚本（一次性，绑定 x029_ch003_verify + 5211 服务）

用途:   对 M02 合同管理注入三类错误场景+合法基线，逐条记录 HTTP 状态码/错误体/错误链形状
输入:   运行中的 lab-server.exe (:5211)；隔离库（FK 场景经 psycopg2 直插 sample_receipts 引用行）
Output: 本目录 results.json（逐条 case）
确定性: 是；复用提示: 换端口/库名改 BASE/DSN；token 手签 HS256 无 aud（lab 家族口径）
"""
import base64
import hashlib
import hmac
import json
import os
import time
import urllib.request
import urllib.error

import psycopg2

BASE = "http://127.0.0.1:5211"
DSN = "host=127.0.0.1 port=54321 user=postgres password=postgres dbname=x029_ch003_verify"
TENANT = "TENANT-001"
KEY = "dev-key-32-bytes-minimum-length!"
ISSUER = "lab-management-system"
TAG = "e3p"


def b64u(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=").decode()


def sign_token():
    now = int(time.time())
    header = b64u(json.dumps({"alg": "HS256", "typ": "JWT"},
                  separators=(",", ":")).encode())
    payload = b64u(json.dumps({
        "sub": "probe-ch003", "typ": "access", "iss": ISSUER,
        "iat": now, "exp": now + 3600, "tenant_id": TENANT,
    }, separators=(",", ":")).encode())
    sig = b64u(hmac.new(KEY.encode(), f"{header}.{payload}".encode(), hashlib.sha256).digest())
    return f"{header}.{payload}.{sig}"


TOKEN = sign_token()


def call(method, path, body=None):
    req = urllib.request.Request(BASE + path, method=method)
    req.add_header("Authorization", "Bearer " + TOKEN)
    data = None
    if body is not None:
        data = json.dumps(body).encode()
        req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req, data) as resp:
            return resp.status, resp.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "replace")


def sql(query, params=None):
    conn = psycopg2.connect(DSN)
    conn.autocommit = True
    cur = conn.cursor()
    cur.execute(query, params)
    if cur.description:
        rows = cur.fetchall()
    else:
        rows = None
    cur.close()
    conn.close()
    return rows


results = []


def record(case_id, scenario, endpoint, payload, status, body, shape):
    results.append({
        "case_id": case_id, "scenario": scenario, "endpoint": endpoint,
        "payload": payload, "http_status": status,
        "response_body": body[:200] if body else body, "error_shape": shape,
    })
    print(f"{case_id}: {status} {body[:120]}")


# ---- 场景⑤ 合法基线（先建基线合同，含 FK 指向种子 specialty）----
legal = {
    "contractCode": f"ct-ok-{TAG}", "clientUnit": "基线委托单位",
    "projectName": "基线项目", "constructionUnit": "基线施工单位",
    "witnessUnit": "基线见证单位", "witness": "基线见证人",
    "inspectionSpecialtyCode": "sp-ch003-seed",
}
st, body = call("POST", "/api/contracts", legal)
record("L-create", "合法基线创建", "POST /api/contracts", "6必填全+FK(specialty种子)",
       st, body, "无错——观察成功形状(状态码/回显)")
baseline_id = json.loads(body)["id"] if st == 200 else None
print("baseline contract id:", baseline_id)

# 基线读路径（详情+列表）各 1 条
if baseline_id:
    st, body = call("GET", f"/api/contracts/{baseline_id}")
    record("L-detail", "合法基线详情", f"GET /api/contracts/{baseline_id}", "基线id",
           st, body, "无错——基线读行为")
    st, body = call("GET", "/api/contracts")
    record("L-list", "合法基线列表", "GET /api/contracts", "无参",
           st, body, "无错——基线读行为(信封)")

# ---- 场景① 详情 404（不存在的合同 id）----
st, body = call("GET", f"/api/contracts/C-nonexist-{TAG}")
record("E1-detail-404", "详情请求不存在合同", f"GET /api/contracts/C-nonexist-{TAG}",
       "不存在 id", st, body, "业务语义(404 NOT_FOUND) or 透传?")

# ---- 场景② 创建必填校验（≥5 组）----
full = dict(legal)
full["contractCode"] = f"ct-v-{TAG}"
missing_groups = [
    ("M1-code", "缺 contractCode"),
    ("M2-clientUnit", "缺 clientUnit"),
    ("M3-projectName", "缺 projectName"),
    ("M4-constructionUnit", "缺 constructionUnit"),
    ("M5-witnessUnit", "缺 witnessUnit"),
    ("M6-witness", "缺 witness"),
    ("M7-all", "六必填全缺"),
]
for cid, desc in missing_groups:
    payload = {k: v for k, v in full.items()}
    drop = {
        "M1-code": ["contractCode"], "M2-clientUnit": ["clientUnit"],
        "M3-projectName": ["projectName"], "M4-constructionUnit": ["constructionUnit"],
        "M5-witnessUnit": ["witnessUnit"], "M6-witness": ["witness"],
        "M7-all": ["contractCode", "clientUnit", "projectName",
                    "constructionUnit", "witnessUnit", "witness"],
    }[cid]
    for k in drop:
        payload.pop(k, None)
    st, body = call("POST", "/api/contracts", payload)
    record(cid, f"创建必填校验：{desc}", "POST /api/contracts",
           "缺 " + ",".join(drop), st, body, "业务语义(400) or 透传?")

# 附加：空串等价缺失 + status 非法枚举（同 400 语义面）
payload = dict(full); payload["contractCode"] = ""
st, body = call("POST", "/api/contracts", payload)
record("M8-empty-code", "创建必填校验：contractCode 空串", "POST /api/contracts",
       "contractCode=''", st, body, "业务语义(400) or 透传?")

payload = dict(full); payload["status"] = "banana"
st, body = call("POST", "/api/contracts", payload)
record("M9-bad-status", "创建必填校验：status 非法枚举", "POST /api/contracts",
       "status='banana'", st, body, "业务语义(400) or 透传?")

# ---- 场景③ FK RESTRICT 拒删 ----
# 1) 经 API 建被引用合同
ref = dict(legal); ref["contractCode"] = f"ct-ref-{TAG}"
st, body = call("POST", "/api/contracts", ref)
ref_id = json.loads(body)["id"] if st == 200 else None
print("ref contract id:", ref_id)
# 2) SQL 直插 sample_receipts 引用行（category_code 指向种子 report_names）
sql("""INSERT INTO sample_receipts
       (id, contract_id, commission_code, commission_date, category_code,
        received_by, sample_source, test_category, tenant_id)
       VALUES (%s, %s, %s, '2026-12-16', 'rn-ch003-seed', '收样人', '送检', '见证取样', %s)""",
    (f"SR-{TAG}-001", ref_id, f"wt-{TAG}-001", TENANT))
cnt = sql("SELECT count(*) FROM sample_receipts WHERE contract_id = %s", (ref_id,))[0][0]
print("sample_receipts rows referencing contract:", cnt)
# 3) DELETE 被引用合同 → 观察
st, body = call("DELETE", f"/api/contracts/{ref_id}")
record("E2-delete-fk", "删除被接样引用的合同(FK RESTRICT)", f"DELETE /api/contracts/{ref_id}",
       f"引用行 sample_receipts x{cnt}", st, body,
       "PG 23503 透传(500 INTERNAL) or 业务语义(409/422)?")
# 4) 收尾对照：删无引用合同（204 基线）
if baseline_id:
    st, body = call("DELETE", f"/api/contracts/{baseline_id}")
    record("L-delete", "删除无引用合同(对照)", f"DELETE /api/contracts/{baseline_id}",
           "零引用行", st, body, "无错——删除成功形状")
# 5) 再删已删合同 → 404 对照
st, body = call("DELETE", f"/api/contracts/{baseline_id}")
record("E3-delete-404", "删除不存在合同(对照)", f"DELETE /api/contracts/{baseline_id}",
       "已删 id", st, body, "业务语义(404) or 其他?")

# ---- 场景④ 更新合同如实探测（功能树记「开发中」）----
upd = dict(legal); upd["contractCode"] = f"ct-u-{TAG}"
st, body = call("POST", "/api/contracts", upd)
upd_id = json.loads(body)["id"] if st == 200 else None
print("update-probe contract id:", upd_id)
st, body = call("PUT", f"/api/contracts/{upd_id}", {"projectName": "更新后项目名"})
record("E4-update-exists", "更新合同(PUT 真实行为——功能树记开发中)", f"PUT /api/contracts/{upd_id}",
       "projectName 单字段", st, body, "路由存在? 200 生效? 405/501 未上线?")
if st == 200:
    st2, body2 = call("GET", f"/api/contracts/{upd_id}")
    back = json.loads(body2).get("projectName")
    print("update persisted check, projectName now:", back)
# 更新不存在 id
st, body = call("PUT", f"/api/contracts/C-nonexist-{TAG}", {"projectName": "x"})
record("E5-update-404", "更新不存在合同(对照)", f"PUT /api/contracts/C-nonexist-{TAG}",
       "不存在 id", st, body, "业务语义(404) or 其他?")
# 更新 status 非法枚举
st, body = call("PUT", f"/api/contracts/{upd_id}", {"status": "banana"})
record("E6-update-bad-status", "更新合同 status 非法枚举", f"PUT /api/contracts/{upd_id}",
       "status='banana'", st, body, "业务语义(400) or 其他?")

with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "results.json"),
          "w", encoding="utf-8") as f:
    json.dump(results, f, ensure_ascii=False, indent=2)
print("results.json written:", len(results), "cases")
