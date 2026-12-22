// 摘自 lab-management-system-go@v0.2.6-20261210 快照 internal/impl/service/report_flow_service.go L52-105 逐字引录。
func (s *ReportFlowService) Act(stage, action string, ids []string,
	operator string, reason *string) ([]ActResult, error) {
	if operator == "" {
		return nil, familyerrors.ErrBadRequest("operator is required")
	}
	out := make([]ActResult, 0, len(ids))
	for _, id := range ids {
		if stage == "archived" {
			out = append(out, s.actArchivedOne(id, action, operator, reason))
		} else {
			out = append(out, s.actStageOne(stage, id, action, operator, reason))
		}
	}
	return out, nil
}

// targetOf 动作目标态（withdraw 仅 receiving 自转移）。
func targetOf(current, action string) string {
	switch action {
	case "submit":
		return SubmitNext[current]
	case "return":
		return ReturnPrev[current]
	case "withdraw":
		if current == "receiving" {
			return "receiving"
		}
		return ""
	}
	return ""
}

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