package main

import (
	"fmt"
	"strings"
)

// KeywordTextSource 约束接口：能“自报两列文本”的类型才可传入；[T any] 不承诺方法，声明约束后编译器才允许调用 it.KeywordText()。
type KeywordTextSource interface {
	KeywordText() (string, string)
}

// KeywordFilter 两列子串匹配（TrimSpace 转小写，空关键字放行全量）；用类型参数而非 interface{} 切片，
// 是让编译期实例化保住元素类型，调用方拿回的仍是 []T，不需要逐项断言还原。
func KeywordFilter[T KeywordTextSource](items []T, keyword string) []T {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" {
		return items
	}
	var out []T
	for _, it := range items {
		a, b := it.KeywordText()
		if strings.Contains(strings.ToLower(a), kw) || strings.Contains(strings.ToLower(b), kw) {
			out = append(out, it)
		}
	}
	return out
}

// 两种业务条目：列名各不相同，同一个泛型函数各自实例化复用。
type Model struct{ Code, Name string }
type Contract struct{ ContractCode, ProjectName string }

func (m Model) KeywordText() (string, string)    { return m.Code, m.Name }
func (c Contract) KeywordText() (string, string) { return c.ContractCode, c.ProjectName }
func main() {
	models := []Model{{Code: "M-100", Name: "离心机"}, {Code: "M-200", Name: "高速天平"}}
	contracts := []Contract{{ContractCode: "CT-9", ProjectName: "实验室改造项目"}}
	for _, m := range KeywordFilter(models, " 离心 ") {
		fmt.Println("model 命中:", m.Code, m.Name)
	}
	for _, c := range KeywordFilter(contracts, "ct") {
		fmt.Println("contract 命中:", c.ContractCode, c.ProjectName)
	}
}