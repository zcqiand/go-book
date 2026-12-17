# ch026 Docker 构建面可复现实验步骤

> **写作期未实测（宿主无 Docker），以下为可复现实验步骤。**
> 2026-12-18 B1′ 臂落盘。本文档只给步骤与观察点，**不含任何体积数字与时长数字**——所有读数留待复现者实测后填入自己的台账。观察点一律写「记录 X 与 Y 并对比」，不写预期值。
> 依赖：Docker Desktop（或等价容器引擎）就绪、可访问镜像仓库拉取基础镜像、双仓冻结 tag 见下。

## 冻结 tag 与快照准备（所有步骤共用）

```bash
# 真根（只读使用，禁在真根内构建）
#   saas: D:\qiand-life\1-projects\xr-code-suite\output\saas-identity-platform-go  @ v0.2.6-20261215
#   lab : D:\qiand-life\1-projects\xr-code-suite\output\lab-management-system-go   @ v0.2.6-20261210

# 在各自的 verify 工作目录内抽快照（Windows 必须 -c core.autocrlf=false，
# 否则 CRLF 转换使全文件 sha256 全变，对拍呈伪 diff）：
cd <repo-真根>
git -c core.autocrlf=false archive v0.2.6-20261215 | tar -x -C <verify>/build-ctx/saas
git -c core.autocrlf=false archive v0.2.6-20261210 | tar -x -C <verify>/build-ctx/lab

# 快照对拍（防抽取层损伤）：逐件 git hash-object 对拍 git ls-tree -r <tag> 第 3 列，零差为过。
```

纪律：构建上下文=快照目录只读使用；**禁在快照目录内新增任何文件**（单阶段夹具 Dockerfile 放 verify 工程内，用 `docker build -f` 指定）；禁 `GOFLAGS=-mod=mod` 触碰快照。

---

## 一、多阶段构建复跑（两仓 Dockerfile 原样）

```bash
# saas
docker build -t x029/ch026:saas-ms <verify>/build-ctx/saas
# lab
docker build -t x029/ch026:lab-ms <verify>/build-ctx/lab
```

- 构建时长：记录每条 build 命令起止（复现者自选计时法），并**同 tag 二次构建一次**记录二次时长——首次 vs 二次的差即构建缓存影响，如实记录缓存态。
- 环境面：记录 BuildKit 是否启用（`docker info` 的 buildkit/Driver 字段或 build 输出头部 `[+] Building` 标记）；有无 BuildKit 分开登记，不混记。
- 读数方法：

```bash
docker images x029/ch026 --format "table {{.Repository}}\t{{.Tag}}\t{{.ID}}\t{{.Size}}"
docker history x029/ch026:saas-ms          # 逐层读数，观察 runtime 段各层
docker inspect x029/ch026:saas-ms --format '{{.Id}} {{.Architecture}}'
```

- 观察点：记录 saas-ms 与 lab-ms 的 SIZE、IMAGE ID、层数（docker history 行数），并对比。
- 任何拉取基础镜像失败（网络等）：失败原文逐字记录、记录重试次数与最终结果，禁改口径。

## 二、单阶段基线对照夹具（教学对照）

夹具全文（写作期新增教学夹具，非两仓生产件；源件=verify 工程 `docker/single-stage.Dockerfile`）：

```dockerfile
FROM golang:1.27-alpine
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app/bin/server ./cmd/server

# EXPOSE 值按目标仓改：saas=5111，lab=5211
EXPOSE 5111

ENTRYPOINT ["/app/bin/server"]
```

构建（夹具文件在 verify 工程，上下文仍=快照目录，`-f` 指定）：

```bash
docker build -f <verify>/docker/single-stage.Dockerfile -t x029/ch026:saas-single <verify>/build-ctx/saas
docker build -f <verify>/docker/single-stage.Dockerfile -t x029/ch026:lab-single <verify>/build-ctx/lab
```

- 读数：同上 `docker images` 逐字记录四件（saas-ms / saas-single / lab-ms / lab-single）的 SIZE 与 IMAGE ID。
- 观察点：记录 ms 与 single 的 SIZE 差（同仓内对比，ms−single 与 single÷ms 两个口径都记录）；记录夹具与生产 Dockerfile 的差异点清单（非 root USER、ca-certificates/tzdata、HEALTHCHECK 有无）。
- 该夹具故意不含生产化件——对照点就是「生产化差异全在多阶段的第二阶段」。

## 三、scratch / alpine 路线对照变体

scratch 变体夹具（写作期新增教学夹具；宿主机为 windows/amd64 时注意 `--platform linux/amd64` 或在 Linux 构建机执行，二进制需与 runtime 平台一致——多阶段 builder 段天然保证，scratch 手动 COPY 路线需自行保证，判据见观察点）：

```dockerfile
# 静态二进制来源两选一：
#   A. 复用步骤一 ms 镜像的 builder 段产物：docker create + docker cp 取出 /app/bin/server
#   B. 宿主 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build 交叉编译（本臂 Windows 宿主已验证
#      CGO 开关对纯 Go 依赖树的产物影响，交叉编译读数归复现者实测）
FROM scratch
WORKDIR /app
# 时区与 TLS 根证书：scratch 无 tzdata/ca-certificates，需随二进制一并 COPY
#   （从 alpine 容器 cp /usr/share/zoneinfo 与 /etc/ssl/certs/ca-certificates.crt，
#    或应用侧改用 Go 内嵌 time/tzdata 与 x509 系统池替代方案——两条路线都记录）
COPY server /app/server
COPY zoneinfo/ /usr/share/zoneinfo/
COPY ca-certificates.crt /etc/ssl/certs/
# EXPOSE 值按目标仓改：saas=5111，lab=5211
EXPOSE 5111
ENTRYPOINT ["/app/server"]
```

alpine 基础镜像对照变体：直接以 `alpine:3` 为 FROM、COPY 静态二进制（即生产 Dockerfile 第二阶段形态），不再 builder 段。

```bash
docker build -f <verify>/docker/scratch.Dockerfile -t x029/ch026:saas-scratch <verify>/build-ctx/scratch-saas
docker build -t x029/ch026:saas-alpine-only <verify>/build-ctx/alpine-only-saas
```

- 观察点：记录 scratch / alpine-only / saas-ms 三者 SIZE 并对比；`docker history` 记录三者层数并对比；记录 scratch 变体容器 `docker run` 的实际行为（缺证书/时区时的报错原文，若出现）。
- 判据提醒：scratch 产物是否真静态，用 `go version -m`（宿主交叉件）或容器内 `./server --help` 能否直接启动验证，记录验证方式与结果。

## 四、启动计时方法（容器启动→端口可连→探活 2xx）

前置事实（两仓 Dockerfile 头注在案）：两服务装配期对 DATABASE_URL 急连（gorm.Open fail-fast，禁 env 默认值兜底）。启动计时必须注入**可连的** DATABASE_URL，否则记录到的就是 fail-fast 退出而非服务启动——两种口径分开登记，禁混。

```bash
# 计时脚本骨架（复现者按平台落 _work/scripts/，禁止把实测数值写死进脚本）：
#   t0 = docker run -d --env DATABASE_URL=<可连PG> --env SERVER_PORT=<仓内定值> -p <host-port>:<容器端口> x029/ch026:saas-ms
#   循环探测：curl/wget http://127.0.0.1:<host-port>/health 直到 HTTP 2xx
#   t1 = 首个 2xx 时刻；ready = t1 - t0
#   重复 3 次取 avg；第 1 次为冷启动（镜像层首次展开）单独标注，
#   avg 口径=剔除冷启动首跑、取后两次平均——口径在复现台账里写死，禁混 median/P95。
docker logs <container> --tail 50   # 就绪/失败原文逐字留档
```

- 观察点：记录 ready（avg 口径）与冷启动首跑值并对比；记录 ms / single / scratch 三形各自的 ready 并对比；记录 HEALTHCHECK 从 start-period 到 healthy 的 `docker inspect --format '{{.State.Health.Status}}'` 变化轨迹。
- 失败面：无 PG 可连时，记录 fail-fast 退出码与日志原文——这也是真实读数，如实登记口径为「fail-fast 路径」而非启动路径。
