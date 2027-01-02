import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';

import '../l10n/app_localizations.dart';
import 'errors.dart';
import 'palette.dart';

/// Formats a number or a date in the app's language (Bengali digits in Bangla).
class Fmt {
  Fmt(BuildContext context) : _locale = Localizations.localeOf(context).toLanguageTag();

  final String _locale;

  String num(int n) => NumberFormat.decimalPattern(_locale).format(n);
  String day(DateTime d) => DateFormat.yMMMd(_locale).format(d.toLocal());

  /// Bangla uses the 24-hour clock, so no English AM/PM sits among Bengali digits.
  String dayTime(DateTime d) =>
      (_locale.startsWith('bn') ? DateFormat.yMMMd(_locale).add_Hm() : DateFormat.yMMMd(_locale).add_jm()).format(d.toLocal());
  String percent(int? p) => p == null ? '–' : '${num(p)}%';
}

class PageHeader extends StatelessWidget {
  const PageHeader({super.key, required this.title, this.subtitle, this.actions = const []});

  final String title;
  final String? subtitle;
  final List<Widget> actions;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(28, 22, 28, 14),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.center,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: TextStyle(fontSize: 24, fontWeight: FontWeight.w600, color: p.text, height: 1.2),
                ),
                if (subtitle != null) ...[const SizedBox(height: 4), Text(subtitle!, style: TextStyle(fontSize: 14, color: p.muted))],
              ],
            ),
          ),
          ...actions.expand((a) => [const SizedBox(width: 8), a]),
        ],
      ),
    );
  }
}

class PanelCard extends StatelessWidget {
  const PanelCard({super.key, this.title, this.trailing, required this.child, this.padding = const EdgeInsets.fromLTRB(18, 16, 18, 16)});

  final String? title;
  final Widget? trailing;
  final Widget child;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return Material(
      color: p.card,
      shape: RoundedRectangleBorder(
        side: BorderSide(color: p.line),
        borderRadius: BorderRadius.circular(16),
      ),
      clipBehavior: Clip.antiAlias,
      child: Padding(
        padding: padding,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            if (title != null) ...[
              Row(
                children: [
                  Expanded(
                    child: Text(
                      title!,
                      style: TextStyle(fontSize: 15, fontWeight: FontWeight.w600, color: p.text),
                    ),
                  ),
                  ?trailing,
                ],
              ),
              const SizedBox(height: 10),
            ],
            child,
          ],
        ),
      ),
    );
  }
}

class StatTile extends StatelessWidget {
  const StatTile({super.key, required this.value, required this.label});

  final String value;
  final String label;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
      decoration: BoxDecoration(
        color: p.card,
        border: Border.all(color: p.line),
        borderRadius: BorderRadius.circular(14),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            value,
            style: TextStyle(
              fontSize: 28,
              fontWeight: FontWeight.w600,
              color: p.text,
              height: 1.1,
              fontFeatures: const [FontFeature.tabularFigures()],
            ),
          ),
          const SizedBox(height: 2),
          Text(
            label,
            style: TextStyle(fontSize: 13.5, color: p.muted),
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
          ),
        ],
      ),
    );
  }
}

/// A thin progress bar for a score.
class ScoreBar extends StatelessWidget {
  const ScoreBar({super.key, required this.percent, this.width = 110});

  final int? percent;
  final double width;

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return SizedBox(
      width: width,
      height: 6,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(3),
        child: Stack(
          children: [
            Positioned.fill(child: ColoredBox(color: p.raised)),
            FractionallySizedBox(
              widthFactor: (percent ?? 0) / 100,
              child: ColoredBox(color: p.accent),
            ),
          ],
        ),
      ),
    );
  }
}

/// Loads data, and shows a spinner, the error with a retry, or the content.
class Loader<T> extends StatefulWidget {
  const Loader({super.key, required this.load, required this.builder});

  final Future<T> Function() load;
  final Widget Function(BuildContext context, T data, VoidCallback reload) builder;

  @override
  State<Loader<T>> createState() => _LoaderState<T>();
}

class _LoaderState<T> extends State<Loader<T>> {
  late Future<T> _future = widget.load();

  void _reload() => setState(() => _future = widget.load());

  @override
  Widget build(BuildContext context) {
    final p = Palette.of(context);
    return FutureBuilder<T>(
      future: _future,
      builder: (context, snap) {
        if (snap.hasError) {
          return Center(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  errorText(context, snap.error!),
                  style: TextStyle(color: p.muted, fontSize: 15),
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 12),
                OutlinedButton(onPressed: _reload, child: Text(AppLocalizations.of(context).retry)),
              ],
            ),
          );
        }
        if (!snap.hasData) {
          return Center(
            child: SizedBox.square(dimension: 28, child: CircularProgressIndicator(strokeWidth: 2.5, color: p.accent)),
          );
        }
        return widget.builder(context, snap.data as T, _reload);
      },
    );
  }
}

/// A calm line for a list with nothing in it.
class EmptyNote extends StatelessWidget {
  const EmptyNote(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 12),
    child: Text(text, style: TextStyle(color: Palette.of(context).muted, fontSize: 14.5)),
  );
}

/// Runs an action, shows its error, and tells the caller whether it worked.
Future<bool> attempt(BuildContext context, Future<void> Function() action, {String? done}) async {
  try {
    await action();
    if (context.mounted && done != null) {
      showDone(context, done);
    }
    return true;
  } catch (e) {
    if (context.mounted) {
      showError(context, e);
    }
    return false;
  }
}
