// 工单种子——来自 data/journal 案例快照，入站前已脱敏：
// 客户只留代号，答复只留要点，联系渠道一律不写。完整日志在 data/journal 仓，不在站上。

export type Outcome = '已确认' | '超时' | '客户不回' | '转出'

export interface Ticket {
  /** 工单编号（案例序号） */
  no: string
  /** 问题一句话（客户原话的摘要） */
  title: string
  /** 客户代号 */
  customer: string
  /** 问了什么 */
  asked: string
  /** 答了什么 */
  answered: string
  /** 依据（查了什么） */
  basis: string
  /** 结局：四格平权，都算正常 */
  outcome: Outcome
}

export const outcomes: Outcome[] = ['已确认', '超时', '客户不回', '转出']

export const tickets: Ticket[] = [
  {
    no: '2026-09-01#1',
    title: '代金券怎么用、怎么挣',
    customer: '客户 H',
    asked: '收到券后问两件事：券怎么用、能否直接指定对接人；顺带确认课题方向。',
    answered: '券用于一对一沟通，群内沟通不消耗券；一对一按职级分档计价；挣券靠课堂实训任务与众包任务。',
    basis: '写了定价规则与券获取渠道的既有制度',
    outcome: '已确认',
  },
  {
    no: '2026-09-01#2',
    title: '商务信息从哪里了解',
    customer: '客户 H',
    asked: '追问：想了解公司的商务信息，去哪里看？',
    answered: '开源部分在 GitHub 组织；活动信息在公众号；其余仍在专家脑中，尚未蒸馏。',
    basis: '查了已开源仓库范围与公众号定位',
    outcome: '已确认',
  },
  {
    no: '2026-09-01#3',
    title: '课题冷启动与接口设计',
    customer: '客户 H 及同方向同学',
    asked: '缺初始上下文时课题怎么开始；邮件工作流如何程序化。',
    answered: '既有流程文档已是核心流程，可先翻译成工作流；判断标准后置，先留判断接口。',
    basis: '读了邮件工作流文档与课题要求',
    outcome: '已确认',
  },
]
