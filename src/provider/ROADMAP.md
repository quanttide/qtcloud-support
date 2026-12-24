# ROADMAP — qtcloud-support provider

当前版本 `0.1.0-alpha.1`（首版）：只有服务骨架与身份回查（`/healthz`、`/version`、`/me`），数据桶 `qtcloud-support-provider` 已按约定建好、这一版不往里写对象。网关已登记三条端点（`https://api.quanttide.com/qtcloud-support`）。

**这个端位是唯一的数据面与提交面**：工单由外部系统直接调接口提交，内部也可代外部提交（代填是权限不是端位）；不另立面向客户的门户（原 `qtsupport` 已下线归档）。

## 本版：`0.1.0` 正式版（三个板块的数据面）

三个板块一并落到接口上，判据是「接口在、读得回、状态推得动」：

### 板块一 工单（提交 → 应答 → 状态流转）

- [ ] 提交：`POST /tickets`（外部系统与内部代填同入口，身份走身份云 Bearer；代填记 `submitted_by`，不另开端位）
- [ ] 读：`GET /tickets`（可按状态/时间过滤）、`GET /tickets/{no}`
- [ ] 应答与工作日志：`POST /tickets/{no}/logs` 追加一条日志，四栏位字段名沿用 `data/journal` 规矩（问了什么 / 答了什么 / 依据 / 结局），**只增不改**——不给日志开 UPDATE/DELETE 路由
- [ ] 状态流转：待应答 → 已应答 → 送确认 → 四格结局（已确认 / 超时 / 客户不回 / 转出）四格平权，`POST /tickets/{no}/close` 收格，`POST /tickets/{no}/confirm` 走客户两个动作（确认 / 不用了）
- [ ] 办完判据落在服务上：一张工单「办完 ⇔ 有一份经确认的日志」，未确认的登记但不计完成
- [ ] 对象键：`tickets/<年-月>/<no>.json`、`tickets/<年-月>/<no>/logs/<序>.json`（布局写进 `CONTRIBUTING.md`）

### 板块二 总结问答 `/faqs/`（原料 → FAQ 条目 → 可上架）

资源名定为 `faqs`，**FAQ 领域模型的正本在 `docs/api-references/provider.md` 第 5 节**（字段、适用条件分叉、在位/退位、上架与取用计数）；本节的交付条目按那份文档实现。

- [ ] 档案条目形状：一个问题一条，带适用条件（同题不同环境解法不同，条目内按条件分叉）、来源与置信
- [ ] 进档案两条路：`POST /faqs`（快路：散在渠道的原始问答分析去重，标未确认）、`POST /faqs/{slug}/promote`（慢路：由确认过的日志提炼，带客户背书）
- [ ] 快照式在位：`PUT /faqs/{slug}` 修订即新记录顶替、旧记录退位，只有一份在位，不给「挑历史版本」的读口
- [ ] 上架标记：`POST /faqs/{slug}/publish`（上架后可对外取用）、`GET /faqs`（对外只返回在位且已上架的）
- [ ] 取用计数由系统自动记（埋点），不开人工补录写口

### 板块三 服务蓝图 `/blueprint`（把问答按客户旅程串成施工图）

模型与端点正本在 `docs/api-references/provider.md` 第 6 节：横轴是阶段（stages），纵轴是四泳道（customer / frontstage / backstage / support，可见线划开前台上/后台下），节点挂 FAQ，缺口挂能力缺口，关系两条轴（层级边 ＋ 时序边）。

- [ ] 读接口（派生视图，只出在位且已上架的 FAQ）：`GET /blueprint`（`?stage=`、`?lane=`、`?view=journey|service`）、`GET /blueprint/missing`、`GET /blueprint/stages/{stage}`、`GET /blueprint/nodes/{node}`
- [ ] 维护接口（内部，需 Bearer）：阶段新建/改/调序，节点新建/改/删，关系新建/删（`hierarchy` 层级与 `sequence` 时序两类），问答挂载与解挂，缺口新建与 `resolve`/`reopen` 状态流转
- [ ] 骨架落对象：`blueprint/skeleton.json`、`blueprint/nodes/<node>.json`、`blueprint/relations/<id>.json`、`blueprint/gaps/<id>.json`；FAQ 与工单是读时聚合，不另落一份
- [ ] 对外只出在位且已上架的问答节点；未闭环缺口与未确认条目只对带令牌的内部视角可见

### 工程

- [ ] `file` 与 `oss` 两个驱动同形覆盖三个板块（对象键前缀制，不写死桶名）
- [ ] 身份判定的口径不变：写面要 Bearer，读面按端点既定口径；失败一律走 `identity.WriteHTTPError`
- [ ] 测试：三条链各一条端到端（提交→应答→确认→成问答→上架；快路去重；蓝图读口含缺口），加「日志不可改」「四格平权」两条守卫断言
- [ ] 版本与文档：`internal/version`、`CHANGELOG` 的 `## [provider/v<版本>]`、tag 三处同号；`docs/api-references/provider.md` 与 README 路由表同步

## 待定

- 状态机的流转是否允许「重开」（同一问题再被提出：新工单指回旧工单）
- 问答的 slug 规则（中文标题怎么取 id）与同题合并的判据
- 蓝图骨架的存储方式：现按「编辑存储」（人维护 `blueprint/skeleton.json`）；若改为从工单 + 日志 + FAQ 标签自动聚合，则砍掉全部维护接口、只留读接口加 `POST /blueprint/rebuild`

## 不做的事

- 不另立门户站或客户自助界面（界面在 `src/studio`；对外经接口）
- 不做租户鉴权、域级权限、配额与计费
- 不引第二套存储（对象存储是唯一基座）
- 不加评分、留言、追问入口（客户只有确认 / 不用了两个动作）
- 不做全文检索与排序，离线整理不放进运行时

## 验收判据

- 经网关真打一遍：提工单 → 应答 → 落日志 → 收格 → 出一份问答 → 上架 → 蓝图里读到它；每步状态码与读回内容贴出来
- 无令牌打写口一律 401 `authorization_required`；带令牌写入成功且读回一致
- 日志接口不存在改/删路径（404），四格结局四个入口同样式同权重（接口层无「失败」语义）
- `gofmt -l .` 空、`go build ./... && go vet ./... && go test ./... -count=1` 全绿
