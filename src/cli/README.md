# qtcloud-support CLI

量潮客户支持云命令行：经网关查询当前身份云账号、管理问答档案（FAQ）。当前版本 `0.1.0-alpha.2`，命令面含 `version`、`whoami` 与问答档案 `faqs` 命令组，对接 provider 的 `/me` 与 `/faqs*`。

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
