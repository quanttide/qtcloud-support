// Package config 三段式配置：默认值 → CONFIG_PATH JSON → 环境变量逐项覆盖。
//
// 顺序固定，任何一段不合法都直接启动失败，不带病跑。环境变量前缀
// QTCLOUD_SUPPORT_；OSS 凭证沿用组织统一前缀 QTCLOUD_OSS_（与 qtcloud-data /
// qtcloud-media / qtcloud-meta 同名，一套密钥跨服务），亦可由
// QTCLOUD_SUPPORT_OSS_* 覆盖。变量表见 src/provider/README.md。
//
// 持久化三段语义：STORE_DRIVER 选驱动，STORE_PATH 的含义随驱动变——
// file 是本地目录，oss 是桶名；STORE_KEY 是对象名（file 是目录下的文件名）。
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// Config 是 provider 的全部可配项。
type Config struct {
	// Port 监听端口，形如 "8080"（Addr 统一拼成 ":<port>"）
	Port string `json:"port"`

	// APIBaseURL API 网关基址，派生身份云：<base>/qtcloud-auth。
	// 身份判定不本地化，身份云地址从这里推，不另立一项配置。
	APIBaseURL string `json:"api_base_url"`

	// 持久化：file（本地开发与测试）或 oss（生产）
	StoreDriver string `json:"store_driver"`
	StorePath   string `json:"store_path"`
	StoreKey    string `json:"store_key"`

	// 对象存储连接信息（仅 oss 驱动需要，缺了启动失败）
	OSSEndpoint        string `json:"oss_endpoint"`
	OSSAccessKeyID     string `json:"oss_access_key_id"`
	OSSAccessKeySecret string `json:"oss_access_key_secret"`

	// 日志
	LogLevel  string `json:"log_level"`
	LogFormat string `json:"log_format"`
}

// Defaults 不读环境的默认值，测试与构建用。
func Defaults() *Config {
	return &Config{
		Port:        "8080",
		APIBaseURL:  "https://api.quanttide.com",
		StoreDriver: "file",
		StorePath:   "data",
		StoreKey:    "support.json",
		OSSEndpoint: "oss-cn-hangzhou.aliyuncs.com",
		LogLevel:    "info",
		LogFormat:   "text",
	}
}

// Load 读配置：默认值 → CONFIG_PATH JSON → 环境变量，再校验。
func Load() (*Config, error) {
	cfg := Defaults()
	if path := strings.TrimSpace(os.Getenv("CONFIG_PATH")); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("读取 CONFIG_PATH 失败：%w", err)
		}
		if err := json.Unmarshal(raw, cfg); err != nil {
			return nil, fmt.Errorf("解析 CONFIG_PATH 失败：%w", err)
		}
	}
	overlayEnv(cfg)
	return cfg, cfg.Validate()
}

// overlayEnv 环境变量逐项覆盖：只覆盖非空值，空值不抹默认。
func overlayEnv(cfg *Config) {
	set := func(dst *string, key string) {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			*dst = v
		}
	}
	set(&cfg.Port, "QTCLOUD_SUPPORT_PORT")
	set(&cfg.APIBaseURL, "QTCLOUD_SUPPORT_API_BASE_URL")
	set(&cfg.StoreDriver, "QTCLOUD_SUPPORT_STORE_DRIVER")
	set(&cfg.StorePath, "QTCLOUD_SUPPORT_STORE_PATH")
	set(&cfg.StoreKey, "QTCLOUD_SUPPORT_STORE_KEY")
	set(&cfg.OSSEndpoint, "QTCLOUD_OSS_ENDPOINT")
	set(&cfg.OSSAccessKeyID, "QTCLOUD_OSS_ACCESS_KEY_ID")
	set(&cfg.OSSAccessKeySecret, "QTCLOUD_OSS_ACCESS_KEY_SECRET")
	set(&cfg.OSSEndpoint, "QTCLOUD_SUPPORT_OSS_ENDPOINT")
	set(&cfg.OSSAccessKeyID, "QTCLOUD_SUPPORT_OSS_ACCESS_KEY_ID")
	set(&cfg.OSSAccessKeySecret, "QTCLOUD_SUPPORT_OSS_ACCESS_KEY_SECRET")
	set(&cfg.LogLevel, "QTCLOUD_SUPPORT_LOG_LEVEL")
	set(&cfg.LogFormat, "QTCLOUD_SUPPORT_LOG_FORMAT")

	cfg.APIBaseURL = strings.TrimRight(cfg.APIBaseURL, "/")
	cfg.StoreDriver = strings.ToLower(cfg.StoreDriver)
	cfg.OSSEndpoint = strings.TrimRight(cfg.OSSEndpoint, "/")
	cfg.LogLevel = strings.ToLower(cfg.LogLevel)
	cfg.LogFormat = strings.ToLower(cfg.LogFormat)
}

// Addr 监听地址：端口统一拼成 ":<port>"。
func (c *Config) Addr() string { return ":" + c.Port }

// AuthBase 身份云上游基址：网关下的 /qtcloud-auth，由 toolkit 统一派生。
func (c *Config) AuthBase() string { return identity.AuthBaseURL(c.APIBaseURL) }

// Validate 启动前校验；不合法即失败。
func (c *Config) Validate() error {
	if strings.TrimSpace(c.Port) == "" {
		return errors.New("监听端口为空（QTCLOUD_SUPPORT_PORT）")
	}
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("监听端口不合法：%q（QTCLOUD_SUPPORT_PORT，应为 1-65535）", c.Port)
	}
	switch c.StoreDriver {
	case "file":
		if c.StorePath == "" {
			return errors.New("store_driver=file 但缺本地目录路径（QTCLOUD_SUPPORT_STORE_PATH）")
		}
	case "oss":
		if c.StorePath == "" {
			return errors.New("store_driver=oss 但缺桶名（QTCLOUD_SUPPORT_STORE_PATH）")
		}
		if c.OSSEndpoint == "" || c.OSSAccessKeyID == "" || c.OSSAccessKeySecret == "" {
			return errors.New("store_driver=oss 但 OSS 连接信息未配齐" +
				"（QTCLOUD_OSS_ENDPOINT / QTCLOUD_OSS_ACCESS_KEY_ID / QTCLOUD_OSS_ACCESS_KEY_SECRET " +
				"或 QTCLOUD_SUPPORT_OSS_* 同名项），拒绝启动")
		}
	default:
		return fmt.Errorf("未知的存储驱动：%s（只支持 file / oss）", c.StoreDriver)
	}
	if c.LogLevel != "" {
		switch c.LogLevel {
		case "debug", "info", "warn", "error":
		default:
			return fmt.Errorf("未知的日志级别：%s（只支持 debug / info / warn / error）", c.LogLevel)
		}
	}
	if c.LogFormat != "" && c.LogFormat != "text" && c.LogFormat != "json" {
		return fmt.Errorf("未知的日志格式：%s（只支持 text / json）", c.LogFormat)
	}
	return nil
}
