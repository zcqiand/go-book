// 写作期引入的教学片段，非冻结 tag v0.2.6-20261210 存量。
package govclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"chaos-verify/internal/breaker"
)

// hang 上游：2s 超时包装生效（远小于原生 10s）。
func TestCallTimeoutWrapping(t *testing.T) {
	hang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second) // 模拟 hang：略超 2s 客户端超时（Close 不久等）
	}))
	defer hang.Close()
	c := New(hang.URL, 2*time.Second, breaker.New(breaker.Params{FailThreshold: 100, Cooldown: time.Second}))
	start := time.Now()
	_, err := c.Call(context.Background(), "/api/v1/auth/login", []byte(`{}`))
	el := time.Since(start)
	if err == nil {
		t.Fatal("want timeout error, got nil")
	}
	if el < 1900*time.Millisecond || el > 3*time.Second {
		t.Fatalf("elapsed = %v, want ~2s", el)
	}
}

// 5xx 回灌熔断：第 3 败开闸，open 期零上游消耗。
func TestCallBreakerTripsOn5xx(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	br := breaker.New(breaker.Params{FailThreshold: 3, Cooldown: time.Second})
	c := New(srv.URL, 2*time.Second, br)
	for i := 0; i < 3; i++ {
		if _, err := c.Call(context.Background(), "/x", nil); err == nil {
			t.Fatalf("req %d want error", i+1)
		}
	}
	if br.State() != breaker.Open {
		t.Fatalf("state = %s, want open", br.State())
	}
	before := hits
	if _, err := c.Call(context.Background(), "/x", nil); err == nil {
		t.Fatal("open-period call want ErrOpen fast fail")
	}
	if hits != before {
		t.Fatalf("open period hit upstream %d times, want 0", hits-before)
	}
}

// 降级分支：主功能兜底值保持，次要功能放弃（nil 不碍主流程）。
func TestDegradeBranches(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	br := breaker.New(breaker.Params{FailThreshold: 100, Cooldown: time.Second})
	f := NewFeature(New(srv.URL, 2*time.Second, br))
	if got := f.TenantName(context.Background(), "t-1"); got != "default-tenant" {
		t.Fatalf("TenantName = %q, want degrade default", got)
	}
	if f.Banner(context.Background()) != nil {
		t.Fatal("Banner = non-nil, want nil (secondary abandoned)")
	}
}
