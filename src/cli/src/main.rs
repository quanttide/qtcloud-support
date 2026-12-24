//! qtcloud-support CLI 入口。参数解析在这一层，账号查询与问答档案命令的实现在库里。

use clap::{Parser, Subcommand};
use qtcloud_support_cli::{faqs, whoami};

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
    /// 问答档案：入档、修订、背书、上架与查看
    Faqs {
        #[command(subcommand)]
        command: FaqsCommand,
    },
}

#[derive(Subcommand)]
enum FaqsCommand {
    /// 列问答：默认看全部在位条目（需令牌）；--published 只看已上架
    List {
        #[arg(long)]
        published: bool,
    },
    /// 看单条在位问答
    Get { slug: String },
    /// 快路入档：读 JSON 文件，提交 POST /faqs
    New { file: String },
    /// 慢路：带工单日志来源转已确认
    Promote {
        slug: String,
        #[arg(long)]
        from_ticket: String,
    },
    /// 上架
    Publish { slug: String },
    /// 撤下
    Unpublish { slug: String },
    /// 修订：读 JSON 文件整份顶替
    Revise { slug: String, file: String },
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
        Commands::Faqs { command } => {
            let base = whoami::resolve_base_url(cli.api_base.as_deref());
            finish(match command {
                FaqsCommand::List { published } => faqs::list(&base, published),
                FaqsCommand::Get { slug } => faqs::get(&base, &slug),
                FaqsCommand::New { file } => faqs::new(&base, &file),
                FaqsCommand::Promote { slug, from_ticket } => {
                    faqs::promote(&base, &slug, &from_ticket)
                }
                FaqsCommand::Publish { slug } => faqs::publish(&base, &slug),
                FaqsCommand::Unpublish { slug } => faqs::unpublish(&base, &slug),
                FaqsCommand::Revise { slug, file } => faqs::revise(&base, &slug, &file),
            })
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
