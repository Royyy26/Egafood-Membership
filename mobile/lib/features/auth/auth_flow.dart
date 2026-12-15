// Data sementara alur daftar dan lupa kata sandi (M-03 sampai M-06, V-2). Hanya di memori; otp_token berlaku singkat.
// Masuk tidak memakai OTP lagi (nomor HP + kata sandi); OTP hanya untuk daftar dan lupa kata sandi.
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api/generated/models.g.dart';

// V3-1 (dokumen 48 §8): member tidak memilih kategori; kategori ditetapkan admin.
class AuthFlow {
  const AuthFlow({this.phoneE164, this.otp, this.otpToken, this.reset = false, this.viaSms = false});
  final String? phoneE164;
  final SendOtpResponseData? otp;
  final String? otpToken;

  /// Kode terakhir dikirim lewat SMS (mis. setelah WhatsApp gagal, dokumen 52 OT-4).
  final bool viaSms;

  /// true = lupa kata sandi; false = daftar.
  final bool reset;

  AuthFlow copyWith({String? phoneE164, SendOtpResponseData? otp, String? otpToken, bool? reset}) => AuthFlow(
        phoneE164: phoneE164 ?? this.phoneE164,
        otp: otp ?? this.otp,
        otpToken: otpToken ?? this.otpToken,
        reset: reset ?? this.reset,
        viaSms: viaSms,
      );
}

final authFlowProvider = NotifierProvider<AuthFlowNotifier, AuthFlow>(AuthFlowNotifier.new);

class AuthFlowNotifier extends Notifier<AuthFlow> {
  @override
  AuthFlow build() => const AuthFlow();

  void otpSent(String phone, SendOtpResponseData otp, {required bool reset, bool sms = false}) =>
      state = AuthFlow(phoneE164: phone, otp: otp, reset: reset, viaSms: sms);
  void otpResent(SendOtpResponseData otp) => state = AuthFlow(phoneE164: state.phoneE164, otp: otp, reset: state.reset);
  void switchToReset() => state = state.copyWith(reset: true);
  void verified(String token) => state = state.copyWith(otpToken: token);
  void reset() => state = const AuthFlow();
}
