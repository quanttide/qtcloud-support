import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qtcloud_support_studio/auth/session.dart';
import 'package:qtcloud_support_studio/config.dart';

http.Response _jsonResponse(Object body, [int status = 200]) =>
    http.Response.bytes(
      utf8.encode(jsonEncode(body)),
      status,
      headers: {'content-type': 'application/json; charset=utf-8'},
    );

void main() {
  test('身份云 OAuth2 password 登录返回 access_token', () async {
    final auth = AuthClient(
      baseUrl: 'https://api.example.com/qtcloud-auth',
      retryDelays: const [],
      client: MockClient((req) async {
        expect(req.url.path, '/qtcloud-auth/oauth/token');
        expect(req.body, contains('grant_type=password'));
        expect(req.body, contains('username=alice'));
        expect(req.body, contains('password=secret'));
        return _jsonResponse({'access_token': 'qtpat_abc'});
      }),
    );
    final token = await auth.login(username: 'alice', password: 'secret');
    expect(token, 'qtpat_abc');
  });

  test('登录失败带出服务端 error_description', () async {
    final auth = AuthClient(
      baseUrl: 'https://api.example.com/qtcloud-auth',
      retryDelays: const [],
      client: MockClient(
        (_) async => _jsonResponse({
          'error': 'invalid_grant',
          'error_description': '用户名或密码错误',
        }, 400),
      ),
    );
    await expectLater(
      auth.login(username: 'alice', password: 'bad'),
      throwsA(
        isA<AuthException>().having(
          (e) => e.message,
          'message',
          contains('用户名或密码错误'),
        ),
      ),
    );
  });

  test('登录态只在内存，退出即清', () {
    final session = SessionController();
    expect(session.signedIn, isFalse);
    session.signIn('qtpat_abc', name: 'alice');
    expect(session.signedIn, isTrue);
    expect(session.name, 'alice');
    session.signOut();
    expect(session.signedIn, isFalse);
    expect(session.name, isEmpty);
  });

  test('身份云基址按网关 origin 派生', () {
    expect(
      StudioConfig.deriveAuthBase('https://api.quanttide.com/qtcloud-support'),
      'https://api.quanttide.com/qtcloud-auth',
    );
  });
}
