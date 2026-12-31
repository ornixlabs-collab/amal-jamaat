import 'package:material_ui/material_ui.dart';

import '../../data/models.dart';
import '../../data/panel.dart';
import '../../l10n/app_localizations.dart';
import '../audit_text.dart';
import '../palette.dart';
import '../shell.dart';
import '../widgets.dart';

class _Overview {
  const _Overview(this.groups, this.staff, this.roots, this.log);

  final List<GroupNode> groups;
  final List<RoleHolder> staff;
  final List<(GroupNode, GroupReport?)> roots;
  final List<LogEntry> log;
}

/// Counts for the whole platform, last week's main groups and recent changes.
class OverviewPage extends StatelessWidget {
  const OverviewPage({super.key, required this.panel});

  final Panel panel;

  static const maxRoots = 8;

  Future<_Overview> _load() async {
    final range = lastDays(7);
    final results = await Future.wait([panel.groupTree(), panel.roleHolders(), panel.roleLog()]);
    final groups = results[0] as List<GroupNode>;
    final roots = groups.where((g) => g.depth == 0).take(maxRoots).toList();
    final reports = await Future.wait(
      roots.map((g) async {
        try {
          return await panel.groupReport(g.id, from: range.from, to: range.to);
        } catch (_) {
          return null;
        }
      }),
    );
    return _Overview(groups, results[1] as List<RoleHolder>, [
      for (var i = 0; i < roots.length; i++) (roots[i], reports[i]),
    ], (results[2] as List<LogEntry>).take(6).toList());
  }

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final f = Fmt(context);
    final p = Palette.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PageHeader(title: t.navOverview, subtitle: t.overviewWeek),
        Expanded(
          child: Loader<_Overview>(
            load: _load,
            builder: (context, o, reload) {
              final memberships = o.groups.fold(0, (n, g) => n + g.members);
              final paused = o.groups.where((g) => g.frozen).length;
              final staff = {for (final h in o.staff) h.accountId}.length;
              return ListView(
                padding: const EdgeInsets.fromLTRB(28, 4, 28, 24),
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: StatTile(value: f.num(o.groups.length), label: t.statGroups),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: StatTile(value: f.num(memberships), label: t.statMembers),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: StatTile(value: f.num(paused), label: t.statPaused),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: StatTile(value: f.num(staff), label: t.statStaff),
                      ),
                    ],
                  ),
                  const SizedBox(height: 16),
                  LayoutBuilder(
                    builder: (context, c) {
                      final groupsCard = PanelCard(
                        title: t.overviewTopGroups,
                        child: o.roots.isEmpty
                            ? EmptyNote(t.noGroups)
                            : Column(
                                children: [
                                  for (final (g, rep) in o.roots)
                                    _Line(
                                      title: g.name,
                                      subtitle: t.membersCount(g.members),
                                      trailing: Row(
                                        mainAxisSize: MainAxisSize.min,
                                        children: [
                                          ScoreBar(percent: rep?.score.percent),
                                          const SizedBox(width: 12),
                                          SizedBox(
                                            width: 48,
                                            child: Text(
                                              rep?.score.percent == null ? '–' : f.percent(rep!.score.percent),
                                              textAlign: TextAlign.right,
                                              style: TextStyle(fontWeight: FontWeight.w600, color: p.text),
                                            ),
                                          ),
                                        ],
                                      ),
                                    ),
                                ],
                              ),
                      );
                      final logCard = PanelCard(
                        title: t.recentChanges,
                        child: o.log.isEmpty
                            ? EmptyNote(t.noLog)
                            : Column(
                                children: [for (final e in o.log) _Line(title: auditLine(context, e, o.staff), subtitle: f.dayTime(e.at))],
                              ),
                      );
                      if (c.maxWidth < 900) {
                        return Column(children: [groupsCard, const SizedBox(height: 16), logCard]);
                      }
                      return Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(flex: 7, child: groupsCard),
                          const SizedBox(width: 16),
                          Expanded(flex: 5, child: logCard),
                        ],
                      );
                    },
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

class _Line extends StatelessWidget {
  const _Line({required this.title, required this.subtitle, this.trailing});

  final String title;
  final String subtitle;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return Container(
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
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
                Text(subtitle, style: TextStyle(fontSize: 13, color: p.muted)),
              ],
            ),
          ),
          ?trailing,
        ],
      ),
    );
  }
}
