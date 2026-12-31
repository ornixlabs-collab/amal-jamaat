import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;

/// A failed call. code is the server's error code, or one of the app's own:
/// offline, timeout, bad_address, bad_response.
class ApiException implements Exception {
  const ApiException(this.code, {this.status = 0, this.message = ''});

  final String code;
  final int status;
  final String message;

  @override
  String toString() => 'ApiException($code, $status)';
}

typedef TokenSource = Future<String> Function({bool fresh});

/// Calls the Jamaat server: adds the token, unwraps {data, error}, and signs
/// in again once when the token has expired.
class JamaatApi {
  JamaatApi({required this.baseUrl, required http.Client client, required TokenSource token})
      : _client = client,
        _token = token;

  final String baseUrl;
  final http.Client _client;
  final TokenSource _token;

  static const timeout = Duration(seconds: 15);

  Future<Object?> get(String path, [Map<String, String>? query]) => _call('GET', path, query: query);
  Future<Object?> post(String path, [Object? body]) => _call('POST', path, body: body);
  Future<Object?> put(String path, [Object? body]) => _call('PUT', path, body: body);
  Future<Object?> delete(String path) => _call('DELETE', path);

  Future<Object?> _call(String method, String path, {Object? body, Map<String, String>? query}) async {
    var token = await _token();
    var resp = await send(_client, method, _uri(path, query), body: body, token: token);
    if (resp.status == 401) {
      token = await _token(fresh: true);
      resp = await send(_client, method, _uri(path, query), body: body, token: token);
    }
    return resp.unwrap();
  }

  Uri _uri(String path, Map<String, String>? query) {
    final u = Uri.parse('$baseUrl$path');
    return query == null ? u : u.replace(queryParameters: query);
  }

  /// One request, with no token handling. Also used for sign-in.
  static Future<ApiResponse> send(http.Client client, String method, Uri uri, {Object? body, String? token}) async {
    final req = http.Request(method, uri)
      ..headers['Accept'] = 'application/json'
      ..headers['User-Agent'] = 'amal-muhasabah-desktop';
    if (token != null) {
      req.headers['Authorization'] = 'Bearer $token';
    }
    if (body != null) {
      req.headers['Content-Type'] = 'application/json';
      req.body = jsonEncode(body);
    }
    try {
      final streamed = await client.send(req).timeout(timeout);
      final resp = await http.Response.fromStream(streamed).timeout(timeout);
      return ApiResponse(resp.statusCode, resp.body);
    } on TimeoutException {
      throw const ApiException('timeout');
    } on http.ClientException {
      throw const ApiException('offline');
    }
  }
}

class ApiResponse {
  const ApiResponse(this.status, this.body);

  final int status;
  final String body;

  Object? unwrap() {
    Map<String, dynamic> env;
    try {
      env = jsonDecode(body) as Map<String, dynamic>;
    } on FormatException {
      throw ApiException('bad_response', status: status);
    } on TypeError {
      throw ApiException('bad_response', status: status);
    }
    final err = env['error'];
    if (err is Map<String, dynamic>) {
      throw ApiException(err['code'] as String? ?? 'error', status: status, message: err['message'] as String? ?? '');
    }
    if (status >= 400) {
      throw ApiException('error', status: status);
    }
    return env['data'];
  }
}
