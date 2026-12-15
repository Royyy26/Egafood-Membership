// Galat API dalam bentuk yang dipakai layar. Isi berasal dari ErrorEnvelope kontrak (dokumen 19 §4).
import 'package:dio/dio.dart';

import 'generated/models.g.dart';

class ApiException implements Exception {
  ApiException({
    required this.status,
    required this.code,
    required this.message,
    this.details = const {},
    this.retryAfter,
    this.requestId,
  });

  /// Tidak ada respons (offline, batas waktu, server tidak bisa dihubungi).
  ApiException.network()
      : status = 0,
        code = ErrorCode.unknown,
        message = 'jaringan',
        details = const {},
        retryAfter = null,
        requestId = null;

  final int status;
  final ErrorCode code;
  final String message;
  final Map<String, dynamic> details;
  final Duration? retryAfter;
  final String? requestId;

  bool get isNetwork => status == 0;

  /// Kode galat per kolom dari VALIDATION_FAILED (details.fields).
  String? field(String name) {
    final f = details['fields'];
    return f is Map ? f[name] as String? : null;
  }

  static ApiException from(Object e) {
    if (e is ApiException) return e;
    if (e is DioException) {
      final r = e.response;
      if (r == null) return ApiException.network();
      final ra = int.tryParse(r.headers.value('retry-after') ?? '');
      final data = r.data;
      if (data is Map<String, dynamic> && data['error'] is Map) {
        final env = ErrorEnvelope.fromJson(data);
        return ApiException(
          status: r.statusCode ?? 0,
          code: env.error.code,
          message: env.error.message,
          details: env.error.details ?? const {},
          retryAfter: ra == null ? null : Duration(seconds: ra),
          requestId: env.requestId,
        );
      }
      return ApiException(status: r.statusCode ?? 0, code: ErrorCode.unknown, message: 'respons tidak dikenal');
    }
    return ApiException(status: -1, code: ErrorCode.unknown, message: e.toString());
  }

  /// Pesan umum untuk galat yang tidak ditangani khusus oleh layar.
  String get userMessage {
    if (isNetwork) return 'Tidak ada koneksi internet. Periksa jaringan, lalu coba lagi.';
    switch (code) {
      case ErrorCode.rateLimited:
        return 'Terlalu banyak percobaan. Coba lagi beberapa saat lagi.';
      case ErrorCode.authRequired:
      case ErrorCode.authInvalid:
        return 'Sesi Anda berakhir. Silakan masuk lagi.';
      case ErrorCode.otpSendFailed:
        return 'Kode verifikasi belum terkirim. Coba lagi beberapa saat lagi.';
      case ErrorCode.accountBlocked:
        return 'Akun ini tidak dapat digunakan. Hubungi tim Egafood.';
      default:
        return 'Terjadi kendala di server. Coba lagi beberapa saat lagi.';
    }
  }

  @override
  String toString() => 'ApiException($status ${code.json} $message)';
}
