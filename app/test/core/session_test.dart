import 'package:amal_jamaat/core/api.dart';
import 'package:amal_jamaat/core/phrase.dart';
import 'package:amal_jamaat/core/session.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fake_server.dart';

const words = 'legal winner thank year wave sausage worth useful legal winner thank yellow';

void main() {
  late FakeServer server;
  late MemoryKeyStore store;
  late Session session;

  setUp(() {
    server = FakeServer();
    store = MemoryKeyStore();
    session = Session(store: store, client: server.client);
  });

  test('restoring signs in with the phrase\'s key and keeps the words', () async {
    server.acceptedKey = 'xvKsVZiXDHljNxTT61w017/D6S2ljHNUs3mW2aSvOrI=';
    await session.restore('https://jamaat.example.org/', RecoveryPhrase.parse(words));

    expect(session.accountId, 'acc-owner');
    expect(store.values[Session.phraseKey], words);
    expect(store.values[Session.serverKey], 'https://jamaat.example.org');
    expect(server.requests.last.url.toString(), 'https://jamaat.example.org/v1/auth/sign-in');
  });

  test('a refused sign-in keeps nothing', () async {
    server.acceptedKey = 'someone-else';
    await expectLater(
      session.restore('https://jamaat.example.org', RecoveryPhrase.parse(words)),
      throwsA(isA<ApiException>().having((e) => e.code, 'code', 'invite_required')),
    );
    expect(store.values, isEmpty);
  });

  test('only https addresses are allowed, but localhost for testing', () async {
    await expectLater(
      session.restore('http://jamaat.example.org', RecoveryPhrase.parse(words)),
      throwsA(isA<ApiException>().having((e) => e.code, 'code', 'bad_address')),
    );
    await session.restore('http://localhost:8080', RecoveryPhrase.parse(words));
    expect(session.isSignedIn, isTrue);
  });

  test('requests carry the token and unwrap the envelope', () async {
    server.routes['GET /v1/me'] = (r) => {
      'account_id': 'acc-owner',
      'platform_roles': ['owner'],
    };
    await session.restore('https://jamaat.example.org', RecoveryPhrase.parse(words));

    final me = await session.api.get('/v1/me') as Map<String, dynamic>;
    expect(me['platform_roles'], ['owner']);
    expect(server.requests.last.headers['authorization'], 'Bearer tok-1');
  });

  test('an expired token signs in again once, then retries', () async {
    server.routes['GET /v1/me'] = (r) => {'account_id': 'acc-owner'};
    await session.restore('https://jamaat.example.org', RecoveryPhrase.parse(words));
    server.signIns = 5; // the server forgot tok-1
    server.expireTokens = true;

    await session.api.get('/v1/me');
    expect(server.signIns, 6);
    expect(server.requests.last.headers['authorization'], 'Bearer tok-6');
  });

  test('server errors come back as ApiException with the code', () async {
    server.routes['DELETE /v1/groups/g1'] = (r) => const ApiFail(403, 'forbidden');
    await session.restore('https://jamaat.example.org', RecoveryPhrase.parse(words));

    await expectLater(
      session.api.delete('/v1/groups/g1'),
      throwsA(isA<ApiException>().having((e) => e.status, 'status', 403).having((e) => e.code, 'code', 'forbidden')),
    );
  });

  test('a stored account loads on start; signing out forgets it', () async {
    await session.restore('https://jamaat.example.org', RecoveryPhrase.parse(words));
    final again = Session(store: store, client: server.client);
    expect(await again.load(), isTrue);
    expect(again.isSignedIn, isTrue);

    await again.signOut();
    expect(store.values, isEmpty);
    expect(await Session(store: store, client: server.client).load(), isFalse);
  });

  test('no internet comes back as an offline error', () async {
    final s = Session(store: store, client: FailingClient());
    await expectLater(
      s.restore('https://jamaat.example.org', RecoveryPhrase.parse(words)),
      throwsA(isA<ApiException>().having((e) => e.code, 'code', 'offline')),
    );
  });
}
