package service

// parameter_plane_service.go — 参数面三服务（REQ-2026-004 Task 8）：
// CalculationMethod（M06.F05）/ ParamInterface（M06.F08）/ TechnicalRequirement
// （M06.F06）—— rails 同名 service 1:1 镜像（2026-12-09 --all 真红修复批，
// 五波 shared 摘列消费侧回放）。
//
// - 计算方法：V018 三键 PK（object × parameter × testingStandard），平台级；
//   create 必填 testingStandardCode（库列 NN 且 PK 成员，R6-2 禁兜底）、撞三键
//   400 禁 merge；契约路径只 2 段——get/update 取族首行 testing_standard_code ASC、
//   delete 删整族（族空才 404）；reportNameCode/specimenCount 已随 0011/0012 摘除
// - 参数界面：create 必填仅 code；version 服务端管理常量 1；config jsonb DTO 端
//   null→{}；componentPath/sortOrder/isOfficial 已随 0002/0004 摘列；
//   link/unlink 幂等 204、list-links 短信封（handler）；link 契约 4 键
//   （parameter/paramInterface 必填 + reportName/inspectionStandard 可空，config
//   已随 0007 域重组出 link 契约）
// - 技术要求：业务三键，平台级编目无租户列（2026-11-09 人裁 tech_req 归全局，
//   nextjs R6-3 同语义——认证但不过滤）；V020 8 列 + 0016 conditions 第 4 键 =
//   9 列复合 PK（三键 × 六变体，变体列 NOT NULL DEFAULT ''，'' 哨兵=不限维度），
//   三键 API=精确命中变体族 '' 行；create 同 PK merge；缺省 numeric/≥/manual/
//   draft；list 裸数组 4 过滤；update nil-skip（PK 列不可经 update 改）

import (
	"encoding/json"
	"strings"

	"gorm.io/gorm"

	familyerrors "lab-management-system-go/internal/impl/errors"
)

// ---- M06.F05 CalculationMethod ----

// CalculationMethodService 计算方法面。
type CalculationMethodService struct {
	DB *gorm.DB
}

// NewCalculationMethodService 构造。
func NewCalculationMethodService(db *gorm.DB) *CalculationMethodService {
	return &CalculationMethodService{DB: db}
}

const calcMethodsTable = "inspection_calculation_methods"

func dtoCalcMethod(row map[string]any) map[string]any {
	return map[string]any{
		"inspectionObjectCode":    row["inspection_object_code"],
		"inspectionParameterCode": row["inspection_parameter_code"],
		"testingStandardCode":     row["testing_standard_code"],
		"algorithmType":           row["algorithm_type"],
		"formula":                 row["formula"],
		"conditions":              row["conditions"],
		"roundingRule":            row["rounding_rule"],
		"remark":                  row["remark"],
		"sortOrder":               row["sort_order"],
		"createdAt":               row["created_at"],
		"updatedAt":               row["updated_at"],
	}
}

// firstCalcRow 契约 2 段路径：族内按 testing_standard_code ASC 取首行（未知 → 404）。
func (s *CalculationMethodService) firstCalcRow(objectCode, parameterCode string) (map[string]any, error) {
	var rows []map[string]any
	err := s.DB.Table(calcMethodsTable).
		Where("inspection_object_code = ? AND inspection_parameter_code = ?", objectCode, parameterCode).
		Order("testing_standard_code asc").Limit(1).Find(&rows)
	if err.Error != nil {
		return nil, err.Error
	}
	if len(rows) == 0 {
		return nil, familyerrors.ErrNotFound("CalculationMethod not found")
	}
	return rows[0], nil
}

// ListCalcMethods 三过滤全量（裸数组，排序 testing_standard_code, sort_order,
// object, parameter——V018）。
func (s *CalculationMethodService) ListCalcMethods(objectCode, parameterCode, standardCode string) ([]map[string]any, error) {
	q := s.DB.Table(calcMethodsTable)
	if strings.TrimSpace(objectCode) != "" {
		q = q.Where("inspection_object_code = ?", objectCode)
	}
	if strings.TrimSpace(parameterCode) != "" {
		q = q.Where("inspection_parameter_code = ?", parameterCode)
	}
	if strings.TrimSpace(standardCode) != "" {
		q = q.Where("testing_standard_code = ?", standardCode)
	}
	var rows []map[string]any
	if err := q.Order("testing_standard_code asc, sort_order asc, inspection_object_code asc, inspection_parameter_code asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, dtoCalcMethod(r))
	}
	return out, nil
}

// GetCalcMethod 详情（契约 2 段路径：族首行）。
func (s *CalculationMethodService) GetCalcMethod(objectCode, parameterCode string) (map[string]any, error) {
	row, err := s.firstCalcRow(objectCode, parameterCode)
	if err != nil {
		return nil, err
	}
	return dtoCalcMethod(row), nil
}

// CreateCalcMethodInput create 载荷。
type CreateCalcMethodInput struct {
	InspectionObjectCode, InspectionParameterCode string
	TestingStandardCode                           string
	AlgorithmType                                 string
	SortOrder                                     *int32
	Formula, Conditions, RoundingRule, Remark     *string
}

// CreateCalcMethod 新建（三键必填——testingStandardCode 缺 → 400 禁兜底；
// 撞三键 400 禁 merge——V018/R6-2，旧 merge 语义已退役）。
func (s *CalculationMethodService) CreateCalcMethod(in CreateCalcMethodInput) (map[string]any, error) {
	if in.InspectionObjectCode == "" || in.InspectionParameterCode == "" {
		return nil, familyerrors.ErrBadRequest(
			"inspectionObjectCode and inspectionParameterCode are required")
	}
	if strings.TrimSpace(in.TestingStandardCode) == "" {
		return nil, familyerrors.ErrBadRequest(
			"testingStandardCode 必填（库列非空且为主键成员）")
	}
	var exist []map[string]any
	if err := s.DB.Table(calcMethodsTable).
		Where("inspection_object_code = ? AND inspection_parameter_code = ? AND testing_standard_code = ?",
			in.InspectionObjectCode, in.InspectionParameterCode, in.TestingStandardCode).
		Find(&exist).Error; err != nil {
		return nil, err
	}
	if len(exist) > 0 {
		return nil, familyerrors.ErrBadRequest("计算方法已存在（object+parameter+standard）")
	}
	algorithmType := in.AlgorithmType
	if algorithmType == "" {
		algorithmType = "manual"
	}
	now := NowISO()
	row := map[string]any{
		"inspection_object_code":    in.InspectionObjectCode,
		"inspection_parameter_code": in.InspectionParameterCode,
		"testing_standard_code":     in.TestingStandardCode,
		"algorithm_type":            algorithmType,
		"formula":                   in.Formula,
		"conditions":                in.Conditions,
		"rounding_rule":             in.RoundingRule,
		"remark":                    in.Remark,
		"sort_order":                derefOr(in.SortOrder, 0),
		"created_at":                now, "updated_at": now,
	}
	if err := s.DB.Table(calcMethodsTable).Create(row).Error; err != nil {
		return nil, err
	}
	return dtoCalcMethod(row), nil
}

// UpdateCalcMethod PATCH（契约 2 段路径：族首行；PK 列不可经 update 改，
// reportNameCode/specimenCount 已退役；truthy 字符串 / strict 数值，updated_at 恒刷新）。
func (s *CalculationMethodService) UpdateCalcMethod(objectCode, parameterCode string,
	algorithmType string, sortOrder *int32, formula, conditions, roundingRule, remark *string) (map[string]any, error) {
	if _, err := s.firstCalcRow(objectCode, parameterCode); err != nil {
		return nil, err
	}
	updates := map[string]any{"updated_at": NowISO()}
	// truthy：非空才写（handler 已把空串折成 ""）
	for col, v := range map[string]string{
		"algorithm_type": algorithmType,
		"formula":        derefStrVal(formula),
		"conditions":     derefStrVal(conditions),
		"rounding_rule":  derefStrVal(roundingRule),
		"remark":         derefStrVal(remark),
	} {
		if v != "" {
			updates[col] = v
		}
	}
	if sortOrder != nil {
		updates["sort_order"] = *sortOrder
	}
	if err := s.DB.Table(calcMethodsTable).
		Where("inspection_object_code = ? AND inspection_parameter_code = ?",
			objectCode, parameterCode).
		Updates(updates).Error; err != nil {
		return nil, err
	}
	// 语义镜像 rails update：改后仍取族首行（testing_standard_code 不可改，
	// 首行不变）
	return s.GetCalcMethod(objectCode, parameterCode)
}

// DeleteCalcMethod 删除（契约 2 段路径：删整族，族空才 404——V018）。
func (s *CalculationMethodService) DeleteCalcMethod(objectCode, parameterCode string) error {
	var rows []map[string]any
	if err := s.DB.Table(calcMethodsTable).
		Where("inspection_object_code = ? AND inspection_parameter_code = ?", objectCode, parameterCode).
		Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return familyerrors.ErrNotFound("CalculationMethod not found")
	}
	return s.DB.Table(calcMethodsTable).
		Where("inspection_object_code = ? AND inspection_parameter_code = ?", objectCode, parameterCode).
		Delete(nil).Error
}

// ---- M06.F08 ParamInterface ----

// ParamInterfaceService 参数界面面。
type ParamInterfaceService struct {
	DB *gorm.DB
}

// NewParamInterfaceService 构造。
func NewParamInterfaceService(db *gorm.DB) *ParamInterfaceService {
	return &ParamInterfaceService{DB: db}
}

const paramInterfacesTable = "inspection_param_interfaces"

// dtoParamInterface DTO（componentPath/sortOrder/isOfficial 已随 0002/0004 摘列；
// version 服务端管理；config jsonb 回读 null → {}——deserialize 镜像）。
func dtoParamInterface(row map[string]any) map[string]any {
	return map[string]any{
		"code": row["code"], "name": row["name"],
		"description": row["description"], "version": row["version"],
		"config":    jsonbMap(row["config"]),
		"createdAt": row["created_at"], "updatedAt": row["updated_at"],
	}
}

// jsonbMap jsonb 列回读为对象（nil/空 → {}）。
func jsonbMap(v any) map[string]any {
	out := map[string]any{}
	switch raw := v.(type) {
	case []byte:
		_ = json.Unmarshal(raw, &out)
	case string:
		_ = json.Unmarshal([]byte(raw), &out)
	}
	return out
}

// findParamInterface 按 code 寻址（未知 → 404）。
func (s *ParamInterfaceService) findParamInterface(code string) (map[string]any, error) {
	var rows []map[string]any
	if err := s.DB.Table(paramInterfacesTable).Where("code = ?", code).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, familyerrors.ErrNotFound("ParamInterface not found")
	}
	return rows[0], nil
}

// ListParamInterfaces keyword 过滤（信封在 handler；排序 code asc——sort_order 列已摘）。
func (s *ParamInterfaceService) ListParamInterfaces(keyword string) ([]map[string]any, error) {
	var rows []map[string]any
	q := keywordLike(s.DB.Table(paramInterfacesTable), keyword).Order("code asc")
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, dtoParamInterface(r))
	}
	return out, nil
}

// GetParamInterface 详情。
func (s *ParamInterfaceService) GetParamInterface(code string) (map[string]any, error) {
	row, err := s.findParamInterface(code)
	if err != nil {
		return nil, err
	}
	return dtoParamInterface(row), nil
}

// CreateParamInterfaceInput create 载荷。
type CreateParamInterfaceInput struct {
	Code, Name, Description string
	Config                  map[string]any
}

// CreateParamInterface 新建（create 必填仅 code；version 服务端管理常量 1）。
func (s *ParamInterfaceService) CreateParamInterface(in CreateParamInterfaceInput) (map[string]any, error) {
	if in.Code == "" {
		return nil, familyerrors.ErrBadRequest("code is required")
	}
	config := "{}"
	if in.Config != nil {
		b, err := json.Marshal(in.Config)
		if err != nil {
			return nil, err
		}
		config = string(b)
	}
	now := NowISO()
	row := map[string]any{
		"code": in.Code, "version": 1,
		"config": config, "created_at": now, "updated_at": now,
	}
	if in.Name != "" {
		row["name"] = in.Name
	}
	if in.Description != "" {
		row["description"] = in.Description
	}
	if err := s.DB.Table(paramInterfacesTable).Create(row).Error; err != nil {
		return nil, err
	}
	return dtoParamInterface(row), nil
}

// UpdateParamInterface PATCH（truthy name/description；config 非 nil 才写；
// version 服务端管理不可改——sortOrder=0 不写语义随列摘除退役）。
func (s *ParamInterfaceService) UpdateParamInterface(code, name, description string,
	config map[string]any) (map[string]any, error) {
	if _, err := s.findParamInterface(code); err != nil {
		return nil, err
	}
	updates := map[string]any{"updated_at": NowISO()}
	if name != "" {
		updates["name"] = name
	}
	if description != "" {
		updates["description"] = description
	}
	if config != nil {
		b, err := json.Marshal(config)
		if err != nil {
			return nil, err
		}
		updates["config"] = string(b)
	}
	if err := s.DB.Table(paramInterfacesTable).Where("code = ?", code).
		Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetParamInterface(code)
}

// DeleteParamInterface 删除（未知 → 404）。
func (s *ParamInterfaceService) DeleteParamInterface(code string) error {
	if _, err := s.findParamInterface(code); err != nil {
		return err
	}
	return s.DB.Table(paramInterfacesTable).Where("code = ?", code).Delete(nil).Error
}

// ---- M06.F08 parameter ↔ param-interface junction ----

// LinkParamInterface upsert（缺键 400；link 契约 4 键——parameter/paramInterface
// 必填 + reportName/inspectionStandard 可空；config 已随 0007 域重组出 link 契约）。
func (s *ParamInterfaceService) LinkParamInterface(parameterCode, interfaceCode string,
	reportNameCode, inspectionStandardCode *string) error {
	if err := requireNonBlank(parameterCode, interfaceCode); err != nil {
		return err
	}
	return upsertJunctionTable(s.DB, "inspection_param_interface_links",
		map[string]any{"inspection_parameter_code": parameterCode,
			"param_interface_code": interfaceCode},
		map[string]any{"report_name_code": reportNameCode,
			"inspection_standard_code": inspectionStandardCode})
}

// UnlinkParamInterface 幂等删除。
func (s *ParamInterfaceService) UnlinkParamInterface(parameterCode, interfaceCode string) error {
	return s.DB.Table("inspection_param_interface_links").
		Where("inspection_parameter_code = ? AND param_interface_code = ?", parameterCode, interfaceCode).
		Delete(nil).Error
}

// ListParamInterfaceLinks 双 code 过滤（信封在 handler）。
func (s *ParamInterfaceService) ListParamInterfaceLinks(parameterCode, interfaceCode string) ([]map[string]any, error) {
	q := s.DB.Table("inspection_param_interface_links")
	if strings.TrimSpace(parameterCode) != "" {
		q = q.Where("inspection_parameter_code = ?", parameterCode)
	}
	if strings.TrimSpace(interfaceCode) != "" {
		q = q.Where("param_interface_code = ?", interfaceCode)
	}
	var rows []map[string]any
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"inspectionParameterCode": r["inspection_parameter_code"],
			"paramInterfaceCode":      r["param_interface_code"],
			"reportNameCode":          r["report_name_code"],
			"inspectionStandardCode":  r["inspection_standard_code"],
		})
	}
	return out, nil
}

// ---- M06.F06 TechnicalRequirement ----

// TechnicalRequirementService 技术要求面（平台级编目，无租户列——2026-11-09 人裁
// tech_req 归全局，nextjs 同语义）。
type TechnicalRequirementService struct {
	DB *gorm.DB
}

// NewTechnicalRequirementService 构造。
func NewTechnicalRequirementService(db *gorm.DB) *TechnicalRequirementService {
	return &TechnicalRequirementService{DB: db}
}

const techReqTable = "inspection_technical_requirements"

// techReqVariants 变体族列（V020 8 列 + 0016 conditions 第 4 键 = 9 列复合 PK）：
// NOT NULL DEFAULT ”，” 哨兵=不限维度；三键 API=精确命中变体族 ” 行（spring
// IdClass 便利构造子同裁定）；PK 列不可经 update 改（rails UPDATE_FIELDS 同裁定）。
const techReqVariantWhere = " AND brand = '' AND model = '' AND spec = '' AND grade = '' AND sieve = '' AND conditions = ''"

const techReqVariantOrder = ", brand asc, model asc, spec asc, grade asc, sieve asc"

func dtoTechReq(row map[string]any) map[string]any {
	return map[string]any{
		"inspectionObjectCode":    row["inspection_object_code"],
		"inspectionParameterCode": row["inspection_parameter_code"],
		"judgmentStandardCode":    row["judgment_standard_code"],
		"conditions":              row["conditions"],
		"valueType":               row["value_type"],
		"minValue":                row["min_value"],
		"maxValue":                row["max_value"],
		"targetValue":             row["target_value"],
		"expression":              row["expression"],
		"unit":                    row["unit"],
		"comparison":              row["comparison"],
		"judgmentMode":            row["judgment_mode"],
		"verificationStatus":      row["verification_status"],
		"clause":                  row["clause"],
		"sourcePage":              row["source_page"],
		"sourceHash":              row["source_hash"],
		"brand":                   row["brand"],
		"model":                   row["model"],
		"grade":                   row["grade"],
		"spec":                    row["spec"],
		"sieve":                   row["sieve"],
		"remark":                  row["remark"],
		"sortOrder":               row["sort_order"],
		"createdAt":               row["created_at"],
		"updatedAt":               row["updated_at"],
	}
}

// findTechReq 三键寻址（未知 → 404；三键=精确命中变体族 ” 行——六变体全 ”，V020/0016）。
func (s *TechnicalRequirementService) findTechReq(objectCode, parameterCode, standardCode string) (map[string]any, error) {
	var rows []map[string]any
	err := s.DB.Table(techReqTable).
		Where("inspection_object_code = ? AND inspection_parameter_code = ? AND judgment_standard_code = ?"+techReqVariantWhere,
			objectCode, parameterCode, standardCode).
		Find(&rows)
	if err.Error != nil {
		return nil, err.Error
	}
	if len(rows) == 0 {
		return nil, familyerrors.ErrNotFound("TechnicalRequirement not found")
	}
	return rows[0], nil
}

// ListTechReqs 4 过滤（裸数组，排序 sort_order, object, parameter, standard）。
func (s *TechnicalRequirementService) ListTechReqs(objectCode, parameterCode, standardCode, status string) ([]map[string]any, error) {
	q := s.DB.Table(techReqTable)
	if strings.TrimSpace(objectCode) != "" {
		q = q.Where("inspection_object_code = ?", objectCode)
	}
	if strings.TrimSpace(parameterCode) != "" {
		q = q.Where("inspection_parameter_code = ?", parameterCode)
	}
	if strings.TrimSpace(standardCode) != "" {
		q = q.Where("judgment_standard_code = ?", standardCode)
	}
	if strings.TrimSpace(status) != "" {
		q = q.Where("verification_status = ?", status)
	}
	var rows []map[string]any
	if err := q.Order("sort_order asc, inspection_object_code asc, inspection_parameter_code asc, judgment_standard_code asc" + techReqVariantOrder).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, dtoTechReq(r))
	}
	return out, nil
}

// GetTechReq 详情。
func (s *TechnicalRequirementService) GetTechReq(objectCode, parameterCode, standardCode string) (map[string]any, error) {
	row, err := s.findTechReq(objectCode, parameterCode, standardCode)
	if err != nil {
		return nil, err
	}
	return dtoTechReq(row), nil
}

// CreateTechReqInput create 载荷。
type CreateTechReqInput struct {
	InspectionObjectCode, InspectionParameterCode           string
	JudgmentStandardCode                                    string
	Conditions, TargetValue, Expression, Unit               *string
	ValueType, Comparison, JudgmentMode, VerificationStatus string
	MinValue, MaxValue, SourcePage                          *int32
	Clause, SourceHash, Brand, Model, Grade                 *string
	Spec, Sieve, Remark                                     *string
	SortOrder                                               *int32
}

// CreateTechReq 新建（三键必填；同 PK merge=精确命中变体族 ” 行（V020）；
// 缺省 numeric/≥/manual/draft；六变体（含 conditions）nil 归一 ”——写 NULL
// 即 23502 → 500；同 3 键不同 brand=不同行）。
func (s *TechnicalRequirementService) CreateTechReq(in CreateTechReqInput) (map[string]any, error) {
	if in.InspectionObjectCode == "" || in.InspectionParameterCode == "" || in.JudgmentStandardCode == "" {
		return nil, familyerrors.ErrBadRequest(
			"inspectionObjectCode/inspectionParameterCode/judgmentStandardCode are required")
	}
	valueType := enumDefault(in.ValueType, "numeric")
	comparison := enumDefault(in.Comparison, "≥")
	judgmentMode := enumDefault(in.JudgmentMode, "manual")
	verificationStatus := enumDefault(in.VerificationStatus, "draft")
	now := NowISO()
	row := map[string]any{
		"inspection_object_code":    in.InspectionObjectCode,
		"inspection_parameter_code": in.InspectionParameterCode,
		"judgment_standard_code":    in.JudgmentStandardCode,
		"conditions":                derefStrVal(in.Conditions), // 0016：PK 第 4 键，nil 归一 ''
		"value_type":                valueType,
		"min_value":                 in.MinValue,
		"max_value":                 in.MaxValue,
		"target_value":              in.TargetValue,
		"expression":                in.Expression,
		"unit":                      in.Unit,
		"comparison":                comparison,
		"judgment_mode":             judgmentMode,
		"verification_status":       verificationStatus,
		"clause":                    in.Clause,
		"source_page":               in.SourcePage,
		"source_hash":               in.SourceHash,
		"brand":                     derefStrVal(in.Brand), // V020：PK 变体列，nil 归一 ''
		"model":                     derefStrVal(in.Model),
		"grade":                     derefStrVal(in.Grade),
		"spec":                      derefStrVal(in.Spec),
		"sieve":                     derefStrVal(in.Sieve),
		"remark":                    in.Remark,
		"sort_order":                derefOr(in.SortOrder, 0),
		"created_at":                now, "updated_at": now,
	}
	if _, err := s.findTechReq(in.InspectionObjectCode,
		in.InspectionParameterCode, in.JudgmentStandardCode); err == nil {
		// 同 PK merge（三键=精确命中变体族 '' 行，V020）
		if err := s.DB.Table(techReqTable).
			Where("inspection_object_code = ? AND inspection_parameter_code = ? AND judgment_standard_code = ?"+techReqVariantWhere,
				in.InspectionObjectCode, in.InspectionParameterCode, in.JudgmentStandardCode).
			Updates(row).Error; err != nil {
			return nil, err
		}
	} else if err := s.DB.Table(techReqTable).Create(row).Error; err != nil {
		return nil, err
	}
	return dtoTechReq(row), nil
}

// UpdateTechReq PATCH（nil 字段跳过；PK 列（六变体含 conditions）不可经 update 改
// ——rails apply_update 同裁定；updated_at 恒刷新）。
func (s *TechnicalRequirementService) UpdateTechReq(objectCode, parameterCode, standardCode string,
	in UpdateTechReqInput) (map[string]any, error) {
	if _, err := s.findTechReq(objectCode, parameterCode, standardCode); err != nil {
		return nil, err
	}
	updates := map[string]any{"updated_at": NowISO()}
	for col, v := range map[string]*string{
		"target_value": in.TargetValue,
		"expression":   in.Expression, "unit": in.Unit,
		"clause": in.Clause, "source_hash": in.SourceHash,
		"remark": in.Remark,
	} {
		if v != nil {
			updates[col] = *v
		}
	}
	for col, v := range map[string]*string{
		"value_type": in.ValueType, "comparison": in.Comparison,
		"judgment_mode": in.JudgmentMode, "verification_status": in.VerificationStatus,
	} {
		if v != nil {
			updates[col] = *v
		}
	}
	if in.MinValue != nil {
		updates["min_value"] = *in.MinValue
	}
	if in.MaxValue != nil {
		updates["max_value"] = *in.MaxValue
	}
	if in.SourcePage != nil {
		updates["source_page"] = *in.SourcePage
	}
	if in.SortOrder != nil {
		updates["sort_order"] = *in.SortOrder
	}
	if err := s.DB.Table(techReqTable).
		Where("inspection_object_code = ? AND inspection_parameter_code = ? AND judgment_standard_code = ?"+techReqVariantWhere,
			objectCode, parameterCode, standardCode).
		Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetTechReq(objectCode, parameterCode, standardCode)
}

// UpdateTechReqInput update 载荷（全可空，nil 跳过；PK 列六变体已出列——不可经
// update 改）。
type UpdateTechReqInput struct {
	TargetValue, Expression, Unit                           *string
	ValueType, Comparison, JudgmentMode, VerificationStatus *string
	MinValue, MaxValue, SourcePage                          *int32
	Clause, SourceHash, Remark                              *string
	SortOrder                                               *int32
}

// DeleteTechReq 删除（未知 → 404；三键=精确命中变体族 ” 行，V020）。
func (s *TechnicalRequirementService) DeleteTechReq(objectCode, parameterCode, standardCode string) error {
	if _, err := s.findTechReq(objectCode, parameterCode, standardCode); err != nil {
		return err
	}
	return s.DB.Table(techReqTable).
		Where("inspection_object_code = ? AND inspection_parameter_code = ? AND judgment_standard_code = ?"+techReqVariantWhere,
			objectCode, parameterCode, standardCode).
		Delete(nil).Error
}

// ---- 小件 ----

// enumDefault 枚举缺省（空串 → default；值类型 string）。
func enumDefault(v string, def string) string {
	if v == "" {
		return def
	}
	return v
}

// derefStrVal 指针解引（nil → 空串，供 truthy 归一）。
func derefStrVal(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
