# Changelog

## [Unreleased]

## [provider/v0.1.0-alpha.1] - 2026-12-24

### Added

- 首个版本：量潮客户支持云 provider 服务骨架，Go 单二进制 `qtcloud-support-provider`，模块 `github.com/quanttide/qtcloud-support-provider`，多阶段 Dockerfile（`golang:1.26-alpine` 构建 → `alpine:3.20` 运行，非 root `app` 用户，EXPOSE 8080），供 FC 3.0 容器部署。
- 当前只立服务骨架与身份回查，不写任何业务数据面对象与业务接口。
- 三个端点（路由直挂根路径，不带 `/api/v1` 前缀，net/http「方法 + 路径」模式）：`GET /healthz`（200 + 纯文本 `ok\n`）、`GET /version`（200 + `{"version":"0.1.0-alpha.1"}`）、`GET /me`（把 `Authorization` 原样交给身份云 `/userinfo`，成功返回账号信息，失败一律走 `identity.WriteHTTPError`，不自签 JWT、不本地验签、不缓存）。
- 身份客户端注入 15 秒超时的 `http.Client`，避免容器冷启动首次 TLS 握手吃满 toolkit 默认的 5 秒超时。
- 三段式配置：默认值 → `CONFIG_PATH` JSON → `QTCLOUD_SUPPORT_*` 环境变量逐项覆盖（默认端口 8080，OSS 凭证沿用 `QTCLOUD_OSS_*` 并可由 `QTCLOUD_SUPPORT_OSS_*` 覆盖），`AuthBase()` 调 toolkit 的 `identity.AuthBaseURL(c.APIBaseURL)` 派生，不合法即启动失败。
- 持久化两驱动：`file`（本地目录 + 文件名，只给开发与测试）与 `oss`（桶名 + 对象键，给生产），`Config.Path` 语义随驱动变、对象键单独 `Key` 字段；`store.New` 按驱动分发，Driver 空按 file；读失败一律上抛为 error，不伪装成空；oss 缺桶名或凭证直接拒绝启动，不静默降级到 file。
- 统一响应形状：成功走 `WriteJSON`，错误为 `{"error":{"code","message"}}`；日志用 `log/slog`（text / json 与级别可配），进程收 SIGINT/SIGTERM 后 10 秒优雅关闭。
- 测试：`internal/api` 覆盖 `/healthz` 200、`/version` 与 `internal/version` 一致、`/me` 无令牌 401、带 Bearer 透传 200、失败矩阵（上游 401 三种 code、上游 500、200 但无 `sub`、上游连接失败 → 502）；`internal/config` 覆盖三段顺序与校验；`internal/store` 用 httptest 假 OSS 服务覆盖写后读回、读失败报错、桶不存在报错与缺凭证拒绝启动（file 驱动同形覆盖）；`cmd/server` 覆盖身份客户端超时、关闭时长与 oss 缺凭证拒绝装配。
