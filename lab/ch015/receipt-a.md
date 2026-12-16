# ch015 实测回执 A 臂：装配链实码走读 + 快照重建（静态零运行时）

- 日期：2026-12-16
- 执行：coder 实测臂 A（零构建、零运行时、零 DB 触达、零起服）
- 快照根：`D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch015\`
- 源 tag：saas=v0.2.6-20261215（saas-identity-platform-go）；lab=v0.2.6-20261210（lab-management-system-go）
- 本回执唯一事实源；案例仓工作树零触达（只读 tag 对象，git archive 抽取）

## 0. 快照重建与对拍（先于一切走读）

1. 抽取命令（注意 `-c core.autocrlf=false`，见坑登记）：
   - `git -C D:\qiand-life\1-projects\xr-code-suite\output\saas-identity-platform-go -c core.autocrlf=false archive v0.2.6-20261215 | tar -x -C <saas-baseline>`
   - `git -C D:\qiand-life\1-projects\xr-code-suite\output\lab-management-system-go -c core.autocrlf=false archive v0.2.6-20261210 | tar -x -C <lab-baseline>`
2. go.mod 对拍（tag `git show` sha256 vs 快照实件 sha256）：
   - saas：`9074a1e6`（全值 9074a1e6330a59a75f5f859d0a27df4a36ec8cf28b251656f4ad7d43c6aa411e）两侧一致；blob hash `ceec1bb1` 与 `git rev-parse v0.2.6-20261215:go.mod` 相等
   - lab：`792cb476`（全值 792cb4769edb7744e96dedb938eab8cd82fbfa1806956d1f6724351f5d0d20db）两侧一致；blob hash `c305be27` 与 `git rev-parse v0.2.6-20261210:go.mod` 相等
3. 全树 blob 对拍（git hash-object 逐文件 vs `git ls-tree -r <tag>` 第 3 列）：
   - saas-baseline：152/152 一致，fail=0
   - lab-baseline：162/162 一致，fail=0
   - 结论：两快照与 tag 树逐字节相等，快照内所有摘录即 tag 真值
4. 坑登记（当场）：首抽未带 `-c core.autocrlf=false`，`core.autocrlf=true` 使 archive 抽取层做 LF→CRLF 转换，全文件 sha256 全变、diff 呈「逐行不同但逐字相同」伪象；已删重抽后字节级相等。已追加 `.claude/references/lessons/coder.md` 第 9 条。本坑与 lessons 第 8 条（快照内禁 -mod=mod）正交：一防「写」漂移、一防「读」转换，快照纪律两件套。

## 1. saas 装配链（v0.2.6-20261215，路径省略前缀 saas-baseline\）

### 1.1 组合根 cmd\server\main.go

:19-26 配置 fail-fast；:27-30 DB 装配；:35 终装配：

```go
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("装配失败: 数据库连接不可用: %v", err)
	}
```

```go
	srv := server.New(addr, harness.Assemble(db))
```

### 1.2 internal\impl\harness\app.go —— Assemble 与 CORS 壳

:24-28（签名在 :25，CORS 最外层包 assembleMux）：

```go
// Assemble 返回装配好的根 ServeMux。db 仅透传给 api Server（壳阶段可为 nil）。
func Assemble(db *gorm.DB) http.Handler {
	// CORS 白名单中间件（rails rack-cors 镜像；SAAS_CORS_ALLOWED_ORIGINS fail-fast）
	return withCORS(corsAllowedOrigins(), assembleMux(db))
}
```

:31-37（gen 路由挂载在 :35，最内层）：

```go
func assembleMux(db *gorm.DB) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mountDocsFace(mux)
	_ = genapi.HandlerFromMux(apiserver.NewServer(db), mux)
	return mux
}
```

CORS fail-fast 实锚：internal\impl\harness\cors.go:18-20 `raw := os.Getenv("SAAS_CORS_ALLOWED_ORIGINS")` → 空 panic（装配期崩，非兜底）；withCORS 定义 cors.go:32。

### 1.3 internal\impl\api\server.go —— 字段注入 + 编译期断言

:20-25（结构体与断言；任务卡行号 :41 有误，实码 NewServer 在 :28）：

```go
type Server struct {
	DB *gorm.DB
}

// 编译期保证 Server 满足生成接口——签名漂移在 build 门即红。
var _ genapi.ServerInterface = (*Server)(nil)
```

:27-28（构造=字段注入，全仓唯一入口）：

```go
// NewServer 构造路由壳（db 注入给已落地的域）。
func NewServer(db *gorm.DB) *Server { return &Server{DB: db} }
```

### 1.4 internal\impl\api\auth_impl.go —— 结构体字面量装配（每请求构造）

:38-43（任务卡 :38 对上；**saas 侧依赖注入的第三种形态：每请求重构造，无构造函数**）：

```go
	svc := service.LoginService{
		DB:       s.DB,
		Username: body.Username,
		Password: body.Password,
		ClientID: body.ClientId,
	}
	payload, err := svc.Call()
```

fn 绑定面：:17-18 注释 `// SessionsLogin POST /api/v1/auth/login —— 密码登录（M01.F04.I01）。`（M01.F04.I01 handler 位）。

### 1.5 internal\impl\service\login_service.go —— 被装配的依赖形状

:26-31（依赖四字段，DB 居首）：

```go
type LoginService struct {
	DB       *gorm.DB
	Username string
	Password string
	ClientID string
}
```

:24 注释 `// LoginService 密码登录语义（镜像 rails Auth::LoginService，M01.F04.I01）：`（service 位 fn 绑定对上）。

**零构造函数实证**：`grep -rn "func New" internal/impl/service/` 零命中；`NewLoginService` 全仓零命中——正文禁写「NewLoginService」，saas 的 LoginService 依赖靠调用点结构体字面量直填（Go 式 DI 教学点：值对象型依赖用字面量，跨请求状态才需要构造函数+单例）。

## 2. lab 组合根（v0.2.6-20261210，路径省略前缀 lab-baseline\）

### 2.1 cmd\server\main.go —— 参数透传 + 装配期 fail-fast

:36-45（任务卡 :40 对上；五键一行透传）：

```go
	idp, err := config.SaasIDP()
	if err != nil {
		log.Fatalf("装配失败: %v", err)
	}
	authSvc := service.NewAuthService(
		auth.NewDirectory(),
		auth.NewSnapshotCache(auth.SnapshotCacheTTL),
		auth.NewSnapshotCache(auth.SnapshotCacheTTL),
		saas.NewHTTPClient(idp.Base, idp.ClientID, idp.ClientSecret, idp.DefaultTenantID, idp.ServiceClientID),
	)
```

:50（Assemble 双参透传）：

```go
	srv := server.New(addr, harness.Assemble(db, authSvc))
```

fail-fast 全链：port :22-25 → dsn :26-29 → db :30-33 → idp :36-39，缺键一律 `log.Fatalf` 非零退出。

### 2.2 internal\impl\harness\app.go —— Assemble 双参

:27-29（签名在 :27）：

```go
func Assemble(db *gorm.DB, authSvc *service.AuthService) http.Handler {
	return withCORS(corsAllowedOrigins(), assembleMux(db, authSvc))
}
```

:36（NewServerWithAuth 双注入）：

```go
	_ = genapi.HandlerFromMux(apiserver.NewServerWithAuth(db, authSvc), mux)
```

### 2.3 internal\impl\api\server.go —— 双字段 Server

:24-27 与 :36-38：

```go
type Server struct {
	DB   *gorm.DB
	Auth *service.AuthService
}
```

```go
func NewServerWithAuth(db *gorm.DB, authSvc *service.AuthService) *Server {
	return &Server{DB: db, Auth: authSvc}
}
```

（:30 同款编译期断言 `var _ genapi.ServerInterface = (*Server)(nil)`；:33 保留无 Auth 的 NewServer 壳。）

## 3. 接口缝（DI 缝）—— internal\impl\service\auth_service.go

任务卡行号偏移（卡记 :44/:54/:56-57，实码 :39/:49/:54-55）——以快照实件为准：

:38-49 接口缝七方法 + 编译期满足断言：

```go
// SaasAPI saas IdP 出站端口（*saas.HTTPClient 满足；测试注入 fake 用缝）。
type SaasAPI interface {
	UserLogin(ctx context.Context, username, password string) (*saas.LoginResponse, error)
	ServiceLogin(ctx context.Context, username, password string) (*saas.TokenResponse, error)
	Token(ctx context.Context, req saas.TokenRequest) (*saas.TokenResponse, error)
	Whoami(ctx context.Context, accessToken string) (map[string]any, error)
	ListMyTenants(ctx context.Context, accessToken string) ([]any, error)
	ListMyMenus(ctx context.Context, accessToken, appCode string) ([]any, error)
	ListPlatformTenants(ctx context.Context, accessToken string) ([]any, error)
}

var _ SaasAPI = (*saas.HTTPClient)(nil)
```

:52-59 依赖字段（会话域两件=menuCache/membership）：

```go
type AuthService struct {
	dir        *auth.Directory
	menuCache  *auth.SnapshotCache
	membership *auth.SnapshotCache
	tokens     auth.TokenService
	saas       SaasAPI
	mapper     *saas.MenuMapper
}
```

:61-71 构造函数（DI 缝注释原文）：

```go
// NewAuthService 构造（DI 缝：saas 出站端口可注入 fake）。
func NewAuthService(dir *auth.Directory, menuCache, membership *auth.SnapshotCache, saasAPI SaasAPI) *AuthService {
	return &AuthService{
		dir:        dir,
		menuCache:  menuCache,
		membership: membership,
		tokens:     auth.TokenService{},
		saas:       saasAPI,
		mapper:     saas.NewMenuMapper(),
	}
}
```

## 4. 两类依赖对照（装配期一次注入 vs 当前用户/会话域）

| 维度 | 第一类：DB 会话（装配期一次注入） | 第二类：当前用户/会话域（跨请求状态） |
|---|---|---|
| saas 实码 | main.go:27 `gorm.Open` 一次 → Assemble(db) → NewServer(db) → `Server.DB`（server.go:21） | 无（saas 每请求重构造 LoginService，无进程内会话状态；token 全落库） |
| lab 实码 | main.go:30 `gorm.Open` 一次 → Assemble(db, authSvc) → NewServerWithAuth → `Server.DB`（server.go:25） | `AuthService.dir`（auth.Directory 目录，main.go:41 装配一次，Login :102 `s.dir.Upsert` 落地，Me/SwitchTenant 经 resolveUser :344-359 按 sub 解析）+ `membership`/`menuCache` 两个 SnapshotCache（:54-55，Login :99 `s.membership.Put`，SSO 水合 :332） |
| 生命周期 | 进程一条连接，handler 每请求借用 | 进程内单例，跨请求存活（main.go:35 注释原文「目录/快照缓存进程内单例——跨请求存活」） |
| Go 式手法 | 构造函数参数/结构体字段直注 | 构造函数收依赖注入字段；接口缝 SaasAPI 使出站端口可换 fake |

fn 绑定实码位（禁另指）：
- M00.F01.I01 当前会话：lab auth_impl.go:81-93 `AuthGetCurrentUser`（:87 `s.Auth.Me(claims)`）→ auth_service.go:203 `Me`（:208 快照 hit 读 `s.membership.Get`）
- M00.F02.I01 选租户换发：lab auth_impl.go:163-177 `AuthSwitchTenant`（:171 `s.Auth.SwitchTenant(r.Context(), claims, body.TenantId)`）→ auth_service.go:223 `SwitchTenant`（:229 归属裁决读 membership 快照）
- M01.F04.I01 密码登录（saas）：saas auth_impl.go:18 `SessionsLogin`（:38 字面量装配）→ login_service.go:34 `Call`
- 禁锚遵守：M01.F04.I02（已废弃）与 M01.F05.I01（全书禁锚）零摘录零引用

## 5. 装配顺序链（写手画装配图的素材清单）

lab main.go（五步 fail-fast 后终装配）：
1. `config.Port()`（:22，缺→Fatalf）
2. `config.DatabaseURL()`（:26，缺→Fatalf）
3. `gorm.Open(postgres.Open(dsn))`（:30，连不上→Fatalf）——第一类依赖就位
4. `config.SaasIDP()`（:36，五键缺→Fatalf）
5. `service.NewAuthService(dir, cache×2, httpClient)`（:40）——第二类依赖+接口缝就位
6. `server.New(addr, harness.Assemble(db, authSvc))`（:50）→ `ListenAndServe`（:52）

saas main.go（少 idp/authSvc 两步）：port（:19）→ dsn（:23）→ db（:27）→ addr（:34）→ `server.New(addr, harness.Assemble(db))`（:35）→ `ListenAndServe`（:37）

Handler 内层（两仓同构，洋葱序）：`Assemble` 顶层 → `withCORS` 最外层壳 → `assembleMux` 内层 → health/mountDocsFace → `genapi.HandlerFromMux` 最内层（逐 op 注册）→ `NewServer`/`NewServerWithAuth` 字段注入。CORS 白名单源=cors.go:18 `SAAS_CORS_ALLOWED_ORIGINS` 环境变量，装配期缺失即 panic。

## 6. 版本面核验

- go 1.26.0：两仓快照 go.mod:3 `go 1.26.0`（逐字节对拍 tag 真值）；项目 version-lock.json tech_stack.go pinned=1.26.0、source=「两仓 go.mod 指令」，一致
- 零依赖 DI 框架：两仓 go.mod require 面=oapi-codegen runtime/yaml/gorm/pgx 族，dig/fx/wire 零 import（grep 命中的 `fx` 均为测试局部变量名 `mux, fx, tx := featureMux(t)`，非框架）——正文禁引 DI 框架成立

## 7. 纪律自证

- 快照目录零构建零 go 命令触碰（无 -mod=mod 风险）；零运行时零 DB 触达
- 案例仓工作树零写入（只 `git archive`/`git show`/`git rev-parse`/`git ls-tree` 只读操作）
- 全部摘录逐字转录自快照实件（Read 后转录，未手抄重排）；行号以快照实件为准，与任务卡行号偏差已逐条标注（server.go NewServer 卡 :41→实 :28；SaasAPI 卡 :44→实 :39；var _ 卡 :54→实 :49；快照缓存字段卡 :56-57→实 :54-55）
