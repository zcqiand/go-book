package verifyb

// contract_test.go — ch010 B 臂：契约快照测试（响应形状 golden 断言）+ 漂移拦截实测。
// 被测对象：saas-baseline 冻结快照（v0.2.6-20261215）起服实例 :5111（A 臂起服链）。
// 隔离库：x029_ch010_verify @ 127.0.0.1:54321。
// 用法：先 SNAPSHOT_UPDATE=1 go test ./... 录制 golden；再 go test ./... 断言。
// golden = 响应体逐字节快照（compact 后），另带信封键集断言（非录制派生，防录制自证）。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	baseURL       = "http://127.0.0.1:5111"
	acmeTenantID  = "00000000-0000-0000-0000-000000000001"
	globexTenantID = "00000000-0000-0000-0000-000000000002"
	ghostRoleID   = "ffffffff-ffff-ffff-ffff-ffffffffffff"
)

var accessToken string

func TestMain(m *testing.M) {
	tok, err := login()
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL login failed: %v\n", err)
		os.Exit(1)
	}
	accessToken = tok
	os.Exit(m.Run())
}

func login() (string, error) {
	body := `{"username":"alice","password":"dev123456","clientId":"lab-management"}`
	resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", strings.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("login status %d: %s", resp.StatusCode, raw)
	}
	var out struct {
		AccessToken string `json:"accessToken"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("empty accessToken: %s", raw)
	}
	return out.AccessToken, nil
}

func doJSON(t *testing.T, method, path string, withToken bool, reqBody string) (int, []byte) {
	t.Helper()
	var bodyReader io.Reader
	if reqBody != "" {
		bodyReader = strings.NewReader(reqBody)
	}
	req, err := http.NewRequest(method, baseURL+path, bodyReader)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if withToken {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, raw
}

func compact(raw []byte) []byte {
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return raw
	}
	return buf.Bytes()
}

func keysOf(m map[string]any) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// assertSnapshot 状态码断言 + golden 逐字节快照断言（漂移时 Fatalf 输出 golden/live 原文对照）。
func assertSnapshot(t *testing.T, name string, status int, raw []byte, wantStatus int) {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("[%s] status = %d, want %d; body: %s", name, status, wantStatus, raw)
	}
	got := compact(raw)
	goldenPath := filepath.Join("golden", name+".json")
	if os.Getenv("SNAPSHOT_UPDATE") == "1" {
		if err := os.MkdirAll("golden", 0o755); err != nil {
			t.Fatalf("[%s] mkdir golden: %v", name, err)
		}
		if err := os.WriteFile(goldenPath, append(got, '\n'), 0o644); err != nil {
			t.Fatalf("[%s] write golden: %v", name, err)
		}
		t.Logf("[%s] golden recorded -> %s (%d bytes)", name, goldenPath, len(got))
		return
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("[%s] read golden: %v（先 SNAPSHOT_UPDATE=1 go test 录制基线）", name, err)
	}
	want = bytes.TrimRight(want, "\r\n")
	if !bytes.Equal(want, got) {
		t.Fatalf("[%s] 响应形状漂移！\n--- golden (%s) ---\n%s\n--- live ---\n%s", name, goldenPath, want, got)
	}
	t.Logf("[%s] snapshot match (%d bytes)", name, len(got))
}

// assertEnvelopeKeys 信封键集断言：四键 items/page/pageSize/total（来自 A 臂读数，非录制派生）。
func assertEnvelopeKeys(t *testing.T, name string, raw []byte, itemKeys []string) {
	t.Helper()
	var env map[string]any
	if err := json.Unmarshal(compact(raw), &env); err != nil {
		t.Errorf("[%s] 解析信封失败: %v", name, err)
		return
	}
	for _, k := range []string{"items", "page", "pageSize", "total"} {
		if _, ok := env[k]; !ok {
			t.Errorf("[%s] 信封缺键 %q；实有键集=%v", name, k, keysOf(env))
		}
	}
	if len(env) != 4 {
		t.Errorf("[%s] 信封应为四键，实有 %d 键: %v", name, len(env), keysOf(env))
	}
	items, ok := env["items"].([]any)
	if !ok || len(items) == 0 {
		t.Errorf("[%s] items 非空数组: %v", name, env["items"])
		return
	}
	first, ok := items[0].(map[string]any)
	if !ok {
		t.Errorf("[%s] items[0] 非对象: %v", name, items[0])
		return
	}
	for _, k := range itemKeys {
		if _, ok := first[k]; !ok {
			t.Errorf("[%s] 列表项缺键 %q；实有=%v", name, k, keysOf(first))
		}
	}
}

// TestS1_TenantsList 租户列表：envelope 四键 + 逐字节快照。
func TestS1_TenantsList(t *testing.T) {
	status, raw := doJSON(t, "GET", "/api/v1/admin/tenants?page=0&pageSize=20", true, "")
	if status != 200 {
		t.Fatalf("status = %d; body: %s", status, raw)
	}
	assertEnvelopeKeys(t, "s1_tenants_list", raw, []string{"id", "tenantKey", "name", "status", "createdAt", "updatedAt"})
	assertSnapshot(t, "s1_tenants_list", status, raw, 200)
}

// TestS2a_CreateMissingName 创建租户缺必填 name → 400 错误信封快照。
func TestS2a_CreateMissingName(t *testing.T) {
	status, raw := doJSON(t, "POST", "/api/v1/admin/tenants", true, `{"tenantKey":"ch010b-probe"}`)
	if status != 400 {
		t.Fatalf("status = %d; body: %s", status, raw)
	}
	var env map[string]any
	_ = json.Unmarshal(compact(raw), &env)
	if env["code"] != "BAD_REQUEST" {
		t.Errorf("code = %v, want BAD_REQUEST", env["code"])
	}
	assertSnapshot(t, "s2a_create_missing_name", status, raw, 400)
}

// TestS3a_RolesList 角色列表：envelope 四键 + 逐字节快照。
func TestS3a_RolesList(t *testing.T) {
	status, raw := doJSON(t, "GET", "/api/v1/tenants/"+acmeTenantID+"/roles?page=0&pageSize=20", true, "")
	if status != 200 {
		t.Fatalf("status = %d; body: %s", status, raw)
	}
	assertEnvelopeKeys(t, "s3a_roles_list", raw, []string{"id", "roleCode", "roleName", "status", "tenantId", "clientId", "isPreset", "description", "createdAt", "updatedAt"})
	assertSnapshot(t, "s3a_roles_list", status, raw, 200)
}

// TestS3b_RoleNotFound 本租户取不存在 id → 404 不泄露存在性信封快照。
func TestS3b_RoleNotFound(t *testing.T) {
	status, raw := doJSON(t, "GET", "/api/v1/tenants/"+acmeTenantID+"/roles/"+ghostRoleID, true, "")
	if status != 404 {
		t.Fatalf("status = %d; body: %s", status, raw)
	}
	var env map[string]any
	_ = json.Unmarshal(compact(raw), &env)
	if env["code"] != "NOT_FOUND" {
		t.Errorf("code = %v, want NOT_FOUND", env["code"])
	}
	assertSnapshot(t, "s3b_role_404", status, raw, 404)
}

// TestS3c_CrossTenantForbidden 跨租户越界 → 403 信封快照（存在性口径对照面）。
func TestS3c_CrossTenantForbidden(t *testing.T) {
	status, raw := doJSON(t, "GET", "/api/v1/tenants/"+globexTenantID+"/roles?page=0&pageSize=20", true, "")
	if status != 403 {
		t.Fatalf("status = %d; body: %s", status, raw)
	}
	var env map[string]any
	_ = json.Unmarshal(compact(raw), &env)
	if env["code"] != "FORBIDDEN" {
		t.Errorf("code = %v, want FORBIDDEN", env["code"])
	}
	assertSnapshot(t, "s3c_roles_tenant_mismatch", status, raw, 403)
}
