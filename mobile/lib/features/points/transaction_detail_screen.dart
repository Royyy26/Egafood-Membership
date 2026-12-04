// M-13 Detail transaksi (hi-fi design/hifi-beranda.html, dokumen 08). Status poin dari timeline server, koreksi dan
// penahanan dari field correction/hold_reason, riwayat poin DO ini, dan rincian perhitungan dari calculation.
// "Tanya soal transaksi ini" membuka Bantuan dengan nomor DO (dokumen 46).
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
import 'points_common.dart';

final transactionDetailProvider = FutureProvider.autoDispose.family<MemberTransactionDetail, String>((ref, id) async {
  return (await ref.watch(memberApiProvider).getTransaction(id)).data;
});

class TransactionDetailScreen extends ConsumerWidget {
  const TransactionDetailScreen({super.key, required this.id});
  final String id;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final a = ref.watch(transactionDetailProvider(id));
    void back() => context.canPop() ? context.pop() : context.go('/transaksi');
    return a.when(
      skipLoadingOnRefresh: true,
      loading: () => EgPage(top: EgTopBar(title: 'Detail transaksi', onBack: back), children: const [LoadingBody()]),
      error: (e, _) {
        final x = ApiException.from(e);
        return EgPage(top: EgTopBar(title: 'Detail transaksi', onBack: back), children: [
          if (x.code == ErrorCode.notFound)
            const EmptyState(
                art: 'ill-empty-receipt',
                title: 'Transaksi tidak ditemukan',
                body: 'Transaksi ini tidak ada atau bukan milik akun Anda.')
          else
            Padding(
              padding: const EdgeInsets.only(top: EgSpace.s6),
              child: ErrorBody(message: x.userMessage, onRetry: () => ref.invalidate(transactionDetailProvider(id))),
            ),
        ]);
      },
      data: (d) => EgPage(
        top: EgTopBar(title: 'Detail transaksi', onBack: back),
        children: [
          _Summary(d),
          ..._notice(d),
          _title('Status poin'),
          EgSteps(_steps(d)),
          if (d.pointHistory.isNotEmpty) ...[
            _title('Riwayat poin transaksi ini'),
            _History(d.pointHistory),
          ],
          const SizedBox(height: EgSpace.s6),
          _Receipt(d),
          const SizedBox(height: EgSpace.s4),
          EgButton.text('Tanya soal transaksi ini', icon: 'i-headset',
              onPressed: () => context.push('/bantuan?transaksi=${Uri.encodeQueryComponent(d.doNumber)}')),
        ],
      ),
    );
  }

  static Widget _title(String t) => Padding(
        padding: const EdgeInsets.fromLTRB(EgSpace.s1, EgSpace.s5, 0, EgSpace.s2),
        child: Semantics(header: true, child: Text(t, style: EgText.title)),
      );

  /// Koreksi (RB-3) dan penahanan. Nama perusahaan dari data, bukan teks tetap.
  static List<Widget> _notice(MemberTransactionDetail d) {
    final out = <Widget>[];
    final c = d.correction;
    if (d.status == MemberTransactionStatus.cancelled) {
      final pendingOnly = d.pointHistory.every((e) => e.bucket != MemberLedgerEntryBucket.available);
      out.add(AlertBox(
        pendingOnly
            ? 'Poin dari faktur ini ikut dibatalkan. Poin ini belum siap ditukar, jadi saldo poin siap ditukar Anda tidak berkurang.'
            : 'Poin dari faktur ini ikut dibatalkan dan dikurangi dari saldo Anda.',
        title: 'Faktur dibatalkan oleh ${d.company.name}',
      ));
    } else if (d.status == MemberTransactionStatus.corrected && c != null) {
      final orig = d.originalPoints;
      final change = orig == null ? '' : ' dari ${fmtPts(orig)} menjadi ${fmtPts(d.points)} poin';
      out.add(AlertBox(switch (c.reason) {
        MemberTransactionDetailCorrectionReason.doRevised when c.documentNo != null =>
          'Poin dikoreksi$change karena ada retur ${noBreak(c.documentNo!)}. Poin dihitung ulang dari barang yang tidak diretur.',
        MemberTransactionDetailCorrectionReason.manual => 'Poin disesuaikan$change oleh pengelola program.',
        _ => 'Faktur ini direvisi oleh ${d.company.name}, sehingga poin dihitung ulang$change.',
      }));
    }
    if (d.status == MemberTransactionStatus.onHold || d.holdReason != null) {
      out.add(AlertBox(
        switch (d.holdReason) {
          MemberTransactionDetailHoldReason.mappingConflict =>
            'Poin ditahan sementara sampai kepemilikan akun pelanggan ini dipastikan. Kami kabari bila sudah selesai.',
          _ => 'Poin ditahan sementara karena data perusahaan sedang ditinjau. Kami kabari bila sudah selesai.',
        },
        tone: Tone.warn,
        title: 'Poin ditahan',
        icon: 'i-lock',
      ));
    }
    return [for (final w in out) Padding(padding: const EdgeInsets.only(top: EgSpace.s3), child: w)];
  }

  static (String, String) _stepLabel(MemberTransactionDetailTimelineItemStep s) => switch (s) {
        MemberTransactionDetailTimelineItemStep.invoiceIssued => ('Faktur terbit', 'i-doc'),
        MemberTransactionDetailTimelineItemStep.invoicePaid => ('Faktur lunas', 'i-wallet'),
        MemberTransactionDetailTimelineItemStep.adminValidated => ('Divalidasi admin', 'i-shield'),
        MemberTransactionDetailTimelineItemStep.pointsAvailable => ('Poin siap ditukar', 'i-sparkle'),
        MemberTransactionDetailTimelineItemStep.unknown => ('Diproses', 'i-hourglass'),
      };

  static List<StepItem> _steps(MemberTransactionDetail d) {
    final cancelled = d.status == MemberTransactionStatus.cancelled;
    final held = d.status == MemberTransactionStatus.onHold;
    final out = <StepItem>[];
    var current = false;
    for (final t in d.timeline) {
      final (label, icon) = _stepLabel(t.step);
      if (t.done) {
        out.add(StepItem(EgStepState.done, icon, label, t.at == null ? null : fmtDate(t.at!)));
      } else if (cancelled) {
        continue; // langkah yang tidak akan terjadi tidak ditampilkan
      } else if (!current) {
        current = true;
        out.add(StepItem(held ? EgStepState.fail : EgStepState.now, held ? 'i-lock' : icon, label, held ? 'Ditahan sementara' : 'Menunggu'));
      } else {
        out.add(StepItem(EgStepState.next, icon, label));
      }
    }
    if (cancelled) out.add(const StepItem(EgStepState.fail, 'i-x', 'Poin dibatalkan'));
    return out;
  }
}

/// .dsum — chip perusahaan dan status, poin besar, nomor DO dengan salin, tanggal kirim.
class _Summary extends StatelessWidget {
  const _Summary(this.d);
  final MemberTransactionDetail d;
  @override
  Widget build(BuildContext context) {
    final cancelled = d.status == MemberTransactionStatus.cancelled;
    final shown = cancelled ? (d.originalPoints ?? d.points) : d.points;
    Widget kv(String k, Widget v, {bool top = false}) => Container(
          decoration: top ? const BoxDecoration(border: Border(top: BorderSide(color: EgColors.line))) : null,
          constraints: const BoxConstraints(minHeight: 48),
          child: Row(children: [
            Expanded(child: Text(k, style: inter(400, 13, 18, color: EgColors.text2))),
            v,
          ]),
        );
    return Surface(
      raised: true,
      padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s4, EgSpace.s4, EgSpace.s2),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Wrap(spacing: EgSpace.s2, runSpacing: EgSpace.s2, crossAxisAlignment: WrapCrossAlignment.center, children: [
          CoChip(d.company.name),
          TxChip(d.status),
        ]),
        const SizedBox(height: EgSpace.s4),
        Text('Poin dari transaksi ini', style: EgText.cap),
        const SizedBox(height: 2),
        Semantics(
          label: '${fmtPts(shown)} poin${cancelled ? ', dibatalkan' : ''}',
          excludeSemantics: true,
          child: Row(crossAxisAlignment: CrossAxisAlignment.baseline, textBaseline: TextBaseline.alphabetic, children: [
            Text('+${fmtPts(shown)}',
                style: inter(700, 34, 40, color: cancelled ? EgColors.text2 : EgColors.point).copyWith(
                  fontFeatures: tabular,
                  shadows: cancelled ? null : const [Shadow(color: Colors.white, offset: Offset(0, 1))],
                  decoration: cancelled ? TextDecoration.lineThrough : null,
                  decorationColor: EgColors.text2,
                )),
            const SizedBox(width: 6),
            Text('poin', style: inter(600, 14, 20, color: EgColors.text2)),
          ]),
        ),
        const SizedBox(height: EgSpace.s3),
        kv(
          'No. Faktur',
          Row(mainAxisSize: MainAxisSize.min, children: [
            Text(noBreak(d.doNumber), style: inter(600, 14, 20, color: EgColors.text).copyWith(fontFeatures: tabular)),
            EgIconButton('i-copy', label: 'Salin nomor faktur', onPressed: () {
              Clipboard.setData(ClipboardData(text: d.doNumber));
              showEgSnack(context, 'Nomor faktur disalin', icon: 'i-check');
            }),
          ]),
        ),
        kv('Tanggal kirim', Text(fmtDate(parseDay(d.transDate)), style: inter(600, 14, 20, color: EgColors.text).copyWith(fontFeatures: tabular)),
            top: true),
      ]),
    );
  }
}

/// Entri poin DO ini dan poin bersih (hanya entri yang mengubah saldo; entri pasangan disembunyikan).
class _History extends StatelessWidget {
  const _History(this.list);
  final List<MemberLedgerEntry> list;
  @override
  Widget build(BuildContext context) {
    final rows = list.where((e) => !ledgerMirror(e)).toList();
    // Poin bersih = jumlah entri yang menambah atau mengurangi poin DO ini (aktivasi hanya memindah bucket).
    final net = rows
        .where((e) =>
            e.entryType != MemberLedgerEntryEntryType.activation && e.entryType != MemberLedgerEntryEntryType.deactivation)
        .fold<int>(0, (s, e) => s + e.points);
    return Surface(
      child: Column(children: [
        for (var i = 0; i < rows.length; i++) ...[
          if (i > 0) const Divider(height: 1, indent: 68, color: EgColors.line),
          LedgerRow(rows[i], compact: true),
        ],
        Container(
          decoration: const BoxDecoration(border: Border(top: BorderSide(color: EgColors.line))),
          padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
          child: Row(children: [
            Expanded(child: Text('Poin bersih', style: inter(600, 14, 20, color: EgColors.text))),
            Text(fmtPts(net), style: inter(600, 15, 22, color: EgColors.title).copyWith(fontFeatures: tabular)),
          ]),
        ),
      ]),
    );
  }
}

/// .receipt — baris produk program, potongan, nilai dihitung, persentase, poin.
class _Receipt extends StatelessWidget {
  const _Receipt(this.d);
  final MemberTransactionDetail d;

  static bool _zero(String? v) => v == null || (double.tryParse(v) ?? 0) == 0;

  @override
  Widget build(BuildContext context) {
    final c = d.calculation;
    Widget calc(String k, String v, {bool strong = false}) => Padding(
          padding: const EdgeInsets.symmetric(vertical: 4),
          child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Expanded(child: Text(k, style: inter(strong ? 600 : 400, 13, 18, color: strong ? EgColors.text : EgColors.text2))),
            const SizedBox(width: EgSpace.s2),
            Text(v, style: inter(600, 13, 18, color: EgColors.text).copyWith(fontFeatures: tabular)),
          ]),
        );
    final returnNo = d.correction?.documentNo;
    return Container(
      decoration: BoxDecoration(
        color: EgColors.surface,
        borderRadius: BorderRadius.circular(EgRadius.lg),
        border: Border.all(color: EgColors.line),
      ),
      padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s2, EgSpace.s4),
      child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
        Row(children: [
          Expanded(child: Semantics(header: true, child: Text('Rincian perhitungan', style: inter(600, 15, 22, color: EgColors.title)))),
          EgIconButton('i-info', label: 'Cara poin dihitung', onPressed: () => showHowPointsWork(context)),
        ]),
        Padding(
          padding: const EdgeInsets.only(right: EgSpace.s2),
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
            if (d.lines.isEmpty)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: EgSpace.s2),
                child: Text('Tidak ada produk program di faktur ini.', style: inter(400, 13, 18, color: EgColors.text2)),
              ),
            for (final l in d.lines)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: EgSpace.s2),
                child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  const LeadIcon('i-box'),
                  const SizedBox(width: EgSpace.s3),
                  Expanded(
                    child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                      Text(l.itemName, style: inter(600, 14, 20, color: EgColors.text)),
                      Text('${fmtQty(l.quantity)}${l.unitName == null ? '' : ' ${l.unitName}'}',
                          style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
                      const SizedBox(height: 4),
                      Text('Termasuk program', style: inter(600, 12, 16, color: EgColors.ok)),
                    ]),
                  ),
                  const SizedBox(width: EgSpace.s2),
                  Text(fmtRp(l.eligibleAmount), style: inter(600, 14, 20, color: EgColors.text).copyWith(fontFeatures: tabular)),
                ]),
              ),
            const Padding(padding: EdgeInsets.symmetric(vertical: EgSpace.s2), child: _Dash()),
            calc('Nilai pembelian', fmtRp(c.grossAmount)),
            if (!_zero(c.lineDiscountAmount)) calc('Diskon barang', fmtRp(c.lineDiscountAmount, negative: true)),
            if (!_zero(c.headerDiscountAlloc)) calc('Porsi diskon faktur', fmtRp(c.headerDiscountAlloc, negative: true)),
            if (!_zero(c.returnedAmount))
              calc(returnNo == null ? 'Retur' : 'Retur ${noBreak(returnNo)}', fmtRp(c.returnedAmount!, negative: true)),
            calc('Nilai yang dihitung', fmtRp(c.eligibleAmount), strong: true),
            const SizedBox(height: EgSpace.s3),
            EgWell(
              soft: true,
              padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s4, EgSpace.s3),
              child: Row(children: [
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text(_zero(c.rupiahPerPoint) ? 'Tabungan poin' : 'Tabungan · setiap ${fmtRp(c.rupiahPerPoint)} = 1 poin',
                        style: EgText.cap),
                    Text('Poin', style: inter(600, 14, 20, color: EgColors.text)),
                  ]),
                ),
                Text(fmtPts(c.targetPoints), style: inter(650, 20, 28, color: EgColors.point).copyWith(fontFeatures: tabular)),
              ]),
            ),
          ]),
        ),
      ]),
    );
  }
}

class _Dash extends StatelessWidget {
  const _Dash();
  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, c) => Row(
          children: List.generate((c.maxWidth / 8).floor(), (_) => Container(width: 4, height: 1, margin: const EdgeInsets.only(right: 4), color: EgColors.lineStrong)),
        ),
      );
}
