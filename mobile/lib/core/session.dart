// Sesi member: access token hanya di memori, refresh token dan ID perangkat di penyimpanan aman
// (flutter_secure_storage: Keystore di Android). Refresh token dirotasi setiap dipakai (dokumen 17 §3).
import 'dart:async';
import 'dart:math';

import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'api/api_error.dart';
import 'api/generated/member_api.g.dart';
import 'api/generated/models.g.dart';
import 'config.dart';

const _kRefresh = 'refresh_token';
const _kDevice = 'device_id';
const _kOnboarded = 'onboarding_done';

enum SessionStatus { loading, signedOut, signedIn }

class SessionState {
  const SessionState({required this.status, this.member, this.onboarded = false});
  final SessionStatus status;
  final MemberProfile? member;
  final bool onboarded;

  SessionState copyWith({SessionStatus? status, MemberProfile? member, bool? onboarded, bool clearMember = false}) =>
      SessionState(
        status: status ?? this.status,
        member: clearMember ? null : (member ?? this.member),
        onboarded: onboarded ?? this.onboarded,
      );
}

final secureStorageProvider = Provider((_) => const FlutterSecureStorage());

Dio _baseDio() => Dio(BaseOptions(
      baseUrl: '${AppConfig.apiOrigin}/api/v1',
      connectTimeout: const Duration(seconds: 15),
      receiveTimeout: const Duration(seconds: 30),
      contentType: Headers.jsonContentType,
      responseType: ResponseType.json,
    ));

/// Klien tanpa token (OTP, daftar, masuk, refresh). Dipisah agar refresh tidak menunggu antrean interceptor.
final publicApiProvider = Provider((_) => MemberApi(_baseDio()));

/// Klien bertoken: interceptor memasang access token dan memperbarui sesi sekali bila 401.
final memberApiProvider = Provider((ref) {
  final dio = _baseDio();
  dio.interceptors.add(_AuthInterceptor(ref, dio));
  return MemberApi(dio);
});

class _AuthInterceptor extends QueuedInterceptor {
  _AuthInterceptor(this.ref, this.dio);
  final Ref ref;
  final Dio dio;

  @override
  Future<void> onRequest(RequestOptions o, RequestInterceptorHandler h) async {
    if (o.extra['auth'] == true) {
      final t = await ref.read(sessionProvider.notifier).accessToken();
      if (t == null) {
        return h.reject(DioException(
          requestOptions: o,
          response: Response(requestOptions: o, statusCode: 401, data: {
            'error': {'code': 'AUTH_REQUIRED', 'message': 'belum masuk', 'details': {}},
            'request_id': '',
          }),
        ));
      }
      o.headers['Authorization'] = 'Bearer $t';
    }
    h.next(o);
  }

  @override
  Future<void> onError(DioException e, ErrorInterceptorHandler h) async {
    final o = e.requestOptions;
    if (e.response?.statusCode == 401 && o.extra['auth'] == true && o.extra['retried'] != true) {
      final s = ref.read(sessionProvider.notifier);
      if (await s.refresh(force: true)) {
        final t = await s.accessToken();
        o.extra['retried'] = true;
        o.headers['Authorization'] = 'Bearer $t';
        try {
          return h.resolve(await dio.fetch(o));
        } on DioException catch (e2) {
          return h.next(e2);
        }
      }
    }
    h.next(e);
  }
}

final sessionProvider = NotifierProvider<SessionController, SessionState>(SessionController.new);

class SessionController extends Notifier<SessionState> {
  String? _access;
  DateTime? _accessExp;
  Future<bool>? _refreshing;

  FlutterSecureStorage get _store => ref.read(secureStorageProvider);

  @override
  SessionState build() {
    unawaited(_init());
    return const SessionState(status: SessionStatus.loading);
  }

  Future<void> _init() async {
    final onboarded = await _store.read(key: _kOnboarded) == '1';
    final hasRefresh = (await _store.read(key: _kRefresh)) != null;
    if (hasRefresh && await refresh(force: true)) {
      try {
        final p = await ref.read(memberApiProvider).getProfile();
        state = SessionState(status: SessionStatus.signedIn, member: p.data, onboarded: true);
        return;
      } catch (_) {
        // Profil gagal dibaca (mis. offline): tetap masuk; layar akan memuat ulang sendiri.
        state = SessionState(status: SessionStatus.signedIn, onboarded: true);
        return;
      }
    }
    state = SessionState(status: SessionStatus.signedOut, onboarded: onboarded);
  }

  Future<String> deviceId() async {
    final cur = await _store.read(key: _kDevice);
    if (cur != null) return cur;
    final r = Random.secure();
    final id = List.generate(16, (_) => r.nextInt(256).toRadixString(16).padLeft(2, '0')).join();
    await _store.write(key: _kDevice, value: id);
    return id;
  }

  Future<DeviceInfo> device() async =>
      DeviceInfo(deviceId: await deviceId(), platform: DeviceInfoPlatform.android, appVersion: AppConfig.appVersion);

  Future<void> markOnboarded() async {
    await _store.write(key: _kOnboarded, value: '1');
    state = state.copyWith(onboarded: true);
  }

  Future<void> signIn(MemberSession s) async {
    _access = s.accessToken;
    _accessExp = s.accessTokenExpiresAt;
    await _store.write(key: _kRefresh, value: s.refreshToken);
    await _store.write(key: _kOnboarded, value: '1');
    state = SessionState(status: SessionStatus.signedIn, member: s.member, onboarded: true);
  }

  void setMember(MemberProfile m) => state = state.copyWith(member: m);

  /// Access token yang masih berlaku; diperbarui dulu bila tinggal kurang dari 30 detik.
  Future<String?> accessToken() async {
    final exp = _accessExp;
    if (_access == null || exp == null || exp.difference(DateTime.now()).inSeconds < 30) {
      if (!await refresh()) return null;
    }
    return _access;
  }

  Future<bool> refresh({bool force = false}) {
    if (!force && _access != null && _accessExp != null && _accessExp!.isAfter(DateTime.now().add(const Duration(seconds: 30)))) {
      return Future.value(true);
    }
    return _refreshing ??= _doRefresh().whenComplete(() => _refreshing = null);
  }

  Future<bool> _doRefresh() async {
    final rt = await _store.read(key: _kRefresh);
    if (rt == null) return false;
    try {
      final r = await ref.read(publicApiProvider).refresh(RefreshRequest(refreshToken: rt, deviceId: await deviceId()));
      _access = r.data.accessToken;
      _accessExp = r.data.accessTokenExpiresAt;
      await _store.write(key: _kRefresh, value: r.data.refreshToken);
      return true;
    } catch (e) {
      final x = ApiException.from(e);
      // Galat jaringan tidak menghapus sesi; token ditolak berarti harus masuk lagi.
      if (!x.isNetwork && (x.status == 401 || x.status == 403)) await _clear();
      return false;
    }
  }

  Future<void> signOut() async {
    try {
      await ref.read(memberApiProvider).logout();
    } catch (_) {}
    await _clear();
  }

  Future<void> _clear() async {
    _access = null;
    _accessExp = null;
    await _store.delete(key: _kRefresh);
    state = SessionState(status: SessionStatus.signedOut, onboarded: true);
  }
}
