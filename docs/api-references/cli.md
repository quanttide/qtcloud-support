# qtcloud-support CLI 参考

| 项 | 内容 |
|---|---|
| 文档版本 | v0.1 |
| 对应实现 | `src/cli`（Rust 单二进制 `qtcloud-support`，crate `qtcloud-support-cli`） |
| 接口类型 | 命令行；所有网络动作经 provider 接口，不直连对象存储、不读写本地业务数据文件 |
| 状态 | **已实现**：`version` 与 `whoami`（`cli/v0.1.0-alpha.1`）、问答档案 `faqs` 命令组（`cli/v0.1.0-alpha.2`）、工单 `ticket` 与服务蓝图 `blueprint` 命令组（`cli/v0.1.0-beta.1`），对接 provider 三板块全部端点 |

---

## 1. 定位

**CLI 是三个板块的命令行入口，不是另一个提交面或数据面。** 支持人员不进浏览器也能走完一条工单、出一条问答、看服务蓝图；所有动作经 provider 接口，服务端是唯一事实。代填是权限，不是端位属性：有权限者用同一套命令即可代外部提交。

`0.1.0-alpha.1` 只立骨架，命令面与 provider 首版可用面（`/healthz`、`/version`、`/me`）对齐；`0.1.0-alpha.2` 补上问答档案命令组（`faqs`）；`0.1.0-beta.1` 补齐工单（`ticket`）与服务蓝图（`blueprint`）命令组，三板块命令面与 provider 三板块接口齐。

---

## 2. 基础约定

### 2.1 安装与调用

```bash
cd src/cli
cargo install --path .

qtcloud-support version
qtcloud-support whoami
```

发布出口为 GitHub Release 三平台二进制（linux-x86_64 / macos-arm64 / windows-x86_64.exe）与 crates.io `qtcloud-support-cli`，按 `cli/v*` tag 触发。

### 2.2 全局参数

| 参数 | 说明 |
|---|---|
| `--api-base <url>` | 网关基址，全局生效；去尾斜杠，优先于环境变量 |

### 2.3 环境变量

| 变量 | 说明 |
|---|---|
| `QTCLOUD_SUPPORT_API_BASE` | 网关基址；`--api-base` 优先，默认 `https://api.quanttide.com/qtcloud-support` |
| `QTCLOUD_CREDENTIALS` | 共享凭据文件路径，默认 `~/.config/quanttide/credentials.json` |
| `QTCLOUD_AUTH_URL` | 身份云地址（凭据分节键），非空时直接取它；不给时按网关基址的 origin 拼 `/qtcloud-auth`（默认 `https://api.quanttide.com/qtcloud-auth`） |

网关基址解析顺序：`--api-base` → `QTCLOUD_SUPPORT_API_BASE` → 默认值；空串视为未给。

### 2.4 凭据与鉴权

凭据文件与身份云命令行共用，不另建一套：

```json
{
  "https://api.quanttide.com/qtcloud-auth": {
    "token": "qtpat_…"
  }
}
```

顶层键是身份云地址（`<网关基址 origin>/qtcloud-auth`，或 `QTCLOUD_AUTH_URL`），只读其中的 `token` 字段，其余字段忽略。**不内置登录、不自动签发令牌、不缓存身份判定**；缺令牌时直接报错并指去 `qtcloud-auth login`，不发请求。

### 2.5 输出与退出码

| 情形 | 输出 | 退出码 |
|---|---|---|
| 成功 | 结果打印到 stdout | `0` |
| 参数解析错误 | clap 报错到 stderr | `2` |
| 凭据缺失、请求失败、服务端拒绝 | `错误：<message>` 到 stderr | `1` |

服务端非 2xx 时打印 `错误：HTTP <状态码>：<code>：<message>`，其中 `code：message` 取自错误体 `{"error":{"code","message"}}`，取不到则原样打印响应体（空体为 `（无响应体）`）。HTTP 客户端超时 30 秒。正式版退出码与仓族一致：参数或校验错 `2`，服务端拒绝非零并打印错误体 `code：message`。

---

## 3. 骨架命令（已实现，`cli/v0.1.0-alpha.1`）

| 命令 | 作用 | 对应 provider 端点 |
|---|---|---|
| `version` | 打印 `qtcloud-support <版本>`，版本取自 `CARGO_PKG_VERSION` | 无（不发网络请求、不读凭据） |
| `whoami` | 从共享凭据取身份云令牌，查当前账号并打印账号 JSON | `GET /me` |

`qtcloud-support --version` 与 `version` 输出同形。

### 3.1 `whoami` 执行顺序

1. 解析网关基址，推出身份云地址键；
2. 读共享凭据并按该键取 `token`；文件读不到、解析失败或没有该节，报「取令牌失败：…先跑 qtcloud-auth login 登录身份云签发令牌（本命令不自动登录）」，不发请求；
3. 以 `Authorization: Bearer <token>` 请求 `GET <基址>/me`；
4. 2xx 时原样打印响应体（空体报「服务端返回空响应体」）；非 2xx 按 2.5 打印 `HTTP <状态码>：<code>：<message>`。

```bash
$ qtcloud-support whoami
{"sub":"u1","username":"alice","email":"alice@example.com"}
```

---

## 4. 工单命令（已实现，`cli/v0.1.0-beta.1`）

工单与日志不公开：`ticket` 全部命令都要共享凭据令牌；字段与 provider 同名、同形（不转驼峰）。

| 命令 | 作用 | provider 端点 |
|---|---|---|
| `ticket submit --title … --customer … [--as <代号>]` | 提交工单；代填带 `--as`，落 `submitted_by` | `POST /tickets` |
| `ticket list [--status …] [--outcome …] [--limit …]` | 工单清单（内部视角） | `GET /tickets` |
| `ticket get <no>` | 单张工单 + 它的日志（`#` 编码为 `%23`） | `GET /tickets/{no}` |
| `ticket reply <no> --asked … --answered … --basis … [--outcome …] [--corrects <seq>]` | 追加一条四栏位工作日志，只增不改 | `POST /tickets/{no}/logs` |
| `ticket close <no> --outcome 已确认\|超时\|客户不回\|转出` | 收格；四格平权，不设失败语义 | `POST /tickets/{no}/close` |
| `ticket confirm <no>`／`ticket decline <no>` | 客户两个动作：确认／不用了 | `POST /tickets/{no}/confirm`／`POST /tickets/{no}/decline` |

日志只增不改在命令面上同样成立：不提供 `ticket log update`／`delete` 一类子命令，更正用 `ticket reply --corrects <seq>` 追加新日志指回被更正那条。

---

## 5. 问答档案命令（已实现，`cli/v0.1.0-alpha.2`）

问答命令落在 provider 的 `/faqs*` 资源上，字段与 provider 同名、同形（不转驼峰），不发明第二套字段名。

| 命令 | 作用 | provider 端点 |
|---|---|---|
| `faqs list [--published]` | 默认带令牌看全部在位条目；`--published` 只看已上架的公开口径（无需令牌） | `GET /faqs?include=all`、`GET /faqs` |
| `faqs get <slug>` | 看单条在位版本（公开读口，无需令牌） | `GET /faqs/{slug}` |
| `faqs new <file>` | 快路入档，标未确认、未上架 | `POST /faqs` |
| `faqs promote <slug> --from-ticket <no>` | 慢路，带一条「工单日志」来源转已确认 | `POST /faqs/{slug}/promote` |
| `faqs publish <slug>`／`faqs unpublish <slug>` | 上架与撤下 | `POST /faqs/{slug}/publish`／`POST /faqs/{slug}/unpublish` |
| `faqs revise <slug> <file>` | 修订即顶替，旧版退位 | `PUT /faqs/{slug}` |

`<file>` 是单个 JSON 对象文件，内容即 provider 请求体（`slug`、`question`、`answer`、`conditions`、`basis`、`sources` 等，按 `POST /faqs`／`PUT /faqs/{slug}` 的口径）；原样提交，不在 CLI 侧改字段名。写命令与默认 `faqs list` 从共享凭据取令牌，缺令牌直接报错指去登录、不发请求。

```bash
cat > faq.json <<'JSON'
{"slug":"voucher-how-to-use","question":"代金券怎么用？","answer":"下单时抵扣。","basis":"查了当期政策"}
JSON
qtcloud-support faqs new faq.json
qtcloud-support faqs promote voucher-how-to-use --from-ticket 2026-09-01#1
qtcloud-support faqs publish voucher-how-to-use
qtcloud-support faqs list --published
```

---

## 6. 服务蓝图命令（已实现，`cli/v0.1.0-beta.1`）

蓝图命令落在 provider 的 `/blueprint*` 资源上，字段与 provider 同名、同形；读口与维护接口都带共享凭据令牌（内部视角，能看到未上架问答与未闭环缺口）。

| 命令 | 作用 | provider 端点 |
|---|---|---|
| `blueprint show [--stage …] [--lane …] [--view journey\|service]` | 派生蓝图视图（默认服务侧） | `GET /blueprint` |
| `blueprint missing [--lane …]` | 未闭环缺口清单（`knowledge`／`process` 或四条泳道之一） | `GET /blueprint/missing` |
| `blueprint node <node>` | 单节点：坐标、挂载问答、关联工单与缺口 | `GET /blueprint/nodes/{node}` |
| `blueprint stage <stage>` | 单阶段切片 | `GET /blueprint/stages/{stage}` |
| `blueprint stage new <stage> --title … [--order …]` | 新建阶段 | `POST /blueprint/stages` |
| `blueprint stage move <stage> --order <n>` | 把阶段挪到第 n 位（1 起） | `POST /blueprint/stages/{stage}/move` |
| `blueprint node new <node> --lane … [--links slug,slug]` | 新建节点（FAQ 只能挂 frontstage／backstage） | `POST /blueprint/nodes` |
| `blueprint node link <node> --slug <slug>`／`blueprint node unlink <node> --slug <slug>` | 挂载／解挂一条问答 | `POST /blueprint/nodes/{node}/link`／`DELETE /blueprint/nodes/{node}/link/{slug}` |
| `blueprint gap new <node> --lane … --kind … --question …` | 新建缺口（落后台／支撑泳道，kind 为知识／流程／人） | `POST /blueprint/gaps` |
| `blueprint gap resolve <id>`／`blueprint gap reopen <id>` | 缺口闭环／重开 | `POST /blueprint/gaps/{id}/resolve`／`POST /blueprint/gaps/{id}/reopen` |

`node` 形如 `<stage>/<slug>`（如 `use/voucher`），路径中的 `/` 原样保留；`blueprint stage <stage>` 与 `blueprint stage new|move`、`blueprint node <node>` 与 `blueprint node new|link|unlink` 是同一层的读／写两个面。

---

## 7. 不做的事

- 不做本地缓存与离线模式（服务端是唯一事实）；
- 不内置鉴权流程：不自动登录，凭据读共享凭据文件，缺令牌就报错指去登录；
- 不做交互式 TUI，不做批量导入脚本；
- 不预埋空的业务子命令组；
- 不读写本地数据文件，不经 CLI 另开一条写入口；
- 日志不提供改／删子命令，FAQ 不给「挑历史版本」的读口，客户只有确认／不用了两个动作，结局四格平权。

---

## 8. 待定

1. 是否给 `faqs new`／`faqs revise` 加批量输入（多对象数组或目录扫描）——当前只收单个 JSON 对象文件；
2. 是否随 crates.io 发正式版（现已有 `qtcloud-support-cli 0.1.0-beta.1`）。
