// M-06 Lengkapi profil. V3-1 (dokumen 48 §8): member tidak memilih kategori (layar M-05 dihapus); akun baru
// berkategori Customer sampai ditetapkan admin. Kolom: Nama lengkap (wajib), Nama usaha/toko (opsional), Alamat (wajib),
// kata sandi (V-2, dipakai untuk masuk berikutnya tanpa OTP).
import 'package:flutter/gestures.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/config.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import 'auth_flow.dart';
import 'password_screens.dart';

void _guard(BuildContext context, WidgetRef ref) {
  // Setelah akun dibuat, sesi sudah masuk dan alur direset; jangan dialihkan ke M-03.
  if (ref.read(sessionProvider).status == SessionStatus.signedIn) return;
  if (ref.read(authFlowProvider).otpToken == null) {
    WidgetsBinding.instance.addPostFrameCallback((_) => context.go('/daftar'));
  }
}

class _Spec {
  const _Spec(this.key, this.label, {this.required = true, this.area = false, required this.max, this.hint});
  final String key;
  final String label;
  final bool required;
  final bool area;
  final int max;
  final String? hint;
}

const _fields = [
  _Spec('name', 'Nama lengkap', max: RegisterRequest.nameMaxLength),
  _Spec('company_name', 'Nama usaha / toko', required: false, max: RegisterRequest.companyNameMaxLength,
      hint: 'Isi bila Anda membeli atas nama usaha'),
  _Spec('address', 'Alamat', area: true, max: RegisterRequest.addressMaxLength),
];

class ProfileScreen extends ConsumerStatefulWidget {
  const ProfileScreen({super.key});
  @override
  ConsumerState<ProfileScreen> createState() => _ProfileState();
}

class _ProfileState extends ConsumerState<ProfileScreen> {
  final _c = <String, TextEditingController>{};
  final _f = <String, FocusNode>{};
  final _keys = <String, GlobalKey>{};
  final _err = <String, String>{};
  final _pw = TextEditingController();
  final _pw2 = TextEditingController();
  final _pwKey = GlobalKey();
  final _fPw = FocusNode();
  String? _pwErr;
  String? _pw2Err;
  bool _agree = false;
  bool _agreeErr = false;
  bool _busy = false;
  late final TapGestureRecognizer _tncTap = TapGestureRecognizer()..onTap = () => context.push('/syarat');
  late final TapGestureRecognizer _privacyTap = TapGestureRecognizer()..onTap = () => context.push('/syarat?tab=privacy');

  TextEditingController _ctl(String k) => _c.putIfAbsent(k, TextEditingController.new);
  FocusNode _node(String k) => _f.putIfAbsent(k, FocusNode.new);
  GlobalKey _key(String k) => _keys.putIfAbsent(k, GlobalKey.new);

  @override
  void dispose() {
    for (final c in _c.values) {
      c.dispose();
    }
    for (final f in _f.values) {
      f.dispose();
    }
    _pw.dispose();
    _pw2.dispose();
    _fPw.dispose();
    _tncTap.dispose();
    _privacyTap.dispose();
    super.dispose();
  }

  String? _check(_Spec s) {
    final v = _ctl(s.key).text.trim();
    if (v.isEmpty) return s.required ? '${s.label} wajib diisi' : null;
    if (s.key == 'name' && v.length < RegisterRequest.nameMinLength) {
      return '${s.label} minimal ${RegisterRequest.nameMinLength} huruf';
    }
    if (v.length > s.max) return '${s.label} maksimal ${s.max} karakter';
    return null;
  }

  Future<void> _submit() async {
    const specs = _fields;
    setState(() {
      _err.clear();
      for (final s in specs) {
        final e = _check(s);
        if (e != null) _err[s.key] = e;
      }
      _pwErr = newPasswordError(_pw.text);
      _pw2Err = _pwErr == null && _pw.text != _pw2.text ? 'Kedua kata sandi tidak sama' : null;
      _agreeErr = !_agree;
    });
    if (_err.isEmpty && (_pwErr != null || _pw2Err != null)) {
      final ctx = _pwKey.currentContext;
      if (ctx != null) await Scrollable.ensureVisible(ctx, duration: const Duration(milliseconds: 200), alignment: .1);
      if (_pwErr != null) _fPw.requestFocus();
      return;
    }
    if (_err.isNotEmpty || !_agree) {
      // Fokus dan gulir ke kolom galat pertama (hi-fi M-06 · error validasi).
      final first = specs.firstWhere((s) => _err.containsKey(s.key), orElse: () => specs.last);
      if (_err.containsKey(first.key)) {
        final ctx = _key(first.key).currentContext;
        if (ctx != null) await Scrollable.ensureVisible(ctx, duration: const Duration(milliseconds: 200), alignment: .1);
        _node(first.key).requestFocus();
      }
      return;
    }
    if (!AppConfig.consentReady) {
      showEgSnack(context, 'Aplikasi belum dikonfigurasi lengkap. Hubungi tim Egafood.', icon: 'i-alert', error: true);
      return;
    }
    String? v(String k) {
      final t = _c[k]?.text.trim();
      return t == null || t.isEmpty ? null : t;
    }

    final flow = ref.read(authFlowProvider);
    final s = ref.read(sessionProvider.notifier);
    setState(() => _busy = true);
    try {
      final r = await ref.read(publicApiProvider).register(RegisterRequest(
            otpToken: flow.otpToken!,
            device: await s.device(),
            name: v('name')!,
            password: _pw.text,
            companyName: v('company_name'),
            address: v('address'),
            consents: RegisterRequestConsents(
                tncVersion: AppConfig.tncVersion, privacyVersion: AppConfig.privacyVersion, marketingOptIn: false),
          ));
      TextInput.finishAutofillContext();
      await s.signIn(r.data);
      ref.read(authFlowProvider.notifier).reset();
      if (mounted) context.go('/akun-pelanggan?awal=1');
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      switch (a.code) {
        case ErrorCode.validationFailed:
          final f = a.details['fields'];
          setState(() {
            if (f is Map) {
              for (final s in specs) {
                if (f[s.key] != null) _err[s.key] = '${s.label} tidak valid';
              }
              if (f['password'] != null) _pwErr = 'Kata sandi tidak valid. $newPasswordHint';
            }
          });
          if (_err.isEmpty && _pwErr == null) showEgSnack(context, 'Periksa kembali data Anda.', icon: 'i-alert', error: true);
        case ErrorCode.otpTokenInvalid:
        case ErrorCode.phoneAlreadyRegistered:
          await showEgDialog<void>(context,
              icon: 'i-clock',
              title: a.code == ErrorCode.otpTokenInvalid ? 'Verifikasi perlu diulang' : 'Nomor sudah terdaftar',
              body: a.code == ErrorCode.otpTokenInvalid
                  ? 'Waktu pendaftaran sudah habis. Masukkan nomor HP dan kode verifikasi lagi; data yang Anda isi perlu diisi ulang.'
                  : 'Nomor HP ini sudah punya akun. Silakan masuk dengan nomor tersebut.',
              actions: [('Masuk lagi', null)]);
          ref.read(authFlowProvider.notifier).reset();
          if (mounted) context.go('/masuk');
        default:
          showEgSnack(context, a.userMessage, icon: a.isNetwork ? 'i-wifi-off' : 'i-alert', error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    _guard(context, ref);
    const specs = _fields;
    return EgPage(
      top: EgTopBar(onBack: () => context.go('/daftar')),
      footerStyle: FooterStyle.bar,
      children: [
        const SizedBox(height: EgSpace.s4),
        Semantics(header: true, child: Text('Lengkapi data Anda', style: EgText.head)),
        Lede.text('Data ini membantu tim Egafood mengenali akun Anda.'),
        const SizedBox(height: EgSpace.s6),
        for (final s in specs) ...[
          EgField(
            key: _key(s.key),
            label: s.label,
            optional: !s.required,
            error: _err[s.key],
            child: EgInput(
              controller: _ctl(s.key),
              focusNode: _node(s.key),
              hint: s.hint,
              error: _err.containsKey(s.key),
              maxLines: s.area ? 4 : 1,
              maxLength: s.max,
              textCapitalization: TextCapitalization.words,
              textInputAction: s.area ? TextInputAction.newline : TextInputAction.next,
              onChanged: (_) {
                if (_err.containsKey(s.key)) setState(() => _err.remove(s.key));
              },
            ),
          ),
          const SizedBox(height: EgSpace.s4),
        ],
        AutofillGroup(
          child: Column(key: _pwKey, crossAxisAlignment: CrossAxisAlignment.stretch, children: [
            PasswordField(
              label: 'Kata sandi',
              controller: _pw,
              focusNode: _fPw,
              error: _pwErr,
              hint: newPasswordHint,
              newPassword: true,
              onChanged: (_) {
                if (_pwErr != null) setState(() => _pwErr = null);
              },
            ),
            const SizedBox(height: EgSpace.s4),
            PasswordField(
              label: 'Ulangi kata sandi',
              controller: _pw2,
              error: _pw2Err,
              newPassword: true,
              textInputAction: TextInputAction.done,
              onChanged: (_) {
                if (_pw2Err != null) setState(() => _pw2Err = null);
              },
            ),
          ]),
        ),
        const SizedBox(height: EgSpace.s2),
        Semantics(
          checked: _agree,
          child: InkWell(
            onTap: () => setState(() {
              _agree = !_agree;
              if (_agree) _agreeErr = false;
            }),
            borderRadius: BorderRadius.circular(EgRadius.md),
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: EgSpace.s3),
              child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
                CheckMark(on: _agree, error: _agreeErr),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text.rich(TextSpan(style: inter(400, 14, 20, color: EgColors.text), children: [
                      const TextSpan(text: 'Saya setuju dengan '),
                      TextSpan(
                        text: 'Syarat & Ketentuan',
                        recognizer: _tncTap,
                        style: inter(600, 14, 20, color: EgColors.link).copyWith(decoration: TextDecoration.underline),
                      ),
                      const TextSpan(text: ' dan '),
                      TextSpan(
                        text: 'Kebijakan Privasi',
                        recognizer: _privacyTap,
                        style: inter(600, 14, 20, color: EgColors.link).copyWith(decoration: TextDecoration.underline),
                      ),
                      const TextSpan(text: ' Ega Vaganza.'),
                    ])),
                    if (_agreeErr) const Padding(padding: EdgeInsets.only(top: 4), child: HintLine('Centang untuk melanjutkan', error: true)),
                  ]),
                ),
              ]),
            ),
          ),
        ),
      ],
      footer: [EgButton('Buat akun', busy: _busy, onPressed: _submit)],
    );
  }
}
