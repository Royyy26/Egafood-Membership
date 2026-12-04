import 'package:egafood_membership/core/api/generated/models.g.dart';
import 'package:egafood_membership/features/home/promotions.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

// V4-6 Info & Promosi di Beranda dan kartu kontak layanan member (dokumen 48 §10).
MemberPromotion _p(String id, MemberPromotionKind kind, String title) =>
    MemberPromotion(id: id, kind: kind, title: title, body: 'Isi $title', imageUrl: null, startAt: null, endAt: null);

Widget _app(List<MemberPromotion> items, {bool reduce = false, MemberSupport? support}) {
  final router = GoRouter(routes: [
    GoRoute(
      path: '/',
      builder: (_, _) => Scaffold(
        body: ListView(children: const [HomePromotions(), SupportContactCard()]),
      ),
    ),
    GoRoute(path: '/info', builder: (_, _) => const Scaffold(body: Text('daftar info'))),
    GoRoute(path: '/info/:id', builder: (_, st) => Scaffold(body: Text('detail ${st.pathParameters['id']}'))),
  ]);
  return ProviderScope(
    overrides: [
      promotionsProvider.overrideWith((_) async => items),
      supportProvider.overrideWith((_) async => support ?? const MemberSupport(csPhone: null, csHours: null)),
    ],
    child: MediaQuery(
      data: MediaQueryData(disableAnimations: reduce, size: const Size(400, 900)),
      child: MaterialApp.router(routerConfig: router),
    ),
  );
}

void main() {
  testWidgets('bagian disembunyikan bila tidak ada item', (t) async {
    await t.pumpWidget(_app(const []));
    await t.pump();
    expect(find.text('Info & Promosi'), findsNothing);
  });

  testWidgets('banner dan kartu info tampil, ketuk membuka detail', (t) async {
    await t.pumpWidget(_app([
      _p('b1', MemberPromotionKind.banner, 'Banner satu'),
      _p('b2', MemberPromotionKind.banner, 'Banner dua'),
      _p('i1', MemberPromotionKind.info, 'Info resep'),
    ], reduce: true));
    await t.pump();
    expect(find.text('Info & Promosi'), findsOneWidget);
    expect(find.bySemanticsLabel('Banner 1 dari 2, Banner satu'), findsOneWidget);
    expect(find.text('Info resep'), findsOneWidget);
    await t.tap(find.text('Info resep'));
    await t.pumpAndSettle();
    expect(find.text('detail i1'), findsOneWidget);
  });

  testWidgets('karusel tidak bergeser otomatis saat kurangi gerakan', (t) async {
    await t.pumpWidget(_app([
      _p('b1', MemberPromotionKind.banner, 'Banner satu'),
      _p('b2', MemberPromotionKind.banner, 'Banner dua'),
    ], reduce: true));
    await t.pump();
    await t.pump(const Duration(seconds: 6));
    expect(t.widget<PageView>(find.byType(PageView)).controller!.page, 0);
  });

  testWidgets('karusel bergeser otomatis bila gerakan diizinkan', (t) async {
    await t.pumpWidget(_app([
      _p('b1', MemberPromotionKind.banner, 'Banner satu'),
      _p('b2', MemberPromotionKind.banner, 'Banner dua'),
    ]));
    await t.pump();
    await t.pump(const Duration(seconds: 5));
    await t.pump(const Duration(seconds: 1));
    // Banner pertama rata kiri dan banner terakhir rata kanan (tanpa padEnds), jadi geser berakhir di ujung gulir.
    final c = t.widget<PageView>(find.byType(PageView)).controller!;
    expect(c.page!.round(), 1);
    expect(c.position.pixels, c.position.maxScrollExtent);
  });

  testWidgets('kontak layanan member dari Konfigurasi tampil terformat', (t) async {
    await t.pumpWidget(_app(const [],
        support: const MemberSupport(csPhone: '+6281211112222', csHours: 'Senin–Jumat 08.00–17.00')));
    await t.pump();
    await t.pump();
    expect(find.text('+62 812-1111-2222'), findsOneWidget);
    expect(find.text('Senin–Jumat 08.00–17.00'), findsOneWidget);
  });
}
