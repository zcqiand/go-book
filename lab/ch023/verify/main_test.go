package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// —— 单元测试：判定函数口径钉版（防误报回归） ——

func TestIsPlaceholderBaselineValues(t *testing.T) {
	// 两仓冻结 tag .env.example 真实占位值逐字钉版，必须判占位（否则对照全绿破）
	for _, v := range []string{
		"dev-key-32-bytes-minimum-length!",
		"lab-management-secret",
		"dev123456",
		"postgresql://postgres:postgres@127.0.0.1:54321/lab_dev",
		"postgresql://postgres:postgres@127.0.0.1:54321/saas_dev",
	} {
		if !isPlaceholder(v) {
			t.Errorf("isPlaceholder(%q) = false, 基准占位值必须为 true", v)
		}
	}
}

func TestSecretKeySurface(t *testing.T) {
	for _, k := range []string{
		"JWT_SIGNING_KEY", "LAB_SAAS_CLIENT_SECRET", "LAB_SAAS_SERVICE_PASSWORD",
		"DATABASE_URL", "PG_PASSWORD", "SOME_API_KEY",
	} {
		if !secretKeyRe.MatchString(k) {
			t.Errorf("secretKeyRe 不认 %q（泄漏面漏检）", k)
		}
	}
	for _, k := range []string{"SERVER_PORT", "JWT_ISSUER", "JWT_TTL_SECONDS",
		"LAB_SAAS_BASE_URL", "LAB_CORS_ALLOWED_ORIGINS", "LAB_SAAS_CLIENT_ID", "JWT_AUDIENCE"} {
		if secretKeyRe.MatchString(k) {
			t.Errorf("secretKeyRe 误认 %q（非泄漏面误报）", k)
		}
	}
}

func TestStrongRunUUIDExclusion(t *testing.T) {
	// tenant-id 合法 UUID 必须不触发强密钥串（否则 baseline 误报）
	if hit := scanStrongLine("LAB_SAAS_DEFAULT_TENANT_ID=00000000-0000-0000-0000-000000000001"); hit != "" {
		t.Errorf("UUID 被误判强密钥串: %q", hit)
	}
	// 误报判例回归：路径与 KEY=VALUE 连接串（无数字）不得判密钥
	for _, line := range []string{
		`#   1. 复制:cp deploy/nginx-vps.conf.example /etc/nginx/sites-available/YOUR_DOMAIN`,
		`BASE="/home/deploy/lab-management-system-go"`,
		`    printf 'JWT_AUDIENCE=saas-identity-platform-clients\n'`,
		`    printf 'JWT_ISSUER=lab-management-system\n'`,
	} {
		if hit := scanStrongLine(line); hit != "" {
			t.Errorf("合法路径/标识行被误判强密钥串 %q: %q", hit, line)
		}
	}
	// 48 字符 base64 形假密钥必须命中（字母+数字兼具）
	if hit := scanStrongLine("Zm9vYmFyYmF6cXV1eGZvb2JhcmJhenF1eXhmb29iYXJiYXpxdXl4Zm9v"); hit == "" {
		t.Error("48 字符 base64 形串未被强密钥扫描命中")
	}
}

func TestParseEnvQuoteAndComment(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "e.env")
	body := "# comment\n\nA=1\nB = \"two words\"\nC='three'\n"
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	kv, err := parseEnv(p)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, e := range kv {
		got[e[0]] = e[1]
	}
	if got["A"] != "1" || got["B"] != "two words" || got["C"] != "three" {
		t.Fatalf("parseEnv 结果错: %v", got)
	}
}

// —— 端到端回归：clean 全绿 + 三漂移场景全拦截 ——

const nginxTmpl = `server {
    listen 443 ssl http2;
    location / {
        proxy_pass http://127.0.0.1:%s;
    }
}
`

func writeFixture(t *testing.T, envBody, nginxPort string) string {
	t.Helper()
	dir := t.TempDir()
	ex := "# test env example\nSERVER_PORT=5211\nDATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54321/lab_dev\nJWT_SIGNING_KEY=dev-key-32-bytes-minimum-length!\nJWT_ISSUER=lab-management-system\nJWT_TTL_SECONDS=3600\nLAB_SAAS_CLIENT_SECRET=lab-management-secret\nLAB_CORS_ALLOWED_ORIGINS=http://localhost:5201,http://localhost:5202\n"
	if err := os.WriteFile(filepath.Join(dir, "env.example"), []byte(ex), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "env"), []byte(envBody), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "nginx.conf"),
		[]byte(strings.Replace(nginxTmpl, "%s", nginxPort, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runCase(t *testing.T, dir string) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	code := run([]string{
		"-example", filepath.Join(dir, "env.example"),
		"-env", filepath.Join(dir, "env"),
		"-nginx", filepath.Join(dir, "nginx.conf"),
	}, &buf)
	return code, buf.String()
}

const cleanEnvBody = "SERVER_PORT=5211\nDATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54321/lab_dev\nJWT_SIGNING_KEY=dev-key-32-bytes-minimum-length!\nJWT_ISSUER=lab-management-system\nJWT_TTL_SECONDS=3600\nLAB_SAAS_CLIENT_SECRET=lab-management-secret\nLAB_CORS_ALLOWED_ORIGINS=http://localhost:5201,http://localhost:5202\n"

func TestCleanAllGreen(t *testing.T) {
	dir := writeFixture(t, cleanEnvBody, "5211")
	code, out := runCase(t, dir)
	if code != 0 {
		t.Fatalf("对照场景应全绿 exit 0，got %d\n%s", code, out)
	}
	if !strings.Contains(out, "RESULT: CLEAN (0 FAIL)") {
		t.Fatalf("缺 CLEAN 结论行:\n%s", out)
	}
}

func TestScenario1PortDrift(t *testing.T) {
	// nginx proxy_pass 5212 ≠ SERVER_PORT 5211 → 必须拦截
	dir := writeFixture(t, cleanEnvBody, "5212")
	code, out := runCase(t, dir)
	if code != 2 {
		t.Fatalf("场景1端口漂移应 exit 2 拦截，got %d\n%s", code, out)
	}
	if !strings.Contains(out, "port-drift") || !strings.Contains(out, "5212") {
		t.Fatalf("场景1应报 port-drift 且含漂移端口:\n%s", out)
	}
}

func TestScenario2SecretLeak(t *testing.T) {
	// 两个子例：base64 强特征串 + 混合字符类真实密钥形态（值均为杜撰假值）
	leaky := strings.Replace(cleanEnvBody,
		"JWT_SIGNING_KEY=dev-key-32-bytes-minimum-length!",
		"JWT_SIGNING_KEY=Zm9vYmFyYmF6cXV1eGZvb2JhcmJhenF1eXhmb29iYXJiYXpxdXl4Zm9v", 1)
	leaky = strings.Replace(leaky,
		"LAB_SAAS_CLIENT_SECRET=lab-management-secret",
		"LAB_SAAS_CLIENT_SECRET=A1b2C3d4E5f6G7h8I9j0K1l2M3n4O5p6", 1)
	dir := writeFixture(t, leaky, "5211")
	code, out := runCase(t, dir)
	if code != 2 {
		t.Fatalf("场景2密钥泄漏应 exit 2 拦截，got %d\n%s", code, out)
	}
	if !strings.Contains(out, "secret-leak") {
		t.Fatalf("场景2应报 secret-leak:\n%s", out)
	}
	if !strings.Contains(out, "JWT_SIGNING_KEY") || !strings.Contains(out, "LAB_SAAS_CLIENT_SECRET") {
		t.Fatalf("场景2两个泄漏子例都应点名 key:\n%s", out)
	}
}

func TestScenario3MissingKey(t *testing.T) {
	// 删掉 JWT_ISSUER → env-missing 必须拦截
	noIssuer := ""
	for _, line := range strings.Split(cleanEnvBody, "\n") {
		if !strings.HasPrefix(line, "JWT_ISSUER=") {
			noIssuer += line + "\n"
		}
	}
	dir := writeFixture(t, noIssuer, "5211")
	code, out := runCase(t, dir)
	if code != 2 {
		t.Fatalf("场景3缺项应 exit 2 拦截，got %d\n%s", code, out)
	}
	if !strings.Contains(out, "env-missing") || !strings.Contains(out, "JWT_ISSUER") {
		t.Fatalf("场景3应报 env-missing 且点名 JWT_ISSUER:\n%s", out)
	}
}

func TestEmptySecretValue(t *testing.T) {
	// 增项 C：secret 类 key 空值 → FAIL
	empty := strings.Replace(cleanEnvBody,
		"JWT_SIGNING_KEY=dev-key-32-bytes-minimum-length!", "JWT_SIGNING_KEY=", 1)
	dir := writeFixture(t, empty, "5211")
	code, out := runCase(t, dir)
	if code != 2 || !strings.Contains(out, "值为空") {
		t.Fatalf("空值 secret 应拦截:\ncode=%d\n%s", code, out)
	}
}

func TestDeployScriptPortLiteral(t *testing.T) {
	// 增项 B：deploy 脚本 SERVER_PORT 字面量漂移 → FAIL
	dir := writeFixture(t, cleanEnvBody, "5211")
	sh := "#!/bin/sh\nprintf 'SERVER_PORT=5199\\n'\nappend_if_missing SERVER_PORT '5199'\n"
	if err := os.WriteFile(filepath.Join(dir, "deploy.sh"), []byte(sh), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	code := run([]string{
		"-example", filepath.Join(dir, "env.example"),
		"-env", filepath.Join(dir, "env"),
		"-nginx", filepath.Join(dir, "nginx.conf"),
		"-deploy", filepath.Join(dir, "deploy.sh"),
	}, &buf)
	if code != 2 || !strings.Contains(buf.String(), "deploy 脚本 SERVER_PORT 字面量 5199") {
		t.Fatalf("deploy 字面量漂移应拦截:\ncode=%d\n%s", code, buf.String())
	}
}

func TestUsageError(t *testing.T) {
	var buf bytes.Buffer
	if code := run([]string{}, &buf); code != 1 {
		t.Fatalf("缺参数应 exit 1，got %d", code)
	}
}
