import 'package:egafood_membership/core/api/generated/models.g.dart';
import 'package:egafood_membership/design/theme.dart';
import 'package:egafood_membership/design/widgets.dart';
import 'package:egafood_membership/features/reward/reward_screen.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

// R-7 soft depth: tekan turun 2,5 dp, diam saat "kurangi gerakan", ketukan tetap jalan, isian progres sesuai nilai.
Widget _app(Widget child, {bool reduce = false}) => MaterialApp(
      home: MediaQuery(
        data: MediaQueryData(disableAnimations: reduce),
        child: Scaffold(body: Center(child: SizedBox(width: 300, child: child))),
      ),
    );

double _dy(WidgetTester t) => t
    .widget<Transform>(find.descendant(of: find.byType(EgPressable), matching: find.byType(Transform)).first)
    .transform
    .getTranslation()
    .y;

void main() {
  testWidgets('tombol utama turun saat ditekan dan tetap memanggil onPressed', (t) async {
    var n = 0;
    await t.pumpWidget(_app(EgButton('Tukar', onPressed: () => n++)));
    final g = await t.startGesture(t.getCenter(find.text('Tukar')));
    await t.pumpAndSettle();
    expect(_dy(t), 2.5);
    await g.up();
    await t.pumpAndSettle();
    expect(_dy(t), 0);
    expect(n, 1);
  });

  testWidgets('tekan tidak menggeser saat kurangi gerakan', (t) async {
    await t.pumpWidget(_app(EgButton('Tukar', onPressed: () {}), reduce: true));
    final g = await t.startGesture(t.getCenter(find.text('Tukar')));
    await t.pumpAndSettle();
    expect(_dy(t), 0);
    await g.up();
  });

  testWidgets('tombol nonaktif tidak turun', (t) async {
    await t.pumpWidget(_app(const EgButton('Tukar', onPressed: null)));
    final g = await t.startGesture(t.getCenter(find.text('Tukar')));
    await t.pumpAndSettle();
    expect(_dy(t), 0);
    await g.up();
  });

  testWidgets('isian progres mengikuti nilai', (t) async {
    await t.pumpWidget(_app(const EgDepthBar(value: .5), reduce: true));
    final fill = t.widgetList<Container>(find.descendant(of: find.byType(EgDepthBar), matching: find.byType(Container)))
        .firstWhere((c) => (c.decoration as BoxDecoration?)?.gradient == EgDepth.fill);
    // Lebar lintasan 300 - garis 2×0,8 - padding 2×2 = 294,4; separuhnya 147,2.
    expect(fill.constraints?.maxWidth, closeTo(147.2, .01));
  });

  testWidgets('kartu reward membuka detail saat diketuk', (t) async {
    final r = MemberReward.fromJson({
      'id': 'r1',
      'name': 'Celemek masak',
      'required_points': 25000,
      'availability': {'state': 'AVAILABLE'},
    });
    final router = GoRouter(routes: [
      GoRoute(path: '/', builder: (_, _) => Scaffold(body: SizedBox(width: 180, height: 280, child: RewardCard(r)))),
      GoRoute(path: '/reward/:id', builder: (_, s) => Text('detail ${s.pathParameters['id']}')),
    ]);
    await t.pumpWidget(MaterialApp.router(routerConfig: router));
    await t.tap(find.text('Celemek masak'));
    await t.pumpAndSettle();
    expect(find.text('detail r1'), findsOneWidget);
  });
}
