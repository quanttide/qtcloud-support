// qtcloud-support provider：量潮客户支持云的数据面服务。
//
// 定位：默认启动 HTTP 服务，当前只有服务骨架与身份回查三个端点：
// GET /healthz、GET /version、GET /me（Authorization 原样透传身份云 /userinfo）。
// 本版不写任何业务数据面对象与业务接口。
//
// 持久化只经 internal/store：file 给本地开发与测试，oss 给生产（桶
// qtcloud-support-provider，私有）。凭证缺失启动失败，不给空默认、不静默降级。
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-support-provider/internal/api"
	"github.com/quanttide/qtcloud-support-provider/internal/config"
	"github.com/quanttide/qtcloud-support-provider/internal/store"
	"github.com/quanttide/qtcloud-support-provider/internal/version"
)

// shutdownTimeout 优雅关闭上限，测试注入时长用，不真实等待。
var shutdownTimeout = 10 * time.Second

func main() {
	runServer()
}

func loadConfigAndLogger() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	setupLogger(cfg.LogLevel, cfg.LogFormat)
	return cfg, nil
}

func newMainStore(cfg *config.Config) (store.Store, error) {
	st, err := store.New(store.Config{Driver: cfg.StoreDriver, Path: cfg.StorePath, Key: cfg.StoreKey})
	if err != nil {
		return nil, err
	}
	return st, nil
}

func runServer() {
	cfg, err := loadConfigAndLogger()
	if err != nil {
		slog.Error("配置不合法，拒绝启动", "err", err)
		os.Exit(1)
	}

	st, err := newMainStore(cfg)
	if err != nil {
		slog.Error("初始化存储失败，拒绝启动", "err", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           api.Router(newIdentityClient(cfg), st),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		slog.Info("收到退出信号，开始优雅关闭")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("优雅关闭失败", "err", err)
		}
	}()

	slog.Info("qtcloud-support-provider 启动",
		"version", version.Version,
		"addr", cfg.Addr(),
		"store", cfg.StoreDriver,
		"store_key", cfg.StoreKey,
		"auth", cfg.AuthBase(),
	)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("服务退出", "err", err)
		os.Exit(1)
	}
}

// newIdentityClient 身份云调用端：toolkit 默认端超时 5 秒，容器冷启动时
// 首次 TLS 握手到身份云就可能吃掉它（冷启动后第一个 /me 给 502）。
// 放到 15 秒留余量；暖机后的请求仍在毫秒级。
func newIdentityClient(cfg *config.Config) *identity.Client {
	auth := identity.New(cfg.AuthBase())
	auth.HTTPClient = &http.Client{Timeout: 15 * time.Second}
	return auth
}

func setupLogger(levelName, format string) {
	var level slog.Level
	switch levelName {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: level}

	var h slog.Handler
	if format == "json" {
		h = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		h = slog.NewTextHandler(os.Stdout, opts)
	}
	slog.SetDefault(slog.New(h))
}
