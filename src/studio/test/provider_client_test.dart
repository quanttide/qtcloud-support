import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qtcloud_support_studio/api/provider_client.dart';

http.Response _jsonResponse(Object body, [int status = 200]) =>
    http.Response.bytes(
      utf8.encode(jsonEncode(body)),
      status,
      headers: {'content-type': 'application/json; charset=utf-8'},
    );

void main() {
  const base = 'https://api.example.com/qtcloud-support';

  test('工单号里的 # 百分号编码且带 Bearer', () async {
    final requests = <http.Request>[];
    final client = ProviderClient(
      baseUrl: base,
      token: 'qtpat_test',
      client: MockClient((req) async {
        requests.add(req);
        return _jsonResponse({
          'no': '2026-12-24#1',
          'title': '代金券怎么用',
          'customer': '客户 H',
          'status': '待应答',
          'created_at': '2026-12-24T10:00:00Z',
          'updated_at': '2026-12-24T10:00:00Z',
          'done': false,
          'logs': [
            {
              'seq': 1,
              'asked': '怎么用？',
              'answered': '下单抵扣',
              'basis': '政策',
              'confirmed': false,
              'at': '2026-12-24T10:01:00Z',
              'actor': '内部-01',
            },
          ],
        });
      }),
    );

    final detail = await client.getTicket('2026-12-24#1');
    expect(requests.single.url.path, '/qtcloud-support/tickets/2026-12-24%231');
    expect(requests.single.headers['Authorization'], 'Bearer qtpat_test');
    expect(detail.ticket.no, '2026-12-24#1');
    expect(detail.logs.single.asked, '怎么用？');
    expect(detail.logs.single.confirmed, isFalse);
  });

  test('写口无令牌时本地拒绝，不发请求', () async {
    var called = false;
    final client = ProviderClient(
      baseUrl: base,
      client: MockClient((_) async {
        called = true;
        return _jsonResponse({});
      }),
    );
    await expectLater(
      client.submitTicket(title: '标题', customer: '客户 H'),
      throwsA(
        isA<ProviderException>()
            .having((e) => e.statusCode, 'statusCode', 401)
            .having((e) => e.code, 'code', 'authorization_required'),
      ),
    );
    expect(called, isFalse);
  });

  test('错误体按 {"error":{"code","message"}} 上抛', () async {
    final client = ProviderClient(
      baseUrl: base,
      token: 'qtpat_test',
      client: MockClient(
        (_) async => _jsonResponse({
          'error': {'code': 'invalid_argument', 'message': '缺字段 title'},
        }, 400),
      ),
    );
    await expectLater(
      client.submitTicket(title: '', customer: '客户 H'),
      throwsA(
        isA<ProviderException>()
            .having((e) => e.code, 'code', 'invalid_argument')
            .having((e) => e.message, 'message', '缺字段 title'),
      ),
    );
  });

  test('FAQ 列表 include=all 与蓝图派生视图解析', () async {
    final client = ProviderClient(
      baseUrl: base,
      token: 'qtpat_test',
      client: MockClient((req) async {
        if (req.url.path.endsWith('/faqs')) {
          expect(req.url.queryParameters['include'], 'all');
          return _jsonResponse([
            {
              'slug': 'voucher-how-to-use',
              'question': '代金券怎么用？',
              'answer': '下单抵扣',
              'conditions': [
                {'when': '活动券', 'answer': '仅限指定服务'},
              ],
              'basis': '工单日志',
              'sources': [
                {
                  'type': '工单日志',
                  'ref': '2026-12-24#1',
                  'at': '2026-12-24T10:00:00Z',
                },
              ],
              'confidence': '已确认',
              'status': '在位',
              'version': 2,
              'published': true,
              'usage_count': 7,
            },
          ]);
        }
        return _jsonResponse({
          'view': 'service',
          'stages': [
            {'stage': 'use', 'title': '使用', 'order': 3},
          ],
          'lanes': ['customer', 'frontstage', 'backstage', 'support'],
          'nodes': [
            {
              'node': 'use/voucher',
              'stage': 'use',
              'lane': 'backstage',
              'links': ['voucher-how-to-use'],
              'faqs': [
                {
                  'slug': 'voucher-how-to-use',
                  'question': '代金券怎么用？',
                  'confidence': '已确认',
                  'usage_count': 7,
                },
              ],
              'tickets': ['2026-12-24#1'],
              'gaps': [],
            },
          ],
          'gaps': [],
        });
      }),
    );

    final faqs = await client.listFaqs(includeAll: true);
    expect(faqs.single.conditions.single.when, '活动券');
    expect(faqs.single.sources.single.ref, '2026-12-24#1');
    expect(faqs.single.usageCount, 7);

    final bp = await client.getBlueprint();
    expect(bp.stages.single.stage, 'use');
    expect(bp.nodes.single.tickets, ['2026-12-24#1']);
  });

  test('提工单带代填提交人', () async {
    Map<String, dynamic>? body;
    final client = ProviderClient(
      baseUrl: base,
      token: 'qtpat_test',
      client: MockClient((req) async {
        body = jsonDecode(req.body) as Map<String, dynamic>;
        return _jsonResponse({
          'no': '2026-12-24#1',
          'title': '代填标题',
          'customer': '客户 H',
          'status': '待应答',
          'submitted_by': '内部-01',
          'created_at': '2026-12-24T10:00:00Z',
          'updated_at': '2026-12-24T10:00:00Z',
          'done': false,
        });
      }),
    );
    final ticket = await client.submitTicket(
      title: '代填标题',
      customer: '客户 H',
      submittedBy: '内部-01',
    );
    expect(body!['submitted_by'], '内部-01');
    expect(ticket.submittedBy, '内部-01');
  });
}
