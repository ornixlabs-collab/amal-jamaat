// Renders each screen to a PNG for a visual check:
//   CAPTURE_DIR=/some/dir flutter test test/visual
// Skipped without CAPTURE_DIR.
import 'dart:io';
import 'dart:ui' as ui;

import 'package:amal_jamaat/core/session.dart';
import 'package:amal_jamaat/ui/app.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../core/fake_server.dart';
import '../ui/app_test.dart' show platform, words;

final dir = Platform.environment['CAPTURE_DIR'];

Future<void> loadFonts() async {
  final loader = FontLoader('Anek');
  for (final w in ['Regular', 'Medium', 'SemiBold', 'Bold']) {
    loader.addFont(Future.value(ByteData.sublistView(File('assets/fonts/AnekBangla-$w.ttf').readAsBytesSync())));
  }
  await loader.load();
  final icons = FontLoader('MaterialIcons');
  final iconFile = File('${Platform.environment['FLUTTER_ROOT']}/bin/cache/artifacts/material_fonts/MaterialIcons-Regular.otf');
  if (iconFile.existsSync()) {
    icons.addFont(Future.value(ByteData.sublistView(iconFile.readAsBytesSync())));
    await icons.load();
  }
}

Future<void> shot(WidgetTester tester, String name) async {
  await tester.pumpAndSettle();
  final boundary = tester.renderObject<RenderRepaintBoundary>(find.byKey(const ValueKey('cap')));
  final image = await tester.runAsync(() => boundary.toImage(pixelRatio: 1));
  final bytes = await tester.runAsync(() => image!.toByteData(format: ui.ImageByteFormat.png));
  File('$dir/$name.png').writeAsBytesSync(bytes!.buffer.asUint8List());
}

void main() {
  for (final dark in [false, true]) {
    testWidgets('capture ${dark ? 'dark' : 'light'}', skip: dir == null, (tester) async {
      await tester.runAsync(loadFonts);
      tester.view.physicalSize = const Size(1280, 800);
      tester.view.devicePixelRatio = 1;
      tester.platformDispatcher.platformBrightnessTestValue = dark ? Brightness.dark : Brightness.light;
      addTearDown(tester.view.reset);
      final server = FakeServer();
      for (final e in platform().entries) {
        server.routes[e.key] = e.value;
      }
      server.routes['GET /v1/settings'] = (r) => {
        'signup_mode': 'invite',
        'top_level_creators': 'owners',
        'reminder_limit': 5,
        'report_keep_days': 365,
        'deputy_everyday': true,
        'deputy_groups': true,
        'deputy_admins': false,
      };
      server.routes['GET /v1/notices'] = (r) => {
        'notices': [
          {'id': 'n1', 'title': 'Ramadan timetable', 'body': 'Taraweeh starts at 8:15 pm.', 'until': '2027-01-07T00:00:00Z'},
        ],
      };
      final store = MemoryKeyStore()..values[JamaatApp.localeKey] = dark ? 'bn' : 'en';
      await tester.pumpWidget(
        RepaintBoundary(
          key: const ValueKey('cap'),
          child: JamaatApp(
            session: Session(store: store, client: server.client),
            store: store,
          ),
        ),
      );
      final suffix = dark ? 'dark-bn' : 'light-en';
      await shot(tester, '0-signin-$suffix');
      store.values[Session.phraseKey] = words;
      store.values[Session.serverKey] = 'https://jamaat.example.org';
      await tester.pumpWidget(
        RepaintBoundary(
          key: const ValueKey('cap'),
          child: JamaatApp(
            key: UniqueKey(),
            session: Session(store: store, client: server.client),
            store: store,
          ),
        ),
      );
      await shot(tester, '1-overview-$suffix');
      final labels = dark
          ? ['জামাত কাঠামো', 'প্রতিবেদন', 'ভূমিকা ও অনুমতি', 'প্ল্যাটফর্ম সেটিংস', 'নিরাপত্তা ও নিরীক্ষা']
          : ['Group tree', 'Reports', 'People and roles', 'Platform settings', 'Safety and audit'];
      for (var i = 0; i < labels.length; i++) {
        await tester.tap(find.text(labels[i]).first);
        await tester.pumpAndSettle();
        if (i == 0) {
          await tester.tap(find.text('Masjid').first);
        }
        await shot(tester, '${i + 2}-${labels[i].hashCode.abs() % 1000}-$suffix');
      }
    });
  }
}
