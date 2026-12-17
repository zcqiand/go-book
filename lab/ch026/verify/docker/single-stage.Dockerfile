# =============================================================================
# 写作期新增教学夹具（ch026 单阶段基线对照）——非两仓生产件。
#
# 用途：与两仓生产多阶段 Dockerfile 做体积对照。把本文件与目标仓快照同放
#       构建上下文根（或用 docker build -f 指向本文件、上下文=快照目录），
#       构建「单阶段镜像」：golang 全量工具链直接进最终镜像。
#
# 观察：与多阶段产物镜像对比 docker images 的 SIZE 列并记录两者读数
#       （预期值留白——记录实值，不预估）。
#
# 说明：不设 USER 非 root 化、不装 ca-certificates/tzdata、不设 HEALTHCHECK
#       ——这是**故意的**教学基线：单阶段教学的对照点就是「生产化差异全在
#       第二阶段」。
# =============================================================================

FROM golang:1.27-alpine
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app/bin/server ./cmd/server

# EXPOSE 值按目标仓改：saas-identity-platform-go=5111，lab-management-system-go=5211
EXPOSE 5111

ENTRYPOINT ["/app/bin/server"]
