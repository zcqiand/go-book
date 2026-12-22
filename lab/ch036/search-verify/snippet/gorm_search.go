// Package snippet —— ch036 三域搜索接入片段（写作期引入，教学走读用）。
//
// 郑重标注：本文件【非】lab-management-system-go 冻结 tag v0.2.6-20261210 的存量代码，
// 【非】本验证工程的既有实现，仅为本章写作期引入的接入示例；正文引用时必须
// 写明「写作期引入」，禁止当作仓内既有代码或冻结 tag 内容描述。
//
// 接入形态（以冻结 tag 现状查询为锚）：
//   ContractsListContracts  GET /api/contracts  → internal/impl/service/business_plane_service.go:86（LOWER(col) LIKE 双列 OR）
//   ReceiptsListReceipts    GET /api/receipts   → receipts_service.go:133（同构）
//   SamplesListSamples      GET /api/samples    → sample_plate_service.go:97（同构）
//
// DB 侧一次性前置（每域一条生成列 + 一条 GIN，非本片段职责，实测见 db/bigram_schema.sql + cmd/verify）：
//   ALTER TABLE contracts ADD COLUMN project_name_tsv tsvector
//     GENERATED ALWAYS AS (bigram_tsvector(project_name)) STORED;
//   CREATE INDEX idx_contracts_project_name_bigram ON contracts USING GIN (project_name_tsv);
// （sample_receipts.remark_tsv / samples.sample_name_tsv 同构。）
//
// 应用侧写路径替代形态（实测未采用，取舍见 b2-bigram-receipt.md）：不用生成列时，
// 可在 GORM 模型上加 `NameTsv string \`gorm:"-"\`` 之外的真实 tsvector 列字段，
// 并用 BeforeCreate/BeforeUpdate 钩子调 bigram_tsvector 等价的应用侧函数写该列——
// 写路径侵入大（每个写模型都要挂钩子），生成列形态写路径零侵入，故实测取生成列。
package snippet

import (
	"strings"

	"search-verify/internal/bigram"

	"gorm.io/gorm"
)

// SearchPlan 是一次关键词搜索的编译结果：bigram tsquery 直查，或 LIKE 回退。
type SearchPlan struct {
	Tsquery string // 传给 to_tsquery('simple', ?) 的 tsquery 文本；UseLike 时为空
	UseLike bool   // true = 回退 LOWER(col) LIKE（单字中文段/空分词）
	Keyword string // 原始关键词
}

// PlanSearch 把用户关键词编译为 SearchPlan：应用侧 bigram 分词 → tsquery 构造，
// 分词为空或含长度为 1 的中文段（bigram 无法表达长段中间单字）→ LIKE 回退。
func PlanSearch(keyword string) SearchPlan {
	if bigram.NeedsFallback(keyword) {
		return SearchPlan{Keyword: keyword, UseLike: true}
	}
	q := bigram.TsqueryText(bigram.Tokenize(keyword))
	if q == "" {
		return SearchPlan{Keyword: keyword, UseLike: true}
	}
	return SearchPlan{Keyword: keyword, Tsquery: q}
}

// SearchContracts 合同域搜索（`GET /api/contracts?keyword=` 的服务层形态，写作期引入）。
func SearchContracts(db *gorm.DB, keyword string, limit int) ([]map[string]any, error) {
	plan := PlanSearch(keyword)
	if plan.UseLike {
		pat := "%" + strings.ToLower(keyword) + "%"
		var rows []map[string]any
		err := db.Raw(
			`SELECT id, contract_code, project_name, client_unit
			   FROM contracts
			  WHERE LOWER(contract_code) LIKE ? OR LOWER(project_name) LIKE ?
			  ORDER BY id LIMIT ?`, pat, pat, limit).Scan(&rows).Error
		return rows, err
	}
	var rows []map[string]any
	err := db.Raw(
		`SELECT id, contract_code, project_name, client_unit
		   FROM contracts
		  WHERE project_name_tsv @@ to_tsquery('simple', ?)
		  ORDER BY id LIMIT ?`, plan.Tsquery, limit).Scan(&rows).Error
	return rows, err
}

// SearchReceipts 委托单域搜索（`GET /api/receipts?keyword=` 的服务层形态，写作期引入）。
func SearchReceipts(db *gorm.DB, keyword string, limit int) ([]map[string]any, error) {
	plan := PlanSearch(keyword)
	if plan.UseLike {
		pat := "%" + strings.ToLower(keyword) + "%"
		var rows []map[string]any
		err := db.Raw(
			`SELECT id, commission_code, project_name, remark
			   FROM sample_receipts
			  WHERE LOWER(commission_code) LIKE ? OR LOWER(remark) LIKE ?
			  ORDER BY id LIMIT ?`, pat, pat, limit).Scan(&rows).Error
		return rows, err
	}
	var rows []map[string]any
	err := db.Raw(
		`SELECT id, commission_code, project_name, remark
		   FROM sample_receipts
		  WHERE remark_tsv @@ to_tsquery('simple', ?)
		  ORDER BY id LIMIT ?`, plan.Tsquery, limit).Scan(&rows).Error
	return rows, err
}

// SearchSamples 样品域搜索（`GET /api/samples?keyword=` 的服务层形态，写作期引入）。
func SearchSamples(db *gorm.DB, keyword string, limit int) ([]map[string]any, error) {
	plan := PlanSearch(keyword)
	if plan.UseLike {
		pat := "%" + strings.ToLower(keyword) + "%"
		var rows []map[string]any
		err := db.Raw(
			`SELECT id, sample_code, sample_name, specification
			   FROM samples
			  WHERE LOWER(sample_code) LIKE ? OR LOWER(sample_name) LIKE ?
			  ORDER BY id LIMIT ?`, pat, pat, limit).Scan(&rows).Error
		return rows, err
	}
	var rows []map[string]any
	err := db.Raw(
		`SELECT id, sample_code, sample_name, specification
		   FROM samples
		  WHERE sample_name_tsv @@ to_tsquery('simple', ?)
		  ORDER BY id LIMIT ?`, plan.Tsquery, limit).Scan(&rows).Error
	return rows, err
}

var _ = gorm.ErrRecordNotFound // 保持 gorm 导入（片段置于服务层语境）
