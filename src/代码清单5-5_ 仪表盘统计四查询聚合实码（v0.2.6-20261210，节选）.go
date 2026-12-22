// DashboardStats 仪表盘（3 总数 + 3 桶 + pending/today + 合格率/产出/漏斗）。
func (s *SummaryService) DashboardStats(tenantID string) (map[string]any, error) {
	rows, err := s.summaryScope(tenantID, "ALL", "", "")
	if err != nil {
		return nil, err
	}
	var contractCount, sampleCount int64
	if err := s.DB.Table("contracts").Where("tenant_id = ?", tenantID).
		Count(&contractCount).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Table("samples").Where("tenant_id = ?", tenantID).
		Count(&sampleCount).Error; err != nil {
		return nil, err
	}
	bucket := func(stages ...string) int {
		n := 0
		for _, r := range rows {
			fs := strVal(r["flow_status"])
			for _, st := range stages {
				if fs == st {
					n++
					break
				}
			}
		}
		return n
	}
	countIf := func(pred func(map[string]any) bool) int {
		n := 0
		for _, r := range rows {
			if pred(r) {
				n++
			}
		}
		return n
	}
	hasReportCode := func(r map[string]any) bool { return r["report_code"] != nil }
	todayUtc := time.Now().UTC().Format("2006-01-02")
	todayLocal := time.Now().Format("2006-01-02")
	// created_at 是 timestamptz，gorm 读回 time.Time——镜像 rails `.to_s` 的
	// 字符串前缀判定（「今天」与戳同钟取 UTC，2026-10-21 SummaryApiTest 同坑）。
	// 1.B⑯② 时区窗翻案：created_at 存 UTC 配 UTC 今日，test_start_date 是用户录入
	// 的业务日历日配本机今日——修前两串都配 UTC，+0800 机器 00:00-08:00 窗内
	// test_start_date=本机今日的单必漏计（rails/laravel/aspnetcore 同族）。
	dateStr := func(v any) string {
		switch t := v.(type) {
		case string:
			return t
		case time.Time:
			return t.UTC().Format("2006-01-02T15:04:05+00:00")
		}
		return ""
	}
	todayTest := countIf(func(r map[string]any) bool {
		return strings.HasPrefix(dateStr(r["created_at"]), todayUtc) ||
			strings.HasPrefix(dateStr(r["test_start_date"]), todayLocal)
	})
	rates, err := s.qualifiedRateByMaterial(rows)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"contractCount": contractCount, "receiptCount": len(rows),
		"sampleCount": sampleCount,
		"reportCountByStatus": map[string]any{
			"draft":     bucket("receiving", "task_assignment", "data_entry"),
			"reviewing": bucket("review", "approval"),
			"issued":    bucket("issuance", "archived"),
		},
		"pendingTaskCount":        bucket("task_assignment", "data_entry", "review"),
		"todayTestCount":          todayTest,
		"qualifiedRateByMaterial": rates,
		"reportOutputByStatus": map[string]any{
			"generated": countIf(hasReportCode),
			"pending":   bucket("review", "approval"),
			"issued":    bucket("issuance", "archived"),
		},
		"funnelByStage": map[string]any{
			"pending_collect": bucket("receiving"),
			"received":        bucket("task_assignment"),
			// testing/reporting 按 data_entry 是否已有 report_code 拆分（6 段漏斗）
			"testing":   countIf(func(r map[string]any) bool { return strVal(r["flow_status"]) == "data_entry" && !hasReportCode(r) }),
			"reporting": countIf(func(r map[string]any) bool { return strVal(r["flow_status"]) == "data_entry" && hasReportCode(r) }),
			"reviewing": bucket("review", "approval"),
			"issued":    bucket("issuance", "archived"),
		},
	}, nil
}