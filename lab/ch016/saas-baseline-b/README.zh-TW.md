# SaaS 多租戶多應用身份平臺 Go 端

[English](README.md) | [简体中文](README.zh-CN.md) | 繁體中文 | [日本語](README.ja.md)

SaaS 多租戶多應用身份平臺 Go 端（`saas-identity-platform-go`）——一句話系統定位（待補）。

本倉為《（書稿資訊待補）》案例（待補）的可執行配套工程，是書稿程式碼塊的 **source of truth**。

## 快速開始

```bash
# 前置：go 1.25+ 在 PATH（本机 scoop 装 1.27.3，GOPROXY=goproxy.cn）
go test ./...                          # 全量测试（零三方依赖，无 Key / 无 Docker / 无网可跑）
SERVER_PORT=5111 go run ./cmd/server   # 本地起服务（缺 SERVER_PORT 会 fail-fast 退出）
curl http://127.0.0.1:5111/health      # 探活：{"mode":"go","ok":true}
go build -o server.exe ./cmd/server    # 生产构建
```

門禁在 suite 根目錄跑：`python scripts/gate.py -p saas-identity-platform-go`（L0-L5）。

## 功能特性

按特性分點描述核心功能（見 `docs/functions/function-tree.md`）。

已交付基礎設施：`GET /health` 家族統一探活端點 + `SERVER_PORT` fail-fast 埠裝配（REQ-2026-001，基礎設施端點不進功能樹）。

## 技術棧

| 技術 | 版本 |
| :--- | :--- |
| Go | 1.25+（go.mod 指令版；工具鏈 1.27.3） |
| 依賴 | 零三方依賴——四門（gofmt/vet/build/test）全走工具鏈自帶命令 |

> 依賴版本與 `version-lock.json` 的 `version_lock` 一致，不引入 lock 外的庫。

## 配套書籍及章節對映

| 章 | 主題 | 對應原始檔 |
| :--- | :--- | :--- |
| （待補） | | |

## 快速連結

- [CLAUDE.md](CLAUDE.md) — 開發約定與編碼規範
- [系統架構.md](docs/ARCHITECTURE.md) — 結構 / 邊界 / 資料流 / 決策
- [功能規格.md](docs/functions/function-tree.md) — 功能名稱、描述與驗收標準
- [未來開發計劃](PLAN.md) — 待辦與迭代方向
- [更新日誌](CHANGELOG.md) — 版本變更記錄
