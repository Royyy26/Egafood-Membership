import 'package:egafood_membership/core/api/generated/models.g.dart';
import 'package:egafood_membership/core/format.dart';
import 'package:egafood_membership/features/points/points_common.dart';
import 'package:flutter_test/flutter_test.dart';

MemberLedgerEntry _e(MemberLedgerEntryEntryType t, MemberLedgerEntryBucket b, int pts) =>
    MemberLedgerEntry(id: 'x', entryType: t, bucket: b, points: pts, balanceAfter: 0, createdAt: DateTime(2026, 11, 1));

void main() {
  test('rupiah, jumlah, dan persen dari string desimal API', () {
    expect(fmtRp('4538888.50'), 'Rp4.538.888,50');
    expect(fmtRp('100000.00'), 'Rp100.000');
    expect(fmtRp('15000.00', negative: true), '−Rp15.000');
    expect(fmtQty('500.0000'), '500');
    expect(fmtQty('1.5000'), '1,5');
    expect(fmtPercent('10.0000'), '10');
  });

  test('entri pasangan aktivasi tidak tampil di Riwayat poin "Semua"', () {
    expect(ledgerMirror(_e(MemberLedgerEntryEntryType.activation, MemberLedgerEntryBucket.pending, -100)), isTrue);
    expect(ledgerMirror(_e(MemberLedgerEntryEntryType.activation, MemberLedgerEntryBucket.available, 100)), isFalse);
    expect(ledgerMirror(_e(MemberLedgerEntryEntryType.debtOffset, MemberLedgerEntryBucket.debt, 50)), isTrue);
    expect(ledgerMirror(_e(MemberLedgerEntryEntryType.earning, MemberLedgerEntryBucket.pending, 100)), isFalse);
  });
}
