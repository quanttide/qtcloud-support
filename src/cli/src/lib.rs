//! qtcloud-support CLI 的库接口。
//!
//! 二进制 `qtcloud-support` 只做参数解析，账号查询实现在 [`whoami`] 下并在这里导出；
//! 网关基址解析（`--api-base` / 环境变量 / 默认值）也放在 [`whoami`] 里，测试共用同一口径。

pub mod whoami;
