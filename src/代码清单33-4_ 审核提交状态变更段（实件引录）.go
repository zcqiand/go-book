// 摘自 lab-management-system-go@v0.2.6-20261210 快照 internal/impl/service/report_flow_service.go L84-105 逐字引录。
func (s *ReportFlowService) actStageOne(stage, id, action, operator string,
	reason *string) ActResult {
	dto, err := s.Receipts.GetReceipt(s.TenantID, id)
	if err != nil {
		return ActResult{ID: id, Message: err.Error()}
	}
	current, _ := dto["flowStatus"].(string)
	if current != stage {
		return ActResult{ID: id, Message: "Stage mismatch: requires " + stage +
			" but is " + current}
	}
	target := targetOf(current, action)
	if target == "" {
		return ActResult{ID: id, Message: "Invalid transition from " + current +
			" with " + action}
	}
	if _, err := s.Receipts.TransitionTo(s.TenantID, id, FlowMove{
		From: current, To: target, Action: action, Operator: operator, Reason: reason}); err != nil {
		return ActResult{ID: id, Message: err.Error()}
	}
	return ActResult{ID: id, OK: true, FlowStatus: target}
}