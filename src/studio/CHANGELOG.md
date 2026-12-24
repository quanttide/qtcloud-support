# Changelog

> 本文件为 `studio` scope（Flutter Web 内部工作台）的版本记录。

## [Unreleased]

## [0.1.0-alpha.1] - 2026-12-24

首个 alpha：Flutter Web 工作台骨架（问答 / 工单 / 知识库 + 概览入口）首次上线到 `studio.support.cloud.quanttide.com`，数据仍是本机种子，尚未接 provider 接口。

### Added

- `.github/workflows/deploy-studio.yml`：推分支 / PR 跑门禁（`dart format`、`flutter analyze`、`flutter test`，Flutter 版本钉死 3.44.9）；推 `studio/*` tag 额外校验 tag / pubspec / CHANGELOG 同号，Terraform 只 apply studio 资源，构建 Flutter Web 产物，整站 `no-cache` 上传 OSS 桶 `qtcloud-support-studio` 并刷新 CDN
- `manifests/terraform/studio.tf`：站点桶（静态网站模式）、CDN 域名与私有回源、根路径改写（只做 `^/$`）、DNS CNAME，独立状态键 `qtcloud-support/studio.tfstate`；`studio_https_force` 待单域名证书绑定后再单独 apply
- 按 Flutter 3.44.9 / Dart 3.12.2 格式化 Dart 源码，使 `dart format --set-exit-if-changed` 门禁与本机一致
