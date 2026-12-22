// 摘自 lab/ch036/search-verify 验证工程 internal/bigram/bigram.go L16-104 节选引录；演进里程碑·非冻结 tag 教学片段。
// Token 是分词输出的最小单元。
type Token struct {
	Text     string // 词元（ASCII 整词已小写化；CJK 为二元 bigram 或退化单字）
	Adjacent bool   // 与前一个 token 是否无分隔符直连
}

func isASCIIAlnum(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
}

// Tokenize 按包注释规则切分 s。空串返回 nil。
func Tokenize(s string) []Token {
	var toks []Token
	var word []rune // ASCII 字母数字缓冲
	var run []rune  // 非 ASCII 段缓冲
	contiguous := false

	flushWord := func() {
		if len(word) > 0 {
			toks = append(toks, Token{Text: strings.ToLower(string(word)), Adjacent: contiguous})
			word = word[:0]
			contiguous = true
		}
	}
	flushRun := func() {
		if len(run) > 0 {
			for i := 0; i+1 < len(run); i++ {
				adj := true
				if i == 0 {
					adj = contiguous // 段首 bigram 继承与前一个 token 的直连关系
				}
				toks = append(toks, Token{Text: string(run[i : i+2]), Adjacent: adj})
			}
			if len(run) == 1 {
				toks = append(toks, Token{Text: string(run), Adjacent: contiguous})
			}
			run = run[:0]
			contiguous = true
		}
	}

	for _, r := range s {
		switch {
		case r < 128 && isASCIIAlnum(r):
			flushRun()
			word = append(word, r)
		case r >= 128:
			flushWord()
			run = append(run, r)
		default:
			flushWord()
			flushRun()
			contiguous = false
		}
	}
	flushWord()
	flushRun()
	return toks
}

// TsqueryText 把 token 序列渲染为 to_tsquery('simple', ?) 可解析的 tsquery 文本：
// 相邻 token 用 <-> 串联（保序还原子串语义），断点后的新组用 & 连接；
// 词元一律加单引号，避免与 tsquery 操作符字符冲突。空序列返回 ""。
func TsqueryText(toks []Token) string {
	if len(toks) == 0 {
		return ""
	}
	var groups [][]Token
	cur := []Token{toks[0]}
	for _, t := range toks[1:] {
		if t.Adjacent {
			cur = append(cur, t)
		} else {
			groups = append(groups, cur)
			cur = []Token{t}
		}
	}
	groups = append(groups, cur)

	parts := make([]string, 0, len(groups))
	for _, g := range groups {
		quoted := make([]string, len(g))
		for i, t := range g {
			quoted[i] = "'" + t.Text + "'"
		}
		parts = append(parts, strings.Join(quoted, " <-> "))
	}
	return strings.Join(parts, " & ")
}