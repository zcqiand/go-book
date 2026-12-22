// NewUUID 手拼 RFC 4122 v4（零三方依赖，version-lock 不收 uuid 库）。
func NewUUID() string {
	var b [16]byte
	if _, err := crand.Read(b[:]); err != nil {
		panic(err) // 测试基础设施：系统熵源不可用即崩
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Ptr 薄包装：字面量取指针（实体可空列构造用）。
func Ptr[T any](v T) *T { return &v }

// loadEnvTest 从 cwd 逐级上溯找 go.mod 定位仓根，把 .env.test 中尚未设置的
// 键补进进程 env（已显式设置的优先，不覆盖）。
func loadEnvTest(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("取 cwd 失败: %v", err)
	}
	for {
		if _, err := os.Stat(dir + string(os.PathSeparator) + "go.mod"); err == nil {
			break
		}
		parent := dir[:strings.LastIndexAny(dir, `/\`)]
		if parent == "" || parent == dir {
			t.Fatal("未找到 go.mod（仓根），无法定位 .env.test")
		}
		dir = parent
	}
	raw, err := os.ReadFile(dir + string(os.PathSeparator) + ".env.test")
	if err != nil {
		return // 无 .env.test 时交由调用方对必需键 fail-fast
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok || key == "" {
			continue
		}
		if os.Getenv(key) == "" {
			_ = os.Setenv(strings.TrimSpace(key), strings.TrimSpace(val))
		}
	}
}