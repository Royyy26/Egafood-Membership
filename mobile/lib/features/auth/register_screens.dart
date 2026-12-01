// M-05 Pilih kategori dan M-06 Lengkapi profil (tiga kategori). Pemetaan kolom ke kontrak /auth/register
// adalah usulan I4b-6 (dokumen 36): Agen = nama toko → company_name, pemilik → name; Distributor = perusahaan →
// company_name, PIC → name dan pic_name, wilayah → distribution_area; Pelanggan = nama → name. Email tidak diminta
// karena belum ada di kontrak. Kategori final tetap ditentukan admin (G-18).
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

class _Cat {
  const _Cat(this.value, this.icon, this.title, this.desc);
  final MembershipCategory value;
  final String icon;
  final String title;
  final String desc;
}

const _cats = [
  _Cat(MembershipCategory.distributor, 'i-truck', 'Distributor', 'Membeli dalam jumlah besar dan menyalurkan ke agen atau toko.'),
  _Cat(MembershipCategory.agent, 'i-store', 'Agen', 'Membeli untuk dijual kembali ke pelanggan.'),
  _Cat(MembershipCategory.customer, 'i-user', 'Pelanggan', 'Membeli Maizenaku langsung dari Egafood.'),
];

/// Nama kategori member yang sama dengan pilihan di M-05 (dipakai juga di Detail Reward, M-16).
String memberCategoryLabel(MembershipCategory c) =>
    _cats.firstWhere((x) => x.value == c, orElse: () => _Cat(c, '', c.json, '')).title;

void _guard(BuildContext context, WidgetRef ref) {
  // Setelah akun dibuat, sesi sudah masuk dan alur direset; jangan dialihkan ke M-03.
  if (ref.read(sessionProvider).status == SessionStatus.signedIn) return;
  if (ref.read(authFlowProvider).otpToken == null) {
    WidgetsBinding.instance.addPostFrameCallback((_) => context.go('/masuk'));
  }
}

class CategoryScreen extends ConsumerWidget {
  const CategoryScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    _guard(context, ref);
    final sel = ref.watch(authFlowProvider).category;
    return EgPage(
      top: Column(children: [
        EgTopBar(step: 'Langkah 1 dari 2', onBack: () => context.go('/masuk')),
        const EgStepBar(value: .5, label: 'Langkah pendaftaran 1 dari 2'),
      ]),
      children: [
        const SizedBox(height: EgSpace.s6),
        Semantics(header: true, child: Text('Anda mendaftar sebagai', style: EgText.head)),
        Lede.text('Pilih yang paling sesuai. Tim Egafood akan memastikan kategori Anda.'),
        const SizedBox(height: EgSpace.s6),
        for (final c in _cats) ...[
          PickCard(
            selected: sel == c.value,
            icon: c.icon,
            title: c.title,
            subtitle: c.desc,
            onTap: () => ref.read(authFlowProvider.notifier).category(c.value),
          ),
          const SizedBox(height: EgSpace.s3),
        ],
      ],
      footer: [
        EgButton('Lanjut', onPressed: sel == null ? null : () => context.push('/daftar/profil')),
      ],
    );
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

List<_Spec> _fields(MembershipCategory c) => switch (c) {
      MembershipCategory.agent => const [
          _Spec('company_name', 'Nama agen / toko', max: RegisterRequest.companyNameMaxLength),
          _Spec('name', 'Nama pemilik', max: RegisterRequest.nameMaxLength),
          _Spec('address', 'Alamat', area: true, max: RegisterRequest.addressMaxLength),
          _Spec('distributor_name_text', 'Distributor', required: false, max: RegisterRequest.distributorNameTextMaxLength, hint: 'Nama distributor tempat Anda membeli'),
        ],
      MembershipCategory.distributor => const [
          _Spec('company_name', 'Nama perusahaan', max: RegisterRequest.companyNameMaxLength),
          _Spec('name', 'Nama PIC', max: RegisterRequest.nameMaxLength),
          _Spec('address', 'Alamat', area: true, max: RegisterRequest.addressMaxLength),
          _Spec('distribution_area', 'Wilayah distribusi', max: RegisterRequest.distributionAreaMaxLength, hint: 'Contoh: Karawang dan Bekasi'),
        ],
      _ => const [
          _Spec('name', 'Nama lengkap', max: RegisterRequest.nameMaxLength),
          _Spec('address', 'Alamat', area: true, max: RegisterRequest.addressMaxLength),
        ],
    };

String _heading(MembershipCategory c) => switch (c) {
      MembershipCategory.agent => 'Data toko Anda',
      MembershipCategory.distributor => 'Data perusahaan Anda',
      _ => 'Data diri Anda',
    };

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
  bool _agree = false;
  bool _agreeErr = false;
  bool _busy = false;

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
    final cat = ref.read(authFlowProvider).category!;
    final specs = _fields(cat);
    setState(() {
      _err.clear();
      for (final s in specs) {
        final e = _check(s);
        if (e != null) _err[s.key] = e;
      }
      _agreeErr = !_agree;
    });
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
            category: cat,
            companyName: v('company_name'),
            picName: cat == MembershipCategory.distributor ? v('name') : null,
            address: v('address'),
            distributionArea: v('distribution_area'),
            distributorNameText: cat == MembershipCategory.agent ? v('distributor_name_text') : null,
            consents: RegisterRequestConsents(
                tncVersion: AppConfig.tncVersion, privacyVersion: AppConfig.privacyVersion, marketingOptIn: false),
          ));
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
            }
          });
          if (_err.isEmpty) showEgSnack(context, 'Periksa kembali data Anda.', icon: 'i-alert', error: true);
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
    final cat = ref.watch(authFlowProvider).category;
    if (cat == null) return const Scaffold(backgroundColor: EgColors.bg);
    final specs = _fields(cat);
    return EgPage(
      top: Column(children: [
        EgTopBar(step: 'Langkah 2 dari 2', onBack: () => context.pop()),
        const EgStepBar(value: 1, label: 'Langkah pendaftaran 2 dari 2'),
      ]),
      footerStyle: FooterStyle.bar,
      children: [
        const SizedBox(height: EgSpace.s6),
        Semantics(header: true, child: Text(_heading(cat), style: EgText.head)),
        const SizedBox(height: EgSpace.s4),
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
                      TextSpan(text: 'Syarat & Ketentuan', style: inter(600, 14, 20, color: EgColors.text)),
                      const TextSpan(text: ' dan '),
                      TextSpan(text: 'Kebijakan Privasi', style: inter(600, 14, 20, color: EgColors.text)),
                      const TextSpan(text: '.'),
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
