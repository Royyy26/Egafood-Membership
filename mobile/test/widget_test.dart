import 'package:egafood_membership/core/format.dart';
import 'package:egafood_membership/features/link/evidence_upload.dart';
import 'package:flutter_test/flutter_test.dart';
import 'dart:typed_data';

void main() {
  test('nomor HP dinormalkan ke digit setelah +62', () {
    expect(nationalDigits('0812-3456-7890'), '81234567890');
    expect(nationalDigits('+62 812 3456 7890'), '81234567890');
    expect(fmtPhone('+6281234564567'), '+62 812-3456-4567');
  });

  test('jenis foto dibaca dari tanda tangan berkas', () {
    expect(sniffImage(Uint8List.fromList([0xFF, 0xD8, 0xFF, 0xE0]))?.json, 'image/jpeg');
    expect(sniffImage(Uint8List.fromList([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A]))?.json, 'image/png');
    expect(sniffImage(Uint8List.fromList('RIFF0000WEBPVP8 '.codeUnits))?.json, 'image/webp');
    expect(sniffImage(Uint8List.fromList('GIF89a'.codeUnits)), isNull);
  });

  test('hitung mundur', () {
    expect(fmtCountdown(const Duration(seconds: 42)), '0:42');
    expect(fmtCountdown(const Duration(minutes: 14, seconds: 59)), '14:59');
  });
}
