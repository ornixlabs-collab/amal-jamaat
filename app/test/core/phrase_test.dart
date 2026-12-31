import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:amal_jamaat/core/phrase.dart';
import 'package:amal_jamaat/core/wordlist.dart';
import 'package:flutter_test/flutter_test.dart';

String hex(List<int> b) => b.map((x) => x.toRadixString(16).padLeft(2, '0')).join();

void main() {
  test('the wordlist is the server\'s list', () {
    final server = File('../server/internal/phrase/english.txt').readAsStringSync().split(RegExp(r'\s+')).where((w) => w.isNotEmpty).toList();
    expect(bip39English, server);
  });

  test('entropy turns into words with the BIP-39 checksum', () {
    expect(
      RecoveryPhrase.fromEntropy(Uint8List(16)).words.join(' '),
      'abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about',
    );
    expect(
      RecoveryPhrase.fromEntropy(Uint8List.fromList(List.filled(16, 0x7f))).words.join(' '),
      'legal winner thank year wave sausage worth useful legal winner thank yellow',
    );
  });

  test('the seed matches the official BIP-39 vector', () async {
    final p = RecoveryPhrase.parse('abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about');
    expect(
      hex(await p.seed(passphrase: 'TREZOR')),
      'c55257c360c07c72029aebc1b53c05ed0362ada38ead3e3e9efa3708e53495531f09a6987599d18264c1e1c92f2cf141630c7a3c4ab7c81b2f001698e7463b04',
    );
  });

  test('the account key is the one the phone and the server make', () async {
    final p = RecoveryPhrase.parse('legal winner thank year wave sausage worth useful legal winner thank yellow');
    final key = await p.keyPair();
    expect(base64.encode(await key.publicKey()), 'xvKsVZiXDHljNxTT61w017/D6S2ljHNUs3mW2aSvOrI=');
  });

  test('typed words are cleaned: case, spaces and line breaks', () {
    final p = RecoveryPhrase.parse('  Legal winner THANK year\nwave sausage   worth useful legal winner thank yellow ');
    expect(p.words.first, 'legal');
    expect(p.words, hasLength(12));
  });

  test('a wrong count, an unknown word or a bad checksum is refused', () {
    expect(() => RecoveryPhrase.parse('legal winner thank'), throwsA(isA<PhraseException>().having((e) => e.reason, 'reason', PhraseProblem.count)));
    expect(
      () => RecoveryPhrase.parse('legal winner thank year wave sausage worth useful legal winner thank yelow'),
      throwsA(isA<PhraseException>().having((e) => e.reason, 'reason', PhraseProblem.unknownWord).having((e) => e.word, 'word', 'yelow')),
    );
    expect(
      () => RecoveryPhrase.parse('legal winner thank year wave sausage worth useful legal winner thank thank'),
      throwsA(isA<PhraseException>().having((e) => e.reason, 'reason', PhraseProblem.checksum)),
    );
  });

  test('a fresh phrase has 12 valid words and round-trips', () {
    final p = RecoveryPhrase.generate();
    expect(RecoveryPhrase.parse(p.words.join(' ')).words, p.words);
  });

  test('sign-in signatures verify against the public key', () async {
    final key = await RecoveryPhrase.parse('legal winner thank year wave sausage worth useful legal winner thank yellow').keyPair();
    final nonce = utf8.encode('nonce-bytes');
    final sig = await key.signChallenge(nonce);
    expect(sig, hasLength(64));
    expect(await key.verifyChallenge(nonce, sig), isTrue);
    expect(await key.verifyChallenge(utf8.encode('other'), sig), isFalse);
  });
}
