// Tema aplikasi Ega Vaganza dari token design system (design/egafood-ui.css lewat tool/gen_design.dart).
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

/// 3D Tactile Depth System (upgrade dari R-7): pencahayaan atas, bayangan berlapis hangat cokelat,
/// ambient occlusion + cast directional shadow + extruded keycap lip.
abstract final class EgShadow {
  /// D1 — kartu keramik diam dengan contact shadow + ambient drop.
  static const e1 = [
    BoxShadow(color: Color(0x164A1D0D), offset: Offset(0, 1), blurRadius: 2),
    BoxShadow(color: Color(0x1F4A1D0D), offset: Offset(0, 5), blurRadius: 12, spreadRadius: -4),
    BoxShadow(color: Color(0x0D2A0F05), offset: Offset(0, 12), blurRadius: 22, spreadRadius: -10),
  ];

  /// D2 — kartu/ubin timbul 3D (quick action, kartu unggulan, tombol sekunder).
  static const e2 = [
    BoxShadow(color: Color(0x1F4A1D0D), offset: Offset(0, 2), blurRadius: 3),
    BoxShadow(color: Color(0x2E4A1D0D), offset: Offset(0, 8), blurRadius: 18, spreadRadius: -6),
    BoxShadow(color: Color(0x1A2A0F05), offset: Offset(0, 16), blurRadius: 28, spreadRadius: -12),
  ];

  /// D3 — kartu hero member & dock navigasi melayang tinggi.
  static const e3 = [
    BoxShadow(color: Color(0x382A0F05), offset: Offset(0, 4), blurRadius: 8, spreadRadius: -3),
    BoxShadow(color: Color(0x522A0F05), offset: Offset(0, 14), blurRadius: 28, spreadRadius: -10),
    BoxShadow(color: Color(0x661C0902), offset: Offset(0, 28), blurRadius: 48, spreadRadius: -18),
  ];

  /// D4 — lembar bawah (bottom sheet) mengambang di atas latar.
  static const e4 = [
    BoxShadow(color: Color(0x142A0F05), offset: Offset(0, -2), blurRadius: 12),
    BoxShadow(color: Color(0x4D2A0F05), offset: Offset(0, -18), blurRadius: 42, spreadRadius: -10),
  ];

  /// Tombol utama 3D keycap: bibir ekstrusi bawah + bayangan jatuh tajam.
  static const lip = [
    BoxShadow(color: Color(0xFF280E05), offset: Offset(0, 3), blurRadius: 0),
    BoxShadow(color: Color(0x662A0F05), offset: Offset(0, 8), blurRadius: 16, spreadRadius: -4),
    BoxShadow(color: Color(0x402A0F05), offset: Offset(0, 14), blurRadius: 24, spreadRadius: -8),
  ];
  static const lipPressed = [
    BoxShadow(color: Color(0xFF280E05), offset: Offset(0, 1), blurRadius: 0),
    BoxShadow(color: Color(0x522A0F05), offset: Offset(0, 3), blurRadius: 8, spreadRadius: -3),
  ];

  /// Tombol sekunder 3D keycap keramik.
  static const keycap = [
    BoxShadow(color: Color(0x2E4A1D0D), offset: Offset(0, 2.5), blurRadius: 0),
    BoxShadow(color: Color(0x214A1D0D), offset: Offset(0, 6), blurRadius: 14, spreadRadius: -4),
  ];
  static const keycapPressed = [
    BoxShadow(color: Color(0x244A1D0D), offset: Offset(0, 1), blurRadius: 0),
    BoxShadow(color: Color(0x144A1D0D), offset: Offset(0, 2), blurRadius: 5, spreadRadius: -2),
  ];

  /// Tombol danger 3D keycap.
  static const dangerLip = [
    BoxShadow(color: Color(0x4D8F1B14), offset: Offset(0, 2.5), blurRadius: 0),
    BoxShadow(color: Color(0x33B3261E), offset: Offset(0, 6), blurRadius: 14, spreadRadius: -4),
  ];

  /// Isian progres oranye & tombol aksen emas 3D.
  static const glow = [
    BoxShadow(color: Color(0xFF9C4206), offset: Offset(0, 2), blurRadius: 0),
    BoxShadow(color: Color(0x80C9650C), offset: Offset(0, 5), blurRadius: 12, spreadRadius: -2),
  ];

  /// Micro-pill 3D (badge, chip status, avatar orb).
  static const pill3d = [
    BoxShadow(color: Color(0x1A4A1D0D), offset: Offset(0, 1.5), blurRadius: 3, spreadRadius: -0.5),
    BoxShadow(color: Color(0x144A1D0D), offset: Offset(0, 4), blurRadius: 8, spreadRadius: -3),
  ];

  /// Pill aktif pada dock navigasi bawah.
  static const pillActive = [
    BoxShadow(color: Color(0x4DB54A0A), offset: Offset(0, 2), blurRadius: 0),
    BoxShadow(color: Color(0x59C9650C), offset: Offset(0, 6), blurRadius: 14, spreadRadius: -4),
  ];

  /// Badge notifikasi glossy 3D.
  static const badge3d = [
    BoxShadow(color: Color(0x668F1B14), offset: Offset(0, 2), blurRadius: 5, spreadRadius: -1),
  ];
}

/// Permukaan 3D Tactile Ceramic & Metallic Gold.
/// Meniru specular top rim, bevel bawah, cekungan (recessed well), dan kubah 3D di Flutter.
abstract final class EgDepth {
  /// Garis tepi halus 3D.
  static const ring = Color(0x1C4A1D0D);
  static const specularTop = Color(0xE6FFFFFF);
  static const goldRim = Color(0x88FFD27A);

  /// Permukaan kartu keramik diam (putih berkilau atas -> krem hangat sangat halus).
  static const cardSurface = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFFFFFFF), Color(0xFFFEFCFA), Color(0xFFF9F4EE)],
    stops: [0, .45, 1],
  );

  /// .raised — kartu keramik timbul 3D dengan kontras cahaya lebih kaya.
  static const raised = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFFFFFFF), Color(0xFFFDFBF8), Color(0xFFF6EFE6)],
    stops: [0, .5, 1],
  );

  /// .qa .tile / .btn.sec — keycap keramik 3D.
  static const tile = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFFFFFFF), Color(0xFFFCF8F2), Color(0xFFF3EAE0)],
    stops: [0, .55, 1],
  );
  static const tilePressed = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFF5EFE7), Color(0xFFFBF7F2)],
  );

  /// .well — cekungan 3D dalam (lintasan progres, ringkasan, segmen).
  static const well = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFDCD3C7), Color(0xFFEBE4DB), Color(0xFFF5F0E9)],
    stops: [0, .28, 1],
  );
  static const wellSoft = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFE5DDD3), Color(0xFFF3EEE7), Color(0xFFFAF7F2)],
    stops: [0, .3, 1],
  );

  /// Input cekung 3D (carved ceramic input well).
  static const inputWell = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFEFE9E1), Color(0xFFFFFFFF), Color(0xFFFFFFFF)],
    stops: [0, .22, 1],
  );

  /// .btn.pri — cokelat 3D dengan kilau specular atas & kedalaman bawah.
  static const primary = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFF8B4527), EgColors.br600, EgColors.br700, EgColors.br800],
    stops: [0, .08, .52, 1],
  );
  static const primaryPressed = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [EgColors.br700, EgColors.br800, EgColors.br900],
    stops: [0, .5, 1],
  );

  /// Tombol tonal 3D.
  static const tonal = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFF9F1E7), Color(0xFFEEE2D3)],
  );

  /// Tombol danger 3D.
  static const danger = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFFDF0EE), Color(0xFFF7D7D2)],
  );

  /// Isian progres 3D cair berkilau oranye-emas.
  static const fill = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFFFDBA8), Color(0xFFF79F3D), EgColors.or500, Color(0xFFC25C07)],
    stops: [0, .18, .58, 1],
  );

  /// .mc-band — pita emas metalik 3D pada kartu member.
  static const band = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFFFD496), Color(0xFFF59A33), EgColors.or500, Color(0xFFC96009)],
    stops: [0, .08, .48, 1],
  );

  /// Koin emas metalik 3D (radial specular highlight).
  static const goldCoin = RadialGradient(
    center: Alignment(-.38, -.45),
    radius: 1.05,
    colors: [Color(0xFFFFF4CC), Color(0xFFFFC95C), Color(0xFFE77C16), Color(0xFFA64506)],
    stops: [0, .28, .68, 1],
  );

  /// Kubah ikon aktif 3D (radial lighting).
  static const leadActive = RadialGradient(
    center: Alignment(-.35, -.45),
    radius: 1.15,
    colors: [Color(0xFF8C4627), EgColors.br700, EgColors.br900],
    stops: [0, .52, 1],
  );

  /// Dock navigasi bawah 3D keramik.
  static const dockSurface = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFFFFFFF), Color(0xFFFCF8F3), Color(0xFFF4EDE4)],
    stops: [0, .55, 1],
  );

  /// Pil tab aktif 3D timbul (.nav .pill).
  static const pill = LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [Color(0xFFFFF7EC), Color(0xFFFDE6C8), Color(0xFFF8D4A6)],
    stops: [0, .55, 1],
  );
  static const pillRing = Color(0xFFF2BE80);

  /// Gerak tekan (--press) dan angkat (--lift).
  static const pressDur = Duration(milliseconds: 110);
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
      elevation: 10,
      backgroundColor: EgColors.inverse,
      contentTextStyle: inter(500, 14, 20, color: EgColors.onInverse),
      actionTextColor: EgExtra.inverseAction,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(EgRadius.md),
        side: const BorderSide(color: Color(0x33FFD27A)),
      ),
    ),
    pageTransitionsTheme: PageTransitionsTheme(builders: {
      for (final p in TargetPlatform.values) p: const EgFadePageTransitionsBuilder(),
      // iOS tetap memakai transisi bawaan agar geser-kembali dari tepi layar tetap jalan.
      TargetPlatform.iOS: const PageTransitionsTheme().builders[TargetPlatform.iOS]!,
    }),
    dialogTheme: DialogThemeData(
      backgroundColor: EgColors.surface,
      elevation: 16,
      shadowColor: const Color(0x662A0F05),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(EgRadius.sheet),
        side: const BorderSide(color: Color(0xCCFFFFFF), width: 1.2),
      ),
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
