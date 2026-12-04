// Bagian bersama kelompok reward (M-15–M-20, hi-fi design/hifi-reward.html dan hifi-cokelat.html, dokumen 09):
// provider saldo dan kategori, koin poin, pil saldo, gambar reward, dan chip status penukaran.
import 'dart:math';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/generated/models.g.dart';
import '../../core/config.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';

/// Saldo poin (GET /membership/points). Nilai lama tetap tampil saat dimuat ulang.
final pointsProvider = FutureProvider.autoDispose<PointSummary>((ref) async {
  return (await ref.watch(memberApiProvider).getPoints()).data;
});

/// Kategori katalog aktif, urut sesuai admin.
final rewardCategoriesProvider = FutureProvider.autoDispose<List<RewardCategoriesResponseDataItem>>((ref) async {
  return (await ref.watch(memberApiProvider).rewardCategories()).data;
});

/// Penukaran yang sedang berjalan (untuk angka di tab "Penukaran saya").
final ongoingRedemptionsProvider = FutureProvider.autoDispose<List<MemberRedemption>>((ref) async {
  return (await ref.watch(memberApiProvider).listRedemptions(group: ListRedemptionsGroup.ongoing, limit: 100)).data;
});

/// Kunci Idempotency-Key baru: 32 karakter heksadesimal acak (kontrak: 16–100 karakter).
String newIdempotencyKey() {
  final r = Random.secure();
  return List.generate(16, (_) => r.nextInt(256).toRadixString(16).padLeft(2, '0')).join();
}

/// .coin — lingkaran oranye berikon koin poin.
class Coin extends StatelessWidget {
  const Coin({super.key, this.small = false});
  final bool small;
  @override
  Widget build(BuildContext context) {
    final d = small ? 20.0 : 24.0;
    return Container(
      width: d,
      height: d,
      decoration: const BoxDecoration(color: EgColors.point, shape: BoxShape.circle),
      alignment: Alignment.center,
      child: EgIcon('i-coin', size: small ? 13 : 15, stroke: small ? 2.4 : 2.2, color: EgColors.onAccent),
    );
  }
}

/// Angka poin dengan koin: "🌽 250.000".
class PointsText extends StatelessWidget {
  const PointsText(this.points, {super.key, this.size = 15, this.suffix = '', this.color, this.small = true});
  final int points;
  final double size;
  final String suffix;
  final Color? color;
  final bool small;
  @override
  Widget build(BuildContext context) => Row(mainAxisSize: MainAxisSize.min, children: [
        Coin(small: small),
        const SizedBox(width: 6),
        Flexible(
          child: Text('${fmtPts(points)}$suffix',
              style: inter(700, size, size + 6, color: color ?? EgColors.primaryInk).copyWith(fontFeatures: tabular)),
        ),
      ]);
}

/// .balpill — saldo siap ditukar di kanan atas layar Reward.
class BalancePill extends ConsumerWidget {
  const BalancePill({super.key});
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = ref.watch(pointsProvider).value;
    if (p == null) return const SizedBox(height: 36);
    return Semantics(
      label: 'Poin siap ditukar ${fmtPts(p.available)}',
      excludeSemantics: true,
      child: Container(
        height: 36,
        padding: const EdgeInsets.fromLTRB(6, 0, 12, 0),
        decoration: BoxDecoration(color: EgColors.primary, borderRadius: BorderRadius.circular(EgRadius.full)),
        child: Row(mainAxisSize: MainAxisSize.min, children: [
          const Coin(),
          const SizedBox(width: 6),
          Text(fmtPts(p.available), style: inter(600, 14, 20, color: Colors.white).copyWith(fontFeatures: tabular)),
        ]),
      ),
    );
  }
}

/// Gambar reward dari image_url (alamat tetap yang bisa di-cache, I5-3). Tanpa gambar: ikon hadiah.
class RewardImage extends StatelessWidget {
  const RewardImage(this.url, {super.key, this.iconSize = 40, this.dim = false, this.fit = BoxFit.cover});
  final String? url;
  final double iconSize;
  final bool dim;
  final BoxFit fit;
  @override
  Widget build(BuildContext context) {
    final fallback = Center(child: EgIcon('i-gift', size: iconSize, stroke: 1.5, color: EgColors.cr400, tint: EgColors.surfaceTint));
    final img = url == null
        ? fallback
        : Image.network(AppConfig.mediaUrl(url!), fit: fit, width: double.infinity, height: double.infinity,
            errorBuilder: (_, _, _) => fallback,
            loadingBuilder: (_, child, p) => p == null ? child : fallback);
    return DecoratedBox(
      // R-7: latar krem bercahaya dari kiri atas (.rw .img / .thumb).
      decoration: const BoxDecoration(
        gradient: RadialGradient(center: Alignment(-.4, -.6), radius: 1.2, colors: [Color(0xFFFFF9F1), Color(0xFFF3DFC4)]),
      ),
      child: dim ? Opacity(opacity: .5, child: img) : img,
    );
  }
}

/// Chip status penukaran (CL-5): Diajukan kuning, diproses/dikirim netral, Selesai hijau, Dibatalkan netral, Ditolak merah.
(String, Tone, String) redemptionStatus(RedemptionStatus s) => switch (s) {
      RedemptionStatus.requested => ('Diajukan', Tone.warn, 'i-hourglass'),
      RedemptionStatus.approved => ('Disetujui', Tone.info, 'i-check'),
      RedemptionStatus.processing => ('Diproses', Tone.info, 'i-box'),
      RedemptionStatus.shipped => ('Dikirim', Tone.info, 'i-truck'),
      RedemptionStatus.completed => ('Selesai', Tone.ok, 'i-check-circle'),
      RedemptionStatus.cancelled => ('Dibatalkan', Tone.info, 'i-x'),
      RedemptionStatus.rejected => ('Ditolak', Tone.err, 'i-alert'),
      RedemptionStatus.unknown => ('Diproses', Tone.info, 'i-hourglass'),
    };

class RedemptionChip extends StatelessWidget {
  const RedemptionChip(this.status, {super.key});
  final RedemptionStatus status;
  @override
  Widget build(BuildContext context) {
    final (t, tone, icon) = redemptionStatus(status);
    return StatusChip(t, tone: tone, icon: icon);
  }
}

/// .bar — progres poin terhadap kebutuhan reward.
class NeedBar extends StatelessWidget {
  const NeedBar({super.key, required this.have, required this.need, this.height = 4, this.color = EgColors.corn400});
  final int have;
  final int need;
  final double height;
  final Color color;
  @override
  Widget build(BuildContext context) {
    final v = need <= 0 ? 0.0 : (have / need).clamp(0.0, 1.0);
    // R-7: lintasan cekung, isian bergradien.
    return Container(
      height: height,
      decoration: BoxDecoration(gradient: EgDepth.well, borderRadius: BorderRadius.circular(height)),
      alignment: Alignment.centerLeft,
      child: FractionallySizedBox(
        widthFactor: v,
        heightFactor: 1,
        child: DecoratedBox(
          decoration: BoxDecoration(
            gradient: LinearGradient(
              begin: Alignment.topCenter,
              end: Alignment.bottomCenter,
              colors: [Color.lerp(color, Colors.white, .35)!, color],
            ),
            borderRadius: BorderRadius.circular(height),
          ),
        ),
      ),
    );
  }
}

/// .seg — dua tab (Katalog / Penukaran saya, Transaksi / Riwayat poin). [badge] tampil di tab kedua.
class SegTabs extends StatelessWidget {
  const SegTabs({super.key, required this.index, required this.onChanged, this.badge,
      this.labels = const ('Katalog', 'Penukaran saya')});
  final int index;
  final ValueChanged<int> onChanged;
  final int? badge;
  final (String, String) labels;
  @override
  Widget build(BuildContext context) {
    Widget tab(int i, String label) {
      final on = i == index;
      return Expanded(
        child: Semantics(
          selected: on,
          button: true,
          label: i == 1 && (badge ?? 0) > 0 ? '$label, $badge sedang diproses' : label,
          excludeSemantics: true,
          child: GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTap: () => onChanged(i),
            child: Container(
              decoration: BoxDecoration(
                color: on ? EgColors.surface : Colors.transparent,
                gradient: on ? EgDepth.tile : null,
                borderRadius: BorderRadius.circular(EgRadius.md),
                boxShadow: on ? EgShadow.e1 : null,
              ),
              alignment: Alignment.center,
              child: Row(mainAxisSize: MainAxisSize.min, children: [
                Text(label, style: inter(600, 14, 20, color: on ? EgColors.title : EgColors.text2)),
                if (i == 1 && (badge ?? 0) > 0) ...[
                  const SizedBox(width: 6),
                  Container(
                    constraints: const BoxConstraints(minWidth: 20),
                    height: 20,
                    padding: const EdgeInsets.symmetric(horizontal: 6),
                    decoration: BoxDecoration(color: EgColors.accent, borderRadius: BorderRadius.circular(10)),
                    alignment: Alignment.center,
                    child: Text('$badge', style: inter(600, 12, 16, color: EgColors.onAccent)),
                  ),
                ],
              ]),
            ),
          ),
        ),
      );
    }

    return Container(
      height: 48,
      padding: const EdgeInsets.all(4),
      decoration: BoxDecoration(
        gradient: EgDepth.well,
        borderRadius: BorderRadius.circular(EgRadius.lg),
        border: Border.all(color: EgDepth.ring),
      ),
      child: Row(children: [tab(0, labels.$1), tab(1, labels.$2)]),
    );
  }
}
