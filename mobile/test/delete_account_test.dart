import 'package:flutter_test/flutter_test.dart';
import 'package:egafood_membership/features/profile/delete_account_screen.dart';

// Dokumen 49 P-4: nomor yang diketik dicocokkan dengan nomor tersamar dari server sebelum kode dikirim.
void main() {
  test('nomor cocok dengan nomor tersamar', () {
    expect(matchesMasked('+6281211000001', '+62812••••0001'), isTrue);
    expect(matchesMasked('+6281211000002', '+62812••••0001'), isFalse);
    expect(matchesMasked('+6281311000001', '+62812••••0001'), isFalse);
    expect(matchesMasked('+620001', '+62812••••0001'), isFalse);
    expect(matchesMasked('+6281211000001', '+6281211000001'), isTrue);
  });
}
