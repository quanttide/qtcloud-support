/// 领域模型：与 provider 的 JSON 字段逐字对齐（docs/api-references/provider.md）。
/// 字段名沿用 data/journal 四栏位与 data/profile 的 FAQ 模型，导出即成档，不发明第二套。
///
/// INTENT:
///   Core: 承载 provider 三资源（tickets / faqs / blueprint）的读面与写面形状
///   Boundaries: 不做本机种子、不发明额外字段、不给日志编辑语义
///   Constraints: snake_case 与 provider JSON 一致；四格结局平权；FAQ 只有一份在位
///   Assumptions: provider 0.1.0-alpha.2 契约稳定
///   Unresolved: slug 从中文标题的取法待定，当前由用户填写
const List<String> outcomes = ['已确认', '超时', '客户不回', '转出'];

const List<String> ticketStatuses = ['待应答', '已应答', '送确认', '已结束'];

const List<String> blueprintLanes = [
  'customer',
  'frontstage',
  'backstage',
  'support',
];

const Map<String, String> laneLabels = {
  'customer': '客户行为',
  'frontstage': '前台（可见线上）',
  'backstage': '后台',
  'support': '支撑流程',
};

/// 统一错误形状 {"error":{"code","message"}}。
class ApiError {
  const ApiError(this.code, this.message);

  final String code;
  final String message;

  factory ApiError.fromJson(Map<String, dynamic> json) {
    final err = json['error'];
    if (err is Map<String, dynamic>) {
      return ApiError(
        (err['code'] as String?) ?? 'unknown_error',
        (err['message'] as String?) ?? '请求失败',
      );
    }
    return ApiError('unknown_error', '请求失败');
  }
}

/// 工作日志（只增不改）：四栏位 asked / answered / basis，加结局与确认态。
class TicketLog {
  const TicketLog({
    required this.seq,
    required this.asked,
    required this.answered,
    required this.basis,
    required this.confirmed,
    required this.at,
    required this.actor,
    this.outcome,
    this.corrects,
  });

  final int seq;
  final String asked;
  final String answered;
  final String basis;
  final String? outcome;
  final bool confirmed;
  final String at;
  final String actor;
  final int? corrects;

  factory TicketLog.fromJson(Map<String, dynamic> json) => TicketLog(
    seq: (json['seq'] as num).toInt(),
    asked: (json['asked'] as String?) ?? '',
    answered: (json['answered'] as String?) ?? '',
    basis: (json['basis'] as String?) ?? '',
    outcome: json['outcome'] as String?,
    confirmed: (json['confirmed'] as bool?) ?? false,
    at: (json['at'] as String?) ?? '',
    actor: (json['actor'] as String?) ?? '',
    corrects: (json['corrects'] as num?)?.toInt(),
  );
}

/// 工单：done ⇔ 至少一条经客户确认的工作日志。
class Ticket {
  const Ticket({
    required this.no,
    required this.title,
    required this.customer,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    required this.done,
    this.outcome,
    this.submittedBy,
    this.actor,
  });

  final String no;
  final String title;
  final String customer;
  final String status;
  final String? outcome;
  final String? submittedBy;
  final String? actor;
  final String createdAt;
  final String updatedAt;
  final bool done;

  factory Ticket.fromJson(Map<String, dynamic> json) => Ticket(
    no: (json['no'] as String?) ?? '',
    title: (json['title'] as String?) ?? '',
    customer: (json['customer'] as String?) ?? '',
    status: (json['status'] as String?) ?? '',
    outcome: json['outcome'] as String?,
    submittedBy: json['submitted_by'] as String?,
    actor: json['actor'] as String?,
    createdAt: (json['created_at'] as String?) ?? '',
    updatedAt: (json['updated_at'] as String?) ?? '',
    done: (json['done'] as bool?) ?? false,
  );
}

/// 单张工单 + 按 seq 升序的日志。
class TicketDetail {
  const TicketDetail({required this.ticket, required this.logs});

  final Ticket ticket;
  final List<TicketLog> logs;

  factory TicketDetail.fromJson(Map<String, dynamic> json) => TicketDetail(
    ticket: Ticket.fromJson(json),
    logs: ((json['logs'] as List<dynamic>?) ?? const [])
        .map((e) => TicketLog.fromJson(e as Map<String, dynamic>))
        .toList(),
  );
}

/// FAQ 适用条件分叉：命中 when 时按 answer 覆盖默认答案。
class FaqCondition {
  const FaqCondition({required this.when, required this.answer});

  final String when;
  final String answer;

  factory FaqCondition.fromJson(Map<String, dynamic> json) => FaqCondition(
    when: (json['when'] as String?) ?? '',
    answer: (json['answer'] as String?) ?? '',
  );

  Map<String, dynamic> toJson() => {'when': when, 'answer': answer};
}

/// FAQ 来源（渠道、工单日志等）。
class FaqSource {
  const FaqSource({required this.type, required this.ref, required this.at});

  final String type;
  final String ref;
  final String at;

  factory FaqSource.fromJson(Map<String, dynamic> json) => FaqSource(
    type: (json['type'] as String?) ?? '',
    ref: (json['ref'] as String?) ?? '',
    at: (json['at'] as String?) ?? '',
  );

  Map<String, dynamic> toJson() => {'type': type, 'ref': ref, 'at': at};
}

/// FAQ 条目：一个问题一条，带适用条件；任何时刻只有一份在位。
class Faq {
  const Faq({
    required this.slug,
    required this.question,
    required this.answer,
    required this.conditions,
    required this.basis,
    required this.sources,
    required this.confidence,
    required this.status,
    required this.version,
    required this.published,
    required this.usageCount,
    this.publishedAt,
    this.blueprintNode,
  });

  final String slug;
  final String question;
  final String answer;
  final List<FaqCondition> conditions;
  final String basis;
  final List<FaqSource> sources;
  final String confidence;
  final String status;
  final int version;
  final bool published;
  final int usageCount;
  final String? publishedAt;
  final String? blueprintNode;

  factory Faq.fromJson(Map<String, dynamic> json) => Faq(
    slug: (json['slug'] as String?) ?? '',
    question: (json['question'] as String?) ?? '',
    answer: (json['answer'] as String?) ?? '',
    conditions: ((json['conditions'] as List<dynamic>?) ?? const [])
        .map((e) => FaqCondition.fromJson(e as Map<String, dynamic>))
        .toList(),
    basis: (json['basis'] as String?) ?? '',
    sources: ((json['sources'] as List<dynamic>?) ?? const [])
        .map((e) => FaqSource.fromJson(e as Map<String, dynamic>))
        .toList(),
    confidence: (json['confidence'] as String?) ?? '',
    status: (json['status'] as String?) ?? '',
    version: (json['version'] as num?)?.toInt() ?? 1,
    published: (json['published'] as bool?) ?? false,
    usageCount: (json['usage_count'] as num?)?.toInt() ?? 0,
    publishedAt: json['published_at'] as String?,
    blueprintNode: json['blueprint_node'] as String?,
  );

  Map<String, dynamic> toWriteJson() => {
    'slug': slug,
    'question': question,
    'answer': answer,
    'conditions': conditions.map((c) => c.toJson()).toList(),
    'basis': basis,
    'sources': sources.map((s) => s.toJson()).toList(),
  };
}

/// 蓝图阶段（横轴，有序）。
class BlueprintStage {
  const BlueprintStage({
    required this.stage,
    required this.title,
    required this.order,
  });

  final String stage;
  final String title;
  final int order;

  factory BlueprintStage.fromJson(Map<String, dynamic> json) => BlueprintStage(
    stage: (json['stage'] as String?) ?? '',
    title: (json['title'] as String?) ?? '',
    order: (json['order'] as num?)?.toInt() ?? 0,
  );
}

/// 蓝图节点上的 FAQ 摘要（读时聚合，只出在位且已上架；带令牌含全部）。
class BlueprintFaqBrief {
  const BlueprintFaqBrief({
    required this.slug,
    required this.question,
    required this.confidence,
    required this.usageCount,
  });

  final String slug;
  final String question;
  final String confidence;
  final int usageCount;

  factory BlueprintFaqBrief.fromJson(Map<String, dynamic> json) =>
      BlueprintFaqBrief(
        slug: (json['slug'] as String?) ?? '',
        question: (json['question'] as String?) ?? '',
        confidence: (json['confidence'] as String?) ?? '',
        usageCount: (json['usage_count'] as num?)?.toInt() ?? 0,
      );
}

/// 蓝图节点派生视图：坐标 + 挂载 FAQ + 反查工单 + 未闭环缺口。
class BlueprintNodeView {
  const BlueprintNodeView({
    required this.node,
    required this.stage,
    required this.lane,
    required this.links,
    required this.faqs,
    required this.tickets,
    required this.gaps,
  });

  final String node;
  final String stage;
  final String lane;
  final List<String> links;
  final List<BlueprintFaqBrief> faqs;
  final List<String> tickets;
  final List<BlueprintGapBrief> gaps;

  factory BlueprintNodeView.fromJson(Map<String, dynamic> json) =>
      BlueprintNodeView(
        node: (json['node'] as String?) ?? '',
        stage: (json['stage'] as String?) ?? '',
        lane: (json['lane'] as String?) ?? '',
        links: ((json['links'] as List<dynamic>?) ?? const []).cast<String>(),
        faqs: ((json['faqs'] as List<dynamic>?) ?? const [])
            .map((e) => BlueprintFaqBrief.fromJson(e as Map<String, dynamic>))
            .toList(),
        tickets: ((json['tickets'] as List<dynamic>?) ?? const [])
            .cast<String>(),
        gaps: ((json['gaps'] as List<dynamic>?) ?? const [])
            .map((e) => BlueprintGapBrief.fromJson(e as Map<String, dynamic>))
            .toList(),
      );
}

/// 节点视图上的缺口摘要。
class BlueprintGapBrief {
  const BlueprintGapBrief({
    required this.id,
    required this.kind,
    required this.status,
  });

  final String id;
  final String kind;
  final String status;

  factory BlueprintGapBrief.fromJson(Map<String, dynamic> json) =>
      BlueprintGapBrief(
        id: (json['id'] as String?) ?? '',
        kind: (json['kind'] as String?) ?? '',
        status: (json['status'] as String?) ?? '',
      );
}

/// 缺口（落后台 / 支撑泳道，知识 / 流程 / 人）。
class BlueprintGap {
  const BlueprintGap({
    required this.id,
    required this.node,
    required this.lane,
    required this.kind,
    required this.status,
    this.question = '',
  });

  final String id;
  final String node;
  final String lane;
  final String kind;
  final String status;
  final String question;

  factory BlueprintGap.fromJson(Map<String, dynamic> json) => BlueprintGap(
    id: (json['id'] as String?) ?? '',
    node: (json['node'] as String?) ?? '',
    lane: (json['lane'] as String?) ?? '',
    kind: (json['kind'] as String?) ?? '',
    status: (json['status'] as String?) ?? '',
    question: (json['question'] as String?) ?? '',
  );
}

/// 完整服务蓝图：阶段 × 四泳道 + 节点派生视图 + 关系 + 缺口。
class Blueprint {
  const Blueprint({
    required this.view,
    required this.stages,
    required this.lanes,
    required this.nodes,
    required this.gaps,
  });

  final String view;
  final List<BlueprintStage> stages;
  final List<String> lanes;
  final List<BlueprintNodeView> nodes;
  final List<BlueprintGap> gaps;

  factory Blueprint.fromJson(Map<String, dynamic> json) => Blueprint(
    view: (json['view'] as String?) ?? 'service',
    stages: ((json['stages'] as List<dynamic>?) ?? const [])
        .map((e) => BlueprintStage.fromJson(e as Map<String, dynamic>))
        .toList(),
    lanes: ((json['lanes'] as List<dynamic>?) ?? blueprintLanes).cast<String>(),
    nodes: ((json['nodes'] as List<dynamic>?) ?? const [])
        .map((e) => BlueprintNodeView.fromJson(e as Map<String, dynamic>))
        .toList(),
    gaps: ((json['gaps'] as List<dynamic>?) ?? const [])
        .map((e) => BlueprintGap.fromJson(e as Map<String, dynamic>))
        .toList(),
  );
}
