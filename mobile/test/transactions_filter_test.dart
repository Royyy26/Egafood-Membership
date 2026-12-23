import 'package:dio/dio.dart';
import 'package:egafood_membership/core/api/generated/member_api.g.dart';
import 'package:egafood_membership/core/api/generated/models.g.dart';
import 'package:egafood_membership/core/session.dart';
import 'package:egafood_membership/features/points/transactions_screen.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

class _Api extends MemberApi {
  _Api() : super(Dio());
  final calls = <(MemberTransactionStatus?, String?, String?)>[];

  @override
  Future<ListTransactionsResponse> listTransactions(
      {String? cursor, int? limit, MemberTransactionStatus? status, String? databaseId, String? from, String? to, CancelToken? cancelToken}) async {
    calls.add((status, databaseId, from));
    return ListTransactionsResponse.fromJson({
      'data': [
        for (final (i, name) in ['PT Contoh Satu', 'CV Contoh Dua'].indexed)
          {
            'id': '$i',
            'do_number': 'FJ-$i',
            'trans_date': '2026-12-0${2 - i}',
            'company': {'database_id': 'db$i', 'name': name},
            'status': 'AVAILABLE',
            'points': 9,
          },
      ],
      'meta': {'next_cursor': null},
    });
  }

  @override
  Future<PointHistoryResponse> pointHistory({String? cursor, int? limit, PointHistoryBucket? bucket, CancelToken? cancelToken}) async =>
      PointHistoryResponse.fromJson({
        'data': <Object>[],
        'meta': {'next_cursor': null},
      });
}

// Member tidak memilih perusahaan: semua transaksi tampil, filter hanya status dan periode.
void main() {
  setUpAll(() => (FontLoader('Inter')..addFont(rootBundle.load('assets/fonts/Inter-Variable.ttf'))).load());

  testWidgets('Transaksi tanpa filter perusahaan; status dan periode tetap menyaring', (t) async {
    t.view.physicalSize = const Size(360, 740);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final api = _Api();
    await t.pumpWidget(ProviderScope(
      overrides: [memberApiProvider.overrideWithValue(api)],
      child: const MaterialApp(home: TransactionsScreen()),
    ));
    await t.pumpAndSettle();
    //GOLDEN
    expect(find.textContaining('perusahaan'), findsNothing);
    expect(find.text('PT Contoh Satu'), findsOneWidget);
    expect(find.text('CV Contoh Dua'), findsOneWidget);

    await t.tap(find.text('Siap'));
    await t.pumpAndSettle();
    expect(api.calls.last.$1, MemberTransactionStatus.available);

    await t.tap(find.text('Periode'));
    await t.pumpAndSettle();
    await t.tap(find.text('Tahun ini'));
    await t.pumpAndSettle();
    expect(api.calls.last.$3, isNotNull);
    expect(api.calls.every((c) => c.$2 == null), isTrue);
    expect(t.takeException(), isNull);
  });
}
