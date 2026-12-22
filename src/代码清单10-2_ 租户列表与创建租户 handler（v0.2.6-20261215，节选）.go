// AdminTenantsListTenants GET /admin/tenants —— 分页信封（M00.F01.I01）。
func (s *Server) AdminTenantsListTenants(w http.ResponseWriter, r *http.Request, params genapi.AdminTenantsListTenantsParams) {
	if !s.authOrStop(w, r) {
		return
	}
	page, pageSize, ok := pageParams(w, params.Page, params.PageSize)
	if !ok {
		return
	}
	payload, err := (&service.AdminTenantsService{DB: s.DB}).List(page, pageSize)
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	render.WriteJSON(w, http.StatusOK, payload)
}

// AdminTenantsCreateTenant POST /admin/tenants —— tenantKey/name 必填（M00.F01.I02）。
func (s *Server) AdminTenantsCreateTenant(w http.ResponseWriter, r *http.Request) {
	if !s.authOrStop(w, r) {
		return
	}
	var body genapi.CreateTenantRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		familyerrors.Write(w, familyerrors.ErrBadRequest("malformed JSON body"))
		return
	}
	payload, err := (&service.AdminTenantsService{DB: s.DB}).Create(body.TenantKey, body.Name)
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	render.WriteJSON(w, http.StatusOK, payload)
}