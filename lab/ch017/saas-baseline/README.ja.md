# SaaS マルチテナント・マルチアプリケーション ID プラットフォーム Go クライアント

[English](README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | 日本語

SaaS マルチテナント・マルチアプリケーション ID プラットフォーム Go クライアント(`saas-identity-platform-go`)——システム位置づけの一文(未定)。

本リポジトリは『(書籍情報未定)』のケース(未定)の実行可能な付属プロジェクトであり、書籍コードブロックの **source of truth** です。

## クイックスタート

```bash
# 前提:go 1.25+ が PATH 上にあること(ローカルは scoop で 1.27.3 を導入、GOPROXY=goproxy.cn)
go test ./...                          # 全量テスト(サードパーティ依存ゼロ。Key なし / Docker なし / ネットワークなしで実行可)
SERVER_PORT=5111 go run ./cmd/server   # ローカル起動(SERVER_PORT 欠落時は fail-fast で終了)
curl http://127.0.0.1:5111/health      # 生存確認:{"mode":"go","ok":true}
go build -o server.exe ./cmd/server    # 本番ビルド
```

ゲートは suite ルートディレクトリで実行します:`python scripts/gate.py -p saas-identity-platform-go`(L0-L5)。

## 機能特性

コア機能を機能ごとに列挙して説明します(`docs/functions/function-tree.md` 参照)。

提供済みインフラ:`GET /health` ファミリー統一生存確認エンドポイント + `SERVER_PORT` fail-fast ポート組み立て(REQ-2026-001。インフラ系エンドポイントは機能ツリーに入りません)。

## 技術スタック

| 技術 | バージョン |
| :--- | :--- |
| Go | 1.25+(go.mod 指令バージョン。ツールチェーン 1.27.3) |
| 依存 | サードパーティ依存ゼロ——四門(gofmt/vet/build/test)はすべてツールチェーン内蔵コマンドを使用 |

> 依存バージョンは `version-lock.json` の `version_lock` と一致させており、lock 外のライブラリは導入しません。

## 関連書籍および章マッピング

| 章 | 主題 | 対応ソースファイル |
| :--- | :--- | :--- |
| (未定) | | |

## クイックリンク

- [CLAUDE.md](CLAUDE.md) — 開発規約とコーディング規範
- [システムアーキテクチャ](docs/ARCHITECTURE.md) — 構造 / 境界 / データフロー / 意思決定
- [機能仕様](docs/functions/function-tree.md) — 機能名・説明・受入基準
- [今後の開発計画](PLAN.md) — TODO とイテレーション方針
- [更新履歴](CHANGELOG.md) — バージョン変更記録
