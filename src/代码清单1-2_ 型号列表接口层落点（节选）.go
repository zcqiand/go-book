// catalogSvc 域服务（每请求构造，DB 注入）。
func (s *Server) catalogSvc() *service.CatalogService { return service.NewCatalogService(s.DB) }

// catalogList list 薄壳：守卫 → service → 信封 camel 直出。
func (s *Server) catalogList(w http.ResponseWriter, r *http.Request, kind string,
	page, pageSize *int32, objectCode, keyword *string) {
	_, ok := s.authenticated(w, r)
	if !ok {
		return
	}
	items, err := s.catalogSvc().List(kind,
		derefStr(objectCode), derefStr(keyword))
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
		"items": items, "page": p, "pageSize": ps, "total": len(items),
	})
}

func derefStr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}