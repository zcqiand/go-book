# SaaS Multi-Tenant Multi-Application Identity Platform · Go Client

English | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md)

SaaS multi-tenant multi-application identity platform, Go client (`saas-identity-platform-go`) — one-line system positioning (TBD).

This repo is the runnable companion project for the case in "(book info TBD)" (TBD), and is the **source of truth** for the book's code blocks.

## Quick Start

```bash
# Prereq: go 1.25+ on PATH (locally installed 1.27.3 via scoop, GOPROXY=goproxy.cn)
go test ./...                          # Full test suite (zero third-party deps; runs without Key / Docker / network)
SERVER_PORT=5111 go run ./cmd/server   # Start server locally (missing SERVER_PORT fails fast and exits)
curl http://127.0.0.1:5111/health      # Liveness probe: {"mode":"go","ok":true}
go build -o server.exe ./cmd/server    # Production build
```

The gate runs from the suite root directory: `python scripts/gate.py -p saas-identity-platform-go` (L0-L5).

## Features

Core features described point by point (see `docs/functions/function-tree.md`).

Delivered infrastructure: the `GET /health` family-unified liveness endpoint + `SERVER_PORT` fail-fast port wiring (REQ-2026-001; infrastructure endpoints are not part of the function tree).

## Tech Stack

| Tech | Version |
| :--- | :--- |
| Go | 1.25+ (go.mod directive version; toolchain 1.27.3) |
| Dependencies | Zero third-party dependencies — all four gates (gofmt/vet/build/test) use toolchain built-in commands |

> Dependency versions match `version_lock` in `version-lock.json`; do not introduce libraries outside the lock.

## Companion Book & Chapter Mapping

| Chapter | Topic | Source files |
| :--- | :--- | :--- |
| (TBD) | | |

## Quick Links

- [CLAUDE.md](CLAUDE.md) — development conventions and coding standards
- [Architecture](docs/ARCHITECTURE.md) — structure / boundaries / data flow / decisions
- [Function spec](docs/functions/function-tree.md) — feature names, descriptions and acceptance criteria
- [Future plans](PLAN.md) — backlog and iteration direction
- [Changelog](CHANGELOG.md) — version change history
