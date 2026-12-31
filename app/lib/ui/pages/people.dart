import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../data/models.dart';
import '../../data/panel.dart';
import '../../l10n/app_localizations.dart';
import '../palette.dart';
import '../shell.dart';
import '../errors.dart';
import '../widgets.dart';

/// Who holds the Owner and Deputy roles; Owners give and remove them.
class PeoplePage extends StatefulWidget {
  const PeoplePage({super.key, required this.panel, required this.me});

  final Panel panel;
  final Me me;

  @override
  State<PeoplePage> createState() => _PeoplePageState();
}

class _PeoplePageState extends State<PeoplePage> {
  int _version = 0;
  final _account = TextEditingController();
  PlatformRole _role = PlatformRole.deputy;

  @override
  void dispose() {
    _account.dispose();
    super.dispose();
  }

  String _roleName(PlatformRole r) {
    final t = AppLocalizations.of(context);
    return r == PlatformRole.owner ? t.roleOwner : t.roleDeputy;
  }

  Future<void> _give() async {
    final id = _account.text.trim();
    if (id.isEmpty) {
      return;
    }
    if (await attempt(context, () => widget.panel.grantRole(id, _role), done: AppLocalizations.of(context).saved)) {
      _account.clear();
      setState(() => _version++);
    }
  }

  Future<void> _remove(RoleHolder h) async {
    final t = AppLocalizations.of(context);
    final name = h.displayName.isEmpty ? shortId(h.accountId) : h.displayName;
    final ok = await showDialog<bool>(
      context: context,
      builder: (c) => AlertDialog(
        title: Text(t.removeRoleTitle(name, _roleName(h.role))),
        actions: [
          TextButton(onPressed: () => Navigator.pop(c, false), child: Text(t.cancel)),
          FilledButton(onPressed: () => Navigator.pop(c, true), child: Text(t.removeRole)),
        ],
      ),
    );
    if (ok == true && mounted && await attempt(context, () => widget.panel.revokeRole(h.accountId, h.role))) {
      setState(() => _version++);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    final f = Fmt(context);
    final owner = widget.me.isOwner;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PageHeader(title: t.navPeople, subtitle: t.peopleBody),
        Expanded(
          child: Loader<List<RoleHolder>>(
            key: ValueKey(_version),
            load: widget.panel.roleHolders,
            builder: (context, people, _) => ListView(
              padding: const EdgeInsets.fromLTRB(28, 4, 28, 24),
              children: [
                PanelCard(
                  child: Column(
                    children: [
                      for (final h in people)
                        Container(
                          constraints: const BoxConstraints(minHeight: 56),
                          padding: const EdgeInsets.symmetric(vertical: 8),
                          decoration: BoxDecoration(
                            border: h == people.first ? null : Border(top: BorderSide(color: p.line)),
                          ),
                          child: Row(
                            children: [
                              CircleAvatar(
                                radius: 16,
                                backgroundColor: p.tile,
                                child: Text(
                                  (h.displayName.isEmpty ? '?' : h.displayName.characters.first).toUpperCase(),
                                  style: TextStyle(color: p.accent, fontWeight: FontWeight.w600),
                                ),
                              ),
                              const SizedBox(width: 12),
                              Expanded(
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Text(
                                      '${h.displayName.isEmpty ? t.noName : h.displayName}${h.accountId == widget.me.accountId ? ' · ${t.you}' : ''}',
                                      style: TextStyle(fontSize: 14.5, fontWeight: FontWeight.w500, color: p.text),
                                    ),
                                    Row(
                                      children: [
                                        SelectableText(shortId(h.accountId), style: TextStyle(fontSize: 13, color: p.muted)),
                                        IconButton(
                                          tooltip: t.copy,
                                          visualDensity: VisualDensity.compact,
                                          iconSize: 14,
                                          onPressed: () {
                                            Clipboard.setData(ClipboardData(text: h.accountId));
                                            showDone(context, t.copied);
                                          },
                                          icon: Icon(Icons.copy, color: p.muted),
                                        ),
                                        Text('· ${t.givenOn(f.day(h.givenAt))}', style: TextStyle(fontSize: 13, color: p.muted)),
                                      ],
                                    ),
                                  ],
                                ),
                              ),
                              Container(
                                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                                decoration: BoxDecoration(
                                  border: Border.all(color: p.line),
                                  borderRadius: BorderRadius.circular(7),
                                ),
                                child: Text(_roleName(h.role), style: TextStyle(fontSize: 12, color: p.text)),
                              ),
                              if (owner) ...[
                                const SizedBox(width: 8),
                                TextButton(
                                  onPressed: () => _remove(h),
                                  child: Text(t.removeRole, style: TextStyle(color: p.danger)),
                                ),
                              ],
                            ],
                          ),
                        ),
                    ],
                  ),
                ),
                const SizedBox(height: 16),
                PanelCard(
                  title: t.giveRole,
                  child: owner
                      ? Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            Row(
                              children: [
                                Expanded(
                                  child: TextField(
                                    controller: _account,
                                    decoration: InputDecoration(labelText: t.accountId),
                                    autocorrect: false,
                                    onSubmitted: (_) => _give(),
                                  ),
                                ),
                                const SizedBox(width: 10),
                                SegmentedButton<PlatformRole>(
                                  segments: [
                                    ButtonSegment(value: PlatformRole.deputy, label: Text(t.roleDeputy)),
                                    ButtonSegment(value: PlatformRole.owner, label: Text(t.roleOwner)),
                                  ],
                                  selected: {_role},
                                  showSelectedIcon: false,
                                  onSelectionChanged: (s) => setState(() => _role = s.first),
                                ),
                                const SizedBox(width: 10),
                                FilledButton(onPressed: _give, child: Text(t.give)),
                              ],
                            ),
                            const SizedBox(height: 8),
                            Text(t.accountIdHint, style: TextStyle(fontSize: 13, color: p.muted)),
                          ],
                        )
                      : EmptyNote(t.ownersOnly),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
