package api

import (
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-support-provider/internal/blueprint"
	"github.com/quanttide/qtcloud-support-provider/internal/faqs"
	"github.com/quanttide/qtcloud-support-provider/internal/store"
	"github.com/quanttide/qtcloud-support-provider/internal/tickets"
	"github.com/quanttide/qtcloud-support-provider/internal/version"
)

// Router 路由表（Go 1.22+ 方法 + 路径模式）。路径不带 /api/v1 一类前缀，
// 直接以资源开头：
//
//	服务骨架　GET /healthz、/version、/me
//	板块一　　/tickets*（工单与工作日志，接口参考第 4 节）
//	板块二　　/faqs*（FAQ 条目，第 5 节）
//	板块三　　/blueprint*（服务蓝图，第 6 节）
//
// 各资源包自带路由注册（(*Service).Routes），本函数只做装配；
// 身份判定一律交 identity 客户端，失败走 identity.WriteHTTPError。
func Router(auth *identity.Client, st store.Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /version", handleVersion)
	mux.Handle("GET /me", NewMeHandler(auth))

	tickets.New(st, auth).Routes(mux)
	faqs.New(st, auth).Routes(mux)
	blueprint.New(st, auth).Routes(mux)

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
