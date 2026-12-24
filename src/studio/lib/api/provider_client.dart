import 'dart:convert';

import 'package:http/http.dart' as http;

import '../data/models.dart';

/// provider 数据面 HTTP 客户端：三板块读写唯一入口。
///
/// INTENT:
///   Core: 把 studio 的 tickets / faqs / blueprint 读写全部经 provider 网关完成
///   Boundaries: 不读本机种子、不自建登录、不写 usage_count、不提供日志改删
///   Constraints: 工单号 # 百分号编码；错误体 {"error":{"code","message"}} 可读上抛，
///     不把网络或鉴权失败伪装成空列表；写口无令牌时在本地直接拒绝
///   Assumptions: provider 0.1.0-alpha.2 契约（docs/api-references/provider.md）
///   Unresolved: 无
class ProviderException implements Exception {
  const ProviderException(this.statusCode, this.code, this.message);

  final int statusCode;
  final String code;
  final String message;

  bool get isAuth => statusCode == 401 || statusCode == 502;

  @override
  String toString() => '$message（$code, HTTP $statusCode）';
}

class ProviderClient {
  ProviderClient({required String baseUrl, this.token, http.Client? client})
    : _base = baseUrl.replaceAll(RegExp(r'/+$'), ''),
      _client = client ?? http.Client();

  final String _base;
  final String? token;
  final http.Client _client;

  bool get hasToken => token != null && token!.trim().isNotEmpty;

  Map<String, String> get _headers => {
    'Accept': 'application/json; charset=utf-8',
    if (hasToken) 'Authorization': 'Bearer ${token!.trim()}',
  };

  Map<String, String> get _jsonHeaders => {
    ..._headers,
    'Content-Type': 'application/json; charset=utf-8',
  };

  /// 按路径段拼 URI：pathSegments 自动把工单号里的 # 编成 %23。
  Uri _uri(List<String> segments, [Map<String, String>? query]) {
    final base = Uri.parse(_base);
    return base.replace(
      pathSegments: [...base.pathSegments, ...segments],
      queryParameters: (query == null || query.isEmpty) ? null : query,
    );
  }

  Future<http.Response> _send(
    Future<http.Response> Function() call, {
    bool requireToken = false,
  }) async {
    if (requireToken && !hasToken) {
      throw const ProviderException(
        401,
        'authorization_required',
        '请先登录后再执行写操作',
      );
    }
    try {
      return await call();
    } on http.ClientException catch (e) {
      throw ProviderException(0, 'network_error', '无法连接 provider：$e');
    }
  }

  T _decode<T>(http.Response res, T Function(dynamic body) decode) {
    if (res.statusCode < 200 || res.statusCode >= 300) {
      String code = 'http_${res.statusCode}';
      String message = '请求失败（HTTP ${res.statusCode}）';
      try {
        final parsed = jsonDecode(res.body);
        if (parsed is Map<String, dynamic>) {
          final err = ApiError.fromJson(parsed);
          code = err.code;
          message = err.message;
        }
      } on FormatException {
        if (res.body.isNotEmpty) message = res.body;
      }
      throw ProviderException(res.statusCode, code, message);
    }
    if (res.body.isEmpty) {
      throw ProviderException(res.statusCode, 'empty_response', '服务端返回空响应');
    }
    try {
      return decode(jsonDecode(res.body));
    } on FormatException catch (e) {
      throw ProviderException(res.statusCode, 'invalid_json', '响应不是合法 JSON：$e');
    }
  }

  Future<dynamic> _request(
    String method,
    Uri uri, {
    Object? body,
    bool requireToken = false,
  }) async {
    final res = await _send(
      () => switch (method) {
        'GET' => _client.get(uri, headers: _headers),
        'POST' => _client.post(
          uri,
          headers: body == null ? _headers : _jsonHeaders,
          body: body == null ? null : jsonEncode(body),
        ),
        'PUT' => _client.put(
          uri,
          headers: _jsonHeaders,
          body: jsonEncode(body),
        ),
        _ => throw ArgumentError('unsupported method: $method'),
      },
      requireToken: requireToken,
    );
    return _decode(res, (b) => b);
  }

  // ── 骨架与回查 ─────────────────────────────────────────────────

  Future<String> version() async {
    final data =
        await _request('GET', _uri(['version'])) as Map<String, dynamic>;
    return (data['version'] as String?) ?? '';
  }

  Future<Map<String, dynamic>> me() async {
    return (await _request('GET', _uri(['me']), requireToken: true))
        as Map<String, dynamic>;
  }

  // ── 板块一 工单与工作日志 ──────────────────────────────────────

  Future<List<Ticket>> listTickets({
    String? status,
    String? outcome,
    int? limit,
  }) async {
    final query = <String, String>{
      if (status != null && status.isNotEmpty) 'status': status,
      if (outcome != null && outcome.isNotEmpty) 'outcome': outcome,
      if (limit != null && limit > 0) 'limit': '$limit',
    };
    final data =
        await _request('GET', _uri(['tickets'], query), requireToken: true)
            as List<dynamic>;
    return data.map((e) => Ticket.fromJson(e as Map<String, dynamic>)).toList();
  }

  Future<TicketDetail> getTicket(String no) async {
    final data =
        await _request('GET', _uri(['tickets', no]), requireToken: true)
            as Map<String, dynamic>;
    return TicketDetail.fromJson(data);
  }

  Future<Ticket> submitTicket({
    required String title,
    required String customer,
    String? submittedBy,
  }) async {
    final data =
        await _request(
              'POST',
              _uri(['tickets']),
              body: {
                'title': title,
                'customer': customer,
                if (submittedBy != null && submittedBy.trim().isNotEmpty)
                  'submitted_by': submittedBy.trim(),
              },
              requireToken: true,
            )
            as Map<String, dynamic>;
    return Ticket.fromJson(data);
  }

  /// 追加一条工作日志（只增不改）；corrects 指向被更正日志的 seq。
  Future<TicketLog> appendLog(
    String no, {
    required String asked,
    required String answered,
    required String basis,
    String? outcome,
    int? corrects,
  }) async {
    final data =
        await _request(
              'POST',
              _uri(['tickets', no, 'logs']),
              body: {
                'asked': asked,
                'answered': answered,
                'basis': basis,
                if (outcome != null && outcomes.contains(outcome))
                  'outcome': outcome,
                'corrects': ?corrects,
              },
              requireToken: true,
            )
            as Map<String, dynamic>;
    return TicketLog.fromJson(data);
  }

  Future<Ticket> closeTicket(String no, String outcome) async {
    final data =
        await _request(
              'POST',
              _uri(['tickets', no, 'close']),
              body: {'outcome': outcome},
              requireToken: true,
            )
            as Map<String, dynamic>;
    return Ticket.fromJson(data);
  }

  /// 客户动作一：确认。
  Future<TicketDetail> confirmTicket(String no) async {
    final data =
        await _request(
              'POST',
              _uri(['tickets', no, 'confirm']),
              requireToken: true,
            )
            as Map<String, dynamic>;
    return TicketDetail.fromJson(data);
  }

  /// 客户动作二：不用了。
  Future<TicketDetail> declineTicket(String no) async {
    final data =
        await _request(
              'POST',
              _uri(['tickets', no, 'decline']),
              requireToken: true,
            )
            as Map<String, dynamic>;
    return TicketDetail.fromJson(data);
  }

  // ── 板块二 问答 FAQ ────────────────────────────────────────────

  /// includeAll 需带令牌：可看未上架与未确认条目（内部视角）。
  Future<List<Faq>> listFaqs({bool includeAll = false}) async {
    final query = includeAll ? {'include': 'all'} : null;
    final data = await _request('GET', _uri(['faqs'], query)) as List<dynamic>;
    return data.map((e) => Faq.fromJson(e as Map<String, dynamic>)).toList();
  }

  Future<Faq> getFaq(String slug) async {
    final data =
        await _request('GET', _uri(['faqs', slug])) as Map<String, dynamic>;
    return Faq.fromJson(data);
  }

  /// 快路入档：confidence=未确认、published=false。
  Future<Faq> createFaq(Faq faq) async {
    final data =
        await _request(
              'POST',
              _uri(['faqs']),
              body: faq.toWriteJson(),
              requireToken: true,
            )
            as Map<String, dynamic>;
    return Faq.fromJson(data);
  }

  /// 修订：整份替换，旧版退位；不并列两版、不给挑历史版本入口。
  Future<Faq> updateFaq(Faq faq) async {
    final data =
        await _request(
              'PUT',
              _uri(['faqs', faq.slug]),
              body: faq.toWriteJson(),
              requireToken: true,
            )
            as Map<String, dynamic>;
    return Faq.fromJson(data);
  }

  /// 慢路：带「工单日志」来源转已确认。
  Future<Faq> promoteFaq(
    String slug, {
    required List<FaqSource> sources,
    String? question,
    String? answer,
    String? basis,
    List<FaqCondition>? conditions,
  }) async {
    final data =
        await _request(
              'POST',
              _uri(['faqs', slug, 'promote']),
              body: {
                'sources': sources.map((s) => s.toJson()).toList(),
                'question': ?question,
                'answer': ?answer,
                'basis': ?basis,
                'conditions': ?conditions?.map((c) => c.toJson()).toList(),
              },
              requireToken: true,
            )
            as Map<String, dynamic>;
    return Faq.fromJson(data);
  }

  Future<Faq> publishFaq(String slug) async {
    final data =
        await _request(
              'POST',
              _uri(['faqs', slug, 'publish']),
              requireToken: true,
            )
            as Map<String, dynamic>;
    return Faq.fromJson(data);
  }

  Future<Faq> unpublishFaq(String slug) async {
    final data =
        await _request(
              'POST',
              _uri(['faqs', slug, 'unpublish']),
              requireToken: true,
            )
            as Map<String, dynamic>;
    return Faq.fromJson(data);
  }

  // ── 板块三 服务蓝图（第一版只读） ──────────────────────────────

  Future<Blueprint> getBlueprint({
    String? stage,
    String? lane,
    String view = 'service',
  }) async {
    final data =
        await _request(
              'GET',
              _uri(
                ['blueprint'],
                {
                  'view': view,
                  if (stage != null && stage.isNotEmpty) 'stage': stage,
                  if (lane != null && lane.isNotEmpty) 'lane': lane,
                },
              ),
            )
            as Map<String, dynamic>;
    return Blueprint.fromJson(data);
  }

  Future<List<BlueprintGap>> getBlueprintMissing({String? lane}) async {
    final data =
        await _request(
              'GET',
              _uri(
                ['blueprint', 'missing'],
                {if (lane != null && lane.isNotEmpty) 'lane': lane},
              ),
            )
            as Map<String, dynamic>;
    return ((data['gaps'] as List<dynamic>?) ?? const [])
        .map((e) => BlueprintGap.fromJson(e as Map<String, dynamic>))
        .toList();
  }
}
