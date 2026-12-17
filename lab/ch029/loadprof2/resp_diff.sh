#!/usr/bin/env bash
# 用途: ch029 B2 臂行为等价验证——起指定 server 可执行，同 token/同请求捕获三端点+错误路径响应
# 输入: $1=server 可执行绝对路径  $2=响应输出目录（resp-prefix / resp-fix1 / resp-fix2）
# Output: $2/ 下 login_admin.json/login_norm.json/resp_*.txt/server.log
# 是否确定性: 响应捕获确定性（同库同 token 同响应；login 响体 accessToken 为易变字段，比对侧归一化）
# 复用提示: xr-know-029 ch029 B2 臂；先 seed_db.py 后跑；比对用 diff -r 或 compare_resp.sh
set -u
SRV="$1"; OUT="$2"
DIR="$(cd "$(dirname "$0")" && pwd)"
mkdir -p "$OUT"
PY="C:/ProgramData/anaconda3/python.exe"

BASE="http://127.0.0.1:5111"
export SERVER_PORT=5111
export DATABASE_URL='postgresql://postgres:postgres@127.0.0.1:54321/x029_ch029_verify'
export JWT_SIGNING_KEY='dev-key-32-bytes-minimum-length!'
export JWT_ISSUER='saas-identity-platform'
export JWT_AUDIENCE='saas-identity-platform-clients'
export JWT_TTL_SECONDS=3600
export SAAS_CORS_ALLOWED_ORIGINS='http://localhost:5101'
unset GOMAXPROCS

wait_up() {
  for i in $(seq 1 40); do
    code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/health" 2>/dev/null)
    [ "$code" = "200" ] && return 0
    sleep 0.5
  done
  return 1
}

"$SRV" >"$OUT/server.log" 2>&1 &
SPID=$!
if ! wait_up; then
  echo "NG: 服务未起"
  kill $SPID 2>/dev/null
  exit 1
fi

# 双 login（响应含易变 accessToken，归一化在比对侧做）
curl -s -X POST -H 'Content-Type: application/json' \
  -d '{"username":"adminuser","password":"Passw0rd!23","clientId":"bench-client"}' \
  "$BASE/api/v1/auth/login" >"$OUT/login_admin.json"
curl -s -X POST -H 'Content-Type: application/json' \
  -d '{"username":"benchuser","password":"Passw0rd!23","clientId":"bench-client"}' \
  "$BASE/api/v1/auth/login" >"$OUT/login_norm.json"
TOKEN_ADMIN=$("$PY" "$DIR/extract_token.py" "$OUT/login_admin.json")
TOKEN_NORM=$("$PY" "$DIR/extract_token.py" "$OUT/login_norm.json")
if [ -z "$TOKEN_ADMIN" ] || [ -z "$TOKEN_NORM" ]; then
  echo "NG: login 未取到 token"
  kill $SPID 2>/dev/null
  exit 1
fi

cap() { # $1=名称 其余=curl 参数；响应+状态码一并落盘
  local name="$1"; shift
  curl -s -w '\n__HTTP_CODE=%{http_code}__\n' "$@" >"$OUT/resp_${name}.txt"
}

# 200 主路径（admin token 来自 prefix build 对 fix build 同样有效——JWT_SIGNING_KEY 同，验签只看 key）
cap list_admin  -H "Authorization: Bearer $TOKEN_ADMIN" "$BASE/api/v1/admin/tenants?page=1&pageSize=10"
cap menus_norm  -H "Authorization: Bearer $TOKEN_NORM" "$BASE/api/v1/me/menus?clientId=bench-client"
# create 400 路径（写路径 200 响体含服务端 UUID/时间戳不可逐字节比，400 确定性响应替代；DTO 走 Camelize 的形状由 list 覆盖）
cap create_400  -X POST -H "Authorization: Bearer $TOKEN_ADMIN" -H 'Content-Type: application/json' -d '{}' "$BASE/api/v1/admin/tenants"
# 错误路径（覆盖 splitSegments 各分支）
cap unauth_401  "$BASE/api/v1/admin/tenants?page=1&pageSize=10"
cap badseg2_401 -H "Authorization: Bearer aa.bb" "$BASE/api/v1/me/menus?clientId=bench-client"
cap badseg4_401 -H "Authorization: Bearer a.b.c.d" "$BASE/api/v1/me/menus?clientId=bench-client"
cap badb64_401  -H "Authorization: Bearer abc.def.ghi" "$BASE/api/v1/me/menus?clientId=bench-client"
cap badsig_401  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ4In0.zzz" "$BASE/api/v1/me/menus?clientId=bench-client"
cap algnone_401 -H "Authorization: Bearer eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiJ4In0.zzz" "$BASE/api/v1/me/menus?clientId=bench-client"

kill $SPID 2>/dev/null
wait $SPID 2>/dev/null
echo "CAPTURE_DONE $OUT"
