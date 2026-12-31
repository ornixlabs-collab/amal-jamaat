import 'package:material_ui/material_ui.dart';

import '../core/phrase.dart';
import '../core/session.dart';
import '../l10n/app_localizations.dart';
import 'errors.dart';
import 'palette.dart';

class SignInScreen extends StatefulWidget {
  const SignInScreen({super.key, required this.session, required this.onSignedIn, required this.onToggleLocale, this.defaultServer = ''});

  final Session session;
  final VoidCallback onSignedIn;
  final VoidCallback onToggleLocale;
  final String defaultServer;

  @override
  State<SignInScreen> createState() => _SignInScreenState();
}

class _SignInScreenState extends State<SignInScreen> {
  late final _server = TextEditingController(text: widget.defaultServer);
  final _words = TextEditingController();
  String? _error;
  bool _busy = false;

  @override
  void dispose() {
    _server.dispose();
    _words.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final phrase = RecoveryPhrase.parse(_words.text);
      await widget.session.restore(_server.text, phrase);
      _words.clear();
      widget.onSignedIn();
    } catch (e) {
      if (mounted) {
        setState(() => _error = errorText(context, e));
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppLocalizations.of(context);
    final p = Palette.of(context);
    return Scaffold(
      body: Stack(
        children: [
          Positioned(
            top: 16,
            right: 16,
            child: TextButton(
              onPressed: widget.onToggleLocale,
              child: Text(t.language, style: TextStyle(color: p.muted)),
            ),
          ),
          Center(
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(24),
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 460),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                      t.appName,
                      textAlign: TextAlign.center,
                      style: TextStyle(fontSize: 26, fontWeight: FontWeight.w600, color: p.text),
                    ),
                    Text(
                      t.panelName,
                      textAlign: TextAlign.center,
                      style: TextStyle(fontSize: 14, fontWeight: FontWeight.w500, color: p.accent),
                    ),
                    const SizedBox(height: 28),
                    Text(
                      t.signInTitle,
                      textAlign: TextAlign.center,
                      style: TextStyle(fontSize: 22, fontWeight: FontWeight.w600, color: p.text),
                    ),
                    const SizedBox(height: 8),
                    Text(
                      t.signInBody,
                      textAlign: TextAlign.center,
                      style: TextStyle(fontSize: 15, color: p.muted, height: 1.5),
                    ),
                    const SizedBox(height: 24),
                    TextField(
                      controller: _server,
                      decoration: InputDecoration(labelText: t.serverAddress, hintText: t.serverHint),
                      keyboardType: TextInputType.url,
                      autocorrect: false,
                    ),
                    const SizedBox(height: 12),
                    TextField(
                      controller: _words,
                      decoration: InputDecoration(labelText: t.words, errorText: _error, errorMaxLines: 3),
                      minLines: 3,
                      maxLines: 4,
                      autocorrect: false,
                      enableSuggestions: false,
                      onSubmitted: (_) => _submit(),
                    ),
                    const SizedBox(height: 16),
                    FilledButton(
                      onPressed: _busy ? null : _submit,
                      style: FilledButton.styleFrom(minimumSize: const Size.fromHeight(46)),
                      child: _busy
                          ? SizedBox.square(dimension: 20, child: CircularProgressIndicator(strokeWidth: 2.2, color: p.onAccent))
                          : Text(t.signIn),
                    ),
                    const SizedBox(height: 18),
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
                      decoration: BoxDecoration(color: p.raised, borderRadius: BorderRadius.circular(10)),
                      child: Row(
                        children: [
                          Icon(Icons.qr_code_2, size: 18, color: p.muted),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(t.linkLater, style: TextStyle(fontSize: 13, color: p.muted)),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
