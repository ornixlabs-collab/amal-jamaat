import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../data/models.dart';
import '../../data/panel.dart';
import '../../l10n/app_localizations.dart';
import '../palette.dart';
import '../errors.dart';
import '../widgets.dart';

/// Every group as a tree; the chosen one's actions on the right.
class TreePage extends StatefulWidget {
  const TreePage({super.key, required this.panel, required this.me});

  final Panel panel;
  final Me me;

  @override
  State<TreePage> createState() => _TreePageState();
}

class _TreePageState extends State<TreePage> {
  String? _selected;
  int _version = 0;

  void _reload() => setState(() => _version++);

  Future<void> _newGroup({String parentId = ''}) async {
    final t = AppLocalizations.of(context);
    final name = await askText(context, title: parentId.isEmpty ? t.newGroup : t.subGroup, label: t.groupName, action: t.create, maxLength: 80);
    if (name == null || !mounted) {
      return;
    }
    if (await attempt(context, () => widget.panel.createGroup(name, parentId: parentId))) {
      _reload();
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PageHeader(
          title: t.navTree,
          actions: [FilledButton.icon(onPressed: _newGroup, icon: const Icon(Icons.add, size: 18), label: Text(t.newGroup))],
        ),
        Expanded(
          child: Loader<List<GroupNode>>(
            key: ValueKey(_version),
            load: widget.panel.groupTree,
            builder: (context, groups, reload) {
              if (groups.isEmpty) {
                return Padding(padding: const EdgeInsets.symmetric(horizontal: 28), child: EmptyNote(t.noGroups));
              }
              final selected = groups.where((g) => g.id == _selected).firstOrNull;
              return Padding(
                padding: const EdgeInsets.fromLTRB(28, 4, 28, 24),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(
                      flex: 5,
                      child: PanelCard(
                        padding: const EdgeInsets.all(8),
                        child: Flexible(
                          child: ListView(
                            shrinkWrap: true,
                            children: [
                              for (final g in groups) _Node(group: g, selected: g.id == _selected, onTap: () => setState(() => _selected = g.id)),
                            ],
                          ),
                        ),
                      ),
                    ),
                    const SizedBox(width: 16),
                    Expanded(
                      flex: 6,
                      child: selected == null
                          ? PanelCard(child: EmptyNote(t.selectGroup))
                          : _GroupDetail(
                              key: ValueKey(selected.id),
                              group: selected,
                              panel: widget.panel,
                              onSubGroup: () => _newGroup(parentId: selected.id),
                              onChanged: _reload,
                              onDeleted: () {
                                _selected = null;
                                _reload();
                              },
                            ),
                    ),
                  ],
                ),
              );
            },
          ),
        ),
      ],
    );
  }
}

class _Node extends StatelessWidget {
  const _Node({required this.group, required this.selected, required this.onTap});

  final GroupNode group;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    return Material(
      color: selected ? p.raised : Colors.transparent,
      borderRadius: BorderRadius.circular(10),
      child: InkWell(
        borderRadius: BorderRadius.circular(10),
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 48),
          padding: EdgeInsets.fromLTRB(10.0 + group.depth * 22, 6, 10, 6),
          child: Row(
            children: [
              Icon(group.depth == 0 ? Icons.mosque_outlined : Icons.subdirectory_arrow_right, size: 18, color: p.muted),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  group.name,
                  style: TextStyle(fontSize: 14.5, color: p.text),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              if (group.frozen) ...[_Tag(t.paused), const SizedBox(width: 8)],
              Text(t.membersCount(group.members), style: TextStyle(fontSize: 13, color: p.muted)),
            ],
          ),
        ),
      ),
    );
  }
}

class _Tag extends StatelessWidget {
  const _Tag(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
      decoration: BoxDecoration(
        border: Border.all(color: p.line),
        borderRadius: BorderRadius.circular(6),
      ),
      child: Text(text, style: TextStyle(fontSize: 11.5, color: p.muted)),
    );
  }
}

class _GroupDetail extends StatefulWidget {
  const _GroupDetail({
    super.key,
    required this.group,
    required this.panel,
    required this.onSubGroup,
    required this.onChanged,
    required this.onDeleted,
  });

  final GroupNode group;
  final Panel panel;
  final VoidCallback onSubGroup;
  final VoidCallback onChanged;
  final VoidCallback onDeleted;

  @override
  State<_GroupDetail> createState() => _GroupDetailState();
}

class _GroupDetailState extends State<_GroupDetail> {
  int _uses = 10;
  int _days = 7;
  Invite? _invite;
  bool _busy = false;

  Future<void> _makeInvite() async {
    setState(() => _busy = true);
    await attempt(context, () async {
      final inv = await widget.panel.createInvite(widget.group.id, uses: _uses, days: _days);
      if (mounted) {
        setState(() => _invite = inv);
      }
    });
    if (mounted) {
      setState(() => _busy = false);
    }
  }

  Future<void> _toggleFrozen() async {
    if (await attempt(context, () => widget.panel.setFrozen(widget.group.id, !widget.group.frozen))) {
      widget.onChanged();
    }
  }

  Future<void> _delete() async {
    final t = AppLocalizations.of(context);
    final typed = await askText(
      context,
      title: t.disbandTitle(widget.group.name),
      body: t.disbandBody,
      label: t.disbandType,
      action: t.disband,
      danger: true,
      mustEqual: widget.group.name,
    );
    if (typed == null || !mounted) {
      return;
    }
    if (await attempt(context, () => widget.panel.disband(widget.group.id))) {
      widget.onDeleted();
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    final f = Fmt(context);
    final g = widget.group;
    final invite = _invite;
    return PanelCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            children: [
              Container(
                width: 44,
                height: 44,
                decoration: BoxDecoration(color: p.tile, borderRadius: BorderRadius.circular(12)),
                child: Icon(Icons.mosque_outlined, color: p.accent),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      g.name,
                      style: TextStyle(fontSize: 17, fontWeight: FontWeight.w600, color: p.text),
                    ),
                    Text('${t.membersCount(g.members)}${g.frozen ? ' · ${t.paused}' : ''}', style: TextStyle(fontSize: 13, color: p.muted)),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: 14),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              OutlinedButton.icon(onPressed: widget.onSubGroup, icon: const Icon(Icons.add, size: 18), label: Text(t.subGroup)),
              OutlinedButton.icon(
                onPressed: _toggleFrozen,
                icon: Icon(g.frozen ? Icons.play_arrow_outlined : Icons.pause_outlined, size: 18),
                label: Text(g.frozen ? t.resume : t.pause),
              ),
            ],
          ),
          const SizedBox(height: 18),
          Text(
            t.invite,
            style: TextStyle(fontSize: 13, fontWeight: FontWeight.w500, color: p.muted),
          ),
          const SizedBox(height: 8),
          Row(
            children: [
              Expanded(
                child: _NumberPick(
                  label: t.inviteUses,
                  value: _uses,
                  options: const [1, 5, 10, 25, 50, 100],
                  onChanged: (v) => setState(() => _uses = v),
                ),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: _NumberPick(label: t.inviteDays, value: _days, options: const [1, 3, 7, 14, 30], onChanged: (v) => setState(() => _days = v)),
              ),
              const SizedBox(width: 10),
              FilledButton(onPressed: _busy || g.frozen ? null : _makeInvite, child: Text(t.inviteMake)),
            ],
          ),
          if (invite != null) ...[
            const SizedBox(height: 10),
            Container(
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(color: p.raised, borderRadius: BorderRadius.circular(12)),
              child: Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        SelectableText(
                          invite.code,
                          style: TextStyle(fontSize: 22, fontWeight: FontWeight.w600, color: p.text, letterSpacing: 1.5),
                        ),
                        Text(t.inviteReady(_uses, f.day(invite.expiresAt)), style: TextStyle(fontSize: 13, color: p.muted)),
                      ],
                    ),
                  ),
                  OutlinedButton.icon(
                    onPressed: () {
                      Clipboard.setData(ClipboardData(text: invite.code));
                      showDone(context, t.copied);
                    },
                    icon: const Icon(Icons.copy, size: 16),
                    label: Text(t.copy),
                  ),
                ],
              ),
            ),
          ],
          const SizedBox(height: 18),
          Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              border: Border.all(color: p.line),
              borderRadius: BorderRadius.circular(12),
            ),
            child: Row(
              children: [
                Expanded(
                  child: Text(t.disbandBody, style: TextStyle(fontSize: 12.5, color: p.muted)),
                ),
                const SizedBox(width: 12),
                OutlinedButton(
                  onPressed: _delete,
                  style: OutlinedButton.styleFrom(
                    foregroundColor: p.danger,
                    side: BorderSide(color: p.danger),
                  ),
                  child: Text(t.disband),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _NumberPick extends StatelessWidget {
  const _NumberPick({required this.label, required this.value, required this.options, required this.onChanged});

  final String label;
  final int value;
  final List<int> options;
  final ValueChanged<int> onChanged;

  @override
  Widget build(BuildContext context) {
    final f = Fmt(context);
    return DropdownButtonFormField<int>(
      initialValue: value,
      decoration: InputDecoration(labelText: label, contentPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8)),
      items: [for (final o in options) DropdownMenuItem(value: o, child: Text(f.num(o)))],
      onChanged: (v) => v == null ? null : onChanged(v),
    );
  }
}

/// A dialog with one text field. With mustEqual, the action stays off until
/// the typed text matches it exactly.
Future<String?> askText(
  BuildContext context, {
  required String title,
  required String label,
  required String action,
  String? body,
  bool danger = false,
  String? mustEqual,
  int maxLength = 200,
}) {
  final t = AppLocalizations.of(context);
  final p = Palette.of(context);
  final controller = TextEditingController();
  return showDialog<String>(
    context: context,
    builder: (c) => StatefulBuilder(
      builder: (c, setState) {
        final text = controller.text.trim();
        final ok = text.isNotEmpty && (mustEqual == null || text == mustEqual);
        return AlertDialog(
          title: Text(title),
          content: SizedBox(
            width: 420,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (body != null) ...[Text(body, style: TextStyle(color: p.muted, height: 1.4)), const SizedBox(height: 14)],
                TextField(
                  controller: controller,
                  autofocus: true,
                  maxLength: maxLength,
                  decoration: InputDecoration(labelText: label, counterText: ''),
                  onChanged: (_) => setState(() {}),
                  onSubmitted: (_) => ok ? Navigator.pop(c, text) : null,
                ),
              ],
            ),
          ),
          actions: [
            TextButton(onPressed: () => Navigator.pop(c), child: Text(t.cancel)),
            FilledButton(
              onPressed: ok ? () => Navigator.pop(c, text) : null,
              style: danger ? FilledButton.styleFrom(backgroundColor: p.danger, foregroundColor: p.page) : null,
              child: Text(action),
            ),
          ],
        );
      },
    ),
  );
}
