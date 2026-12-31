import 'package:material_ui/material_ui.dart';

import '../data/models.dart';
import '../l10n/app_localizations.dart';
import 'shell.dart';

/// One role-log entry as a sentence: who did what to whom.
String auditLine(BuildContext context, LogEntry e, List<RoleHolder> people) {
  final t = AppLocalizations.of(context);
  String who(String id) {
    if (id.isEmpty) {
      return t.system;
    }
    final named = people.where((h) => h.accountId == id && h.displayName.isNotEmpty);
    return named.isEmpty ? shortId(id) : named.first.displayName;
  }

  String role(String r) => r == 'owner' ? t.roleOwner : t.roleDeputy;
  final actor = e.actorId.isEmpty ? '' : '${who(e.actorId)} ';
  final parts = e.action.split(' ');
  final text = switch (parts.first) {
    'bootstrap' => '${who(e.targetId)} ${t.actionBootstrap}',
    'grant' => '$actor${t.actionGrant(role(parts.last), who(e.targetId))}',
    'revoke' => '$actor${t.actionRevoke(role(parts.last), who(e.targetId))}',
    'settings' => '$actor${t.actionSettings(e.detail)}',
    _ => '$actor${e.action} ${e.detail}'.trim(),
  };
  return text;
}
