package verify

// suite_test.go — 共享断言面：真库路线与 mock 路线跑同一组用例、同一组断言，
// 差异只在数据承载（真 PG vs sqlmock 罐头行）。用例结果逐条写 raw/ jsonl。

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"gorm.io/gorm"
)

const (
	tenantA     = "a0000000-0000-4000-8000-000000000001"
	tenantB     = "b0000000-0000-4000-8000-000000000002"
	tenantC     = "c0000000-0000-4000-8000-000000000003"
	ghostUserID = "99900000-0000-4000-8000-000000000009" // 孤儿：无 user 行

	aliceID = "10000000-0000-4000-8000-000000000001"
	bobID   = "10000000-0000-4000-8000-000000000002"
	carolID = "10000000-0000-4000-8000-000000000003"
	daveID  = "10000000-0000-4000-8000-000000000004"
	xID     = "20000000-0000-4000-8000-000000000001"
	yID     = "20000000-0000-4000-8000-000000000002"

	mAliceID = "30000000-0000-4000-8000-000000000001"
	mBobID   = "30000000-0000-4000-8000-000000000002"
	mCarolID = "30000000-0000-4000-8000-000000000003"
	mGhostID = "30000000-0000-4000-8000-000000000004"
	mDaveID  = "30000000-0000-4000-8000-000000000005"
	mXID     = "40000000-0000-4000-8000-000000000001"
	mYID     = "40000000-0000-4000-8000-000000000002"
)

func ts(hour, minute int) time.Time {
	return time.Date(2026, 12, 17, hour, minute, 0, 0, time.UTC)
}

// expItem 期望条目（按序）。
type expItem struct {
	id       string
	username string
}

type testCase struct {
	name    string
	fixture string // main / empty / tiebreak
	tenant  string
	status  string
	page    int
	size    int
	want    []expItem
	// wantTotal 期望 total（base 语义：含本租户全部匹配 member 行，孤儿行也计数）
	wantTotal int64
	// windowIDs 真库该场景窗口的确定行集（base 语义，DB 返回原样——含
	// 尚未应用侧滤除的孤儿行；mock 路线罐头行据此忠实罐装）
	windowIDs []string
}

// suiteCases 同一断言面（两路线共用）。期望值=base 链语义下真库的确定结果。
var suiteCases = []testCase{
	{name: "t1_normal_pagination", fixture: "main", tenant: tenantA, status: "", page: 0, size: 2,
		want: []expItem{{mCarolID, "carol"}, {mBobID, "bob"}},
		wantTotal: 4, windowIDs: []string{mCarolID, mBobID}},
	{name: "t2_tenant_filter", fixture: "main", tenant: tenantB, status: "", page: 0, size: 10,
		want: []expItem{{mDaveID, "dave"}},
		wantTotal: 1, windowIDs: []string{mDaveID}},
	{name: "t3_empty_result", fixture: "empty", tenant: tenantC, status: "", page: 0, size: 10,
		want:      []expItem{},
		wantTotal: 0, windowIDs: []string{}},
	{name: "t4_combined_status_page", fixture: "main", tenant: tenantA, status: "active", page: 0, size: 10,
		want: []expItem{{mBobID, "bob"}, {mAliceID, "alice"}},
		wantTotal: 3, windowIDs: []string{mBobID, mAliceID, mGhostID}},
	{name: "t5_order_tiebreak", fixture: "tiebreak", tenant: tenantA, status: "", page: 0, size: 10,
		want: []expItem{{mXID, "x"}, {mYID, "y"}},
		wantTotal: 2, windowIDs: []string{mXID, mYID}},
	{name: "t6_second_page", fixture: "main", tenant: tenantA, status: "", page: 1, size: 2,
		want: []expItem{{mAliceID, "alice"}},
		wantTotal: 4, windowIDs: []string{mAliceID, mGhostID}},
}

// mainFixtureMembers 主 fixture：租户 A 四行（含孤儿 ghost）+ 租户 B 一行。
func mainFixtureMembers() ([]TenantMember, []SysUser) {
	strPtr := func(s string) *string { return &s }
	members := []TenantMember{
		{Id: mCarolID, TenantId: tenantA, UserId: carolID, MemberName: strPtr("carol"), IsOwner: false, Status: 3, CreatedAt: ts(11, 0), UpdatedAt: ts(11, 0)},
		{Id: mBobID, TenantId: tenantA, UserId: bobID, MemberName: strPtr("bob"), IsOwner: false, Status: 1, CreatedAt: ts(10, 0), UpdatedAt: ts(10, 0)},
		{Id: mAliceID, TenantId: tenantA, UserId: aliceID, MemberName: strPtr("alice"), IsOwner: false, Status: 1, CreatedAt: ts(9, 0), UpdatedAt: ts(9, 0)},
		{Id: mGhostID, TenantId: tenantA, UserId: ghostUserID, MemberName: strPtr("ghost"), IsOwner: false, Status: 1, CreatedAt: ts(6, 30), UpdatedAt: ts(6, 30)},
		{Id: mDaveID, TenantId: tenantB, UserId: daveID, MemberName: strPtr("dave"), IsOwner: false, Status: 1, CreatedAt: ts(7, 0), UpdatedAt: ts(7, 0)},
	}
	users := []SysUser{
		{Id: aliceID, Username: "alice", Password: "plain:x", Status: 1, CreatedAt: ts(9, 0), UpdatedAt: ts(9, 0)},
		{Id: bobID, Username: "bob", Password: "plain:x", Status: 1, CreatedAt: ts(10, 0), UpdatedAt: ts(10, 0)},
		{Id: carolID, Username: "carol", Password: "plain:x", Status: 3, CreatedAt: ts(11, 0), UpdatedAt: ts(11, 0)},
		{Id: daveID, Username: "dave", Password: "plain:x", Status: 1, CreatedAt: ts(7, 0), UpdatedAt: ts(7, 0)},
	}
	return members, users
}

// tiebreakFixture 同 created_at 两行，id ASC 定序。
func tiebreakFixture() ([]TenantMember, []SysUser) {
	strPtr := func(s string) *string { return &s }
	members := []TenantMember{
		{Id: mYID, TenantId: tenantA, UserId: yID, MemberName: strPtr("y"), IsOwner: false, Status: 1, CreatedAt: ts(12, 0), UpdatedAt: ts(12, 0)},
		{Id: mXID, TenantId: tenantA, UserId: xID, MemberName: strPtr("x"), IsOwner: false, Status: 1, CreatedAt: ts(12, 0), UpdatedAt: ts(12, 0)},
	}
	users := []SysUser{
		{Id: xID, Username: "x", Password: "plain:x", Status: 1, CreatedAt: ts(12, 0), UpdatedAt: ts(12, 0)},
		{Id: yID, Username: "y", Password: "plain:x", Status: 1, CreatedAt: ts(12, 0), UpdatedAt: ts(12, 0)},
	}
	return members, users
}

// harness 两路线各实现一份：按用例装 fixture。
type harness interface {
	install(t *testing.T, c testCase)
	db() *gorm.DB
	suiteName() string
}

// runSuite 对当前 SUT（CH022_SUT 换装）逐用例执行共享断言面。
func runSuite(t *testing.T, h harness) {
	t.Helper()
	sutName := envOr("CH022_SUT", "base")
	sut := SUTFor(sutName)
	for _, c := range suiteCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			h.install(t, c)
			start := time.Now()
			res, err := sut(h.db(), c.tenant, c.status, c.page, c.size)
			dur := time.Since(start)
			pass, detail := assertCase(c, res, err)
			recordResult(t, h.suiteName(), sutName, c.name, pass, dur, detail)
			if !pass {
				t.Fatalf("case=%s fail: %s", c.name, detail)
			}
		})
	}
}

func assertCase(c testCase, res map[string]any, err error) (bool, string) {
	if err != nil {
		return false, "chain error: " + err.Error()
	}
	total, _ := res["total"].(int64)
	if total != c.wantTotal {
		return false, fmt.Sprintf("total mismatch: got=%v want=%d", res["total"], c.wantTotal)
	}
	rawItems, _ := res["items"].([]map[string]any)
	if len(rawItems) != len(c.want) {
		return false, fmt.Sprintf("items len: got=%d want=%d", len(rawItems), len(c.want))
	}
	for i, w := range c.want {
		it := rawItems[i]
		id, _ := it["id"].(string)
		un, _ := it["username"].(string)
		if id != w.id || un != w.username {
			return false, fmt.Sprintf("item[%d]: got(id=%s,user=%s) want(id=%s,user=%s)", i, id, un, w.id, w.username)
		}
	}
	return true, "ok"
}

// recordResult 逐用例结果写 raw/results-<run>.jsonl（原值，禁约数）。
func recordResult(t *testing.T, suite, sutName, caseName string, pass bool, dur time.Duration, detail string) {
	t.Helper()
	run := envOr("CH022_RUN", "dev")
	_ = os.MkdirAll("raw", 0o755)
	rec := map[string]any{
		"run":     run,
		"suite":   suite,
		"sut":     sutName,
		"case":    caseName,
		"pass":    pass,
		"dur_us":  dur.Microseconds(),
		"detail":  detail,
		"utc":     time.Now().UTC().Format(time.RFC3339Nano),
	}
	b, err := json.Marshal(rec)
	if err != nil {
		t.Logf("record marshal error: %v", err)
		return
	}
	f, err := os.OpenFile("raw/results-"+run+".jsonl", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Logf("record open error: %v", err)
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
	t.Logf("RESULT run=%s suite=%s sut=%s case=%s pass=%v dur_us=%d", run, suite, sutName, caseName, pass, dur.Microseconds())
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
