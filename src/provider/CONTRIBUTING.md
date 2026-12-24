# 贡献指南

`qtcloud-support` 是量潮客户支持云的应用仓，`src/provider` 是它的 Go 数据面服务端。提交前先对照本文件的三条数据纪律。

## 数据纪律（提交前逐条对照）

1. **必须用 OSS**：生产持久化只走 `internal/store` 的对象存储驱动（`QTCLOUD_SUPPORT_STORE_DRIVER=oss`，`QTCLOUD_SUPPORT_STORE_PATH` 是桶名 `qtcloud-support-provider`）；`file` 只给本地与 CI。内容进桶，改内容 = 传对象，不发镜像版本。
2. **禁止 `tmp/`**：store 路径、落盘、日志一律不进 `tmp/`——FC 容器只有 `/tmp` 可写，实例回收即清空，那里不是持久化。
3. **禁止把别的仓当事实源**：事实只活在本仓与本仓的 OSS 桶；不写「事实源在 profile 仓」「改内容去别的仓改」这类约定。

## 端位与发布

| 端位 | 目录 | 标签 | 出口 |
|---|---|---|---|
| site | `src/site` | `site/v*` | `https://support.cloud.quanttide.com` |
| lite | `src/lite` | `lite/v*` | `https://lite.support.cloud.quanttide.com` |
| studio | `src/studio` | `studio/v*` | 内部工作台（Flutter Web） |
| provider | `src/provider` | `provider/v*` | `https://api.quanttide.com/qtcloud-support` |

- 每个端位一份 CHANGELOG；顶部 `## [Unreleased]` 收本次改动，发版前把 `[Unreleased]` 收口成 `## [provider/v<版本>] - <日期>`，顶部留空的 `[Unreleased]`。
- 发版是验收之后的独立一步：代码验收完 → 流水线在 main 上 → 再打标签。
- provider 的 `internal/version/version.go`、CHANGELOG 版本小节、标签三处必须逐字一致。
- 网关路由登记表的正本不在本仓，改本仓代码不会让它出现在网关。

## 密钥

密钥只经环境变量注入（`QTCLOUD_SUPPORT_*`、`QTCLOUD_OSS_*`），不入库、不写进镜像。

## 提交

Conventional Commits，中文描述，scope 用端位名（`feat(provider): …`、`docs(lite): …`）。每次 commit 以后自动 push。
