// Tema aplikasi dari token design system (design/egafood-ui.css lewat tool/gen_design.dart).
// Font variabel: berat dipasang lewat fontVariations agar Inter/Montserrat tampil sama dengan hi-fi.

import 'package:material_ui/material_ui.dart';

import 'generated/tokens.g.dart';

export 'generated/tokens.g.dart';

TextStyle _f(String family, double w, double size, double height, {Color? color, double ls = 0}) => TextStyle(
      fontFamily: family,
      fontSize: size,
      height: height / size,
      fontWeight: FontWeight.values[(w ~/ 100) - 1],
      fontVariations: [FontVariation('wght', w)],
      letterSpacing: ls,
      color: color,
    );

TextStyle inter(double w, double size, double height, {Color? color, double ls = 0}) =>
    _f('Inter', w, size, height, color: color, ls: ls);
TextStyle mont(double w, double size, double height, {Color? color, double ls = 0}) =>
    _f('Montserrat', w, size, height, color: color, ls: ls);

const tabular = [FontFeature.tabularFigures()];

/// Gaya teks bernama sama dengan kelas t-* di design system.
abstract final class EgText {
  static final display = mont(800, 36, 40, color: EgColors.title, ls: -0.72);
  static final head = mont(700, 22, 28, color: EgColors.title, ls: -0.22);
  static final head20 = mont(700, 20, 28, color: EgColors.title, ls: -0.2);
  static final title = mont(700, 16, 22, color: EgColors.title);
  static final appTitle = mont(700, 20, 28, color: EgColors.title, ls: -0.2);
  static final body = inter(400, 14, 20, color: EgColors.text);
  static final lede = inter(400, 14, 20, color: EgColors.text2);
  static final ledeBold = inter(600, 14, 20, color: EgColors.text);
  static final cap = inter(500, 12, 16, color: EgColors.text2);
  static final over = inter(600, 11, 16, color: EgColors.text2, ls: 0.88);
  static final label = inter(600, 12, 16, color: EgColors.primaryInk);
  static final input = inter(400, 15, 22, color: EgColors.text);
  static final button = inter(600, 15, 20);
}

/// Bayangan elevasi --e1..--e3.
abstract final class EgShadow {
  static const e1 = [
    BoxShadow(color: Color(0x0F3A160A), offset: Offset(0, 1), blurRadius: 2),
    BoxShadow(color: Color(0x0A3A160A), offset: Offset(0, 1), blurRadius: 1),
  ];
  static const e2 = [
    BoxShadow(color: Color(0x0D3A160A), offset: Offset(0, 2), blurRadius: 4),
    BoxShadow(color: Color(0x2E3A160A), offset: Offset(0, 8), blurRadius: 20, spreadRadius: -8),
  ];
  static const e3 = [
    BoxShadow(color: Color(0x8C2A0F05), offset: Offset(0, 18), blurRadius: 30, spreadRadius: -16),
    BoxShadow(color: Color(0x402A0F05), offset: Offset(0, 4), blurRadius: 10, spreadRadius: -4),
  ];
}

/// Warna teks/latar nonaktif dan teks gelap di atas latar status (dari egafood-ui.css).
abstract final class EgExtra {
  static const disabledFg = Color(0xFF8F7E71);
  static const placeholder = Color(0xFF7A6A5E);
  static const onWaitBg = Color(0xFF5A3A00);
  static const onErrBg = Color(0xFF6E1712);
  static const errOnInverse = Color(0xFFFFB4A8);
  static const inverseAction = EgColors.corn300;
}

ThemeData egTheme() {
  final scheme = ColorScheme.fromSeed(seedColor: EgColors.primary).copyWith(
    primary: EgColors.primary,
    onPrimary: EgColors.onPrimary,
    secondary: EgColors.accent,
    onSecondary: EgColors.onAccent,
    surface: EgColors.surface,
    onSurface: EgColors.text,
    error: EgColors.err,
    onError: EgColors.onPrimary,
    outline: EgColors.lineStrong,
    outlineVariant: EgColors.line,
  );
  return ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    scaffoldBackgroundColor: EgColors.bg,
    fontFamily: 'Inter',
    textTheme: TextTheme(bodyMedium: EgText.body, bodyLarge: EgText.input),
    splashFactory: InkRipple.splashFactory,
    textSelectionTheme: TextSelectionThemeData(
      cursorColor: EgColors.primary,
      selectionColor: EgColors.accent.withValues(alpha: .3),
      selectionHandleColor: EgColors.primary,
    ),
    snackBarTheme: SnackBarThemeData(
      behavior: SnackBarBehavior.floating,
      backgroundColor: EgColors.inverse,
      contentTextStyle: inter(500, 14, 20, color: EgColors.onInverse),
      actionTextColor: EgExtra.inverseAction,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(EgRadius.md)),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: EgColors.surface,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(EgRadius.sheet)),
    ),
  );
}
