import 'dart:io';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Where the account's words and session live. On the desktop that is the
/// system keychain (Keychain on macOS, Credential Manager on Windows, the
/// Secret Service on Linux), never a plain file.
abstract class KeyStore {
  Future<String?> read(String key);

  /// Writes value, or deletes the key when value is null.
  Future<void> write(String key, String? value);
}

/// No keychain to keep the words in. On Linux: no Secret Service (such as
/// GNOME Keyring or KWallet) is running.
class KeyStoreUnavailable implements Exception {
  const KeyStoreUnavailable();
}

class SystemKeyStore implements KeyStore {
  SystemKeyStore({Future<bool> Function()? linuxCheck}) : _linuxCheck = linuxCheck ?? hasSecretService;

  static const _storage = FlutterSecureStorage();

  final Future<bool> Function() _linuxCheck;
  Future<bool>? _available;

  Future<void> _ensure() async {
    if (!Platform.isLinux) {
      return;
    }
    // The Linux plugin aborts the whole app when no Secret Service runs, so
    // ask D-Bus first and refuse cleanly.
    if (!await (_available ??= _linuxCheck())) {
      throw const KeyStoreUnavailable();
    }
  }

  @override
  Future<String?> read(String key) async {
    await _ensure();
    return _storage.read(key: key);
  }

  @override
  Future<void> write(String key, String? value) async {
    await _ensure();
    return value == null ? _storage.delete(key: key) : _storage.write(key: key, value: value);
  }
}

/// Whether the session bus has, or can start, org.freedesktop.secrets.
Future<bool> hasSecretService() async {
  if ((Platform.environment['DBUS_SESSION_BUS_ADDRESS'] ?? '').isEmpty) {
    return false;
  }
  for (final method in ['ListNames', 'ListActivatableNames']) {
    try {
      final r = await Process.run('dbus-send', [
        '--session',
        '--dest=org.freedesktop.DBus',
        '--type=method_call',
        '--print-reply',
        '/org/freedesktop/DBus',
        'org.freedesktop.DBus.$method',
      ]).timeout(const Duration(seconds: 3));
      if (r.exitCode == 0 && '${r.stdout}'.contains('"org.freedesktop.secrets"')) {
        return true;
      }
    } catch (_) {
      return false;
    }
  }
  return false;
}
