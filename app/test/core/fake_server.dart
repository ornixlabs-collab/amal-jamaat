import 'dart:convert';

import 'package:amal_jamaat/core/key_store.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

/// A small stand-in for the Go server: sign-in, and any route a test adds.
class FakeServer {
  FakeServer();

  final requests = <http.Request>[];
  final routes = <String, Object? Function(http.Request)>{};
  int signIns = 0;
  bool expireTokens = false;
  String? acceptedKey;

  late final client = MockClient((req) async {
    requests.add(req);
    final key = '${req.method} ${req.url.path}';
    if (key == 'POST /v1/auth/challenge') {
      return _ok({'id': 'ch-1', 'nonce': base64.encode(utf8.encode('nonce')), 'expires_in': 120});
    }
    if (key == 'POST /v1/auth/sign-in') {
      final body = jsonDecode(req.body) as Map<String, dynamic>;
      if (acceptedKey != null && body['public_key'] != acceptedKey) {
        return _err(403, 'invite_required');
      }
      signIns++;
      return _ok({'account_id': 'acc-owner', 'token': 'tok-$signIns', 'expires_at': '2027-01-01T00:00:00Z'});
    }
    if (expireTokens && req.headers['authorization'] != 'Bearer tok-$signIns') {
      return _err(401, 'unauthorized');
    }
    final handler = routes[key];
    if (handler == null) {
      return _err(404, 'not_found');
    }
    final out = handler(req);
    if (out is ApiFail) {
      return _err(out.status, out.code);
    }
    return _ok(out);
  });

  static http.Response _ok(Object? data) =>
      http.Response(jsonEncode({'data': data, 'error': null}), 200, headers: {'content-type': 'application/json'});

  static http.Response _err(int status, String code) => http.Response(
    jsonEncode({
      'data': null,
      'error': {'code': code, 'message': code},
    }),
    status,
    headers: {'content-type': 'application/json'},
  );
}

class ApiFail {
  const ApiFail(this.status, this.code);
  final int status;
  final String code;
}

class MemoryKeyStore implements KeyStore {
  final values = <String, String>{};

  @override
  Future<String?> read(String key) async => values[key];

  @override
  Future<void> write(String key, String? value) async {
    if (value == null) {
      values.remove(key);
    } else {
      values[key] = value;
    }
  }
}

class FailingClient extends http.BaseClient {
  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) => throw http.ClientException('no route to host');
}
