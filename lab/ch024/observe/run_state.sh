#!/usr/bin/env bash
# run_state.sh — ch024 定位演练请求序列（State1 直连 :5111 / State2 经 slog 代理 :5214）。
# 用法: run_state.sh <base-url> <out-prefix> <raw-dir>
# 输出: <raw-dir>/<out-prefix>-sequence.md（命令+响应原值逐条）、token 落 _work。
set -euo pipefail
BASE="$1"; PREFIX="$2"; RAW="$3"
OUT="$RAW/$PREFIX-sequence.md"
BODY_LOGIN='{"username":"ch024_bob","password":"dev123456","clientId":"ch024-console"}'
TENANT_A="c2400000-0000-4000-8000-000000000002"
TENANT_B="c2400000-0000-4000-8000-000000000003"

echo "# $PREFIX 请求序列（base=$BASE，$(date '+%Y-%m-%dT%H:%M:%S%z')）" > "$OUT"

step () { # step <标题> <curl...>
  local title="$1"; shift
  echo "" >> "$OUT"
  echo "## $title" >> "$OUT"
  echo '```' >> "$OUT"
  echo "curl -s -i $(printf '%q ' "$@")" >> "$OUT"
  echo '```' >> "$OUT"
  echo '```' >> "$OUT"
  curl -s -i "$@" | tee -a "$OUT"
  echo '```' >> "$OUT"
}

step "R1 登录 POST /api/v1/auth/login" \
  -X POST -H 'Content-Type: application/json' -d "$BODY_LOGIN" "$BASE/api/v1/auth/login"

TOKEN_A=$(curl -s -X POST -H 'Content-Type: application/json' -d "$BODY_LOGIN" "$BASE/api/v1/auth/login" \
  | python -c "import sys,json;print(json.load(sys.stdin)['accessToken'])")
echo "$TOKEN_A" > "$(dirname "$0")/token_a.txt"

step "R2 列我的租户 GET /api/v1/me/tenants（token=租户甲）" \
  -H "Authorization: Bearer $TOKEN_A" "$BASE/api/v1/me/tenants"

step "R3 切换租户 POST /api/v1/me/tenants/<乙>/switch（token=租户甲）" \
  -X POST -H "Authorization: Bearer $TOKEN_A" "$BASE/api/v1/me/tenants/$TENANT_B/switch"

TOKEN_B=$(curl -s -X POST -H "Authorization: Bearer $TOKEN_A" "$BASE/api/v1/me/tenants/$TENANT_B/switch" \
  | python -c "import sys,json;print(json.load(sys.stdin)['accessToken'])")
echo "$TOKEN_B" > "$(dirname "$0")/token_b.txt"

step "R4 查菜单 GET /api/v1/me/menus（新 token，租户乙）" \
  -H "Authorization: Bearer $TOKEN_B" "$BASE/api/v1/me/menus"

# R5 报障场景复现：用户自述「已切到乙」，前端实际仍带旧租户甲 token 查菜单
step "R5 查菜单 GET /api/v1/me/menus（旧 token=租户甲，报障复现）" \
  -H "Authorization: Bearer $TOKEN_A" "$BASE/api/v1/me/menus"

echo "" >> "$OUT"
echo "（序列完成）" >> "$OUT"
echo "STATE_RUN_DONE $PREFIX"
