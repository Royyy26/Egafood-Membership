// M-10 Beranda (hi-fi design/hifi-cokelat.html M-10b dan hifi-beranda.html, dokumen 08 dan 41 §1): kartu member
// dengan saldo, pintasan, target reward berikutnya, kartu aksi akun pelanggan (bila perlu tindakan), dan transaksi
// terbaru. Banner promo dan tombol bantuan di hi-fi tidak dibangun (di luar I-6a). Daftar akun pelanggan ada di Profil.
import 'package:flutter_riverpod/flutter_riverpod.dart';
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

String categoryLabel(MembershipCategory c) => switch (c) {
      MembershipCategory.distributor => 'Distributor',
      MembershipCategory.agent => 'Agen',
      MembershipCategory.customer => 'Pelanggan',
      MembershipCategory.unknown => 'Member',
    };

class HomeScreen extends ConsumerWidget {
  const HomeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final m = ref.watch(sessionProvider).member;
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
      return ref.refresh(customerLinksProvider.future).then((_) {}, onError: (_) {});
    }

    if (m == null) {
      // Sesi dipulihkan tanpa profil (mis. sempat offline): muat profil sekali.
      WidgetsBinding.instance.addPostFrameCallback((_) => reload());
    }

    return Scaffold(
      backgroundColor: EgColors.bg,
      body: SafeArea(
        bottom: false,
        child: Column(children: [
          SizedBox(
            height: 72,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s3, 0),
              child: Row(children: [
                Container(
                  width: 44,
                  height: 44,
                  decoration: const BoxDecoration(
                    color: EgColors.primary,
                    shape: BoxShape.circle,
                    boxShadow: [BoxShadow(color: EgColors.accent, spreadRadius: 3.5), BoxShadow(color: EgColors.bg, spreadRadius: 2)],
                  ),
                  alignment: Alignment.center,
                  child: ExcludeSemantics(child: Text(initials(name), style: mont(700, 15, 18, color: EgColors.corn300))),
                ),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisSize: MainAxisSize.min, children: [
                    Text(greeting(DateTime.now()), style: EgText.cap),
                    Text(name, maxLines: 1, overflow: TextOverflow.ellipsis, style: mont(700, 17, 22, color: EgColors.title, ls: -.17)),
                  ]),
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
                  _MemberCard(member: m),
                  const SizedBox(height: EgSpace.s4),
                  Surface(
                    padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
                    child: Row(children: [
                      const LeadIcon('i-chart'),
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
                  const _QuickActions(),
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
                                child: Text('Belum ada transaksi. Poin muncul setelah Delivery Order dari akun pelanggan Anda tercatat.',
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

/// .mcard — saldo siap ditukar, status verifikasi, tertunda dan akan kedaluwarsa, pita kategori + ID member.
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
      label: 'Kartu member',
      child: Container(
        clipBehavior: Clip.antiAlias,
        decoration: BoxDecoration(color: EgColors.primary, borderRadius: BorderRadius.circular(EgRadius.xl), boxShadow: EgShadow.e3),
        child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          Padding(
            padding: const EdgeInsets.all(EgSpace.s4),
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Row(children: [
                Container(
                  width: 28,
                  height: 28,
                  padding: const EdgeInsets.all(2),
                  decoration: BoxDecoration(color: Colors.white, borderRadius: BorderRadius.circular(8)),
                  child: Image.asset('assets/images/egafood-logo.webp', fit: BoxFit.contain),
                ),
                const SizedBox(width: EgSpace.s2),
                Expanded(child: Text('Membership', style: mont(700, 14, 18, color: Colors.white))),
                if (verified)
                  Container(
                    height: 28,
                    padding: const EdgeInsets.fromLTRB(8, 0, 10, 0),
                    decoration: BoxDecoration(
                      color: EgColors.corn300.withValues(alpha: .12),
                      borderRadius: BorderRadius.circular(EgRadius.full),
                      border: Border.all(color: EgColors.corn300.withValues(alpha: .3)),
                    ),
                    child: Row(mainAxisSize: MainAxisSize.min, children: [
                      const EgIcon('i-shield', size: 16, color: EgColors.corn300),
                      const SizedBox(width: 4),
                      Text('Terverifikasi', style: inter(600, 12, 16, color: EgColors.corn300)),
                    ]),
                  ),
              ]),
              const SizedBox(height: EgSpace.s5),
              Text('POIN SIAP DITUKAR', style: EgText.over.copyWith(color: EgColors.onCard2)),
              const SizedBox(height: EgSpace.s1),
              if (p.hasError && v == null)
                Row(children: [
                  Expanded(child: Text('Saldo belum bisa dimuat.', style: inter(500, 14, 20, color: EgColors.onCard2))),
                  EgButton.text('Coba lagi', onPressed: () => ref.invalidate(pointsProvider)),
                ])
              else
                Semantics(
                  label: v == null ? 'Memuat saldo' : '${fmtPts(v.available)} poin siap ditukar',
                  excludeSemantics: true,
                  child: Row(crossAxisAlignment: CrossAxisAlignment.baseline, textBaseline: TextBaseline.alphabetic, children: [
                    Text(n(v?.available), style: EgText.display.copyWith(color: Colors.white, fontFeatures: tabular)),
                    const SizedBox(width: EgSpace.s2),
                    Text('poin', style: mont(600, 14, 18, color: EgColors.corn300)),
                  ]),
                ),
              const SizedBox(height: EgSpace.s4),
              Semantics(
                button: true,
                label: 'Lihat saldo poin. Tertunda ${n(v?.pending)}, akan kedaluwarsa ${fmtPts(expiring)}',
                excludeSemantics: true,
                child: Material(
                  color: Colors.white.withValues(alpha: .06),
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(EgRadius.md),
                    side: BorderSide(color: Colors.white.withValues(alpha: .08)),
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
                          Container(width: 1, height: 32, margin: const EdgeInsets.symmetric(horizontal: EgSpace.s3), color: Colors.white.withValues(alpha: .14)),
                          Expanded(child: _Stat(icon: 'i-calendar', label: 'Akan kedaluwarsa', value: v == null ? '–' : fmtPts(expiring))),
                          EgIcon('i-chev-r', size: 20, color: EgColors.onCard2),
                        ]),
                      ),
                    ),
                  ),
                ),
              ),
            ]),
          ),
          Container(
            height: 36,
            color: EgColors.accent,
            padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
            child: Row(children: [
              Expanded(
                child: Text('MEMBER ${categoryLabel(member?.category ?? MembershipCategory.unknown).toUpperCase()}',
                    style: inter(700, 11, 16, color: EgColors.onAccent, ls: 1.3)),
              ),
              Text(member?.membershipNumber ?? '',
                  style: mont(700, 13, 16, color: EgColors.onAccent, ls: .5).copyWith(fontFeatures: tabular)),
            ]),
          ),
        ]),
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
            Text(value, style: mont(700, 14, 20, color: Colors.white).copyWith(fontFeatures: tabular)),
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
    return Row(children: [
      for (final (icon, label, onTap) in items)
        Expanded(
          child: Semantics(
            button: true,
            label: label,
            excludeSemantics: true,
            child: InkWell(
              borderRadius: BorderRadius.circular(EgRadius.lg),
              onTap: onTap,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(0, EgSpace.s1, 0, EgSpace.s2),
                child: Column(children: [
                  Container(
                    width: 56,
                    height: 56,
                    decoration: BoxDecoration(
                      color: EgColors.surface,
                      borderRadius: BorderRadius.circular(18),
                      border: Border.all(color: EgColors.line),
                      boxShadow: EgShadow.e1,
                    ),
                    alignment: Alignment.center,
                    child: EgIcon(icon, size: 24, color: EgColors.primary, tint: EgColors.or100),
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
        child: Material(
          color: EgColors.surface,
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(EgRadius.lg), side: const BorderSide(color: EgColors.line)),
          clipBehavior: Clip.antiAlias,
          child: InkWell(
            onTap: () => context.push('/reward/${r.id}'),
            child: Padding(
              padding: const EdgeInsets.fromLTRB(EgSpace.s3, EgSpace.s3, EgSpace.s2, EgSpace.s3),
              child: Row(children: [
                ClipRRect(
                  borderRadius: BorderRadius.circular(EgRadius.md),
                  child: SizedBox.square(dimension: 56, child: RewardImage(r.imageUrl, iconSize: 26)),
                ),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text('TARGET BERIKUTNYA', style: EgText.over),
                    const SizedBox(height: 2),
                    Text(r.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: mont(700, 15, 20, color: EgColors.title)),
                    const SizedBox(height: EgSpace.s2),
                    ClipRRect(
                      borderRadius: BorderRadius.circular(4),
                      child: LinearProgressIndicator(
                        value: progress,
                        minHeight: 8,
                        color: EgColors.or600,
                        backgroundColor: EgColors.surfaceTint,
                      ),
                    ),
                    const SizedBox(height: 6),
                    Row(children: [
                      Expanded(
                        child: Text.rich(
                          TextSpan(style: inter(400, 12, 16, color: EgColors.text2), children: [
                            const TextSpan(text: 'Kurang '),
                            TextSpan(text: fmtPts(short), style: inter(600, 12, 16, color: EgColors.text).copyWith(fontFeatures: tabular)),
                          ]),
                        ),
                      ),
                      Text('dari ${fmtPts(r.requiredPoints)}', style: inter(400, 12, 16, color: EgColors.text2).copyWith(fontFeatures: tabular)),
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
        button: EgButton('Hubungkan sekarang', kind: EgButtonKind.accent, medium: true, onPressed: () => context.push('/akun-pelanggan')),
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
    final bg = go ? EgColors.primary : wait ? EgColors.waitBg : EgColors.surface;
    final titleC = go ? Colors.white : EgColors.title;
    final bodyC = go ? EgColors.onCard2 : wait ? EgExtra.onWaitBg : EgColors.text2;
    return Semantics(
      container: true,
      liveRegion: !go,
      child: Container(
        padding: const EdgeInsets.all(EgSpace.s4),
        decoration: BoxDecoration(
          color: bg,
          borderRadius: BorderRadius.circular(EgRadius.lg),
          border: err ? Border.all(color: EgColors.err, width: 1.5) : null,
          boxShadow: go ? EgShadow.e3 : null,
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Container(
              width: 40,
              height: 40,
              decoration: BoxDecoration(
                  color: go ? EgColors.accent : err ? EgColors.errBg : Colors.white, borderRadius: BorderRadius.circular(EgRadius.md)),
              alignment: Alignment.center,
              child: EgIcon(icon,
                  size: 20,
                  color: go ? EgColors.onAccent : err ? EgColors.err : EgColors.wait,
                  tint: go ? EgColors.corn300 : null),
            ),
            const SizedBox(width: EgSpace.s3),
            Expanded(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(title, style: mont(700, 15, 20, color: titleC)),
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
                  style: inter(400, 12, 16, color: EgColors.text2).copyWith(fontFeatures: tabular)),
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
