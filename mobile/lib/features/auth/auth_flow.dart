// Data sementara alur masuk/daftar (M-03 sampai M-06). Hanya di memori; otp_token berlaku singkat.
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api/generated/models.g.dart';

class AuthFlow {
  const AuthFlow({this.phoneE164, this.otp, this.otpToken, this.category});
  final String? phoneE164;
  final SendOtpResponseData? otp;
  final String? otpToken;
  final MembershipCategory? category;

  AuthFlow copyWith({String? phoneE164, SendOtpResponseData? otp, String? otpToken, MembershipCategory? category}) => AuthFlow(
        phoneE164: phoneE164 ?? this.phoneE164,
        otp: otp ?? this.otp,
        otpToken: otpToken ?? this.otpToken,
        category: category ?? this.category,
      );
}

final authFlowProvider = NotifierProvider<AuthFlowNotifier, AuthFlow>(AuthFlowNotifier.new);

class AuthFlowNotifier extends Notifier<AuthFlow> {
  @override
  AuthFlow build() => const AuthFlow();

  void otpSent(String phone, SendOtpResponseData otp) => state = AuthFlow(phoneE164: phone, otp: otp);
  void otpResent(SendOtpResponseData otp) => state = AuthFlow(phoneE164: state.phoneE164, otp: otp);
  void verified(String token) => state = state.copyWith(otpToken: token);
  void category(MembershipCategory c) => state = state.copyWith(category: c);
  void reset() => state = const AuthFlow();
}
