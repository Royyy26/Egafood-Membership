// M-10 Beranda (hi-fi design/hifi-cokelat.html M-10b dan hifi-beranda.html, dokumen 08 dan 41 §1): kartu member
// dengan saldo, pintasan, target reward berikutnya, kartu aksi akun pelanggan (bila perlu tindakan), dan transaksi
// terbaru, serta Info & Promosi (banner dan kartu info, V4-6 dokumen 48 §10). Daftar akun pelanggan ada di Profil.
import 'dart:math' as math;

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../link/link_screens.dart';
import '../points/points_common.dart';
import '../reward/reward_common.dart';
import 'promotions.dart';

/// Reward terdekat yang belum terjangkau: kekurangan poin paling kecil (null bila tidak ada).
final goalRewardProvider = FutureProvider.autoDispose<MemberReward?>((ref) async {
  final list = (await ref.watch(memberApiProvider).listRewards(limit: 100)).data;
  MemberReward? best;
  for (final r in list) {
    final s = r.availability.shortfallPoints;
    if (r.availability.state != MemberRewardAvailabilityState.insufficientPoints || s == null || s <= 0) continue;
    if (best == null || s < best.availability.shortfallPoints!) best = r;
  }
  return best;
});

/// Nama kategori member dari server (dokumen 51 KM-4: kategori diatur Super Admin, bukan daftar tetap di aplikasi).
String categoryLabel(MemberProfile m) => m.categoryName.trim().isEmpty ? m.category : m.categoryName;

class HomeScreen extends ConsumerStatefulWidget {
  const HomeScreen({super.key});
  @override
  ConsumerState<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends ConsumerState<HomeScreen> {
  final _kCard = GlobalKey();
  final _kSavings = GlobalKey();
  final _kQuick = GlobalKey();
  bool _tourTriggered = false;

  /// Menghitung posisi tepat tiap tab (0..4) pada dock navigasi bawah untuk disorot.
  Rect _dockTabRect(Size screen, EdgeInsets pad, int tabIndex) {
    final dockLeft = 18.0;
    final dockWidth = screen.width - 36.0;
    final slotW = dockWidth / 5;
    final top = screen.height - pad.bottom - 86.0;
    return Rect.fromLTWH(dockLeft + slotW * tabIndex, top, slotW, 68).inflate(2);
  }

  Future<void> _openTour() async {
    if (!mounted) return;
    Future<void> go(String path) async {
      if (mounted) context.go(path);
    }

    await showEgCoachTour(context, steps: [
      CoachStep(
        onEnter: () => go('/beranda'),
        targetKey: _kCard,
        icon: 'i-coin',
        title: 'Kartu Member & Saldo Poin',
        body: 'Poin siap ditukar bisa langsung dipakai redeem hadiah. Poin Tertunda menunggu aktivasi faktur—ketuk kotak statistik untuk cek rincian saldo & kedaluwarsa.',
        radius: 24,
      ),
      CoachStep(
        onEnter: () => go('/beranda'),
        targetKey: _kSavings,
        icon: 'i-wallet',
        title: 'Tabungan Poin Otomatis',
        body: 'Sisa nominal belanja yang belum genap 1 poin disimpan otomatis di sini. Begitu mencapai kelipatan program, otomatis bertambah jadi +1 poin!',
        radius: 20,
      ),
      CoachStep(
        onEnter: () => go('/beranda'),
        targetKey: _kQuick,
        icon: 'i-grid',
        title: 'Pintasan Cepat & Akun Pelanggan',
        body: 'Akses Transaksi, Riwayat poin, Tukar poin, atau hubungkan Akun pelanggan Anda di sini agar setiap faktur belanja otomatis menghasilkan poin.',
        radius: 20,
      ),
      CoachStep(
        onEnter: () => go('/transaksi'),
        fixedRect: (s, p) => _dockTabRect(s, p, 1),
        icon: 'i-receipt',
        title: 'Lihat Transaksi & Riwayat Poin',
        body: 'Di tab Transaksi ini, pantau semua faktur belanja beserta status poinnya. Geser ke sub-tab Riwayat poin untuk melihat seluruh catatan poin masuk & keluar.',
        radius: 20,
      ),
      CoachStep(
        onEnter: () => go('/reward'),
        fixedRect: (s, p) => _dockTabRect(s, p, 2),
        icon: 'i-gift',
        title: 'Cara Tukar Poin (Redeem)',
        body: 'Di tab Reward ini, pilih hadiah atau nyalakan filter "Poin saya cukup", lalu ketuk hadiah → tekan Tukar poin. Status pengiriman hadiah tampil di tab Penukaran saya.',
        radius: 20,
      ),
      CoachStep(
        onEnter: () => go('/notifikasi'),
        fixedRect: (s, p) => _dockTabRect(s, p, 3),
        icon: 'i-bell',
        title: 'Notifikasi & Update Status',
        body: 'Semua kabar penting muncul di sini—mulai dari poin aktif, permintaan dokumen verifikasi akun, hingga kabar pengiriman reward Anda.',
        radius: 20,
      ),
      CoachStep(
        onEnter: () => go('/profil'),
        fixedRect: (s, p) => _dockTabRect(s, p, 4),
        icon: 'i-user',
        title: 'Profil, Bantuan & Pengaturan',
        body: 'Cek akun pelanggan terhubung, salin ID member, kelola keamanan perangkat, baca Syarat & Ketentuan, atau hubungi layanan member lewat Bantuan.',
        radius: 20,
      ),
    ]);
    if (mounted) {
      context.go('/beranda');
      await ref.read(sessionProvider.notifier).markTourDone();
    }
  }

  @override
  Widget build(BuildContext context) {
    final session = ref.watch(sessionProvider);
    final m = session.member;
    final links = ref.watch(customerLinksProvider);
    final recent = ref.watch(recentTransactionsProvider);
    final name = (m?.companyName?.isNotEmpty ?? false) ? m!.companyName! : (m?.name ?? '');
    Future<void> reload() async {
      try {
        final p = await ref.read(memberApiProvider).getProfile();
        ref.read(sessionProvider.notifier).setMember(p.data);
      } catch (_) {}
      ref.invalidate(pointsProvider);
      ref.invalidate(recentTransactionsProvider);
      ref.invalidate(goalRewardProvider);
      ref.invalidate(promotionsProvider);
      return ref.refresh(customerLinksProvider.future).then((_) {}, onError: (_) {});
    }

    if (m == null) {
      // Sesi dipulihkan tanpa profil (mis. sempat offline): muat profil sekali.
      WidgetsBinding.instance.addPostFrameCallback((_) => reload());
    }
    if (!_tourTriggered && session.status == SessionStatus.signedIn && !session.tourDone) {
      _tourTriggered = true;
      WidgetsBinding.instance.addPostFrameCallback((_) async {
        await Future<void>.delayed(const Duration(milliseconds: 550));
        if (mounted) await _openTour();
      });
    }

    return Scaffold(
      backgroundColor: EgColors.bg,
      body: SafeArea(
        bottom: false,
        child: Column(children: [
          SizedBox(
            height: 76,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s3, 0),
              child: Row(children: [
                Container(
                  width: 46,
                  height: 46,
                  decoration: BoxDecoration(
                    gradient: EgDepth.leadActive,
                    shape: BoxShape.circle,
                    border: Border.all(color: EgColors.corn300.withValues(alpha: .7), width: 1.5),
                    boxShadow: const [
                      BoxShadow(color: EgColors.bg, spreadRadius: 2),
                      BoxShadow(color: EgColors.accent, spreadRadius: 3.5),
                      ...EgShadow.e2,
                    ],
                  ),
                  alignment: Alignment.center,
                  child: ExcludeSemantics(child: Text(initials(name), style: inter(700, 15, 22, color: EgColors.corn300))),
                ),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisSize: MainAxisSize.min, children: [
                    Text(greeting(DateTime.now()), style: EgText.cap),
                    Text(name, maxLines: 1, overflow: TextOverflow.ellipsis, style: inter(650, 17, 24, color: EgColors.title, ls: -.2)),
                  ]),
                ),
                const SizedBox(width: EgSpace.s2),
                Container(
                  height: 30,
                  padding: const EdgeInsets.symmetric(horizontal: 10),
                  decoration: BoxDecoration(
                    gradient: EgDepth.pill,
                    borderRadius: BorderRadius.circular(EgRadius.full),
                    border: Border.all(color: EgDepth.pillRing, width: 1.1),
                    boxShadow: EgShadow.pill3d,
                  ),
                  alignment: Alignment.center,
                  child: Row(mainAxisSize: MainAxisSize.min, children: [
                    SvgPicture.asset('assets/images/egavaganza-mark.svg', width: 14, height: 14),
                    const SizedBox(width: 5),
                    Text('Ega Vaganza', style: inter(700, 11.5, 14, color: EgColors.br800, ls: -.1)),
                  ]),
                ),
                const SizedBox(width: 4),
                Tooltip(
                  message: 'Panduan fitur',
                  child: EgIconButton('i-info', label: 'Buka panduan fitur', tonal: true, onPressed: _openTour),
                ),
              ]),
            ),
          ),
          Expanded(
            child: RefreshIndicator(
              color: EgColors.primary,
              onRefresh: reload,
              child: ListView(
                physics: const AlwaysScrollableScrollPhysics(),
                padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s4, EgSpace.s6),
                children: [
                  links.maybeWhen(data: (l) => _LinkSection(links: l), orElse: () => const SizedBox.shrink()),
                  KeyedSubtree(key: _kCard, child: _MemberCard(member: m)),
                  KeyedSubtree(key: _kSavings, child: const _SavingsCard()),
                  const HomePromotions(),
                  const SizedBox(height: EgSpace.s4),
                  Surface(
                    raised: true,
                    padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
                    child: Row(children: [
                      const LeadIcon('i-chart', active: true),
                      const SizedBox(width: EgSpace.s3),
                      Expanded(
                        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                          Text('Leaderboard tahunan', style: EgText.title),
                          Text('Lihat peringkat poin anggota', style: EgText.cap),
                        ]),
                      ),
                      EgButton.text('Lihat', onPressed: () => context.push('/leaderboard')),
                    ]),
                  ),
                  const SizedBox(height: EgSpace.s6),
                  KeyedSubtree(key: _kQuick, child: const _QuickActions()),
                  const _GoalCard(),
                  const SizedBox(height: EgSpace.s4),
                  SizedBox(
                    height: 48,
                    child: Row(children: [
                      Expanded(child: Semantics(header: true, child: Text('Transaksi terbaru', style: EgText.title))),
                      EgButton.text('Lihat semua', onPressed: () => context.go('/transaksi')),
                    ]),
                  ),
                  recent.when(
                    skipLoadingOnRefresh: true,
                    loading: () => const RowSkeleton(),
                    error: (e, _) => ErrorBody(
                        message: ApiException.from(e).userMessage, onRetry: () => ref.invalidate(recentTransactionsProvider)),
                    data: (list) => list.isEmpty
                        ? Surface(
                            padding: const EdgeInsets.all(EgSpace.s4),
                            child: Row(children: [
                              const LeadIcon('i-receipt'),
                              const SizedBox(width: EgSpace.s3),
                              Expanded(
                                child: Text('Belum ada transaksi. Poin muncul setelah faktur dari akun pelanggan Anda tercatat.',
                                    style: EgText.lede),
                              ),
                            ]),
                          )
                        : RowList([for (final t in list) TxRow(t)]),
                  ),
                ],
              ),
            ),
          ),
        ]),
      ),
    );
  }
}

/// .mcard — kartu member 3D Ega Vaganza: bevel metalik, medali koin 3D emboss, tilt 2D dinamis, vault kaca cekung.
class _MemberCard extends ConsumerWidget {
  const _MemberCard({required this.member});
  final MemberProfile? member;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = ref.watch(pointsProvider);
    final v = p.value;
    final verified = member?.accountStatus == MemberProfileAccountStatus.verified;
    final expiring = v?.expiringSoon.fold<int>(0, (s, e) => s + e.points) ?? 0;
    String n(int? x) => x == null ? '–' : fmtPts(x);
    return Semantics(
      container: true,
      label: 'Kartu member Ega Vaganza',
      child: _Tilt(
        builder: (context, tilt) => Container(
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(EgRadius.xl + 2),
            boxShadow: const [
              BoxShadow(color: Color(0xFF1D0902), offset: Offset(0, 4), blurRadius: 0),
              ...EgShadow.e3,
            ],
          ),
          child: Container(
            clipBehavior: Clip.antiAlias,
            decoration: BoxDecoration(
              color: EgColors.primary,
              gradient: const LinearGradient(
                begin: Alignment(-.55, -1),
                end: Alignment(.55, 1),
                colors: [Color(0xFF833D1F), EgColors.br700, EgColors.br800, Color(0xFF210B03)],
                stops: [0, .28, .66, 1],
              ),
              borderRadius: BorderRadius.circular(EgRadius.xl + 2),
              border: Border.all(color: const Color(0x52FFE2A8), width: 1.25),
            ),
            child: Stack(children: [
              // Cahaya ambient emas hangat dari sudut kiri atas
              const Positioned.fill(
                child: IgnorePointer(
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      gradient: RadialGradient(
                        center: Alignment(-.75, -1.1),
                        radius: 1.25,
                        colors: [Color(0x47FFD88C), Color(0x00FFD88C)],
                        stops: [0, .58],
                      ),
                    ),
                  ),
                ),
              ),
              // Medali koin 3D emboss metalik di sudut kanan atas
              Positioned(
                right: -28,
                top: -20,
                child: IgnorePointer(
                  child: Opacity(
                    opacity: .24,
                    child: Container(
                      width: 148,
                      height: 148,
                      decoration: BoxDecoration(
                        shape: BoxShape.circle,
                        gradient: EgDepth.goldCoin,
                        border: Border.all(color: const Color(0x99FFF1C4), width: 3),
                        boxShadow: const [
                          BoxShadow(color: Color(0x802A0F05), offset: Offset(-4, 8), blurRadius: 18),
                        ],
                      ),
                      padding: const EdgeInsets.all(14),
                      child: Container(
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          border: Border.all(color: const Color(0xB3FFF4D2), width: 1.5),
                        ),
                        alignment: Alignment.center,
                        child: const EgIcon('i-coin', size: 78, stroke: 1.35, color: Color(0xFFFFF4D2)),
                      ),
                    ),
                  ),
                ),
              ),
              // Kilau holografik dinamis mengikuti sentuhan/kemiringan 2D
              Positioned.fill(
                child: IgnorePointer(
                  child: FractionalTranslation(
                    translation: Offset(tilt.dx * .42, tilt.dy * .18),
                    child: const DecoratedBox(
                      decoration: BoxDecoration(
                        gradient: LinearGradient(
                          begin: Alignment(-1, -.55),
                          end: Alignment(1, .55),
                          colors: [Color(0x00FFF4D6), Color(0x29FFF4D6), Color(0x00FFF4D6)],
                          stops: [.28, .46, .64],
                        ),
                      ),
                    ),
                  ),
                ),
              ),
              // Garis specular tipis di tepi atas kartu
              const Positioned(
                left: 16,
                right: 16,
                top: 0,
                child: IgnorePointer(
                  child: SizedBox(
                    height: 1.2,
                    child: DecoratedBox(
                      decoration: BoxDecoration(
                        gradient: LinearGradient(
                          colors: [Color(0x00FFFFFF), Color(0x88FFF0C8), Color(0x00FFFFFF)],
                        ),
                      ),
                    ),
                  ),
                ),
              ),
              Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
                Padding(
                  padding: const EdgeInsets.all(EgSpace.s4),
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Row(children: [
                      Container(
                        width: 34,
                        height: 34,
                        padding: const EdgeInsets.all(4.5),
                        decoration: BoxDecoration(
                          gradient: EgDepth.tile,
                          borderRadius: BorderRadius.circular(10),
                          border: Border.all(color: EgDepth.specularTop, width: 1),
                          boxShadow: const [BoxShadow(color: Color(0x66000000), offset: Offset(0, 3), blurRadius: 8)],
                        ),
                        child: SvgPicture.asset('assets/images/egavaganza-mark.svg', fit: BoxFit.contain),
                      ),
                      const SizedBox(width: EgSpace.s2),
                      Expanded(
                        child: Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisSize: MainAxisSize.min, children: [
                          Text('Ega Vaganza', style: inter(700, 15, 19, color: Colors.white, ls: -0.2)),
                          Text('MEMBER REWARDS', style: inter(600, 10, 13, color: EgColors.corn300, ls: 1.15)),
                        ]),
                      ),
                      if (verified)
                        Container(
                          height: 28,
                          padding: const EdgeInsets.fromLTRB(8, 0, 10, 0),
                          decoration: BoxDecoration(
                            gradient: LinearGradient(
                              begin: Alignment.topCenter,
                              end: Alignment.bottomCenter,
                              colors: [
                                EgColors.corn300.withValues(alpha: .24),
                                EgColors.corn300.withValues(alpha: .09),
                              ],
                            ),
                            borderRadius: BorderRadius.circular(EgRadius.full),
                            border: Border.all(color: EgColors.corn300.withValues(alpha: .42)),
                            boxShadow: const [BoxShadow(color: Color(0x40000000), offset: Offset(0, 2), blurRadius: 6)],
                          ),
                          child: Row(mainAxisSize: MainAxisSize.min, children: [
                            const EgIcon('i-shield', size: 15, color: EgColors.corn300),
                            const SizedBox(width: 4),
                            Text('Terverifikasi', style: inter(600, 12, 16, color: EgColors.corn300)),
                          ]),
                        ),
                    ]),
                    const SizedBox(height: EgSpace.s5),
                    Text('Poin siap ditukar', style: EgText.over.copyWith(color: EgColors.onCard2)),
                    const SizedBox(height: EgSpace.s1),
                    if (p.hasError && v == null)
                      Row(children: [
                        Expanded(child: Text('Saldo belum bisa dimuat.', style: inter(500, 14, 20, color: EgColors.onCard2))),
                        EgButton.text('Coba lagi', icon: 'i-refresh', onPressed: () => ref.invalidate(pointsProvider)),
                      ])
                    else
                      Semantics(
                        label: v == null ? 'Memuat saldo' : '${fmtPts(v.available)} poin siap ditukar',
                        excludeSemantics: true,
                        child: Row(crossAxisAlignment: CrossAxisAlignment.baseline, textBaseline: TextBaseline.alphabetic, children: [
                          CountUpText(
                            id: 'saldo',
                            value: v?.available,
                            format: n,
                            style: EgText.display.copyWith(color: Colors.white, fontFeatures: tabular, shadows: const [
                              Shadow(color: Color(0x66FFF1D2), offset: Offset(0, 1)),
                              Shadow(color: Color(0x8C000000), offset: Offset(0, 4), blurRadius: 12),
                            ]),
                          ),
                          const SizedBox(width: EgSpace.s2),
                          Text('poin', style: inter(650, 14, 20, color: EgColors.corn300)),
                        ]),
                      ),
                    const SizedBox(height: EgSpace.s4),
                    Semantics(
                      button: true,
                      label: 'Lihat saldo poin. Tertunda ${n(v?.pending)}, akan kedaluwarsa ${fmtPts(expiring)}',
                      excludeSemantics: true,
                      child: Material(
                        color: Colors.transparent,
                        child: Ink(
                          decoration: BoxDecoration(
                            gradient: const LinearGradient(
                              begin: Alignment.topCenter,
                              end: Alignment.bottomCenter,
                              colors: [Color(0x6B000000), Color(0x3D000000), Color(0x2E000000)],
                              stops: [0, .28, 1],
                            ),
                            borderRadius: BorderRadius.circular(EgRadius.md),
                            border: Border.all(color: const Color(0x29FFE1A8)),
                          ),
                          child: InkWell(
                            borderRadius: BorderRadius.circular(EgRadius.md),
                            onTap: () => context.push('/saldo'),
                            child: ConstrainedBox(
                              constraints: const BoxConstraints(minHeight: 56),
                              child: Padding(
                                padding: const EdgeInsets.all(EgSpace.s2),
                                child: Row(children: [
                                  _Stat(icon: 'i-hourglass', label: 'Tertunda', value: n(v?.pending)),
                                  Container(width: 1, height: 32, margin: const EdgeInsets.symmetric(horizontal: EgSpace.s3), color: Colors.white.withValues(alpha: .16)),
                                  Expanded(child: _Stat(icon: 'i-calendar', label: 'Akan kedaluwarsa', value: v == null ? '–' : fmtPts(expiring))),
                                  const EgIcon('i-chev-r', size: 20, color: EgColors.onCard2),
                                ]),
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ]),
                ),
                Container(
                  height: 40,
                  decoration: const BoxDecoration(
                    gradient: EgDepth.band,
                    border: Border(
                      top: BorderSide(color: Color(0x80FFF4D6), width: 1),
                      bottom: BorderSide(color: Color(0x402A0F05), width: 1),
                    ),
                  ),
                  padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
                  child: Row(children: [
                    Expanded(
                      child: Text(member == null ? 'MEMBER' : 'MEMBER ${categoryLabel(member!).toUpperCase()}',
                          style: inter(700, 11.5, 16, color: EgColors.onAccent, ls: 1.25)),
                    ),
                    Text(member?.membershipNumber ?? '',
                        style: inter(700, 13, 18, color: EgColors.onAccent, ls: .55).copyWith(fontFeatures: tabular)),
                  ]),
                ),
              ]),
            ]),
          ),
        ),
      ),
    );
  }
}

/// Kemiringan 3D kartu member: miring halus sampai 8° mengikuti sentuhan, kembali datar saat dilepas.
/// Mati bila "kurangi gerakan" aktif. [builder] menerima vektor kemiringan (-1..1, -1..1).
class _Tilt extends StatefulWidget {
  const _Tilt({required this.builder});
  final Widget Function(BuildContext context, Offset tilt) builder;
  @override
  State<_Tilt> createState() => _TiltState();
}

class _TiltState extends State<_Tilt> {
  static const _max = 8 * math.pi / 180;
  Offset _t = Offset.zero;

  void _move(PointerEvent e) {
    final s = context.size;
    if (s == null || s.isEmpty) return;
    final x = ((e.localPosition.dx / s.width) - .5) * 2;
    final y = ((e.localPosition.dy / s.height) - .5) * 2;
    setState(() => _t = Offset(x.clamp(-1.0, 1.0), y.clamp(-1.0, 1.0)));
  }

  void _reset([PointerEvent? _]) {
    if (_t != Offset.zero) setState(() => _t = Offset.zero);
  }

  @override
  Widget build(BuildContext context) {
    if (egReduceMotion(context)) return widget.builder(context, Offset.zero);
    return Listener(
      onPointerDown: _move,
      onPointerMove: _move,
      onPointerUp: _reset,
      onPointerCancel: _reset,
      child: TweenAnimationBuilder<Offset>(
        tween: Tween(end: _t),
        duration: EgDepth.liftDur,
        curve: EgDepth.curve,
        builder: (context, o, _) => Transform(
          alignment: Alignment.center,
          transform: Matrix4.identity()
            ..setEntry(3, 2, .0013)
            ..rotateX(o.dy * _max)
            ..rotateY(-o.dx * _max),
          child: widget.builder(context, o),
        ),
      ),
    );
  }
}

class _Stat extends StatelessWidget {
  const _Stat({required this.icon, required this.label, required this.value});
  final String icon;
  final String label;
  final String value;
  @override
  Widget build(BuildContext context) => Row(mainAxisSize: MainAxisSize.min, children: [
        EgIcon(icon, size: 20, color: EgColors.corn300),
        const SizedBox(width: EgSpace.s2),
        Flexible(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisSize: MainAxisSize.min, children: [
            Text(label, maxLines: 1, overflow: TextOverflow.ellipsis, style: inter(500, 12, 16, color: EgColors.onCard2)),
            Text(value, style: inter(600, 14, 20, color: Colors.white).copyWith(fontFeatures: tabular)),
          ]),
        ),
      ]);
}

/// .qa — empat pintasan.
class _QuickActions extends StatelessWidget {
  const _QuickActions();
  @override
  Widget build(BuildContext context) {
    final items = [
      ('i-receipt', 'Transaksi', () => context.go('/transaksi')),
      ('i-history', 'Riwayat poin', () => context.go('/transaksi?tab=riwayat')),
      ('i-redeem', 'Tukar poin', () => context.go('/reward')),
      ('i-idcard', 'Akun pelanggan', () => context.push('/akun-pelanggan')),
    ];
    return Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
      for (final (icon, label, onTap) in items)
        Expanded(
          child: Semantics(
            button: true,
            label: label,
            excludeSemantics: true,
            child: InkWell(
              borderRadius: BorderRadius.circular(EgRadius.lg),
              onTap: onTap,
              splashColor: Colors.transparent,
              highlightColor: Colors.transparent,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(0, EgSpace.s1, 0, EgSpace.s2),
                child: Column(children: [
                  EgPressable(
                    depth: 2.5,
                    builder: (context, down) => AnimatedContainer(
                      duration: EgDepth.pressDur,
                      width: 62,
                      height: 62,
                      decoration: BoxDecoration(
                        gradient: down ? EgDepth.tilePressed : EgDepth.tile,
                        borderRadius: BorderRadius.circular(20),
                        border: Border.all(color: down ? EgDepth.ring : EgDepth.specularTop, width: 1.25),
                        boxShadow: down ? EgShadow.keycapPressed : EgShadow.keycap,
                      ),
                      alignment: Alignment.center,
                      child: EgIcon(icon, size: 25, color: EgColors.primary, tint: EgColors.or100),
                    ),
                  ),
                  const SizedBox(height: EgSpace.s2),
                  Text(label, textAlign: TextAlign.center, style: inter(500, 12, 16, color: EgColors.text)),
                ]),
              ),
            ),
          ),
        ),
    ]);
  }
}

/// Tabungan poin (V1-8 dokumen 48): nilai faktur yang sudah terkumpul menuju 1 poin berikutnya. Tidak tampil bila
/// belum ada program atau aturan aktif.
class _SavingsCard extends ConsumerWidget {
  const _SavingsCard();

  static int _cents(String s) => ((double.tryParse(s) ?? 0) * 100).round();
  static String _rp(int cents) => fmtRp('${cents ~/ 100}.${(cents % 100).toString().padLeft(2, '0')}');

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final s = ref.watch(pointsProvider).value?.savings;
    if (s == null) return const SizedBox.shrink();
    final rate = _cents(s.rupiahPerPoint);
    if (rate <= 0) return const SizedBox.shrink();
    final have = _cents(s.towardNext).clamp(0, rate);
    final left = rate - have;
    return Padding(
      padding: const EdgeInsets.only(top: EgSpace.s4),
      child: Semantics(
        container: true,
        label: 'Tabungan poin: ${_rp(have)} dari ${_rp(rate)}. Kurang ${_rp(left)} lagi untuk 1 poin berikutnya.',
        excludeSemantics: true,
        child: Surface(
          raised: true,
          padding: const EdgeInsets.all(EgSpace.s4),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Row(children: [
              Container(
                width: 46,
                height: 46,
                decoration: BoxDecoration(
                  gradient: const RadialGradient(
                      center: Alignment(-.35, -.5), radius: 1.1, colors: [Color(0xFFFFFAF2), Color(0xFFFFE7C7), Color(0xFFF9C98E)]),
                  borderRadius: BorderRadius.circular(15),
                  border: Border.all(color: EgDepth.specularTop, width: 1.2),
                  boxShadow: EgShadow.pillActive,
                ),
                alignment: Alignment.center,
                child: const EgIcon('i-wallet', size: 22, color: EgColors.point),
              ),
              const SizedBox(width: EgSpace.s3),
              Expanded(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Text('Tabungan poin', style: EgText.title),
                  Text('Setiap ${_rp(rate)} belanja = 1 poin', style: EgText.cap),
                ]),
              ),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                decoration: BoxDecoration(
                  gradient: EgDepth.pill,
                  borderRadius: BorderRadius.circular(EgRadius.full),
                  border: Border.all(color: EgDepth.pillRing),
                  boxShadow: EgShadow.pill3d,
                ),
                child: Text('${(have * 100 ~/ rate)}%', style: inter(650, 12, 16, color: EgColors.point).copyWith(fontFeatures: tabular)),
              ),
            ]),
            const SizedBox(height: EgSpace.s3),
            EgDepthBar(value: have / rate),
            const SizedBox(height: EgSpace.s2),
            // Dua bagian berjarak; di layar sempit "Kurang …" turun ke baris sendiri (dokumen 49 AU-9).
            Wrap(alignment: WrapAlignment.spaceBetween, spacing: EgSpace.s3, runSpacing: 2, children: [
              Text.rich(
                TextSpan(style: inter(400, 13, 18, color: EgColors.text2), children: [
                  TextSpan(text: _rp(have), style: inter(600, 13, 18, color: EgColors.text).copyWith(fontFeatures: tabular)),
                  TextSpan(text: ' dari ${_rp(rate)}'),
                ]),
              ),
              Text('Kurang ${_rp(left)}', style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
            ]),
          ]),
        ),
      ),
    );
  }
}

/// .goal — reward terdekat yang belum terjangkau. Tidak tampil bila tidak ada atau gagal dimuat.
class _GoalCard extends ConsumerWidget {
  const _GoalCard();
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final r = ref.watch(goalRewardProvider).value;
    if (r == null) return const SizedBox.shrink();
    final short = r.availability.shortfallPoints!;
    final progress = r.requiredPoints <= 0 ? 0.0 : ((r.requiredPoints - short) / r.requiredPoints).clamp(0.0, 1.0);
    return Padding(
      padding: const EdgeInsets.only(top: EgSpace.s4),
      child: Semantics(
        button: true,
        label: 'Target berikutnya: ${r.name}, kurang ${fmtPts(short)} poin',
        excludeSemantics: true,
        child: EgPressable(
          depth: 1.5,
          builder: (context, down) => Material(
            color: Colors.transparent,
            child: Ink(
              decoration: egCard(raised: !down),
              child: InkWell(
                borderRadius: BorderRadius.circular(EgRadius.lg),
                onTap: () => context.push('/reward/${r.id}'),
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(EgSpace.s3, EgSpace.s3, EgSpace.s2, EgSpace.s3),
                  child: Row(children: [
                    Container(
                      decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(EgRadius.md),
                        boxShadow: EgShadow.pill3d,
                      ),
                      child: ClipRRect(
                        borderRadius: BorderRadius.circular(EgRadius.md),
                        child: SizedBox.square(dimension: 58, child: RewardImage(r.imageUrl, iconSize: 26)),
                      ),
                    ),
                    const SizedBox(width: EgSpace.s3),
                    Expanded(
                      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                        Text('Target berikutnya', style: EgText.over),
                        const SizedBox(height: 2),
                        Text(r.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: inter(600, 15, 22, color: EgColors.title)),
                        const SizedBox(height: EgSpace.s2),
                        EgDepthBar(value: progress, height: 10),
                        const SizedBox(height: 6),
                        Row(children: [
                          Expanded(
                            child: Text.rich(
                              TextSpan(style: inter(400, 13, 18, color: EgColors.text2), children: [
                                const TextSpan(text: 'Kurang '),
                                TextSpan(text: fmtPts(short), style: inter(600, 12, 16, color: EgColors.text).copyWith(fontFeatures: tabular)),
                              ]),
                            ),
                          ),
                          Text('dari ${fmtPts(r.requiredPoints)}', style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
                        ]),
                      ]),
                    ),
                    const SizedBox(width: EgSpace.s1),
                    const EgIcon('i-chev-r', size: 20, color: EgColors.iconMuted),
                  ]),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _LinkSection extends StatelessWidget {
  const _LinkSection({required this.links});
  final List<MemberCustomerLink> links;

  MemberCustomerLink? _first(MemberCustomerLinkStatus s) {
    for (final l in links) {
      if (l.status == s) return l;
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final doc = _first(MemberCustomerLinkStatus.waitingMemberDocument);
    final pending = _first(MemberCustomerLinkStatus.pendingVerification);
    final linked = _first(MemberCustomerLinkStatus.linked);
    final rejected = _first(MemberCustomerLinkStatus.rejected);
    // Prinsip P2: kartu aksi paling atas. Yang butuh tindakan member didahulukan.
    final Widget? card = doc != null
        ? _ActionCard.doc(context, doc)
        : pending != null
            ? _ActionCard.wait(pending)
            : linked == null && rejected != null
                ? _ActionCard.rejected(context, rejected)
                : linked == null
                    ? _ActionCard.go(context)
                    : null;
    if (card == null) return const SizedBox.shrink();
    return Padding(padding: const EdgeInsets.only(bottom: EgSpace.s4), child: card);
  }
}

class _ActionCard extends StatelessWidget {
  const _ActionCard({required this.tone, required this.icon, required this.title, required this.body, this.reason, this.button});
  final String tone;
  final String icon;
  final String title;
  final List<InlineSpan> body;
  final String? reason;
  final Widget? button;

  static List<InlineSpan> _ident(MemberCustomerLink l) => [
        if (l.customerNo != null) ...[
          const TextSpan(text: 'No. Pelanggan '),
          TextSpan(text: l.customerNo, style: const TextStyle(fontFeatures: tabular)),
          const TextSpan(text: ' di '),
        ],
        TextSpan(text: l.company.name),
      ];

  factory _ActionCard.go(BuildContext context) => _ActionCard(
        tone: 'go',
        icon: 'i-idcard',
        title: 'Satu langkah lagi agar pembelian Anda menjadi poin',
        body: const [TextSpan(text: 'Hubungkan akun pelanggan Egafood Anda. Poin dari pembelian sebelumnya juga bisa ikut masuk.')],
        button: EgButton('Hubungkan sekarang', medium: true, onPressed: () => context.push('/akun-pelanggan')),
      );

  factory _ActionCard.wait(MemberCustomerLink l) => _ActionCard(
        tone: 'wait',
        icon: 'i-hourglass',
        title: 'Akun pelanggan sedang diverifikasi',
        body: [..._ident(l), const TextSpan(text: ' sedang diperiksa admin.')],
      );

  factory _ActionCard.doc(BuildContext context, MemberCustomerLink l) => _ActionCard(
        tone: 'wait',
        icon: 'i-doc',
        title: 'Tim Egafood meminta dokumen tambahan',
        body: [
          const TextSpan(text: 'Pengajuan '),
          ..._ident(l),
          const TextSpan(text: '.'),
          if (l.documentRequest?.dueAt != null) ...[
            const TextSpan(text: ' Kirim sebelum '),
            TextSpan(
                text: fmtDateTime(l.documentRequest!.dueAt!),
                style: inter(600, 13, 18).copyWith(fontFeatures: tabular)),
            const TextSpan(text: '.'),
          ],
        ],
        button: EgButton.secondary('Lihat permintaan', medium: true, onPressed: () => context.push('/status/${l.id}')),
      );

  factory _ActionCard.rejected(BuildContext context, MemberCustomerLink l) => _ActionCard(
        tone: 'err',
        icon: 'i-alert',
        title: 'Pengajuan belum bisa disetujui',
        body: _ident(l),
        reason: l.rejectedReasonLabel,
        button: EgButton.secondary('Ajukan ulang', medium: true, onPressed: () => context.push('/status/${l.id}')),
      );

  @override
  Widget build(BuildContext context) {
    final go = tone == 'go', wait = tone == 'wait', err = tone == 'err';
    final bg = wait ? EgColors.waitBg : EgColors.surface;
    const titleC = EgColors.title;
    final bodyC = wait ? EgExtra.onWaitBg : EgColors.text2;
    return Semantics(
      container: true,
      liveRegion: !go,
      child: Container(
        padding: const EdgeInsets.all(EgSpace.s4),
        decoration: BoxDecoration(
          color: bg,
          gradient: wait ? null : EgDepth.raised,
          borderRadius: BorderRadius.circular(EgRadius.lg),
          border: err
              ? Border.all(color: EgColors.err, width: 1.5)
              : go
                  ? Border.all(color: EgDepth.ring, width: 1.1)
                  : Border.all(color: EgColors.wait.withValues(alpha: .28)),
          boxShadow: EgShadow.e2,
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Container(
              width: 42,
              height: 42,
              decoration: BoxDecoration(
                color: go ? EgColors.primarySoft : err ? EgColors.errBg : Colors.white,
                gradient: go || wait ? EgDepth.tile : null,
                borderRadius: BorderRadius.circular(EgRadius.md),
                border: Border.all(color: EgDepth.specularTop),
                boxShadow: EgShadow.pill3d,
              ),
              alignment: Alignment.center,
              child: EgIcon(icon,
                  size: 20,
                  color: go ? EgColors.primary : err ? EgColors.err : EgColors.wait,
                  tint: go ? EgColors.or100 : null),
            ),
            const SizedBox(width: EgSpace.s3),
            Expanded(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(title, style: inter(600, 15, 22, color: titleC)),
                const SizedBox(height: 2),
                Text.rich(TextSpan(style: inter(400, 13, 18, color: bodyC), children: body)),
              ]),
            ),
          ]),
          if (reason != null) ...[
            const SizedBox(height: EgSpace.s3),
            Container(
              width: double.infinity,
              padding: const EdgeInsets.symmetric(horizontal: EgSpace.s3, vertical: EgSpace.s2),
              decoration: BoxDecoration(color: EgColors.errBg, borderRadius: BorderRadius.circular(EgRadius.sm)),
              child: Text('Alasan: $reason', style: inter(500, 13, 18, color: EgExtra.onErrBg)),
            ),
          ],
          if (button != null) ...[const SizedBox(height: EgSpace.s3), button!],
        ]),
      ),
    );
  }
}

class LinkRow extends StatelessWidget {
  const LinkRow(this.l, {super.key});
  final MemberCustomerLink l;

  @override
  Widget build(BuildContext context) {
    final (label, tone, icon) = switch (l.status) {
      MemberCustomerLinkStatus.linked => ('Terhubung', Tone.ok, 'i-check-circle'),
      MemberCustomerLinkStatus.pendingVerification => ('Diverifikasi', Tone.warn, 'i-hourglass'),
      MemberCustomerLinkStatus.waitingMemberDocument => ('Dokumen diminta', Tone.warn, 'i-doc'),
      MemberCustomerLinkStatus.rejected => ('Ditolak', Tone.err, 'i-x'),
      _ => ('Tidak aktif', Tone.info, 'i-lock'),
    };
    return InkWell(
      onTap: () => context.push('/status/${l.id}'),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
        child: Row(children: [
          const LeadIcon('i-building'),
          const SizedBox(width: EgSpace.s3),
          Expanded(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(l.company.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: inter(600, 14, 20, color: EgColors.text)),
              const SizedBox(height: 2),
              Text(l.customerNo == null ? 'Lewat nomor HP' : 'No. Pelanggan ${l.customerNo}',
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
              const SizedBox(height: EgSpace.s2),
              StatusChip(label, tone: tone, icon: icon),
            ]),
          ),
          const EgIcon('i-chev-r', size: 20, color: EgColors.iconMuted),
        ]),
      ),
    );
  }
}
