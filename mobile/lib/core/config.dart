// Konfigurasi build (dart-define). Tidak ada nilai bisnis di kode: alamat API dan versi dokumen persetujuan
// dibaca dari file config/*.json yang dipakai lewat --dart-define-from-file (dokumen 36, I4b-8).
import 'package:flutter/foundation.dart' show kIsWeb;

abstract final class AppConfig {
  /// Alamat backend tanpa /api/v1. Kosong hanya boleh di web: memakai origin halaman (server dev memproksi /api).
  static const apiBaseUrl = String.fromEnvironment('API_BASE_URL');

  /// Versi Syarat & Ketentuan dan Kebijakan Privasi yang disetujui saat mendaftar (CL-6: teks resmi menyusul).
  static const tncVersion = String.fromEnvironment('TNC_VERSION');
  static const privacyVersion = String.fromEnvironment('PRIVACY_VERSION');

  static const appVersion = String.fromEnvironment('APP_VERSION', defaultValue: '1.0.0');

  /// Kontak layanan member di layar Bantuan (M-26): teks bebas, mis. nomor WhatsApp atau email, dan jam layanan.
  /// Kosong = belum diatur; layar menampilkan bahwa kontak menyusul. Nilainya keputusan bisnis (dokumen 46 L-9).
  static const supportContact = String.fromEnvironment('SUPPORT_CONTACT');
  static const supportHours = String.fromEnvironment('SUPPORT_HOURS');

  /// Khusus pengembangan web: origin URL unggah yang diganti dengan origin API (backend lokal tidak memakai CORS).
  static const devRewriteOrigin = String.fromEnvironment('DEV_REWRITE_ORIGIN');

  static String get apiOrigin {
    if (apiBaseUrl.isNotEmpty) return apiBaseUrl.replaceAll(RegExp(r'/+$'), '');
    if (kIsWeb) return Uri.base.origin;
    throw StateError('API_BASE_URL belum diisi (lihat config/README.md)');
  }

  static bool get consentReady => tncVersion.isNotEmpty && privacyVersion.isNotEmpty;

  /// URL unggah dari tiket. Di web dev, origin backend diganti origin halaman agar lewat proksi yang sama.
  static String uploadUrl(String url) {
    if (devRewriteOrigin.isEmpty || !url.startsWith(devRewriteOrigin)) return url;
    return apiOrigin + url.substring(devRewriteOrigin.length);
  }

  /// URL gambar dari API (mis. image_url reward). Aturan yang sama dengan [uploadUrl]; di produksi tidak berubah.
  static String mediaUrl(String url) => uploadUrl(url);
}
