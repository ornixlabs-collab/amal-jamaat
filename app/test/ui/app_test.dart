import 'dart:convert';

import 'package:amal_jamaat/core/key_store.dart';
import 'package:amal_jamaat/core/session.dart';
import 'package:amal_jamaat/ui/app.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../core/fake_server.dart';

const words = 'legal winner thank year wave sausage worth useful legal winner thank yellow';

Map<String, Object? Function(dynamic)> platform({List<String> roles = const ['owner']}) => {
      'GET /v1/me': (r) => {'account_id': 'acc-owner-1234', 'platform_roles': roles},
      'GET /v1/groups': (r) => {
            'groups': [
              {'id': 'm', 'name': 'Masjid', 'parent_id': '', 'frozen': false, 'members': 3},
              {'id': 'c', 'name': 'Circle', 'parent_id': 'm', 'frozen': true, 'members': 1},
            ],
          },
      'GET /v1/platform-roles': (r) => {
            'holders': [
              {'account_id': 'acc-owner-1234', 'role': 'owner', 'display_name': 'Karim', 'given_by': '', 'given_at': '2026-12-01T00:00:00Z'},
              {'account_id': 'acc-sara-5678', 'role': 'deputy', 'display_name': 'Sara', 'given_by': 'acc-owner-1234', 'given_at': '2026-12-02T00:00:00Z'},
            ],
          },
      'GET /v1/role-log': (r) => {
            'entries': [
              {'actor_id': 'acc-owner-1234', 'target_id': 'acc-sara-5678', 'action': 'grant deputy', 'detail': '', 'at': '2026-12-02T00:00:00Z'},
            ],
          },
      'GET /v1/groups/m/report': (r) => {
            'score': {'done': 6, 'total': 8},
            'members': [
              {'account_id': 'acc-ali-0001', 'display_name': 'Ali', 'group_id': 'm', 'score': {'done': 1, 'total': 4}, 'days_active': 2},
              {'account_id': 'acc-umar-0002', 'display_name': 'Umar', 'group_id': 'm', 'score': {'done': 4, 'total': 4}, 'days_active': 7},
            ],
            'sub_groups': [],
          },
    };

Future<(FakeServer, MemoryKeyStore)> pumpApp(WidgetTester tester, {bool signedIn = true, List<String> roles = const ['owner'], String lang = 'en'}) async {
  tester.view.physicalSize = const Size(1400, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final server = FakeServer();
  for (final e in platform(roles: roles).entries) {
    server.routes[e.key] = e.value;
  }
  final store = MemoryKeyStore()..values[JamaatApp.localeKey] = lang;
  if (signedIn) {
    store.values[Session.phraseKey] = words;
    store.values[Session.serverKey] = 'https://jamaat.example.org';
  }
  await tester.pumpWidget(JamaatApp(session: Session(store: store, client: server.client), store: store));
  await tester.pumpAndSettle();
  return (server, store);
}

void main() {
  noKeychainTests();
  testWidgets('sign-in explains a typo and keeps nothing', (tester) async {
    final (_, store) = await pumpApp(tester, signedIn: false);
    await tester.enterText(find.byType(TextField).at(0), 'https://jamaat.example.org');
    await tester.enterText(find.byType(TextField).at(1), words.replaceFirst('yellow', 'yelow'));
    await tester.tap(find.text('Sign in'));
    await tester.pumpAndSettle();

    expect(find.textContaining('"yelow" is not one of the words'), findsOneWidget);
    expect(store.values.containsKey(Session.phraseKey), isFalse);
  });

  testWidgets('signing in opens the overview with real counts', (tester) async {
    final (_, store) = await pumpApp(tester, signedIn: false);
    await tester.enterText(find.byType(TextField).at(0), 'https://jamaat.example.org');
    await tester.enterText(find.byType(TextField).at(1), words);
    await tester.tap(find.text('Sign in'));
    await tester.pumpAndSettle();

    expect(store.values[Session.phraseKey], words);
    expect(find.text('Main groups this week'), findsOneWidget);
    expect(find.text('75%'), findsOneWidget); // Masjid 6 of 8
    expect(find.textContaining('Karim gave Deputy to Sara'), findsOneWidget);
  });

  testWidgets('Bangla is the default and uses Bengali digits', (tester) async {
    await pumpApp(tester, lang: 'bn');
    expect(find.text('সারসংক্ষেপ'), findsWidgets);
    expect(find.text('৭৫%'), findsOneWidget);
  });

  testWidgets('an account without a role sees why, and no panel', (tester) async {
    await pumpApp(tester, roles: const []);
    expect(find.text('The control panel is for Owners and Deputies'), findsOneWidget);
    expect(find.text('Group tree'), findsNothing);
  });

  testWidgets('reports list the lowest score first', (tester) async {
    await pumpApp(tester);
    await tester.tap(find.text('Reports'));
    await tester.pumpAndSettle();

    final ali = tester.getTopLeft(find.text('Ali')).dy;
    final umar = tester.getTopLeft(find.text('Umar')).dy;
    expect(ali, lessThan(umar));
  });

  testWidgets('an Owner gives a role by account code', (tester) async {
    final (server, _) = await pumpApp(tester);
    server.routes['PUT /v1/platform-roles/acc-new-9/deputy'] = (r) => null;
    await tester.tap(find.text('People and roles'));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Account code'), 'acc-new-9');
    await tester.tap(find.text('Give'));
    await tester.pumpAndSettle();

    expect(server.requests.any((r) => r.method == 'PUT' && r.url.path == '/v1/platform-roles/acc-new-9/deputy'), isTrue);
  });

  testWidgets('a Deputy sees roles but cannot change them', (tester) async {
    await pumpApp(tester, roles: const ['deputy']);
    await tester.tap(find.text('People and roles'));
    await tester.pumpAndSettle();

    expect(find.text('Only Owners give or remove roles.'), findsOneWidget);
    expect(find.text('Give'), findsNothing);
    expect(find.text('Remove'), findsNothing);
  });

  testWidgets('deleting a group needs its exact name', (tester) async {
    final (server, _) = await pumpApp(tester);
    server.routes['DELETE /v1/groups/m'] = (r) => null;
    await tester.tap(find.text('Group tree'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Masjid').first);
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(OutlinedButton, 'Delete group'));
    await tester.pumpAndSettle();

    final dialogButton = find.descendant(of: find.byType(AlertDialog), matching: find.widgetWithText(FilledButton, 'Delete group'));
    await tester.enterText(find.descendant(of: find.byType(AlertDialog), matching: find.byType(TextField)), 'masjid');
    await tester.pump();
    expect(tester.widget<FilledButton>(dialogButton).onPressed, isNull);

    await tester.enterText(find.descendant(of: find.byType(AlertDialog), matching: find.byType(TextField)), 'Masjid');
    await tester.pump();
    await tester.tap(dialogButton);
    await tester.pumpAndSettle();
    expect(server.requests.any((r) => r.method == 'DELETE' && r.url.path == '/v1/groups/m'), isTrue);
  });

  testWidgets('a new invite shows its code', (tester) async {
    final (server, _) = await pumpApp(tester);
    server.routes['POST /v1/groups/m/invites'] = (r) => {'code': 'ABCDE-FGHIJ', 'expires_at': '2027-01-07T10:00:00Z'};
    await tester.tap(find.text('Group tree'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Masjid').first);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Make code'));
    await tester.pumpAndSettle();

    expect(find.text('ABCDE-FGHIJ'), findsOneWidget);
    expect(jsonDecode(server.requests.last.body), {'uses': 10, 'ttl_hours': 168});
  });
}

class _NoKeychainStore extends MemoryKeyStore {
  @override
  Future<String?> read(String key) => throw const KeyStoreUnavailable();
}

void noKeychainTests() {
  testWidgets('with no keychain the app explains, and does not crash', (tester) async {
    final store = _NoKeychainStore();
    await tester.pumpWidget(JamaatApp(session: Session(store: store, client: FakeServer().client), store: store));
    await tester.pumpAndSettle();
    expect(find.text('কোনো কি-চেইন পাওয়া যায়নি'), findsOneWidget);
  });
}
