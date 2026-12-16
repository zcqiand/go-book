package observeadmin

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminMuxServesProfileIndex(t *testing.T) {
	ts := httptest.NewServer(AdminMux())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/debug/pprof/")
	if err != nil {
		t.Fatalf("index 请求失败: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.Contains(string(body), "goroutine") {
		t.Fatalf("index 应 200 且列出 goroutine profile: %d %s", resp.StatusCode, body[:min(len(body), 200)])
	}
}

func TestAdminMuxServesHeapProfile(t *testing.T) {
	ts := httptest.NewServer(AdminMux())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/debug/pprof/heap")
	if err != nil {
		t.Fatalf("heap 请求失败: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || len(body) == 0 {
		t.Fatalf("heap profile 应 200 且非空: %d %d bytes", resp.StatusCode, len(body))
	}
}

func TestMountOnServeMux(t *testing.T) {
	mux := http.NewServeMux()
	MountOnServeMux(mux)
	ts := httptest.NewServer(mux)
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/debug/pprof/goroutine?debug=1")
	if err != nil {
		t.Fatalf("goroutine 请求失败: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.Contains(string(body), "goroutine profile") {
		t.Fatalf("形态 B 主 mux 应可取 goroutine profile")
	}
}
