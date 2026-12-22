module x029-ch035-verify

go 1.26.0

// 钉版（编排层放行令，2026-12-22 段二a 实抓 directive 证据见 receipts-b1-seg2a.md）：
//   L1      github.com/hashicorp/golang-lru/v2 v2.0.7   (go 1.18)
//   L2      github.com/redis/go-redis/v9       v9.24.1  (go 1.26.0)
//   L2替身  github.com/alicebob/miniredis/v2   v2.41.0  (go 1.17, test_only)
//   回源    github.com/jackc/pgx/v5            v5.13.0  (go 1.25.0, test_only)
//   击穿防  golang.org/x/sync                  v0.25.0  (go 1.26.0, singleflight 子包)

require (
	github.com/alicebob/miniredis/v2 v2.41.0
	github.com/hashicorp/golang-lru/v2 v2.0.7
	github.com/jackc/pgx/v5 v5.13.0
	github.com/redis/go-redis/v9 v9.24.1
	golang.org/x/sync v0.25.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)
