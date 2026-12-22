package main

import (
	"errors"
	"fmt"
	"strings"
)

// Lister 只描述消费方真正需要的一种能力：按关键字取一批字符串行。
// 接口在消费方按需定义，实现方无须 import 接口所在包、无须任何实现声明，方法名与签名对得上即自动满足。
type Lister interface {
	List(keyword string) ([]string, error)
}

// 编译期断言是本清单的隐式实现凭证：签名不匹配即报编译错，且两个实现与接口之间零 import 依赖。
var _ Lister = drugStore{}
var _ Lister = vocabStore{}

// 哨兵错误用包级变量构造，调用方可用 errors.Is 精确判断，比字符串比较可靠。
var errEmptyKeyword = errors.New("keyword required")

// drugStore 模拟药品目录检索：切片逐项过滤，数据规模小时足够且零依赖。
type drugStore struct {
	names []string
}

func (s drugStore) List(keyword string) ([]string, error) {
	if keyword == "" {
		return nil, errEmptyKeyword
	}
	var hits []string
	for _, n := range s.names {
		// 包含匹配而非全等，符合目录检索「片段也能命中」的常见语义
		if strings.Contains(n, keyword) {
			hits = append(hits, n)
		}
	}
	return hits, nil
}

// vocabStore 模拟词库检索：map 键直达，单次查询 O(1)，数据量大时更划算。
type vocabStore struct {
	terms map[string]string
}

func (s vocabStore) List(keyword string) ([]string, error) {
	// 空关键字经 map 未命中自然落到空结果，无须像切片版那样单独设守卫
	if def, ok := s.terms[keyword]; ok {
		return []string{keyword + " => " + def}, nil
	}
	return nil, nil
}

func main() {
	// 接口类型变量承接实现，调用方只面向 Lister 编程，不感知具体类型；
	// 同一变量换成另一领域的实现，调用代码一行不改，这就是面向接口组装的最小闭环
	var l Lister
	l = drugStore{names: []string{"aspirin", "amoxicillin", "ibuprofen"}}
	drugs, err := l.List("am")
	fmt.Println("drugs:", drugs, err)
	l = vocabStore{terms: map[string]string{"gc": "garbage collector"}}
	rows, err := l.List("gc")
	fmt.Println("rows:", rows, err)
}