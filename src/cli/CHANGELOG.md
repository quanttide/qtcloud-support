# Changelog

> 本文件为 `cli` scope（Rust 命令行 `qtcloud-support`）的版本记录。

## [0.1.0-alpha.2] - 2026-12-24

### Added
- 新增 `faqs` 问答档案命令组，支持将 FAQ 上传至 provider。
- 新增 provider 接口参考文档首版，定义 FAQ 领域模型，并将问答资源路径定为 `/faqs/`。
- 路线图新增正式版规划，覆盖三个板块、五个端位，并规划 0.1.0 线的预发布晋级路径。

### Changed
- API 全景图文档的定位改为服务蓝图，并用 `/blueprint` 替换原 `atlas`。

## [Unreleased]

### Added

- 问答档案命令组 `faqs`（`list`／`get`／`new`／`promote`／`publish`／`unpublish`／`revise`）：对接 provider `/faqs*`，字段与 provider 同名同形（不转驼峰）；`faqs new <file>` 读单个 JSON 对象文件提交 `POST /faqs`（快路，标未确认、未上架），写命令与默认 `faqs list` 从共享凭据取令牌、缺令牌不发请求并指去身份云登录，`faqs list --published` 只看已上架公开口径（无需令牌）
- 进程级测试覆盖 `faqs new` 上传请求体与 Bearer 令牌、缺令牌不发请求、`faqs list --published` 公开读口；仓根 pytest 端到端覆盖 `faqs` 上传→背书→上架→修订→撤下全链

## [0.1.0-alpha.1] - 2026-12-24

首个 alpha：`version` 与 `whoami` 两条命令可用，与 provider 首版可用面（`/healthz`、`/version`、`/me`）对齐；不预埋空的业务子命令组。HTTP 客户端用 reqwest（rustls），不依赖系统 OpenSSL。

### Added

- `qtcloud-support` 命令行首版（lib + bin）：命令面只有 `version`（打印 `qtcloud-support <版本>`，版本取自 `CARGO_PKG_VERSION`）与 `whoami`（经网关 `GET /me` 查身份云用户信息，凭据读共享凭据文件 `QTCLOUD_CREDENTIALS` / `~/.config/quanttide/credentials.json`，按 `<网关基址 origin>/qtcloud-auth` 取令牌，不自动登录）
- 全局参数 `--api-base`（环境变量 `QTCLOUD_SUPPORT_API_BASE`，默认 `https://api.quanttide.com/qtcloud-support`）
- 进程级测试 `tests/cli.rs`（本机 mock HTTP，禁真实网络）：版本输出、带令牌 `GET /me`、无令牌/上游 401 退出码非零且报错可读
- `scripts/validate-changelog.sh` 与 `scripts/validate-version.sh`：校验 CHANGELOG 有同号小节、tag 版本与 `Cargo.toml` 一致
