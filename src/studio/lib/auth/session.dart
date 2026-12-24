// 身份云客户端与登录态：账号密码换 access_token，用作 provider 写面的 Bearer。
//
// INTENT:
//   Core: 让内部支持人员独立登录身份云，拿到令牌后访问 provider 三板块
//   Boundaries: 不在 studio 自建用户表、不发令牌、不缓存令牌到磁盘
//   Constraints: 走 qtcloud-auth OAuth2 password 模式；冷启动 429/5xx 自动重试；
//     身份判定不本地化
//   Assumptions: POST /oauth/token 返回 access_token，GET /healthz 可预热
//   Unresolved: 无
import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;

/// 登录失败：把服务端说法带出来，登录页直接显示。
class AuthException implements Exception {
  const AuthException(this.message);

  final String message;

  @override
  String toString() => message;
}

/// 身份云客户端：只管登录换令牌，不保存状态。
class AuthClient {
  AuthClient({
    required this.baseUrl,
    http.Client? client,
    this.retryDelays = const [
      Duration(seconds: 1),
      Duration(seconds: 2),
      Duration(seconds: 3),
      Duration(seconds: 5),
    ],
    this.requestTimeout = const Duration(seconds: 30),
  }) : _client = client ?? http.Client();

  /// 身份云基址，形如 `https://api.quanttide.com/qtcloud-auth`。
  final String baseUrl;
  final List<Duration> retryDelays;
  final Duration requestTimeout;
  final http.Client _client;

  String get _base => baseUrl.replaceAll(RegExp(r'/+$'), '');

  /// 登录页打开就预热账号系统，把冷启动挡在提交之前；失败不抛错。
  Future<void> warmUp() async {
    final uri = Uri.parse('$_base/healthz');
    for (var attempt = 0; attempt <= retryDelays.length; attempt++) {
      try {
        final res = await _client.get(uri).timeout(requestTimeout);
        if (res.statusCode == 200 || !_isTransient(res.statusCode)) return;
      } on TimeoutException {
        // 冷启动未完，继续重试。
      } on http.ClientException {
        // 网络抖动，继续重试。
      }
      if (attempt < retryDelays.length) {
        await Future<void>.delayed(retryDelays[attempt]);
      }
    }
  }

  /// 账号密码换令牌。
  Future<String> login({
    required String username,
    required String password,
    void Function(String status)? onStatus,
  }) async {
    final uri = Uri.parse('$_base/oauth/token');
    for (var attempt = 0; ; attempt++) {
      http.Response? res;
      try {
        res = await _client
            .post(
              uri,
              headers: const {
                'Content-Type': 'application/x-www-form-urlencoded',
              },
              body: {
                'grant_type': 'password',
                'username': username,
                'password': password,
              },
            )
            .timeout(requestTimeout);
      } on TimeoutException {
        // 按临时失败处理。
      } on http.ClientException catch (e) {
        throw AuthException('无法连接身份云：$e');
      }

      if (res != null) {
        if (res.statusCode == 200) return _parseToken(res.body);
        if (!_isTransient(res.statusCode)) {
          throw AuthException('登录失败（${res.statusCode}）：${_message(res.body)}');
        }
      }
      if (attempt >= retryDelays.length) {
        throw const AuthException('账号系统暂时不可用，请稍后重试');
      }
      onStatus?.call('账号系统正在唤醒，请稍候…');
      await Future<void>.delayed(retryDelays[attempt]);
    }
  }

  String _parseToken(String body) {
    final decoded = jsonDecode(body);
    if (decoded is! Map<String, dynamic>) {
      throw const AuthException('登录响应不是对象');
    }
    final token = decoded['access_token'];
    if (token is! String || token.isEmpty) {
      throw const AuthException('登录响应缺少 access_token');
    }
    return token;
  }

  bool _isTransient(int status) => status == 429 || status >= 500;

  String _message(String body) {
    try {
      final decoded = jsonDecode(body);
      if (decoded is Map<String, dynamic>) {
        for (final key in const ['error_description', 'error', 'message']) {
          final value = decoded[key];
          if (value is String && value.isNotEmpty) return value;
        }
      }
    } on FormatException {
      // 不是 JSON 就给原文。
    }
    return body.isEmpty ? '无响应体' : body;
  }
}

/// 登录态：令牌与登录身份名只在内存，退出即清。
class SessionController extends ChangeNotifier {
  String? _token;
  String _name = '';

  String? get token => _token;
  String get name => _name;
  bool get signedIn => _token != null;

  void signIn(String token, {String name = ''}) {
    if (_token == token && _name == name) return;
    _token = token;
    _name = name;
    notifyListeners();
  }

  void signOut() {
    if (_token == null && _name.isEmpty) return;
    _token = null;
    _name = '';
    notifyListeners();
  }
}
