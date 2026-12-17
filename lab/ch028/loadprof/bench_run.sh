#!/usr/bin/env bash
# 用途: ch028 GOMAXPROCS 压测驱动——四档 {1,2,4,默认} 各起一次 saas 服务，每档 /health 200 记录+login 取 token+两端点各压 3 轮
# 输入: 本目录 loadprof.exe/server.exe；隔离库 x029_ch028_verify 已灌种子(127.0.0.1:54321)
# Output: bench-raw/<档>_<端点>_r<N>.json 逐轮原始+health_<档>.txt+/health、login 记录；stdout 汇总
# 是否确定性: 否(性能测量)；同参可复跑
# 复用提示: 仅 xr-know-029 ch028 备料 B 臂；Git Bash 下运行
set -u
DIR="$(cd "$(dirname "$0")" && pwd)"
RAW="$DIR/bench-raw"
mkdir -p "$RAW"

BASE="http://127.0.0.1:5111"
export SERVER_PORT=5111
export DATABASE_URL='postgresql://postgres:postgres@127.0.0.1:54321/x029_ch028_verify'
export JWT_SIGNING_KEY='dev-key-32-bytes-minimum-length!'
export JWT_ISSUER='saas-identity-platform'
export JWT_AUDIENCE='saas-identity-platform-clients'
export JWT_TTL_SECONDS=3600
export SAAS_CORS_ALLOWED_ORIGINS='http://localhost:5101'

BIZ_PATH="/api/v1/admin/tenants?page=1&pageSize=10"
HEALTH_C=50
HEALTH_D=5s
BIZ_C=20
BIZ_D=5s
ROUNDS=3

wait_up() {
  for i in $(seq 1 40); do
    code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/health" 2>/dev/null)
    [ "$code" = "200" ] && return 0
    sleep 0.5
  done
  return 1
}

run_gomaxprocs() {
  local label="$1"; shift
  if [ "$#" -gt 0 ]; then
    export GOMAXPROCS="$1"
  else
    unset GOMAXPROCS
  fi

  echo "=== 档 $label (GOMAXPROCS=${GOMAXPROCS:-unset}) ==="
  "$DIR/server.exe" >"$RAW/server_${label}.log" 2>&1 &
  local spid=$!

  if ! wait_up; then
    echo "NG: 服务未起"
    kill $spid 2>/dev/null
    return 1
  fi

  # /health 200 逐字记录
  curl -s -w '\nHTTP_CODE=%{http_code}\n' "$BASE/health" >"$RAW/health_${label}.txt"
  echo "/health: $(cat "$RAW/health_${label}.txt" | tr '\n' ' ')"

  # login 取 token
  curl -s -X POST -H 'Content-Type: application/json' \
    -d '{"username":"benchuser","password":"Passw0rd!23","clientId":"bench-client"}' \
    "$BASE/api/v1/auth/login" >"$RAW/login_${label}.json"
  local token
  token=$("C:/ProgramData/anaconda3/python.exe" "$DIR/extract_token.py" "$RAW/login_${label}.json")
  if [ -z "$token" ] || [ "$token" = "null" ]; then
    echo "NG: login 未取到 token"
    kill $spid 2>/dev/null
    return 1
  fi
  echo "token: ${token:0:20}... (len=${#token})"

  # 压测：/health 与轻业务端点各 ROUNDS 轮
  for r in $(seq 1 $ROUNDS); do
    "$DIR/loadprof.exe" -url "$BASE/health" -c $HEALTH_C -d $HEALTH_D \
      >"$RAW/${label}_health_r${r}.json"
    echo "health r$r: $(cat "$RAW/${label}_health_r${r}.json")"
  done
  for r in $(seq 1 $ROUNDS); do
    "$DIR/loadprof.exe" -url "$BASE$BIZ_PATH" -c $BIZ_C -d $BIZ_D -token "$token" \
      >"$RAW/${label}_biz_r${r}.json"
    echo "biz r$r: $(cat "$RAW/${label}_biz_r${r}.json")"
  done

  kill $spid 2>/dev/null
  wait $spid 2>/dev/null
  sleep 1
  return 0
}

run_gomaxprocs g1 1
run_gomaxprocs g2 2
run_gomaxprocs g4 4
run_gomaxprocs gdef ""

echo "ALL_DONE"
