import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../data/models.dart';
import '../../data/panel.dart';
import '../../l10n/app_localizations.dart';
import '../palette.dart';
import '../shell.dart';
import '../errors.dart';
import '../widgets.dart';

/// A group's scores over today, 7 or 30 days: the whole group, its sub-groups,
/// and members with the lowest first.
class ReportsPage extends StatefulWidget {
  const ReportsPage({super.key, required this.panel});

  final Panel panel;

  @override
  State<ReportsPage> createState() => _ReportsPageState();
}

class _ReportsPageState extends State<ReportsPage> {
  String? _groupId;
  int _days = 7;

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PageHeader(title: t.navReports, subtitle: t.scoresOnly),
        Expanded(
          child: Loader<List<GroupNode>>(
            load: widget.panel.groupTree,
            builder: (context, groups, _) {
              if (groups.isEmpty) {
                return Padding(padding: const EdgeInsets.symmetric(horizontal: 28), child: EmptyNote(t.noGroups));
              }
              final id = _groupId ?? groups.first.id;
              return ListView(
                padding: const EdgeInsets.fromLTRB(28, 4, 28, 24),
                children: [
                  Row(
                    children: [
                      SizedBox(
                        width: 320,
                        child: DropdownButtonFormField<String>(
                          initialValue: id,
                          isExpanded: true,
                          decoration: const InputDecoration(contentPadding: EdgeInsets.symmetric(horizontal: 12, vertical: 8)),
                          items: [
                            for (final g in groups)
                              DropdownMenuItem(
                                value: g.id,
                                child: Text('${'   ' * g.depth}${g.name}', overflow: TextOverflow.ellipsis),
                              ),
                          ],
                          onChanged: (v) => setState(() => _groupId = v),
                        ),
                      ),
                      const Spacer(),
                      SegmentedButton<int>(
                        segments: [
                          ButtonSegment(value: 1, label: Text(t.periodDay)),
                          ButtonSegment(value: 7, label: Text(t.periodWeek)),
                          ButtonSegment(value: 30, label: Text(t.periodMonth)),
                        ],
                        selected: {_days},
                        showSelectedIcon: false,
                        onSelectionChanged: (s) => setState(() => _days = s.first),
                      ),
                    ],
                  ),
                  const SizedBox(height: 16),
                  Loader<GroupReport>(
                    key: ValueKey('$id-$_days'),
                    load: () {
                      final r = lastDays(_days);
                      return widget.panel.groupReport(id, from: r.from, to: r.to);
                    },
                    builder: (context, rep, _) => _ReportBody(report: rep),
                  ),
                ],
              );
            },
          ),
        ),
      ],
    );
  }
}

class _ReportBody extends StatelessWidget {
  const _ReportBody({required this.report});

  final GroupReport report;

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    final f = Fmt(context);
    final members = [...report.members]..sort((a, b) => (a.score.percent ?? -1).compareTo(b.score.percent ?? -1));
    Widget row(String title, String sub, Score s, {String? copyId}) => Container(
      constraints: const BoxConstraints(minHeight: 48),
      padding: const EdgeInsets.symmetric(vertical: 8),
      decoration: BoxDecoration(
        border: Border(top: BorderSide(color: p.line)),
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: TextStyle(fontSize: 14.5, color: p.text, fontWeight: FontWeight.w500),
                ),
                Text(sub, style: TextStyle(fontSize: 13, color: p.muted)),
              ],
            ),
          ),
          if (copyId != null)
            IconButton(
              tooltip: '${t.copy}: ${shortId(copyId)}',
              iconSize: 16,
              onPressed: () {
                Clipboard.setData(ClipboardData(text: copyId));
                showDone(context, t.copied);
              },
              icon: Icon(Icons.copy, color: p.muted),
            ),
          ScoreBar(percent: s.percent),
          const SizedBox(width: 12),
          SizedBox(
            width: 48,
            child: Text(
              f.percent(s.percent),
              textAlign: TextAlign.right,
              style: TextStyle(fontWeight: FontWeight.w600, color: p.text),
            ),
          ),
        ],
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PanelCard(
          title: t.wholeGroup,
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              Text(
                f.percent(report.score.percent),
                style: TextStyle(fontSize: 34, fontWeight: FontWeight.w600, color: p.text, height: 1),
              ),
              const SizedBox(width: 12),
              Text('${f.num(report.score.done)} / ${f.num(report.score.total)}', style: TextStyle(fontSize: 15, color: p.muted)),
              const SizedBox(width: 20),
              Expanded(
                child: ScoreBar(percent: report.score.percent, width: double.infinity),
              ),
            ],
          ),
        ),
        if (report.subGroups.isNotEmpty) ...[
          const SizedBox(height: 16),
          PanelCard(
            title: t.subGroups,
            child: Column(children: [for (final s in report.subGroups) row(s.name, t.membersCount(s.members), s.score)]),
          ),
        ],
        const SizedBox(height: 16),
        PanelCard(
          title: t.members,
          child: members.isEmpty
              ? EmptyNote(t.noMembers)
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(t.orderHint, style: TextStyle(fontSize: 13, color: p.muted)),
                    const SizedBox(height: 6),
                    for (final m in members)
                      row(
                        m.displayName.isEmpty ? shortId(m.accountId) : m.displayName,
                        '${shortId(m.accountId)} · ${t.daysActive(m.daysActive)}',
                        m.score,
                        copyId: m.accountId,
                      ),
                  ],
                ),
        ),
      ],
    );
  }
}
