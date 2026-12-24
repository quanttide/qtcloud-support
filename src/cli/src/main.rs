//! qtcloud-support CLI 入口。参数解析在这一层，账号查询的实现在库里。

use clap::{Parser, Subcommand};
use qtcloud_support_cli::whoami;

/// 量潮客户支持云 CLI：经网关查询当前身份云账号，打印包版本。
///
/// 默认连接生产网关 https://api.quanttide.com/qtcloud-support，可用 --api-base
/// 或环境变量 QTCLOUD_SUPPORT_API_BASE 覆盖。
#[derive(Parser)]
#[command(name = "qtcloud-support", version, about = "量潮客户支持云 CLI")]
struct Cli {
    /// 网关基址（默认 https://api.quanttide.com/qtcloud-support；也可用 QTCLOUD_SUPPORT_API_BASE）
    #[arg(long, global = true)]
    api_base: Option<String>,

    #[command(subcommand)]
    command: Commands,
}

#[derive(Subcommand)]
enum Commands {
    /// 打印包版本
    Version,
    /// 账号查询：从共享凭据取令牌查身份云 /me
    Whoami,
}

fn main() -> std::process::ExitCode {
    let cli = Cli::parse();
    match cli.command {
        Commands::Version => {
            println!("qtcloud-support {}", env!("CARGO_PKG_VERSION"));
            std::process::ExitCode::SUCCESS
        }
        Commands::Whoami => {
            let base = whoami::resolve_base_url(cli.api_base.as_deref());
            finish(whoami::run(&base))
        }
    }
}

/// 成功返回 0，失败打印错误返回 1。
fn finish(result: Result<(), String>) -> std::process::ExitCode {
    match result {
        Ok(()) => std::process::ExitCode::SUCCESS,
        Err(message) => {
            eprintln!("错误：{message}");
            std::process::ExitCode::FAILURE
        }
    }
}
