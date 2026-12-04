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

/// Soft depth R-7 (SD-1–SD-7 dokumen 47, design/hifi-v3-soft-depth.html): bayangan cokelat hangat, cahaya dari atas.
/// e1 = D1 diam (kartu), e2 = D2 timbul (tombol/ubin), e3 = D3 melayang (kartu member, navigasi), e4 = D4 lembar bawah.
abstract final class EgShadow {
  static const e1 = [
    BoxShadow(color: Color(0x0D4A1D0D), offset: Offset(0, 1), blurRadius: 1),
    BoxShadow(color: Color(0x1A4A1D0D), offset: Offset(0, 2), blurRadius: 6, spreadRadius: -2),
  ];
  static const e2 = [
    BoxShadow(color: Color(0x0F4A1D0D), offset: Offset(0, 1), blurRadius: 2),
    BoxShadow(color: Color(0x3D4A1D0D), offset: Offset(0, 10), blurRadius: 22, spreadRadius: -10),
  ];
  static const e3 = [
    BoxShadow(color: Color(0x4D2A0F05), offset: Offset(0, 6), blurRadius: 12, spreadRadius: -6),
    BoxShadow(color: Color(0x802A0F05), offset: Offset(0, 26), blurRadius: 44, spreadRadius: -20),
  ];
  static const e4 = [
    BoxShadow(color: Color(0x0F2A0F05), offset: Offset(0, -2), blurRadius: 10),
    BoxShadow(color: Color(0x472A0F05), offset: Offset(0, -18), blurRadius: 40, spreadRadius: -12),
  ];
  /// Tombol utama: bayangan jatuh di bawah "bibir".
  static const lip = [BoxShadow(color: Color(0x992A0F05), offset: Offset(0, 8), blurRadius: 18, spreadRadius: -8)];
  static const lipPressed = [BoxShadow(color: Color(0x802A0F05), offset: Offset(0, 3), blurRadius: 8, spreadRadius: -4)];
  /// Isian progres oranye.
  static const glow = [BoxShadow(color: Color(0x73B54A0A), offset: Offset(0, 2), blurRadius: 6, spreadRadius: -1)];
}

/// Permukaan soft depth. Flutter tidak punya bayangan inset, jadi kilau atas, bibir, dan cekungan (well) ditiru
/// dengan gradien vertikal.
abstract final class EgDepth {
  /// Garis tipis di sekeliling kartu (0 0 0 1px rgba(74,29,13,.05)).
  static const ring = Color(0x144A1D0D);
  /// .raised — putih ke krem sangat tipis.
  static const raised = LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter,
      colors: [Color(0xFFFFFFFF), Color(0xFFFCFAF7)]);
  /// .qa .tile / .btn.sec
  static const tile = LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter,
      colors: [Color(0xFFFFFFFF), Color(0xFFF9F5F0)]);
  /// .well — cekungan: bagian atas lebih gelap seperti bayangan dalam.
  static const well = LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter,
      colors: [Color(0xFFE6E0D8), EgColors.n100, EgColors.n100], stops: [0, .4, 1]);
  static const wellSoft = LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter,
      colors: [Color(0xFFEDE8E1), EgColors.n50, EgColors.n50], stops: [0, .35, 1]);
  /// .btn.pri — cokelat dengan kilau atas dan bibir 2 dp di bawah.
  static const primary = LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter,
      colors: [Color(0xFF7A3A1F), EgColors.br600, EgColors.br700, EgColors.br800, EgColors.br900, EgColors.br900],
      stops: [0, .04, .55, .95, .95, 1]);
  static const primaryPressed = LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter,
      colors: [EgColors.br600, EgColors.br700, EgColors.br800, EgColors.br900, EgColors.br900],
      stops: [0, .55, .97, .97, 1]);
  /// Isian progres (.fill).
  static const fill = LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter,
      colors: [Color(0xFFFBC48A), Color(0xFFF59A3C), EgColors.or500, EgColors.or600], stops: [0, .12, .55, 1]);
  /// .mc-band
  static const band = LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter,
      colors: [Color(0xFFF6B576), Color(0xFFF08A26), EgColors.or500, Color(0xFFD96E0F)], stops: [0, .04, .4, 1]);
  /// Pil tab aktif (.nav .pill).
  static const pill = LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter,
      colors: [Color(0xFFFFF2E2), EgColors.or100]);
  static const pillRing = Color(0xFFF7D5B0);
  /// Gerak tekan (--press) dan angkat (--lift).
  static const pressDur = Duration(milliseconds: 120);
  static const liftDur = Duration(milliseconds: 220);
  static const curve = Cubic(.2, .8, .2, 1);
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
