# Construction Engineering Laboratory Management System · Go Client

[简体中文](README.md) | [繁體中文](README.zh-TW.md) | English | [日本語](README.ja.md)

Construction Engineering Laboratory Management System, Go client (`lab-management-system-go`) — one-line system positioning (TBD).

This repository is the runnable companion project of the case (TBD) in "(book info TBD)", and serves as the **source of truth** for the book's code blocks.

## Quick Start

```bash
# Prerequisite: go 1.25+ on PATH (locally installed 1.27.3 via scoop, GOPROXY=goproxy.cn)
go test ./...                          # Full test suite (zero third-party deps; runs with no keys / no Docker / no network)
SERVER_PORT=5211 go run ./cmd/server   # Run the service locally (missing SERVER_PORT exits fail-fast)
curl http://127.0.0.1:5211/health      # Liveness probe: {"mode":"go","ok":true}
go build -o server.exe ./cmd/server    # Production build
```

Run the gate from the suite root: `python scripts/gate.py -p lab-management-system-go` (L0-L5).

## Features

Core functionality described feature by feature (see `docs/functions/function-tree.md`).

Delivered infrastructure: the family-unified `GET /health` liveness endpoint + fail-fast port wiring via `SERVER_PORT` (REQ-2026-001; infrastructure endpoints are not listed in the function tree).

## Tech Stack

| Technology | Version |
| :--- | :--- |
| Go | 1.25+ (go.mod directive version; toolchain 1.27.3) |
| Dependencies | Zero third-party dependencies — all four gates (gofmt/vet/build/test) use toolchain-builtin commands |

> Dependency versions match the `version_lock` in `version-lock.json`; do not introduce libraries outside the lock.

## Companion Books and Chapter Mapping

| Chapter | Topic | Source Files |
| :--- | :--- | :--- |
| (TBD) | | |

## Quick Links

- [CLAUDE.md](CLAUDE.md) — development conventions and coding standards
- [System Architecture](docs/ARCHITECTURE.md) — structure / boundaries / data flow / decisions
- [Function Spec](docs/functions/function-tree.md) — function names, descriptions, and acceptance criteria
- [Future Development Plan](PLAN.md) — to-dos and iteration direction
- [Changelog](CHANGELOG.md) — version change history
