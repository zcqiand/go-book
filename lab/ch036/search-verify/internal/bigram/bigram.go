// Package bigram 实现 ch036 B2 实测的应用侧 bigram 中文分词器与 tsquery 构造。
//
// 分词规则（与 lab 仓 db/bigram_schema.sql 的 plpgsql bigram_tokens() 是同一算法，
// 全表逐行对拍见 cmd/verify）：
//   - ASCII [0-9A-Za-z] 连续串 → 整词一个 token（小写化）
//   - 非 ASCII（CJK 等）连续段 → 重叠二元 bigram；段长为 1 时退化为单字 token
//   - 其余 ASCII 字符（空格/标点/符号）→ 分隔符，切断 token 间相邻关系
//
// token 的 Adjacent 表示与前一个 token 之间无分隔符直连；tsquery 侧相邻链用
// <-> 短语算子串联，从而把「二元索引」还原为与子串包含（LIKE '%kw%'）等价的
// 语义（中文场景），断点后的新组用 & 连接。
package bigram

import "strings"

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

// NeedsFallback 报告关键词是否必须回退 LOWER(col) LIKE：
// 查询含长度为 1 的非 ASCII 段时（如「土」「混-土」），bigram 索引无法表达
// 「更长中文段中间的单字」子串语义（段长 ≥2 的段只落二元词元、不落单字词元），
// 硬走 tsquery 会漏命中，必须回退。空串/纯分隔符同样回退（分词结果为空）。
func NeedsFallback(s string) bool {
	runLen := 0
	fallback := false
	check := func() {
		if runLen == 1 {
			fallback = true
		}
		runLen = 0
	}
	for _, r := range s {
		if r >= 128 {
			runLen++
		} else {
			check()
		}
	}
	check()
	return fallback || len(Tokenize(s)) == 0
}
