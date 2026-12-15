import 'package:dio/dio.dart';
import 'package:egafood_membership/core/api/generated/member_api.g.dart';
import 'package:egafood_membership/core/session.dart';
import 'package:egafood_membership/design/theme.dart';
import 'package:egafood_membership/features/auth/auth_flow.dart';
import 'package:egafood_membership/features/auth/phone_screen.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

// Dokumen 52 OT-4: WhatsApp gagal (503 OTP_SEND_FAILED) → tawarkan "Kirim lewat SMS"; layar kode tahu kanalnya SMS.
class _FakeOtp extends Interceptor {
  final channels = <String>[];

  @override
  void onRequest(RequestOptions o, RequestInterceptorHandler h) {
    final ch = (o.data as Map)['channel'] as String;
    channels.add(ch);
    if (ch == 'PRIMARY') {
      h.reject(DioException(
        requestOptions: o,
        type: DioExceptionType.badResponse,
        response: Response(requestOptions: o, statusCode: 503, data: {
          'error': {'code': 'OTP_SEND_FAILED', 'message': 'gagal'},
          'request_id': 'uji',
        }),
      ));
      return;
    }
    final now = DateTime.now().toUtc();
    h.resolve(Response(requestOptions: o, statusCode: 202, data: {
      'data': {
        'otp_request_id': '00000000-0000-4000-8000-000000000001',
        'expires_at': now.add(const Duration(minutes: 5)).toIso8601String(),
        'resend_available_at': now.add(const Duration(minutes: 1)).toIso8601String(),
      },
    }));
  }
}

void main() {
  testWidgets('WhatsApp gagal, lalu kirim lewat SMS', (t) async {
    final fake = _FakeOtp();
    final dio = Dio(BaseOptions(baseUrl: 'http://uji.invalid'))..interceptors.add(fake);
    final container = ProviderContainer(overrides: [publicApiProvider.overrideWithValue(MemberApi(dio))]);
    addTearDown(container.dispose);
    final router = GoRouter(routes: [
      GoRoute(path: '/', builder: (_, _) => const PhoneScreen()),
      GoRoute(path: '/masuk', builder: (_, _) => const Scaffold(body: Text('masuk'))),
      GoRoute(path: '/masuk/kode', builder: (_, _) => const Scaffold(body: Text('layar kode'))),
    ]);
    await t.pumpWidget(UncontrolledProviderScope(
      container: container,
      child: MediaQuery(
        data: const MediaQueryData(size: Size(400, 900)),
        child: MaterialApp.router(theme: egTheme(), routerConfig: router),
      ),
    ));
    await t.pumpAndSettle();
    await t.enterText(find.byType(TextField).first, '812 3456 7890');
    await t.tap(find.text('Kirim kode verifikasi'));
    await t.pumpAndSettle();
    expect(find.text('Kode belum terkirim lewat WhatsApp.'), findsOneWidget);

    await t.tap(find.text('Kirim lewat SMS'));
    await t.pumpAndSettle();
    expect(fake.channels, ['PRIMARY', 'SMS']);
    expect(find.text('layar kode'), findsOneWidget);
    expect(container.read(authFlowProvider).viaSms, isTrue);
  });
}
