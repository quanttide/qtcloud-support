# 量潮客户支持云（qtcloud-support）

量潮客户支持领域的内部工作台——库存。用户是内部支持人员：工单、工作日志、解决方案在这里生产与存放，不上架给客户看。

## 结构

```
src/studio/       # 内部工作台（Flutter Web：问答 / 工单 / 知识库）
src/site/         # 对外展示站（React + Vite：讲清「问题 → 解决方案」）
src/lite/         # 内部轻端（React + Vite：工单清单 + 日志四栏位）
src/cli/          # 命令行（Rust：version / whoami）
src/provider/     # 服务端（Go 单二进制 + FC 3.0：/healthz、/version、/me）
docs/user-guide/  # 使用方式
docs/dev-guide/   # 开发原则与路线
manifests/mcp/    # WorkBuddy 连接器资产包（MCP + token；工具对照 provider 路由）
docs/api-references/provider.md  # 服务端接口参考（含 FAQ 领域模型与服务蓝图）
```

## 端位

| 端位 | 目录 | 发布 | 出口 |
|---|---|---|---|
| site | `src/site` | `site/v*` | `https://support.cloud.quanttide.com` |
| lite | `src/lite` | `lite/v*` | `https://lite.support.cloud.quanttide.com`（内部轻端） |
| studio | `src/studio` | `studio/v*` | Flutter Web 内部工作台（构建产物未上线） |
| cli | `src/cli` | `cli/v*` | 命令行 `qtcloud-support` |
| provider | `src/provider` | `provider/v*` | `https://api.quanttide.com/qtcloud-support` |

provider 与 cli 本版只立骨架：服务端只有 `/healthz`、`/version`、`/me`（身份回查经身份云），命令行只有 `version`、`whoami`；业务数据面（工单、工作日志、解决方案）下一版才开。

## 发布

按 scope 打 tag 触发对应流水线：

| tag | 工作流 | 桶 / CDN / 出口 |
|---|---|---|
| `site/*` | `deploy-site.yml` | `qtcloud-support-site` / `support.cloud.quanttide.com` |
| `lite/*` | `deploy-lite.yml` | `qtcloud-support-lite` / `lite.support.cloud.quanttide.com` |
| `provider/*` | `deploy-provider.yml` | 镜像 `qtcloud-support-provider` → FC 函数 `qtcloud-support-prod`（状态键 `qtcloud-support/provider.tfstate`） |
| `cli/*` | `release-cli.yml` | GitHub Release 三平台二进制 + crates.io `qtcloud-support-cli` |

版本号由用户定；IaC 见 `manifests/terraform/`。

## 版本规划

预发布晋级（alpha → beta → rc → 正式版）的四段判据与待办见 [`TODO.md`](TODO.md)；每个端位的正式版计划见各端位的 `ROADMAP.md`（`src/{provider,cli,lite,site,studio}/ROADMAP.md`）。

## 关联仓库

- `qtsupport`（原对外门户/货架）：2026-12 下线，仓库已归档到 [quanttide-archive/qtsupport](https://github.com/quanttide-archive/qtsupport)。对外提交与取用改经本仓 provider 接口（`https://api.quanttide.com/qtcloud-support`），不另立面向客户的门户
