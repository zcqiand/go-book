// fake_test.go — 量纲 3（可注入点数）的实测证据 + 两臂行为对照。
//
// after 臂：四个 fake 全部经构造函数注入且真实接管调用（证明 4 个接口缝可用）；
// before 臂：依赖焊死为实现类型、无任何缝，只能对着实现类型断言其行为缺陷。
package dilab

import (
	"context"
	"testing"
	"time"

	"dilab/internal/config"
)

// ---- 四个 fake（接口缝的注入证明）----

type fakeIDP struct {
	endpoint string
	calls    int
}

func (f *fakeIDP) Endpoint() string { f.calls++; return f.endpoint }

type fakeStore struct {
	rows     map[string]string
	setCalls int
}

func (f *fakeStore) Set(key, value string) error { f.setCalls++; f.rows[key] = value; return nil }
func (f *fakeStore) Get(key string) (string, bool) {
	v, ok := f.rows[key]
	return v, ok
}
func (f *fakeStore) Ping() error { return nil }

type fakeHTTP struct {
	timeout time.Duration
}

func (f *fakeHTTP) Timeout() time.Duration { return f.timeout }

type fakeCache struct {
	ttl     time.Duration
	entries map[string]string
}

func (f *fakeCache) TTL() time.Duration              { return f.ttl }
func (f *fakeCache) Put(key, value string)           { f.entries[key] = value }

// 编译期断言：fake 确实满足出站端口（注入资格证明）。
var (
	_ IDP         = (*fakeIDP)(nil)
	_ Store       = (*fakeStore)(nil)
	_ HTTPClient  = (*fakeHTTP)(nil)
	_ Cache       = (*fakeCache)(nil)
)

// fakeConfig 四 fake 的配置原语（before 臂只能用它，无法替换依赖本身）。
func fakeConfig() *config.Config {
	return &config.Config{
		IDPEndpoint:     "https://fake-idp.example",
		IDPBase:         "https://fake-idp.example",
		ClientID:        "client-demo",
		ClientSecret:    "secret-demo",
		DefaultTenantID: "tenant-demo",
		ServiceClientID: "service-demo",
		CacheTTL:        time.Minute,
	}
}

// TestAfterService_AcceptsFakes 四个 fake 全部注入并真实接管调用路径。
func TestAfterService_AcceptsFakes(t *testing.T) {
	idp := &fakeIDP{endpoint: "https://fake-idp.example"}
	store := &fakeStore{rows: map[string]string{}}
	httpc := &fakeHTTP{timeout: 9 * time.Second}
	cache := &fakeCache{ttl: time.Minute, entries: map[string]string{}}
	svc := NewSnapshotService(idp, store, httpc, cache)

	key, err := svc.Create(context.Background(), "demo")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if key != "snapshot:demo" {
		t.Fatalf("key = %q, want snapshot:demo", key)
	}

	// 写入路径走了注入的 fake store（而非真实现），值由 fake 依赖决定。
	want := "https://fake-idp.example|9|1m0s"
	if got := store.rows["snapshot:demo"]; got != want {
		t.Fatalf("store value = %q, want %q", got, want)
	}
	if store.setCalls != 1 {
		t.Fatalf("store.setCalls = %d, want 1", store.setCalls)
	}
	if cache.entries["snapshot:demo"] != want {
		t.Fatalf("cache value = %q, want %q", cache.entries["snapshot:demo"], want)
	}

	// 读路径同样走注入的 fake，并驱动 fake 计数（证明调用真路由到 fake）。
	got, ok := svc.Get(context.Background(), "demo")
	if !ok || got != want {
		t.Fatalf("Get = (%q, %v), want (%q, true)", got, ok, want)
	}
	if idp.calls == 0 {
		t.Fatalf("注入的 fakeIDP 未被调用，注入未生效")
	}

	if err := svc.Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

// TestAfterFromConfig_Roundtrip 组合根装配后跨调用状态共享（依赖单例语义）。
func TestAfterFromConfig_Roundtrip(t *testing.T) {
	svc, err := NewSnapshotServiceFromConfig(fakeConfig(), "mem://demo")
	if err != nil {
		t.Fatalf("NewSnapshotServiceFromConfig: %v", err)
	}
	if _, err := svc.Create(context.Background(), "demo"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, ok := svc.Get(context.Background(), "demo")
	if !ok {
		t.Fatalf("after 形态组合根持有同一连接，Get 应命中 Create 的写入")
	}
	want := "https://fake-idp.example|30|1m0s"
	if got != want {
		t.Fatalf("Get = %q, want %q", got, want)
	}
}

// TestBeforeForm_StateNotSharedAcrossCalls before 臂行为缺陷实证：
// 每次调用函数体内 gormlite.Open 新开连接，Create 的写入在 Get 中不可见。
func TestBeforeForm_StateNotSharedAcrossCalls(t *testing.T) {
	svc := NewBeforeSnapshotService(fakeConfig(), "mem://demo")
	if _, err := svc.Create(context.Background(), "demo"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, ok := svc.Get(context.Background(), "demo"); ok {
		t.Fatalf("before 形态预期跨调用状态不共享（每函数体现取新连接），却读到了写入")
	}
	if err := svc.Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}
