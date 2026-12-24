# 量潮客户支持云 · WorkBuddy 连接器

qtcloud-support 接入 WorkBuddy 的连接器资产包，按开放平台 MCP + `token` 认证方案写。工具一一对应 `src/provider` 的路由（工单、问答、服务蓝图与骨架），未新增语义；`/healthz` 只做存活检查，不作工具暴露。

| 文件 | 内容 |
|:--|:--|
| `connector-meta.json` | 目录元数据：名称、描述、示例、`source`、`auth_mode` |
| `mcp.json` | 远程 MCP 连接参数，`Authorization: Bearer ${QTCLOUD_SUPPORT_TOKEN}` 注入 |
| `token-schema.json` | 用户填令牌的表单 |
| `icon.svg` | 图标（占位，替换为正式标识） |
| `skills/qtcloud-support-workbench/SKILL.md` | 教 Agent 走工单闭环、问答入档与上架、蓝图维护，含硬规则 |

## 工具与后端

工具按 provider 现行路由写（`provider/v0.1.0-alpha.2`，正本见 `docs/api-references/provider.md`）：

| 工具 | 路由 | 说明 |
|:--|:--|:--|
| `get_me` | `GET /me` | 当前登录人，转发身份云 `/userinfo`；需 Bearer |
| `get_version` | `GET /version` | 服务版本 |
| `list_tickets` | `GET /tickets` | 工单清单，`?status=`、`?outcome=`、`?limit=` 过滤；需 Bearer |
| `submit_ticket` | `POST /tickets` | 提交工单（`title`、`customer`，代填带 `submitted_by`） |
| `get_ticket` | `GET /tickets/{no}` | 单张工单 + 日志（按 `seq` 升序）；需 Bearer |
| `append_ticket_log` | `POST /tickets/{no}/logs` | 追加工作日志（四栏位），只增不改 |
| `close_ticket` | `POST /tickets/{no}/close` | 收格：定 `outcome`（四格之一） |
| `confirm_ticket` | `POST /tickets/{no}/confirm` | 客户确认：最新日志 `confirmed=true`，`outcome=已确认` |
| `decline_ticket` | `POST /tickets/{no}/decline` | 客户不用了：`outcome=客户不回` |
| `list_faqs` | `GET /faqs` | 默认只出在位且已上架；`?include=all`（需 Bearer）看未上架/未确认 |
| `get_faq` | `GET /faqs/{slug}` | 单条在位版本（无历史版本读口） |
| `create_faq` | `POST /faqs` | 快路入档：`confidence=未确认`、`published=false` |
| `update_faq` | `PUT /faqs/{slug}` | 修订：整份顶替，旧版退位、`version+1` |
| `promote_faq` | `POST /faqs/{slug}/promote` | 慢路：`sources` 含 `type=工单日志`，`confidence` 转 `已确认` |
| `publish_faq` | `POST /faqs/{slug}/publish` | 上架 |
| `unpublish_faq` | `POST /faqs/{slug}/unpublish` | 撤下 |
| `get_blueprint` | `GET /blueprint` | 全景蓝图；`?view=journey\|service`、`?stage=`、`?lane=` |
| `get_blueprint_missing` | `GET /blueprint/missing` | 未闭环缺口；`?lane=knowledge\|process` 或泳道名 |
| `get_blueprint_stage` | `GET /blueprint/stages/{stage}` | 单阶段切片：四泳道 + 挂载 FAQ + 关联工单量 |
| `get_blueprint_node` | `GET /blueprint/nodes/{node}` | 单节点坐标、挂载 FAQ、关联工单与缺口（`node` 含 `/`） |
| `create_blueprint_stage` | `POST /blueprint/stages` | 新建阶段（`stage`、`title`、`order`） |
| `update_blueprint_stage` | `PUT /blueprint/stages/{stage}` | 改阶段 `title`/`order` |
| `move_blueprint_stage` | `POST /blueprint/stages/{stage}/move` | 调序（`order` 从 1 起） |
| `create_blueprint_node` | `POST /blueprint/nodes` | 新建节点（`node` 为 `<stage>/<slug>`） |
| `update_blueprint_node` | `PUT /blueprint/nodes/{node}` | 改节点 `lane`/`links`（`stage` 须与前缀一致） |
| `delete_blueprint_node` | `DELETE /blueprint/nodes/{node}` | 删节点 |
| `link_blueprint_node_faq` | `POST /blueprint/nodes/{node}/link` | 挂载问答（body `slug`）；仅 `frontstage`/`backstage` |
| `unlink_blueprint_node_faq` | `DELETE /blueprint/nodes/{node}/link/{slug}` | 解挂问答 |
| `create_blueprint_relation` | `POST /blueprint/relations` | 新建关系（`type`：`hierarchy` / `sequence`） |
| `delete_blueprint_relation` | `DELETE /blueprint/relations/{id}` | 删关系 |
| `create_blueprint_gap` | `POST /blueprint/gaps` | 新建缺口（`lane`：`backstage`/`support`，`kind`：`知识`/`流程`/`人`） |
| `resolve_blueprint_gap` | `POST /blueprint/gaps/{id}/resolve` | 缺口闭环 |
| `reopen_blueprint_gap` | `POST /blueprint/gaps/{id}/reopen` | 缺口重开 |

## 认证

`auth_mode` 取 `token`。令牌由 qtcloud-auth 签发，申请入口是账号中心的「访问令牌」页（`https://lite.auth.cloud.quanttide.com/`，`qtpat_` 前缀长期令牌，撤销即时生效）。

provider 侧校验口径（以 `src/provider` HEAD 为准）：

| HTTP | `error` | 含义 | 给用户的指引 |
|:--|:--|:--|:--|
| 401 | `authorization_required` | 未带或无效 | 先去账号中心建令牌 |
| 401 | `token_revoked` | 已撤销 | 重建令牌 |
| 401 | `token_expired` | 已过期 | 重建令牌 |
| 502 | `auth_upstream_unavailable` | 身份云故障，不放行 | 稍后重试 |

- 写面（`POST`/`PUT`/`DELETE`，含蓝图维护）、`GET /me`、`GET /tickets*`、`GET /faqs?include=all` 回查身份云 `/userinfo`，失败按 toolkit 码表回 401/502；
- `GET /faqs` 默认口径、`GET /faqs/{slug}`、`GET /blueprint*` 不校验令牌真假；蓝图读面只按**是否带 `Authorization` 头**切换内部视角（带则含未上架/未确认的 FAQ）。连接器始终带令牌，因此蓝图读面拿到的是内部视角；
- `GET /healthz`、`GET /version` 公开。

`/tickets*` 读面也要 Bearer（工单与日志不公开）。不选 `server-side` OAuth：qtcloud-auth 没有面向本连接器的 OAuth 授权端点，PAT 是现成可用的授权形态。

## 提交前待补

- **MCP Server**：provider 是普通 HTTP JSON 接口，不是 MCP。需要一个协议适配层把上表工具映射成 MCP 工具、原样转发 `Authorization`（校验已在 provider 侧，MCP Server 不重复做、不缓存），部署到 HTTPS 主机；
- **主机地址**：`mcp.json` 的 `url` 已按网关预定填 `https://api.quanttide.com/qtcloud-support/mcp`（占位符过不了平台的 URL 合法性校验），该端点当前 404——MCP Server 部署上线前，审核与端侧连不上；
- **网关路由**：`api.quanttide.com` 的 `/qtcloud-support/*` 按网关登记表配置，适配层加 `/mcp` 后要在网关登记表补一行并重跑，`/qtcloud-support/mcp` 才可达；
- **图标**：现为占位图，换成正式标识；
- **版本字段**：`version` 暂填 `0.1.0`（连接器资产包首版），`minWorkbuddyVersion` 与 `visible_in` 未填，定稿时补；本连接器面向内部支持人员，若只走企业内可见，发审时补 `visible_in`。

## 提交路径

发布管理 → 连接器 → 创建：上传 zip（资产包目录打包，README/CHANGELOG 不入包；`PACKAGING.json` 由官方工具生成，不手写）→ `token` 型连接器跳过连接自测 → 确认信息并补服务类目 → 提交审核。审核通过后转「待发布」，点发布才上架；上线后任何改动递增 `version` 重新提审。
