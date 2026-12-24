# qtcloud-support provider API 参考

| 项 | 内容 |
|---|---|
| 文档版本 | v0.1（草案） |
| 对应实现 | `src/provider`（Go 单二进制 + FC 3.0） |
| API 类型 | REST 风格资源读写口，路径直挂资源、不带 `/api/v1` 前缀 |
| 存储基座 | 对象存储（桶 `qtcloud-support-provider`，私有） |
| 状态 | **已实现**：`/healthz`、`/version`、`/me`（`provider/v0.1.0-alpha.1`）。**草案，未实现**：本文件第 4～6 节的全部业务端点（工单 `/tickets*`、问答 `/faqs*`、全景图 `/atlas*`）——它们写进了 `src/provider/ROADMAP.md` 的 `0.1.0` 正式版范围 |

---

## 1. 定位

**这是唯一的数据面与提交面。** 工单由外部系统直接调接口提交，内部也可代外部提交（代填是权限，不是另一个端位）；不另立面向客户的门户站（原 `qtsupport` 已下线归档）。

资源名只有三个：`tickets`（工单与它的工作日志）、`faqs`（去重后的问答条目）、`atlas`（问答拼成的结构）。

| REST 资源 | 对象存储对象 |
|---|---|
| `tickets` | `tickets/<年-月>/<no>.json` |
| 工作日志 | `tickets/<年-月>/<no>/logs/<序号>.json`（只增不改） |
| `faqs` | `faqs/<slug>.json`（在位版本）＋ `faqs/<slug>.retired/<序号>.json`（退位旧版） |
| `atlas` | `atlas/index.json`（分组、节点、关系由在位的已上架 FAQ 派生，本对象只存人工维护的分组与关系） |

---

## 2. 基础约定

### 2.1 Base URL

```text
https://api.quanttide.com/qtcloud-support
```

### 2.2 编码与时间

- 请求/响应体：`application/json; charset=utf-8`；
- 时间：ISO 8601 UTC，如 `2026-12-24T10:00:00Z`；
- 工单号 `no`：`<年-月-日>#<当日序>`，如 `2026-09-01#1`；
- `slug`（FAQ 标识）：仅允许 `[a-z0-9][a-z0-9-]*`，由服务端从标题取（取法待定，见第 8 节）；
- `客户代号` `customer`：脱敏代号（如 `客户 H`），不写真名、不写联系方式；
- 结局 `outcome`：枚举 `已确认` / `超时` / `客户不回` / `转出`，**四格平权**（接口层不存在「失败」语义，不设权重字段）。

### 2.3 认证

| 面 | 口径 |
|---|---|
| `GET /healthz`、`GET /version` | 公开、免鉴权 |
| `GET /me` | 透传 `Authorization` 回查身份云 `/userinfo` |
| 读面（`GET /tickets*`、`GET /faqs*`、`GET /atlas*`） | 公开：对外只返回**在位且已上架**的 FAQ 与全景图；工单与日志不公开 |
| 写面（本文件所有 `POST`/`PUT`） | 必须 `Authorization: Bearer ***`，服务端回查身份云；失败一律按身份云码表回 401（`authorization_required` / `token_revoked` / `token_expired`，带 `WWW-Authenticate`）或 502（`auth_upstream_unavailable`） |

不自建登录、不发令牌、不自建用户表；身份判定不本地化，不缓存。

### 2.4 错误响应

统一形状：

```json
{ "error": { "code": "not_found", "message": "工单不存在" } }
```

| 状态码 | code | 何时 |
|---|---|---|
| 400 | `invalid_argument` | 字段缺失、枚举越界、格式不符（如 `no` 或 `slug` 不合规） |
| 401 | `authorization_required` / `token_revoked` / `token_expired` | 写面无令牌或令牌失效 |
| 404 | `not_found` | 工单、FAQ、全景图节点不存在；或日志的改/删路径（一律 404，不提供） |
| 409 | `conflict` | 同 `no` 重复提交；`slug` 未退位又新建同名 |
| 502 | `auth_upstream_unavailable` | 身份云不可达或回包无 `sub` |

---

## 3. 已实现的端点

| 方法与路径 | 返回 |
|---|---|
| `GET /healthz` | 200，纯文本 `ok` |
| `GET /version` | 200，`{"version":"<版本>"}`，与 tag 逐字相同 |
| `GET /me` | 带令牌 200 返回身份云账号信息；无令牌 401 |

---

## 4. 板块一 工单（草案，未实现）

状态流转：`待应答` → `已应答` → `送确认` → 四格结局之一。**办完 ⇔ 有一份经客户确认的工作日志**；未确认的登记，不计完成。

| 方法与路径 | 作用 |
|---|---|
| `POST /tickets` | 提交工单。外部系统与内部代填同入口；代填时带 `submitted_by`，落 `actor` 字段 |
| `GET /tickets` | 清单，可 `?status=`、`?outcome=`、`?limit=` 过滤（内部视角；不对外公开） |
| `GET /tickets/{no}` | 单张工单 + 它的日志（按序号升序） |
| `POST /tickets/{no}/logs` | 追加一条工作日志（四栏位） |
| `POST /tickets/{no}/close` | 收格：定 `outcome` |
| `POST /tickets/{no}/confirm` | 客户动作一：确认（把该工单的日志从「未确认」转成「已背书」） |
| `POST /tickets/{no}/decline` | 客户动作二：不用了（不设第三、第四个客户动作，不设评分/留言/追问） |

**工单模型**

```json
{
  "no": "2026-09-01#1",
  "title": "代金券怎么用、怎么挣",
  "customer": "客户 H",
  "status": "已应答",
  "outcome": null,
  "submitted_by": null,
  "created_at": "2026-09-01T02:10:00Z",
  "updated_at": "2026-09-01T03:00:00Z"
}
```

**工作日志模型（只增不改）**

```json
{
  "seq": 1,
  "asked": "收到券后问两件事：券怎么用、能否直接指定对接人。",
  "answered": "券在下单时抵扣；对接人由平台指派。",
  "basis": "查了 data/profile 的「代金券」条目与当期政策。",
  "outcome": "已确认",
  "confirmed": true,
  "at": "2026-09-01T03:00:00Z",
  "actor": "内部-01"
}
```

字段名沿用 `data/journal` 的四栏位措辞，**导出即成档，不发明第二套字段名**。更正只能追加新记录并用 `corrects` 指向被更正那条的 `seq`；服务端不给日志开 `PUT` / `DELETE`（请求到这两个路径回 404）。

---

## 5. 板块二 问答 `/faqs/`（草案，未实现）

**FAQ 领域模型**：一个问题一条，带适用条件；快照式只留一份在位；进档案两条路（慢路带客户背书、快路标未确认）；对外只取用在位且已上架的。

| 方法与路径 | 作用 |
|---|---|
| `GET /faqs` | 列举。对外口径默认只返回**在位且已上架**的；带令牌可 `?include=all` 看未上架与未确认 |
| `GET /faqs/{slug}` | 单条：在位版本 + 适用条件 + 来源（不返回退位旧版，不给「挑历史版本」的读口） |
| `POST /faqs` | **快路**：散在渠道的原始问答分析去重后入档，`confidence` = `未确认` |
| `PUT /faqs/{slug}` | 修订：写入即新记录顶替，旧版退位到 `faqs/<slug>.retired/<序号>.json`；正文按整份替换 |
| `POST /faqs/{slug}/promote` | **慢路**：由客户确认过的工单日志提炼，`confidence` 转 `已确认`（带背书与 `sources`） |
| `POST /faqs/{slug}/publish` | 上架（进对外取用口径） |
| `POST /faqs/{slug}/unpublish` | 撤下 |

**FAQ 模型**

```json
{
  "slug": "voucher-how-to-use",
  "question": "代金券怎么用、怎么挣？",
  "answer": "下单时抵扣；获得路径见当期政策。",
  "conditions": [
    { "when": "券由课题方向发放", "answer": "可在下单时抵扣，不指定对接人。" },
    { "when": "券由活动发放", "answer": "仅限指定服务，规则见活动说明。" }
  ],
  "basis": "由工单 2026-09-01#1 确认过的日志提炼。",
  "sources": [
    { "type": "工单日志", "ref": "2026-09-01#1", "at": "2026-09-01T03:00:00Z" }
  ],
  "confidence": "已确认",
  "status": "在位",
  "version": 3,
  "published": true,
  "published_at": "2026-09-02T01:00:00Z",
  "usage_count": 12,
  "atlas_node": "billing/voucher"
}
```

字段口径：

- `question` / `answer` / `basis` 与日志四栏位同形（问了什么 / 答了什么 / 依据），不另起一套字段名；
- `conditions` 是**适用条件分叉**：同一问题在不同客户环境下解法不同是常态，默认答案放 `answer`，条件命中时按 `conditions` 覆盖；条件之间不排序、不设优先级（命中多条时应视为需要人工修订的信号，由修订拆题）；
- `confidence` 两值：`未确认`（快路入档）、`已确认`（慢路提炼，或由确认过的日志背书后 `promote`）；
- `status` 两值：`在位` / `退位`，`version` 递增，**任何时刻只有一份在位**；
- `published` 由 `publish` / `unpublish` 决定；对外 `GET /faqs` 只看 `status=在位 且 published=true`；
- `usage_count` 由系统埋点自增，**没有写入接口**（能数的不留人肉）。

---

## 6. 板块三 全景图 `/atlas`（草案，未实现）

把在位的已上架 FAQ 拼成结构：分组、节点、节点间关系、缺口（被提到但还没有条目的问题）。**整图只读**：编辑走各 `faqs` 自己的写口。

| 方法与路径 | 作用 |
|---|---|
| `GET /atlas` | 结构：`groups[]`（分组）、`nodes[]`（问答节点，指向 `slug`）、`relations[]`（上下位关系）、`gaps[]`（缺口） |
| `GET /atlas/missing` | 只要缺口清单，给「下一条该写哪条 FAQ」做依据 |

```json
{
  "groups": [ { "key": "billing", "title": "计费与券" } ],
  "nodes": [ { "slug": "voucher-how-to-use", "group": "billing", "parent": null } ],
  "relations": [ { "from": "billing/voucher", "to": "billing/voucher-how-to-use", "type": "上位" } ],
  "gaps": [ { "question": "发票怎么开", "mention": 7, "atlas_node": "billing/invoice" } ]
}
```

---

## 7. 不走这个数据面的东西

- 不做门户站与客户自助界面（界面在 `src/studio`，对外经接口）；
- 不做评分、留言、追问（客户只有确认 / 不用了两个动作）；
- 不做全文检索与排序、不做批量事务；
- 不做租户鉴权与配额、不引第二套存储。

---

## 8. 待定（写进 ROADMAP 的待定项）

1. `slug` 从中文标题的取法（音译、翻译还是序号）与同题合并的判据；
2. 全景图关系是否只做「上位 / 下位」两级（现按两级写）；
3. `GET /tickets` 的过滤参数集（`status` / `outcome` / 时间范围 / 客户），以及是否对外暴露工单读面（现定为不公开）；
4. `conditions` 多条命中时的处置（现定为「需要人工修订」的信号，不设优先级）。
