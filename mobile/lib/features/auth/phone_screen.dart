// Nomor HP untuk daftar (/daftar) dan lupa kata sandi (/lupa-sandi), V-2. Masuk memakai LoginScreen (HP + kata sandi).
// Status nomor baru diketahui setelah OTP benar (RG-6).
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

/// Validasi nomor HP saat tombol ditekan (hi-fi M-03 · format salah). Nomor seluler Indonesia: 8xx, 9–12 digit.
String? phoneError(String d) {
  if (d.isEmpty) return 'Masukkan nomor HP Anda';
  if (!d.startsWith('8')) return 'Nomor HP diawali 8, contoh 812 3456 7890';
  if (d.length < 9) return 'Nomor HP belum lengkap';
  if (d.length > 12) return 'Nomor HP terlalu panjang';
  return null;
}

class PhoneScreen extends ConsumerStatefulWidget {
  const PhoneScreen({super.key, this.reset = false});
  final bool reset;
  @override
  ConsumerState<PhoneScreen> createState() => _PhoneState();
}

class _PhoneState extends ConsumerState<PhoneScreen> {
  final _c = TextEditingController();
  final _f = FocusNode();
  String? _err;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    final prev = ref.read(authFlowProvider).phoneE164;
    if (prev != null && prev.startsWith('+62')) _c.text = prev.substring(3);
  }

  @override
  void dispose() {
    _c.dispose();
    _f.dispose();
    super.dispose();
  }

  Future<void> _send({bool sms = false}) async {
    final d = nationalDigits(_c.text);
    final e = phoneError(d);
    setState(() => _err = e);
    if (e != null) {
      _f.requestFocus();
      return;
    }
    final phone = '+62$d';
    setState(() => _busy = true);
    try {
      final r = await ref.read(publicApiProvider).sendOtp(
          SendOtpRequest(
              phoneE164: phone,
              purpose: SendOtpRequestPurpose.auth,
              channel: sms ? SendOtpRequestChannel.sms : SendOtpRequestChannel.primary));
      ref.read(authFlowProvider.notifier).otpSent(phone, r.data, reset: widget.reset, sms: sms);
      if (mounted) context.push('/masuk/kode');
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      if (a.code == ErrorCode.otpLocked) {
        context.push('/masuk/terkunci', extra: a.retryAfter);
      } else if (a.code == ErrorCode.otpSendFailed && !sms) {
        // Dokumen 52 OT-4: WhatsApp gagal, tawarkan SMS tanpa menunggu jeda kirim ulang.
        showEgSnack(context, 'Kode belum terkirim lewat WhatsApp.',
            icon: 'i-alert', error: true, action: 'Kirim lewat SMS', onAction: () => _send(sms: true));
      } else if (a.code == ErrorCode.validationFailed) {
        setState(() => _err = 'Nomor HP tidak valid. Periksa kembali.');
      } else if (a.code == ErrorCode.rateLimited) {
        final w = a.retryAfter;
        showEgSnack(context,
            w == null ? a.userMessage : 'Terlalu sering meminta kode. Coba lagi dalam ${fmtCountdown(w)}.',
            icon: 'i-clock');
      } else {
        showEgSnack(context, a.userMessage, icon: a.isNetwork ? 'i-wifi-off' : 'i-alert', error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final reset = widget.reset;
    return EgPage(
      top: EgTopBar(onBack: () => context.go('/masuk')),
      children: [
        const SizedBox(height: EgSpace.s2),
        Semantics(header: true, child: Text(reset ? 'Lupa kata sandi' : 'Daftar akun', style: EgText.head)),
        Lede.text(reset
            ? 'Masukkan nomor HP akun Anda. Kami akan mengirim kode verifikasi untuk membuat kata sandi baru.'
            : 'Gunakan nomor HP yang aktif. Kami akan mengirim kode verifikasi untuk memastikan nomor ini milik Anda.'),
        const SizedBox(height: EgSpace.s6),
        EgField(
          label: 'Nomor HP',
          error: _err,
          hint: 'Kode dikirim lewat WhatsApp. Tidak menerima? Bisa pilih SMS.',
          child: EgInput(
            controller: _c,
            focusNode: _f,
            prefixText: '+62',
            hint: '812 3456 7890',
            error: _err != null,
            number: true,
            keyboardType: TextInputType.phone,
            autofillHints: const [AutofillHints.telephoneNumberNational],
            inputFormatters: [FilteringTextInputFormatter.allow(RegExp(r'[0-9 ]'))],
            maxLength: 16,
            textInputAction: TextInputAction.done,
            onSubmitted: (_) => _send(),
          ),
        ),
      ],
      footer: [
        EgButton('Kirim kode verifikasi', busy: _busy, onPressed: _send),
        if (!reset)
          Padding(
          padding: const EdgeInsets.fromLTRB(8, 4, 8, 8),
          child: Text.rich(
            TextSpan(style: inter(400, 13, 18, color: EgColors.text2), children: [
              const TextSpan(text: 'Dengan melanjutkan, Anda menyetujui '),
              TextSpan(text: 'Syarat & Ketentuan', style: inter(600, 12, 16, color: EgColors.text)),
              const TextSpan(text: ' dan '),
              TextSpan(text: 'Kebijakan Privasi', style: inter(600, 12, 16, color: EgColors.text)),
              const TextSpan(text: ' Program Loyalitas Egafood.'),
            ]),
            textAlign: TextAlign.center,
          ),
        ),
      ],
    );
  }
}

/// M-04 · terkunci. Lama tunggu dari Retry-After (RG-8: durasinya dari pengaturan otp.lock_seconds).
class LockedScreen extends StatefulWidget {
  const LockedScreen({super.key, this.wait});
  final Duration? wait;
  @override
  State<LockedScreen> createState() => _LockedState();
}

class _LockedState extends State<LockedScreen> {
  late final DateTime _until = DateTime.now().add(widget.wait ?? Duration.zero);
  late final Stream<int> _tick = Stream.periodic(const Duration(seconds: 1), (i) => i);

  @override
  Widget build(BuildContext context) {
    return EgPage(
      top: EgTopBar(onBack: () => context.go('/masuk')),
      children: [
        const StatusArt(icon: 'i-lock', tone: ArtTone.err),
        const SizedBox(height: 28),
        Semantics(header: true, child: Text('Verifikasi dikunci sementara', textAlign: TextAlign.center, style: EgText.head20)),
        Lede.text('Kode salah dimasukkan terlalu banyak. Demi keamanan akun, coba lagi setelah waktu tunggu selesai.',
            center: true),
        const SizedBox(height: EgSpace.s4),
        StreamBuilder(
          stream: _tick,
          builder: (context, _) {
            final left = _until.difference(DateTime.now());
            final over = left.inSeconds <= 0;
            return Row(mainAxisAlignment: MainAxisAlignment.center, children: [
              const EgIcon('i-clock', size: 16, color: EgColors.iconMuted),
              const SizedBox(width: 6),
              Text.rich(TextSpan(style: inter(500, 13, 18, color: EgColors.text2), children: [
                TextSpan(text: over ? 'Waktu tunggu selesai. Anda bisa mencoba lagi.' : 'Coba lagi dalam '),
                if (!over) TextSpan(text: fmtCountdown(left), style: inter(600, 13, 18, color: EgColors.text).copyWith(fontFeatures: tabular)),
              ])),
            ]);
          },
        ),
      ],
      footer: [
        StreamBuilder(
          stream: _tick,
          builder: (context, _) => EgButton('Coba lagi',
              onPressed: _until.isAfter(DateTime.now()) ? null : () => context.go('/masuk')),
        ),
        EgButton.text('Gunakan nomor lain', expand: true, onPressed: () => context.go('/masuk')),
      ],
    );
  }
}
