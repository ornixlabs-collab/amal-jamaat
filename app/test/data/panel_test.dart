import 'dart:convert';

import 'package:amal_jamaat/core/phrase.dart';
import 'package:amal_jamaat/core/session.dart';
import 'package:amal_jamaat/data/models.dart';
import 'package:amal_jamaat/data/panel.dart';
import 'package:flutter_test/flutter_test.dart';

import '../core/fake_server.dart';

const words = 'legal winner thank year wave sausage worth useful legal winner thank yellow';

void main() {
  late FakeServer server;
  late Panel panel;

  setUp(() async {
    server = FakeServer();
    final session = Session(store: MemoryKeyStore(), client: server.client);
    await session.restore('https://jamaat.example.org', RecoveryPhrase.parse(words));
    panel = Panel(session.api);
  });

  Map<String, dynamic> body() => jsonDecode(server.requests.last.body) as Map<String, dynamic>;

  test('me reads roles; Owners and Deputies are staff', () async {
    server.routes['GET /v1/me'] = (r) => {
      'account_id': 'a1',
      'platform_roles': ['deputy'],
    };
    final me = await panel.me();
    expect(me.isStaff, isTrue);
    expect(me.isOwner, isFalse);
  });

  test('all groups come back as a tree in order, with depth', () async {
    server.routes['GET /v1/groups'] = (r) => {
      'groups': [
        {'id': 'm', 'name': 'Masjid', 'parent_id': '', 'frozen': false, 'members': 3},
        {'id': 'w', 'name': 'Women', 'parent_id': 'm', 'frozen': true, 'members': 1},
        {'id': 'f', 'name': 'Family', 'parent_id': '', 'frozen': false, 'members': 0},
        {'id': 'c', 'name': 'Circle', 'parent_id': 'm', 'frozen': false, 'members': 2},
        {'id': 'k', 'name': 'Kids', 'parent_id': 'c', 'frozen': false, 'members': 4},
      ],
    };
    final tree = await panel.groupTree();
    expect(tree.map((g) => '${'-' * g.depth}${g.name}'), ['Family', 'Masjid', '-Circle', '--Kids', '-Women']);
    expect(tree.firstWhere((g) => g.id == 'w').frozen, isTrue);
    expect(tree.firstWhere((g) => g.id == 'm').members, 3);
  });

  test('group actions send the right requests', () async {
    server.routes['POST /v1/groups'] = (r) => {'id': 'n', 'name': 'New', 'parent_id': 'm'};
    server.routes['POST /v1/groups/m/freeze'] = (r) => null;
    server.routes['DELETE /v1/groups/m'] = (r) => null;
    server.routes['POST /v1/groups/m/invites'] = (r) => {'code': 'ABCDE-FGHIJ', 'expires_at': '2027-01-07T10:00:00Z'};

    await panel.createGroup('  New ', parentId: 'm');
    expect(body(), {'name': 'New', 'parent_id': 'm'});
    await panel.setFrozen('m', true);
    expect(body(), {'frozen': true});
    await panel.disband('m');
    expect(server.requests.last.method, 'DELETE');
    final inv = await panel.createInvite('m', uses: 25, days: 3);
    expect(body(), {'uses': 25, 'ttl_hours': 72});
    expect(inv.code, 'ABCDE-FGHIJ');
    expect(inv.expiresAt, DateTime.utc(2027, 1, 7, 10));
  });

  test('settings round-trip', () async {
    server.routes['GET /v1/settings'] = (r) => {
      'signup_mode': 'invite',
      'top_level_creators': 'owners',
      'reminder_limit': 5,
      'report_keep_days': 0,
      'deputy_everyday': true,
      'deputy_groups': false,
      'deputy_admins': false,
    };
    server.routes['PUT /v1/settings'] = (r) => null;
    final st = await panel.settings();
    await panel.saveSettings(st.copyWith(signupMode: 'public', reportKeepDays: 365));
    expect(body()['signup_mode'], 'public');
    expect(body()['report_keep_days'], 365);
    expect(body()['deputy_everyday'], true);
  });

  test('people and the role log', () async {
    server.routes['GET /v1/platform-roles'] = (r) => {
      'holders': [
        {'account_id': 'a1', 'role': 'owner', 'display_name': '', 'given_by': '', 'given_at': '2026-12-01T00:00:00Z'},
        {'account_id': 'a2', 'role': 'deputy', 'display_name': 'Sara', 'given_by': 'a1', 'given_at': '2026-12-02T00:00:00Z'},
      ],
    };
    server.routes['PUT /v1/platform-roles/a3/deputy'] = (r) => null;
    server.routes['DELETE /v1/platform-roles/a2/deputy'] = (r) => null;
    server.routes['GET /v1/role-log'] = (r) => {
      'entries': [
        {'actor_id': 'a1', 'target_id': 'a2', 'action': 'grant deputy', 'detail': '', 'at': '2026-12-02T00:00:00Z'},
      ],
    };

    final people = await panel.roleHolders();
    expect(people[1].displayName, 'Sara');
    expect(people[1].role, PlatformRole.deputy);
    await panel.grantRole(' a3 ', PlatformRole.deputy);
    expect(server.requests.last.method, 'PUT');
    await panel.revokeRole('a2', PlatformRole.deputy);
    final log = await panel.roleLog();
    expect(server.requests.last.url.queryParameters['limit'], '200');
    expect(log.single.action, 'grant deputy');
  });

  test('a group report reads scores, members and sub-groups', () async {
    server.routes['GET /v1/groups/m/report'] = (r) => {
      'group_id': 'm',
      'from': '2026-12-25',
      'to': '2026-12-31',
      'score': {'done': 30, 'total': 40},
      'members': [
        {
          'account_id': 'a2',
          'display_name': 'Ali',
          'group_id': 'm',
          'score': {'done': 2, 'total': 10},
          'days_active': 3,
        },
      ],
      'sub_groups': [
        {
          'id': 'c',
          'name': 'Circle',
          'members': 2,
          'score': {'done': 0, 'total': 0},
        },
      ],
    };
    final rep = await panel.groupReport('m', from: DateTime(2026, 12, 25), to: DateTime(2026, 12, 31));
    expect(server.requests.last.url.queryParameters, {'from': '2026-12-25', 'to': '2026-12-31'});
    expect(rep.score.percent, 75);
    expect(rep.members.single.score.percent, 20);
    expect(rep.subGroups.single.score.percent, isNull);
  });

  test('notices: list, post for 7 days, take down', () async {
    server.routes['GET /v1/notices'] = (r) => {
      'notices': [
        {'id': 'n1', 'title': 'Eid', 'body': '', 'until': '2027-01-05T00:00:00Z'},
      ],
    };
    server.routes['POST /v1/notices'] = (r) => {'id': 'n2', 'title': 'T', 'body': '', 'until': '2027-01-07T00:00:00Z'};
    server.routes['DELETE /v1/notices/n1'] = (r) => null;
    expect((await panel.notices()).single.title, 'Eid');
    await panel.postNotice(' T ', '', now: DateTime.utc(2026, 12, 31));
    expect(body(), {'title': 'T', 'body': '', 'until': '2027-01-07T00:00:00.000Z'});
    await panel.endNotice('n1');
    expect(server.requests.last.method, 'DELETE');
  });
}
