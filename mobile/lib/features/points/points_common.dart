// Bagian bersama Beranda, Transaksi, dan Riwayat poin (M-10–M-14, hi-fi design/hifi-beranda.html dan
// hifi-cokelat.html, dokumen 08): provider, label status transaksi, baris transaksi, dan baris riwayat poin.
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

/// Tiga transaksi terbaru untuk Beranda.
final recentTransactionsProvider = FutureProvider.autoDispose<List<MemberTransactionSummary>>((ref) async {
  return (await ref.watch(memberApiProvider).listTransactions(limit: 3)).data;
});

/// Perusahaan untuk filter M-12: dari akun pelanggan member (bukan daftar tetap, keputusan desain 3 dokumen 08).
final memberCompaniesProvider = FutureProvider.autoDispose<List<CompanyRef>>((ref) async {
  final links = await ref.watch(customerLinksProvider.future);
  final seen = <String>{};
  return [
    for (final l in links)
      if (l.status != MemberCustomerLinkStatus.unlinked && seen.add(l.company.databaseId)) l.company,
  ];
});

/// Status transaksi untuk member (dokumen 19 §2.1): teks, nada chip, ikon.
(String, Tone, String) txStatus(MemberTransactionStatus s) => switch (s) {
      MemberTransactionStatus.pending => ('Tertunda', Tone.warn, 'i-hourglass'),
      MemberTransactionStatus.available => ('Siap ditukar', Tone.ok, 'i-check-circle'),
      MemberTransactionStatus.onHold => ('Ditahan', Tone.info, 'i-lock'),
      MemberTransactionStatus.corrected => ('Dikoreksi', Tone.info, 'i-refresh'),
      MemberTransactionStatus.cancelled => ('Dibatalkan', Tone.info, 'i-x'),
      MemberTransactionStatus.unknown => ('Diproses', Tone.info, 'i-hourglass'),
    };

class TxChip extends StatelessWidget {
  const TxChip(this.status, {super.key});
  final MemberTransactionStatus status;
  @override
  Widget build(BuildContext context) {
    final (t, tone, icon) = txStatus(status);
    return StatusChip(t, tone: tone, icon: icon);
  }
}

/// Poin transaksi: "+453.888". Dibatalkan = poin awal dicoret (tidak hanya warna, keputusan desain 4 dokumen 08).
class TxPoints extends StatelessWidget {
  const TxPoints(this.status, this.points, this.original, {super.key, this.size = 15});
  final MemberTransactionStatus status;
  final int points;
  final int? original;
  final double size;
  @override
  Widget build(BuildContext context) {
    final cancelled = status == MemberTransactionStatus.cancelled;
    final shown = cancelled ? (original ?? points) : points;
    final color = cancelled
        ? EgColors.text2
        : status == MemberTransactionStatus.available
            ? EgColors.ok
            : EgColors.title;
    return Semantics(
      label: cancelled ? '${fmtPts(shown)} poin, dibatalkan' : '${fmtPts(shown)} poin',
      excludeSemantics: true,
      child: Text('+${fmtPts(shown)}',
          style: mont(800, size, size + 5, color: color).copyWith(
            fontFeatures: tabular,
            decoration: cancelled ? TextDecoration.lineThrough : null,
            decorationColor: EgColors.text2,
          )),
    );
  }
}

/// .li transaksi: ikon truk, nomor DO, perusahaan, chip status; poin dan tanggal di kanan.
class TxRow extends StatelessWidget {
  const TxRow(this.t, {super.key});
  final MemberTransactionSummary t;
  @override
  Widget build(BuildContext context) {
    final (label, _, _) = txStatus(t.status);
    return Semantics(
      button: true,
      label: '${t.doNumber}, ${t.company.name}, $label, ${fmtDayMonth(parseDay(t.transDate))}',
      child: InkWell(
        onTap: () => context.push('/transaksi/${t.id}'),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
          child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            const LeadIcon('i-truck'),
            const SizedBox(width: EgSpace.s3),
            Expanded(
              child: ExcludeSemantics(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Text(noBreak(t.doNumber), style: inter(600, 14, 20, color: EgColors.text).copyWith(fontFeatures: tabular)),
                  const SizedBox(height: 2),
                  Text(t.company.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: inter(400, 12, 16, color: EgColors.text2)),
                  const SizedBox(height: EgSpace.s2),
                  TxChip(t.status),
                ]),
              ),
            ),
            const SizedBox(width: EgSpace.s2),
            Column(crossAxisAlignment: CrossAxisAlignment.end, children: [
              TxPoints(t.status, t.points, t.originalPoints),
              const SizedBox(height: 2),
              ExcludeSemantics(
                child: Text(fmtDayMonth(parseDay(t.transDate)), style: EgText.cap.copyWith(fontFeatures: tabular)),
              ),
            ]),
          ]),
        ),
      ),
    );
  }
}

/// Kelompok daftar dalam Surface dengan garis pemisah.
class RowList extends StatelessWidget {
  const RowList(this.rows, {super.key});
  final List<Widget> rows;
  @override
  Widget build(BuildContext context) => Surface(
        child: Column(children: [
          for (var i = 0; i < rows.length; i++) ...[
            if (i > 0) const Divider(height: 1, indent: 68, color: EgColors.line),
            rows[i],
          ],
        ]),
      );
}

/// Judul kelompok (.grp t-over), mis. "November 2026".
class GroupTitle extends StatelessWidget {
  const GroupTitle(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.fromLTRB(EgSpace.s1, EgSpace.s5, 0, EgSpace.s2),
        child: Semantics(header: true, child: Text(text.toUpperCase(), style: EgText.over)),
      );
}

// ---------------------------------------------------------------- riwayat poin (M-14)

/// Entri pasangan di bucket Tertunda/Utang (mis. aktivasi = −Tertunda dan +Siap) tidak ditampilkan di "Semua",
/// agar satu perubahan poin tampil sebagai satu baris (hi-fi M-14).
bool ledgerMirror(MemberLedgerEntry e) =>
    (e.bucket == MemberLedgerEntryBucket.pending &&
        (e.entryType == MemberLedgerEntryEntryType.activation || e.entryType == MemberLedgerEntryEntryType.deactivation)) ||
    (e.bucket == MemberLedgerEntryBucket.debt && e.entryType == MemberLedgerEntryEntryType.debtOffset);

/// Teks dan ikon jenis entri (tanda +/− selalu disertai jenis dan ikon).
(String, String) ledgerLabel(MemberLedgerEntry e) {
  final pending = e.bucket == MemberLedgerEntryBucket.pending;
  return switch (e.entryType) {
    MemberLedgerEntryEntryType.earning => pending ? ('Poin tertunda', 'i-hourglass') : ('Poin siap ditukar', 'i-sparkle'),
    MemberLedgerEntryEntryType.activation => pending ? ('Pindah ke siap ditukar', 'i-sparkle') : ('Poin siap ditukar', 'i-sparkle'),
    MemberLedgerEntryEntryType.deactivation => ('Kembali tertunda', 'i-hourglass'),
    MemberLedgerEntryEntryType.redemption => ('Ditukar', 'i-redeem'),
    MemberLedgerEntryEntryType.redemptionReversal => ('Poin dikembalikan', 'i-refresh'),
    MemberLedgerEntryEntryType.bonus => ('Bonus', 'i-gift'),
    MemberLedgerEntryEntryType.adjustment =>
      e.relatedDocumentNo != null ? ('Dikoreksi · retur', 'i-refresh') : ('Koreksi poin', 'i-refresh'),
    MemberLedgerEntryEntryType.reversal => ('Dibatalkan', 'i-x'),
    MemberLedgerEntryEntryType.expiration => ('Kedaluwarsa', 'i-calendar'),
    MemberLedgerEntryEntryType.debtRecorded => ('Koreksi tertunda', 'i-alert'),
    MemberLedgerEntryEntryType.debtOffset => ('Pelunasan koreksi tertunda', 'i-refresh'),
    MemberLedgerEntryEntryType.unknown => ('Perubahan poin', 'i-corn'),
  };
}

/// .li riwayat: jenis, referensi · tanggal, perusahaan; poin bertanda dan saldo berjalan (hanya bucket siap ditukar,
/// keputusan desain 5 dokumen 08). [withDate] false untuk riwayat di detail transaksi (tanggal penuh).
class LedgerRow extends StatelessWidget {
  const LedgerRow(this.e, {super.key, this.compact = false});
  final MemberLedgerEntry e;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final (label, icon) = ledgerLabel(e);
    final ref = e.relatedDocumentNo ?? e.redemption?.redemptionNumber ?? e.transaction?.doNumber;
    final when = compact ? fmtDate(e.createdAt) : fmtDayMonth(e.createdAt);
    final sub = [if (ref != null) noBreak(ref), when].join(' · ');
    final company = compact ? null : e.transaction?.company?.name;
    final neg = e.points < 0;
    final avail = e.bucket == MemberLedgerEntryBucket.available;
    final target = e.transaction?.id != null
        ? '/transaksi/${e.transaction!.id}'
        : e.redemption?.id != null
            ? '/penukaran/${e.redemption!.id}'
            : null;
    final ptsText = '${neg ? '' : '+'}${fmtPts(e.points)}';
    final body = Padding(
      padding: EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: compact ? EgSpace.s2 + 2 : EgSpace.s3),
      child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
        LeadIcon(icon),
        const SizedBox(width: EgSpace.s3),
        Expanded(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text(label, style: inter(600, 14, 20, color: EgColors.text)),
            const SizedBox(height: 2),
            Text(sub, style: inter(400, 12, 16, color: EgColors.text2).copyWith(fontFeatures: tabular)),
            if (company != null) ...[
              const SizedBox(height: 2),
              Text(company, maxLines: 1, overflow: TextOverflow.ellipsis, style: inter(400, 12, 16, color: EgColors.text2)),
            ],
          ]),
        ),
        const SizedBox(width: EgSpace.s2),
        Column(crossAxisAlignment: CrossAxisAlignment.end, children: [
          Text(ptsText,
              style: mont(800, 15, 20, color: neg ? EgColors.err : avail ? EgColors.ok : EgColors.title)
                  .copyWith(fontFeatures: tabular)),
          if (!compact) ...[
            const SizedBox(height: 4),
            if (avail)
              Text('Saldo ${fmtPts(e.balanceAfter)}', style: EgText.cap.copyWith(fontFeatures: tabular))
            else if (e.bucket == MemberLedgerEntryBucket.pending && !neg)
              const StatusChip('Tertunda', tone: Tone.warn, icon: 'i-hourglass'),
          ],
        ]),
      ]),
    );
    final sem = '$label, ${neg ? 'minus' : 'plus'} ${fmtPts(e.points.abs())} poin, $sub'
        '${company != null ? ', $company' : ''}${avail && !compact ? ', saldo ${fmtPts(e.balanceAfter)}' : ''}';
    return Semantics(
      button: target != null && !compact,
      label: sem,
      excludeSemantics: true,
      child: target == null || compact ? body : InkWell(onTap: () => context.push(target), child: body),
    );
  }
}

// ---------------------------------------------------------------- skeleton & kosong

/// Skeleton berbentuk baris transaksi (M-12 memuat).
class RowSkeleton extends StatelessWidget {
  const RowSkeleton({super.key, this.rows = 3});
  final int rows;
  @override
  Widget build(BuildContext context) {
    Widget bar(double w, double h, {double r = 6}) => Container(
          width: w,
          height: h,
          decoration: BoxDecoration(color: EgColors.surfaceTint, borderRadius: BorderRadius.circular(r)),
        );
    return Semantics(
      label: 'Memuat',
      child: Surface(
        padding: const EdgeInsets.all(EgSpace.s4),
        child: Column(children: [
          for (var i = 0; i < rows; i++) ...[
            if (i > 0) const SizedBox(height: EgSpace.s6),
            Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
              bar(40, 40, r: 12),
              const SizedBox(width: EgSpace.s3),
              Expanded(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  FractionallySizedBox(widthFactor: .62, child: bar(double.infinity, 14)),
                  const SizedBox(height: EgSpace.s2),
                  FractionallySizedBox(widthFactor: .45, child: bar(double.infinity, 10)),
                  const SizedBox(height: EgSpace.s2),
                  bar(84, 22, r: 12),
                ]),
              ),
              bar(68, 14),
            ]),
          ],
        ]),
      ),
    );
  }
}

/// .empty — ilustrasi, judul, teks, tombol opsional.
class EmptyState extends StatelessWidget {
  const EmptyState({super.key, required this.art, required this.title, required this.body, this.action, this.icon, this.onAction});
  final String art;
  final String title;
  final String body;
  final String? action;
  final String? icon;
  final VoidCallback? onAction;
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.fromLTRB(EgSpace.s6, 72, EgSpace.s6, EgSpace.s6),
        child: Column(children: [
          EgArt(art, width: 120, height: 104),
          const SizedBox(height: EgSpace.s4),
          Text(title, textAlign: TextAlign.center, style: EgText.head20),
          const SizedBox(height: EgSpace.s2),
          Text(body, textAlign: TextAlign.center, style: EgText.lede),
          if (action != null) ...[
            const SizedBox(height: EgSpace.s5),
            EgButton.secondary(action!, medium: true, icon: icon, onPressed: onAction),
          ],
        ]),
      );
}

/// "Cara poin dihitung" (.howto). Persentase tidak ditulis di sini: mengikuti program dan tampil di rincian transaksi.
Future<void> showHowPointsWork(BuildContext context) => showEgDialog<void>(
      context,
      icon: 'i-info',
      title: 'Cara poin dihitung',
      body: 'Poin dihitung dari nilai pembelian produk program setelah diskon, dari Delivery Order atas nama akun '
          'pelanggan Anda yang terhubung. Persentasenya mengikuti program poin dan tercantum di rincian setiap transaksi. '
          'Poin tertunda menjadi siap ditukar setelah syarat program terpenuhi, misalnya faktur terkait lunas.',
      actions: const [('Mengerti', null)],
    );

// ---------------------------------------------------------------- paginasi & sheet pilihan

/// Pemuat daftar bercursor: halaman pertama, halaman berikutnya saat digulir, dan galat halaman pertama.
class PageLoader<T> extends ChangeNotifier {
  PageLoader(this.fetch);
  Future<(List<T>, String?)> Function(String? cursor) fetch;
  final items = <T>[];
  String? _cursor;
  bool loading = true;
  bool more = false;
  ApiException? error;
  int _gen = 0;
  bool _disposed = false;

  bool get hasMore => _cursor != null;

  Future<void> reload() async {
    final g = ++_gen;
    loading = true;
    error = null;
    _notify();
    try {
      final (list, next) = await fetch(null);
      if (g != _gen) return;
      items
        ..clear()
        ..addAll(list);
      _cursor = next;
    } catch (e) {
      if (g != _gen) return;
      error = ApiException.from(e);
    }
    loading = false;
    _notify();
  }

  Future<void> loadMore() async {
    if (loading || more || _cursor == null) return;
    final g = _gen;
    more = true;
    _notify();
    try {
      final (list, next) = await fetch(_cursor);
      if (g != _gen) return;
      items.addAll(list);
      _cursor = next;
    } catch (_) {
      // Halaman berikutnya gagal: dicoba lagi saat digulir lagi.
    } finally {
      if (g == _gen) {
        more = false;
        _notify();
      }
    }
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}

/// Bottom sheet pilihan tunggal: pilihan langsung diterapkan dan sheet tertutup (aturan library).
Future<T?> showOptionSheet<T>(BuildContext context,
    {required String title, String? lede, required List<(String, T, String?)> options, required T selected}) {
  return showModalBottomSheet<T>(
    context: context,
    useSafeArea: true,
    isScrollControlled: true,
    backgroundColor: EgColors.surface,
    barrierColor: EgColors.scrim,
    shape: const RoundedRectangleBorder(borderRadius: BorderRadius.vertical(top: Radius.circular(EgRadius.sheet))),
    builder: (c) => SafeArea(
      top: false,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s4, EgSpace.s2),
        child: Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          Center(
            child: Container(
              width: 32,
              height: 4,
              decoration: BoxDecoration(color: EgColors.lineStrong, borderRadius: BorderRadius.circular(2)),
            ),
          ),
          const SizedBox(height: EgSpace.s2),
          Row(children: [
            Expanded(child: Semantics(header: true, child: Text(title, style: mont(700, 18, 24, color: EgColors.title)))),
            EgIconButton('i-x', label: 'Tutup', onPressed: () => Navigator.of(c).pop()),
          ]),
          if (lede != null) Padding(padding: const EdgeInsets.only(bottom: 4), child: Text(lede, style: inter(400, 13, 18, color: EgColors.text2))),
          Flexible(
            child: ListView(shrinkWrap: true, children: [
              for (final (label, value, icon) in options)
                Semantics(
                  selected: value == selected,
                  button: true,
                  child: InkWell(
                    borderRadius: BorderRadius.circular(EgRadius.md),
                    onTap: () => Navigator.of(c).pop(value),
                    child: SizedBox(
                      height: 56,
                      child: Row(children: [
                        if (icon != null) ...[EgIcon(icon, size: 20, color: EgColors.primary), const SizedBox(width: 10)],
                        Expanded(child: Text(label, style: inter(500, 15, 20, color: EgColors.text))),
                        RadioDot(on: value == selected),
                      ]),
                    ),
                  ),
                ),
            ]),
          ),
        ]),
      ),
    ),
  );
}
