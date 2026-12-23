// Layar pelengkap Profil (dokumen 46): Data profil (M-23b), Keamanan & akun (bagian M-25), Bantuan (M-26), dan
// Syarat & Ketentuan (M-27). Data profil dari GET /membership/profile, perangkat dari GET/DELETE /auth/devices.
// Teks S&K dan privasi masih draf (dokumen 53), naskahnya sama dengan admin/src/lib/legal.ts; hapus akun: dokumen 49 P-4; layar menulis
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
import '../home/promotions.dart' show SupportContactCard;

void _back(BuildContext context) => context.canPop() ? context.pop() : context.go('/profil');

Widget _section(String text) => Padding(
      padding: const EdgeInsets.fromLTRB(EgSpace.s1, EgSpace.s4, 0, EgSpace.s2),
      child: Semantics(header: true, child: Text(text, style: EgText.over)),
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
          _Kv('Kategori', categoryLabel(m)),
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
      const InfoNote('Nomor HP dipakai untuk masuk dan mencocokkan akun pelanggan. Untuk mengubah data '
          'profil, hubungi layanan member lewat Bantuan.', icon: 'i-info'),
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
        loading: () => const RowSkeleton(rows: 2),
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
                          style: inter(400, 13, 18, color: EgColors.text2)),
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
      const InfoNote('Keluarkan perangkat yang tidak Anda kenal. Setelah itu, ganti kata sandi lewat '
          'Lupa kata sandi di layar Masuk.'),
      _section('Akun'),
      Surface(
        child: Column(children: [
          MergeSemantics(
            child: InkWell(
              onTap: () => context.push('/profil/hapus-akun'),
              child: Container(
                padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s3, EgSpace.s3),
                child: Row(children: [
                  Expanded(child: Text('Hapus akun', style: inter(600, 14, 20, color: EgColors.err))),
                  const EgIcon('i-chev-r', size: 20, color: EgColors.iconMuted),
                ]),
              ),
            ),
          ),
        ]),
      ),
      const InfoNote('Hapus akun membuat poin hangus dan melepas akun '
          'pelanggan; riwayat transaksi tetap disimpan tanpa data pribadi.', icon: 'i-info'),
    ]);
  }
}

// ---------------- M-26 Bantuan ----------------

const _faq = <(String, String)>[
  (
    'Bagaimana poin saya dihitung?',
    'Poin dihitung otomatis dari faktur akun pelanggan yang sudah terhubung ke akun Anda, sesuai aturan program '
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
    return EgPage(top: EgTopBar(title: 'Bantuan', onBack: () => context.canPop() ? context.pop() : context.go('/profil')), children: [
      if (transaction != null) ...[
        const SizedBox(height: EgSpace.s2),
        Surface(
          padding: const EdgeInsets.all(EgSpace.s4),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('Pertanyaan tentang transaksi', style: EgText.title),
            const SizedBox(height: EgSpace.s1),
            Row(children: [
              Expanded(child: Text(transaction!, style: inter(600, 15, 22, color: EgColors.text).copyWith(fontFeatures: tabular))),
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
      const SupportContactCard(),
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

// ---------------- M-27 Syarat & Ketentuan + Kebijakan Privasi ----------------

class _Clause {
  const _Clause(this.no, this.title, this.body);
  final String no;
  final String title;
  final String body;
}

const _tncClauses = <_Clause>[
  _Clause(
    '01',
    'Ketentuan Umum & Persetujuan',
    'Ega Vaganza adalah aplikasi program loyalitas Egafood untuk pelanggan dan mitra usahanya. Dengan mendaftar '
        'atau memakai aplikasi ini, Anda menyatakan telah membaca dan menyetujui Syarat & Ketentuan ini serta '
        'Kebijakan Privasi. Bila tidak setuju, mohon tidak mendaftar atau memakai aplikasi.',
  ),
  _Clause(
    '02',
    'Syarat Keanggotaan',
    'Anggota berusia minimal 18 tahun atau mewakili usaha yang menjadi pelanggan Egafood, dan memberikan data '
        'yang benar serta terbaru. Satu nomor HP Indonesia hanya dapat dipakai untuk satu akun Ega Vaganza. '
        'Pendaftaran tidak dipungut biaya oleh Egafood; biaya data internet mengikuti operator Anda.',
  ),
  _Clause(
    '03',
    'Keamanan Akun',
    'Jaga kerahasiaan kata sandi dan kode verifikasi (OTP). Egafood tidak pernah meminta kata sandi atau kode OTP '
        'Anda. Bila Anda mencurigai akun dipakai orang lain, keluarkan perangkat tersebut di menu Keamanan & akun, '
        'ganti kata sandi, lalu hubungi layanan member.',
  ),
  _Clause(
    '04',
    'Penghubungan & Verifikasi Akun Pelanggan',
    'Poin hanya diperoleh setelah akun pelanggan Egafood milik Anda terhubung dengan akun Ega Vaganza. Setiap '
        'pengajuan diperiksa admin, yang dapat meminta dokumen pendukung atau menolak pengajuan yang datanya tidak '
        'sesuai. Anda hanya boleh menghubungkan akun pelanggan milik Anda atau usaha yang Anda wakili secara sah.',
  ),
  _Clause(
    '05',
    'Perolehan & Tabungan Poin',
    'Poin dihitung otomatis dari faktur pembelian sah milik akun pelanggan yang berstatus Terhubung, sesuai '
        'aturan program yang berlaku pada saat itu. Nilai belanja yang belum mencapai kelipatan poin disimpan sebagai '
        'Tabungan Poin. Produk, pelanggan, dan periode yang diikutkan mengikuti ketentuan program.',
  ),
  _Clause(
    '06',
    'Status, Masa Berlaku & Koreksi Poin',
    'Poin baru dapat berstatus Tertunda dan menjadi Siap Ditukar setelah syarat program terpenuhi. Bila poin '
        'memiliki masa berlaku, tanggalnya ditampilkan pada rincian poin. Retur barang, pembatalan faktur, atau '
        'koreksi transaksi akan menyesuaikan saldo poin; kekurangan poin yang timbul ditutup dari perolehan poin '
        'berikutnya.',
  ),
  _Clause(
    '07',
    'Penukaran Reward',
    'Penukaran memerlukan akun terverifikasi, poin siap ditukar yang mencukupi, tidak ada koreksi poin yang belum '
        'tertutup, dan stok yang tersedia. Poin dipotong saat pengajuan dan dikembalikan bila penukaran dibatalkan '
        'atau ditolak. Pastikan data penerima dan alamat pengiriman benar. Bila reward diterima rusak atau tidak '
        'sesuai, segera hubungi layanan member.',
  ),
  _Clause(
    '08',
    'Sifat Poin',
    'Poin adalah penghargaan program loyalitas, bukan uang, uang elektronik, atau simpanan. Poin tidak dapat '
        'diuangkan, diperjualbelikan, atau dipindahkan ke akun lain.',
  ),
  _Clause(
    '09',
    'Leaderboard & Promosi',
    'Leaderboard menampilkan nama anggota dan perolehan poin pada tahun berjalan, dan dapat dilihat oleh sesama '
        'anggota. Promosi berlaku sesuai periode dan ketentuan yang tertulis pada masing-masing promosi.',
  ),
  _Clause(
    '10',
    'Larangan & Tindakan',
    'Anggota dilarang memakai data orang lain tanpa hak, memanipulasi transaksi atau poin, mengganggu sistem, '
        'atau memanfaatkan celah aplikasi. Bila ada indikasi pelanggaran, Egafood dapat memeriksa, menahan atau '
        'membatalkan poin dan penukaran terkait, atau menonaktifkan akun. Anda dapat menyampaikan keberatan melalui '
        'layanan member.',
  ),
  _Clause(
    '11',
    'Ketersediaan Layanan',
    'Egafood berupaya menjaga aplikasi dapat digunakan dengan baik. Layanan dapat terhenti sementara karena '
        'pemeliharaan, gangguan jaringan, atau keadaan di luar kendali yang wajar. Bila terjadi kesalahan pencatatan '
        'poin, laporkan ke layanan member agar diperiksa dan diperbaiki. Ketentuan ini tidak mengurangi hak Anda '
        'menurut peraturan yang berlaku.',
  ),
  _Clause(
    '12',
    'Perubahan Program & Ketentuan',
    'Aturan program, reward, dan ketentuan ini dapat berubah mengikuti perkembangan layanan atau peraturan. Versi '
        'terbaru beserta nomor versinya ditampilkan di halaman ini, dan perubahan penting diinformasikan melalui '
        'aplikasi.',
  ),
  _Clause(
    '13',
    'Pengakhiran & Penghapusan Akun',
    'Anda dapat menghapus akun melalui Profil → Keamanan & akun → Hapus akun. Penghapusan ditahan selama masih '
        'ada penukaran yang berjalan. Setelah akun dihapus, sisa poin hangus, akun pelanggan dilepas, dan proses '
        'tidak dapat dibatalkan.',
  ),
  _Clause(
    '14',
    'Hukum yang Berlaku & Penyelesaian Masalah',
    'Syarat & Ketentuan ini tunduk pada hukum Republik Indonesia. Bila ada perselisihan, Anda dan Egafood '
        'mengutamakan penyelesaian secara musyawarah melalui layanan member sebelum menempuh jalur lain yang tersedia '
        'menurut hukum.',
  ),
];

const _privacyClauses = <_Clause>[
  _Clause(
    '01',
    'Data yang Kami Kumpulkan',
    'Data yang Anda berikan: nama, nomor HP, email (bila diisi), kategori anggota, nama usaha, nama PIC, alamat, '
        'area distribusi, data penerima reward, dan foto dokumen pendukung yang Anda unggah. Data yang tercatat saat '
        'layanan dipakai: jenis perangkat, versi aplikasi, waktu aktif terakhir, alamat IP, dan aktivitas akun. Data '
        'dari Egafood: data pelanggan, faktur, dan retur milik akun pelanggan yang terhubung, serta poin dan '
        'penukaran Anda.',
  ),
  _Clause(
    '02',
    'Tujuan Penggunaan',
    'Data dipakai untuk membuat dan mengamankan akun, mengirim kode verifikasi, mencocokkan dan memverifikasi '
        'akun pelanggan, menghitung poin, memproses dan mengirim reward, menampilkan leaderboard, mengirim notifikasi '
        'layanan, menangani pertanyaan, mencegah penyalahgunaan, serta memenuhi kewajiban pembukuan dan hukum.',
  ),
  _Clause(
    '03',
    'Dasar Pemrosesan',
    'Kami memproses data berdasarkan persetujuan Anda saat mendaftar, untuk menjalankan program yang Anda ikuti, '
        'untuk memenuhi kewajiban hukum, dan untuk kepentingan sah seperti menjaga keamanan layanan, sesuai '
        'Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi.',
  ),
  _Clause(
    '04',
    'Pihak yang Menerima Data',
    'Kami tidak menjual data pribadi Anda dan tidak menampilkan iklan pihak ketiga. Data hanya diakses petugas '
        'Egafood yang berwenang dan dibagikan seperlunya kepada penyedia layanan yang membantu kami, seperti penyedia '
        'server, pengiriman kode verifikasi, sistem penjualan, dan pengiriman reward, atau kepada pihak berwenang '
        'bila diwajibkan hukum.',
  ),
  _Clause(
    '05',
    'Data yang Terlihat Anggota Lain',
    'Nama tampilan dan perolehan poin tahunan Anda pada Leaderboard dapat dilihat oleh sesama anggota. Nomor HP, '
        'alamat, faktur, dan saldo poin Anda tidak ditampilkan kepada anggota lain.',
  ),
  _Clause(
    '06',
    'Izin Perangkat',
    'Aplikasi memakai koneksi internet. Foto hanya diakses saat Anda sendiri memilih gambar untuk diunggah '
        'sebagai dokumen pendukung. Aplikasi tidak meminta akses lokasi, kontak, atau mikrofon.',
  ),
  _Clause(
    '07',
    'Keamanan Data',
    'Data dikirim melalui koneksi terenkripsi (HTTPS), kata sandi disimpan dalam bentuk hash, dan akses petugas '
        'dibatasi sesuai perannya. Anda dapat melihat dan mengeluarkan perangkat yang masuk ke akun. Tidak ada sistem '
        'yang sepenuhnya bebas risiko; bila terjadi kegagalan pelindungan data, kami akan memberi tahu Anda sesuai '
        'peraturan yang berlaku.',
  ),
  _Clause(
    '08',
    'Masa Simpan & Penghapusan',
    'Data pribadi disimpan selama akun aktif atau selama diperlukan untuk tujuan di atas dan kewajiban hukum. '
        'Bila akun dihapus, nama, nomor HP, email, data usaha, alamat, dan foto dokumen Anda dihapus. Riwayat faktur, '
        'poin, dan penukaran disimpan tanpa data pribadi untuk pembukuan, dan catatan audit sistem tetap disimpan.',
  ),
  _Clause(
    '09',
    'Hak Anda',
    'Anda berhak mendapat informasi tentang pemrosesan data, melihat dan meminta salinan data, memperbaiki data '
        'yang keliru, menarik persetujuan, mengajukan keberatan, serta meminta penghapusan data sesuai peraturan. '
        'Ajukan melalui layanan member; kami dapat memeriksa identitas Anda terlebih dahulu. Penarikan persetujuan '
        'dapat membuat layanan tidak bisa dilanjutkan.',
  ),
  _Clause(
    '10',
    'Anak di Bawah Umur',
    'Ega Vaganza ditujukan bagi pelanggan usaha berusia 18 tahun ke atas dan tidak ditujukan untuk anak-anak. '
        'Bila kami mengetahui data anak terkumpul tanpa izin yang sah, data tersebut akan dihapus.',
  ),
  _Clause(
    '11',
    'Perubahan & Kontak',
    'Kebijakan ini dapat diperbarui. Versi terbaru ditampilkan di halaman ini dan perubahan penting '
        'diinformasikan melalui aplikasi. Untuk pertanyaan atau permintaan terkait data pribadi, hubungi layanan '
        'member yang tercantum di menu Bantuan dan di halaman web kebijakan ini.',
  ),
];

class TermsScreen extends ConsumerStatefulWidget {
  const TermsScreen({super.key, this.initialTab = 0});
  final int initialTab;

  @override
  ConsumerState<TermsScreen> createState() => _TermsScreenState();
}

class _TermsScreenState extends ConsumerState<TermsScreen> {
  late int _tab = widget.initialTab == 1 ? 1 : 0;
  bool _expandAll = false;
  int _expandGen = 0;

  @override
  void didUpdateWidget(TermsScreen old) {
    super.didUpdateWidget(old);
    if (old.initialTab != widget.initialTab) {
      _tab = widget.initialTab == 1 ? 1 : 0;
    }
  }

  @override
  Widget build(BuildContext context) {
    final signedIn = ref.watch(sessionProvider).status == SessionStatus.signedIn;
    final isPrivacy = _tab == 1;
    final clauses = isPrivacy ? _privacyClauses : _tncClauses;
    final tncVer = AppConfig.tncVersion.isEmpty ? 'Berlaku' : 'v${AppConfig.tncVersion}';
    final privVer = AppConfig.privacyVersion.isEmpty ? 'Berlaku' : 'v${AppConfig.privacyVersion}';

    return EgPage(
      top: EgTopBar(
        title: isPrivacy ? 'Kebijakan Privasi' : 'Syarat & Ketentuan',
        onBack: () => context.canPop() ? context.pop() : context.go(signedIn ? '/profil' : '/masuk'),
      ),
      children: [
        const SizedBox(height: EgSpace.s2),
        // Hero 3D Legal Banner Ega Vaganza
        Container(
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(EgRadius.xl),
            boxShadow: const [
              BoxShadow(color: Color(0xFF1D0902), offset: Offset(0, 3.5), blurRadius: 0),
              ...EgShadow.e3,
            ],
          ),
          child: Container(
            padding: const EdgeInsets.all(EgSpace.s4),
            decoration: BoxDecoration(
              gradient: const LinearGradient(
                begin: Alignment(-.5, -1),
                end: Alignment(.5, 1),
                colors: [Color(0xFF7D391D), EgColors.br700, EgColors.br900],
              ),
              borderRadius: BorderRadius.circular(EgRadius.xl),
              border: Border.all(color: const Color(0x4DFFE2A8), width: 1.2),
            ),
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Row(children: [
                Container(
                  width: 44,
                  height: 44,
                  decoration: BoxDecoration(
                    gradient: EgDepth.goldCoin,
                    borderRadius: BorderRadius.circular(14),
                    border: Border.all(color: const Color(0xCCFFF2C2), width: 1.6),
                    boxShadow: EgShadow.glow,
                  ),
                  alignment: Alignment.center,
                  child: EgIcon(isPrivacy ? 'i-shield' : 'i-doc', size: 22, color: EgColors.onAccent),
                ),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text('Ega Vaganza', style: inter(700, 16, 20, color: Colors.white, ls: -0.2)),
                    Text(
                      isPrivacy ? 'Perlindungan Data & Privasi Anggota' : 'Ketentuan Resmi Program Loyalitas',
                      style: inter(500, 12.5, 17, color: EgColors.onCard2),
                    ),
                  ]),
                ),
              ]),
              const SizedBox(height: EgSpace.s3),
              Wrap(spacing: EgSpace.s2, runSpacing: EgSpace.s1, children: [
                _VerPill(label: 'S&K $tncVer', active: !isPrivacy),
                _VerPill(label: 'Privasi $privVer', active: isPrivacy),
              ]),
            ]),
          ),
        ),
        const SizedBox(height: EgSpace.s4),

        // 3D Segmented Switcher (Syarat & Ketentuan | Kebijakan Privasi)
        EgWell(
          padding: const EdgeInsets.all(4),
          radius: EgRadius.lg,
          child: Row(children: [
            Expanded(
              child: _SegTab(
                label: 'Syarat & Ketentuan',
                active: !isPrivacy,
                onTap: () => setState(() {
                  _tab = 0;
                  _expandAll = false;
                  _expandGen++;
                }),
              ),
            ),
            const SizedBox(width: 4),
            Expanded(
              child: _SegTab(
                label: 'Kebijakan Privasi',
                active: isPrivacy,
                onTap: () => setState(() {
                  _tab = 1;
                  _expandAll = false;
                  _expandGen++;
                }),
              ),
            ),
          ]),
        ),
        const SizedBox(height: EgSpace.s4),

        // Ringkasan cepat (scannable points)
        Surface(
          raised: true,
          padding: const EdgeInsets.all(EgSpace.s4),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Row(children: [
              const EgIcon('i-sparkle', size: 16, color: EgColors.point),
              const SizedBox(width: 6),
              Text('Ringkasan penting', style: inter(650, 14, 20, color: EgColors.title)),
            ]),
            const SizedBox(height: EgSpace.s2),
            if (!isPrivacy) ...const [
              _Bullet('Poin otomatis dihitung dari faktur sah akun pelanggan yang sudah Terhubung.'),
              _Bullet('Poin tidak dapat diuangkan atau dipindahtangankan, dan mengikuti masa berlaku program.'),
              _Bullet('Penukaran reward membutuhkan akun terverifikasi tanpa koreksi poin tertunda.'),
            ] else ...const [
              _Bullet('Data dipakai terbatas untuk verifikasi akun, perhitungan poin, dan pemenuhan reward.'),
              _Bullet('Egafood tidak memperjualbelikan data pribadi anggota kepada pihak ketiga.'),
              _Bullet('Anda bisa memantau sesi perangkat aktif atau menghapus akun kapan saja.'),
            ],
          ]),
        ),
        const SizedBox(height: EgSpace.s4),

        // Header daftar pasal + tombol buka/tutup semua
        Row(children: [
          Expanded(
            child: Semantics(
              header: true,
              child: Text(
                isPrivacy ? 'Pasal Kebijakan Privasi (${clauses.length})' : 'Pasal Syarat & Ketentuan (${clauses.length})',
                style: EgText.over,
              ),
            ),
          ),
          EgButton.text(
            _expandAll ? 'Tutup semua' : 'Buka semua',
            onPressed: () => setState(() {
              _expandAll = !_expandAll;
              _expandGen++;
            }),
          ),
        ]),
        const SizedBox(height: EgSpace.s1),

        // Daftar pasal akordeon 3D
        Surface(
          raised: true,
          child: Column(children: [
            for (var i = 0; i < clauses.length; i++) ...[
              if (i > 0) const Divider(height: 1, color: EgColors.line),
              Theme(
                data: Theme.of(context).copyWith(dividerColor: Colors.transparent),
                child: ExpansionTile(
                  key: ValueKey('clause-$_tab-$_expandGen-$i'),
                  initiallyExpanded: _expandAll || i == 0,
                  tilePadding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: 2),
                  childrenPadding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s4, EgSpace.s4),
                  expandedAlignment: Alignment.centerLeft,
                  iconColor: EgColors.primary,
                  collapsedIconColor: EgColors.iconMuted,
                  leading: Container(
                    width: 30,
                    height: 30,
                    decoration: BoxDecoration(
                      gradient: EgDepth.tile,
                      borderRadius: BorderRadius.circular(9),
                      border: Border.all(color: EgDepth.ring),
                      boxShadow: EgShadow.pill3d,
                    ),
                    alignment: Alignment.center,
                    child: Text(clauses[i].no,
                        style: inter(700, 11.5, 14, color: EgColors.primary).copyWith(fontFeatures: tabular)),
                  ),
                  title: Text(clauses[i].title, style: inter(600, 14, 20, color: EgColors.title)),
                  children: [
                    Text(clauses[i].body, style: inter(400, 13.5, 21, color: EgColors.text2)),
                  ],
                ),
              ),
            ],
          ]),
        ),
        const SizedBox(height: EgSpace.s4),

        const InfoNote(
          'Persetujuan Anda terhadap versi Syarat & Ketentuan serta Kebijakan Privasi tercatat secara otomatis pada akun Ega Vaganza Anda.',
          icon: 'i-check-circle',
        ),
        if (signedIn) ...[
          const SizedBox(height: EgSpace.s3),
          EgButton.secondary('Butuh penjelasan? Buka Bantuan', icon: 'i-headset', onPressed: () => context.push('/bantuan')),
        ],
      ],
    );
  }
}

class _VerPill extends StatelessWidget {
  const _VerPill({required this.label, required this.active});
  final String label;
  final bool active;

  @override
  Widget build(BuildContext context) => Container(
        height: 24,
        padding: const EdgeInsets.symmetric(horizontal: 10),
        decoration: BoxDecoration(
          color: active ? EgColors.corn300.withValues(alpha: .2) : Colors.black.withValues(alpha: .22),
          borderRadius: BorderRadius.circular(EgRadius.full),
          border: Border.all(color: active ? EgColors.corn300.withValues(alpha: .5) : Colors.white.withValues(alpha: .16)),
        ),
        alignment: Alignment.center,
        child: Text(label, style: inter(600, 11.5, 14, color: active ? EgColors.corn300 : EgColors.onCard2).copyWith(fontFeatures: tabular)),
      );
}

class _SegTab extends StatelessWidget {
  const _SegTab({required this.label, required this.active, required this.onTap});
  final String label;
  final bool active;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Semantics(
        button: true,
        selected: active,
        child: Material(
          color: Colors.transparent,
          child: EgInk(
            height: 40,
            decoration: active
                ? BoxDecoration(
                    gradient: EgDepth.tile,
                    borderRadius: BorderRadius.circular(EgRadius.md),
                    border: Border.all(color: EgDepth.specularTop),
                    boxShadow: EgShadow.pill3d,
                  )
                : null,
            child: InkWell(
              borderRadius: BorderRadius.circular(EgRadius.md),
              onTap: onTap,
              child: Center(
                child: Text(
                  label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: inter(active ? 650 : 500, 13, 18, color: active ? EgColors.primary : EgColors.text2),
                ),
              ),
            ),
          ),
        ),
      );
}

class _Bullet extends StatelessWidget {
  const _Bullet(this.text);
  final String text;

  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(top: 6),
        child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Container(
              width: 6,
              height: 6,
              decoration: const BoxDecoration(gradient: EgDepth.goldCoin, shape: BoxShape.circle),
            ),
          ),
          const SizedBox(width: 8),
          Expanded(child: Text(text, style: inter(400, 13, 19, color: EgColors.text2))),
        ]),
      );
}
