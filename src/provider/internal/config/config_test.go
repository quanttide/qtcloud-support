package config

import (
	"os"
	"path/filepath"
	"testing"
)

// clearEnv 清掉本包认的环境变量，测试只看三段式本身。
func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"CONFIG_PATH",
		"QTCLOUD_SUPPORT_PORT",
		"QTCLOUD_SUPPORT_API_BASE_URL",
		"QTCLOUD_SUPPORT_STORE_DRIVER",
		"QTCLOUD_SUPPORT_STORE_PATH",
		"QTCLOUD_SUPPORT_STORE_KEY",
		"QTCLOUD_SUPPORT_LOG_LEVEL",
		"QTCLOUD_SUPPORT_LOG_FORMAT",
		"QTCLOUD_SUPPORT_OSS_ENDPOINT",
		"QTCLOUD_SUPPORT_OSS_ACCESS_KEY_ID",
		"QTCLOUD_SUPPORT_OSS_ACCESS_KEY_SECRET",
		"QTCLOUD_OSS_ENDPOINT",
		"QTCLOUD_OSS_ACCESS_KEY_ID",
		"QTCLOUD_OSS_ACCESS_KEY_SECRET",
	} {
		t.Setenv(key, "")
	}
}

func writeConfig(t *testing.T, raw string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// 第一段：没人认领的项走默认值。
func TestLoadDefaults(t *testing.T) {
	clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := Defaults(); *cfg != *want {
		t.Fatalf("默认配置 = %+v, want %+v", cfg, want)
	}
	if cfg.Port != "8080" || cfg.Addr() != ":8080" {
		t.Fatalf("端口默认值不对：port=%q addr=%q", cfg.Port, cfg.Addr())
	}
	if cfg.APIBaseURL != "https://api.quanttide.com" {
		t.Fatalf("API 基址默认值不对：%q", cfg.APIBaseURL)
	}
	if cfg.StoreDriver != "file" || cfg.StorePath != "data" || cfg.StoreKey != "support.json" {
		t.Fatalf("存储默认值不对：%+v", cfg)
	}
}

// 三段顺序：默认值 → CONFIG_PATH JSON → 环境变量逐项覆盖。
func TestLoadThreeStageOrder(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFIG_PATH", writeConfig(t, `{"port":"9090","store_path":"/data/from-json","log_level":"debug"}`))
	t.Setenv("QTCLOUD_SUPPORT_PORT", "7070")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != "7070" || cfg.Addr() != ":7070" {
		t.Fatalf("环境变量没盖过 JSON：port=%q addr=%q", cfg.Port, cfg.Addr())
	}
	if cfg.StorePath != "/data/from-json" {
		t.Fatalf("JSON 段没生效：store_path = %q", cfg.StorePath)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("JSON 段没生效：log_level = %q", cfg.LogLevel)
	}
	if cfg.StoreDriver != "file" || cfg.StoreKey != "support.json" {
		t.Fatalf("默认值段被抹掉：driver=%q key=%q", cfg.StoreDriver, cfg.StoreKey)
	}
}

func TestLoadRejectsBadJSON(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFIG_PATH", writeConfig(t, `{"port":`))

	if _, err := Load(); err == nil {
		t.Fatal("CONFIG_PATH 不合法要启动失败")
	}
}

func TestLoadRejectsEmptyStorePath(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFIG_PATH", writeConfig(t, `{"store_path":""}`))

	if _, err := Load(); err == nil {
		t.Fatal("file 驱动缺目录要启动失败")
	}
}

// oss 驱动缺凭证：启动失败，不给空默认、不静默降级到 file。
func TestLoadRejectsOSSWithoutCredentials(t *testing.T) {
	clearEnv(t)
	t.Setenv("QTCLOUD_SUPPORT_STORE_DRIVER", "oss")
	t.Setenv("QTCLOUD_SUPPORT_STORE_PATH", "qtcloud-support-provider")

	if _, err := Load(); err == nil {
		t.Fatal("oss 缺凭证必须启动失败")
	}
}

func TestLoadAcceptsOSSWithCredentials(t *testing.T) {
	clearEnv(t)
	t.Setenv("QTCLOUD_SUPPORT_STORE_DRIVER", "oss")
	t.Setenv("QTCLOUD_SUPPORT_STORE_PATH", "qtcloud-support-provider")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_ID", "test-key")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_SECRET", "test-secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.StoreDriver != "oss" || cfg.StorePath != "qtcloud-support-provider" {
		t.Fatalf("oss 配置不对：%+v", cfg)
	}
}

func TestLoadRejectsUnknownDriver(t *testing.T) {
	clearEnv(t)
	t.Setenv("QTCLOUD_SUPPORT_STORE_DRIVER", "memory")

	if _, err := Load(); err == nil {
		t.Fatal("未知驱动要启动失败")
	}
}

func TestLoadRejectsBadPort(t *testing.T) {
	clearEnv(t)
	t.Setenv("QTCLOUD_SUPPORT_PORT", "abc")

	if _, err := Load(); err == nil {
		t.Fatal("非法端口要启动失败")
	}
}

func TestLoadRejectsBadLogLevel(t *testing.T) {
	clearEnv(t)
	t.Setenv("QTCLOUD_SUPPORT_LOG_LEVEL", "verbose")

	if _, err := Load(); err == nil {
		t.Fatal("未知日志级别要启动失败")
	}
}

// AuthBase 必须经 toolkit 派生：<base>/qtcloud-auth，尾斜杠不拼双斜杠。
func TestAuthBase(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.AuthBase(), "https://api.quanttide.com/qtcloud-auth"; got != want {
		t.Fatalf("auth base = %q, want %q", got, want)
	}

	t.Setenv("QTCLOUD_SUPPORT_API_BASE_URL", "http://127.0.0.1:9000/")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.AuthBase(), "http://127.0.0.1:9000/qtcloud-auth"; got != want {
		t.Fatalf("auth base = %q, want %q", got, want)
	}
}
