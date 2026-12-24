//! qtcloud-support CLI 的库接口。
//!
//! 二进制 `qtcloud-support` 只做参数解析，账号查询实现在 [`whoami`] 下，工单、问答与
//! 服务蓝图命令分别在 [`tickets`]、[`faqs`]、[`blueprint`] 下并在这里导出；共用传输层在
//! [`transport`]；网关基址解析（`--api-base` / 环境变量 / 默认值）放在 [`whoami`] 里，
//! 测试共用同一口径。

pub mod blueprint;
pub mod faqs;
pub mod tickets;
pub mod transport;
pub mod whoami;
