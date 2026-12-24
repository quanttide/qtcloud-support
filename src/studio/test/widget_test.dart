import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_support_studio/app.dart';
import 'package:qtcloud_support_studio/config.dart';

void main() {
  testWidgets('未登录时显示登录页', (tester) async {
    await tester.pumpWidget(
      SupportStudioApp(
        config: const StudioConfig(
          apiBase: 'https://api.example.com/qtcloud-support',
          authBase: 'https://api.example.com/qtcloud-auth',
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('量潮客户支持云 · Studio'), findsOneWidget);
    expect(find.text('登录后进入工作台'), findsOneWidget);
    expect(find.byKey(const Key('login-username-field')), findsOneWidget);
    expect(find.byKey(const Key('login-password-field')), findsOneWidget);
  });

  testWidgets('缺少基址配置时给出明确提示', (tester) async {
    await tester.pumpWidget(
      const SupportStudioApp(
        config: StudioConfig(apiBase: '', authBase: ''),
      ),
    );
    expect(find.textContaining('未配置地址'), findsOneWidget);
  });
}
