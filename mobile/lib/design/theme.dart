// Tema aplikasi dari token design system (design/egafood-ui.css lewat tool/gen_design.dart).
// Font variabel Inter: berat dipasang lewat fontVariations agar tampil sama dengan hi-fi (v2: tanpa Montserrat).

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

const tabular = [FontFeature.tabularFigures()];

/// Skala tipe v2 (RD-2, dokumen 47): satu keluarga Inter, ukuran tetap 12/13/14/15/17/20/22/34.
abstract final class EgText {
  static final display = inter(700, 34, 40, color: EgColors.title, ls: -0.68);
  static final head = inter(650, 22, 28, color: EgColors.title, ls: -0.22);
  static final head20 = inter(650, 20, 28, color: EgColors.title, ls: -0.2);
  static final title = inter(600, 17, 24, color: EgColors.title);
  static final appTitle = inter(650, 20, 28, color: EgColors.title, ls: -0.2);
  static final body = inter(400, 15, 22, color: EgColors.text);
  static final lede = inter(400, 15, 22, color: EgColors.text2);
  static final ledeBold = inter(600, 15, 22, color: EgColors.text);
  static final cap = inter(400, 13, 18, color: EgColors.text2);
  static final over = inter(600, 13, 18, color: EgColors.text2);
  static final label = inter(600, 13, 18, color: EgColors.primaryInk);
  static final input = inter(400, 15, 22, color: EgColors.text);
  static final button = inter(600, 15, 20);
}

/// Bayangan elevasi --e1..--e3.
abstract final class EgShadow {
  // RD-3: kartu memakai garis 1px, bukan bayangan. e1 sengaja kosong; bayangan hanya e2/e3 untuk lapisan melayang.
  static const e1 = <BoxShadow>[];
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
  static const disabledFg = EgColors.n500;
  static const placeholder = EgColors.n500;
  static const onWaitBg = Color(0xFF5A3A00);
  static const onErrBg = Color(0xFF6E1712);
  static const onOkBg = Color(0xFF0F4A25);
  static const onInfoBg = Color(0xFF1D4A70);
  static const errOnInverse = Color(0xFFFFB4A8);
  static const inverseAction = EgColors.corn300;
  /// Kilau kerangka muat (sama dengan .sk di egafood-ui.css).
  static const skHighlight = Color(0xFFFBF3E8);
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
    pageTransitionsTheme: PageTransitionsTheme(builders: {
      for (final p in TargetPlatform.values) p: const EgFadePageTransitionsBuilder(),
      // iOS tetap memakai transisi bawaan agar geser-kembali dari tepi layar tetap jalan.
      TargetPlatform.iOS: const PageTransitionsTheme().builders[TargetPlatform.iOS]!,
    }),
    dialogTheme: DialogThemeData(
      backgroundColor: EgColors.surface,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(EgRadius.sheet)),
    ),
  );
}

/// Transisi halaman R-6: pudar dan naik 2% dari bawah, 300 ms. Tanpa gerak bila "kurangi gerakan" aktif.
class EgFadePageTransitionsBuilder extends PageTransitionsBuilder {
  const EgFadePageTransitionsBuilder();

  static final _rise = Tween(begin: const Offset(0, .02), end: Offset.zero);

  @override
  Widget buildTransitions<T>(
    PageRoute<T> route,
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) {
    if (MediaQuery.maybeDisableAnimationsOf(context) ?? false) return child;
    final a = CurvedAnimation(parent: animation, curve: Curves.easeOutCubic, reverseCurve: Curves.easeInCubic);
    return FadeTransition(opacity: a, child: SlideTransition(position: _rise.animate(a), child: child));
  }
}
