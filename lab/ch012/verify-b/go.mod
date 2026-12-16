// ch012 实测 B 臂工程：请求日志中间件教学片段 + 真实 harness.Assemble 叠加实测。
//
// 模块路径声明为 saas-identity-platform-go/verifyb（主模块路径前缀与 saas 仓同根），
// 这样 import saas-identity-platform-go/internal/... 不触发 Go internal 可见性拦截，
// replace 指向 saas-baseline 只读快照（v0.2.6-20261215），快照零改动。
module saas-identity-platform-go/verifyb

go 1.26.0

require (
	gorm.io/driver/postgres v1.6.3
	gorm.io/gorm v1.31.2
	saas-identity-platform-go v0.0.0
)

require (
	github.com/apapsch/go-jsonmerge/v2 v2.0.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.10.0 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/oapi-codegen/runtime v1.8.0 // indirect
	golang.org/x/crypto v0.58.0 // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

replace saas-identity-platform-go => ../saas-baseline
