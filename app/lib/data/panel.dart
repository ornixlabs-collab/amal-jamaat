import 'package:intl/intl.dart';

import '../core/api.dart';
import 'models.dart';

/// The control panel's calls to the server.
class Panel {
  Panel(this._api);

  final JamaatApi _api;

  static const noticeDays = 7;
  static const roleLogLimit = 200;
  static final _day = DateFormat('yyyy-MM-dd');

  Map<String, dynamic> _map(Object? v) => v as Map<String, dynamic>;

  List<Map<String, dynamic>> _list(Object? v, String key) =>
      [for (final x in (_map(v)[key] as List? ?? const [])) x as Map<String, dynamic>];

  Future<Me> me() async => Me.fromJson(_map(await _api.get('/v1/me')));

  Future<List<GroupNode>> groupTree() async =>
      treeOrder([for (final g in _list(await _api.get('/v1/groups'), 'groups')) GroupNode.fromJson(g)]);

  Future<void> createGroup(String name, {String parentId = ''}) =>
      _api.post('/v1/groups', {'name': name.trim(), 'parent_id': parentId});

  Future<void> setFrozen(String groupId, bool frozen) => _api.post('/v1/groups/$groupId/freeze', {'frozen': frozen});

  Future<void> disband(String groupId) => _api.delete('/v1/groups/$groupId');

  Future<Invite> createInvite(String groupId, {required int uses, required int days}) async {
    final r = _map(await _api.post('/v1/groups/$groupId/invites', {'uses': uses, 'ttl_hours': days * 24}));
    return Invite(r['code'] as String, DateTime.parse(r['expires_at'] as String));
  }

  Future<PlatformSettings> settings() async => PlatformSettings.fromJson(_map(await _api.get('/v1/settings')));

  Future<void> saveSettings(PlatformSettings s) => _api.put('/v1/settings', s.toJson());

  Future<List<RoleHolder>> roleHolders() async =>
      [for (final h in _list(await _api.get('/v1/platform-roles'), 'holders')) RoleHolder.fromJson(h)];

  Future<void> grantRole(String accountId, PlatformRole role) =>
      _api.put('/v1/platform-roles/${Uri.encodeComponent(accountId.trim())}/${role.name}');

  Future<void> revokeRole(String accountId, PlatformRole role) =>
      _api.delete('/v1/platform-roles/${Uri.encodeComponent(accountId.trim())}/${role.name}');

  Future<List<LogEntry>> roleLog() async =>
      [for (final e in _list(await _api.get('/v1/role-log', {'limit': '$roleLogLimit'}), 'entries')) LogEntry.fromJson(e)];

  Future<GroupReport> groupReport(String groupId, {required DateTime from, required DateTime to}) async =>
      GroupReport.fromJson(_map(await _api.get('/v1/groups/$groupId/report', {'from': _day.format(from), 'to': _day.format(to)})));

  Future<List<Notice>> notices() async => [for (final n in _list(await _api.get('/v1/notices'), 'notices')) Notice.fromJson(n)];

  Future<void> postNotice(String title, String body, {DateTime? now}) => _api.post('/v1/notices', {
        'title': title.trim(),
        'body': body.trim(),
        'until': (now ?? DateTime.now()).toUtc().add(const Duration(days: noticeDays)).toIso8601String(),
      });

  Future<void> endNotice(String id) => _api.delete('/v1/notices/$id');
}
