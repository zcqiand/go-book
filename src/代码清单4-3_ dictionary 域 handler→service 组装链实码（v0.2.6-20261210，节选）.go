// dictSvc 域服务（每请求构造，DB 注入）。
func (s *Server) dictSvc() *service.InspectionDictionaryService {
	return service.NewInspectionDictionaryService(s.DB)
}

// dictList 实体 list 薄壳：守卫 → service → wrapDict 信封。
func (s *Server) dictList(w http.ResponseWriter, r *http.Request,
	list func() ([]map[string]any, error), page, pageSize *int32) {
	if _, ok := s.authenticated(w, r); !ok {
		return
	}
	items, err := list()
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	p := 1
	if page != nil {
		p = int(*page)
	}
	ps := len(items)
	if pageSize != nil {
		ps = int(*pageSize)
	}
	render.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": p, "pageSize": ps, "total": len(items)})
}