// SessionsLogin POST /api/v1/auth/login —— 密码登录（M01.F04.I01）。
func (s *Server) SessionsLogin(w http.ResponseWriter, r *http.Request) {
	var body genapi.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		familyerrors.Write(w, familyerrors.ErrBadRequest("malformed JSON body"))
		return
	}
	// 必填校验顺序镜像 rails login_params：username → password → clientId
	for _, kv := range []struct {
		key string
		val string
	}{
		{"username", body.Username},
		{"password", body.Password},
		{"clientId", body.ClientId},
	} {
		if kv.val == "" {
			familyerrors.Write(w, familyerrors.ErrBadRequest(kv.key+": is required"))
			return
		}
	}
	svc := service.LoginService{
		DB:       s.DB,
		Username: body.Username,
		Password: body.Password,
		ClientID: body.ClientId,
	}
	payload, err := svc.Call()
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	render.WriteJSON(w, http.StatusOK, payload)
}