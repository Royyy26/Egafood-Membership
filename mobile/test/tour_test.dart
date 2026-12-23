import 'package:egafood_membership/design/widgets.dart';
import 'package:egafood_membership/features/notifications/notifications_screen.dart';
import 'package:egafood_membership/features/shell/main_shell.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

// Sorotan panduan harus pas di tombol tab dock pada berbagai jarak bawah layar, dan tidak tertutup kartunya.
const _tabs = ['Beranda', 'Transaksi', 'Reward', 'Notifikasi', 'Profil'];

Widget _app({required double bottom, double textScale = 1}) {
  final router = GoRouter(initialLocation: '/0', routes: [
    StatefulShellRoute.indexedStack(
      builder: (_, _, shell) => MainShell(shell: shell),
      branches: [
        for (var i = 0; i < _tabs.length; i++)
          StatefulShellBranch(routes: [
            GoRoute(
              path: '/$i',
              builder: (context, _) => Center(
                child: TextButton(
                  onPressed: () => showEgCoachTour(context, steps: [
                    for (var k = 1; k < _tabs.length; k++)
                      CoachStep(
                        targetRect: () => MainShell.tabRect(context, k),
                        icon: 'i-gift',
                        title: 'Langkah $k',
                        body: 'Pilih hadiah atau nyalakan filter, lalu ketuk hadiah dan tekan Tukar poin. ' * 2,
                      ),
                  ]),
                  child: Text('buka $i'),
                ),
              ),
            ),
          ]),
      ],
    ),
  ]);
  return ProviderScope(
    overrides: [unreadCountProvider.overrideWith((_) async => 0)],
    child: MaterialApp.router(
      routerConfig: router,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context).copyWith(
          padding: EdgeInsets.only(top: 32, bottom: bottom),
          viewPadding: EdgeInsets.only(top: 32, bottom: bottom),
          textScaler: TextScaler.linear(textScale),
          disableAnimations: true,
        ),
        child: child!,
      ),
    ),
  );
}

Rect _hole(WidgetTester t) {
  final paint = t.widgetList<CustomPaint>(find.byType(CustomPaint)).firstWhere((p) => '${p.painter.runtimeType}' == '_SpotlightPainter');
  return (paint.painter as dynamic).rect as Rect;
}

void main() {
  setUpAll(() => (FontLoader('Inter')..addFont(rootBundle.load('assets/fonts/Inter-Variable.ttf'))).load());
  for (final (size, bottom, scale) in const [
    (Size(384, 833), 0.0, 1.0), // tanpa bilah navigasi
    (Size(384, 833), 16.0, 1.0), // gestur (Samsung)
    (Size(412, 915), 24.0, 1.0), // gestur (Pixel)
    (Size(360, 740), 48.0, 1.0), // tiga tombol
    (Size(360, 740), 48.0, 1.3), // huruf besar
  ]) {
    testWidgets('sorotan pas di tab: ${size.width.toInt()}x${size.height.toInt()} bawah $bottom huruf $scale', (t) async {
      t.view.physicalSize = size;
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      await t.pumpWidget(_app(bottom: bottom, textScale: scale));
      await t.pumpAndSettle();
      await t.tap(find.text('buka 0'));
      await t.pumpAndSettle();
      for (var k = 1; k < _tabs.length; k++) {
        final hole = _hole(t);
        final label = t.getRect(find.text(_tabs[k]));
        expect(hole.top <= label.top && hole.bottom >= label.bottom, isTrue, reason: '${_tabs[k]}: $label di luar $hole');
        expect(hole.center.dx, closeTo(label.center.dx, 1), reason: _tabs[k]);
        expect(hole.bottom, lessThanOrEqualTo(size.height - bottom), reason: 'melewati batas bawah');
        final card = t.getRect(find.ancestor(of: find.text('Langkah $k'), matching: find.byType(AnimatedOpacity)).first);
        expect(card.bottom, lessThan(hole.top), reason: 'kartu menutupi sorotan ${_tabs[k]}');
        if (k < _tabs.length - 1) {
          await t.tap(find.text('Lanjut'));
          await t.pumpAndSettle();
        }
      }
      expect(t.takeException(), isNull);
    });
  }
}
