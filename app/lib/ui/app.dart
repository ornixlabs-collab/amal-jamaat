import 'package:material_ui/material_ui.dart';

import '../core/key_store.dart';
import '../core/session.dart';
import '../l10n/app_localizations.dart';
import 'palette.dart';
import 'shell.dart';
import 'sign_in.dart';

/// The app: Bangla by default like the phone, English on request; follows
/// the system's light or dark mode.
class JamaatApp extends StatefulWidget {
  const JamaatApp({super.key, required this.session, required this.store, this.defaultServer = ''});

  final Session session;
  final KeyStore store;
  final String defaultServer;

  static const localeKey = 'jamaat.locale';

  @override
  State<JamaatApp> createState() => _JamaatAppState();
}

class _JamaatAppState extends State<JamaatApp> {
  Locale _locale = const Locale('bn');
  bool? _signedIn;
  bool _noKeychain = false;

  @override
  void initState() {
    super.initState();
    _start();
  }

  Future<void> _start() async {
    String? lang;
    var signedIn = false;
    var noKeychain = false;
    try {
      lang = await widget.store.read(JamaatApp.localeKey);
      signedIn = await widget.session.load();
    } on KeyStoreUnavailable {
      noKeychain = true;
    } catch (_) {
      signedIn = false;
    }
    if (mounted) {
      setState(() {
        _locale = Locale(lang == 'en' ? 'en' : 'bn');
        _signedIn = signedIn;
        _noKeychain = noKeychain;
      });
    }
  }

  void _toggleLocale() {
    final next = _locale.languageCode == 'bn' ? 'en' : 'bn';
    widget.store.write(JamaatApp.localeKey, next);
    setState(() => _locale = Locale(next));
  }

  Future<void> _signOut() async {
    await widget.session.signOut();
    setState(() => _signedIn = false);
  }

  @override
  Widget build(BuildContext context) {
    final signedIn = _signedIn;
    return MaterialApp(
      title: 'Amal Muhasabah',
      debugShowCheckedModeBanner: false,
      locale: _locale,
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: const [AppLocalizations.delegate, ...GlobalMaterialLocalizations.delegates],
      theme: buildTheme(Palette.light, Brightness.light),
      darkTheme: buildTheme(Palette.dark, Brightness.dark),
      home: signedIn == null
          ? const Scaffold(body: SizedBox.shrink())
          : _noKeychain
          ? const _NoKeychain()
          : signedIn
          ? Shell(session: widget.session, onSignOut: _signOut, onToggleLocale: _toggleLocale)
          : SignInScreen(
              session: widget.session,
              defaultServer: widget.defaultServer,
              onSignedIn: () => setState(() => _signedIn = true),
              onToggleLocale: _toggleLocale,
            ),
    );
  }
}

class _NoKeychain extends StatelessWidget {
  const _NoKeychain();

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    return Scaffold(
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(Icons.key_off_outlined, size: 40, color: p.accent),
              const SizedBox(height: 14),
              Text(
                t.noKeychainTitle,
                textAlign: TextAlign.center,
                style: TextStyle(fontSize: 20, fontWeight: FontWeight.w600, color: p.text),
              ),
              const SizedBox(height: 8),
              Text(
                t.noKeychainBody,
                textAlign: TextAlign.center,
                style: TextStyle(fontSize: 15, color: p.muted, height: 1.5),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
