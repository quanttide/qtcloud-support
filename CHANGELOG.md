# CHANGELOG

## [Unreleased]

### Added
- `cli/v0.1.0-beta.1`：三板块命令面补齐——工单命令组 `ticket`（submit/list/get/reply/close/confirm/decline，日志只增不改、四格平权、代填 `--as` 落 `submitted_by`、工单号 `#` 百分号编码）、服务蓝图命令组 `blueprint`（show/missing/node/stage 读口与 stage new|move、node new|link|unlink、gap new|resolve|reopen 维护侧），字段与 provider 同名同形；新增共用传输层 `transport`（`faqs` 改用它，行为不变）；`docs/api-references/cli.md` 去草案并补齐三板块命令表，CLI README/ROADMAP/CHANGELOG 同步；pytest 端到端覆盖 `ticket`→`faqs`→`blueprint` 三板块完整链
- `provider/v0.1.0-beta.1`：三个板块的数据面（工单 `/tickets*`、问答 `/faqs*`、服务蓝图 `/blueprint*`）进入 beta；`docs/api-references/provider.md` 去草案、`src/provider/README.md` 补全路由表与目录、`ROADMAP.md` 按实现勾选；补本地 `file` 驱动完整链测试（提交→落日志→收格→确认→快路入档→promote→上架→蓝图节点读到）；接口形状与 alpha.2 一致
- `studio/v0.1.0-alpha.2`：三板块接入 provider 数据面并删本机种子与自动应答原型；`lib/api/provider_client.dart` 对接 `/tickets*`、`/faqs*`、`/blueprint*`，独立登录走身份云 OAuth2 password（令牌只在内存），问答屏含快路入档/条件分叉/修订顶替/慢路背书/上架撤下，工单屏含提工单（可代填）/四栏位日志追加/四格平权收格/客户两动作，知识库屏只读蓝图；`.github/workflows/deploy-studio.yml` 补 `QTCLOUD_AUTH_BASE_URL` 注入；`tests/test_studio.py` 改为验证 Dart 客户端与 provider 的对接契约；`src/studio/README.md`、`ROADMAP.md`、`CHANGELOG.md` 与 TODO 同步
- CLI 问答档案命令组 `faqs`（`cli/v0.1.0-alpha.2`）：`faqs new <file>` 经 `POST /faqs` 上传问答入档（快路，未确认、未上架），另有 `faqs list [--published]`、`faqs get`、`faqs promote --from-ticket`、`faqs publish`／`unpublish`、`faqs revise <slug> <file>`；字段与 provider 同名同形，写命令从共享凭据取令牌、缺令牌不发请求；`docs/api-references/cli.md`、`src/cli/README.md`／`ROADMAP.md` 同步，pytest 端到端覆盖上传→背书→上架→修订→撤下全链
- 仓根 `pyproject.toml` 与 `tests/` pytest 端到端测试：本地同源网关 + 身份云 stub + 真实 Go provider（file 驱动）与 Rust CLI 二进制，逐项验证 provider 主链（骨架回查、工单闭环与日志只增不改、FAQ 快慢路与单一在位、蓝图派生）、CLI 的 `version`／`whoami` 成功与鉴权错误路径，以及 studio / lite 种子与 provider 响应的字段一致性；每测试独立 store，不连线上网关与真实桶，README 同步验证命令
- `studio` 端位首次上线（`studio/v0.1.0-alpha.1`，`studio.support.cloud.quanttide.com`）：`.github/workflows/deploy-studio.yml` 与 `manifests/terraform/studio.tf` 遵循同族惯例——推分支 / PR 只跑质量门禁（`dart format`、`flutter analyze`、`flutter test`，Flutter 钉死 3.44.9），推 `studio/*` tag 校验 tag / pubspec / CHANGELOG 同号、Terraform 只 apply studio 资源（桶 `qtcloud-support-studio`、私有回源 CDN、根路径改写只做 `^/$`、DNS，独立状态键 `qtcloud-support/studio.tfstate`）、构建 Flutter Web 并整站 `no-cache` 上传 OSS 刷新 CDN；`src/studio/CHANGELOG.md` 首版，Dart 源码按 3.12.2 格式化；README、端位 ROADMAP 与 TODO 同步
- `docs` 端位首版（`docs/v0.1.0-alpha.1`）：`docs/README.md` 与 `docs/myst.yml` 建 MyST 文档站，收录用户指南、开发指南、provider 与 CLI 接口参考；`.github/workflows/deploy-docs.yml` 与 `manifests/terraform/docs.tf` 遵循同族惯例，推 `docs/*` tag 构建并上线到 `docs.support.cloud.quanttide.com`（桶 `qtcloud-support-docs`、CDN、DNS，首次部署不含 `https_force`）
- `docs/api-references/cli.md`：命令行参考首版（草案）——已实现的 `version`／`whoami`（`cli/v0.1.0-alpha.1`）、全局 `--api-base`、环境变量与共享凭据口径、输出与退出码，以及正式版三板块命令与 provider 端点的映射
- `manifests/mcp/`：WorkBuddy 连接器资产包（`connector-meta.json`、`mcp.json`、`token-schema.json`、`icon.svg`、`skills/qtcloud-support-workbench/SKILL.md`）——工具一一对应 `src/provider` 的骨架、工单、问答与服务蓝图路由（`/healthz` 不作工具暴露），未新增语义；`auth_mode=token` 走 qtcloud-auth `qtpat_` 令牌；MCP Server、网关 `/qtcloud-support/mcp` 与正式图标待补，见 `manifests/mcp/README.md`
- 板块三定名**服务蓝图（Service Blueprint）**，资源 `/blueprint` 取代 `atlas`：横轴是阶段（stages，有序）、纵轴是四条泳道（customer / frontstage / backstage / support，可见线划开前台上后台下）、节点挂 FAQ、缺口挂能力缺口、关系两条轴（层级边 ＋ 时序边）；读接口四条一律派生（`GET /blueprint`、`/blueprint/missing`、`/blueprint/stages/{stage}`、`/blueprint/nodes/{node}`），维护接口五组改骨架（阶段／节点／关系／问答挂载／缺口状态流转）；对象键 `blueprint/skeleton.json`、`nodes/`、`relations/`、`gaps/` 写进 `CONTRIBUTING.md`；`docs/api-references/provider.md` 第 6 节整节重写并带「蓝图节点 ↔ FAQ slug ↔ 工单」关联示例
- `docs/api-references/provider.md`：服务端接口参考首版（草案）——三板块的端点表、基础约定与错误码表，问答资源定名 `/faqs/` 并定义 **FAQ 领域模型**（一个问题一条、`conditions` 适用条件分叉、`confidence` 未确认/已确认、在位与退位、`published` 上架、`usage_count` 只由埋点自增）；五个端位 ROADMAP 与 `TODO.md` 的问答资源名同步改 `faqs`
- 版本规划落盘：仓根 `TODO.md` 写 0.1.0 线的预发布晋级四段（alpha → beta → rc → 正式版，各段判据、五条阻塞缺陷口径、观察期与自举），五个端位各一份 `ROADMAP.md` 写正式版计划——三个板块（工单 / 总结问答 / 全景图）在 provider、cli、lite、site、studio 各自的交付条目、待定与不做的事；README 增「版本规划」一节导航

### Removed
- `qtsupport` 门户下线并归档（仓库转移到 `quanttide-archive/qtsupport`）：本仓成为唯一的提交面与数据面，对外提交与取用一律经 provider 接口（`https://api.quanttide.com/qtcloud-support`），不另立面向客户的门户；README、docs/user-guide、docs/dev-guide（原客户端分端表改为「接口与展现面」）、src/lite 与 src/site 的 README 同步

### Added
- `src/site` 对外展示站首版（`site/v0.1.0`，support.cloud.quanttide.com）：服务循环四段、留下的资产、两端分工、两条判据
- `src/lite` 内部轻端首版（`lite/v0.1.0`，lite.support.cloud.quanttide.com）：工单清单 + 日志四栏位 + 四格结局，种子数据脱敏
- `manifests/terraform/` 与 `.github/workflows/deploy-{site,lite}.yml`：两个站点桶 + CDN + DNS，按 scope tag 发布
- `docs/dev-guide`：补客户端分端（studio=B 端 / lite=内外部 C 端，代填是权限不是端的属性）与设计纪律八条；仓库结构与当前状态同步实况
- `CONTRIBUTING.md` 新增：提交规则从 `AGENTS.md` 分解而来；`AGENTS.md` 收敛为指向领域仓与本仓 CONTRIBUTING 的指引
- 初始版本：新增 `apps/qtcloud-support`、`packages/quanttide-support-toolkit`、`examples/default` 子模块
- `src/provider` 服务端骨架（`provider/v*` 待发，网关前缀 `/qtcloud-support`）：Go 单二进制 + FC 3.0，只开 `/healthz`、`/version`、`/me`（身份回查经身份云，不本地验签）；`file` 与 `oss` 两个存储驱动同轮落齐（`Config.Path` 随驱动变、对象键单独 `Key`）；数据桶 `qtcloud-support-provider`、FC 函数 `qtcloud-support-prod`、状态键 `qtcloud-support/provider.tfstate` 由 `manifests/terraform/{oss,fc}.tf` 与 `deploy-provider.yml` 建
- `src/cli` 命令行骨架（`cli/v*` 待发）：crate `qtcloud-support-cli`、二进制 `qtcloud-support`，命令面只有 `version` 与 `whoami`（经网关 `/me` 查身份云账号，凭据读共享凭据文件），全局 `--api-base`；`release-cli.yml` 出三平台二进制与 crates.io 包
- `manifests/terraform/main.tf` 增 provider 侧变量（`image`、`oss_data_bucket`、`oss_endpoint`、`oss_access_key_id/secret`、`api_base_url`、`fc_memory`、`fc_timeout`）并增 `outputs.tf`；alicloud provider 约束抬到 `~> 1.240`（FC 3.0 资源所需）；`deploy-site.yml` / `deploy-lite.yml` 补 `TF_VAR_image` 与 OSS 凭证占位，避免同一 root 里缺必需变量

### Changed
- 定位改为「库存」：本仓是内部工作台，用户是内部支持人员；外部客户面归 `qtsupport`（货架）。`docs/dev-guide` 客户端分端表由 studio（B 端）/ lite（C 端）改为内部/外部两侧，`docs/user-guide` 与 `README` 同步
- `deploy-lite.yml` 与 `deploy-site.yml` 各用独立 OSS state（`qtcloud-support/{lite,site}` 两条 key 未拆开前共用一条，两条流水线并发 apply 会互相覆盖对方新建的资源记录，导致下次 apply 报 `DomainAlreadyExist`）
- 清理 2024 年模板占位内容（示例章节、JupyterBook 文档站配置与发布流水线），重置为应用仓库骨架

## [0.2.0] - 2023-12-15

增加发布流水线；修改部分配置。

## [0.1.1] - 2022-10-10

修复ToC异常。

## [0.1.0] - 2022-09-30

最小可用版本。
