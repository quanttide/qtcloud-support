import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';

import 'api/provider_client.dart';
import 'auth/session.dart';
import 'config.dart';
import 'screens/home_screen.dart';
import 'screens/login_screen.dart';

/// Studio 外壳：未登录进登录页，登录后按令牌建 provider 客户端进入三板块。
///
/// INTENT:
///   Core: 把身份云登录态与 provider 数据面客户端接起来，驱动登录页 ↔ 工作台切换
///   Boundaries: 不持久化令牌、不自建用户体系、不展示客户门户
///   Constraints: 登录态变化才重建客户端；基址缺失给明确提示而非白屏
///   Assumptions: StudioConfig 由 --dart-define 注入
///   Unresolved: 无
class SupportStudioApp extends StatefulWidget {
  const SupportStudioApp({super.key, required this.config});

  final StudioConfig config;

  @override
  State<SupportStudioApp> createState() => _SupportStudioAppState();
}

class _SupportStudioAppState extends State<SupportStudioApp> {
  final SessionController _session = SessionController();
  ProviderClient? _client;

  @override
  void initState() {
    super.initState();
    _session.addListener(_syncClient);
  }

  @override
  void dispose() {
    _session.removeListener(_syncClient);
    _session.dispose();
    super.dispose();
  }

  void _syncClient() {
    final token = _session.token;
    if (token == null) {
      _client = null;
      return;
    }
    _client = ProviderClient(baseUrl: widget.config.apiBase, token: token);
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: '量潮客户支持云 Studio',
      locale: const Locale('zh', 'CN'),
      supportedLocales: const [Locale('zh', 'CN'), Locale('en')],
      localizationsDelegates: const [
        GlobalMaterialLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
      ],
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: const Color(0xFF0969DA)),
        useMaterial3: true,
      ),
      home: _home(),
    );
  }

  Widget _home() {
    final config = widget.config;
    if (config.apiBase.isEmpty || config.authBase.isEmpty) {
      return Scaffold(
        appBar: AppBar(title: const Text('量潮客户支持云 · Studio')),
        body: const Padding(
          padding: EdgeInsets.all(24),
          child: Text(
            '未配置地址：需要 --dart-define=QTCLOUD_SUPPORT_API_BASE 与 QTCLOUD_AUTH_BASE_URL',
          ),
        ),
      );
    }
    return ListenableBuilder(
      listenable: _session,
      builder: (context, _) {
        final client = _client;
        if (!_session.signedIn || client == null) {
          return LoginScreen(
            auth: AuthClient(baseUrl: config.authBase),
            onLoggedIn: (token, username) =>
                _session.signIn(token, name: username),
          );
        }
        return HomeScreen(
          client: client,
          username: _session.name,
          onSignOut: _session.signOut,
        );
      },
    );
  }
}
