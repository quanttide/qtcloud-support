# Changelog

> 本文件为 `cli` scope（Rust 命令行 `qtcloud-support`）的版本记录。

## [Unreleased]

## [0.1.0-alpha.1] - 2026-12-24

首个 alpha：`version` 与 `whoami` 两条命令可用，与 provider 首版可用面（`/healthz`、`/version`、`/me`）对齐；不预埋空的业务子命令组。HTTP 客户端用 reqwest（rustls），不依赖系统 OpenSSL。

### Added

- `qtcloud-support` 命令行首版（lib + bin）：命令面只有 `version`（打印 `qtcloud-support <版本>`，版本取自 `CARGO_PKG_VERSION`）与 `whoami`（经网关 `GET /me` 查身份云用户信息，凭据读共享凭据文件 `QTCLOUD_CREDENTIALS` / `~/.config/quanttide/credentials.json`，按 `<网关基址 origin>/qtcloud-auth` 取令牌，不自动登录）
- 全局参数 `--api-base`（环境变量 `QTCLOUD_SUPPORT_API_BASE`，默认 `https://api.quanttide.com/qtcloud-support`）
- 进程级测试 `tests/cli.rs`（本机 mock HTTP，禁真实网络）：版本输出、带令牌 `GET /me`、无令牌/上游 401 退出码非零且报错可读
- `scripts/validate-changelog.sh` 与 `scripts/validate-version.sh`：校验 CHANGELOG 有同号小节、tag 版本与 `Cargo.toml` 一致
