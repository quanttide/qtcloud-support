package main

import (
	"testing"
	"time"

	"github.com/quanttide/qtcloud-support-provider/internal/config"
)

// 身份调用端要注入 15 秒超时的 http.Client：toolkit 默认 5 秒会在容器冷启动时
// 被首次 TLS 握手吃满。
func TestNewIdentityClientTimeout(t *testing.T) {
	cfg := &config.Config{APIBaseURL: "https://api.quanttide.com"}
	client := newIdentityClient(cfg)
	if client.BaseURL != "https://api.quanttide.com/qtcloud-auth" {
		t.Fatalf("BaseURL = %q", client.BaseURL)
	}
	if client.HTTPClient == nil || client.HTTPClient.Timeout != 15*time.Second {
		t.Fatalf("HTTPClient 超时 = %v, want %v", client.HTTPClient, 15*time.Second)
	}
}

func TestShutdownTimeout(t *testing.T) {
	if shutdownTimeout != 10*time.Second {
		t.Fatalf("shutdownTimeout = %v, want 10s", shutdownTimeout)
	}
}

// oss 驱动缺凭证：装配阶段直接报错、拒绝启动。
func TestNewMainStoreRejectsOSSWithoutCredentials(t *testing.T) {
	t.Setenv("CONFIG_PATH", "")
	t.Setenv("QTCLOUD_SUPPORT_OSS_ENDPOINT", "")
	t.Setenv("QTCLOUD_SUPPORT_OSS_ACCESS_KEY_ID", "")
	t.Setenv("QTCLOUD_SUPPORT_OSS_ACCESS_KEY_SECRET", "")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_ID", "")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_SECRET", "")

	cfg := &config.Config{StoreDriver: "oss", StorePath: "qtcloud-support-provider", StoreKey: "support.json"}
	if _, err := newMainStore(cfg); err == nil {
		t.Fatal("oss 缺凭证必须拒绝启动")
	}
}
