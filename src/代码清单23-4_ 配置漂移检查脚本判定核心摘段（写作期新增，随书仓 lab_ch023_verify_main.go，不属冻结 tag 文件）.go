// finding 单条检查结论
type finding struct {
	check    string // 检查项名
	severity string // FAIL / WARN / NOTE
	file     string
	line     int
	msg      string
}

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

// strongRunRe 真实密钥强特征：≥32 字符的 base64/hex/token 连续串
var strongRunRe = regexp.MustCompile(`[A-Za-z0-9+/=_-]{32,}`)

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

// —— 以下为 run() 内三类检查项的判定核心（增项 B 的 deploy 端口比对同构，摘略） ——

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
		} else {
			fs = append(fs, finding{"port-drift", "NOTE", nginx, 0, "conf 不存在，端口检查跳过"})
		}
	}