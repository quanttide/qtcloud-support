# CHANGELOG

## [Unreleased]

### Added
- `docs/dev-guide`：补客户端分端（studio=B 端 / lite=内外部 C 端，代填是权限不是端的属性）与设计纪律八条；仓库结构与当前状态同步实况
- `CONTRIBUTING.md` 新增：提交规则从 `AGENTS.md` 分解而来；`AGENTS.md` 收敛为指向领域仓与本仓 CONTRIBUTING 的指引
- 初始版本：新增 `apps/qtcloud-support`、`packages/quanttide-support-toolkit`、`examples/default` 子模块

### Changed
- 定位改为「库存」：本仓是内部工作台，用户是内部支持人员；外部客户面归 `qtsupport`（货架）。`docs/dev-guide` 客户端分端表由 studio（B 端）/ lite（C 端）改为内部/外部两侧，`docs/user-guide` 与 `README` 同步
- 清理 2024 年模板占位内容（示例章节、JupyterBook 文档站配置与发布流水线），重置为应用仓库骨架

## [0.2.0] - 2023-12-15

增加发布流水线；修改部分配置。

## [0.1.1] - 2022-10-10

修复ToC异常。

## [0.1.0] - 2022-09-30

最小可用版本。
