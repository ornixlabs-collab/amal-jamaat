import 'package:material_ui/material_ui.dart';

import '../core/api.dart';
import '../core/phrase.dart';
import '../l10n/app_localizations.dart';

/// A short sentence for a failed action, in the app's language.
String errorText(BuildContext context, Object error) {
  final t = AppLocalizations.of(context);
  if (error is PhraseException) {
    return switch (error.reason) {
      PhraseProblem.count => t.errCount,
      PhraseProblem.unknownWord => t.errWord(error.word ?? ''),
      PhraseProblem.checksum => t.errChecksum,
    };
  }
  if (error is ApiException) {
    return switch (error.code) {
      'offline' || 'timeout' => t.errOffline,
      'bad_address' => t.errAddress,
      'invite_required' => t.errNoAccount,
      'forbidden' => t.errForbidden,
      'last_owner' => t.errLastOwner,
      'not_found' => t.errNotFound,
      'invalid' || 'bad_request' => t.errInvalid,
      'rate_limited' => t.errRateLimited,
      _ => t.errOther,
    };
  }
  return t.errOther;
}

void showError(BuildContext context, Object error) {
  ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(errorText(context, error))));
}

void showDone(BuildContext context, String text) {
  ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text), duration: const Duration(seconds: 2)));
}
