// CreateContract 新建（必填 6 键；status 非法 400；id C-<uuid>）。
func (s *ContractService) CreateContract(in CreateContractInput) (map[string]any, error) {
	if in.ContractCode == "" || in.ClientUnit == "" || in.ProjectName == "" ||
		in.ConstructionUnit == "" || in.WitnessUnit == "" || in.Witness == "" {
		return nil, familyerrors.ErrBadRequest(
			"contractCode/clientUnit/projectName/constructionUnit/witnessUnit/witness are required")
	}
	status := in.Status
	if status == "" {
		status = "active"
	}
	if !ValidContractStatus(status) {
		return nil, familyerrors.ErrBadRequest("unexpected status '" + status + "'")
	}