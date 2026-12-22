# 摘自 saas-identity-platform-go@v0.2.6-20261215 快照 Dockerfile；lab-management-system-go@v0.2.6-20261210 逐字同构，仅端口 5111/5211 与 REQ 编号不同。
FROM golang:1.27-alpine AS builder
WORKDIR /app

# 缓存友好分层：先拷 go.mod + go.sum（依赖下载层），再拷源码
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app/bin/server ./cmd/server

FROM alpine:3 AS runtime
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 appuser

COPY --from=builder /app/bin/server /app/server

USER appuser
ENV TZ=UTC

EXPOSE 5111

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:5111/health || exit 1

ENTRYPOINT ["/app/server"]