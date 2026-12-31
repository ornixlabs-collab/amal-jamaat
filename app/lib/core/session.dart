import 'dart:convert';

import 'package:http/http.dart' as http;

import 'api.dart';
import 'key_store.dart';
import 'phrase.dart';

/// The signed-in account on this computer: its words in the keychain, the
/// server's address and the current token.
class Session {
  Session({required KeyStore store, required http.Client client})
      : _store = store,
        _client = client;

  static const phraseKey = 'jamaat.phrase';
  static const serverKey = 'jamaat.server';

  final KeyStore _store;
  final http.Client _client;

  RecoveryPhrase? _phrase;
  String? _server;
  String? _token;
  String? accountId;
  JamaatApi? _api;

  bool get isSignedIn => _api != null;
  String? get server => _server;

  JamaatApi get api {
    final api = _api;
    if (api == null) {
      throw StateError('not signed in');
    }
    return api;
  }

  /// Loads a stored account. Signs in on the first request, not here, so
  /// the app opens offline too.
  Future<bool> load() async {
    final words = await _store.read(phraseKey);
    final server = await _store.read(serverKey);
    if (words == null || server == null) {
      return false;
    }
    _phrase = RecoveryPhrase.parse(words);
    _server = server;
    _api = _newApi();
    return true;
  }

  /// Signs in with typed words; keeps them only once the server accepts.
  Future<void> restore(String address, RecoveryPhrase phrase) async {
    final server = normalizeAddress(address);
    _phrase = phrase;
    _server = server;
    try {
      await _signIn();
    } catch (_) {
      _phrase = null;
      _server = null;
      rethrow;
    }
    await _store.write(phraseKey, phrase.words.join(' '));
    await _store.write(serverKey, server);
    _api = _newApi();
  }

  Future<void> signOut() async {
    await _store.write(phraseKey, null);
    await _store.write(serverKey, null);
    _phrase = null;
    _server = null;
    _token = null;
    accountId = null;
    _api = null;
  }

  JamaatApi _newApi() => JamaatApi(
        baseUrl: _server!,
        client: _client,
        token: ({bool fresh = false}) async {
          if (fresh || _token == null) {
            await _signIn();
          }
          return _token!;
        },
      );

  Future<void> _signIn() async {
    final key = await _phrase!.keyPair();
    final ch = (await JamaatApi.send(_client, 'POST', Uri.parse('$_server/v1/auth/challenge'))).unwrap() as Map<String, dynamic>;
    final sig = await key.signChallenge(base64.decode(ch['nonce'] as String));
    final res = (await JamaatApi.send(_client, 'POST', Uri.parse('$_server/v1/auth/sign-in'), body: {
      'public_key': base64.encode(await key.publicKey()),
      'challenge_id': ch['id'],
      'signature': base64.encode(sig),
    }))
        .unwrap() as Map<String, dynamic>;
    _token = res['token'] as String;
    accountId = res['account_id'] as String;
  }

  /// https only, but plain http for localhost while testing. No trailing slash.
  static String normalizeAddress(String typed) {
    var s = typed.trim();
    while (s.endsWith('/')) {
      s = s.substring(0, s.length - 1);
    }
    final u = Uri.tryParse(s);
    final local = u != null && (u.host == 'localhost' || u.host == '127.0.0.1');
    if (u == null || u.host.isEmpty || !(u.scheme == 'https' || (u.scheme == 'http' && local)) || u.path.isNotEmpty || u.hasQuery) {
      throw const ApiException('bad_address');
    }
    return s;
  }
}
