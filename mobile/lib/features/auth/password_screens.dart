// V-2 (dokumen 48 §12): masuk dengan nomor HP + kata sandi tanpa OTP; sesi tersimpan di perangkat sampai member
// keluar. Lupa kata sandi: nomor HP → OTP → kata sandi baru (layar ini), lalu langsung masuk.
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
import 'phone_screen.dart';

/// Kolom kata sandi dengan tombol tampilkan/sembunyikan.
class PasswordField extends StatefulWidget {
  const PasswordField({
    super.key,
    required this.label,
    required this.controller,
    this.focusNode,
    this.error,
    this.hint,
    this.newPassword = false,
    this.textInputAction = TextInputAction.next,
    this.onSubmitted,
    this.onChanged,
  });
  final String label;
  final TextEditingController controller;
  final FocusNode? focusNode;
  final String? error;
  final String? hint;
  final bool newPassword;
  final TextInputAction textInputAction;
  final ValueChanged<String>? onSubmitted;
  final ValueChanged<String>? onChanged;

  @override
  State<PasswordField> createState() => _PasswordFieldState();
}

class _PasswordFieldState extends State<PasswordField> {
  bool _show = false;

  @override
  Widget build(BuildContext context) {
    return EgField(
      label: widget.label,
      error: widget.error,
      hint: widget.hint,
      child: EgInput(
        controller: widget.controller,
        focusNode: widget.focusNode,
        error: widget.error != null,
        obscureText: !_show,
        maxLength: RegisterRequest.passwordMaxLength,
        keyboardType: TextInputType.visiblePassword,
        autofillHints: [widget.newPassword ? AutofillHints.newPassword : AutofillHints.password],
        textInputAction: widget.textInputAction,
        onSubmitted: widget.onSubmitted,
        onChanged: widget.onChanged,
        // Ikon mata (dokumen 51 KM-5); label untuk pembaca layar tetap menyebut aksinya.
        suffix: Tooltip(
          message: _show ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi',
          child: EgIconButton(_show ? 'i-eye-off' : 'i-eye',
              label: _show ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi',
              onPressed: () => setState(() => _show = !_show)),
        ),
      ),
    );
  }
}

/// Aturan kata sandi baru (kontrak: 8–200 karakter, tanpa aturan komposisi).
String? newPasswordError(String pw) {
  if (pw.isEmpty) return 'Buat kata sandi';
  if (pw.runes.length < RegisterRequest.passwordMinLength) {
    return 'Kata sandi minimal ${RegisterRequest.passwordMinLength} karakter';
  }
  if (pw.trim().isEmpty) return 'Kata sandi tidak boleh hanya spasi';
  return null;
}

const newPasswordHint = 'Minimal ${RegisterRequest.passwordMinLength} karakter. Jangan pakai tanggal lahir atau nomor HP.';

Future<void> showBlockedDialog(BuildContext context, WidgetRef ref) async {
  ref.read(authFlowProvider.notifier).reset();
  await showEgDialog<void>(context,
      icon: 'i-lock',
      center: true,
      dismissible: false,
      title: 'Akun tidak dapat digunakan',
      body: 'Akun dengan nomor ini sedang dinonaktifkan oleh Egafood. Hubungi tim kami untuk informasi lebih lanjut.',
      actions: [('Tutup', null)]);
  if (context.mounted) context.go('/masuk');
}

/// M-03 Masuk: nomor HP + kata sandi.
class LoginScreen extends ConsumerStatefulWidget {
  const LoginScreen({super.key});
  @override
  ConsumerState<LoginScreen> createState() => _LoginState();
}

class _LoginState extends ConsumerState<LoginScreen> {
  final _phone = TextEditingController();
  final _pw = TextEditingController();
  final _fPhone = FocusNode();
  final _fPw = FocusNode();
  String? _phoneErr;
  String? _pwErr;
  String? _err;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    final prev = ref.read(authFlowProvider).phoneE164;
    if (prev != null && prev.startsWith('+62')) _phone.text = prev.substring(3);
  }

  @override
  void dispose() {
    _phone.dispose();
    _pw.dispose();
    _fPhone.dispose();
    _fPw.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final d = nationalDigits(_phone.text);
    setState(() {
      _phoneErr = phoneError(d);
      _pwErr = _pw.text.isEmpty ? 'Masukkan kata sandi' : null;
      _err = null;
    });
    if (_phoneErr != null) return _fPhone.requestFocus();
    if (_pwErr != null) return _fPw.requestFocus();
    final s = ref.read(sessionProvider.notifier);
    setState(() => _busy = true);
    try {
      final r = await ref.read(publicApiProvider).login(LoginRequest(phoneE164: '+62$d', password: _pw.text, device: await s.device()));
      TextInput.finishAutofillContext();
      await s.signIn(r.data);
      ref.read(authFlowProvider.notifier).reset();
      if (mounted) context.go('/beranda');
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      switch (a.code) {
        case ErrorCode.authInvalid:
        case ErrorCode.validationFailed:
          setState(() => _err = 'Nomor HP atau kata sandi salah.');
          _pw.clear();
          _fPw.requestFocus();
        case ErrorCode.rateLimited:
          final w = a.retryAfter;
          setState(() => _err = w == null
              ? 'Terlalu banyak percobaan. Coba lagi beberapa saat lagi.'
              : 'Terlalu banyak percobaan. Coba lagi dalam ${fmtCountdown(w)}, atau pakai Lupa kata sandi.');
        case ErrorCode.accountBlocked:
          await showBlockedDialog(context, ref);
        default:
          showEgSnack(context, a.userMessage, icon: a.isNetwork ? 'i-wifi-off' : 'i-alert', error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return EgPage(
      topPadding: EgSpace.s6,
      children: [
        const Align(alignment: Alignment.centerLeft, child: Lockup()),
        const SizedBox(height: 40),
        Semantics(header: true, child: Text('Masuk', style: EgText.head)),
        Lede.text('Masuk dengan nomor HP dan kata sandi akun Anda. Cukup sekali; Anda tetap masuk sampai memilih Keluar.'),
        const SizedBox(height: EgSpace.s6),
        AutofillGroup(
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
            EgField(
              label: 'Nomor HP',
              error: _phoneErr,
              child: EgInput(
                controller: _phone,
                focusNode: _fPhone,
                prefixText: '+62',
                hint: '812 3456 7890',
                error: _phoneErr != null,
                number: true,
                keyboardType: TextInputType.phone,
                autofillHints: const [AutofillHints.telephoneNumberNational, AutofillHints.username],
                inputFormatters: [FilteringTextInputFormatter.allow(RegExp(r'[0-9 ]'))],
                maxLength: 16,
                textInputAction: TextInputAction.next,
                onSubmitted: (_) => _fPw.requestFocus(),
                onChanged: (_) {
                  if (_phoneErr != null || _err != null) setState(() => _phoneErr = _err = null);
                },
              ),
            ),
            const SizedBox(height: EgSpace.s4),
            PasswordField(
              label: 'Kata sandi',
              controller: _pw,
              focusNode: _fPw,
              error: _pwErr,
              textInputAction: TextInputAction.done,
              onSubmitted: (_) => _submit(),
              onChanged: (_) {
                if (_pwErr != null || _err != null) setState(() => _pwErr = _err = null);
              },
            ),
          ]),
        ),
        if (_err != null) Padding(padding: const EdgeInsets.only(top: EgSpace.s3), child: HintLine(_err!, error: true)),
        Align(
          alignment: Alignment.centerRight,
          child: Padding(
            padding: const EdgeInsets.only(top: EgSpace.s2),
            child: SizedBox(height: 40, child: EgButton.text('Lupa kata sandi?', onPressed: () => context.push('/lupa-sandi'))),
          ),
        ),
      ],
      footer: [
        EgButton('Masuk', busy: _busy, onPressed: _submit),
        EgButton.text('Belum punya akun? Daftar', expand: true, onPressed: () => context.push('/daftar')),
      ],
    );
  }
}

/// Lupa kata sandi · buat kata sandi baru (setelah OTP benar).
class NewPasswordScreen extends ConsumerStatefulWidget {
  const NewPasswordScreen({super.key});
  @override
  ConsumerState<NewPasswordScreen> createState() => _NewPasswordState();
}

class _NewPasswordState extends ConsumerState<NewPasswordScreen> {
  final _pw = TextEditingController();
  final _pw2 = TextEditingController();
  final _f2 = FocusNode();
  String? _err;
  String? _err2;
  bool _busy = false;

  @override
  void dispose() {
    _pw.dispose();
    _pw2.dispose();
    _f2.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    setState(() {
      _err = newPasswordError(_pw.text);
      _err2 = _err == null && _pw.text != _pw2.text ? 'Kedua kata sandi tidak sama' : null;
    });
    if (_err != null || _err2 != null) return;
    final token = ref.read(authFlowProvider).otpToken;
    if (token == null) return;
    final s = ref.read(sessionProvider.notifier);
    setState(() => _busy = true);
    try {
      final r = await ref
          .read(publicApiProvider)
          .resetPassword(ResetPasswordRequest(otpToken: token, password: _pw.text, device: await s.device()));
      TextInput.finishAutofillContext();
      await s.signIn(r.data);
      ref.read(authFlowProvider.notifier).reset();
      if (!mounted) return;
      context.go('/beranda');
      showEgSnack(context, 'Kata sandi baru tersimpan. Perangkat lain sudah dikeluarkan.', icon: 'i-check-circle');
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      switch (a.code) {
        case ErrorCode.validationFailed:
          setState(() => _err = 'Kata sandi tidak valid. $newPasswordHint');
        case ErrorCode.otpTokenInvalid:
          await showEgDialog<void>(context,
              icon: 'i-clock',
              title: 'Verifikasi perlu diulang',
              body: 'Waktu verifikasi sudah habis. Masukkan nomor HP dan kode verifikasi lagi.',
              actions: [('Ulangi', null)]);
          ref.read(authFlowProvider.notifier).reset();
          if (mounted) context.go('/lupa-sandi');
        case ErrorCode.accountBlocked:
          await showBlockedDialog(context, ref);
        default:
          showEgSnack(context, a.userMessage, icon: a.isNetwork ? 'i-wifi-off' : 'i-alert', error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (ref.watch(authFlowProvider).otpToken == null && ref.read(sessionProvider).status != SessionStatus.signedIn) {
      WidgetsBinding.instance.addPostFrameCallback((_) => context.go('/lupa-sandi'));
    }
    return EgPage(
      top: EgTopBar(onBack: () => context.go('/masuk')),
      children: [
        const SizedBox(height: EgSpace.s2),
        Semantics(header: true, child: Text('Buat kata sandi baru', style: EgText.head)),
        Lede.text('Nomor HP Anda sudah terverifikasi. Setelah disimpan, perangkat lain yang masih masuk akan dikeluarkan.'),
        const SizedBox(height: EgSpace.s6),
        AutofillGroup(
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
            PasswordField(
              label: 'Kata sandi baru',
              controller: _pw,
              error: _err,
              hint: newPasswordHint,
              newPassword: true,
              onSubmitted: (_) => _f2.requestFocus(),
              onChanged: (_) {
                if (_err != null) setState(() => _err = null);
              },
            ),
            const SizedBox(height: EgSpace.s4),
            PasswordField(
              label: 'Ulangi kata sandi',
              controller: _pw2,
              focusNode: _f2,
              error: _err2,
              newPassword: true,
              textInputAction: TextInputAction.done,
              onSubmitted: (_) => _submit(),
              onChanged: (_) {
                if (_err2 != null) setState(() => _err2 = null);
              },
            ),
          ]),
        ),
      ],
      footer: [EgButton('Simpan dan masuk', busy: _busy, onPressed: _submit)],
    );
  }
}
