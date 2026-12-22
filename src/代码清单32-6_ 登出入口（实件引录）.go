// 摘自 lab-management-system-go@v0.2.6-20261210 快照 internal/impl/api/auth_impl.go L72-79，逐字引录。
// M01.F05.I05 — 无状态 JWT，服务端无 session store，204 无体。
func (s *Server) AuthLogout(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.authenticated(w, r); !ok {
		return
	}
	s.Auth.Logout()
	w.WriteHeader(http.StatusNoContent)
}