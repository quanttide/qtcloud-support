# qtcloud-support CLI

量潮客户支持云命令行：经网关查询当前身份云账号，走工单、问答档案与服务蓝图三个板块。当前版本 `0.1.0-beta.1`，命令面含 `version`、`whoami` 与 `ticket`、`faqs`、`blueprint` 三个命令组，对接 provider 的 `/me`、`/tickets*`、`/faqs*`、`/blueprint*`。

## 命令

| 命令 | 说明 |
|---|---|
| `version` | 打印 `qtcloud-support <版本>`（版本取自 `CARGO_PKG_VERSION`） |
| `whoami` | 从共享凭据取身份云令牌，`GET <基址>/me` 查当前用户信息并打印账号 JSON；无令牌直接报错并指去 `qtcloud-auth login`（不自动登录） |
| `faqs list [--published]` | 列问答：默认带令牌看全部在位条目；`--published` 只看已上架的公开口径（无需令牌） |
| `faqs get <slug>` | 看单条在位问答（`GET /faqs/{slug}`） |
| `faqs new <file>` | 快路入档：读单个 JSON 对象文件提交 `POST /faqs`，标未确认、未上架 |
| `faqs promote <slug> --from-ticket <no>` | 慢路：带一条工单日志来源转已确认 |
| `faqs publish <slug>`／`faqs unpublish <slug>` | 上架与撤下 |
| `faqs revise <slug> <file>` | 修订：读单个 JSON 对象文件整份顶替，旧版退位 |
| `ticket submit --title … --customer … [--as <代号>]` | 提交工单；`--as` 代填落 `submitted_by` |
| `ticket list [--status …] [--outcome …] [--limit …]` | 工单清单（需令牌） |
| `ticket get <no>` | 单张工单与日志（工单号 `#` 编码为 `%23`） |
| `ticket reply <no> --asked … --answered … --basis … [--outcome …] [--corrects <seq>]` | 追加四栏位工作日志（只增不改） |
| `ticket close <no> --outcome 已确认\|超时\|客户不回\|转出` | 收格（四格平权） |
| `ticket confirm <no>`／`ticket decline <no>` | 客户两个动作：确认／不用了 |
| `blueprint show [--stage …] [--lane …] [--view journey\|service]` | 派生蓝图视图 |
| `blueprint missing [--lane …]` | 未闭环缺口清单 |
| `blueprint node <node>`／`blueprint stage <stage>` | 单节点／单阶段切片 |
| `blueprint stage new\|move`、`blueprint node new\|link\|unlink`、`blueprint gap new\|resolve\|reopen` | 蓝图维护：阶段、节点、问答挂载、缺口 |

全局参数：`--api-base <url>` 指定网关基址。

## 环境变量

| 变量 | 说明 |
|---|---|
| `QTCLOUD_SUPPORT_API_BASE` | 网关基址；`--api-base` 优先，默认 `https://api.quanttide.com/qtcloud-support` |
| `QTCLOUD_CREDENTIALS` | 共享凭据文件路径，默认 `~/.config/quanttide/credentials.json` |
| `QTCLOUD_AUTH_URL` | 身份云地址（凭据分节键）；不给时按网关基址的 origin 拼 `/qtcloud-auth`（默认 `https://api.quanttide.com/qtcloud-auth`） |

## 安装与运行

```bash
cd src/cli
cargo install --path .
```

或直接运行：

```bash
cargo run -- version
qtcloud-support --version
qtcloud-support --api-base http://localhost:8080 whoami
qtcloud-support faqs new faq.json
```

## 验证

```bash
cd src/cli
cargo fmt --check
cargo test --locked --config 'http.proxy=""'
cargo clippy --all-targets --locked --config 'http.proxy=""' -- -D warnings
cargo run -- version
```
