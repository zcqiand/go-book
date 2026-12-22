package bigram

import (
	"strings"
	"testing"
)

func toksText(toks []Token) []string {
	out := make([]string, len(toks))
	for i, t := range toks {
		out[i] = t.Text
	}
	return out
}

// 纯中文：重叠二元切分
func TestTokenizePureChinese(t *testing.T) {
	got := Tokenize("混凝土")
	want := []Token{{Text: "混凝", Adjacent: false}, {Text: "凝土", Adjacent: true}}
	if len(got) != len(want) {
		t.Fatalf("混凝土: got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("混凝土 token[%d]: got %+v want %+v", i, got[i], want[i])
		}
	}
	if got2 := Tokenize("试块"); len(got2) != 1 || got2[0].Text != "试块" {
		t.Fatalf("试块: got %v", got2)
	}
}

// 纯 ASCII：字母数字串整词保留、小写化，符号为分隔符
func TestTokenizePureASCII(t *testing.T) {
	got := Tokenize("HT-2026-000123")
	wantText := []string{"ht", "2026", "000123"}
	gotText := toksText(got)
	for i := range wantText {
		if gotText[i] != wantText[i] {
			t.Fatalf("HT-2026-000123: got %v want %v", gotText, wantText)
		}
	}
	for _, tk := range got {
		if tk.Adjacent {
			t.Fatalf("HT-2026-000123: token %q 不应与相邻（中间有连字符）", tk.Text)
		}
	}
	if got2 := Tokenize("YP20260001"); len(got2) != 1 || got2[0].Text != "yp20260001" {
		t.Fatalf("YP20260001: got %v", got2)
	}
}

// 中英混合：ASCII 整词与 CJK 二元边界直连（无分隔符时 Adjacent=true）
func TestTokenizeMixed(t *testing.T) {
	got := Tokenize("C30混凝土试块")
	want := []Token{
		{Text: "c30", Adjacent: false},
		{Text: "混凝", Adjacent: true},
		{Text: "凝土", Adjacent: true},
		{Text: "土试", Adjacent: true},
		{Text: "试块", Adjacent: true},
	}
	if len(got) != len(want) {
		t.Fatalf("C30混凝土试块: got %+v want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("C30混凝土试块 token[%d]: got %+v want %+v", i, got[i], want[i])
		}
	}
	// 带空格的混合：边界断开
	got2 := Tokenize("C30 混凝土")
	if got2[1].Adjacent {
		t.Fatalf("C30 混凝土: 空格后 token 不应 Adjacent, got %+v", got2)
	}
}

// tsquery 渲染：相邻链 <->、断点组 &、词元加引号
func TestTsqueryText(t *testing.T) {
	cases := []struct {
		kw   string
		want string
	}{
		{"混凝土", "'混凝' <-> '凝土'"},
		{"试块", "'试块'"},
		{"HT-2026-000123", "'ht' & '2026' & '000123'"},
		{"C30混凝土试块", "'c30' <-> '混凝' <-> '凝土' <-> '土试' <-> '试块'"},
		{"检测报告", "'检测' <-> '测报' <-> '报告'"},
	}
	for _, c := range cases {
		if got := TsqueryText(Tokenize(c.kw)); got != c.want {
			t.Fatalf("TsqueryText(%q) = %q want %q", c.kw, got, c.want)
		}
	}
	if got := TsqueryText(nil); got != "" {
		t.Fatalf("TsqueryText(nil) = %q want \"\"", got)
	}
}

// 单字查询降级：长度 1 的中文段必须回退 LIKE
func TestNeedsFallback(t *testing.T) {
	cases := []struct {
		kw   string
		want bool
	}{
		{"水", true},
		{"混凝土", false},
		{"混-土", true},  // 两个单字中文段
		{"C30", false},   // 纯 ASCII 不降级（词级匹配语义见回执取舍注）
		{"C30 混凝土", false},
		{"", true},
		{" - ", true},
	}
	for _, c := range cases {
		if got := NeedsFallback(c.kw); got != c.want {
			t.Fatalf("NeedsFallback(%q) = %v want %v", c.kw, got, c.want)
		}
	}
}

// 语义等价性（单元级地面真值）：非降级中文关键词的 bigram 短语匹配
// 必须与 strings.Contains（即 LIKE '%kw%' 语义）逐例一致。
func TestBigramPhraseEqualsSubstringForChinese(t *testing.T) {
	phraseMatch := func(doc, q string) bool {
		dt, qt := Tokenize(doc), Tokenize(q)
		for i := 0; i+len(qt) <= len(dt); i++ {
			ok := true
			for j := range qt {
				if dt[i+j].Text != qt[j].Text {
					ok = false
					break
				}
				if j > 0 && !dt[i+j].Adjacent { // 查询链内不允许文档侧有分隔符断点
					ok = false
					break
				}
			}
			if ok {
				return true
			}
		}
		return false
	}
	docs := []string{
		"C35混凝土抗渗试块",
		"HRB400E钢筋原材",
		"SBS改性沥青防水卷材",
		"凝固土样（干扰例：含 凝土 不含 混凝土）",
		"混凝土",        // 恰等长
		"土",            // 单字文档段
		"混",            // 单字文档段
		"混凝土凝土",     // 重叠二元复现
		"水泥砂浆试块",     // 含试块不含混凝土
		"混 凝土",        // 分隔符切断
		"C30混凝土",      // 混合边界
		"抗渗混凝土试块抗压", // 长段多次出现
	}
	queries := []string{"混凝土", "试块", "防水", "土", "混凝土凝土", "水泥"}
	for _, q := range queries {
		if NeedsFallback(q) {
			continue
		}
		for _, doc := range docs {
			want := strings.Contains(doc, q)
			if got := phraseMatch(doc, q); got != want {
				t.Fatalf("phraseMatch(%q, %q) = %v want %v (LIKE 语义)", doc, q, got, want)
			}
		}
	}
}
