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

// AuthService 认证域服务。目录与快照缓存跨请求存活（进程内单例语义由装配层保证）。
type AuthService struct {
	dir        *auth.Directory
	menuCache  *auth.SnapshotCache
	membership *auth.SnapshotCache
	tokens     auth.TokenService
	saas       SaasAPI
	mapper     *saas.MenuMapper
}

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