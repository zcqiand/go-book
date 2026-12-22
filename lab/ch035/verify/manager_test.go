package main

// manager_test.go — 两级缓存 manager 单测（miniredis 兼容实现 + fakeStore 替身）。
// 硬验收面：L1/L2 命中与回填、写后 L2 清键、空值哨兵、抖动分布界、singleflight 并发合并。
// PG 集成面（真实回源查询形态）归段二b（连同 dbsetup.go/main.go 实测入口），避免 UUID
// 助手与段二b 骨架撞名；本文件全部用替身，不碰隔离库。

import (
	"context"
	"errors"
	"math/rand"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// fakeStore 替身：满足 GrantStore。不区分租户（模拟 DB 层无租户过滤的最坏情形），
// 借此验证隔离完全由键分段承担（ch20 cache_test 同口径）。
type fakeStore struct {
	mu     sync.Mutex
	menus  []string
	exists bool
	calls  int
	delay  time.Duration
}

func (f *fakeStore) RoleGrant(ctx context.Context, tenantID, roleID string) ([]string, time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	if !f.exists {
		return nil, time.Time{}, ErrNotFound
	}
	out := make([]string, len(f.menus))
	copy(out, f.menus)
	sort.Strings(out) // 镜像真实 Store.RoleGrant 的排序职责（baseline List: ORDER BY menu_id）
	return out, time.Now(), nil
}

func (f *fakeStore) SetRoleMenus(ctx context.Context, roleID string, menuIDs []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.menus = append([]string(nil), menuIDs...)
	f.exists = true
	return nil
}

func (f *fakeStore) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// stubRng 确定性随机源：Int63n 恒返 v（抖动分布界断言用）。
type stubRng struct{ v int64 }

func (s stubRng) Int63n(n int64) int64 { return s.v % n }

func testRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close(); mr.Close() })
	return mr, rdb
}

func menuEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestKeyFormMatchesCh20 分段键形态与 ch20 逐字承接（租户段前置）。
func TestKeyFormMatchesCh20(t *testing.T) {
	if got, want := roleMenusKey("t-1", "r-1"), "rbac:role_menus:tenant:t-1:role:r-1"; got != want {
		t.Fatalf("key = %q, want %q（ch20 键形逐字承接不得漂移）", got, want)
	}
	if roleMenusKeyMissingTenant("r-1") != "rbac:role_menus:role:r-1" {
		t.Fatalf("missing-tenant key 形态不符（负测键）")
	}
	if roleMenusKey("t-1", "r-1") == roleMenusKey("t-2", "r-1") {
		t.Fatalf("不同租户键必须不同")
	}
}

// TestReadChainMissBackfillAndLayers 读链：双 miss 回源回填 → L2 命中回填 L1 → L1 纯命中。
func TestReadChainMissBackfillAndLayers(t *testing.T) {
	mr, rdb := testRedis(t)
	db := &fakeStore{menus: []string{"m2", "m1"}, exists: true}
	a := NewTwoLevelCache(rdb, db, nil) // nil rng → 真实时钟种子（本测不涉抖动断言）
	b := NewTwoLevelCache(rdb, db, nil) // 共享 L2、独立 L1
	ctx := context.Background()
	key := roleMenusKey("t-1", "r-1")

	// 1) A 首读：双 miss 回源
	p, hit, err := a.Get(ctx, "t-1", "r-1")
	if err != nil || hit {
		t.Fatalf("首次读应 miss 回源, hit=%v err=%v", hit, err)
	}
	if !menuEqual(p.MenuIDs, []string{"m1", "m2"}) {
		t.Fatalf("回源结果应升序: %v", p.MenuIDs)
	}
	if db.count() != 1 {
		t.Fatalf("回源应恰好 1 次, got %d", db.count())
	}
	if !mr.Exists(key) {
		t.Fatal("回源后 L2 应已回填")
	}
	if _, ok := a.l1Pos.Get(key); !ok {
		t.Fatal("回源后 A 的 L1 正向层应已回填")
	}

	// 2) B（L1 冷）读：L2 命中 + 回填 B 的 L1
	p2, hit2, err := b.Get(ctx, "t-1", "r-1")
	if err != nil || !hit2 {
		t.Fatalf("B 应命中 L2, hit=%v err=%v", hit2, err)
	}
	if !menuEqual(p2.MenuIDs, p.MenuIDs) || p2.UpdatedAt != p.UpdatedAt {
		t.Fatal("L2 命中值与 A 回填值不一致")
	}
	if db.count() != 1 {
		t.Fatalf("L2 命中不应回源, 回源次数=%d", db.count())
	}
	if _, ok := b.l1Pos.Get(key); !ok {
		t.Fatal("L2 命中后 B 的 L1 应已回填")
	}

	// 3) 清掉 L2 后 B 再读仍命中 → 证明供给来自 L1（纯 L1 命中路径）
	if err := rdb.Del(ctx, key).Err(); err != nil {
		t.Fatal(err)
	}
	p3, hit3, err := b.Get(ctx, "t-1", "r-1")
	if err != nil || !hit3 {
		t.Fatalf("L2 已清, B 应纯 L1 命中, hit=%v err=%v", hit3, err)
	}
	if db.count() != 1 {
		t.Fatalf("L1 命中不应回源, 回源次数=%d", db.count())
	}
	if !menuEqual(p3.MenuIDs, p.MenuIDs) {
		t.Fatal("L1 命中值应与回填值一致")
	}
}

// TestWriteChainL2DelL1StaleWindow 写链窗口白盒：写库+L2 DEL 后，
// 旧 L1 仍供旧值直至 L1 TTL 到期（本章一致性窗口新量纲；此处只验证机制存在，
// 窗口宽度实测归段二b）。
func TestWriteChainL2DelL1StaleWindow(t *testing.T) {
	mr, rdb := testRedis(t)
	db := &fakeStore{menus: []string{"m1"}, exists: true}
	a := NewTwoLevelCache(rdb, db, nil)
	b := NewTwoLevelCache(rdb, db, nil)
	ctx := context.Background()
	key := roleMenusKey("t-1", "r-1")

	if _, _, err := a.Get(ctx, "t-1", "r-1"); err != nil {
		t.Fatal(err)
	}

	// 写链：DB 换成新菜单集 + L2 DEL
	if err := a.WriteMenus(ctx, "t-1", "r-1", []string{"m9"}); err != nil {
		t.Fatal(err)
	}
	if mr.Exists(key) {
		t.Fatal("写链后 L2 应已精确清键")
	}

	// A（L1 热）读到的仍是旧值：窗口机制的直接复现，且 hit=true（零回源）
	stale, hit, err := a.Get(ctx, "t-1", "r-1")
	if err != nil || !hit {
		t.Fatalf("A 应从 L1 命中, hit=%v err=%v", hit, err)
	}
	if !menuEqual(stale.MenuIDs, []string{"m1"}) {
		t.Fatalf("L1 未失效, A 应供旧值, got %v", stale.MenuIDs)
	}

	// B（L1 冷）走 L2 miss → 回源读到新值
	fresh, hit2, err := b.Get(ctx, "t-1", "r-1")
	if err != nil || hit2 {
		t.Fatalf("B 应回源读新值, hit=%v err=%v", hit2, err)
	}
	if !menuEqual(fresh.MenuIDs, []string{"m9"}) {
		t.Fatalf("B 应读到新值, got %v", fresh.MenuIDs)
	}
	if db.count() != 2 {
		t.Fatalf("回源次数应为 2（A 冷读+B 冷读）, got %d", db.count())
	}
}

// TestNegativeSentinelStopsPenetration 穿透防护：查无此角色 → 空值哨兵缓存，
// 后续同键读零回源；写链 DEL 后哨兵失效，合法新读放行。
func TestNegativeSentinelStopsPenetration(t *testing.T) {
	mr, rdb := testRedis(t)
	db := &fakeStore{menus: nil, exists: false} // 角色不存在
	a := NewTwoLevelCache(rdb, db, nil)
	b := NewTwoLevelCache(rdb, db, nil)
	ctx := context.Background()
	key := roleMenusKey("t-1", "r-404")

	// 首读：回源判空 → ErrNotFound，且哨兵已入 L2
	if _, hit, err := a.Get(ctx, "t-1", "r-404"); !errors.Is(err, ErrNotFound) || hit {
		t.Fatalf("首读应回源判空, hit=%v err=%v", hit, err)
	}
	if db.count() != 1 {
		t.Fatalf("回源应恰好 1 次, got %d", db.count())
	}
	if !mr.Exists(key) {
		t.Fatal("判空后 L2 应已写空值哨兵")
	}

	// A 二读：L1 负层命中，零回源
	if _, hit, err := a.Get(ctx, "t-1", "r-404"); !errors.Is(err, ErrNotFound) || !hit {
		t.Fatalf("二读应负缓存命中, hit=%v err=%v", hit, err)
	}
	// B（L1 冷）读：L2 哨兵命中，零回源
	if _, hit, err := b.Get(ctx, "t-1", "r-404"); !errors.Is(err, ErrNotFound) || !hit {
		t.Fatalf("B 应从 L2 哨兵命中, hit=%v err=%v", hit, err)
	}
	if db.count() != 1 {
		t.Fatalf("哨兵命中路径不应回源, 回源次数=%d", db.count())
	}

	// 写链：L2 哨兵随键 DEL，但 L1 负层刻意不动（写链设计=L1 等自身 TTL）——
	// A/B 在 l1NegTTL 内仍供哨兵：负条目上的一致性窗口，与正向同款量纲（白盒复现）
	if err := a.WriteMenus(ctx, "t-1", "r-404", []string{"m1"}); err != nil {
		t.Fatal(err)
	}
	if mr.Exists(key) {
		t.Fatal("写链后 L2 哨兵应已随键 DEL")
	}
	if _, hit, err := a.Get(ctx, "t-1", "r-404"); !errors.Is(err, ErrNotFound) || !hit {
		t.Fatalf("L1 负层未过期, A 应仍供哨兵, hit=%v err=%v", hit, err)
	}

	// C（L1 冷）：L2 已 DEL → 回源读到真实新授权（负缓存不拦合法新读）
	c := NewTwoLevelCache(rdb, db, nil)
	p, hit, err := c.Get(ctx, "t-1", "r-404")
	if err != nil || hit {
		t.Fatalf("写链后 L1 冷读应回源读到新授权, hit=%v err=%v", hit, err)
	}
	if !menuEqual(p.MenuIDs, []string{"m1"}) {
		t.Fatalf("写链后应读到新菜单集, got %v", p.MenuIDs)
	}
}

// TestJitterBounds 抖动分布界：确定性源断言两端点+退化分支；真实源断言 500 样本全在界内。
func TestJitterBounds(t *testing.T) {
	base, spread := l2TTLBase, l2JitterSpread

	// 确定性源：恒返 0 → 裸基值
	if got := jitterTTL(base, spread, stubRng{v: 0}); got != base {
		t.Fatalf("抖动 0 应得基值, got %v", got)
	}
	// 确定性源：恒返 spread-1 → 上界内最大值（Int63n 返回 [0,n)）
	if got := jitterTTL(base, spread, stubRng{v: int64(spread) - 1}); got != base+spread-time.Nanosecond {
		t.Fatalf("抖动 spread-1ns 应得 base+spread-1ns, got %v", got)
	}
	// 退化分支：spread=0 或 rng=nil → 裸基值
	if got := jitterTTL(base, 0, stubRng{v: 999}); got != base {
		t.Fatalf("spread=0 应退化基值, got %v", got)
	}
	if got := jitterTTL(base, spread, nil); got != base {
		t.Fatalf("rng=nil 应退化基值, got %v", got)
	}
	// 真实源：500 样本全落 [base, base+spread)
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 500; i++ {
		got := jitterTTL(base, spread, rng)
		if got < base || got >= base+spread {
			t.Fatalf("样本 %d 越界: %v 不在 [%v,%v)", i, got, base, base+spread)
		}
	}
}

// TestSingleflightMerge 击穿防护：同键 100 并发双 miss，回源恰好 1 次，全员共享同一结果。
func TestSingleflightMerge(t *testing.T) {
	_, rdb := testRedis(t)
	db := &fakeStore{menus: []string{"m1", "m2"}, exists: true, delay: 50 * time.Millisecond}
	m := NewTwoLevelCache(rdb, db, nil)
	ctx := context.Background()

	const n = 100
	var wg sync.WaitGroup
	results := make([]*GrantPayload, n)
	hits := make([]bool, n)
	errs := make([]error, n)
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			results[i], hits[i], errs[i] = m.Get(ctx, "t-1", "r-1")
		}(i)
	}
	wg.Wait()

	if db.count() != 1 {
		t.Fatalf("singleflight 应合并为 1 次回源, got %d", db.count())
	}
	for i := 0; i < n; i++ {
		if errs[i] != nil {
			t.Fatalf("并发读 %d 报错: %v", i, errs[i])
		}
		if hits[i] {
			t.Fatalf("并发读 %d 处于回源批次, hit 应为 false", i)
		}
		if !menuEqual(results[i].MenuIDs, []string{"m1", "m2"}) {
			t.Fatalf("并发读 %d 结果不一致: %v", i, results[i].MenuIDs)
		}
	}
	// 合并窗口过后再读：走缓存命中，回源计数不变
	if _, hit, err := m.Get(ctx, "t-1", "r-1"); err != nil || !hit {
		t.Fatalf("并发后读应命中缓存, hit=%v err=%v", hit, err)
	}
	if db.count() != 1 {
		t.Fatalf("缓存命中不应回源, got %d", db.count())
	}
}
