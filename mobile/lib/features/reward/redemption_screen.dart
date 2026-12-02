// M-20 Detail penukaran (hi-fi design/hifi-reward.html, dialog batalkan di components.html, rencana dokumen 37 §4).
// Langkah status dibangun dari riwayat server; pada pembatalan dan penolakan hanya langkah yang terjadi yang tampil.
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
import 'reward_common.dart';

final redemptionDetailProvider = FutureProvider.autoDispose.family<MemberRedemptionDetail, String>((ref, id) async {
  return (await ref.watch(memberApiProvider).getRedemption(id)).data;
});

class RedemptionDetailScreen extends ConsumerStatefulWidget {
  const RedemptionDetailScreen({super.key, required this.id});
  final String id;
  @override
  ConsumerState<RedemptionDetailScreen> createState() => _RedemptionDetailScreenState();
}

class _RedemptionDetailScreenState extends ConsumerState<RedemptionDetailScreen> {
  bool _busy = false;

  Future<void> _cancel(MemberRedemptionDetail d) async {
    final ok = await showEgDialog<bool>(
      context,
      title: 'Batalkan penukaran?',
      body: 'Poin ${fmtPts(d.pointsUsed)} akan dikembalikan penuh ke saldo Anda.',
      actions: const [('Kembali', false), ('Ya, batalkan', true)],
    );
    if (ok != true || !mounted) return;
    setState(() => _busy = true);
    try {
      await ref.read(memberApiProvider).cancelRedemption(d.id);
      ref.invalidate(pointsProvider);
      ref.invalidate(ongoingRedemptionsProvider);
      await ref.refresh(redemptionDetailProvider(d.id).future).then((_) {}, onError: (_) {});
      if (mounted) showEgSnack(context, 'Penukaran dibatalkan. Poin dikembalikan.', icon: 'i-check');
    } catch (e) {
      final x = ApiException.from(e);
      if (!mounted) return;
      if (x.code == ErrorCode.stateConflict) {
        ref.invalidate(redemptionDetailProvider(d.id));
        showEgSnack(context, 'Penukaran sudah disetujui sehingga tidak bisa dibatalkan.', error: true, icon: 'i-alert');
      } else {
        showEgSnack(context, x.userMessage, error: true, icon: x.isNetwork ? 'i-wifi-off' : 'i-alert');
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final a = ref.watch(redemptionDetailProvider(widget.id));
    return a.when(
      skipLoadingOnRefresh: true,
      loading: () => const EgPage(top: EgTopBar(), children: [LoadingBody()]),
      error: (e, _) => EgPage(top: const EgTopBar(), children: [
        ErrorBody(message: ApiException.from(e).userMessage, onRetry: () => ref.invalidate(redemptionDetailProvider(widget.id))),
      ]),
      data: (d) => _body(d),
    );
  }

  Widget _body(MemberRedemptionDetail d) {
    final refunded = d.pointsRefunded;
    final avail = ref.watch(pointsProvider).value?.available;
    final ended = d.status == RedemptionStatus.cancelled || d.status == RedemptionStatus.rejected;
    final footer = <Widget>[
      if (d.canCancel) ...[
        Text('Bisa dibatalkan selama belum disetujui. Poin dikembalikan penuh.',
            textAlign: TextAlign.center, style: inter(500, 13, 18, color: EgColors.text2)),
        EgButton('Batalkan penukaran', kind: EgButtonKind.danger, busy: _busy, onPressed: _busy ? null : () => _cancel(d)),
      ] else if (ended)
        EgButton('Lihat reward lain', kind: d.status == RedemptionStatus.rejected ? EgButtonKind.primary : EgButtonKind.secondary,
            onPressed: () => context.go('/reward')),
    ];
    return EgPage(
      top: EgTopBar(title: d.redemptionNumber, onBack: () => context.canPop() ? context.pop() : context.go('/reward?tab=penukaran')),
      footer: footer,
      footerStyle: FooterStyle.bar,
      onRefresh: () => ref.refresh(redemptionDetailProvider(d.id).future).then((_) {}, onError: (_) {}),
      children: [
        Surface(
          padding: const EdgeInsets.all(EgSpace.s3),
          child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            ClipRRect(
              borderRadius: BorderRadius.circular(EgRadius.md),
              child: SizedBox.square(dimension: 64, child: RewardImage(d.rewardImageUrl, iconSize: 28)),
            ),
            const SizedBox(width: EgSpace.s3),
            Expanded(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(d.rewardName, style: inter(600, 15, 22, color: EgColors.text)),
                const SizedBox(height: 2),
                Text('${fmtPts(d.pointsUsed)} poin · ${fmtDate(d.requestedAt)}',
                    style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
                const SizedBox(height: EgSpace.s2),
                RedemptionChip(d.status),
              ]),
            ),
          ]),
        ),
        if (d.status == RedemptionStatus.rejected && (d.rejectedReasonLabel ?? '').isNotEmpty) ...[
          const SizedBox(height: EgSpace.s3),
          Container(
            padding: const EdgeInsets.all(EgSpace.s4),
            decoration: BoxDecoration(
              color: EgColors.surface,
              borderRadius: BorderRadius.circular(EgRadius.md),
              border: const Border(left: BorderSide(color: EgColors.err, width: 4)),
            ),
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('Alasan dari tim Egafood', style: EgText.over),
              const SizedBox(height: 4),
              Text(d.rejectedReasonLabel!, style: inter(400, 14, 20, color: EgColors.text)),
            ]),
          ),
        ],
        if (ended && refunded != null && refunded > 0) ...[
          const SizedBox(height: EgSpace.s3),
          Semantics(
            liveRegion: true,
            child: AlertBox(
              avail == null ? 'Poin sudah kembali ke saldo siap ditukar.' : 'Poin siap ditukar Anda sekarang ${fmtPts(avail)}.',
              tone: Tone.ok,
              title: 'Poin ${fmtPts(refunded)} sudah dikembalikan',
            ),
          ),
        ],
        Padding(
          padding: const EdgeInsets.fromLTRB(EgSpace.s1, EgSpace.s4, 0, EgSpace.s2),
          child: Semantics(header: true, child: Text('Status penukaran', style: EgText.title)),
        ),
        EgSteps(_steps(d)),
        if (d.status == RedemptionStatus.shipped || d.status == RedemptionStatus.completed)
          if ((d.trackingNumber ?? '').isNotEmpty || (d.courier ?? '').isNotEmpty) ...[
            const SizedBox(height: EgSpace.s4),
            _Tracking(courier: d.courier, number: d.trackingNumber),
          ],
        if (d.shippingAddress != null && !ended) ...[
          const SizedBox(height: EgSpace.s4),
          Surface(
            padding: const EdgeInsets.all(EgSpace.s3),
            child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
              const LeadIcon('i-pin'),
              const SizedBox(width: EgSpace.s3),
              Expanded(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Text('Alamat pengiriman', style: EgText.over),
                  Text(d.shippingAddress!.recipientName, style: inter(600, 14, 20, color: EgColors.text)),
                  Text(fmtPhone(d.shippingAddress!.phoneE164), style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
                  Text(d.shippingAddress!.addressLine, style: inter(400, 13, 18, color: EgColors.text2)),
                  if ((d.shippingAddress!.notes ?? '').isNotEmpty)
                    Text('Catatan: ${d.shippingAddress!.notes}', style: inter(400, 13, 18, color: EgColors.text2)),
                ]),
              ),
            ]),
          ),
        ],
      ],
    );
  }

  static const _flow = [
    (RedemptionStatus.requested, 'Diajukan', 'i-hourglass'),
    (RedemptionStatus.approved, 'Disetujui', 'i-check'),
    (RedemptionStatus.processing, 'Diproses', 'i-box'),
    (RedemptionStatus.shipped, 'Dikirim', 'i-truck'),
    (RedemptionStatus.completed, 'Selesai', 'i-check-circle'),
  ];

  List<StepItem> _steps(MemberRedemptionDetail d) {
    DateTime? at(RedemptionStatus s) => d.history.where((h) => h.status == s).map((h) => h.at).firstOrNull;
    final ended = d.status == RedemptionStatus.cancelled || d.status == RedemptionStatus.rejected;
    if (ended) {
      // Hanya langkah yang benar-benar terjadi, lalu hasil akhir dan pengembalian poin.
      final out = <StepItem>[];
      for (final h in d.history) {
        final f = _flow.where((x) => x.$1 == h.status).firstOrNull;
        if (f != null) out.add(StepItem(EgStepState.done, 'i-check', f.$2, fmtDayTime(h.at)));
      }
      final endAt = at(d.status);
      out.add(d.status == RedemptionStatus.rejected
          ? StepItem(EgStepState.fail, 'i-x', 'Ditolak', endAt == null ? null : fmtDayTime(endAt))
          : StepItem(EgStepState.done, 'i-x', 'Dibatalkan oleh Anda', endAt == null ? null : fmtDayTime(endAt)));
      if ((d.pointsRefunded ?? 0) > 0) {
        out.add(StepItem(EgStepState.done, 'i-refresh', 'Poin dikembalikan',
            '+${fmtPts(d.pointsRefunded!)}${endAt == null ? '' : ' · ${fmtDayTime(endAt)}'}'));
      }
      return out;
    }
    final cur = _flow.indexWhere((x) => x.$1 == d.status);
    return [
      for (var i = 0; i < _flow.length; i++)
        () {
          final (s, title, icon) = _flow[i];
          final t = at(s);
          if (i < cur || (i == cur && s == RedemptionStatus.completed)) {
            return StepItem(EgStepState.done, 'i-check', title, t == null ? null : fmtDayTime(t));
          }
          if (i == cur) {
            final sub = switch (s) {
              RedemptionStatus.requested => 'Menunggu persetujuan admin',
              RedemptionStatus.approved => 'Menunggu diproses tim Egafood',
              RedemptionStatus.processing => 'Sedang disiapkan untuk dikirim',
              RedemptionStatus.shipped => 'Dalam perjalanan ke alamat Anda',
              _ => null,
            };
            return StepItem(EgStepState.now, icon, title, [?sub, if (t != null) fmtDayTime(t)].join(' · '));
          }
          return StepItem(EgStepState.next, icon, title);
        }(),
    ];
  }
}

class _Tracking extends StatelessWidget {
  const _Tracking({this.courier, this.number});
  final String? courier;
  final String? number;
  @override
  Widget build(BuildContext context) => Surface(
        padding: const EdgeInsets.fromLTRB(EgSpace.s3, EgSpace.s3, EgSpace.s1, EgSpace.s3),
        child: Row(children: [
          const LeadIcon('i-truck'),
          const SizedBox(width: EgSpace.s3),
          Expanded(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('Pengiriman', style: EgText.over),
              if ((courier ?? '').isNotEmpty) Text(courier!, style: inter(600, 14, 20, color: EgColors.text)),
              if ((number ?? '').isNotEmpty)
                Text('No. resi $number', style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
            ]),
          ),
          if ((number ?? '').isNotEmpty)
            EgIconButton('i-copy', label: 'Salin nomor resi', onPressed: () {
              Clipboard.setData(ClipboardData(text: number!));
              showEgSnack(context, 'Nomor resi disalin', icon: 'i-check');
            }),
        ]),
      );
}
