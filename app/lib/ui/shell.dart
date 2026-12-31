import 'package:material_ui/material_ui.dart';

import '../core/session.dart';
import '../data/models.dart';
import '../data/panel.dart';
import '../l10n/app_localizations.dart';
import 'pages/audit.dart';
import 'pages/ecosystem.dart';
import 'pages/overview.dart';
import 'pages/people.dart';
import 'pages/reports.dart';
import 'pages/tree.dart';
import 'palette.dart';
import 'widgets.dart';

enum Section { overview, tree, reports, people, ecosystem, audit }

/// The signed-in window: a sidebar and the chosen page.
class Shell extends StatefulWidget {
  const Shell({super.key, required this.session, required this.onSignOut, required this.onToggleLocale});

  final Session session;
  final Future<void> Function() onSignOut;
  final VoidCallback onToggleLocale;

  @override
  State<Shell> createState() => _ShellState();
}

class _ShellState extends State<Shell> {
  late final Panel _panel = Panel(widget.session.api);
  Section _section = Section.overview;

  Future<void> _confirmSignOut() async {
    final t = AppLocalizations.of(context);
    final ok = await showDialog<bool>(
      context: context,
      builder: (c) => AlertDialog(
        title: Text(t.signOut),
        content: Text(t.signOutBody),
        actions: [
          TextButton(onPressed: () => Navigator.pop(c, false), child: Text(t.cancel)),
          FilledButton(onPressed: () => Navigator.pop(c, true), child: Text(t.signOut)),
        ],
      ),
    );
    if (ok == true) {
      await widget.onSignOut();
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Loader<Me>(
        load: _panel.me,
        builder: (context, me, reload) {
          return Row(
            children: [
              _Sidebar(
                me: me,
                section: _section,
                onSelect: (s) => setState(() => _section = s),
                onSignOut: _confirmSignOut,
                onToggleLocale: widget.onToggleLocale,
              ),
              Expanded(child: me.isStaff ? _page(me) : _NotStaff()),
            ],
          );
        },
      ),
    );
  }

  Widget _page(Me me) => switch (_section) {
    Section.overview => OverviewPage(panel: _panel, key: const ValueKey('overview')),
    Section.tree => TreePage(panel: _panel, me: me, key: const ValueKey('tree')),
    Section.reports => ReportsPage(panel: _panel, key: const ValueKey('reports')),
    Section.people => PeoplePage(panel: _panel, me: me, key: const ValueKey('people')),
    Section.ecosystem => EcosystemPage(panel: _panel, me: me, key: const ValueKey('ecosystem')),
    Section.audit => AuditPage(panel: _panel, me: me, key: const ValueKey('audit')),
  };
}

class _Sidebar extends StatelessWidget {
  const _Sidebar({required this.me, required this.section, required this.onSelect, required this.onSignOut, required this.onToggleLocale});

  final Me me;
  final Section section;
  final ValueChanged<Section> onSelect;
  final VoidCallback onSignOut;
  final VoidCallback onToggleLocale;

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    final items = <(Section, IconData, String)>[
      (Section.overview, Icons.dashboard_outlined, t.navOverview),
      (Section.tree, Icons.account_tree_outlined, t.navTree),
      (Section.reports, Icons.bar_chart, t.navReports),
      (Section.people, Icons.group_outlined, t.navPeople),
      (Section.ecosystem, Icons.tune, t.navEcosystem),
      (Section.audit, Icons.verified_user_outlined, t.navAudit),
    ];
    final role = me.isOwner ? t.roleOwner : (me.isStaff ? t.roleDeputy : t.roleMember);
    return Container(
      width: 232,
      decoration: BoxDecoration(
        color: p.side,
        border: Border(right: BorderSide(color: p.line)),
      ),
      padding: const EdgeInsets.fromLTRB(12, 18, 12, 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(10, 0, 10, 16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  t.appName,
                  style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600, color: p.text, height: 1.2),
                ),
                Text(
                  t.panelName,
                  style: TextStyle(fontSize: 13, fontWeight: FontWeight.w500, color: p.accent),
                ),
              ],
            ),
          ),
          if (me.isStaff)
            for (final (s, icon, label) in items) _NavItem(icon: icon, label: label, selected: s == section, onTap: () => onSelect(s)),
          const Spacer(),
          TextButton(
            onPressed: onToggleLocale,
            style: TextButton.styleFrom(alignment: Alignment.centerLeft, padding: const EdgeInsets.symmetric(horizontal: 10)),
            child: Text(t.language, style: TextStyle(color: p.muted, fontSize: 14)),
          ),
          Divider(color: p.line),
          Padding(
            padding: const EdgeInsets.fromLTRB(10, 10, 0, 0),
            child: Row(
              children: [
                CircleAvatar(
                  radius: 17,
                  backgroundColor: p.tile,
                  child: Icon(Icons.person_outline, size: 18, color: p.accent),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(role, style: TextStyle(fontSize: 14, color: p.text)),
                      SelectableText(shortId(me.accountId), style: TextStyle(fontSize: 12.5, color: p.muted)),
                    ],
                  ),
                ),
                IconButton(
                  onPressed: onSignOut,
                  tooltip: t.signOut,
                  icon: Icon(Icons.logout, size: 18, color: p.muted),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _NavItem extends StatelessWidget {
  const _NavItem({required this.icon, required this.label, required this.selected, required this.onTap});

  final IconData icon;
  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return Padding(
      padding: const EdgeInsets.only(bottom: 2),
      child: Material(
        color: selected ? p.raised : Colors.transparent,
        borderRadius: BorderRadius.circular(10),
        child: InkWell(
          borderRadius: BorderRadius.circular(10),
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 9),
            child: Row(
              children: [
                Icon(icon, size: 18, color: selected ? p.accent : p.muted),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    label,
                    style: TextStyle(fontSize: 14.5, color: selected ? p.text : p.muted, fontWeight: selected ? FontWeight.w500 : FontWeight.w400),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _NotStaff extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    return Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 420),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(Icons.lock_outline, size: 40, color: p.accent),
            const SizedBox(height: 14),
            Text(
              t.notStaffTitle,
              textAlign: TextAlign.center,
              style: TextStyle(fontSize: 20, fontWeight: FontWeight.w600, color: p.text),
            ),
            const SizedBox(height: 8),
            Text(
              t.notStaffBody,
              textAlign: TextAlign.center,
              style: TextStyle(fontSize: 15, color: p.muted, height: 1.5),
            ),
          ],
        ),
      ),
    );
  }
}

/// The first 8 characters of an account id, enough to tell people apart.
String shortId(String id) => id.length <= 8 ? id : id.substring(0, 8);

/// Used by pages for a day range ending today.
({DateTime from, DateTime to}) lastDays(int days, {DateTime? now}) {
  final today = DateUtils.dateOnly(now ?? DateTime.now());
  return (from: today.subtract(Duration(days: days - 1)), to: today);
}
