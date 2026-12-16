// driftcheck — 配置漂移检查（xr-know-029 ch023 verify 实测工程，写作期新增素材锚）
//
// 用途:   对比「配置基准」与「实际环境」两类漂移，检出即 exit 2 拦截。
// 输入:   -example <.env.example>  -env <.env 或 .env.test>
//         -nginx <nginx vhost conf>（缺省跳过端口检查）
//         -deploy <deploy 脚本>（可选，检查 SERVER_PORT 字面量一致性）
// Output: stdout 文本报告；exit 0=全绿 2=检出漂移 1=运行错误
// 是否确定性: 是（同输入同输出，零随机零时钟零网络）
// 复用提示: 零三方依赖（纯标准库），家族任意仓 deploy 配置面可直接复跑；
//           单元测试 main_test.go 内置四场景端到端回归（clean/s1/s2/s3）。
// 检查项:  ①端口漂移 ②secrets 泄漏面 ③环境文件缺项（卡面三类）；
//          增项 A=env 多出 key(WARN) 增项 B=deploy 脚本 SERVER_PORT 字面量一致性
//          增项 C=secret 类 key 空值(FAIL)。增项均在报告里带检查项名留痕。
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// finding 单条检查结论
type finding struct {
	check    string // 检查项名
	severity string // FAIL / WARN / NOTE
	file     string
	line     int
	msg      string
}

// portKey 全家族统一端口 key（multi-repo-family §6，X13/X04-X10 同款）
const portKey = "SERVER_PORT"

// secretKeyRe 声明为「不入仓泄漏面」的 key 名形态（大小写不敏感）
var secretKeyRe = regexp.MustCompile(`(?i)(SECRET|PASSWORD|PASSWD|TOKEN|API[_-]?KEY|SIGNING[_-]?KEY|[_-]KEY$|CERT|DATABASE[_-]?URL)`)

// placeholderMarkers 占位值特征（子串，大小写不敏感）——基准 example 里的合法开发态值。
// 全部逐一对照两仓冻结 tag .env.example 真实占位值核实（dev-key-…!、dev123456、
// postgres:postgres、lab-management-secret），禁凭记忆增删。
var placeholderMarkers = []string{
	"example", "sample", "placeholder", "changeme", "change-me",
	"your-", "your_", "dev-key", "dev123", "test123", "dummy", "fake",
	"todo", "fixme", "postgres:postgres", "secret",
}

// proxyPassRe nginx proxy_pass 端口提取
var proxyPassRe = regexp.MustCompile(`proxy_pass\s+(https?://[^:;\s]+):(\d+)`)

// deployPortRe deploy 脚本里 SERVER_PORT 字面量提取（=或空格赋值两种形态）
var deployPortRe = regexp.MustCompile(`SERVER_PORT[=:\s]+['"]?(\d+)`)

// uuidRe UUID 形态（strongRun 扫描前剥离，避免 tenant-id 合法值误报）
var uuidRe = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

// urlRe URL 形态（strongRun 扫描前剥离，域名/路径不是泄漏面）
var urlRe = regexp.MustCompile(`https?://\S+`)

// strongRunRe 真实密钥强特征：≥32 字符的 base64/hex/token 连续串
var strongRunRe = regexp.MustCompile(`[A-Za-z0-9+/=_-]{32,}`)

// parseEnv 解析 env 文件为有序 KEY=VALUE 列表（跳过空行/注释行，剥引号）
func parseEnv(path string) ([][2]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out [][2]string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.Index(line, "=")
		if i < 0 {
			continue
		}
		key := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		if len(val) >= 2 && (val[0] == '"' && val[len(val)-1] == '"' || val[0] == '\'' && val[len(val)-1] == '\'') {
			val = val[1 : len(val)-1]
		}
		out = append(out, [2]string{key, val})
	}
	return out, sc.Err()
}

// isPlaceholder 判断值是否为占位/开发态值
func isPlaceholder(val string) bool {
	low := strings.ToLower(val)
	for _, m := range placeholderMarkers {
		if strings.Contains(low, m) {
			return true
		}
	}
	return false
}

// charClasses 值里出现的字符类数量（小写/大写/数字/符号）
func charClasses(val string) int {
	var low, up, dig, sym bool
	for _, r := range val {
		switch {
		case r >= 'a' && r <= 'z':
			low = true
		case r >= 'A' && r <= 'Z':
			up = true
		case r >= '0' && r <= '9':
			dig = true
		default:
			sym = true
		}
	}
	n := 0
	for _, b := range []bool{low, up, dig, sym} {
		if b {
			n++
		}
	}
	return n
}

// scanStrongLine 对一行文本（已剥离 URL/UUID）找强密钥串，返回命中串（空=未命中）。
// 判定口径（实测调参判例，2026-12-17）：32+ 连续串还须同时含字母与数字——
// 首版只查长度，把 /etc/nginx/sites-available/YOUR_DOMAIN（38 字符）与
// JWT_AUDIENCE=saas-identity-platform-clients（43 字符，'=' 在字符类里连通 key
// 与 value）误判为密钥；路径/标识符无数字，真实 token 两者兼有。
func scanStrongLine(line string) string {
	clean := urlRe.ReplaceAllString(line, "")
	clean = uuidRe.ReplaceAllString(clean, "")
	var hasDig, hasLet bool
	for _, m := range strongRunRe.FindAllString(clean, -1) {
		hasDig, hasLet = false, false
		for _, r := range m {
			switch {
			case r >= '0' && r <= '9':
				hasDig = true
			case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z':
				hasLet = true
			}
		}
		if hasDig && hasLet {
			return m
		}
	}
	return ""
}

// run 执行一次检查，返回退出码（0=全绿 2=检出漂移 1=运行错误）
func run(args []string, stdout io.Writer) int {
	get := func(name, def string) string {
		for i := 0; i < len(args)-1; i++ {
			if args[i] == "-"+name || args[i] == "--"+name {
				return args[i+1]
			}
		}
		return def
	}
	example := get("example", "")
	envPath := get("env", "")
	nginx := get("nginx", "")
	deploy := get("deploy", "")
	if example == "" || envPath == "" {
		fmt.Fprintln(os.Stderr, "usage: driftcheck -example <.env.example> -env <.env> [-nginx <conf>] [-deploy <sh>]")
		return 1
	}
	for _, p := range []string{example, envPath} {
		if _, err := os.Stat(p); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: cannot stat %s: %v\n", p, err)
			return 1
		}
	}

	var fs []finding
	exKV, err := parseEnv(example)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: parse %s: %v\n", example, err)
		return 1
	}
	envKV, err := parseEnv(envPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: parse %s: %v\n", envPath, err)
		return 1
	}
	exKeys := map[string]bool{}
	for _, kv := range exKV {
		exKeys[kv[0]] = true
	}
	envMap := map[string]string{}
	for _, kv := range envKV {
		envMap[kv[0]] = kv[1]
	}

	// —— 检查 ③ 环境文件缺项：.env.example 有而实际环境缺的 key（fail-fast 契约） ——
	for _, kv := range exKV {
		if _, ok := envMap[kv[0]]; !ok {
			fs = append(fs, finding{"env-missing", "FAIL", envPath, 0,
				fmt.Sprintf("缺 key %s（.env.example 声明，实际环境缺项，fail-fast 契约）", kv[0])})
		}
	}

	// —— 增项 A: 实际环境多出的 key（WARN，不拦截——可能是临时调试项） ——
	for _, kv := range envKV {
		if !exKeys[kv[0]] {
			fs = append(fs, finding{"env-extra", "WARN", envPath, 0,
				fmt.Sprintf("多出 key %s（.env.example 未声明）", kv[0])})
		}
	}

	// —— 检查 ② secrets 泄漏面：secret 类 key 的值呈真实密钥形态 ——
	for _, kv := range envKV {
		key, val := kv[0], kv[1]
		if !secretKeyRe.MatchString(key) {
			continue
		}
		if val == "" {
			fs = append(fs, finding{"secret-leak", "FAIL", envPath, 0,
				fmt.Sprintf("key %s 值为空（增项 C：secret 类 key 空值）", key)})
			continue
		}
		if isPlaceholder(val) {
			continue
		}
		if hit := scanStrongLine(val); hit != "" {
			fs = append(fs, finding{"secret-leak", "FAIL", envPath, 0,
				fmt.Sprintf("key %s 值含强密钥特征串（len=%d，形似真实密钥）", key, len(hit))})
			continue
		}
		if len(val) >= 16 && charClasses(val) >= 2 {
			fs = append(fs, finding{"secret-leak", "FAIL", envPath, 0,
				fmt.Sprintf("key %s 值呈真实密钥形态（len=%d，%d 类字符，非占位值）", key, len(val), charClasses(val))})
		}
	}

	// —— 检查 ① 端口漂移：SERVER_PORT 基准 vs nginx proxy_pass 实际值 ——
	envPort, hasPort := envMap[portKey]
	if nginx != "" {
		if _, err := os.Stat(nginx); err == nil {
			ports := scanNginxPorts(nginx)
			if !hasPort {
				fs = append(fs, finding{"port-drift", "NOTE", envPath, 0,
					"实际环境无 SERVER_PORT，端口一致性检查跳过（缺项已由 env-missing 拦截）"})
			}
			for _, p := range ports {
				if hasPort && p.port != envPort {
					fs = append(fs, finding{"port-drift", "FAIL", p.file, p.line,
						fmt.Sprintf("proxy_pass 端口 %s ≠ SERVER_PORT %s（%s）", p.port, envPort, portKey)})
				}
			}
			if len(ports) == 0 {
				fs = append(fs, finding{"port-drift", "NOTE", nginx, 0, "conf 内未发现 proxy_pass 端口"})
			}
			// 检查②扩展：nginx conf 逐行强密钥串扫描（受检文件泄漏面）
			for _, h := range scanStrongRuns(nginx) {
				fs = append(fs, finding{"secret-leak", "FAIL", h.file, h.line,
					fmt.Sprintf("conf 行含强密钥特征串（len=%d，形似真实密钥）", h.len)})
			}
		} else {
			fs = append(fs, finding{"port-drift", "NOTE", nginx, 0, "conf 不存在，端口检查跳过"})
		}
	}

	// —— 增项 B: deploy 脚本 SERVER_PORT 字面量 vs 实际环境 ——
	if deploy != "" {
		if _, err := os.Stat(deploy); err == nil {
			for _, d := range scanDeployPorts(deploy) {
				if hasPort && d.port != envPort {
					fs = append(fs, finding{"port-drift", "FAIL", d.file, d.line,
						fmt.Sprintf("deploy 脚本 SERVER_PORT 字面量 %s ≠ SERVER_PORT %s", d.port, envPort)})
				}
			}
			// 检查②扩展：deploy 脚本逐行强密钥串扫描（受检文件泄漏面）
			for _, h := range scanStrongRuns(deploy) {
				fs = append(fs, finding{"secret-leak", "FAIL", h.file, h.line,
					fmt.Sprintf("deploy 脚本行含强密钥特征串（len=%d，形似真实密钥）", h.len)})
			}
		}
	}

	// —— 报告与退出码 ——
	abs := func(p string) string {
		a, _ := filepath.Abs(p)
		return a
	}
	out := stdout
	fmt.Fprintf(out, "driftcheck report\n")
	fmt.Fprintf(out, "  example: %s\n", abs(example))
	fmt.Fprintf(out, "  env:     %s\n", abs(envPath))
	if nginx != "" {
		fmt.Fprintf(out, "  nginx:   %s\n", abs(nginx))
	}
	if deploy != "" {
		fmt.Fprintf(out, "  deploy:  %s\n", abs(deploy))
	}
	fail := 0
	for _, f := range fs {
		fmt.Fprintf(out, "[%s] %s %s:%d %s\n", f.severity, f.check, f.file, f.line, f.msg)
		if f.severity == "FAIL" {
			fail++
		}
	}
	if fail > 0 {
		fmt.Fprintf(out, "RESULT: DRIFT DETECTED (%d FAIL)\n", fail)
		return 2
	}
	fmt.Fprintf(out, "RESULT: CLEAN (0 FAIL)\n")
	return 0
}

type portHit struct {
	file string
	line int
	port string
}

func scanNginxPorts(path string) []portHit {
	var out []portHit
	sc, closer := lineScanner(path)
	defer closer()
	ln := 0
	for sc.Scan() {
		ln++
		if m := proxyPassRe.FindStringSubmatch(sc.Text()); m != nil {
			out = append(out, portHit{path, ln, m[2]})
		}
	}
	return out
}

func scanDeployPorts(path string) []portHit {
	var out []portHit
	sc, closer := lineScanner(path)
	defer closer()
	ln := 0
	for sc.Scan() {
		ln++
		if m := deployPortRe.FindStringSubmatch(sc.Text()); m != nil {
			out = append(out, portHit{path, ln, m[1]})
		}
	}
	return out
}

// strongHit 强密钥串命中位置
type strongHit struct {
	file string
	line int
	len  int
}

// scanStrongRuns 逐行扫描文件里的强密钥特征串（URL/UUID 已剥离）
func scanStrongRuns(path string) []strongHit {
	var out []strongHit
	sc, closer := lineScanner(path)
	defer closer()
	ln := 0
	for sc.Scan() {
		ln++
		if hit := scanStrongLine(sc.Text()); hit != "" {
			out = append(out, strongHit{path, ln, len(hit)})
		}
	}
	return out
}

func lineScanner(path string) (*bufio.Scanner, func()) {
	f, err := os.Open(path)
	if err != nil {
		return bufio.NewScanner(strings.NewReader("")), func() {}
	}
	return bufio.NewScanner(f), func() { f.Close() }
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
