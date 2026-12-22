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