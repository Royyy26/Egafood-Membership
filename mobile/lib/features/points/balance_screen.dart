// M-11 Detail saldo (hi-fi design/hifi-beranda.html, dokumen 08). Semua angka dari GET /membership/points.
// Hanya baris Tertunda yang bisa ditekan (membuka Transaksi dengan filter Tertunda).
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../reward/reward_common.dart' show pointsProvider;

class BalanceScreen extends ConsumerWidget {
  const BalanceScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final a = ref.watch(pointsProvider);
    void back() => context.canPop() ? context.pop() : context.go('/beranda');
    final top = EgTopBar(title: 'Saldo poin', onBack: back);
    return a.when(
      skipLoadingOnRefresh: true,
      loading: () => EgPage(top: top, children: const [LoadingBody()]),
      error: (e, _) => EgPage(top: top, children: [
        Padding(
          padding: const EdgeInsets.only(top: EgSpace.s6),
          child: ErrorBody(message: ApiException.from(e).userMessage, onRetry: () => ref.invalidate(pointsProvider)),
        ),
      ]),
      data: (p) => _body(context, p, top, ref),
    );
  }

  Widget _body(BuildContext context, PointSummary p, Widget top, WidgetRef ref) {
    final expiring = p.expiringSoon.fold<int>(0, (s, e) => s + e.points);
    final first = p.expiringSoon.isEmpty
        ? null
        : p.expiringSoon.reduce((a, b) => a.expiresAt.isBefore(b.expiresAt) ? a : b);
    final blocked = switch (p.redeemBlockedReason) {
      PointSummaryRedeemBlockedReason.pendingCorrection => 'Penukaran dibuka kembali setelah koreksi tertunda lunas.',
      PointSummaryRedeemBlockedReason.accountNotVerified => 'Penukaran dibuka setelah akun Anda terverifikasi.',
      _ => null,
    };
    return EgPage(
      top: top,
      onRefresh: () => ref.refresh(pointsProvider.future).then((_) {}, onError: (_) {}),
      footerStyle: FooterStyle.bar,
      footer: [
        if (!p.canRedeem && blocked != null)
          Text(blocked, textAlign: TextAlign.center, style: inter(500, 13, 18, color: EgColors.text2)),
        EgButton('Tukar poin', onPressed: p.canRedeem ? () => context.go('/reward') : null),
      ],
      children: [
        if (p.pointDebt > 0) ...[
          Semantics(
            liveRegion: true,
            child: AlertBox(
              'Akan dipotong otomatis dari poin berikutnya yang siap ditukar.',
              tone: Tone.warn,
              title: 'Ada koreksi tertunda ${fmtPts(p.pointDebt)} poin',
              icon: 'i-alert',
            ),
          ),
          const SizedBox(height: EgSpace.s3),
        ],
        Surface(
          padding: const EdgeInsets.all(EgSpace.s4),
          child: Semantics(
            label: 'Poin siap ditukar ${fmtPts(p.available)}',
            excludeSemantics: true,
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('Poin siap ditukar', style: EgText.over),
              const SizedBox(height: 2),
              Row(crossAxisAlignment: CrossAxisAlignment.baseline, textBaseline: TextBaseline.alphabetic, children: [
                Text(fmtPts(p.available), style: inter(700, 34, 40, color: EgColors.title).copyWith(fontFeatures: tabular)),
                const SizedBox(width: 6),
                Text('poin', style: inter(600, 14, 20, color: EgColors.text2)),
              ]),
            ]),
          ),
        ),
        const SizedBox(height: EgSpace.s3),
        Surface(
          child: Column(children: [
            _Row(
              icon: 'i-hourglass',
              wait: true,
              title: 'Tertunda',
              sub: p.pending > 0 ? 'Menunggu syarat program terpenuhi' : 'Tidak ada transaksi tertunda',
              value: p.pending,
              onTap: p.pending > 0 ? () => context.go('/transaksi?status=PENDING') : null,
            ),
            if (p.onHold > 0) ...[
              const Divider(height: 1, indent: 68, color: EgColors.line),
              _Row(icon: 'i-lock', title: 'Ditahan', sub: 'Sedang ditinjau, belum bisa ditukar', value: p.onHold),
            ],
            const Divider(height: 1, indent: 68, color: EgColors.line),
            _Row(
              icon: 'i-calendar',
              title: 'Akan kedaluwarsa',
              sub: first == null
                  ? 'Tidak ada poin yang akan kedaluwarsa'
                  : '${fmtPts(first.points)} poin pada ${fmtDate(first.expiresAt)}',
              value: expiring,
            ),
            const Divider(height: 1, indent: 68, color: EgColors.line),
            _Row(icon: 'i-redeem', title: 'Sudah ditukar', sub: 'Total sejak bergabung', value: p.lifetimeRedeemed),
            const Divider(height: 1, indent: 68, color: EgColors.line),
            _Row(
              icon: 'i-sparkle',
              title: 'Total poin diperoleh',
              sub: p.pointDebt > 0 ? 'Setelah koreksi' : 'Termasuk yang masih tertunda',
              value: p.lifetimeEarned,
            ),
          ]),
        ),
        const SizedBox(height: EgSpace.s4),
        Container(
          padding: const EdgeInsets.all(EgSpace.s4),
          decoration: BoxDecoration(color: EgColors.surfaceTint, borderRadius: BorderRadius.circular(EgRadius.lg)),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Semantics(header: true, child: Text('Cara poin dihitung', style: EgText.title)),
            const SizedBox(height: 4),
            Text(
              'Poin dihitung dari nilai pembelian produk program setelah diskon, dari faktur atas nama akun '
              'pelanggan Anda. Nilai faktur dikumpulkan seperti tabungan: setiap kelipatan nilai yang ditentukan '
              'program menjadi 1 poin, sisanya disimpan untuk faktur berikutnya. Perubahan poin mengikuti '
              'sinkronisasi Accurate perusahaan; aplikasi memperbarui saldo otomatis saat dibuka kembali dan setiap '
              'lima menit saat aktif.',
              style: EgText.lede,
            ),
          ]),
        ),
        const SizedBox(height: EgSpace.s2),
        Text('Diperbarui ${fmtDayTime(p.dataAsOf)}', style: EgText.cap.copyWith(fontFeatures: tabular)),
      ],
    );
  }
}

class _Row extends StatelessWidget {
  const _Row({required this.icon, required this.title, required this.sub, required this.value, this.onTap, this.wait = false});
  final String icon;
  final String title;
  final String sub;
  final int value;
  final VoidCallback? onTap;
  final bool wait;
  @override
  Widget build(BuildContext context) {
    final body = Padding(
      padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
      child: Row(children: [
        wait
            ? Container(
                width: 40,
                height: 40,
                decoration: BoxDecoration(color: EgColors.waitBg, borderRadius: BorderRadius.circular(EgRadius.md)),
                alignment: Alignment.center,
                child: EgIcon(icon, size: 20, color: EgColors.wait),
              )
            : LeadIcon(icon),
        const SizedBox(width: EgSpace.s3),
        Expanded(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text(title, style: inter(600, 14, 20, color: EgColors.text)),
            Text(sub, style: inter(400, 13, 18, color: EgColors.text2)),
          ]),
        ),
        const SizedBox(width: EgSpace.s2),
        Text(fmtPts(value), style: inter(600, 17, 24, color: EgColors.title).copyWith(fontFeatures: tabular)),
        if (onTap != null) ...[const SizedBox(width: 4), const EgIcon('i-chev-r', size: 20, color: EgColors.iconMuted)],
      ]),
    );
    return Semantics(
      button: onTap != null,
      label: '$title ${fmtPts(value)} poin, $sub',
      excludeSemantics: true,
      child: onTap == null ? body : InkWell(onTap: onTap, child: body),
    );
  }
}
