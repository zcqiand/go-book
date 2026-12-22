// 摘自 lab-management-system-go v0.2.6-20261210 快照两文件逐字行引录（server.go 双仓逐字相同）。
// idp_client.go L90：全仓（含测试）唯一的应用层超时
		http:            &http.Client{Timeout: 10 * time.Second},

// server.go L9：双仓逐字相同的服务器包装，无 ReadTimeout/WriteTimeout/IdleTimeout
	return &http.Server{Addr: addr, Handler: handler}