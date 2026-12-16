// Package observeadmin — ch024 写作期教学片段：pprof 画像入口两形态。
// 纯标准库（net/http/pprof），零三方依赖。
//
// 形态 A（本演示主形态）：独立管理端口，显式绑回环 127.0.0.1。
// 画像流量与业务流量彻底分流，监听地址写死 loopback，不碰 0.0.0.0。
//
// 形态 B（对比形态）：主 mux 挂 /debug/pprof。部署面少一个端口，但画像面
// 与业务面同生死——挂上就必须给安全边界，三选一：
//  1. 监听地址非 0.0.0.0（绑内网/回环）；
//  2. 前置鉴权中间件（内网网段白名单、Header 校验）；
//  3. 生产构建直接不注册（环境开关或 build tag）。
// 演示仓不内置鉴权实现，跑真流量走形态 A；形态 B 以函数形态提供并在此
// 注明边界口径，勿原样上生产。
package observeadmin

import (
	"net/http"
	"net/http/pprof"
)

// MountOnServeMux 形态 B：把 pprof 挂到给定 mux 的 /debug/pprof 下。
// 安全边界见包注释；调用方负责监听地址与访问控制。
func MountOnServeMux(mux *http.ServeMux) {
	mux.HandleFunc("/debug/pprof", pprof.Index)
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
}

// AdminMux 形态 A：独立管理 mux（不与业务路由共享命名空间）。
func AdminMux() *http.ServeMux {
	mux := http.NewServeMux()
	MountOnServeMux(mux)
	return mux
}

// NewAdminServer 形态 A：独立画像服务。addr 形如 127.0.0.1:5213——
// 监听地址由调用方传入，本演示固定回环，禁 0.0.0.0。
func NewAdminServer(addr string) *http.Server {
	return &http.Server{Addr: addr, Handler: AdminMux()}
}
