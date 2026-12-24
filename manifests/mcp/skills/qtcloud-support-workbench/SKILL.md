---
name: qtcloud-support-workbench
description: 在量潮客户支持云（qtcloud-support）内部工作台处理工单与工作日志、整理并上架问答（FAQ）、维护服务蓝图与能力缺口。触发场景：用户提到量潮客户支持云、提工单、应答工单、工作日志、收格、工单确认、问答、FAQ、上架问答、服务蓝图、客户阶段、泳道、能力缺口。
---

# 量潮客户支持云 · 客户支持工作台

量潮客户支持云是内部支持工作台，数据面只有三个资源：`tickets`（工单与工作日志）、`faqs`（去重后的问答条目）、`blueprint`（服务蓝图：阶段、泳道、节点、关系、缺口）。用户是内部支持人员；工单由外部系统直接提交，内部也可代填（`submitted_by` 是代填权限，不是另一个入口）。

本连接器只做数据面读写，不提供门户站、客户自助界面、评分/留言/追问、全文检索与租户/配额；这些不在 provider 接口里，不要向用户承诺或编造调用。

## 工具总览

### 骨架与身份

| 工具 | 用途 | 对应接口 | 关键返回 |
|---|---|---|---|
| `get_me` | 当前登录人 | `GET /me` | 身份云账号信息（`sub`、`username` 等）；有效令牌才 200 |
| `get_version` | 服务版本 | `GET /version` | `{"version":"..."}` |

### 工单与工作日志

| 工具 | 用途 | 对应接口 | 关键返回 |
|---|---|---|---|
| `list_tickets` | 工单清单 | `GET /tickets` | 工单数组（含 `done`）；`?status=`/`?outcome=`/`?limit=` |
| `submit_ticket` | 提交工单 | `POST /tickets` | 新工单（服务端发 `no`，`status=待应答`） |
| `get_ticket` | 单张工单与日志 | `GET /tickets/{no}` | `tickets` 字段 + `logs[]`（按 `seq` 升序） |
| `append_ticket_log` | 追加工作日志 | `POST /tickets/{no}/logs` | 新日志（`seq`、`asked`、`answered`、`basis`、`confirmed`） |
| `close_ticket` | 收格定结局 | `POST /tickets/{no}/close` | 工单 `status=已结束`、`outcome` |
| `confirm_ticket` | 客户确认 | `POST /tickets/{no}/confirm` | 最新日志 `confirmed=true`、`outcome=已确认` |
| `decline_ticket` | 客户不用了 | `POST /tickets/{no}/decline` | `outcome=客户不回` |

### 总结问答（FAQ）

| 工具 | 用途 | 对应接口 | 关键返回 |
|---|---|---|---|
| `list_faqs` | 问答列举 | `GET /faqs` | 默认只在位且已上架；`?include=all`（需 Bearer）看未上架/未确认 |
| `get_faq` | 单条问答 | `GET /faqs/{slug}` | 在位版本 + `conditions` + `sources`（无历史版本） |
| `create_faq` | 快路入档 | `POST /faqs` | `confidence=未确认`、`published=false`、`version=1` |
| `update_faq` | 修订顶替 | `PUT /faqs/{slug}` | 新版本 `version+1`；旧版退位 |
| `promote_faq` | 慢路提炼 | `POST /faqs/{slug}/promote` | `confidence=已确认`，`sources` 合并 |
| `publish_faq` | 上架 | `POST /faqs/{slug}/publish` | `published=true`、`published_at` |
| `unpublish_faq` | 撤下 | `POST /faqs/{slug}/unpublish` | `published=false` |

### 服务蓝图 · 读

| 工具 | 用途 | 对应接口 | 关键返回 |
|---|---|---|---|
| `get_blueprint` | 全景蓝图 | `GET /blueprint` | `stages`/`lanes`/`nodes`/`relations`/`gaps`；`?view=journey\|service`、`?stage=`、`?lane=` |
| `get_blueprint_missing` | 未闭环缺口 | `GET /blueprint/missing` | `gaps[]`（`status=open`）；`?lane=knowledge\|process` 或泳道名 |
| `get_blueprint_stage` | 单阶段切片 | `GET /blueprint/stages/{stage}` | `by_lane`、`nodes`、`faqs`、`tickets`、`ticket_count` |
| `get_blueprint_node` | 单节点视图 | `GET /blueprint/nodes/{node}` | 坐标、`links`、`faqs`、`tickets`、`gaps`（`node` 含 `/`） |

### 服务蓝图 · 维护

| 工具 | 用途 | 对应接口 | 关键返回 |
|---|---|---|---|
| `create_blueprint_stage` | 新建阶段 | `POST /blueprint/stages` | `Stage`（`stage`、`title`、`order`） |
| `update_blueprint_stage` | 改阶段 | `PUT /blueprint/stages/{stage}` | `Stage`（`title`/`order`） |
| `move_blueprint_stage` | 阶段调序 | `POST /blueprint/stages/{stage}/move` | `Stage`（`order` 从 1 起，其余顺移） |
| `create_blueprint_node` | 新建节点 | `POST /blueprint/nodes` | `Node`（`node` 为 `<stage>/<slug>`） |
| `update_blueprint_node` | 改节点 | `PUT /blueprint/nodes/{node}` | `Node`（可改 `lane`/`links`） |
| `delete_blueprint_node` | 删节点 | `DELETE /blueprint/nodes/{node}` | 204 |
| `link_blueprint_node_faq` | 挂载问答 | `POST /blueprint/nodes/{node}/link` | `Node`（body `slug`）；仅 `frontstage`/`backstage` |
| `unlink_blueprint_node_faq` | 解挂问答 | `DELETE /blueprint/nodes/{node}/link/{slug}` | `Node` |
| `create_blueprint_relation` | 新建关系 | `POST /blueprint/relations` | `Relation`（`id`、`type`、`from`、`to`） |
| `delete_blueprint_relation` | 删关系 | `DELETE /blueprint/relations/{id}` | 204 |
| `create_blueprint_gap` | 新建缺口 | `POST /blueprint/gaps` | `Gap`（`id`、`status=open`） |
| `resolve_blueprint_gap` | 缺口闭环 | `POST /blueprint/gaps/{id}/resolve` | `Gap`（`status=resolved`） |
| `reopen_blueprint_gap` | 缺口重开 | `POST /blueprint/gaps/{id}/reopen` | `Gap`（`status=open`） |

## 推荐工作流

1. **一张工单走完闭环**：`submit_ticket`（`title`、`customer`）→ `append_ticket_log`（`asked` / `answered` / `basis`）→ 客户确认走 `confirm_ticket`，客户不用了走 `decline_ticket` → 收格走 `close_ticket`（四格之一）。办完看 `done`：至少一条 `confirmed=true` 的日志才算办完。
2. **查工单**：清单用 `list_tickets`（`?status` / `?outcome` / `?limit`），单张用 `get_ticket`（带日志）。工单与日志不公开，所有工单工具都带令牌。
3. **问答入档与上架**：散在渠道的原始问答走 `create_faq`（快路，未确认）→ 有客户确认的工单日志时用 `promote_faq`（慢路，`sources` 至少一条 `type=工单日志`）→ 需要改正文用 `update_faq` → `publish_faq` 上架，`unpublish_faq` 撤下；`list_faqs` 默认只出在位且已上架，`include=all` 才看未上架/未确认。
4. **蓝图维护**：先 `get_blueprint`（`view=journey|service`，可按 `stage`/`lane` 过滤）或 `get_blueprint_missing` 看缺口 → 阶段用 `*_blueprint_stage`，节点用 `*_blueprint_node`，问答挂载用 `link/unlink_blueprint_node_faq`，关系用 `*_blueprint_relation`，缺口用 `*_blueprint_gap`。

## 硬规则

- **工作日志只增不改**：`append_ticket_log` 是唯一写口，没有改/删日志的路由；更正只能追加新记录并用 `corrects` 指向被更正那条的 `seq`。不要承诺或尝试编辑/删除已有日志。
- **四格结局平权**：`已确认` / `超时` / `客户不回` / `转出` 四个入口同权重，接口无「失败」语义、不设权重字段；不要把某一格当失败，也不要自行给结局排序。
- **办完 ⇔ 有一份经确认的日志**：`confirm_ticket` 把最新一条日志置 `confirmed=true`，`done` 才为 true；`close_ticket` 定 `outcome` 与 `status=已结束`，本身不确认日志。没有日志时 `confirm_ticket` 报 400，先补日志。
- **客户只有两个动作**：`confirm_ticket`（确认）与 `decline_ticket`（不用了；服务端把 `outcome` 记为 `客户不回`）。不设评分、留言、追问，不传第三个客户动作。
- **工单号不自己编**：`no` 形如 `2026-09-01#1`，只用服务端返回的号；路径里 `#` 由 MCP 适配层按 `%23` 编码。单张工单/日志接口遇到不合规 `no` 直接 400。
- **代填才带 `submitted_by`**：外部系统与内部代填同入口；请求不另带身份字段，操作者由服务端从令牌 `sub`/`username` 取（带 `submitted_by` 时 `actor` 记代填人）。不要把 `submitted_by` 当登录身份。
- **FAQ 一问一条、只有一份在位**：`slug` 仅允许 `[a-z0-9][a-z0-9-]*`，由调用方给出；同 `slug` 仍在位时 `create_faq` 409，修订走 `update_faq`（PUT 整份替换，旧版退位、`version+1`，`confidence`/`published`/`usage_count`/`blueprint_node` 不由 PUT 改）。不给历史版本读口，`get_faq` 只返回在位版本。
- **`conditions` 是适用条件分叉**：默认答案放 `answer`，条件命中时按 `conditions[].answer` 覆盖；条件之间不排序、不设优先级，多条命中是「需要人工修订」的信号，不是自动取第一条。
- **两路入档不混**：`create_faq` 是快路（`未确认`）；`promote_faq` 是慢路（`已确认`），`sources` 必须至少含一条 `type=工单日志`，`ref` 写工单号（如 `2026-09-01#1`），否则 400。`promote` 可同时改 `question`/`answer`/`basis`/`conditions`，缺省不动原值，并合并来源。
- **上架与确认分开**：`publish_faq`/`unpublish_faq` 只改 `published`（上架落 `published_at`）；`confidence` 只由入档路径与 `promote` 决定。`usage_count` 由系统埋点自增，没有写入接口。
- **蓝图坐标与泳道固定**：四条泳道固定 `customer` / `frontstage` / `backstage` / `support`，可见线在前台（`frontstage`）与后台（`backstage`）之间；FAQ 只能挂 `frontstage`/`backstage`；缺口只能落 `backstage`/`support`，`kind` 只能是 `知识`/`流程`/`人`。
- **蓝图 id 规则**：`stage` 为 `[a-z][a-z0-9-]*`；`node` 为 `<stage>/<slug>` 且 `stage` 必须与前缀一致；`relation` 两端可为阶段 id 或节点 id，`type` 只有 `hierarchy`（层级）与 `sequence`（时序）两类；`relation`/`gap` 的 id 由服务端发号。`move_blueprint_stage` 的 `order` 从 1 起，其余阶段顺移重排。
- **缺口过滤值用枚举**：`get_blueprint_missing` 的 `lane` 取 `knowledge`（知识缺口）或 `process`（流程缺口），也可传四条泳道之一；不要传中文 `知识`/`流程`。`resolve`/`reopen` 是状态流转，不是删除。
- **蓝图与问答是读时聚合**：`get_blueprint*` 从骨架 + FAQ + 工单读时聚合，不另落副本；对外只出在位且已上架的 FAQ，带 `Authorization` 头为内部视角（含未上架/未确认）。连接器始终带令牌，因此读蓝图看到的是内部视角，不要把未上架条目当公开数据引用。
- **身份与错误码**：`auth_mode=token`，令牌由 qtcloud-auth 签发（`qtpat_` 前缀），以 `Authorization: Bearer` 转发。写面、`get_me`、`list_tickets`/`get_ticket` 与 `list_faqs?include=all` 回查身份云；`GET /faqs` 默认口径、`get_faq` 与蓝图读面不校验令牌真假（蓝图带 `Authorization` 头即内部视角）。401 分三码：`token_revoked`（已撤销）、`token_expired`（已过期）→ 账号中心「访问令牌」页重建令牌；`authorization_required`（未带或无效）→ 先建令牌再试；502 `auth_upstream_unavailable` 是身份云故障，稍后重试。
- **409 不是可重试错误**：同 `no` 重复提交、同 `slug` 在位又新建同名、阶段/节点已存在——先读回再改参数或走修订接口，不要重复提交。400 `invalid_argument` 是字段/枚举/格式不符；404 `not_found` 是对象不存在或日志改/删路径（本就不提供）。
