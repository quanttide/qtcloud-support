import 'dart:async';

import 'package:flutter/material.dart';

import '../auth/session.dart';

/// 登录页：账号密码换令牌，成功后由外壳切进三板块工作台。
class LoginScreen extends StatefulWidget {
  const LoginScreen({super.key, required this.auth, required this.onLoggedIn});

  final AuthClient auth;
  final void Function(String token, String username) onLoggedIn;

  @override
  State<LoginScreen> createState() => _LoginScreenState();
}

class _LoginScreenState extends State<LoginScreen> {
  final _formKey = GlobalKey<FormState>();
  final _username = TextEditingController();
  final _password = TextEditingController();
  bool _busy = false;
  String? _error;
  String? _status;

  @override
  void initState() {
    super.initState();
    unawaited(widget.auth.warmUp());
  }

  @override
  void dispose() {
    _username.dispose();
    _password.dispose();
    super.dispose();
  }

  Future<void> _login() async {
    if (!_formKey.currentState!.validate()) return;
    setState(() {
      _busy = true;
      _error = null;
      _status = null;
    });
    try {
      final username = _username.text.trim();
      final token = await widget.auth.login(
        username: username,
        password: _password.text,
        onStatus: (status) {
          if (mounted) setState(() => _status = status);
        },
      );
      if (!mounted) return;
      widget.onLoggedIn(token, username);
    } catch (e) {
      if (mounted) {
        setState(() {
          _error = e.toString();
          _status = null;
        });
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Scaffold(
      appBar: AppBar(title: const Text('量潮客户支持云 · Studio')),
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 420),
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: Form(
              key: _formKey,
              child: Card(
                margin: EdgeInsets.zero,
                child: Padding(
                  padding: const EdgeInsets.all(26),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Text('登录后进入工作台', style: theme.textTheme.titleLarge),
                      const SizedBox(height: 8),
                      Text(
                        '工单、工作日志与方案维护走 provider 数据面，'
                        '身份由身份云校验，本界面不做注册与令牌管理。',
                        style: theme.textTheme.bodyMedium,
                      ),
                      const SizedBox(height: 24),
                      TextFormField(
                        key: const Key('login-username-field'),
                        controller: _username,
                        decoration: const InputDecoration(
                          labelText: '用户名',
                          border: OutlineInputBorder(),
                        ),
                        autofillHints: const [AutofillHints.username],
                        validator: (v) =>
                            (v ?? '').trim().isEmpty ? '用户名不能为空' : null,
                      ),
                      const SizedBox(height: 16),
                      TextFormField(
                        key: const Key('login-password-field'),
                        controller: _password,
                        obscureText: true,
                        decoration: const InputDecoration(
                          labelText: '密码',
                          border: OutlineInputBorder(),
                        ),
                        autofillHints: const [AutofillHints.password],
                        validator: (v) => (v ?? '').isEmpty ? '密码不能为空' : null,
                        onFieldSubmitted: (_) => _login(),
                      ),
                      if (_status != null) ...[
                        const SizedBox(height: 14),
                        Row(
                          children: [
                            const SizedBox(
                              width: 16,
                              height: 16,
                              child: CircularProgressIndicator(strokeWidth: 2),
                            ),
                            const SizedBox(width: 8),
                            Expanded(child: Text(_status!)),
                          ],
                        ),
                      ],
                      if (_error != null) ...[
                        const SizedBox(height: 14),
                        Text(
                          _error!,
                          style: TextStyle(
                            color: theme.colorScheme.error,
                            fontSize: 14,
                          ),
                        ),
                      ],
                      const SizedBox(height: 22),
                      FilledButton(
                        onPressed: _busy ? null : _login,
                        child: Text(_busy ? '登录中…' : '登录'),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
