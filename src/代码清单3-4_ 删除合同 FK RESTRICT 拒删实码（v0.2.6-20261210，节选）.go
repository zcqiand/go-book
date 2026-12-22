// DeleteContract 删除（未知 → 404；接样 FK RESTRICT 由 DB 拒）。
func (s *ContractService) DeleteContract(tenantID, id string) error {
	if _, err := s.findContract(tenantID, id); err != nil {
		return err
	}
	return s.DB.Table(contractsTable).
		Where("tenant_id = ? AND id = ?", tenantID, id).Delete(nil).Error
}