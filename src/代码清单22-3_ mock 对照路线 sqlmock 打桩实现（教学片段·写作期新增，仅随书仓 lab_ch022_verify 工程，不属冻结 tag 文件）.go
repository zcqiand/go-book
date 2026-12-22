const (
	reCount  = `SELECT count(*) FROM "tenant_member"`
	reWindow = `SELECT (.*) FROM "tenant_member"`
	reUsers  = `SELECT (.*) FROM "sys_user"`
)

func newMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock 初始化失败: %v", err)
	}
	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatalf("gorm over sqlmock 失败: %v", err)
	}
	return gdb, mock
}

// install 按用例装罐：count 行取用例期望 total，窗口行取该场景窗口的确定
// 行集（含孤儿行，滤除留给被测链），窗口非空再预订一次 user 回查。
func (h *mockHarness) install(t *testing.T, c testCase) {
	t.Helper()
	members, users := fixtureMembers(c.fixture)
	byID := make(map[string]TenantMember, len(members))
	for _, m := range members {
		byID[m.Id] = m
	}
	h.mock.ExpectQuery(reCount).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(c.wantTotal))
	winRows := sqlmock.NewRows([]string{"id", "tenant_id", "user_id", "status"})
	userIDs := make([]string, 0, len(c.windowIDs))
	for _, mid := range c.windowIDs {
		m := byID[mid]
		winRows.AddRow(m.Id, m.TenantId, m.UserId, m.Status)
		userIDs = append(userIDs, m.UserId)
	}
	h.mock.ExpectQuery(reWindow).WillReturnRows(winRows)
	if len(userIDs) > 0 {
		userRows := sqlmock.NewRows([]string{"id", "username", "status"})
		for _, uid := range userIDs {
			for _, u := range users {
				if u.Id == uid {
					userRows.AddRow(u.Id, u.Username, u.Status)
				}
			}
		}
		h.mock.ExpectQuery(reUsers).WillReturnRows(userRows)
	}
}