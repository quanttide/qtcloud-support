import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_markdown/flutter_markdown.dart';

import '../api/provider_client.dart';
import '../data/models.dart';
import 'common.dart';

/// 问答屏：FAQ 的唯一在位版本，快路入档 / 修订顶替 / 慢路背书 / 上架撤下。
/// 不并列两版、不提供挑历史版本入口、不给 usage_count 写口。
class QaScreen extends StatefulWidget {
  const QaScreen({super.key, required this.client});

  final ProviderClient client;

  @override
  State<QaScreen> createState() => _QaScreenState();
}

class _QaScreenState extends State<QaScreen> {
  List<Faq> _faqs = [];
  Faq? _selected;
  bool _loading = false;
  String? _error;
  String _filter = '全部';

  static const _filters = ['全部', '已上架', '未上架', '已确认', '未确认'];
  static final _slugRe = RegExp(r'^[a-z0-9][a-z0-9-]*$');

  @override
  void initState() {
    super.initState();
    unawaited(_reload());
  }

  Future<void> _reload({String? selectSlug}) async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final list = await widget.client.listFaqs(includeAll: true);
      if (!mounted) return;
      setState(() {
        _faqs = list;
        if (selectSlug != null) {
          _selected = list.where((f) => f.slug == selectSlug).firstOrNull;
        } else if (_selected != null) {
          _selected = list.where((f) => f.slug == _selected!.slug).firstOrNull;
        }
      });
    } catch (e) {
      if (mounted) setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  List<Faq> get _visible {
    return _faqs.where((f) {
      return switch (_filter) {
        '已上架' => f.published,
        '未上架' => !f.published,
        '已确认' => f.confidence == '已确认',
        '未确认' => f.confidence == '未确认',
        _ => true,
      };
    }).toList();
  }

  Future<void> _run(Future<void> Function() action, String success) async {
    try {
      await action();
      if (!mounted) return;
      showStudioNotice(context, success);
      await _reload();
    } catch (e) {
      if (mounted) showStudioError(context, e);
    }
  }

  Future<void> _openForm({Faq? existing}) async {
    final saved = await showDialog<Faq>(
      context: context,
      builder: (context) => _FaqFormDialog(
        existing: existing,
        slugValid: (s) => _slugRe.hasMatch(s),
      ),
    );
    if (saved == null) return;
    await _run(() async {
      if (existing == null) {
        await widget.client.createFaq(saved);
      } else {
        await widget.client.updateFaq(saved);
      }
    }, existing == null ? '已快路入档（未确认、未上架）' : '已修订，旧版退位');
    if (mounted) await _reload(selectSlug: saved.slug);
  }

  Future<void> _openPromote(Faq faq) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => _PromoteDialog(faq: faq, client: widget.client),
    );
    if (confirmed != true || !mounted) return;
    showStudioNotice(context, '已转已确认');
    await _reload(selectSlug: faq.slug);
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 8),
          child: Row(
            children: [
              const Text(
                '问答（FAQ）',
                style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600),
              ),
              const SizedBox(width: 16),
              Expanded(
                child: Wrap(
                  spacing: 8,
                  children: [
                    for (final f in _filters)
                      ChoiceChip(
                        label: Text(f),
                        selected: _filter == f,
                        onSelected: (_) => setState(() => _filter = f),
                      ),
                  ],
                ),
              ),
              IconButton(
                tooltip: '刷新',
                onPressed: () => unawaited(_reload()),
                icon: const Icon(Icons.refresh),
              ),
              FilledButton.icon(
                onPressed: () => unawaited(_openForm()),
                icon: const Icon(Icons.add),
                label: const Text('新建 FAQ'),
              ),
            ],
          ),
        ),
        Expanded(
          child: statePlaceholder(
            loading: _loading,
            error: _error,
            onRetry: () => unawaited(_reload()),
            emptyText: '还没有 FAQ 条目',
            child: _visible.isEmpty
                ? const Center(child: Text('当前筛选下没有条目'))
                : Row(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      SizedBox(
                        width: 320,
                        child: ListView.separated(
                          padding: const EdgeInsets.all(16),
                          itemCount: _visible.length,
                          separatorBuilder: (_, _) => const SizedBox(height: 8),
                          itemBuilder: (context, i) {
                            final f = _visible[i];
                            final active = f.slug == _selected?.slug;
                            return _FaqTile(
                              faq: f,
                              selected: active,
                              onTap: () => setState(() => _selected = f),
                            );
                          },
                        ),
                      ),
                      const VerticalDivider(width: 1),
                      Expanded(
                        child: _selected == null
                            ? const Center(child: Text('点击左侧条目查看问题、条件分叉与来源。'))
                            : _FaqDetail(
                                faq: _selected!,
                                onEdit: () =>
                                    unawaited(_openForm(existing: _selected)),
                                onPublish: () => unawaited(
                                  _run(
                                    () => widget.client.publishFaq(
                                      _selected!.slug,
                                    ),
                                    '已上架',
                                  ),
                                ),
                                onUnpublish: () => unawaited(
                                  _run(
                                    () => widget.client.unpublishFaq(
                                      _selected!.slug,
                                    ),
                                    '已撤下',
                                  ),
                                ),
                                onPromote: () =>
                                    unawaited(_openPromote(_selected!)),
                              ),
                      ),
                    ],
                  ),
          ),
        ),
      ],
    );
  }
}

class _FaqTile extends StatelessWidget {
  const _FaqTile({
    required this.faq,
    required this.selected,
    required this.onTap,
  });

  final Faq faq;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = selected
        ? Theme.of(context).colorScheme.primary
        : Theme.of(context).dividerColor;
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(8),
      child: Container(
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          border: Border.all(color: color),
          borderRadius: BorderRadius.circular(8),
          color: selected
              ? Theme.of(
                  context,
                ).colorScheme.primaryContainer.withValues(alpha: .35)
              : null,
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              faq.question,
              style: const TextStyle(fontWeight: FontWeight.w600),
            ),
            const SizedBox(height: 4),
            Text(
              '${faq.slug} · ${faq.confidence} · ${faq.published ? "已上架" : "未上架"} · v${faq.version} · 取用 ${faq.usageCount}',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),
      ),
    );
  }
}

class _FaqDetail extends StatelessWidget {
  const _FaqDetail({
    required this.faq,
    required this.onEdit,
    required this.onPublish,
    required this.onUnpublish,
    required this.onPromote,
  });

  final Faq faq;
  final VoidCallback onEdit;
  final VoidCallback onPublish;
  final VoidCallback onUnpublish;
  final VoidCallback onPromote;

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(faq.question, style: Theme.of(context).textTheme.titleLarge),
          const SizedBox(height: 4),
          Text(
            '${faq.slug} · ${faq.confidence} · ${faq.status} · v${faq.version} · 取用 ${faq.usageCount}${faq.blueprintNode == null ? '' : ' · 蓝图 ${faq.blueprintNode}'}',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: 16),
          Wrap(
            spacing: 8,
            children: [
              FilledButton(onPressed: onEdit, child: const Text('修订')),
              if (!faq.published)
                OutlinedButton(onPressed: onPublish, child: const Text('上架'))
              else
                OutlinedButton(onPressed: onUnpublish, child: const Text('撤下')),
              if (faq.confidence == '未确认')
                OutlinedButton(
                  onPressed: onPromote,
                  child: const Text('背书（慢路）'),
                ),
            ],
          ),
          const SizedBox(height: 20),
          _Section(
            title: '默认解答',
            child: MarkdownBody(data: faq.answer),
          ),
          _Section(
            title: '适用条件分叉',
            child: faq.conditions.isEmpty
                ? const Text('无（按默认解答）')
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      for (final c in faq.conditions) ...[
                        Text(
                          '当：${c.when}',
                          style: const TextStyle(fontWeight: FontWeight.w600),
                        ),
                        MarkdownBody(data: c.answer),
                        const SizedBox(height: 8),
                      ],
                    ],
                  ),
          ),
          _Section(
            title: '依据',
            child: Text(faq.basis.isEmpty ? '—' : faq.basis),
          ),
          _Section(
            title: '来源',
            child: faq.sources.isEmpty
                ? const Text('—')
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      for (final s in faq.sources)
                        Text('${s.type} · ${s.ref} · ${s.at}'),
                    ],
                  ),
          ),
        ],
      ),
    );
  }
}

class _Section extends StatelessWidget {
  const _Section({required this.title, required this.child});

  final String title;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(title, style: Theme.of(context).textTheme.labelLarge),
          const SizedBox(height: 4),
          child,
        ],
      ),
    );
  }
}

/// 新建（快路）或修订（整份替换）表单。
class _FaqFormDialog extends StatefulWidget {
  const _FaqFormDialog({this.existing, required this.slugValid});

  final Faq? existing;
  final bool Function(String) slugValid;

  @override
  State<_FaqFormDialog> createState() => _FaqFormDialogState();
}

class _FaqFormDialogState extends State<_FaqFormDialog> {
  final _formKey = GlobalKey<FormState>();
  late final TextEditingController _slug;
  late final TextEditingController _question;
  late final TextEditingController _answer;
  late final TextEditingController _basis;
  final List<(TextEditingController, TextEditingController)> _conditions = [];

  @override
  void initState() {
    super.initState();
    final f = widget.existing;
    _slug = TextEditingController(text: f?.slug ?? '');
    _question = TextEditingController(text: f?.question ?? '');
    _answer = TextEditingController(text: f?.answer ?? '');
    _basis = TextEditingController(text: f?.basis ?? '');
    for (final c in f?.conditions ?? const <FaqCondition>[]) {
      _addCondition(when: c.when, answer: c.answer);
    }
  }

  void _addCondition({String when = '', String answer = ''}) {
    _conditions.add((
      TextEditingController(text: when),
      TextEditingController(text: answer),
    ));
  }

  @override
  void dispose() {
    _slug.dispose();
    _question.dispose();
    _answer.dispose();
    _basis.dispose();
    for (final (w, a) in _conditions) {
      w.dispose();
      a.dispose();
    }
    super.dispose();
  }

  void _submit() {
    if (!_formKey.currentState!.validate()) return;
    Navigator.of(context).pop(
      Faq(
        slug: _slug.text.trim(),
        question: _question.text.trim(),
        answer: _answer.text.trim(),
        conditions: _conditions
            .map(
              (c) => FaqCondition(
                when: c.$1.text.trim(),
                answer: c.$2.text.trim(),
              ),
            )
            .where((c) => c.when.isNotEmpty || c.answer.isNotEmpty)
            .toList(),
        basis: _basis.text.trim(),
        sources: widget.existing?.sources ?? const [],
        confidence: widget.existing?.confidence ?? '未确认',
        status: widget.existing?.status ?? '在位',
        version: widget.existing?.version ?? 1,
        published: widget.existing?.published ?? false,
        usageCount: widget.existing?.usageCount ?? 0,
        publishedAt: widget.existing?.publishedAt,
        blueprintNode: widget.existing?.blueprintNode,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final isEdit = widget.existing != null;
    return AlertDialog(
      title: Text(isEdit ? '修订 FAQ（旧版退位）' : '新建 FAQ（快路）'),
      content: SizedBox(
        width: 560,
        child: Form(
          key: _formKey,
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                TextFormField(
                  controller: _slug,
                  enabled: !isEdit,
                  decoration: const InputDecoration(
                    labelText: 'slug（[a-z0-9][a-z0-9-]*）',
                  ),
                  validator: (v) => widget.slugValid((v ?? '').trim())
                      ? null
                      : '仅允许 [a-z0-9][a-z0-9-]*',
                ),
                const SizedBox(height: 12),
                TextFormField(
                  controller: _question,
                  decoration: const InputDecoration(labelText: '问题'),
                  validator: (v) => (v ?? '').trim().isEmpty ? '问题不能为空' : null,
                ),
                const SizedBox(height: 12),
                TextFormField(
                  controller: _answer,
                  decoration: const InputDecoration(labelText: '默认解答'),
                  minLines: 2,
                  maxLines: 5,
                  validator: (v) =>
                      (v ?? '').trim().isEmpty ? '默认解答不能为空' : null,
                ),
                const SizedBox(height: 12),
                TextFormField(
                  controller: _basis,
                  decoration: const InputDecoration(labelText: '依据'),
                  minLines: 1,
                  maxLines: 3,
                ),
                const SizedBox(height: 16),
                Row(
                  children: [
                    Text(
                      '适用条件分叉',
                      style: Theme.of(context).textTheme.labelLarge,
                    ),
                    const Spacer(),
                    TextButton.icon(
                      onPressed: () => setState(() => _addCondition()),
                      icon: const Icon(Icons.add),
                      label: const Text('加一条'),
                    ),
                  ],
                ),
                for (var i = 0; i < _conditions.length; i++) ...[
                  Row(
                    children: [
                      Expanded(
                        child: TextFormField(
                          controller: _conditions[i].$1,
                          decoration: const InputDecoration(
                            labelText: '当（when）',
                          ),
                        ),
                      ),
                      const SizedBox(width: 8),
                      IconButton(
                        tooltip: '移除条件',
                        onPressed: () => setState(() {
                          final c = _conditions.removeAt(i);
                          c.$1.dispose();
                          c.$2.dispose();
                        }),
                        icon: const Icon(Icons.remove_circle_outline),
                      ),
                    ],
                  ),
                  TextFormField(
                    controller: _conditions[i].$2,
                    decoration: const InputDecoration(labelText: '条件命中的解答'),
                    minLines: 1,
                    maxLines: 3,
                  ),
                  const SizedBox(height: 8),
                ],
              ],
            ),
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('取消'),
        ),
        FilledButton(onPressed: _submit, child: const Text('保存')),
      ],
    );
  }
}

/// 慢路背书：必须由已确认的工单日志来源支撑。
class _PromoteDialog extends StatefulWidget {
  const _PromoteDialog({required this.faq, required this.client});

  final Faq faq;
  final ProviderClient client;

  @override
  State<_PromoteDialog> createState() => _PromoteDialogState();
}

class _PromoteDialogState extends State<_PromoteDialog> {
  final _formKey = GlobalKey<FormState>();
  final _ticketNo = TextEditingController();
  bool _busy = false;

  @override
  void dispose() {
    _ticketNo.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!_formKey.currentState!.validate()) return;
    setState(() => _busy = true);
    try {
      await widget.client.promoteFaq(
        widget.faq.slug,
        sources: [
          FaqSource(
            type: '工单日志',
            ref: _ticketNo.text.trim(),
            at: DateTime.now().toUtc().toIso8601String(),
          ),
        ],
      );
      if (!mounted) return;
      Navigator.of(context).pop(true);
    } catch (e) {
      if (mounted) showStudioError(context, e);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('慢路背书'),
      content: SizedBox(
        width: 400,
        child: Form(
          key: _formKey,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('把「${widget.faq.slug}」标为已确认，需给出经客户确认的工单日志来源。'),
              const SizedBox(height: 16),
              TextFormField(
                controller: _ticketNo,
                decoration: const InputDecoration(
                  labelText: '工单号（如 2026-12-24#1）',
                ),
                validator: (v) => (v ?? '').trim().isEmpty ? '工单号不能为空' : null,
              ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('取消'),
        ),
        FilledButton(
          onPressed: _busy ? null : _submit,
          child: Text(_busy ? '提交中…' : '确认背书'),
        ),
      ],
    );
  }
}
