# qtcloud-support CLI

量潮客户支持云命令行：经网关查询当前身份云账号，打印包版本。当前版本 `0.1.0-alpha.1`，命令面只有 `version` 与 `whoami`，与 provider 首版可用面（`/healthz`、`/version`、`/me`）对齐。

## 命令

| 命令 | 说明 |
|---|---|
| `version` | 打印 `qtcloud-support <版本>`（版本取自 `CARGO_PKG_VERSION`） |
| `whoami` | 从共享凭据取身份云令牌，`GET <基址>/me` 查当前用户信息并打印账号 JSON；无令牌直接报错并指去 `qtcloud-auth login`（不自动登录） |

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
```

## 验证

```bash
cd src/cli
cargo fmt --check
cargo test --locked --config 'http.proxy=""'
cargo clippy --all-targets --locked --config 'http.proxy=""' -- -D warnings
cargo run -- version
```
