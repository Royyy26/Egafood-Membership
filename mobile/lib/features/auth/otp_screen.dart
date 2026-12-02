// M-04 Verifikasi OTP: salah (sisa percobaan dari details.attempts_left), kedaluwarsa (expires_at), terkunci
// (OTP_LOCKED + Retry-After), dan akun diblokir (account_state BLOCKED, diberitahukan setelah kode benar, RG-6).
// "Kirim lewat SMS" ikut jeda kirim ulang (I4-3).
import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import 'auth_flow.dart';

const _codeLength = 6;

class OtpScreen extends ConsumerStatefulWidget {
  const OtpScreen({super.key});
  @override
  ConsumerState<OtpScreen> createState() => _OtpState();
}

class _OtpState extends ConsumerState<OtpScreen> {
  final _c = TextEditingController();
  final _f = FocusNode();
  Timer? _timer;
  String? _err;
  bool _expiredByServer = false;
  bool _busy = false;
  bool _sending = false;
  bool _viaSms = false;

  @override
  void initState() {
    super.initState();
    _timer = Timer.periodic(const Duration(seconds: 1), (_) => setState(() {}));
    WidgetsBinding.instance.addPostFrameCallback((_) => _f.requestFocus());
  }

  @override
  void dispose() {
    _timer?.cancel();
    _c.dispose();
    _f.dispose();
    super.dispose();
  }

  bool get _expired {
    final o = ref.read(authFlowProvider).otp;
    return _expiredByServer || (o != null && !o.expiresAt.isAfter(DateTime.now()));
  }

  Duration get _resendIn {
    final o = ref.read(authFlowProvider).otp;
    return o == null ? Duration.zero : o.resendAvailableAt.difference(DateTime.now());
  }

  Future<void> _verify() async {
    final flow = ref.read(authFlowProvider);
    final code = _c.text;
    if (code.length != _codeLength || flow.otp == null || _busy || _expired) {
      if (code.length != _codeLength) setState(() => _err = 'Masukkan $_codeLength digit kode.');
      return;
    }
    setState(() {
      _busy = true;
      _err = null;
    });
    try {
      final r = await ref.read(publicApiProvider).verifyOtp(VerifyOtpRequest(otpRequestId: flow.otp!.otpRequestId, code: code));
      final d = r.data;
      switch (d.accountState) {
        case VerifyOtpResponseDataAccountState.blocked:
          await _blocked();
        case VerifyOtpResponseDataAccountState.newValue:
          ref.read(authFlowProvider.notifier).verified(d.otpToken);
          if (mounted) context.go('/daftar/kategori');
        default:
          await _login(d.otpToken);
      }
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      switch (a.code) {
        case ErrorCode.otpInvalid:
          final left = a.details['attempts_left'];
          _c.clear();
          setState(() => _err = left is num ? 'Kode salah. Sisa ${left.toInt()} percobaan.' : 'Kode salah. Periksa lagi.');
          _f.requestFocus();
        case ErrorCode.otpExpired:
          setState(() => _expiredByServer = true);
        case ErrorCode.otpLocked:
          context.go('/masuk/terkunci', extra: a.retryAfter);
        default:
          showEgSnack(context, a.userMessage, icon: a.isNetwork ? 'i-wifi-off' : 'i-alert', error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _login(String otpToken) async {
    final s = ref.read(sessionProvider.notifier);
    try {
      final r = await ref.read(publicApiProvider).login(LoginRequest(otpToken: otpToken, device: await s.device()));
      await s.signIn(r.data);
      ref.read(authFlowProvider.notifier).reset();
      if (mounted) context.go('/beranda');
    } catch (x) {
      final a = ApiException.from(x);
      if (a.code == ErrorCode.accountBlocked) return _blocked();
      if (mounted) showEgSnack(context, a.userMessage, icon: 'i-alert', error: true);
    }
  }

  Future<void> _blocked() async {
    ref.read(authFlowProvider.notifier).reset();
    if (!mounted) return;
    await showEgDialog<void>(context,
        icon: 'i-lock',
        center: true,
        dismissible: false,
        title: 'Akun tidak dapat digunakan',
        body: 'Akun dengan nomor ini sedang dinonaktifkan oleh Egafood. Hubungi tim kami untuk informasi lebih lanjut.',
        actions: [('Tutup', null)]);
    if (mounted) context.go('/masuk');
  }

  Future<void> _resend({required bool sms}) async {
    final flow = ref.read(authFlowProvider);
    if (flow.phoneE164 == null || _sending) return;
    setState(() => _sending = true);
    try {
      final r = await ref.read(publicApiProvider).sendOtp(SendOtpRequest(
          phoneE164: flow.phoneE164!,
          purpose: SendOtpRequestPurpose.auth,
          channel: sms ? SendOtpRequestChannel.sms : SendOtpRequestChannel.primary));
      ref.read(authFlowProvider.notifier).otpResent(r.data);
      _c.clear();
      setState(() {
        _err = null;
        _expiredByServer = false;
        _viaSms = sms;
      });
      _f.requestFocus();
      if (mounted) showEgSnack(context, sms ? 'Kode baru dikirim lewat SMS.' : 'Kode baru sudah dikirim.', icon: 'i-check-circle');
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      if (a.code == ErrorCode.otpLocked) {
        context.go('/masuk/terkunci', extra: a.retryAfter);
      } else if (a.code == ErrorCode.rateLimited && a.retryAfter != null) {
        showEgSnack(context, 'Terlalu sering meminta kode. Coba lagi dalam ${fmtCountdown(a.retryAfter!)}.', icon: 'i-clock');
      } else {
        showEgSnack(context, a.userMessage, icon: a.isNetwork ? 'i-wifi-off' : 'i-alert', error: true);
      }
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final flow = ref.watch(authFlowProvider);
    if (flow.otp == null || flow.phoneE164 == null) {
      WidgetsBinding.instance.addPostFrameCallback((_) => context.go('/masuk'));
      return const Scaffold(backgroundColor: EgColors.bg);
    }
    final expired = _expired;
    final wait = _resendIn;
    final canResend = wait.inSeconds <= 0;
    return EgPage(
      top: EgTopBar(onBack: () => context.go('/masuk')),
      children: [
        const SizedBox(height: EgSpace.s2),
        Semantics(header: true, child: Text('Masukkan kode', style: EgText.head)),
        Lede([
          TextSpan(text: 'Kode $_codeLength digit dikirim ke ${_viaSms ? 'SMS' : 'WhatsApp'} '),
          bold(noBreak(fmtPhone(flow.phoneE164!)), number: true),
          const TextSpan(text: '.'),
        ]),
        Align(
          alignment: Alignment.centerLeft,
          child: Transform.translate(
            offset: const Offset(-EgSpace.s3, 0),
            child: SizedBox(height: 40, child: EgButton.text('Ubah nomor', onPressed: () => context.go('/masuk'))),
          ),
        ),
        const SizedBox(height: EgSpace.s4),
        OtpBoxes(
          controller: _c,
          focusNode: _f,
          length: _codeLength,
          error: _err != null && !expired,
          dim: expired,
          enabled: !expired && !_busy,
          onCompleted: (_) => _verify(),
          onChanged: (_) {
            if (_err != null) setState(() => _err = null);
          },
        ),
        if (expired)
          const Padding(padding: EdgeInsets.only(top: EgSpace.s2), child: HintLine('Kode sudah tidak berlaku. Minta kode baru.', error: true))
        else if (_err != null)
          Padding(padding: const EdgeInsets.only(top: EgSpace.s2), child: HintLine(_err!, error: true)),
        const SizedBox(height: EgSpace.s2),
        if (!canResend)
          SizedBox(
            height: 40,
            child: Row(children: [
              const EgIcon('i-clock', size: 16, color: EgColors.iconMuted),
              const SizedBox(width: 6),
              Text.rich(TextSpan(style: inter(500, 13, 18, color: EgColors.text2), children: [
                const TextSpan(text: 'Kirim ulang kode dalam '),
                TextSpan(text: fmtCountdown(wait), style: inter(600, 13, 18, color: EgColors.text).copyWith(fontFeatures: tabular)),
              ])),
            ]),
          )
        else
          Align(
            alignment: Alignment.centerLeft,
            child: Padding(
              padding: const EdgeInsets.only(top: EgSpace.s2),
              child: EgButton('Kirim ulang kode',
                  kind: EgButtonKind.tonal, medium: true, icon: 'i-refresh', busy: _sending, onPressed: () => _resend(sms: false)),
            ),
          ),
      ],
      footer: [
        EgButton('Verifikasi', busy: _busy, onPressed: expired ? null : _verify),
        EgButton.text('Kirim lewat SMS', expand: true, onPressed: canResend && !_sending ? () => _resend(sms: true) : null),
      ],
    );
  }
}

/// .otp — kotak kode 44×52. Satu TextField tersembunyi menerima ketikan, tempel, dan isi otomatis SMS.
class OtpBoxes extends StatelessWidget {
  const OtpBoxes({
    super.key,
    required this.controller,
    required this.focusNode,
    required this.length,
    this.error = false,
    this.dim = false,
    this.enabled = true,
    this.onCompleted,
    this.onChanged,
  });
  final TextEditingController controller;
  final FocusNode focusNode;
  final int length;
  final bool error;
  final bool dim;
  final bool enabled;
  final ValueChanged<String>? onCompleted;
  final ValueChanged<String>? onChanged;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      label: 'Kode verifikasi${error ? ', salah' : dim ? ', sudah tidak berlaku' : ''}',
      textField: true,
      child: GestureDetector(
        onTap: () => focusNode.requestFocus(),
        child: Stack(children: [
          ListenableBuilder(
            listenable: Listenable.merge([controller, focusNode]),
            builder: (context, _) {
              final t = controller.text;
              return Row(children: [
                for (var i = 0; i < length; i++) ...[
                  if (i > 0) const SizedBox(width: EgSpace.s2),
                  _box(i < t.length ? t[i] : '', focusNode.hasFocus && enabled && i == t.length.clamp(0, length - 1) && t.length < length),
                ],
              ]);
            },
          ),
          Positioned.fill(
            child: Opacity(
              opacity: 0,
              child: TextField(
                controller: controller,
                focusNode: focusNode,
                enabled: enabled,
                autofocus: true,
                showCursor: false,
                enableInteractiveSelection: false,
                keyboardType: TextInputType.number,
                autofillHints: const [AutofillHints.oneTimeCode],
                inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(length)],
                onChanged: (v) {
                  onChanged?.call(v);
                  if (v.length == length) onCompleted?.call(v);
                },
                decoration: const InputDecoration(border: InputBorder.none, counterText: ''),
              ),
            ),
          ),
        ]),
      ),
    );
  }

  Widget _box(String ch, bool active) {
    final border = error
        ? Border.all(color: EgColors.err, width: 2)
        : active
            ? Border.all(color: EgColors.primary, width: 2)
            : Border.all(color: EgColors.lineStrong, width: 1.5);
    return Container(
      width: 44,
      height: 52,
      decoration: BoxDecoration(
        color: dim ? EgColors.bg : EgColors.surface,
        borderRadius: BorderRadius.circular(EgRadius.md),
        border: border,
        boxShadow: active && !error ? const [BoxShadow(color: Color(0x1F5A2410), spreadRadius: 4)] : null,
      ),
      alignment: Alignment.center,
      child: ch.isEmpty && active
          ? Container(width: 2, height: 22, color: EgColors.primary)
          : Text(ch, style: inter(650, 20, 28, color: dim ? EgColors.text2 : EgColors.title).copyWith(fontFeatures: tabular)),
    );
  }
}
