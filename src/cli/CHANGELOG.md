# Changelog

> 本文件为 `cli` scope（Rust 命令行 `qtcloud-support`）的版本记录。

## [Unreleased]

## [0.1.0-beta.1] - 2026-12-24

### Added

- 工单命令组 `ticket`：`submit`（代填 `--as` 落 `submitted_by`）、`list`（`--status`／`--outcome`／`--limit`）、`get`（工单号 `#` 百分号编码）、`reply`（`--asked`／`--answered`／`--basis`，可选 `--outcome`／`--corrects`，只增不改）、`close`（四格结局）、`confirm`／`decline`（客户两个动作）；全部带共享凭据令牌
- 服务蓝图命令组 `blueprint`：`show`、`missing`、`node <node>`、`stage <stage>` 读口（内部视角带令牌），以及维护侧 `stage new|move`、`node new|link|unlink`、`gap new|resolve|reopen`；节点路径保留 `<stage>/<slug>`
- 共用传输层 `transport`（取令牌、发请求与错误体口径、JSON 文件读取、路径与查询百分号编码）；`faqs` 改用它，行为不变
- 进程级测试覆盖工单代填请求体、`#` 编码、蓝图查询参数、节点嵌套路径与缺口请求体；仓根 pytest 端到端覆盖 `ticket`→`faqs`→`blueprint` 三板块完整链

## [0.1.0-alpha.2] - 2026-12-24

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
