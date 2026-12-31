import 'package:material_ui/material_ui.dart';

import '../../data/models.dart';
import '../../data/panel.dart';
import '../../l10n/app_localizations.dart';
import '../audit_text.dart';
import '../palette.dart';
import '../widgets.dart';

/// The role log: every role and settings change, newest first.
class AuditPage extends StatelessWidget {
  const AuditPage({super.key, required this.panel, required this.me});

  final Panel panel;
  final Me me;

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    final f = Fmt(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PageHeader(title: t.navAudit, subtitle: t.auditBody),
        Expanded(
          child: Loader<(List<LogEntry>, List<RoleHolder>)>(
            load: () async => (await panel.roleLog(), await panel.roleHolders()),
            builder: (context, data, _) {
              final (log, people) = data;
              if (log.isEmpty) {
                return Padding(padding: const EdgeInsets.symmetric(horizontal: 28), child: EmptyNote(t.noLog));
              }
              return Padding(
                padding: const EdgeInsets.fromLTRB(28, 4, 28, 24),
                child: Align(
                  alignment: Alignment.topCenter,
                  child: PanelCard(
                    padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 6),
                    child: Flexible(
                      child: ListView.separated(
                        shrinkWrap: true,
                        itemCount: log.length,
                        separatorBuilder: (_, _) => Divider(color: p.line),
                        itemBuilder: (context, i) => Padding(
                          padding: const EdgeInsets.symmetric(vertical: 10),
                          child: Row(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              SizedBox(
                                width: 170,
                                child: Text(f.dayTime(log[i].at), style: TextStyle(fontSize: 13, color: p.muted)),
                              ),
                              Expanded(
                                child: Text(auditLine(context, log[i], people), style: TextStyle(fontSize: 14.5, color: p.text)),
                              ),
                            ],
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              );
            },
          ),
        ),
      ],
    );
  }
}
