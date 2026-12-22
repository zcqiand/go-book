// findContract tenant+id 寻址（未知 → 404）。
func (s *ContractService) findContract(tenantID, id string) (map[string]any, error) {
	var rows []map[string]any
	if err := s.DB.Table(contractsTable).
		Where("tenant_id = ? AND id = ?", tenantID, id).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, familyerrors.ErrNotFound("Contract not found")
	}
	return rows[0], nil
}