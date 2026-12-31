import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';

import 'core/key_store.dart';
import 'core/session.dart';
import 'ui/app.dart';

/// The server address filled in on first start, set at build time:
/// flutter build linux --dart-define=JAMAAT_URL=https://jamaat.example.org
const defaultServer = String.fromEnvironment('JAMAAT_URL');

void main() {
  final store = SystemKeyStore();
  runApp(
    JamaatApp(
      session: Session(store: store, client: http.Client()),
      store: store,
      defaultServer: defaultServer,
    ),
  );
}
