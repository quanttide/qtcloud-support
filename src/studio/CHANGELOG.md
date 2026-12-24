# Changelog

> 本文件为 `studio` scope（Flutter Web 内部工作台）的版本记录。

## [Unreleased]

## [0.1.0-alpha.2] - 2026-12-24

三板块接入 provider 数据面，删本机种子与自动应答原型；登录独立走身份云。

### Added

- `lib/api/provider_client.dart`：provider 三板块 HTTP 客户端（工单号 `#` 百分号编码、`{"error":{"code","message"}}` 上抛、写口无令牌本地拒绝）；`lib/data/models.dart` 与 provider JSON 字段逐字对齐
- `lib/auth/session.dart` 与 `lib/screens/login_screen.dart`：身份云 OAuth2 password 登录（预热、临时失败重试），令牌只在内存；`lib/app.dart` 按登录态切换登录页与工作台
- 问答屏：FAQ 唯一在位版本的列表与详情、快路入档、适用条件分叉、修订顶替、慢路背书、上架 / 撤下；不并列历史版本、不给 `usage_count` 写口
- 工单屏：工单清单与筛选、提工单（可代填）、四栏位工作日志追加（只增不改，无编辑入口）、四格平权收格、客户确认 / 不用了
- 知识库屏：服务蓝图只读视图（阶段 × 四泳道、可见线、挂载问答与缺口，服务侧 / 客户旅程切换）
- `test/provider_client_test.dart`、`test/auth_test.dart` 与更新后的 `test/widget_test.dart`

### Removed

- `assets/data/`、`lib/data/seed_loader.dart`、`lib/data/matcher.dart` 与 `test/matcher_test.dart`：本机种子与第一级自动应答原型

### Changed

- `pubspec.yaml` 版本 `0.1.0-alpha.2+1`，新增 `http`、`flutter_localizations`
- `.github/workflows/deploy-studio.yml` 补 `--dart-define=QTCLOUD_AUTH_BASE_URL`
- `README.md`、`ROADMAP.md` 同步实况（登录决策更新「不做的事」）

## [0.1.0-alpha.1] - 2026-12-24

首个 alpha：Flutter Web 工作台骨架（问答 / 工单 / 知识库 + 概览入口）首次上线到 `studio.support.cloud.quanttide.com`，数据仍是本机种子，尚未接 provider 接口。

### Added

- `.github/workflows/deploy-studio.yml`：推分支 / PR 跑门禁（`dart format`、`flutter analyze`、`flutter test`，Flutter 版本钉死 3.44.9）；推 `studio/*` tag 额外校验 tag / pubspec / CHANGELOG 同号，Terraform 只 apply studio 资源，构建 Flutter Web 产物，整站 `no-cache` 上传 OSS 桶 `qtcloud-support-studio` 并刷新 CDN
- `manifests/terraform/studio.tf`：站点桶（静态网站模式）、CDN 域名与私有回源、根路径改写（只做 `^/$`）、DNS CNAME，独立状态键 `qtcloud-support/studio.tfstate`；`studio_https_force` 待单域名证书绑定后再单独 apply
- 按 Flutter 3.44.9 / Dart 3.12.2 格式化 Dart 源码，使 `dart format --set-exit-if-changed` 门禁与本机一致
