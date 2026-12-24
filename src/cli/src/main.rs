//! qtcloud-support CLI 入口。参数解析在这一层，账号查询与三板块命令的实现在库里。

use clap::{Parser, Subcommand};
use qtcloud_support_cli::{blueprint, faqs, tickets, whoami};

/// 量潮客户支持云 CLI：经网关查询当前身份云账号、走工单、方程问答档案与服务蓝图。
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
    /// 工单：提交、清单、单张、日志、收格与客户两个动作
    Ticket {
        #[command(subcommand)]
        command: TicketCommand,
    },
    /// 服务蓝图：读写派生视图与维护骨架（阶段 / 节点 / 挂载 / 缺口）
    Blueprint {
        #[command(subcommand)]
        command: BlueprintCommand,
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

#[derive(Subcommand)]
enum TicketCommand {
    /// 提交工单（代填加 --as <代号>）
    Submit {
        #[arg(long)]
        title: String,
        #[arg(long)]
        customer: String,
        /// 代填人代号（落 submitted_by）
        #[arg(long = "as")]
        as_agent: Option<String>,
    },
    /// 工单清单（可按状态 / 结局过滤）
    List {
        #[arg(long)]
        status: Option<String>,
        #[arg(long)]
        outcome: Option<String>,
        #[arg(long)]
        limit: Option<u32>,
    },
    /// 单张工单与它的日志
    Get { no: String },
    /// 追加一条工作日志（只增不改；更正用 --corrects 指向旧日志 seq）
    Reply {
        no: String,
        #[arg(long)]
        asked: String,
        #[arg(long)]
        answered: String,
        #[arg(long)]
        basis: String,
        #[arg(long)]
        outcome: Option<String>,
        #[arg(long)]
        corrects: Option<u32>,
    },
    /// 收格：已确认 / 超时 / 客户不回 / 转出
    Close {
        no: String,
        #[arg(long)]
        outcome: String,
    },
    /// 客户动作：确认
    Confirm { no: String },
    /// 客户动作：不用了
    Decline { no: String },
}

#[derive(Subcommand)]
enum BlueprintCommand {
    /// 看蓝图（默认服务侧；--view journey 客户侧）
    Show {
        #[arg(long)]
        stage: Option<String>,
        #[arg(long)]
        lane: Option<String>,
        #[arg(long)]
        view: Option<String>,
    },
    /// 未闭环缺口清单
    Missing {
        #[arg(long)]
        lane: Option<String>,
    },
    /// 看单阶段切片（blueprint stage <stage>），或维护阶段（new / move）
    #[command(args_conflicts_with_subcommands = true)]
    Stage {
        #[command(subcommand)]
        action: Option<StageAction>,
        #[arg(value_name = "STAGE")]
        stage: Option<String>,
    },
    /// 看单节点（blueprint node <node>），或维护节点（new / link / unlink）
    #[command(args_conflicts_with_subcommands = true)]
    Node {
        #[command(subcommand)]
        action: Option<NodeAction>,
        #[arg(value_name = "NODE")]
        node: Option<String>,
    },
    /// 缺口维护：new / resolve / reopen
    Gap {
        #[command(subcommand)]
        command: GapCommand,
    },
}

#[derive(Subcommand)]
enum StageAction {
    /// 新建阶段
    New {
        #[arg(value_name = "STAGE")]
        stage: String,
        #[arg(long)]
        title: String,
        #[arg(long)]
        order: Option<u32>,
    },
    /// 把阶段挪到第 <order> 位（1 起）
    Move {
        #[arg(value_name = "STAGE")]
        stage: String,
        #[arg(long)]
        order: u32,
    },
}

#[derive(Subcommand)]
enum NodeAction {
    /// 新建节点
    New {
        #[arg(value_name = "NODE")]
        node: String,
        #[arg(long)]
        lane: String,
        /// 挂载的 FAQ slug，逗号分隔
        #[arg(long)]
        links: Option<String>,
    },
    /// 挂载一条问答
    Link {
        #[arg(value_name = "NODE")]
        node: String,
        #[arg(long)]
        slug: String,
    },
    /// 解挂一条问答
    Unlink {
        #[arg(value_name = "NODE")]
        node: String,
        #[arg(long)]
        slug: String,
    },
}

#[derive(Subcommand)]
enum GapCommand {
    /// 新建缺口
    New {
        #[arg(value_name = "NODE")]
        node: String,
        #[arg(long)]
        lane: String,
        #[arg(long)]
        kind: String,
        #[arg(long)]
        question: String,
    },
    /// 闭环缺口
    Resolve { id: String },
    /// 重开缺口
    Reopen { id: String },
}

fn main() -> std::process::ExitCode {
    let cli = Cli::parse();
    let base = whoami::resolve_base_url(cli.api_base.as_deref());
    match cli.command {
        Commands::Version => {
            println!("qtcloud-support {}", env!("CARGO_PKG_VERSION"));
            std::process::ExitCode::SUCCESS
        }
        Commands::Whoami => finish(whoami::run(&base)),
        Commands::Faqs { command } => finish(match command {
            FaqsCommand::List { published } => faqs::list(&base, published),
            FaqsCommand::Get { slug } => faqs::get(&base, &slug),
            FaqsCommand::New { file } => faqs::new(&base, &file),
            FaqsCommand::Promote { slug, from_ticket } => faqs::promote(&base, &slug, &from_ticket),
            FaqsCommand::Publish { slug } => faqs::publish(&base, &slug),
            FaqsCommand::Unpublish { slug } => faqs::unpublish(&base, &slug),
            FaqsCommand::Revise { slug, file } => faqs::revise(&base, &slug, &file),
        }),
        Commands::Ticket { command } => finish(match command {
            TicketCommand::Submit {
                title,
                customer,
                as_agent,
            } => tickets::submit(&base, &title, &customer, as_agent.as_deref()),
            TicketCommand::List {
                status,
                outcome,
                limit,
            } => tickets::list(&base, status.as_deref(), outcome.as_deref(), limit),
            TicketCommand::Get { no } => tickets::get(&base, &no),
            TicketCommand::Reply {
                no,
                asked,
                answered,
                basis,
                outcome,
                corrects,
            } => tickets::reply(
                &base,
                &no,
                &asked,
                &answered,
                &basis,
                outcome.as_deref(),
                corrects,
            ),
            TicketCommand::Close { no, outcome } => tickets::close(&base, &no, &outcome),
            TicketCommand::Confirm { no } => tickets::confirm(&base, &no),
            TicketCommand::Decline { no } => tickets::decline(&base, &no),
        }),
        Commands::Blueprint { command } => run_blueprint(&base, command),
    }
}

fn run_blueprint(base: &str, command: BlueprintCommand) -> std::process::ExitCode {
    match command {
        BlueprintCommand::Show { stage, lane, view } => finish(blueprint::show(
            base,
            stage.as_deref(),
            lane.as_deref(),
            view.as_deref(),
        )),
        BlueprintCommand::Missing { lane } => finish(blueprint::missing(base, lane.as_deref())),
        BlueprintCommand::Stage { action, stage } => match (action, stage) {
            (
                Some(StageAction::New {
                    stage,
                    title,
                    order,
                }),
                _,
            ) => finish(blueprint::stage_new(base, &stage, &title, order)),
            (Some(StageAction::Move { stage, order }), _) => {
                finish(blueprint::stage_move(base, &stage, order))
            }
            (None, Some(stage)) => finish(blueprint::stage(base, &stage)),
            (None, None) => usage("blueprint stage 缺少 <stage>（或用 blueprint stage new|move）"),
        },
        BlueprintCommand::Node { action, node } => match (action, node) {
            (Some(NodeAction::New { node, lane, links }), _) => {
                let slugs: Vec<String> = links
                    .as_deref()
                    .unwrap_or("")
                    .split(',')
                    .map(str::trim)
                    .filter(|slug| !slug.is_empty())
                    .map(str::to_string)
                    .collect();
                finish(blueprint::node_new(base, &node, &lane, &slugs))
            }
            (Some(NodeAction::Link { node, slug }), _) => {
                finish(blueprint::node_link(base, &node, &slug))
            }
            (Some(NodeAction::Unlink { node, slug }), _) => {
                finish(blueprint::node_unlink(base, &node, &slug))
            }
            (None, Some(node)) => finish(blueprint::node(base, &node)),
            (None, None) => {
                usage("blueprint node 缺少 <node>（或用 blueprint node new|link|unlink）")
            }
        },
        BlueprintCommand::Gap { command } => finish(match command {
            GapCommand::New {
                node,
                lane,
                kind,
                question,
            } => blueprint::gap_new(base, &node, &lane, &kind, &question),
            GapCommand::Resolve { id } => blueprint::gap_resolve(base, &id),
            GapCommand::Reopen { id } => blueprint::gap_reopen(base, &id),
        }),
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

/// 参数不足一类用法错误返回 2（与 clap 解析错误同码）。
fn usage(message: &str) -> std::process::ExitCode {
    eprintln!("错误：{message}");
    std::process::ExitCode::from(2)
}
