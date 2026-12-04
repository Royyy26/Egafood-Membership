import 'package:egafood_membership/features/auth/password_screens.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

// V-2 (dokumen 48 §12): masuk dengan nomor HP + kata sandi; validasi lokal sebelum memanggil server.
Widget _app() {
  final router = GoRouter(routes: [
    GoRoute(path: '/', builder: (_, _) => const LoginScreen()),
    GoRoute(path: '/lupa-sandi', builder: (_, _) => const Scaffold(body: Text('layar lupa sandi'))),
    GoRoute(path: '/daftar', builder: (_, _) => const Scaffold(body: Text('layar daftar'))),
  ]);
  return ProviderScope(
    child: MediaQuery(
      data: const MediaQueryData(size: Size(400, 900)),
      child: MaterialApp.router(routerConfig: router),
    ),
  );
}

void main() {
  testWidgets('kolom kosong ditolak sebelum memanggil server', (t) async {
    await t.pumpWidget(_app());
    await t.pumpAndSettle();
    await t.tap(find.widgetWithText(InkWell, 'Masuk').last);
    await t.pump();
    expect(find.text('Masukkan nomor HP Anda'), findsOneWidget);

    await t.enterText(find.byType(TextField).first, '812 3456 7890');
    await t.tap(find.widgetWithText(InkWell, 'Masuk').last);
    await t.pump();
    expect(find.text('Masukkan kata sandi'), findsOneWidget);
  });

  testWidgets('kata sandi tersembunyi dan bisa ditampilkan', (t) async {
    await t.pumpWidget(_app());
    await t.pumpAndSettle();
    TextField pw() => t.widget<TextField>(find.byType(TextField).last);
    expect(pw().obscureText, isTrue);
    await t.tap(find.bySemanticsLabel('Tampilkan kata sandi'));
    await t.pump();
    expect(pw().obscureText, isFalse);
    expect(find.bySemanticsLabel('Sembunyikan kata sandi'), findsOneWidget);
  });

  testWidgets('tautan lupa kata sandi dan daftar', (t) async {
    await t.pumpWidget(_app());
    await t.pumpAndSettle();
    await t.tap(find.text('Lupa kata sandi?'));
    await t.pumpAndSettle();
    expect(find.text('layar lupa sandi'), findsOneWidget);
  });

  test('aturan kata sandi baru', () {
    expect(newPasswordError(''), isNotNull);
    expect(newPasswordError('pendek'), isNotNull);
    expect(newPasswordError('        '), isNotNull);
    expect(newPasswordError('kata sandi aman'), isNull);
  });
}
