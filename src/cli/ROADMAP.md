# ROADMAP — qtcloud-support cli

当前版本 `0.1.0-beta.1`：命令面含 `version`、`whoami` 与工单 `ticket`、问答档案 `faqs`、服务蓝图 `blueprint` 三个命令组（对接 provider 三板块 `/tickets*`、`/faqs*`、`/blueprint*`）；全局 `--api-base`（默认 `https://api.quanttide.com/qtcloud-support`）。

CLI 是三个板块的**命令行入口**：支持人员不进浏览器也能走完一条工单、出一条问答、看服务蓝图；所有动作经 provider 接口，不读写本地数据文件。

## 本版：`0.1.0` 正式版（三个板块的命令面）

### 工单

- [x] `ticket submit --title … --customer … --asked …`：提工单（外部系统与内部代填同入口，代填时加 `--as <代号>`）
- [x] `ticket list [--status …]`：工单清单（序号、标题、客户代号、状态、结局）
- [x] `ticket get <no>`：单张工单与它的日志
- [x] `ticket reply <no> --answered … --basis …`：追加一条工作日志（只增不改）
- [x] `ticket close <no> --outcome 已确认|超时|客户不回|转出`：收格；`ticket confirm <no>`／`ticket decline <no>` 走客户两个动作
- [x] 日志不可改在命令面上同样成立：不提供 `ticket log update`／`delete` 一类子命令

### 总结问答

- [x] `faqs list [--published]`、`faqs get <slug>`：看档案
- [x] `faqs new <file>`：快路进档案（原始问答去重，标未确认）
- [x] `faqs promote <slug> --from-ticket <no>`：慢路，由确认过的日志提炼（带客户背书）
- [x] `faqs publish <slug>`／`faqs unpublish <slug>`：上架与撤下（对外的取用只看在位且已上架的）
- [x] `faqs revise <slug> <file>`：修订即顶替，旧版退位

### 服务蓝图

- [x] `blueprint show [--stage …] [--lane …] [--view journey|service]`：蓝图视图；`--json` 出结构体
- [x] `blueprint missing [--lane …]`：缺口清单
- [x] `blueprint node <node>`：节点坐标、挂载问答、关联工单与缺口
- [x] `blueprint stage <stage>`：单阶段切片
- [x] 维护侧（内部）：`blueprint stage new|move`、`blueprint node new|link|unlink`、`blueprint gap new|resolve|reopen`

### 工程

- [x] 契约字段核对先行：命令用到的每个字段在 provider 侧同名、同形（不转驼峰）
- [x] 与人共读的判据夹具（与 provider 共用一份）：同一份数据两端跑出同一结论
- [x] 退出码与仓族一致：参数或校验错 2，服务端拒绝非零并打印错误体 `code：message`
- [x] `cargo fmt --check`、`cargo test --locked`、`cargo clippy --all-targets --locked -- -D warnings` 全绿；本机跨进程冒烟（本地起 provider 真打）

## 待定

- 是否给 `faqs new`／`faqs revise` 加批量输入（多对象数组或目录扫描）——当前只收单个 JSON 对象文件
- `usage_count` 埋点与时间范围过滤随 provider 侧定
- 是否随 crates.io 发正式版（现已有 `qtcloud-support-cli 0.1.0-beta.1`）

## 不做的事

- 不做本地缓存与离线模式（服务端是唯一事实）
- 不内置鉴权流程：不自动登录，凭据读共享凭据文件，缺令牌就报错指去身份云登录
- 不做交互式 TUI，不做批量导入脚本
- 不预埋空的业务子命令组

## 验收判据

- 三个板块各一条命令链在本地 provider 上跑通，输出与读回一致
- `qtcloud-support --version` 与 `Cargo.toml`、tag、CHANGELOG 同号
- 缺令牌打写命令时报错可读并指去登录，退出码非零
