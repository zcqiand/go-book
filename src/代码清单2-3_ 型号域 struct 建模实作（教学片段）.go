// package model，手写区领域模型包，落第 1 章模板的 internal/impl 层；
// 生成区与手写区的分界见 1.3 节，生成区禁手改的口径不破。
package model

import "time"

// InspectionModel 型号域模型，字段集对照案例仓表 inspection_models。
type InspectionModel struct {
	// Code 业务主键：码表的业务身份由调用方提供而非数据库自增，
	// 因此用 string 并作为唯一性锚点。
	Code string `json:"code"`
	// InspectionObjectCode 检测对象外键，可空：部分型号不挂对象，
	// 用 *string 把「未填」与「空串」区分开，未填时键不出现在 JSON 里。
	InspectionObjectCode *string `json:"inspectionObjectCode,omitempty"`
	// Name 展示名：入库列是 text 不限长，长度上限属业务规则，
	// 由 2.4 节的 Validate 承担，字段本身不设限。
	Name string `json:"name"`
	// Remark 备注可空，指针语义同 InspectionObjectCode。
	Remark *string `json:"remark,omitempty"`
	// SortOrder 排序号：零值即可作缺省，符合码表新项排前的习惯。
	SortOrder int32 `json:"sortOrder"`
	// CreatedAt/UpdatedAt 由服务层统一盖时间戳，模型只读不写。
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// NewInspectionModel 工厂函数：集中填默认值，
// 避免调用方零散构造时漏填可空字段。
func NewInspectionModel(code, name string, objectCode, remark *string, sortOrder *int32) *InspectionModel {
	order := int32(0)
	if sortOrder != nil {
		order = *sortOrder
	}
	now := time.Now().UTC()
	return &InspectionModel{
		Code:                 code,
		InspectionObjectCode: objectCode,
		Name:                 name,
		Remark:               remark,
		SortOrder:            order,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
}