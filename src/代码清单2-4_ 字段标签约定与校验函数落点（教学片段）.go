// package model，与清单 2-3 同包，承接其 InspectionModel 定义。
package model

import (
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"
)

// codePattern code 格式规则：仅小写字母、数字与连字符。
// code 出现在 URL 路径与查询键里，放行空格与特殊字符会一路污染下游。
var codePattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// Validate 三组校验规则，全部通过返回 nil。
// struct 标签只是被动元数据，真正拦下脏数据的是这个函数；
// 调用点放在服务层 Create 入口，与清单 2-2 里的非空判断同位。
func (m *InspectionModel) Validate() error {
	// 第一组必填：code 与 name 是码表的业务身份（对应实测组 D1）。
	if m.Code == "" {
		return errors.New("code is required")
	}
	if m.Name == "" {
		return errors.New("name is required")
	}
	// 第二组长度上限：数据库 text 列不限长（实测组 D2 因此误收），
	// 业务上限只能由应用层给出。
	const nameMaxLen = 100
	if utf8.RuneCountInString(m.Name) > nameMaxLen {
		return fmt.Errorf("name exceeds %d characters", nameMaxLen)
	}
	// 第三组格式：空格与特殊字符在 D3 实测中被证明确实能入库。
	if !codePattern.MatchString(m.Code) {
		return errors.New("code must be lowercase letters, digits or hyphens")
	}
	return nil
}