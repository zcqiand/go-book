#!/usr/bin/env bash
# 用途: ch029 P95/P99 基线压测驱动——进程直起一次 saas（GOMAXPROCS 默认），三端点各压 3 轮
# 输入: 本目录 loadprof2.exe/server.exe；隔离库 x029_ch029_verify 已灌种子(127.0.0.1:54321)
# Output: bench-raw/ 下逐轮原始 JSON+health/login 记录+server log；stdout 汇总
# 是否确定性: 否(性能测量)；同参可复跑
# 复用提示: xr-know-029 ch029 备料 B 臂；Git Bash 下运行
set -u
DIR="$(cd "$(dirname "$0")" && pwd)"
RAW="$DIR/bench-raw"
mkdir -p "$RAW"

BASE="http://127.0.0.1:5111"
export SERVER_PORT=5111
export DATABASE_URL='postgresql://postgres:postgres@127.0.0.1:54321/x029_ch029_verify'
export JWT_SIGNING_KEY='dev-key-32-bytes-minimum-length!'
export JWT_ISSUER='saas-identity-platform'
export JWT_AUDIENCE='saas-identity-platform-clients'
export JWT_TTL_SECONDS=3600
export SAAS_CORS_ALLOWED_ORIGINS='http://localhost:5101'
unset GOMAXPROCS  # 默认档（本机 12 逻辑核）

LIST_PATH="/api/v1/admin/tenants?page=1&pageSize=10"
CREATE_BODY='{"tenantKey":"load-t-{N}","name":"Load Tenant {N}"}'
MENUS_PATH="/api/v1/me/menus?clientId=bench-client"
LIST_C=20;  LIST_D=5s
CREATE_C=10; CREATE_D=5s
MENUS_C=20;  MENUS_D=5s
ROUNDS=3
# create 轮 -n0 基址（env N0BASE 可覆盖；ch029 B3 终测用 400000 新段避免撞历史 load-t-* 键）
N0BASE="${N0BASE:-100000}"

wait_up() {
  for i in $(seq 1 40); do
    code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/health" 2>/dev/null)
    [ "$code" = "200" ] && return 0
    sleep 0.5
  done
  return 1
}

login() {  # $1=username $2=raw 文件名 → stdout token
  curl -s -X POST -H 'Content-Type: application/json' \
    -d "{\"username\":\"$1\",\"password\":\"Passw0rd!23\",\"clientId\":\"bench-client\"}" \
    "$BASE/api/v1/auth/login" >"$RAW/$2.json"
  "C:/ProgramData/anaconda3/python.exe" "$DIR/extract_token.py" "$RAW/$2.json"
}

"$DIR/server.exe" >"$RAW/server.log" 2>&1 &
SPID=$!
if ! wait_up; then
  echo "NG: 服务未起"
  kill $SPID 2>/dev/null
  exit 1
fi

curl -s -w '\nHTTP_CODE=%{http_code}\n' "$BASE/health" >"$RAW/health.txt"
echo "/health: $(tr '\n' ' ' <"$RAW/health.txt")"

TOKEN_ADMIN=$(login adminuser login_admin)
TOKEN_NORM=$(login benchuser login_norm)
if [ -z "$TOKEN_ADMIN" ] || [ "$TOKEN_ADMIN" = "null" ] || [ -z "$TOKEN_NORM" ] || [ "$TOKEN_NORM" = "null" ]; then
  echo "NG: login 未取到 token"
  kill $SPID 2>/dev/null
  exit 1
fi
echo "token_admin: ${TOKEN_ADMIN:0:16}... token_norm: ${TOKEN_NORM:0:16}..."

# 冒烟各 1 次确认 200（不做正式轮次）
echo "smoke list:  $(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $TOKEN_ADMIN" "$BASE$LIST_PATH")"
echo "smoke create: $(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer $TOKEN_ADMIN" -H 'Content-Type: application/json' -d '{"tenantKey":"smoke-t-1","name":"Smoke Tenant 1"}' "$BASE/api/v1/admin/tenants")"
echo "smoke menus: $(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $TOKEN_NORM" "$BASE$MENUS_PATH")"

for r in $(seq 1 $ROUNDS); do
  "$DIR/loadprof2.exe" -url "$BASE$LIST_PATH" -c $LIST_C -d $LIST_D -token "$TOKEN_ADMIN" \
    >"$RAW/list_r${r}.json"
  echo "list r$r: $(cat "$RAW/list_r${r}.json")"
done
for r in $(seq 1 $ROUNDS); do
  # -n0 互斥区间: 每轮序号空间隔离（首跑曾因序号重数撞 uk_tenant_key 全 500，工装修复后重跑）
  N0=$(( (r - 1) * 100000 + N0BASE ))
  "$DIR/loadprof2.exe" -url "$BASE/api/v1/admin/tenants" -method POST -body "$CREATE_BODY" \
    -c $CREATE_C -d $CREATE_D -n0 $N0 -token "$TOKEN_ADMIN" \
    >"$RAW/create_r${r}.json"
  echo "create r$r: $(cat "$RAW/create_r${r}.json")"
done
for r in $(seq 1 $ROUNDS); do
  "$DIR/loadprof2.exe" -url "$BASE$MENUS_PATH" -c $MENUS_C -d $MENUS_D -token "$TOKEN_NORM" \
    >"$RAW/menus_r${r}.json"
  echo "menus r$r: $(cat "$RAW/menus_r${r}.json")"
done

kill $SPID 2>/dev/null
wait $SPID 2>/dev/null
echo "ALL_DONE"
