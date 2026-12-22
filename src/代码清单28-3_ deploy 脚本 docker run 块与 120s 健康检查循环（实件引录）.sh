# 摘自 v0.2.6-20261210 快照 deploy/lab-management-system-go.sh L193-199 与 L207-221 两段，中间 image prune/docker ps 段略；saas 同构，仅端口 5111 与脚本名不同。
echo "→ docker run"
docker run -d \
  --name "$CONTAINER_NAME" \
  --restart unless-stopped \
  -p "127.0.0.1:5211:5211" \
  --env-file "$BASE/go.env" \
  "$IMAGE"

# 健康检查: 直接 wget /health 探 200。容器死亡提前终止循环, 立刻报失败。
i=0
while [ $i -lt 120 ]; do
  if wget --tries=1 --timeout=3 -q "http://127.0.0.1:5211/health" -O /dev/null 2>/dev/null; then
    echo "→ /health 200 (host 127.0.0.1:5211) after ${i}s"
    break
  fi
  if ! docker inspect --format='{{.State.Running}}' "$CONTAINER_NAME" 2>/dev/null | grep -q true; then
    echo "→ container not running, logs:"
    docker logs --tail 30 "$CONTAINER_NAME"
    exit 1
  fi
  i=$((i+1))
  sleep 1
done