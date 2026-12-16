package verify

// mock_test.go — mock 路线对照：DATA-DOG/go-sqlmock v1.5.2 标准形态（罐头行 +
// 正则匹配查询文本），断言面与真库路线逐条相同。
//
// 留痕说明（回退口径生效）：A 臂 receipt-a 未回时开工；经直读两仓冻结快照确认，
// 两仓真实测试形态 = internal/testsupport/db.go 真 PG（DATABASE_URL + WithTx
// 回滚），仓内无任何 mock 路线 —— 故 mock 对照实现按卡上回退口径取 sqlmock
// 标准形态（go-sqlmock 官方 README 口径），无仓内形态可对齐。

import (
	"os"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 查询文本正则（松匹配：只认表名/形态，不锚参数——与真库断言面同口径，
// 不做 SQL 形状断言，保持对比公平）。
const (
	reCount  = `SELECT count\(\*\) FROM "tenant_member"`
	reWindow = `SELECT (.*) FROM "tenant_member"`
	reUsers  = `SELECT (.*) FROM "sys_user"`
)

type mockHarness struct {
	gormDB *gorm.DB
	mock   sqlmock.Sqlmock
}

func (h *mockHarness) db() *gorm.DB      { return h.gormDB }
func (h *mockHarness) suiteName() string { return "mock" }

// fixtureMembers 按 fixture 名取成员/用户行（与真库同源数据）。
func fixtureMembers(name string) ([]TenantMember, []SysUser) {
	switch name {
	case "empty":
		return nil, nil
	case "tiebreak":
		return tiebreakFixture()
	default:
		return mainFixtureMembers()
	}
}

func (h *mockHarness) install(t *testing.T, c testCase) {
	t.Helper()
	members, _ := fixtureMembers(c.fixture)

	// 罐头 count 行 = 用例期望 total（base 语义下真库的确定值）
	h.mock.ExpectQuery(reCount).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(c.wantTotal))

	// 罐头窗口行 = 真库该场景窗口的确定行集（c.windowIDs 原样罐装——含孤儿行，
	// 应用侧滤除留给链层，与真库行为逐行同构）
	winRows := sqlmock.NewRows([]string{"id", "tenant_id", "user_id", "member_name", "is_owner", "status", "created_at", "updated_at"})
	byID := make(map[string]TenantMember, len(members))
	for _, m := range members {
		byID[m.Id] = m
	}
	userIDs := make([]string, 0, len(c.windowIDs))
	for _, mid := range c.windowIDs {
		m, ok := byID[mid]
		if !ok {
			t.Fatalf("fixture 缺 member %s", mid)
		}
		winRows.AddRow(m.Id, m.TenantId, m.UserId, m.MemberName, m.IsOwner, m.Status, m.CreatedAt, m.UpdatedAt)
		userIDs = append(userIDs, m.UserId)
	}
	h.mock.ExpectQuery(reWindow).WillReturnRows(winRows)

	// 窗口非空才有 user 回查（链语义：len(userIDs)>0 才查）
	if len(userIDs) > 0 {
		_, userRows := fixtureMembers(c.fixture)
		byUserID := make(map[string]SysUser, len(userRows))
		for _, u := range userRows {
			byUserID[u.Id] = u
		}
		userOut := sqlmock.NewRows([]string{"id", "username", "password", "email", "mobile", "status", "created_at", "updated_at"})
		for _, uid := range userIDs {
			u, ok := byUserID[uid]
			if !ok {
				continue // 孤儿：罐头里也无该 user 行（与真库 fixture 同构）
			}
			userOut.AddRow(u.Id, u.Username, u.Password, u.Email, u.Mobile, u.Status, u.CreatedAt, u.UpdatedAt)
		}
		h.mock.ExpectQuery(reUsers).WillReturnRows(userOut)
	}
}

func newMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock 初始化失败: %v", err)
	}
	gdb, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("gorm over sqlmock 失败: %v", err)
	}
	return gdb, mock
}

func TestMockSuite(t *testing.T) {
	if os.Getenv("CH022_SUITE") != "" && os.Getenv("CH022_SUITE") != "mock" {
		t.Skip("CH022_SUITE 限定其它路线")
	}
	for _, c := range suiteCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			gdb, mock := newMockDB(t)
			h := &mockHarness{gormDB: gdb, mock: mock}
			// runSuite 会按 CH022_SUT 换装；此处包一层以复用逐用例装罐逻辑
			sutName := envOr("CH022_SUT", "base")
			sut := SUTFor(sutName)
			h.install(t, c)
			start := time.Now()
			res, err := sut(gdb, c.tenant, c.status, c.page, c.size)
			dur := time.Since(start)
			pass, detail := assertCase(c, res, err)
			recordResult(t, h.suiteName(), sutName, c.name, pass, dur, detail)
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Logf("未满足的 sqlmock 期望（登记不阻断断言面判定）: %v", err)
			}
			if !pass {
				t.Fatalf("case=%s fail: %s", c.name, detail)
			}
		})
	}
}
