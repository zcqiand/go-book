package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Grade 等级域模型骨架：读者可整体换成自选域（型号/规格/牌号），
// 字段集对照 2.3 节四域字段清单调整。
type Grade struct {
	Code string
	Name string
}

// codePattern 格式规则，与 2.4 节清单 2-4 同口径。
var codePattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// Validate 三组规则骨架，读者按自选域字段集补全。
func (g *Grade) Validate() error {
	if g.Code == "" {
		return errors.New("code is required")
	}
	if g.Name == "" {
		return errors.New("name is required")
	}
	const nameMaxLen = 100
	if utf8.RuneCountInString(g.Name) > nameMaxLen {
		return fmt.Errorf("name exceeds %d characters", nameMaxLen)
	}
	if !codePattern.MatchString(g.Code) {
		return errors.New("code must be lowercase letters, digits or hyphens")
	}
	return nil
}

// probeCase 一组用例：输入样本加期望判定，wantRejected 为 true 表示期望被拒。
type probeCase struct {
	label        string
	code         string
	name         string
	wantRejected bool
}

func main() {
	// 应用层可判的 4 组；D4 重复码与 D5 外键悬空由数据库约束兜底，
	// 走步骤 ④ 的 API 注入记录，不进这张表。
	cases := []probeCase{
		{label: "L-基线", code: "grade-ok", name: "合法项", wantRejected: false},
		{label: "D1-必填", code: "grade-d1", name: "", wantRejected: true},
		{label: "D2-超长", code: "grade-d2", name: strings.Repeat("长", 1000), wantRejected: true},
		{label: "D3-格式", code: "grade d3!!", name: "格式脏项", wantRejected: true},
	}
	passCount := 0
	for _, c := range cases {
		gotRejected := (&Grade{Code: c.code, Name: c.name}).Validate() != nil
		pass := gotRejected == c.wantRejected
		if pass {
			passCount++
		}
		fmt.Printf("%-8s 实际拒=%v 期望拒=%v %s\n", c.label, gotRejected, c.wantRejected, pass)
	}
	fmt.Printf("应用层判定通过 %d/%d\n", passCount, len(cases))
}