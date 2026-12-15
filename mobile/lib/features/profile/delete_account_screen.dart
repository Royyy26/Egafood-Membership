// M-27 Hapus akun (hi-fi design/hifi-profil.html; dokumen 49 P-4, HA-1). Tiga keadaan: ditahan bila ada penukaran
// berjalan (EC-A2), peringatan dengan angka nyata + centang (OBD-38, G-25), lalu konfirmasi akhir + kode verifikasi
// ke nomor HP akun ini (RN-3). Nomor lengkap tidak dikirim ke aplikasi (hanya tersamar), jadi member mengetik nomor
// akunnya dan aplikasi mencocokkannya dengan nomor tersamar sebelum kode dikirim. Server tetap memeriksa nomornya.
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
import '../auth/otp_screen.dart' show OtpBoxes;
import '../auth/phone_screen.dart' show phoneError;

const _codeLength = 6;

/// Nomor yang diketik cocok dengan nomor tersamar dari server ("+62812••••0001").
bool matchesMasked(String e164, String masked) {
  final i = masked.indexOf('•');
  if (i < 0) return e164 == masked;
  final head = masked.substring(0, i);
  final tail = masked.substring(masked.lastIndexOf('•') + 1);
  return e164.length >= head.length + tail.length && e164.startsWith(head) && e164.endsWith(tail);
}

enum _Stage { warn, code }

class DeleteAccountScreen extends ConsumerStatefulWidget {
  const DeleteAccountScreen({super.key});
  @override
  ConsumerState<DeleteAccountScreen> createState() => _DeleteAccountState();
}

class _DeleteAccountState extends ConsumerState<DeleteAccountScreen> {
  DeactivationPreviewResponseData? _p;
  String? _masked;
  ApiException? _loadErr;
  _Stage _stage = _Stage.warn;
  bool _ack = false;
  bool _ackErr = false;
  bool _asking = false; // cegah dialog ganda saat tombol diketuk dua kali

  // Langkah kode verifikasi.
  final _phone = TextEditingController();
  final _fPhone = FocusNode();
  final _code = TextEditingController();
  final _fCode = FocusNode();
  String? _phoneErr;
  String? _codeErr;
  String? _sentTo;
  SendOtpResponseData? _otp;
  bool _sending = false;
  bool _busy = false;
  Timer? _timer;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _timer?.cancel();
    _phone.dispose();
    _fPhone.dispose();
    _code.dispose();
    _fCode.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() => _loadErr = null);
    try {
      final api = ref.read(memberApiProvider);
      final r = await Future.wait([api.deactivationPreview(), api.getProfile()]);
      if (!mounted) return;
      setState(() {
        _p = (r[0] as DeactivationPreviewResponse).data;
        _masked = (r[1] as GetProfileResponse).data.phoneMasked;
      });
    } catch (e) {
      if (mounted) setState(() => _loadErr = ApiException.from(e));
    }
  }

  void _back() {
    if (_stage == _Stage.code && !_busy) {
      setState(() => _stage = _Stage.warn);
      return;
    }
    context.canPop() ? context.pop() : context.go('/profil/keamanan');
  }

  Future<void> _continue() async {
    if (!_ack) {
      setState(() => _ackErr = true);
      return;
    }
    if (_asking) return;
    _asking = true;
    final ok = await showEgDialog<bool>(
      context,
      icon: 'i-alert',
      title: 'Hapus akun sekarang?',
      body: 'Akun, poin, dan akun pelanggan yang terhubung tidak bisa dipulihkan. Langkah terakhir: kode verifikasi '
          'dikirim ke nomor HP akun ini.',
      actions: const [('Batal', false), ('Lanjut ke verifikasi', true)],
    );
    _asking = false;
    if (ok != true || !mounted) return;
    setState(() => _stage = _Stage.code);
    WidgetsBinding.instance.addPostFrameCallback((_) => _fPhone.requestFocus());
  }

  Future<void> _send({bool sms = false}) async {
    final d = nationalDigits(_phone.text);
    var e = phoneError(d);
    final phone = '+62$d';
    if (e == null && _masked != null && !matchesMasked(phone, _masked!)) e = 'Bukan nomor HP akun ini. Periksa lagi.';
    setState(() => _phoneErr = e);
    if (e != null) {
      _fPhone.requestFocus();
      return;
    }
    setState(() => _sending = true);
    try {
      final r = await ref.read(publicApiProvider).sendOtp(SendOtpRequest(
          phoneE164: phone,
          purpose: SendOtpRequestPurpose.deleteAccount,
          channel: sms ? SendOtpRequestChannel.sms : SendOtpRequestChannel.primary));
      if (!mounted) return;
      _timer?.cancel();
      _timer = Timer.periodic(const Duration(seconds: 1), (_) {
        if (mounted) setState(() {});
      });
      setState(() {
        _otp = r.data;
        _sentTo = phone;
        _codeErr = null;
        _code.clear();
      });
      WidgetsBinding.instance.addPostFrameCallback((_) => _fCode.requestFocus());
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      final w = a.retryAfter;
      if (a.code == ErrorCode.rateLimited || a.code == ErrorCode.otpLocked) {
        showEgSnack(context, w == null ? a.userMessage : 'Terlalu sering meminta kode. Coba lagi dalam ${fmtCountdown(w)}.',
            icon: 'i-clock');
      } else if (a.code == ErrorCode.otpSendFailed && !sms) {
        showEgSnack(context, 'Kode belum terkirim lewat WhatsApp.',
            icon: 'i-alert', error: true, action: 'Kirim lewat SMS', onAction: () => _send(sms: true));
      } else {
        showEgSnack(context, a.userMessage, icon: a.isNetwork ? 'i-wifi-off' : 'i-alert', error: true);
      }
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  bool get _expired => _otp != null && !_otp!.expiresAt.isAfter(DateTime.now());

  Future<void> _delete() async {
    final otp = _otp;
    if (otp == null || _busy) return;
    if (_code.text.length != _codeLength) {
      setState(() => _codeErr = 'Masukkan $_codeLength digit kode.');
      return;
    }
    setState(() {
      _busy = true;
      _codeErr = null;
    });
    try {
      final v = await ref.read(publicApiProvider).verifyOtp(VerifyOtpRequest(otpRequestId: otp.otpRequestId, code: _code.text));
      await ref.read(memberApiProvider).deactivate(DeactivateRequest(otpToken: v.data.otpToken, acknowledged: true));
      if (!mounted) return;
      // Snackbar di ScaffoldMessenger aplikasi tetap tampil setelah pindah ke layar Masuk.
      showEgSnack(context, 'Akun Anda sudah dihapus.', icon: 'i-check');
      await ref.read(sessionProvider.notifier).signOut();
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      switch (a.code) {
        case ErrorCode.otpInvalid:
          final left = a.details['attempts_left'];
          _code.clear();
          setState(() => _codeErr = left is num ? 'Kode salah. Sisa ${left.toInt()} percobaan.' : 'Kode salah. Periksa lagi.');
          _fCode.requestFocus();
        case ErrorCode.otpExpired:
        case ErrorCode.otpTokenInvalid:
          _code.clear();
          setState(() => _codeErr = 'Kode sudah tidak berlaku. Minta kode baru.');
        case ErrorCode.otpLocked:
          final w = a.retryAfter;
          setState(() => _codeErr = w == null
              ? 'Terlalu banyak kode salah. Coba lagi nanti.'
              : 'Terlalu banyak kode salah. Coba lagi dalam ${fmtCountdown(w)}.');
        case ErrorCode.stateConflict:
          // Penukaran baru muncul sejak pratinjau: kembali ke layar ditahan.
          setState(() {
            _stage = _Stage.warn;
            _p = null;
          });
          await _load();
        default:
          showEgSnack(context, a.userMessage, icon: a.isNetwork ? 'i-wifi-off' : 'i-alert', error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final top = EgTopBar(title: 'Hapus akun', onBack: _back);
    final p = _p;
    if (p == null) {
      return EgPage(top: top, children: [
        _loadErr == null
            ? const LoadingBody()
            : Padding(
                padding: const EdgeInsets.only(top: EgSpace.s6),
                child: ErrorBody(message: _loadErr!.userMessage, onRetry: _load)),
      ]);
    }
    if (!p.canDeactivate) return _held(top, p);
    return _stage == _Stage.warn ? _warn(top, p) : _verify(top);
  }

  Widget _held(Widget top, DeactivationPreviewResponseData p) => EgPage(
        top: top,
        children: [
          const SizedBox(height: EgSpace.s4),
          const StatusArt(icon: 'i-clock', tone: ArtTone.wait),
          const SizedBox(height: 28),
          Semantics(
              header: true,
              child: Text('Selesaikan penukaran dulu', textAlign: TextAlign.center, style: EgText.head20)),
          Lede.text(
              'Masih ada ${p.activeRedemptionsCount} penukaran yang sedang berjalan. Akun bisa dihapus setelah '
              'penukaran selesai atau ditolak.',
              center: true),
        ],
        footer: [
          EgButton('Lihat penukaran', onPressed: () => context.go('/reward?tab=penukaran')),
          EgButton.text('Kembali', expand: true, onPressed: _back),
        ],
      );

  Widget _warn(Widget top, DeactivationPreviewResponseData p) {
    final pts = [
      if (p.availablePoints > 0) '${fmtPts(p.availablePoints)} poin siap ditukar',
      if (p.pendingPoints > 0) '${fmtPts(p.pendingPoints)} poin tertunda',
    ];
    return EgPage(
      top: top,
      children: [
        const SizedBox(height: EgSpace.s2),
        Semantics(header: true, child: Text('Sebelum menghapus akun', style: EgText.head)),
        Lede.text('Baca dulu apa yang terjadi pada poin dan data Anda.'),
        const SizedBox(height: EgSpace.s5),
        Surface(
          child: Column(children: [
            _Effect(
              icon: 'i-alert',
              first: true,
              text: pts.isEmpty
                  ? 'Akun ini belum punya poin. Poin dari pembelian berikutnya tidak akan dicatat lagi.'
                  : '${pts.join(' dan ')} hangus dan tidak bisa dikembalikan.',
            ),
            _Effect(
              icon: 'i-link',
              text: p.linkedAccountsCount > 0
                  ? '${p.linkedAccountsCount} akun pelanggan dilepas. Pembelian berikutnya tidak lagi menjadi poin.'
                  : 'Pengajuan akun pelanggan yang masih diperiksa dibatalkan.',
            ),
            const _Effect(
              icon: 'i-shield',
              text: 'Riwayat transaksi tetap disimpan Egafood tanpa nama dan nomor HP Anda, untuk keperluan pembukuan.',
            ),
          ]),
        ),
        const SizedBox(height: EgSpace.s4),
        MergeSemantics(
          child: InkWell(
            borderRadius: BorderRadius.circular(EgRadius.md),
            onTap: () => setState(() {
              _ack = !_ack;
              _ackErr = false;
            }),
            child: Semantics(
              checked: _ack,
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: EgSpace.s2, horizontal: EgSpace.s1),
                child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Padding(padding: const EdgeInsets.only(top: 1), child: CheckMark(on: _ack, error: _ackErr)),
                  const SizedBox(width: EgSpace.s3),
                  Expanded(
                    child: Text('Saya mengerti poin saya akan hangus dan tidak bisa dikembalikan.',
                        style: inter(500, 14, 20, color: EgColors.text)),
                  ),
                ]),
              ),
            ),
          ),
        ),
        if (_ackErr)
          const Padding(
            padding: EdgeInsets.only(top: EgSpace.s1),
            child: HintLine('Centang pernyataan di atas untuk melanjutkan.', error: true),
          ),
      ],
      footer: [
        EgButton('Lanjutkan', onPressed: _continue),
        EgButton.text('Batal', expand: true, onPressed: _back),
      ],
    );
  }

  Widget _verify(Widget top) {
    final sent = _otp != null;
    final wait = sent ? _otp!.resendAvailableAt.difference(DateTime.now()) : Duration.zero;
    final canResend = wait.inSeconds <= 0;
    return EgPage(
      top: top,
      children: [
        const SizedBox(height: EgSpace.s2),
        Semantics(header: true, child: Text('Verifikasi penghapusan', style: EgText.head)),
        Lede.text(sent
            ? 'Masukkan kode yang dikirim ke ${fmtPhone(_sentTo!)}. Setelah kode benar, akun langsung dihapus.'
            : 'Ketik nomor HP akun ini${_masked == null ? '' : ' (${fmtPhone(_masked!)})'}. Kami akan mengirim kode '
                'verifikasi ke nomor tersebut.'),
        const SizedBox(height: EgSpace.s6),
        if (!sent)
          EgField(
            label: 'Nomor HP akun ini',
            error: _phoneErr,
            child: EgInput(
              controller: _phone,
              focusNode: _fPhone,
              prefixText: '+62',
              hint: '812 3456 7890',
              error: _phoneErr != null,
              number: true,
              keyboardType: TextInputType.phone,
              inputFormatters: [FilteringTextInputFormatter.allow(RegExp(r'[0-9 ]'))],
              maxLength: 16,
              textInputAction: TextInputAction.done,
              onSubmitted: (_) => _send(),
            ),
          )
        else ...[
          OtpBoxes(
            controller: _code,
            focusNode: _fCode,
            length: _codeLength,
            error: _codeErr != null && !_expired,
            dim: _expired,
            enabled: !_expired && !_busy,
            onChanged: (_) {
              if (_codeErr != null) setState(() => _codeErr = null);
            },
          ),
          if (_expired)
            const Padding(
                padding: EdgeInsets.only(top: EgSpace.s2), child: HintLine('Kode sudah tidak berlaku. Minta kode baru.', error: true))
          else if (_codeErr != null)
            Padding(padding: const EdgeInsets.only(top: EgSpace.s2), child: HintLine(_codeErr!, error: true)),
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
                    kind: EgButtonKind.tonal, medium: true, icon: 'i-refresh', busy: _sending, onPressed: _send),
              ),
            ),
        ],
      ],
      footer: [
        if (!sent)
          EgButton('Kirim kode verifikasi', busy: _sending, onPressed: _send)
        else
          EgButton('Hapus akun', busy: _busy, onPressed: _expired ? null : _delete),
        EgButton.text('Batal', expand: true, onPressed: _busy ? null : _back),
      ],
    );
  }
}

class _Effect extends StatelessWidget {
  const _Effect({required this.icon, required this.text, this.first = false});
  final String icon;
  final String text;
  final bool first;
  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s4, EgSpace.s3),
        decoration: first ? null : const BoxDecoration(border: Border(top: BorderSide(color: EgColors.line))),
        child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Padding(padding: const EdgeInsets.only(top: 1), child: EgIcon(icon, size: 20, color: EgColors.primary)),
          const SizedBox(width: EgSpace.s3),
          Expanded(child: Text(text, style: inter(400, 14, 20, color: EgColors.text))),
        ]),
      );
}
