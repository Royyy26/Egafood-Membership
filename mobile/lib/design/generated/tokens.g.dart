// DIBUAT OTOMATIS oleh tool/gen_design.dart dari design/egafood-ui.css + egafood-v2.css. Jangan diubah langsung.
// ignore_for_file: constant_identifier_names
import 'dart:ui' show Color;

/// Token warna (primitif lalu semantik). Nama sama dengan CSS: --text-2 menjadi text2.
abstract final class EgColors {
  static const br950 = Color(0xFF2A0F05);
  static const br900 = Color(0xFF3A160A);
  static const br800 = Color(0xFF4A1D0D);
  static const br700 = Color(0xFF5A2410);
  static const br600 = Color(0xFF6E3118);
  static const or500 = Color(0xFFE77C16);
  static const or600 = Color(0xFFC9650C);
  static const or700 = Color(0xFFB54A0A);
  static const or100 = Color(0xFFFDE6CC);
  static const corn300 = Color(0xFFFFD27A);
  static const corn400 = Color(0xFFFEB453);
  static const corn100 = Color(0xFFFFF1D2);
  static const cr0 = Color(0xFFFFFFFF);
  static const cr50 = Color(0xFFFFFBF5);
  static const cr100 = Color(0xFFFBF4E9);
  static const cr200 = Color(0xFFF4E6D2);
  static const cr300 = Color(0xFFEAD6BA);
  static const cr400 = Color(0xFFD9BF9D);
  static const ink = Color(0xFF24170F);
  static const ink2 = Color(0xFF6B5A4E);
  static const ink3 = Color(0xFF9C8B7E);
  static const gOk = Color(0xFF1A733B);
  static const gOkBg = Color(0xFFE3F1E7);
  static const gWait = Color(0xFF8A5300);
  static const gWaitBg = Color(0xFFFFF0D4);
  static const gErr = Color(0xFFB3261E);
  static const gErrBg = Color(0xFFFCE8E6);
  static const bg = Color(0xFFF6F4F1); // --n-50
  static const surface = Color(0xFFFFFFFF); // --n-0
  static const surfaceSoft = Color(0xFFFCFBF9); // --n-25
  static const surfaceTint = Color(0xFFEEEBE6); // --n-100
  static const line = Color(0xFFE2DDD5); // --n-200
  static const lineStrong = Color(0xFFCEC6BB); // --n-300
  static const text = Color(0xFF1E1915); // --n-900
  static const text2 = Color(0xFF665D54); // --n-600
  static const iconMuted = Color(0xFF73695E); // --n-500
  static const title = Color(0xFF1E1915); // --n-900
  static const primary = Color(0xFF5A2410); // --br-700
  static const onPrimary = Color(0xFFFFFFFF);
  static const primaryInk = Color(0xFF4A1D0D); // --br-800
  static const accent = Color(0xFFE77C16); // --or-500
  static const onAccent = Color(0xFF2A0F05); // --br-950
  static const link = Color(0xFF5A2410); // --br-700
  static const point = Color(0xFFB54A0A); // --or-700
  static const onCard2 = Color(0xFFE8C4A0);
  static const ok = Color(0xFF1A733B); // --g-ok
  static const okBg = Color(0xFFE6F2EA);
  static const wait = Color(0xFF8A5300); // --g-wait
  static const waitBg = Color(0xFFFFF1D9);
  static const err = Color(0xFFB3261E); // --g-err
  static const errBg = Color(0xFFFBE9E7);
  static const scrim = Color(0x8F24170F);
  static const focus = Color(0xFFE77C16); // --or-500
  static const inverse = Color(0xFF2B2019);
  static const onInverse = Color(0xFFFBF4E9);
  static const n0 = Color(0xFFFFFFFF);
  static const n25 = Color(0xFFFCFBF9);
  static const n50 = Color(0xFFF6F4F1);
  static const n100 = Color(0xFFEEEBE6);
  static const n200 = Color(0xFFE2DDD5);
  static const n300 = Color(0xFFCEC6BB);
  static const n400 = Color(0xFFA89E92);
  static const n500 = Color(0xFF73695E);
  static const n600 = Color(0xFF665D54);
  static const n700 = Color(0xFF4A423B);
  static const n800 = Color(0xFF2F2924);
  static const n900 = Color(0xFF1E1915);
  static const br50 = Color(0xFFFAF4F0);
  static const or50 = Color(0xFFFFF6EC);
  static const info = Color(0xFF245C8A);
  static const infoBg = Color(0xFFE8F0F7);
  static const chart1 = Color(0xFFA4511E);
  static const chart2 = Color(0xFF3F7FB8);
  static const chart3 = Color(0xFFB58A12);
  static const primarySoft = Color(0xFFFAF4F0); // --br-50
}

/// Spasi ritme 4/8 dp (--s1 sampai --s8).
abstract final class EgSpace {
  static const double s1 = 4;
  static const double s2 = 8;
  static const double s3 = 12;
  static const double s4 = 16;
  static const double s5 = 20;
  static const double s6 = 24;
  static const double s8 = 32;
}

/// Radius sudut (--r-sm sampai --r-full).
abstract final class EgRadius {
  static const double sm = 8;
  static const double md = 12;
  static const double lg = 16;
  static const double xl = 20;
  static const double sheet = 28;
  static const double full = 999;
}
