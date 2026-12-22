// M01.F05.I05 — 无状态 JWT，服务端无 session store，204 无体。
func (s *Server) AuthLogout(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.authenticated(w, r); !ok {
		return
	}
	s.Auth.Logout()
	w.WriteHeader(http.StatusNoContent)
}