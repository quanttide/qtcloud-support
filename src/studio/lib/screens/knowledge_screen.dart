import 'dart:async';

import 'package:flutter/material.dart';

import '../api/provider_client.dart';
import '../data/models.dart';
import 'common.dart';

/// 知识库屏：服务蓝图只读视图（阶段 × 四泳道 + 挂载问答 + 缺口），不做图上编辑。
class KnowledgeScreen extends StatefulWidget {
  const KnowledgeScreen({super.key, required this.client});

  final ProviderClient client;

  @override
  State<KnowledgeScreen> createState() => _KnowledgeScreenState();
}

class _KnowledgeScreenState extends State<KnowledgeScreen> {
  Blueprint? _blueprint;
  List<BlueprintGap> _gaps = [];
  bool _loading = false;
  String? _error;
  String _view = 'service';

  @override
  void initState() {
    super.initState();
    unawaited(_reload());
  }

  Future<void> _reload() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final bp = await widget.client.getBlueprint(view: _view);
      final gaps = _view == 'service'
          ? await widget.client.getBlueprintMissing()
          : const <BlueprintGap>[];
      if (!mounted) return;
      setState(() {
        _blueprint = bp;
        _gaps = gaps;
      });
    } catch (e) {
      if (mounted) setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _loading = false);
    }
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
                '知识库 · 服务蓝图（只读）',
                style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600),
              ),
              const SizedBox(width: 16),
              SegmentedButton<String>(
                segments: const [
                  ButtonSegment(value: 'service', label: Text('服务侧')),
                  ButtonSegment(value: 'journey', label: Text('客户旅程')),
                ],
                selected: {_view},
                onSelectionChanged: (s) {
                  setState(() => _view = s.first);
                  unawaited(_reload());
                },
              ),
              const Spacer(),
              IconButton(
                tooltip: '刷新',
                onPressed: () => unawaited(_reload()),
                icon: const Icon(Icons.refresh),
              ),
            ],
          ),
        ),
        Expanded(
          child: statePlaceholder(
            loading: _loading,
            error: _error,
            onRetry: () => unawaited(_reload()),
            emptyText: '蓝图骨架尚未建立',
            child: _blueprint == null || _blueprint!.stages.isEmpty
                ? const Center(
                    child: Text('蓝图骨架尚未建立： stages 为空，先经 provider 建阶段与节点。'),
                  )
                : ListView(
                    padding: const EdgeInsets.all(16),
                    children: [
                      for (final st
                          in _blueprint!.stages.toList()
                            ..sort((a, b) => a.order.compareTo(b.order)))
                        _StageCard(
                          stage: st,
                          lanes: _blueprint!.lanes,
                          nodes: _blueprint!.nodes
                              .where((n) => n.stage == st.stage)
                              .toList(),
                        ),
                      if (_gaps.isNotEmpty) ...[
                        const SizedBox(height: 16),
                        Text(
                          '缺口（未闭环）',
                          style: Theme.of(context).textTheme.titleMedium,
                        ),
                        const SizedBox(height: 8),
                        for (final g in _gaps)
                          ListTile(
                            dense: true,
                            shape: RoundedRectangleBorder(
                              borderRadius: BorderRadius.circular(8),
                              side: BorderSide(
                                color: Theme.of(context).dividerColor,
                              ),
                            ),
                            title: Text(
                              '${g.id} · ${g.kind}缺口 · ${laneLabels[g.lane] ?? g.lane}',
                            ),
                            subtitle: Text(
                              '${g.node}${g.question.isEmpty ? '' : ' · ${g.question}'}',
                            ),
                          ),
                      ],
                    ],
                  ),
          ),
        ),
      ],
    );
  }
}

class _StageCard extends StatelessWidget {
  const _StageCard({
    required this.stage,
    required this.lanes,
    required this.nodes,
  });

  final BlueprintStage stage;
  final List<String> lanes;
  final List<BlueprintNodeView> nodes;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Card(
      margin: const EdgeInsets.only(bottom: 16),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              '${stage.order}. ${stage.title}（${stage.stage}）',
              style: theme.textTheme.titleMedium,
            ),
            const SizedBox(height: 12),
            for (final lane in lanes) ...[
              if (lane == 'backstage') ...[
                const Divider(height: 16),
                Center(
                  child: Text(
                    '── 可见线（线上前台 / 线下后台）──',
                    style: theme.textTheme.labelSmall,
                  ),
                ),
                const SizedBox(height: 8),
              ],
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SizedBox(
                      width: 140,
                      child: Text(
                        laneLabels[lane] ?? lane,
                        style: theme.textTheme.labelLarge,
                      ),
                    ),
                    Expanded(
                      child: _LaneNodes(
                        nodes: nodes.where((n) => n.lane == lane).toList(),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _LaneNodes extends StatelessWidget {
  const _LaneNodes({required this.nodes});

  final List<BlueprintNodeView> nodes;

  @override
  Widget build(BuildContext context) {
    if (nodes.isEmpty) {
      return Text('（空）', style: Theme.of(context).textTheme.bodySmall);
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final n in nodes)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: Container(
              width: double.infinity,
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                border: Border.all(color: Theme.of(context).dividerColor),
                borderRadius: BorderRadius.circular(8),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    n.node,
                    style: const TextStyle(fontWeight: FontWeight.w600),
                  ),
                  if (n.faqs.isNotEmpty)
                    for (final f in n.faqs)
                      Padding(
                        padding: const EdgeInsets.only(top: 2),
                        child: Text(
                          '问答：${f.slug} · ${f.question}（${f.confidence}，取用 ${f.usageCount}）',
                          style: Theme.of(context).textTheme.bodySmall,
                        ),
                      ),
                  if (n.tickets.isNotEmpty)
                    Padding(
                      padding: const EdgeInsets.only(top: 2),
                      child: Text(
                        '关联工单：${n.tickets.join('、')}',
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                    ),
                  if (n.gaps.isNotEmpty)
                    Padding(
                      padding: const EdgeInsets.only(top: 2),
                      child: Text(
                        '缺口：${n.gaps.map((g) => '${g.id}(${g.kind})').join('、')}',
                        style: Theme.of(context).textTheme.bodySmall,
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
