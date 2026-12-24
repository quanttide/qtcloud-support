# 量潮客户支持云（qtcloud-support）

量潮客户支持领域的内部工作台——库存。用户是内部支持人员：工单、工作日志、解决方案在这里生产与存放，不上架给客户看。

## 结构

```
src/studio/       # 内部工作台（Flutter Web：问答 / 工单 / 知识库）
src/site/         # 对外展示站（React + Vite：讲清「问题 → 解决方案」）
src/lite/         # 内部轻端（React + Vite：工单清单 + 日志四栏位）
src/cli/          # 命令行（Rust：version / whoami / ticket / faqs / blueprint）
src/provider/     # 服务端（Go 单二进制 + FC 3.0：/healthz、/version、/me、/tickets*、/faqs*、/blueprint*）
docs/user-guide/  # 使用方式
docs/dev-guide/   # 开发原则与路线
manifests/mcp/    # WorkBuddy 连接器资产包（MCP + token；工具对照 provider 路由）
docs/README.md                   # 文档站首页与入口导航
docs/myst.yml                    # MyST 文档站配置
docs/api-references/provider.md  # 服务端接口参考（含 FAQ 领域模型与服务蓝图）
docs/api-references/cli.md       # 命令行参考（骨架命令、共享凭据与三板块命令面）
pyproject.toml                   # 根 Python 工程与 pytest 配置
tests/                           # pytest 端到端测试（studio / lite / cli ↔ provider）
```

## 端位

| 端位 | 目录 | 发布 | 出口 |
|---|---|---|---|
| site | `src/site` | `site/v*` | `https://support.cloud.quanttide.com` |
| lite | `src/lite` | `lite/v*` | `https://lite.support.cloud.quanttide.com`（内部轻端） |
| studio | `src/studio` | `studio/v*` | `https://studio.support.cloud.quanttide.com`（Flutter Web 内部工作台） |
| cli | `src/cli` | `cli/v*` | 命令行 `qtcloud-support` |
| provider | `src/provider` | `provider/v*` | `https://api.quanttide.com/qtcloud-support` |

provider 三板块数据面（工单与工作日志、问答、服务蓝图）已进入 beta（`provider/v0.1.0-beta.1`）；cli 三板块命令面（`ticket`、`faqs`、`blueprint`）同步进入 beta（`cli/v0.1.0-beta.1`）。

## 发布

按 scope 打 tag 触发对应流水线：

| tag | 工作流 | 桶 / CDN / 出口 |
|---|---|---|
| `site/*` | `deploy-site.yml` | `qtcloud-support-site` / `support.cloud.quanttide.com` |
| `lite/*` | `deploy-lite.yml` | `qtcloud-support-lite` / `lite.support.cloud.quanttide.com` |
| `studio/*` | `deploy-studio.yml` | `qtcloud-support-studio` / `studio.support.cloud.quanttide.com`（整站 no-cache，状态键 `qtcloud-support/studio.tfstate`） |
| `provider/*` | `deploy-provider.yml` | 镜像 `qtcloud-support-provider` → FC 函数 `qtcloud-support-prod`（状态键 `qtcloud-support/provider.tfstate`） |
| `cli/*` | `release-cli.yml` | GitHub Release 三平台二进制 + crates.io `qtcloud-support-cli` |
| `docs/*` | `deploy-docs.yml` | `qtcloud-support-docs` / `docs.support.cloud.quanttide.com` |

版本号由用户定；IaC 见 `manifests/terraform/`。

## 文档站

`docs/` 用 MyST Markdown 写，推 `docs/v<版本>` 触发 `deploy-docs.yml`：构建 MyST HTML → terraform 只 apply docs 资源（桶、CDN、DNS）→ 上传 OSS → 刷新 CDN；线上 [docs.support.cloud.quanttide.com](https://docs.support.cloud.quanttide.com)。首次部署只建桶 / CDN / DNS，单域名证书绑定 CDN 后再单独 apply `https_force`。

## 端到端测试

`pyproject.toml` 与 `tests/` 在仓根用 pytest 串起 studio / lite / cli 与 provider 的对接：本地起同源网关（`/qtcloud-support/*` 转发 provider、`/qtcloud-auth/*` 转发身份云 stub），编译真实 Go provider（`file` 驱动）与 Rust CLI 二进制，每个测试用独立 store，不碰线上网关、真实桶与凭据。

```bash
uv sync --no-install-project && uv run pytest -q
# 或已装 pytest / requests 时直接
pytest -q
```

覆盖 provider 主链（骨架回查、工单闭环与日志只增不改、FAQ 快慢路、蓝图派生、本地 file 驱动完整链）、CLI 的 `version`／`whoami` 与 `ticket`→`faqs`→`blueprint` 三板块命令链，以及 studio / lite 种子与 provider 响应的逐字段一致性；`-m contract` 可只跑端位契约组。

## 版本规划

预发布晋级（alpha → beta → rc → 正式版）的四段判据与待办见 [`TODO.md`](TODO.md)；每个端位的正式版计划见各端位的 `ROADMAP.md`（`src/{provider,cli,lite,site,studio}/ROADMAP.md`）。

## 关联仓库

- `qtsupport`（原对外门户/货架）：2026-12 下线，仓库已归档到 [quanttide-archive/qtsupport](https://github.com/quanttide-archive/qtsupport)。对外提交与取用改经本仓 provider 接口（`https://api.quanttide.com/qtcloud-support`），不另立面向客户的门户
