# Changelog

## [Unreleased]

## [provider/v0.1.0-beta.1] - 2026-12-24

进入 beta：三板块数据面（工单 `/tickets*`、问答 `/faqs*`、服务蓝图 `/blueprint*`）接口齐、线上可用，本轮无接口变更，收口文档与验收。

### Changed

- 文档收口：`docs/api-references/provider.md` 去掉「草案」标记并同步到 `provider/v0.1.0-beta.1`；`README.md` 补齐三板块路由表、目录结构与当前版本；`ROADMAP.md` 按实现勾选三板块条目
- 测试：补本地 file 驱动完整链一条（提交 → 落日志 → 收格 → 确认 → 快路入档 → 慢路 promote → 上架 → 蓝图节点挂载读到）

## [provider/v0.1.0-alpha.2] - 2026-12-24

### Added

- 板块一工单数据面（`internal/tickets`）：`POST /tickets`（提交，服务端按 `<年-月-日>#<当日序>` 发号，代填记 `submitted_by`）、`GET /tickets`（可 `?status=`/`?outcome=`/`?limit=`）、`GET /tickets/{no}`（含 logs）、`POST /tickets/{no}/logs`（追加四栏位工作日志，只增不改）、`POST /tickets/{no}/close`（四格结局收格）、`POST /tickets/{no}/confirm`／`decline`（客户两个动作）；工单带 `done` 布尔（办完 ⇔ 有一份经确认的日志）
- 板块二 FAQ 数据面（`internal/faqs`）：`GET /faqs`（对外只出在位且已上架；带令牌 `?include=all` 看全量）、`GET /faqs/{slug}`、`POST /faqs`（快路，`confidence=未确认`）、`PUT /faqs/{slug}`（修订顶替、旧版落 `.retired/`）、`POST /faqs/{slug}/promote`（慢路转 `已确认`）、`/publish` 与 `/unpublish`；`usage_count` 无写口
- 板块三服务蓝图（`internal/blueprint`）：读口四条一律派生（`GET /blueprint` 支持 `?stage=`/`?lane=`/`?view=`、`/blueprint/missing`、`/blueprint/stages/{stage}`、`/blueprint/nodes/{node...}`）；维护五组（阶段新建/改/调序，节点新建/改/删，关系 `hierarchy`/`sequence` 新建/删，问答挂载/解挂，缺口新建与 `resolve`/`reopen`）
- 装配层：`api.Router` 收下 `store.Store` 并挂三组路由，`cmd/server` 把存储实例传进装配
- 响应与鉴权一律走 toolkit：成功与错误体用 `quanttide-core-toolkit/packages/go/pkg/httpx`（Nested 形状 `{"error":{"code","message"}}`），身份回查与 401/502 码表用 `quanttide-auth-toolkit/packages/go/pkg/identity`（写面要 Bearer，失败走 `identity.WriteHTTPError`）；不再自写响应封装
- 测试：三个包各自 file 驱动 + mock 身份云用例（发号递增、日志不可改、四格平权、FAQ 上架口径、蓝图泳道规则与聚合降级、无令牌 401）；`internal/api` 与装配层用例随 store 参数同步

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
