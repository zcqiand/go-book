func (s *Server) cSvc() *service.ContractService { return service.NewContractService(s.DB) }

// cTenant Bearer claim 的 tenant_id。
func (s *Server) cTenant(w http.ResponseWriter, r *http.Request) (string, bool) {
	claims, ok := s.authenticated(w, r)
	if !ok {
		return "", false
	}
	return claims["tenant_id"].(string), true
}

func (s *Server) ContractsListContracts(w http.ResponseWriter, r *http.Request, p genapi.ContractsListContractsParams) {
	tenantID, ok := s.cTenant(w, r)
	if !ok {
		return
	}
	status := enumStr(p.Status)
	if status != "" && !service.ValidContractStatus(status) {
		familyerrors.Write(w, familyerrors.ErrBadRequest("unexpected status '"+status+"'"))
		return
	}
	items, err := s.cSvc().ListContracts(tenantID, derefStr(p.Keyword), status)
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	page, pageSize := 1, 20
	if p.Page != nil {
		page = int(*p.Page)
	}
	if p.PageSize != nil {
		pageSize = int(*p.PageSize)
	}
	render.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": page, "pageSize": pageSize, "total": len(items)})
}

func (s *Server) ContractsGetContract(w http.ResponseWriter, r *http.Request, id string) {
	tenantID, ok := s.cTenant(w, r)
	if !ok {
		return
	}
	dto, err := s.cSvc().GetContract(tenantID, id)
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	render.WriteJSON(w, http.StatusOK, dto)
}

func (s *Server) ContractsCreateContract(w http.ResponseWriter, r *http.Request) {
	var body genapi.CreateContractRequest
	decodeBodyInto(r, &body)
	tenantID, ok := s.cTenant(w, r)
	if !ok {
		return
	}
	in := service.CreateContractInput{
		TenantID: tenantID, ContractCode: body.ContractCode,
		ClientUnit: body.ClientUnit, ProjectName: body.ProjectName,
		ProjectLocation: body.ProjectLocation, ConstructionUnit: body.ConstructionUnit,
		InspectionSpecialtyCode: body.InspectionSpecialtyCode,
		BuildingUnit:            body.BuildingUnit, SupervisorUnit: body.SupervisorUnit,
		InspectionPerson: body.InspectionPerson, InspectionPhone: body.InspectionPhone,
		WitnessUnit: body.WitnessUnit, Witness: body.Witness,
		WitnessPhone: body.WitnessPhone, ContactPerson: body.ContactPerson,
		ContactPhone: body.ContactPhone, EntrustedDate: body.EntrustedDate,
	}
	if body.Status != nil {
		in.Status = string(*body.Status)
	}
	dto, err := s.cSvc().CreateContract(in)
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	render.WriteJSON(w, http.StatusOK, dto)
}

func (s *Server) ContractsUpdateContract(w http.ResponseWriter, r *http.Request, id string) {
	var body genapi.UpdateContractRequest
	decodeBodyInto(r, &body)
	tenantID, ok := s.cTenant(w, r)
	if !ok {
		return
	}
	var status string
	if body.Status != nil {
		status = string(*body.Status)
	}
	dto, err := s.cSvc().UpdateContract(tenantID, id,
		derefStr(body.ClientUnit), derefStr(body.ProjectName), body.ProjectLocation,
		derefStr(body.ConstructionUnit), body.InspectionSpecialtyCode,
		body.BuildingUnit, body.SupervisorUnit, body.InspectionPerson, body.InspectionPhone,
		derefStr(body.WitnessUnit), derefStr(body.Witness), body.WitnessPhone,
		body.ContactPerson, body.ContactPhone, body.EntrustedDate, status)
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	render.WriteJSON(w, http.StatusOK, dto)
}

func (s *Server) ContractsDeleteContract(w http.ResponseWriter, r *http.Request, id string) {
	tenantID, ok := s.cTenant(w, r)
	if !ok {
		return
	}
	if err := s.cSvc().DeleteContract(tenantID, id); err != nil {
		familyerrors.Write(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}