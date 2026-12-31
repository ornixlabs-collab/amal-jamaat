import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Where the account's words and session live. On the desktop that is the
/// system keychain (Keychain on macOS, Credential Manager on Windows, the
/// Secret Service on Linux), never a plain file.
abstract class KeyStore {
  Future<String?> read(String key);

  /// Writes value, or deletes the key when value is null.
  Future<void> write(String key, String? value);
}

class SystemKeyStore implements KeyStore {
  const SystemKeyStore();

  static const _storage = FlutterSecureStorage();

  @override
  Future<String?> read(String key) => _storage.read(key: key);

  @override
  Future<void> write(String key, String? value) =>
      value == null ? _storage.delete(key: key) : _storage.write(key: key, value: value);
}
