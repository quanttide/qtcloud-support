import 'dart:async';

import 'package:flutter/material.dart';

import '../api/provider_client.dart';
import '../data/models.dart';
import 'common.dart';

/// 工单屏：工单清单 + 工作日志四栏位（只增不改）+ 四格结局 + 客户两个动作。
/// 界面上不存在「编辑日志」入口；结局与状态一律同权重、无警示色。
class TicketScreen extends StatefulWidget {
  const TicketScreen({super.key, required this.client});

  final ProviderClient client;

  @override
  State<TicketScreen> createState() => _TicketScreenState();
}

class _TicketScreenState extends State<TicketScreen> {
  List<Ticket> _tickets = [];
  TicketDetail? _detail;
  bool _loading = false;
  String? _error;
  String? _statusFilter;
  String? _outcomeFilter;

  @override
  void initState() {
    super.initState();
    unawaited(_reload());
  }

  Future<void> _reload({String? selectNo}) async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final list = await widget.client.listTickets(
        status: _statusFilter,
        outcome: _outcomeFilter,
      );
      if (!mounted) return;
      setState(() => _tickets = list);
      final no = selectNo ?? _detail?.ticket.no;
      if (no != null && list.any((t) => t.no == no)) {
        await _select(no);
      } else {
        setState(() => _detail = null);
      }
    } catch (e) {
      if (mounted) setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _select(String no) async {
    try {
      final detail = await widget.client.getTicket(no);
      if (mounted) setState(() => _detail = detail);
    } catch (e) {
      if (mounted) showStudioError(context, e);
    }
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

  Future<void> _openSubmit() async {
    final created = await showDialog<Ticket>(
      context: context,
      builder: (context) => const _SubmitTicketDialog(),
    );
    if (created == null) return;
    await _run(
      () async => widget.client.submitTicket(
        title: created.title,
        customer: created.customer,
        submittedBy: created.submittedBy,
      ),
      '工单已提交：${created.title}',
    );
  }

  Future<void> _openAppendLog(TicketDetail detail) async {
    final fields = await showDialog<_LogFields>(
      context: context,
      builder: (context) => const _AppendLogDialog(),
    );
    if (fields == null) return;
    await _run(
      () async => widget.client.appendLog(
        detail.ticket.no,
        asked: fields.asked,
        answered: fields.answered,
        basis: fields.basis,
        outcome: fields.outcome,
      ),
      '工作日志已追加（只增不改）',
    );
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
                '工单',
                style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600),
              ),
              const SizedBox(width: 16),
              DropdownButton<String?>(
                value: _statusFilter,
                hint: const Text('全部状态'),
                items: [
                  const DropdownMenuItem<String?>(
                    value: null,
                    child: Text('全部状态'),
                  ),
                  for (final s in ticketStatuses)
                    DropdownMenuItem<String?>(value: s, child: Text(s)),
                ],
                onChanged: (v) {
                  setState(() => _statusFilter = v);
                  unawaited(_reload());
                },
              ),
              const SizedBox(width: 12),
              DropdownButton<String?>(
                value: _outcomeFilter,
                hint: const Text('全部结局'),
                items: [
                  const DropdownMenuItem<String?>(
                    value: null,
                    child: Text('全部结局'),
                  ),
                  for (final o in outcomes)
                    DropdownMenuItem<String?>(value: o, child: Text(o)),
                ],
                onChanged: (v) {
                  setState(() => _outcomeFilter = v);
                  unawaited(_reload());
                },
              ),
              const Spacer(),
              IconButton(
                tooltip: '刷新',
                onPressed: () => unawaited(_reload()),
                icon: const Icon(Icons.refresh),
              ),
              FilledButton.icon(
                onPressed: () => unawaited(_openSubmit()),
                icon: const Icon(Icons.add),
                label: const Text('提工单'),
              ),
            ],
          ),
        ),
        Expanded(
          child: statePlaceholder(
            loading: _loading,
            error: _error,
            onRetry: () => unawaited(_reload()),
            emptyText: '还没有工单',
            child: _tickets.isEmpty
                ? const Center(child: Text('当前筛选下没有工单'))
                : Row(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      SizedBox(
                        width: 340,
                        child: ListView.separated(
                          padding: const EdgeInsets.all(16),
                          itemCount: _tickets.length,
                          separatorBuilder: (_, _) => const SizedBox(height: 8),
                          itemBuilder: (context, i) {
                            final t = _tickets[i];
                            return _TicketTile(
                              ticket: t,
                              selected: t.no == _detail?.ticket.no,
                              onTap: () => unawaited(_select(t.no)),
                            );
                          },
                        ),
                      ),
                      const VerticalDivider(width: 1),
                      Expanded(
                        child: _detail == null
                            ? const Center(child: Text('点击左侧工单查看工作日志与操作。'))
                            : _TicketDetailPane(
                                detail: _detail!,
                                onAppendLog: () =>
                                    unawaited(_openAppendLog(_detail!)),
                                onClose: (o) => unawaited(
                                  _run(
                                    () => widget.client.closeTicket(
                                      _detail!.ticket.no,
                                      o,
                                    ),
                                    '已收格：$o',
                                  ),
                                ),
                                onConfirm: () => unawaited(
                                  _run(
                                    () => widget.client.confirmTicket(
                                      _detail!.ticket.no,
                                    ),
                                    '已确认该工单的日志',
                                  ),
                                ),
                                onDecline: () => unawaited(
                                  _run(
                                    () => widget.client.declineTicket(
                                      _detail!.ticket.no,
                                    ),
                                    '已记「不用了」',
                                  ),
                                ),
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

class _TicketTile extends StatelessWidget {
  const _TicketTile({
    required this.ticket,
    required this.selected,
    required this.onTap,
  });

  final Ticket ticket;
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
              ticket.title,
              style: const TextStyle(fontWeight: FontWeight.w600),
            ),
            const SizedBox(height: 4),
            Text(
              '${ticket.no} · ${ticket.customer} · ${ticket.status}${ticket.outcome == null ? '' : ' · ${ticket.outcome}'}${ticket.done ? ' · 办完' : ''}',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),
      ),
    );
  }
}

class _TicketDetailPane extends StatelessWidget {
  const _TicketDetailPane({
    required this.detail,
    required this.onAppendLog,
    required this.onClose,
    required this.onConfirm,
    required this.onDecline,
  });

  final TicketDetail detail;
  final VoidCallback onAppendLog;
  final void Function(String outcome) onClose;
  final VoidCallback onConfirm;
  final VoidCallback onDecline;

  @override
  Widget build(BuildContext context) {
    final t = detail.ticket;
    final theme = Theme.of(context);
    return SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('${t.no} · ${t.title}', style: theme.textTheme.titleLarge),
          const SizedBox(height: 4),
          Text(
            '客户：${t.customer} · 状态：${t.status}'
            '${t.outcome == null ? '' : ' · 结局：${t.outcome}'}'
            '${t.submittedBy == null ? '' : ' · 代填：${t.submittedBy}'}'
            ' · ${t.done ? '办完' : '未办完'}',
            style: theme.textTheme.bodySmall,
          ),
          const SizedBox(height: 16),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              FilledButton(onPressed: onAppendLog, child: const Text('追加工作日志')),
              const SizedBox(width: 8),
              const Text('收格（四格平权）：'),
              for (final o in outcomes)
                outcomeButton(label: o, onPressed: () => onClose(o)),
              const SizedBox(width: 8),
              const Text('客户动作：'),
              outcomeButton(label: '确认', onPressed: onConfirm),
              outcomeButton(label: '不用了', onPressed: onDecline),
            ],
          ),
          const SizedBox(height: 20),
          Text(
            '工作日志（只增不改，共 ${detail.logs.length} 条）',
            style: theme.textTheme.titleMedium,
          ),
          const SizedBox(height: 8),
          if (detail.logs.isEmpty)
            const Text('还没有工作日志：登记日志后再送客户确认。')
          else
            ...detail.logs.map((log) => _LogCard(log: log)),
        ],
      ),
    );
  }
}

class _LogCard extends StatelessWidget {
  const _LogCard({required this.log});

  final TicketLog log;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Card(
      margin: const EdgeInsets.only(bottom: 10),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              '第 ${log.seq} 条 · ${log.at} · ${log.actor}'
              '${log.confirmed ? ' · 已背书' : ' · 未确认'}'
              '${log.outcome == null ? '' : ' · ${log.outcome}'}'
              '${log.corrects == null ? '' : ' · 更正第 ${log.corrects} 条'}',
              style: theme.textTheme.bodySmall,
            ),
            const SizedBox(height: 8),
            Text('问了什么：${log.asked}'),
            const SizedBox(height: 4),
            Text('答了什么：${log.answered}'),
            const SizedBox(height: 4),
            Text('依据：${log.basis}'),
          ],
        ),
      ),
    );
  }
}

class _SubmitTicketDialog extends StatefulWidget {
  const _SubmitTicketDialog();

  @override
  State<_SubmitTicketDialog> createState() => _SubmitTicketDialogState();
}

class _SubmitTicketDialogState extends State<_SubmitTicketDialog> {
  final _formKey = GlobalKey<FormState>();
  final _title = TextEditingController();
  final _customer = TextEditingController();
  final _submittedBy = TextEditingController();

  @override
  void dispose() {
    _title.dispose();
    _customer.dispose();
    _submittedBy.dispose();
    super.dispose();
  }

  void _submit() {
    if (!_formKey.currentState!.validate()) return;
    Navigator.of(context).pop(
      Ticket(
        no: '',
        title: _title.text.trim(),
        customer: _customer.text.trim(),
        submittedBy: _submittedBy.text.trim().isEmpty
            ? null
            : _submittedBy.text.trim(),
        status: '待应答',
        createdAt: '',
        updatedAt: '',
        done: false,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('提工单'),
      content: SizedBox(
        width: 460,
        child: Form(
          key: _formKey,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextFormField(
                controller: _title,
                decoration: const InputDecoration(labelText: '标题'),
                validator: (v) => (v ?? '').trim().isEmpty ? '标题不能为空' : null,
              ),
              const SizedBox(height: 12),
              TextFormField(
                controller: _customer,
                decoration: const InputDecoration(labelText: '客户代号（脱敏）'),
                validator: (v) => (v ?? '').trim().isEmpty ? '客户代号不能为空' : null,
              ),
              const SizedBox(height: 12),
              TextFormField(
                controller: _submittedBy,
                decoration: const InputDecoration(labelText: '代填提交人（可空；外提不填）'),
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
        FilledButton(onPressed: _submit, child: const Text('提交')),
      ],
    );
  }
}

class _LogFields {
  const _LogFields({
    required this.asked,
    required this.answered,
    required this.basis,
    this.outcome,
  });

  final String asked;
  final String answered;
  final String basis;
  final String? outcome;
}

class _AppendLogDialog extends StatefulWidget {
  const _AppendLogDialog();

  @override
  State<_AppendLogDialog> createState() => _AppendLogDialogState();
}

class _AppendLogDialogState extends State<_AppendLogDialog> {
  final _formKey = GlobalKey<FormState>();
  final _asked = TextEditingController();
  final _answered = TextEditingController();
  final _basis = TextEditingController();
  String? _outcome;

  @override
  void dispose() {
    _asked.dispose();
    _answered.dispose();
    _basis.dispose();
    super.dispose();
  }

  void _submit() {
    if (!_formKey.currentState!.validate()) return;
    Navigator.of(context).pop(
      _LogFields(
        asked: _asked.text.trim(),
        answered: _answered.text.trim(),
        basis: _basis.text.trim(),
        outcome: _outcome,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('追加工作日志'),
      content: SizedBox(
        width: 520,
        child: Form(
          key: _formKey,
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                TextFormField(
                  controller: _asked,
                  decoration: const InputDecoration(labelText: '问了什么'),
                  minLines: 1,
                  maxLines: 3,
                  validator: (v) =>
                      (v ?? '').trim().isEmpty ? '问了什么不能为空' : null,
                ),
                const SizedBox(height: 12),
                TextFormField(
                  controller: _answered,
                  decoration: const InputDecoration(labelText: '答了什么'),
                  minLines: 1,
                  maxLines: 3,
                  validator: (v) =>
                      (v ?? '').trim().isEmpty ? '答了什么不能为空' : null,
                ),
                const SizedBox(height: 12),
                TextFormField(
                  controller: _basis,
                  decoration: const InputDecoration(labelText: '依据'),
                  minLines: 1,
                  maxLines: 3,
                  validator: (v) => (v ?? '').trim().isEmpty ? '依据不能为空' : null,
                ),
                const SizedBox(height: 12),
                DropdownButtonFormField<String?>(
                  initialValue: _outcome,
                  decoration: const InputDecoration(labelText: '结局（可空）'),
                  items: [
                    const DropdownMenuItem<String?>(
                      value: null,
                      child: Text('不填'),
                    ),
                    for (final o in outcomes)
                      DropdownMenuItem<String?>(value: o, child: Text(o)),
                  ],
                  onChanged: (v) => setState(() => _outcome = v),
                ),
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
        FilledButton(onPressed: _submit, child: const Text('追加')),
      ],
    );
  }
}
