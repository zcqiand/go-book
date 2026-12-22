// 摘自 lab/ch036/search-verify 验证工程 snippet/gorm_search.go L32-72 节选引录（演进里程碑·非冻结 tag 教学片段）；接样单域与样品域函数与合同域逐字同构，不再重复引录。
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