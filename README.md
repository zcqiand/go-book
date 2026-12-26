# Go from Basics to Practice - Code Listings

English | [日本語](README.ja.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [Deutsch](README.de.md) | [Español](README.es.md)

## About This Book

You know the syntax, yet you still cannot build a project — a wall that many Go learners hit at the same spot. This book is built around one core formula: **Go delivery capability = language foundation + engineering capability**. Using two real, running enterprise-grade Go projects as case hosts, it walks through five volumes and 38 chapters along the full production path — project layout, type modeling, contract-first development, authentication and multi-tenancy, SQL migrations, CI quality gates, load-testing and performance tuning, and security hardening.

The book is written for developers with a foundation in any backend language who want to learn Go through real projects: beginners stuck at "I finished a syntax tutorial but still cannot build anything," and working backend engineers who need to carry Go services through launch. No prior Go experience is required — the book starts from the engineering foundation. It is not a syntax quick reference; what it teaches is the engineering pipeline and decision-making methods. Readers with zero programming background should complete an intro course in any language first.

After working through the book, you will have on disk a modern Go engineering template: an HTTP service built from scratch with contract-first code generation, an HS256 token pair written by hand against the standard library, a real fix for the role-menu-tree N+1 query, both projects taken through containerization, CI quality gates, and load-test tuning to production, and finally a real SSO single sign-on integration between the two systems.

## What Makes This Book Different

- **Two real enterprise production repositories run through the entire book.** The management-system repo (business-process style) and the identity-platform repo (platform-foundation style) are deliberately kept in two different shapes; every chapter's deliverables land on a runnable repository that you can clone, run, and trace back to a frozen tag.
- **Modern Go, taught head-on.** Topics that older textbooks skip — the Go 1.26 `modules tool` directives, generics, the 1.22 routing enhancements — are each explained clearly.
- **Real engineering conventions, taught as-is.** Conventions such as "no third-party JWT libraries, hand-written HS256 on the standard library" are delivered together with their rationale, trade-offs included.
- **The full production pipeline, all the way down.** Four-tier quality gates intercept bad commits; OpenAPI contract snapshots and breaking-change detection go into the pipeline; three pprof flame-graph bottleneck hunts, fault-injection drills, and circuit-breaker governance come with complete records.
- **Every chapter has a concrete deliverable.** No "this chapter introduces concept X" cataloguing; the book ships with the author's hands-on measurements (toolchain timings, the bcrypt cost-factor vs. latency curve, before/after load-test comparisons, and other experiment logs).
- **"Evolution milestone" chapters map to real expansion decisions.** Caching, message queues, WebSocket, and full-text search each start with "why introduce this only now," then move to "how to introduce it."

## Case Repositories

This repository holds chapter-by-chapter code excerpts, not complete projects. For the full runnable systems, use the two case repositories below; in-book deliverables are anchored to frozen tags.

- lab-management-system-go (construction-engineering lab management system; Project 1, management system, business-process style, v0.2.6-20261210): covers the engineering foundation, contract-first development, authentication comparisons, and full-text search scenarios — https://github.com/zcqiand/lab-management-system-go
- saas-identity-platform-go (SaaS multi-tenant multi-app identity platform; Project 2, identity platform, platform-foundation style, v0.2.6-20261215): covers tenant modeling, hand-written JWT, data-layer productionization, and SSO token governance — https://github.com/zcqiand/saas-identity-platform-go

## About the Code Listings

All code listings from the book are collected in this directory, corresponding to the "代码清单 N-M" (Listing N-M) caption blocks in the manuscript.

### Environment

```bash
- Language and toolchain: Go 1.26 (the pinned version used by both repos' go.mod); tool dependencies are pinned via the modules `tool` directive and invoked as `go tool oapi-codegen`; the chapter-level verification database is a local PostgreSQL.
- Core dependencies: oapi-codegen v2.8.1 (contract-first code generation, std-http-server + models), GORM v1.31.2 with the postgres driver v1.6.3; CI quality gates use staticcheck 2026.2.2 and golangci-lint 2.16.0.
- Deployment shape: static Go binaries; containerization and image slimming are covered head-on in Volume 4.
- First run: lab/ch001/toolchain-baseline/baseline in this repo is a complete checkout copy of the management-system repo at its frozen tag. Enter that directory and run go build ./..., go vet ./..., go test ./... in order to complete the toolchain trio's first run.
```

### Directory Structure

```
src/
├── 代码清单1-* … 代码清单37-*   # Chapters 1-37, 137 listing files in total (named 「代码清单N-M_ 描述.扩展名」, i.e. ListingN-M_description.ext)
└── extracted_code_manifest.json   # Index of all listings (title/lang/chapter_file/line/extracted_file/source)
```
