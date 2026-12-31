import 'dart:io';

import 'package:amal_jamaat/core/key_store.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('on Linux with no Secret Service, the store refuses instead of crashing', () async {
    var asked = 0;
    final store = SystemKeyStore(
      linuxCheck: () async {
        asked++;
        return false;
      },
    );
    await expectLater(store.read('x'), throwsA(isA<KeyStoreUnavailable>()));
    await expectLater(store.write('x', 'y'), throwsA(isA<KeyStoreUnavailable>()));
    expect(asked, 1, reason: 'D-Bus is asked once');
  }, skip: !Platform.isLinux);
}
