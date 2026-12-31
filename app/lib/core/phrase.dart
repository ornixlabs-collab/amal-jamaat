import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:cryptography/cryptography.dart';
import 'package:cryptography/dart.dart';

import 'wordlist.dart';

/// The prefix the server signs a sign-in nonce with (auth.messagePrefix).
const _authPrefix = 'amal-jamaat-auth-v1:';

enum PhraseProblem { count, unknownWord, checksum }

class PhraseException implements Exception {
  const PhraseException(this.reason, [this.word]);

  final PhraseProblem reason;
  final String? word;

  @override
  String toString() => 'PhraseException($reason${word == null ? '' : ', $word'})';
}

/// The 12-word recovery phrase of an account, made and read the same way
/// as the phone and the server: BIP-39 English words, the seed from PBKDF2
/// with no passphrase, the Ed25519 key from its first 32 bytes.
class RecoveryPhrase {
  RecoveryPhrase._(this.words);

  final List<String> words;

  static final _index = {for (var i = 0; i < bip39English.length; i++) bip39English[i]: i};

  /// A fresh phrase from 16 random bytes.
  factory RecoveryPhrase.generate() {
    final rnd = Random.secure();
    return RecoveryPhrase.fromEntropy(Uint8List.fromList(List.generate(16, (_) => rnd.nextInt(256))));
  }

  factory RecoveryPhrase.fromEntropy(Uint8List entropy) {
    assert(entropy.length == 16);
    final sum = sha256Sync(entropy);
    final bits = [...entropy, sum[0]];
    final words = <String>[];
    for (var i = 0; i < 12; i++) {
      var index = 0;
      for (var b = i * 11; b < i * 11 + 11; b++) {
        index = index << 1 | (bits[b ~/ 8] >> (7 - b % 8)) & 1;
      }
      words.add(bip39English[index]);
    }
    return RecoveryPhrase._(List.unmodifiable(words));
  }

  /// Reads typed words: any case, any spacing. Checks the count, each word
  /// and the checksum, so a typo never makes a different account.
  factory RecoveryPhrase.parse(String typed) {
    final words = typed.toLowerCase().split(RegExp(r'\s+')).where((w) => w.isNotEmpty).toList();
    if (words.length != 12) {
      throw const PhraseException(PhraseProblem.count);
    }
    final indexes = <int>[];
    for (final w in words) {
      final i = _index[w];
      if (i == null) {
        throw PhraseException(PhraseProblem.unknownWord, w);
      }
      indexes.add(i);
    }
    final bits = List<int>.filled(17, 0);
    for (var i = 0; i < 132; i++) {
      final bit = (indexes[i ~/ 11] >> (10 - i % 11)) & 1;
      bits[i ~/ 8] |= bit << (7 - i % 8);
    }
    final entropy = Uint8List.fromList(bits.sublist(0, 16));
    if ((sha256Sync(entropy)[0] >> 4) != (bits[16] >> 4)) {
      throw const PhraseException(PhraseProblem.checksum);
    }
    return RecoveryPhrase._(List.unmodifiable(words));
  }

  /// The 64-byte BIP-39 seed.
  Future<List<int>> seed({String passphrase = ''}) async {
    final key = await Pbkdf2(
      macAlgorithm: Hmac.sha512(),
      iterations: 2048,
      bits: 512,
    ).deriveKey(secretKey: SecretKey(utf8.encode(words.join(' '))), nonce: utf8.encode('mnemonic$passphrase'));
    return key.extractBytes();
  }

  Future<AccountKey> keyPair() async {
    final seed = await this.seed();
    return AccountKey(await Ed25519().newKeyPairFromSeed(seed.sublist(0, 32)));
  }
}

/// The account's Ed25519 key pair.
class AccountKey {
  AccountKey(this._pair);

  final SimpleKeyPair _pair;

  Future<List<int>> publicKey() async => (await _pair.extractPublicKey()).bytes;

  Future<List<int>> signChallenge(List<int> nonce) async {
    final sig = await Ed25519().sign([...utf8.encode(_authPrefix), ...nonce], keyPair: _pair);
    return sig.bytes;
  }

  Future<bool> verifyChallenge(List<int> nonce, List<int> signature) async {
    final pub = await _pair.extractPublicKey();
    return Ed25519().verify([...utf8.encode(_authPrefix), ...nonce], signature: Signature(signature, publicKey: pub));
  }
}

List<int> sha256Sync(List<int> data) => const DartSha256().hashSync(data).bytes;
