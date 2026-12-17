package main

// 回归口径：lint 对两仓快照对照全绿（ERROR=0，WARN 计数钉版）；
// diff 对 8 个漂移夹具逐一断言命中规则与 exit 码；clean 对照零漂移。
// baseline 快照只读，测试仅读不写。

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func jsonUnmarshalInto(s string, v any) error {
	return json.Unmarshal([]byte(s), v)
}

const (
	saasSpec = "../saas-baseline/internal/impl/harness/docs/api-docs/openapi.json"
	labSpec  = "../lab-baseline/internal/impl/harness/docs/api-docs/openapi.json"
)

func fixture(name string) string {
	return filepath.Join("fixtures", name)
}

// ---- lint ----

func TestLintSaasBaselineAllGreen(t *testing.T) {
	d, err := loadDoc(saasSpec)
	if err != nil {
		t.Fatalf("load saas spec: %v", err)
	}
	finds := lintDoc(d)
	errCount, warnCount := 0, 0
	byRule := map[string]int{}
	for _, f := range finds {
		byRule[f.rule]++
		if f.severity == "ERROR" {
			errCount++
		} else {
			warnCount++
		}
	}
	if errCount != 0 {
		t.Fatalf("saas baseline lint ERROR=%d (expect 0): %+v", errCount, finds)
	}
	// 钉版回归值：47 op 中仅 /api/v1/auth/logout（仅 204 无错误响应）触发 W-L6=1；
	// 72 参数/41 schema/203 property 均无 description（TypeSpec emit 形态）。
	want := map[string]int{"W-L6": 1, "W-L7": 72, "W-L8": 41, "W-L9": 203}
	for rule, n := range want {
		if byRule[rule] != n {
			t.Errorf("saas %s = %d, want %d", rule, byRule[rule], n)
		}
	}
	if warnCount != 317 {
		t.Errorf("saas total WARN = %d, want 317", warnCount)
	}
}

func TestLintLabBaselineAllGreen(t *testing.T) {
	d, err := loadDoc(labSpec)
	if err != nil {
		t.Fatalf("load lab spec: %v", err)
	}
	finds := lintDoc(d)
	errCount := 0
	byRule := map[string]int{}
	for _, f := range finds {
		byRule[f.rule]++
		if f.severity == "ERROR" {
			errCount++
		}
	}
	if errCount != 0 {
		t.Fatalf("lab baseline lint ERROR=%d (expect 0): %+v", errCount, finds)
	}
	// 钉版回归值：136 参数/94 schema/647 property 无 description；
	// W-L6=1（/api/_frontend-bind/snapshot 仅 200 无错误响应）。
	want := map[string]int{"W-L6": 1, "W-L7": 136, "W-L8": 94, "W-L9": 647}
	for rule, n := range want {
		if byRule[rule] != n {
			t.Errorf("lab %s = %d, want %d", rule, byRule[rule], n)
		}
	}
}

func TestLintCounts(t *testing.T) {
	d, err := loadDoc(saasSpec)
	if err != nil {
		t.Fatalf("load saas spec: %v", err)
	}
	if got := len(d.Paths); got != 28 {
		t.Errorf("saas paths = %d, want 28", got)
	}
	if got := opCount(d); got != 47 {
		t.Errorf("saas ops = %d, want 47", got)
	}
	d2, err := loadDoc(labSpec)
	if err != nil {
		t.Fatalf("load lab spec: %v", err)
	}
	if got := len(d2.Paths); got != 64 {
		t.Errorf("lab paths = %d, want 64", got)
	}
	if got := opCount(d2); got != 120 {
		t.Errorf("lab ops = %d, want 120", got)
	}
}

func TestLintRunExitCodes(t *testing.T) {
	var buf bytes.Buffer
	if got := run([]string{"lint", "-spec", saasSpec}, &buf); got != exitOK {
		t.Errorf("lint saas exit = %d, want 0", got)
	}
	if !strings.Contains(buf.String(), "RESULT: PASS") {
		t.Errorf("lint saas output missing RESULT: PASS")
	}
	buf.Reset()
	if got := run([]string{"lint", "-spec", "no-such-file.json"}, &buf); got != exitErr {
		t.Errorf("lint missing file exit = %d, want 1", got)
	}
}

// lint 对 d1 夹具不串扰：d1 只删 path，剩余文档结构自洽，lint 应 PASS。
// 钉住「lint=规范面，diff=变更面」分工，防规则串扰。
func TestLintDoesNotFireOnPathRemoval(t *testing.T) {
	var buf bytes.Buffer
	if got := run([]string{"lint", "-spec", fixture("d1-delete-path.json")}, &buf); got != exitOK {
		t.Fatalf("lint d1 fixture exit = %d, want 0 (lint must not cross-fire on diff mutations)", got)
	}
}

// ---- diff：破坏性场景（期望全部 BLOCKED / exit 2 / 恰一条 BREAK） ----

func TestDiffBreakingScenarios(t *testing.T) {
	cases := []struct {
		fixture string
		tag     string
		substr  string
	}{
		{"d1-delete-path.json", "D1", "path removed: /api/v1/oauth/authorize"},
		{"d2-delete-operation.json", "D2", "operation removed: POST /api/v1/oauth/token"},
		{"d3-delete-response.json", "D3", "loses 200"},
		{"d4-type-change.json", "D4", "TokenRequest.code t:string -> t:integer"},
		{"d5-required-added.json", "D5", "required added on request schema TokenRequest: code"},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			oldD, err := loadDoc(saasSpec)
			if err != nil {
				t.Fatalf("load old: %v", err)
			}
			newD, err := loadDoc(fixture(c.fixture))
			if err != nil {
				t.Fatalf("load new: %v", err)
			}
			finds := diffDocs(oldD, newD)
			var breaks []diffFinding
			for _, f := range finds {
				if f.sev == "BREAK" {
					breaks = append(breaks, f)
				}
			}
			if len(breaks) != 1 {
				t.Fatalf("BREAK count = %d, want 1: %+v", len(breaks), finds)
			}
			if breaks[0].tag != c.tag {
				t.Errorf("tag = %s, want %s", breaks[0].tag, c.tag)
			}
			if !strings.Contains(breaks[0].msg, c.substr) {
				t.Errorf("msg %q missing %q", breaks[0].msg, c.substr)
			}
			var buf bytes.Buffer
			if got := run([]string{"diff", "-old", saasSpec, "-new", fixture(c.fixture)}, &buf); got != exitBlock {
				t.Errorf("exit = %d, want 2", got)
			}
			if !strings.Contains(buf.String(), "RESULT: BLOCKED") {
				t.Errorf("output missing RESULT: BLOCKED")
			}
		})
	}
}

// ---- diff：非破坏白名单对照（期望 CLEAN / exit 0 / 零 BREAK） ----

func TestDiffWhitelistScenarios(t *testing.T) {
	cases := []struct {
		fixture string
		tag     string
		safeN   int
	}{
		{"w1-add-path.json", "W1", 1}, // 新 path 整体由「path added」一条计（新 path 不重复发 operation added）
		{"w2-add-response.json", "W2", 1},
		{"w3-optional-field.json", "W3", 1},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			oldD, err := loadDoc(saasSpec)
			if err != nil {
				t.Fatalf("load old: %v", err)
			}
			newD, err := loadDoc(fixture(c.fixture))
			if err != nil {
				t.Fatalf("load new: %v", err)
			}
			finds := diffDocs(oldD, newD)
			breakN, tagN := 0, 0
			for _, f := range finds {
				if f.sev == "BREAK" {
					breakN++
				}
				if f.tag == c.tag {
					tagN++
				}
			}
			if breakN != 0 {
				t.Fatalf("whitelist scenario fired BREAK=%d (false positive): %+v", breakN, finds)
			}
			if tagN != c.safeN {
				t.Errorf("tag %s count = %d, want %d", c.tag, tagN, c.safeN)
			}
			var buf bytes.Buffer
			if got := run([]string{"diff", "-old", saasSpec, "-new", fixture(c.fixture)}, &buf); got != exitOK {
				t.Errorf("exit = %d, want 0", got)
			}
			if !strings.Contains(buf.String(), "RESULT: CLEAN") {
				t.Errorf("output missing RESULT: CLEAN")
			}
		})
	}
}

// ---- diff：clean 对照（old=new，零漂移零噪音） ----

func TestDiffClean(t *testing.T) {
	var buf bytes.Buffer
	if got := run([]string{"diff", "-old", saasSpec, "-new", saasSpec}, &buf); got != exitOK {
		t.Errorf("clean diff exit = %d, want 0", got)
	}
	out := buf.String()
	if !strings.Contains(out, "RESULT: CLEAN") {
		t.Errorf("clean output missing RESULT: CLEAN")
	}
	if !strings.Contains(out, "BREAK=0 SAFE=0 WARN=0") {
		t.Errorf("clean output should be silent: %s", out)
	}
}

// ---- diff：非请求侧 required 收紧降级 WARN（D5 只拦请求 schema） ----

func TestDiffRequiredAddOnResponseSchemaIsWarn(t *testing.T) {
	oldD, err := loadDoc(saasSpec)
	if err != nil {
		t.Fatalf("load old: %v", err)
	}
	newD, err := loadDoc(saasSpec)
	if err != nil {
		t.Fatalf("load new: %v", err)
	}
	// LoginResponse 是响应侧 schema（requestBody 不引用它）
	newD.Components.Schemas["LoginResponse"].Required =
		append(newD.Components.Schemas["LoginResponse"].Required, "tokenType")
	finds := diffDocs(oldD, newD)
	for _, f := range finds {
		if f.sev == "BREAK" {
			t.Fatalf("response-side required add fired BREAK (should be WARN note): %+v", finds)
		}
	}
	found := false
	for _, f := range finds {
		if f.tag == "NOTE" && strings.Contains(f.msg, "non-request schema LoginResponse") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected NOTE for non-request schema required add: %+v", finds)
	}
}

// ---- sig 签名单元 ----

func TestSig(t *testing.T) {
	cases := []struct {
		a, b  string
		equal bool
	}{
		{`{"type":"string"}`, `{"type":"string"}`, true},
		{`{"type":"string"}`, `{"type":"integer"}`, false},
		{`{"type":"string","format":"date-time"}`, `{"type":"string"}`, false},
		{`{"$ref":"#/components/schemas/LoginResponse"}`, `{"$ref":"#/components/schemas/LoginResponse"}`, true},
		{`{"$ref":"#/components/schemas/LoginResponse"}`, `{"$ref":"#/components/schemas/ErrorResponse"}`, false},
		{`{"type":"array","items":{"type":"string"}}`, `{"type":"array","items":{"type":"integer"}}`, false},
		{`{"anyOf":[{"$ref":"#/a"},{"$ref":"#/b"}]}`, `{"anyOf":[{"$ref":"#/b"},{"$ref":"#/a"}]}`, true},
	}
	for i, c := range cases {
		var sa, sb schemaNode
		if err := jsonUnmarshalInto(c.a, &sa); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		if err := jsonUnmarshalInto(c.b, &sb); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		if got := sig(&sa) == sig(&sb); got != c.equal {
			t.Errorf("case %d: sig(%s) vs sig(%s) equal=%v, want %v", i, c.a, c.b, got, c.equal)
		}
	}
}

// ---- usage / IO 错误 ----

func TestRunUsageErrors(t *testing.T) {
	var buf bytes.Buffer
	if got := run([]string{}, &buf); got != exitErr {
		t.Errorf("no args exit = %d, want 1", got)
	}
	buf.Reset()
	if got := run([]string{"lint"}, &buf); got != exitErr {
		t.Errorf("lint no spec exit = %d, want 1", got)
	}
	buf.Reset()
	if got := run([]string{"diff", "-old", saasSpec}, &buf); got != exitErr {
		t.Errorf("diff missing new exit = %d, want 1", got)
	}
	buf.Reset()
	if got := run([]string{"bogus"}, &buf); got != exitErr {
		t.Errorf("unknown subcommand exit = %d, want 1", got)
	}
}

// 守护：baseline 快照在本工程相对路径可达（防挪目录后测试静默假绿）
func TestBaselinesReachable(t *testing.T) {
	for _, p := range []string{saasSpec, labSpec} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("baseline unreachable %s: %v", p, err)
		}
	}
}
