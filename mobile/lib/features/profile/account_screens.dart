// Layar pelengkap Profil (dokumen 46): Data profil (M-23b), Keamanan & akun (bagian M-25), Bantuan (M-26), dan
// Syarat & Ketentuan (M-27). Data profil dari GET /membership/profile, perangkat dari GET/DELETE /auth/devices.
// Teks resmi S&K (CL-6), kontak layanan (L-9), PIN, dan hapus akun (L-10) menunggu keputusan bisnis; layar menulis
// keadaannya apa adanya, tanpa isi karangan.
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/config.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../home/home_screen.dart' show categoryLabel;

void _back(BuildContext context) => context.canPop() ? context.pop() : context.go('/profil');

Widget _section(String text) => Padding(
      padding: const EdgeInsets.fromLTRB(EgSpace.s1, EgSpace.s4, 0, EgSpace.s2),
      child: Semantics(header: true, child: Text(text.toUpperCase(), style: EgText.over)),
    );

class _Kv extends StatelessWidget {
  const _Kv(this.label, this.value, {this.first = false});
  final String label;
  final String? value;
  final bool first;
  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
        decoration: first ? null : const BoxDecoration(border: Border(top: BorderSide(color: EgColors.line))),
        child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
          SizedBox(width: 120, child: Text(label, style: inter(400, 13, 18, color: EgColors.text2))),
          Expanded(
            child: Text((value == null || value!.isEmpty) ? '–' : value!,
                style: inter(600, 14, 20, color: EgColors.text).copyWith(fontFeatures: tabular)),
          ),
        ]),
      );
}

// ---------------- M-23b Data profil ----------------

class ProfileDataScreen extends ConsumerStatefulWidget {
  const ProfileDataScreen({super.key});
  @override
  ConsumerState<ProfileDataScreen> createState() => _ProfileDataScreenState();
}

class _ProfileDataScreenState extends ConsumerState<ProfileDataScreen> {
  ApiException? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final r = await ref.read(memberApiProvider).getProfile();
      ref.read(sessionProvider.notifier).setMember(r.data);
    } catch (e) {
      if (mounted) setState(() => _error = ApiException.from(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final m = ref.watch(sessionProvider).member;
    final top = EgTopBar(title: 'Data profil', onBack: () => _back(context));
    if (m == null) {
      return EgPage(top: top, children: [
        _error == null ? const LoadingBody() : ErrorBody(message: _error!.userMessage, onRetry: _load),
      ]);
    }
    return EgPage(top: top, children: [
      _section('Akun'),
      Surface(
        child: Column(children: [
          _Kv('ID member', m.membershipNumber, first: true),
          _Kv('Nama', m.name),
          _Kv('Nomor HP', m.phoneMasked),
          _Kv('Email', m.email),
          _Kv('Kategori', categoryLabel(m.category)),
          _Kv('Bergabung', fmtDate(m.joinedAt.toLocal())),
        ]),
      ),
      _section('Usaha'),
      Surface(
        child: Column(children: [
          _Kv('Nama usaha', m.companyName, first: true),
          _Kv('Nama PIC', m.picName),
          _Kv('Alamat', m.address),
          _Kv('Area distribusi', m.distributionArea),
        ]),
      ),
      const InfoNote('Nomor HP dipakai untuk masuk dan mencocokkan akun pelanggan. Perubahan data profil dari aplikasi '
          'menunggu keputusan alurnya; untuk sementara hubungi layanan member lewat Bantuan.', icon: 'i-info'),
      const SizedBox(height: EgSpace.s3),
      EgButton.secondary('Buka Bantuan', icon: 'i-headset', onPressed: () => context.push('/bantuan')),
    ]);
  }
}

// ---------------- Keamanan & akun ----------------

final devicesProvider = FutureProvider.autoDispose<List<ListDevicesResponseDataItem>>((ref) async {
  return (await ref.watch(memberApiProvider).listDevices()).data;
});

class SecurityScreen extends ConsumerStatefulWidget {
  const SecurityScreen({super.key});
  @override
  ConsumerState<SecurityScreen> createState() => _SecurityScreenState();
}

class _SecurityScreenState extends ConsumerState<SecurityScreen> {
  String? _busy;

  Future<void> _revoke(ListDevicesResponseDataItem d) async {
    final ok = await showEgDialog<bool>(
      context,
      icon: 'i-logout',
      title: 'Keluarkan perangkat ini?',
      body: 'Perangkat itu harus masuk lagi dengan nomor HP dan kode verifikasi.',
      actions: const [('Batal', false), ('Keluarkan', true)],
    );
    if (ok != true || !mounted) return;
    setState(() => _busy = d.deviceId);
    try {
      await ref.read(memberApiProvider).revokeDevice(d.deviceId);
      ref.invalidate(devicesProvider);
      if (mounted) showEgSnack(context, 'Perangkat dikeluarkan', icon: 'i-check');
    } catch (e) {
      if (!mounted) return;
      final x = ApiException.from(e);
      showEgSnack(context, x.userMessage, error: true, icon: x.isNetwork ? 'i-wifi-off' : 'i-alert');
    } finally {
      if (mounted) setState(() => _busy = null);
    }
  }

  @override
  Widget build(BuildContext context) {
    final devices = ref.watch(devicesProvider);
    return EgPage(top: EgTopBar(title: 'Keamanan & akun', onBack: () => _back(context)), children: [
      _section('Perangkat yang masuk'),
      devices.when(
        loading: () => const LoadingBody(),
        error: (e, _) => ErrorBody(message: ApiException.from(e).userMessage, onRetry: () => ref.invalidate(devicesProvider)),
        data: (l) => Surface(
          child: Column(children: [
            for (var i = 0; i < l.length; i++) ...[
              if (i > 0) const Divider(height: 1, indent: 68, color: EgColors.line),
              Padding(
                padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s2, EgSpace.s3),
                child: Row(children: [
                  const LeadIcon('i-lock'),
                  const SizedBox(width: EgSpace.s3),
                  Expanded(
                    child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                      Text(
                          [
                            l[i].platform == ListDevicesResponseDataItemPlatform.android ? 'Android' : 'Perangkat lain',
                            if (l[i].appVersion != null) 'versi ${l[i].appVersion}',
                          ].join(' · '),
                          style: inter(600, 14, 20, color: EgColors.text)),
                      Text(
                          l[i].isCurrent
                              ? 'Perangkat ini'
                              : l[i].lastSeenAt == null
                                  ? 'Belum pernah aktif'
                                  : 'Terakhir aktif ${fmtDateTime(l[i].lastSeenAt!.toLocal())}',
                          style: inter(400, 12, 16, color: EgColors.text2)),
                    ]),
                  ),
                  if (l[i].isCurrent)
                    const StatusChip('Aktif', tone: Tone.ok, icon: 'i-check-circle')
                  else
                    EgButton.text('Keluarkan',
                        busy: _busy == l[i].deviceId, onPressed: _busy == null ? () => _revoke(l[i]) : null),
                ]),
              ),
            ],
          ]),
        ),
      ),
      const InfoNote('Keluarkan perangkat yang tidak Anda kenal. Akun hanya bisa dibuka dengan kode verifikasi yang '
          'dikirim ke nomor HP Anda.'),
      _section('Akun'),
      Surface(
        child: Column(children: [
          _Kv('PIN aplikasi', 'Belum tersedia', first: true),
          _Kv('Hapus akun', 'Belum tersedia'),
        ]),
      ),
      const InfoNote('PIN aplikasi dan penghapusan akun dari aplikasi menunggu keputusan aturannya. Untuk menghapus '
          'akun, hubungi layanan member lewat Bantuan.', icon: 'i-info'),
    ]);
  }
}

// ---------------- M-26 Bantuan ----------------

const _faq = <(String, String)>[
  (
    'Bagaimana poin saya dihitung?',
    'Poin dihitung otomatis dari Delivery Order akun pelanggan yang sudah terhubung ke akun Anda, sesuai aturan program '
        'yang berlaku. Rincian perhitungan setiap transaksi ada di halaman detail transaksi.'
  ),
  (
    'Kenapa poin saya masih pending?',
    'Poin masuk sebagai pending dan baru siap ditukar setelah syarat aktivasi program terpenuhi, misalnya faktur '
        'transaksinya sudah terbit. Statusnya terlihat di detail transaksi.'
  ),
  (
    'Kenapa ada transaksi saya yang tidak muncul?',
    'Transaksi muncul setelah akun pelanggan Anda terhubung dan data dari sistem penjualan tersinkron. Pastikan akun '
        'pelanggan Anda sudah berstatus Terhubung di menu Profil.'
  ),
  (
    'Bagaimana cara menukar poin?',
    'Buka tab Reward, pilih hadiah, lalu ajukan penukaran. Poin dipotong saat diajukan dan dikembalikan bila '
        'penukaran ditolak atau dibatalkan.'
  ),
  (
    'Kenapa pengajuan akun pelanggan saya belum disetujui?',
    'Pengajuan diperiksa admin. Bila admin meminta dokumen tambahan, Anda mendapat notifikasi dan bisa mengirim '
        'foto dari halaman status pengajuan.'
  ),
];

class HelpScreen extends StatelessWidget {
  const HelpScreen({super.key, this.transaction});

  /// Nomor transaksi bila dibuka dari "Tanya soal transaksi ini".
  final String? transaction;

  @override
  Widget build(BuildContext context) {
    final contact = AppConfig.supportContact;
    return EgPage(top: EgTopBar(title: 'Bantuan', onBack: () => context.canPop() ? context.pop() : context.go('/profil')), children: [
      if (transaction != null) ...[
        const SizedBox(height: EgSpace.s2),
        Surface(
          padding: const EdgeInsets.all(EgSpace.s4),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('Pertanyaan tentang transaksi', style: EgText.title),
            const SizedBox(height: EgSpace.s1),
            Row(children: [
              Expanded(child: Text(transaction!, style: inter(600, 15, 20, color: EgColors.text).copyWith(fontFeatures: tabular))),
              EgIconButton('i-copy', label: 'Salin nomor transaksi', onPressed: () {
                Clipboard.setData(ClipboardData(text: transaction!));
                showEgSnack(context, 'Nomor transaksi disalin', icon: 'i-check');
              }),
            ]),
            Text('Sebutkan nomor ini saat menghubungi layanan member supaya transaksi Anda cepat ditemukan.', style: EgText.cap),
          ]),
        ),
      ],
      _section('Hubungi kami'),
      Surface(
        padding: const EdgeInsets.all(EgSpace.s4),
        child: contact.isEmpty
            ? Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
                const LeadIcon('i-headset'),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text('Kontak layanan member menyusul', style: inter(600, 14, 20, color: EgColors.text)),
                    Text('Saluran dan jam layanan sedang ditetapkan. Sementara itu, lihat pertanyaan umum di bawah.',
                        style: inter(400, 12, 18, color: EgColors.text2)),
                  ]),
                ),
              ])
            : Row(children: [
                const LeadIcon('i-headset'),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text(contact, style: inter(600, 14, 20, color: EgColors.text)),
                    if (AppConfig.supportHours.isNotEmpty)
                      Text(AppConfig.supportHours, style: inter(400, 12, 16, color: EgColors.text2)),
                  ]),
                ),
                EgIconButton('i-copy', label: 'Salin kontak', onPressed: () {
                  Clipboard.setData(ClipboardData(text: contact));
                  showEgSnack(context, 'Kontak disalin', icon: 'i-check');
                }),
              ]),
      ),
      _section('Pertanyaan umum'),
      Surface(
        child: Column(children: [
          for (var i = 0; i < _faq.length; i++) ...[
            if (i > 0) const Divider(height: 1, color: EgColors.line),
            Theme(
              data: Theme.of(context).copyWith(dividerColor: Colors.transparent),
              child: ExpansionTile(
                tilePadding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
                childrenPadding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s4, EgSpace.s4),
                expandedAlignment: Alignment.centerLeft,
                iconColor: EgColors.primary,
                collapsedIconColor: EgColors.iconMuted,
                title: Text(_faq[i].$1, style: inter(600, 14, 20, color: EgColors.text)),
                children: [Text(_faq[i].$2, style: EgText.lede)],
              ),
            ),
          ],
        ]),
      ),
      const SizedBox(height: EgSpace.s4),
      EgButton.secondary('Syarat & Ketentuan', icon: 'i-doc', onPressed: () => context.push('/syarat')),
    ]);
  }
}

// ---------------- M-27 Syarat & Ketentuan ----------------

class TermsScreen extends StatelessWidget {
  const TermsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EgPage(top: EgTopBar(title: 'Syarat & Ketentuan', onBack: () => context.canPop() ? context.pop() : context.go('/profil')), children: [
      const SizedBox(height: EgSpace.s2),
      Surface(
        child: Column(children: [
          _Kv('Syarat & Ketentuan', AppConfig.tncVersion.isEmpty ? null : 'Versi ${AppConfig.tncVersion}', first: true),
          _Kv('Kebijakan Privasi', AppConfig.privacyVersion.isEmpty ? null : 'Versi ${AppConfig.privacyVersion}'),
        ]),
      ),
      const SizedBox(height: EgSpace.s3),
      const AlertBox('Teks resmi Syarat & Ketentuan dan Kebijakan Privasi sedang disiapkan dan akan tampil di halaman ini. '
          'Versi yang Anda setujui saat mendaftar tercatat di akun Anda.', title: 'Teks resmi menyusul'),
    ]);
  }
}
