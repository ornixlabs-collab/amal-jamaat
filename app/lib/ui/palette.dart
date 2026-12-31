import 'package:material_ui/material_ui.dart';

/// The control panel's colors, from the approved design: deep green with a
/// gold accent at night, warm paper with deep green by day.
@immutable
class Palette extends ThemeExtension<Palette> {
  const Palette({
    required this.page,
    required this.side,
    required this.card,
    required this.raised,
    required this.line,
    required this.text,
    required this.muted,
    required this.accent,
    required this.onAccent,
    required this.danger,
    required this.tile,
  });

  static const dark = Palette(
    page: Color(0xFF081C17),
    side: Color(0xFF0B231D),
    card: Color(0xFF0E2721),
    raised: Color(0xFF15342C),
    line: Color(0xFF1E3D34),
    text: Color(0xFFF2EDE1),
    muted: Color(0xFFA9BAB1),
    accent: Color(0xFFE6C987),
    onAccent: Color(0xFF0A1F19),
    danger: Color(0xFFF09482),
    tile: Color(0xFF163A30),
  );

  static const light = Palette(
    page: Color(0xFFFBF8F0),
    side: Color(0xFFF4EFE3),
    card: Color(0xFFFFFDF7),
    raised: Color(0xFFF1ECE0),
    line: Color(0xFFE6DECB),
    text: Color(0xFF1D2A25),
    muted: Color(0xFF56645E),
    accent: Color(0xFF0D4A3A),
    onAccent: Color(0xFFFBF8F0),
    danger: Color(0xFFA33A2B),
    tile: Color(0xFFEFE7D3),
  );

  final Color page, side, card, raised, line, text, muted, accent, onAccent, danger, tile;

  static Palette of(BuildContext context) => Theme.of(context).extension<Palette>()!;

  @override
  Palette copyWith() => this;

  @override
  Palette lerp(Palette? other, double t) => t < 0.5 || other == null ? this : other;
}

ThemeData buildTheme(Palette p, Brightness brightness) {
  final scheme = ColorScheme.fromSeed(seedColor: p.accent, brightness: brightness).copyWith(
    primary: p.accent,
    onPrimary: p.onAccent,
    surface: p.card,
    onSurface: p.text,
    onSurfaceVariant: p.muted,
    outline: p.line,
    outlineVariant: p.line,
    error: p.danger,
    surfaceContainerHighest: p.raised,
  );
  final radius = BorderRadius.circular(10);
  return ThemeData(
    useMaterial3: true,
    brightness: brightness,
    colorScheme: scheme,
    fontFamily: 'Anek',
    scaffoldBackgroundColor: p.page,
    extensions: [p],
    dividerTheme: DividerThemeData(color: p.line, space: 1, thickness: 1),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: p.accent,
        foregroundColor: p.onAccent,
        minimumSize: const Size(0, 40),
        shape: RoundedRectangleBorder(borderRadius: radius),
        textStyle: const TextStyle(fontFamily: 'Anek', fontSize: 14, fontWeight: FontWeight.w500),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        foregroundColor: p.text,
        side: BorderSide(color: p.line),
        minimumSize: const Size(0, 40),
        shape: RoundedRectangleBorder(borderRadius: radius),
        textStyle: const TextStyle(fontFamily: 'Anek', fontSize: 14, fontWeight: FontWeight.w500),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: p.raised,
      border: OutlineInputBorder(borderRadius: radius, borderSide: BorderSide.none),
      focusedBorder: OutlineInputBorder(
        borderRadius: radius,
        borderSide: BorderSide(color: p.accent, width: 2),
      ),
      labelStyle: TextStyle(color: p.muted),
      hintStyle: TextStyle(color: p.muted),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: p.card,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
    ),
    snackBarTheme: SnackBarThemeData(
      behavior: SnackBarBehavior.floating,
      backgroundColor: p.text,
      contentTextStyle: TextStyle(color: p.page, fontFamily: 'Anek'),
    ),
    segmentedButtonTheme: SegmentedButtonThemeData(
      style: ButtonStyle(
        backgroundColor: WidgetStateProperty.resolveWith((s) => s.contains(WidgetState.selected) ? p.accent : p.card),
        foregroundColor: WidgetStateProperty.resolveWith((s) => s.contains(WidgetState.selected) ? p.onAccent : p.text),
        side: WidgetStateProperty.all(BorderSide(color: p.line)),
        textStyle: WidgetStateProperty.all(const TextStyle(fontFamily: 'Anek', fontSize: 13.5, fontWeight: FontWeight.w500)),
      ),
    ),
    switchTheme: SwitchThemeData(
      thumbColor: WidgetStateProperty.resolveWith((s) => s.contains(WidgetState.selected) ? p.onAccent : p.muted),
      trackColor: WidgetStateProperty.resolveWith((s) => s.contains(WidgetState.selected) ? p.accent : p.raised),
      trackOutlineColor: WidgetStateProperty.all(p.line),
    ),
  );
}
