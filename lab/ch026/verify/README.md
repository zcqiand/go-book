# ch026 verify — 宿主 CGO 对照实测工程（B1′ 臂）

> 用途：ch026《容器化 Docker 与静态二进制》备料实测。原 B1 四项镜像实测因宿主无 Docker 降级为 B1′：CGO 0/1 宿主真编译对照（本工程）+ Docker 面可复现步骤文档（`chapters/_work/receipts-ch026/repro-docker-steps.md`）。
> 输入：saas-identity-platform-go@v0.2.6-20261215、lab-management-system-go@v0.2.6-20261210 冻结 tag 快照（build-src/ 内，git -c core.autocrlf=false archive 抽取，blob-hash 全树对拍零差：saas 152 件 / lab 162 件）。
> Output：artifacts/ 四件产物（{saas,lab}-cgo{0,1}.exe）、raw/ 命令+输出逐字、results.json 汇总台账。
> 是否确定性：编译受缓存影响时长不定，产物字节确定（同输入同 tag 同工具链）；读数以 raw/ 逐字为准。
> 复用提示：换 tag 复测时重抽快照替换 build-src/，重跑 results.json 中四条 build 命令即可；快照目录禁 -mod=mod、禁手改任何文件。

## 目录

- `build-src/saas/`、`build-src/lab/` — 冻结 tag 只读快照（禁改）
- `artifacts/` — 四件编译产物
- `raw/` — 每步命令逐字+输出逐字
- `results.json` — 实测汇总
- `docker/single-stage.Dockerfile` — 写作期新增教学夹具（单阶段基线对照，配合 repro-docker-steps.md 使用）
