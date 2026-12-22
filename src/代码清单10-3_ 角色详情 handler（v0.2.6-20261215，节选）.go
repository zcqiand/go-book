// TenantRolesGetSysRole GET .../roles/{roleId} —— 详情；跨租户 404（M00.F03.I03）。
func (s *Server) TenantRolesGetSysRole(w http.ResponseWriter, r *http.Request, tenantId string, roleId string) {
	if _, ok := s.guardTenant(w, r); !ok {
		return
	}
	if !checkUUID(w, tenantId, roleId) {
		return
	}
	payload, err := (&service.TenantRolesService{DB: s.DB}).Get(tenantId, roleId)
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	render.WriteJSON(w, http.StatusOK, payload)
}