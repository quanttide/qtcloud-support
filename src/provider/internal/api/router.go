package api

import (
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-support-provider/internal/version"
)

// Router 路由表（Go 1.22+ 方法 + 路径模式）。路径不带 /api/v1 一类前缀，
// 直接以资源开头。本版只有服务骨架与身份回查（/healthz、/version、/me），
// 不提供业务数据面对象与接口。
func Router(auth *identity.Client) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /version", handleVersion)
	mux.Handle("GET /me", NewMeHandler(auth))

	return mux
}

// GET /healthz — 存活检查（公开、不校验身份），200 + 纯文本 ok\n。
func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

// GET /version — 版本号，与 internal/version 一致。
func handleVersion(w http.ResponseWriter, _ *http.Request) {
	WriteJSON(w, map[string]string{"version": version.Version}, http.StatusOK)
}
