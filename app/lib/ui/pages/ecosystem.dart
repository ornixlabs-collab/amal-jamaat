import 'package:material_ui/material_ui.dart';

import '../../data/models.dart';
import '../../data/panel.dart';
import '../../l10n/app_localizations.dart';
import '../palette.dart';
import '../widgets.dart';

/// Platform settings and notices.
class EcosystemPage extends StatelessWidget {
  const EcosystemPage({super.key, required this.panel, required this.me});

  final Panel panel;
  final Me me;

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PageHeader(title: t.navEcosystem),
        Expanded(
          child: ListView(
            padding: const EdgeInsets.fromLTRB(28, 4, 28, 24),
            children: [
              Loader<PlatformSettings>(
                load: panel.settings,
                builder: (context, s, _) => _SettingsCard(panel: panel, me: me, initial: s),
              ),
              const SizedBox(height: 16),
              _NoticesCard(panel: panel),
            ],
          ),
        ),
      ],
    );
  }
}

class _SettingsCard extends StatefulWidget {
  const _SettingsCard({required this.panel, required this.me, required this.initial});

  final Panel panel;
  final Me me;
  final PlatformSettings initial;

  @override
  State<_SettingsCard> createState() => _SettingsCardState();
}

class _SettingsCardState extends State<_SettingsCard> {
  late PlatformSettings _s = widget.initial;
  late PlatformSettings _saved = widget.initial;
  bool _busy = false;

  static const keepOptions = [0, 30, 90, 180, 365, 730];

  bool get _dirty => _s.toJson().toString() != _saved.toJson().toString();

  Future<void> _save() async {
    setState(() => _busy = true);
    final ok = await attempt(context, () => widget.panel.saveSettings(_s), done: AppLocalizations.of(context).saved);
    if (mounted) {
      setState(() {
        _busy = false;
        if (ok) {
          _saved = _s;
        }
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    final owner = widget.me.isOwner;
    Widget label(String s) => Padding(
      padding: const EdgeInsets.only(top: 16, bottom: 8),
      child: Text(
        s,
        style: TextStyle(fontSize: 13, fontWeight: FontWeight.w500, color: p.muted),
      ),
    );
    Widget sw(String text, bool value, ValueChanged<bool> on) => SwitchListTile(
      value: value,
      onChanged: owner ? on : null,
      title: Text(text, style: TextStyle(fontSize: 14.5, color: p.text)),
      contentPadding: EdgeInsets.zero,
      dense: true,
    );
    final keep = keepOptions.contains(_s.reportKeepDays) ? keepOptions : [...keepOptions, _s.reportKeepDays];
    return PanelCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          label(t.joining),
          SegmentedButton<String>(
            segments: [
              ButtonSegment(value: 'invite', label: Text(t.signupInvite)),
              ButtonSegment(value: 'public', label: Text(t.signupPublic)),
            ],
            selected: {_s.signupMode},
            showSelectedIcon: false,
            onSelectionChanged: (v) => setState(() => _s = _s.copyWith(signupMode: v.first)),
          ),
          const SizedBox(height: 6),
          Text(_s.signupMode == 'public' ? t.signupPublicHint : t.signupInviteHint, style: TextStyle(fontSize: 13, color: p.muted)),
          label(t.creators),
          SegmentedButton<String>(
            segments: [
              ButtonSegment(value: 'owners', label: Text(t.creatorsOwners)),
              ButtonSegment(value: 'staff', label: Text(t.creatorsStaff)),
            ],
            selected: {_s.topLevelCreators},
            showSelectedIcon: false,
            onSelectionChanged: (v) => setState(() => _s = _s.copyWith(topLevelCreators: v.first)),
          ),
          label(t.keepReports),
          SizedBox(
            width: 260,
            child: DropdownButtonFormField<int>(
              initialValue: _s.reportKeepDays,
              decoration: const InputDecoration(contentPadding: EdgeInsets.symmetric(horizontal: 12, vertical: 8)),
              items: [for (final d in keep) DropdownMenuItem(value: d, child: Text(d == 0 ? t.keepForever : t.keepDays(d)))],
              onChanged: (v) => v == null ? null : setState(() => _s = _s.copyWith(reportKeepDays: v)),
            ),
          ),
          const SizedBox(height: 6),
          Text(t.keepHint, style: TextStyle(fontSize: 13, color: p.muted)),
          label(t.deputies),
          sw(t.deputyEveryday, _s.deputyEveryday, (v) => setState(() => _s = _s.copyWith(deputyEveryday: v))),
          sw(t.deputyGroups, _s.deputyGroups, (v) => setState(() => _s = _s.copyWith(deputyGroups: v))),
          sw(t.deputyAdmins, _s.deputyAdmins, (v) => setState(() => _s = _s.copyWith(deputyAdmins: v))),
          if (!owner) Text(t.ownersOnly, style: TextStyle(fontSize: 13, color: p.muted)),
          const SizedBox(height: 16),
          Align(
            alignment: Alignment.centerRight,
            child: FilledButton(onPressed: _dirty && !_busy ? _save : null, child: Text(t.save)),
          ),
        ],
      ),
    );
  }
}

class _NoticesCard extends StatefulWidget {
  const _NoticesCard({required this.panel});

  final Panel panel;

  @override
  State<_NoticesCard> createState() => _NoticesCardState();
}

class _NoticesCardState extends State<_NoticesCard> {
  final _title = TextEditingController();
  final _body = TextEditingController();
  int _version = 0;

  @override
  void dispose() {
    _title.dispose();
    _body.dispose();
    super.dispose();
  }

  Future<void> _post() async {
    if (_title.text.trim().isEmpty) {
      return;
    }
    if (await attempt(context, () => widget.panel.postNotice(_title.text, _body.text))) {
      _title.clear();
      _body.clear();
      setState(() => _version++);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    final f = Fmt(context);
    return PanelCard(
      title: t.notices,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Loader<List<Notice>>(
            key: ValueKey(_version),
            load: widget.panel.notices,
            builder: (context, list, _) => list.isEmpty
                ? EmptyNote(t.noNotices)
                : Column(
                    children: [
                      for (final n in list)
                        Container(
                          padding: const EdgeInsets.symmetric(vertical: 8),
                          decoration: BoxDecoration(
                            border: Border(bottom: BorderSide(color: p.line)),
                          ),
                          child: Row(
                            children: [
                              Expanded(
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Text(
                                      n.title,
                                      style: TextStyle(fontSize: 14.5, fontWeight: FontWeight.w500, color: p.text),
                                    ),
                                    if (n.body.isNotEmpty) Text(n.body, style: TextStyle(fontSize: 13.5, color: p.text)),
                                    Text(t.noticeUntil(f.day(n.until)), style: TextStyle(fontSize: 13, color: p.muted)),
                                  ],
                                ),
                              ),
                              TextButton(
                                onPressed: () async {
                                  if (await attempt(context, () => widget.panel.endNotice(n.id))) {
                                    setState(() => _version++);
                                  }
                                },
                                child: Text(t.removeRole, style: TextStyle(color: p.danger)),
                              ),
                            ],
                          ),
                        ),
                    ],
                  ),
          ),
          const SizedBox(height: 14),
          Text(
            t.newNotice,
            style: TextStyle(fontSize: 13, fontWeight: FontWeight.w500, color: p.muted),
          ),
          const SizedBox(height: 8),
          TextField(
            controller: _title,
            maxLength: 80,
            decoration: InputDecoration(labelText: t.noticeTitle, counterText: ''),
          ),
          const SizedBox(height: 8),
          TextField(
            controller: _body,
            maxLength: 500,
            minLines: 2,
            maxLines: 4,
            decoration: InputDecoration(labelText: t.noticeBody, counterText: ''),
          ),
          const SizedBox(height: 6),
          Row(
            children: [
              Expanded(
                child: Text(t.noticeHint, style: TextStyle(fontSize: 13, color: p.muted)),
              ),
              FilledButton(onPressed: _post, child: Text(t.post)),
            ],
          ),
        ],
      ),
    );
  }
}
