// DIBUAT OTOMATIS oleh tool/gen_api.dart dari backend/api/openapi.yaml (Klien). Jangan diubah langsung.
// ignore_for_file: unnecessary_cast, use_null_aware_elements
import 'package:dio/dio.dart';

import 'models.g.dart';

/// Operasi member dari openapi.yaml. Permintaan bertanda `extra['auth'] = true` butuh access token member;
/// pemasangan token dan pembaruan sesi dilakukan interceptor di lib/core/api/api_client.dart.
class MemberApi {
  MemberApi(this._dio);
  final Dio _dio;

  /// Kirim kode OTP (M-03, M-04)
  ///
  /// POST /auth/send-otp
  Future<SendOtpResponse> sendOtp(SendOtpRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/auth/send-otp',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': false}),
      cancelToken: cancelToken,
    );
    return SendOtpResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Verifikasi kode OTP (M-04)
  ///
  /// POST /auth/verify-otp
  Future<VerifyOtpResponse> verifyOtp(VerifyOtpRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/auth/verify-otp',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': false}),
      cancelToken: cancelToken,
    );
    return VerifyOtpResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Daftar member baru (M-05, M-06)
  ///
  /// POST /auth/register
  Future<RegisterResponse> register(RegisterRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/auth/register',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': false}),
      cancelToken: cancelToken,
    );
    return RegisterResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Masuk dengan nomor HP dan kata sandi (V-2)
  ///
  /// POST /auth/login
  Future<LoginResponse> login(LoginRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/auth/login',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': false}),
      cancelToken: cancelToken,
    );
    return LoginResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Lupa kata sandi member (V-2)
  ///
  /// POST /auth/reset-password
  Future<ResetPasswordResponse> resetPassword(ResetPasswordRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/auth/reset-password',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': false}),
      cancelToken: cancelToken,
    );
    return ResetPasswordResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Perbarui token (refresh token diputar setiap dipakai)
  ///
  /// POST /auth/refresh
  Future<RefreshResponse> refresh(RefreshRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/auth/refresh',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': false}),
      cancelToken: cancelToken,
    );
    return RefreshResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Keluar dari perangkat ini
  ///
  /// POST /auth/logout (token member)
  Future<void> logout({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/auth/logout',
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    r.data;
  }

  /// Perangkat yang masuk (M-25 keamanan)
  ///
  /// GET /auth/devices (token member)
  Future<ListDevicesResponse> listDevices({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/auth/devices',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return ListDevicesResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Keluarkan perangkat lain
  ///
  /// DELETE /auth/devices/{device_id} (token member)
  Future<void> revokeDevice(String deviceId, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/auth/devices/${Uri.encodeComponent(deviceId.toString())}',
      options: Options(method: 'DELETE', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    r.data;
  }

  /// Simpan token FCM perangkat ini
  ///
  /// POST /devices/push-token (token member)
  Future<void> setPushToken(SetPushTokenRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/devices/push-token',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    r.data;
  }

  /// Akibat hapus akun dengan angka nyata (M-27)
  ///
  /// GET /account/deactivation-preview (token member)
  Future<DeactivationPreviewResponse> deactivationPreview({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/account/deactivation-preview',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return DeactivationPreviewResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Hapus akun (anonimisasi, TD-15)
  ///
  /// POST /account/deactivate (token member)
  Future<void> deactivate(DeactivateRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/account/deactivate',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    r.data;
  }

  /// Profil member (M-10, M-23). Tanpa QR (03 §12).
  ///
  /// GET /membership/profile (token member)
  Future<GetProfileResponse> getProfile({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/profile',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return GetProfileResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Saldo poin (M-10, M-11)
  ///
  /// GET /membership/points (token member)
  Future<GetPointsResponse> getPoints({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/points',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return GetPointsResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Riwayat poin, satu entri ledger per baris (M-14)
  ///
  /// GET /membership/history (token member)
  Future<PointHistoryResponse> pointHistory({String? cursor, int? limit, PointHistoryBucket? bucket, CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/history',
      queryParameters: {
        if (cursor != null) 'cursor': cursor,
        if (limit != null) 'limit': limit,
        if (bucket != null) 'bucket': bucket.json,
      },
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return PointHistoryResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Peringkat poin bersih tahunan seluruh member
  ///
  /// GET /membership/leaderboard (token member)
  Future<LeaderboardResponse> leaderboard({int? year, int? page, int? pageSize, CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/leaderboard',
      queryParameters: {
        if (year != null) 'year': year,
        if (page != null) 'page': page,
        if (pageSize != null) 'page_size': pageSize,
      },
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return LeaderboardResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Distributor saya / agen saya (hanya lihat)
  ///
  /// GET /membership/network (token member)
  Future<NetworkResponse> network({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/network',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return NetworkResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Akun pelanggan dan statusnya (M-09, M-23)
  ///
  /// GET /membership/customer-mapping (token member)
  Future<ListCustomerLinksResponse> listCustomerLinks({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/customer-mapping',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return ListCustomerLinksResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Status satu pengajuan (M-09, M-09b)
  ///
  /// GET /membership/customer-mapping/{link_id} (token member)
  Future<GetCustomerLinkResponse> getCustomerLink(String linkId, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/customer-mapping/${Uri.encodeComponent(linkId.toString())}',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return GetCustomerLinkResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Cari akun pelanggan dengan nomor HP terverifikasi (M-08, TD-24)
  ///
  /// POST /membership/link-customer/phone-candidates (token member)
  Future<PhoneCandidatesResponse> phoneCandidates({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/link-customer/phone-candidates',
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return PhoneCandidatesResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Hubungkan kandidat yang dipilih (M-08)
  ///
  /// POST /membership/link-customer/phone (token member)
  Future<LinkByPhoneResponse> linkByPhone(LinkByPhoneRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/link-customer/phone',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return LinkByPhoneResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Kirim dokumen tambahan yang diminta admin (M-09b, RM-4)
  ///
  /// POST /membership/customer-mapping/{link_id}/documents (token member)
  Future<SubmitLinkDocumentsResponse> submitLinkDocuments(String linkId, SubmitLinkDocumentsRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/customer-mapping/${Uri.encodeComponent(linkId.toString())}/documents',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return SubmitLinkDocumentsResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Minta URL unggah foto bukti (object storage privat)
  ///
  /// POST /uploads/mapping-evidence (token member)
  Future<CreateEvidenceUploadResponse> createEvidenceUpload(CreateEvidenceUploadRequest body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/uploads/mapping-evidence',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return CreateEvidenceUploadResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Daftar transaksi (M-12)
  ///
  /// GET /transactions (token member)
  Future<ListTransactionsResponse> listTransactions({String? cursor, int? limit, MemberTransactionStatus? status, String? databaseId, String? from, String? to, CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/transactions',
      queryParameters: {
        if (cursor != null) 'cursor': cursor,
        if (limit != null) 'limit': limit,
        if (status != null) 'status': status.json,
        if (databaseId != null) 'database_id': databaseId,
        if (from != null) 'from': from,
        if (to != null) 'to': to,
      },
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return ListTransactionsResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Ringkasan poin per status transaksi (PRD 16; header M-12)
  ///
  /// GET /transactions/points (token member)
  Future<TransactionPointsSummaryResponse> transactionPointsSummary({String? databaseId, String? from, String? to, CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/transactions/points',
      queryParameters: {
        if (databaseId != null) 'database_id': databaseId,
        if (from != null) 'from': from,
        if (to != null) 'to': to,
      },
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return TransactionPointsSummaryResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Detail transaksi dengan timeline dan rincian perhitungan (M-13)
  ///
  /// GET /transactions/{transaction_id} (token member)
  Future<GetTransactionResponse> getTransaction(String transactionId, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/transactions/${Uri.encodeComponent(transactionId.toString())}',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return GetTransactionResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Kategori katalog (M-15)
  ///
  /// GET /rewards/categories (token member)
  Future<RewardCategoriesResponse> rewardCategories({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/rewards/categories',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return RewardCategoriesResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Katalog reward (M-15). Reward kategori member lain tidak ditampilkan (RR-1).
  ///
  /// GET /rewards (token member)
  Future<ListRewardsResponse> listRewards({String? cursor, int? limit, String? categoryId, bool? affordable, CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/rewards',
      queryParameters: {
        if (cursor != null) 'cursor': cursor,
        if (limit != null) 'limit': limit,
        if (categoryId != null) 'category_id': categoryId,
        if (affordable != null) 'affordable': affordable,
      },
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return ListRewardsResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Detail reward dengan status bisa ditukar (M-16)
  ///
  /// GET /rewards/{reward_id} (token member)
  Future<GetRewardResponse> getReward(String rewardId, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/rewards/${Uri.encodeComponent(rewardId.toString())}',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return GetRewardResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Penukaran saya (M-19)
  ///
  /// GET /rewards/redemptions (token member)
  Future<ListRedemptionsResponse> listRedemptions({String? cursor, int? limit, ListRedemptionsGroup? group, CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/rewards/redemptions',
      queryParameters: {
        if (cursor != null) 'cursor': cursor,
        if (limit != null) 'limit': limit,
        if (group != null) 'group': group.json,
      },
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return ListRedemptionsResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Tukar poin (M-17). Atomik (Phase 1 A §2.6).
  ///
  /// POST /rewards/redeem (token member)
  Future<RedeemResponse> redeem(RedeemRequest body, {required String idempotencyKey, CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/rewards/redeem',
      data: body.toJson(),
      options: Options(method: 'POST', extra: {'auth': true}, headers: {
        'Idempotency-Key': idempotencyKey,
      }),
      cancelToken: cancelToken,
    );
    return RedeemResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Detail penukaran dengan riwayat status (M-20)
  ///
  /// GET /rewards/redemptions/{redemption_id} (token member)
  Future<GetRedemptionResponse> getRedemption(String redemptionId, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/rewards/redemptions/${Uri.encodeComponent(redemptionId.toString())}',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return GetRedemptionResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Batalkan penukaran (hanya saat REQUESTED, rekomendasi OBD-19)
  ///
  /// POST /rewards/redemptions/{redemption_id}/cancel (token member)
  Future<CancelRedemptionResponse> cancelRedemption(String redemptionId, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/rewards/redemptions/${Uri.encodeComponent(redemptionId.toString())}/cancel',
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return CancelRedemptionResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Kotak notifikasi (M-21)
  ///
  /// GET /notifications (token member)
  Future<ListNotificationsResponse> listNotifications({String? cursor, int? limit, CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/notifications',
      queryParameters: {
        if (cursor != null) 'cursor': cursor,
        if (limit != null) 'limit': limit,
      },
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return ListNotificationsResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Tandai dibaca
  ///
  /// POST /notifications/{notification_id}/read (token member)
  Future<void> readNotification(String notificationId, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/notifications/${Uri.encodeComponent(notificationId.toString())}/read',
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    r.data;
  }

  /// Tandai semua dibaca
  ///
  /// POST /notifications/read-all (token member)
  Future<void> readAllNotifications({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/notifications/read-all',
      options: Options(method: 'POST', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    r.data;
  }

  /// Pemberitahuan per jenis (M-25, RN-1)
  ///
  /// GET /notifications/preferences (token member)
  Future<GetNotificationPreferencesResponse> getNotificationPreferences({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/notifications/preferences',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return GetNotificationPreferencesResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Ubah pemberitahuan per jenis
  ///
  /// PUT /notifications/preferences (token member)
  Future<SetNotificationPreferencesResponse> setNotificationPreferences(NotificationPreferences body, {CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/notifications/preferences',
      data: body.toJson(),
      options: Options(method: 'PUT', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return SetNotificationPreferencesResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Info & Promosi untuk Beranda (V4-3)
  ///
  /// GET /membership/promotions (token member)
  Future<ListPromotionsResponse> listPromotions({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/promotions',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return ListPromotionsResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Kontak layanan member dari Konfigurasi sistem (V4-4)
  ///
  /// GET /membership/support (token member)
  Future<GetSupportResponse> getSupport({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/membership/support',
      options: Options(method: 'GET', extra: {'auth': true}),
      cancelToken: cancelToken,
    );
    return GetSupportResponse.fromJson(r.data as Map<String, dynamic>);
  }

  /// Kontak layanan member untuk halaman web publik "Hapus akun" (dokumen 49 HA-7)
  ///
  /// GET /public/support
  Future<PublicGetSupportResponse> publicGetSupport({CancelToken? cancelToken}) async {
    final r = await _dio.request<Object?>(
      '/public/support',
      options: Options(method: 'GET', extra: {'auth': false}),
      cancelToken: cancelToken,
    );
    return PublicGetSupportResponse.fromJson(r.data as Map<String, dynamic>);
  }

}
