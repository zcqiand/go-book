func (s *TestRecordService) ListTestRecords(tenantID, sampleID string) ([]map[string]any, error) {
	q := s.DB.Table(testRecordsTable).Where("tenant_id = ?", tenantID)
	if sampleID != "" {
		q = q.Where("sample_id = ?", sampleID)
	}
	var rows []map[string]any
	if err := q.Order("updated_at desc, id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, dtoTestRecord(r))
	}
	return out, nil
}