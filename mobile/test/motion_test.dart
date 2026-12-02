import 'package:egafood_membership/design/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

// R-6: gerak memuat dan sukses; semua diam bila "kurangi gerakan" aktif.
Widget _app(Widget child, {bool reduce = false}) => MaterialApp(
      home: MediaQuery(
        data: MediaQueryData(disableAnimations: reduce),
        child: Scaffold(body: Center(child: child)),
      ),
    );

final _scale = find.descendant(of: find.byType(EgPopIn), matching: find.byType(ScaleTransition));

String _fmt(int? v) => v == null ? '–' : '$v';

void main() {
  testWidgets('angka saldo naik bertahap ke nilai akhir', (t) async {
    await t.pumpWidget(_app(CountUpText(id: 'uji-a', value: 1200, format: _fmt, style: const TextStyle())));
    expect(find.text('1200'), findsNothing);
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('1200'), findsNothing);
    await t.pumpAndSettle();
    expect(find.text('1200'), findsOneWidget);
  });

  testWidgets('angka saldo langsung tampil saat kurangi gerakan', (t) async {
    await t.pumpWidget(_app(CountUpText(id: 'uji-b', value: 1200, format: _fmt, style: const TextStyle()), reduce: true));
    expect(find.text('1200'), findsOneWidget);
  });

  testWidgets('tanda berhasil muncul lalu menetap; diam saat kurangi gerakan', (t) async {
    await t.pumpWidget(_app(const EgPopIn(child: Text('ok'))));
    expect(t.widget<ScaleTransition>(_scale).scale.value, lessThan(1));
    await t.pumpAndSettle();
    expect(t.widget<ScaleTransition>(_scale).scale.value, 1);

    await t.pumpWidget(_app(const EgPopIn(key: ValueKey('b'), child: Text('ok')), reduce: true));
    expect(t.widget<ScaleTransition>(_scale).scale.value, 1);
  });

  testWidgets('kerangka muat tidak beranimasi saat kurangi gerakan', (t) async {
    await t.pumpWidget(_app(const LoadingBody(), reduce: true));
    expect(t.hasRunningAnimations, isFalse);
    await t.pumpWidget(_app(const LoadingBody(key: ValueKey('b'))));
    expect(t.hasRunningAnimations, isTrue);
  });
}
