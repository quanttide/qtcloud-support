import 'package:flutter/material.dart';

/// 把「空列表」与「加载失败」分开呈现：错误态必须可重试，不静默伪装成空数据。
Widget statePlaceholder({
  required bool loading,
  required String? error,
  required VoidCallback onRetry,
  required String emptyText,
  required Widget child,
}) {
  if (loading) {
    return const Center(child: CircularProgressIndicator());
  }
  if (error != null) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text('加载失败：$error', textAlign: TextAlign.center),
            const SizedBox(height: 12),
            OutlinedButton(onPressed: onRetry, child: const Text('重试')),
          ],
        ),
      ),
    );
  }
  return child;
}

void showStudioError(BuildContext context, Object error) {
  ScaffoldMessenger.of(context)
    ..hideCurrentSnackBar()
    ..showSnackBar(SnackBar(content: Text('操作失败：$error')));
}

void showStudioNotice(BuildContext context, String message) {
  ScaffoldMessenger.of(context)
    ..hideCurrentSnackBar()
    ..showSnackBar(SnackBar(content: Text(message)));
}

/// 四格结局一律同组件同权重：不按结局分颜色，不用警示色。
Widget outcomeButton({
  required String label,
  required VoidCallback? onPressed,
}) {
  return OutlinedButton(onPressed: onPressed, child: Text(label));
}
