// M-12 Transaksi dan M-14 Riwayat poin (hi-fi design/hifi-beranda.html, dokumen 08). Satu tab dengan dua bagian.
// Filter status/perusahaan/periode memakai parameter API (status, database_id, from, to). Riwayat poin hanya bisa
// disaring per bucket (Siap ditukar / Tertunda) karena itu satu-satunya filter di API.
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../reward/reward_common.dart' show SegTabs;
import 'points_common.dart';

class TransactionsScreen extends StatefulWidget {
  const TransactionsScreen({super.key, this.initialTab = 0, this.initialStatus});
  final int initialTab;
  final MemberTransactionStatus? initialStatus;
  @override
  State<TransactionsScreen> createState() => _TransactionsScreenState();
}

class _TransactionsScreenState extends State<TransactionsScreen> {
  late int _tab = widget.initialTab;
  final _txKey = GlobalKey<_TxListState>();

  @override
  void didUpdateWidget(TransactionsScreen old) {
    super.didUpdateWidget(old);
    if (old.initialTab != widget.initialTab) _tab = widget.initialTab;
    if (old.initialStatus != widget.initialStatus && widget.initialStatus != null) {
      _txKey.currentState?.setStatus(widget.initialStatus);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
        backgroundColor: EgColors.bg,
        body: SafeArea(
          bottom: false,
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
            SizedBox(
              height: 64,
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: Semantics(header: true, child: Text('Transaksi', style: EgText.head)),
                ),
              ),
            ),
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
              child: SegTabs(index: _tab, labels: const ('Transaksi', 'Riwayat poin'), onChanged: (i) => setState(() => _tab = i)),
            ),
            Expanded(
              child: IndexedStack(index: _tab, children: [
                _TxList(key: _txKey, initialStatus: widget.initialStatus),
                const _History(),
              ]),
            ),
          ]),
        ),
      );
}

// ---------------------------------------------------------------- M-12

enum _Period { all, thisMonth, lastMonth, last3, thisYear }

(String, String?, String?) _periodRange(_Period p, DateTime now) {
  final first = DateTime(now.year, now.month);
  return switch (p) {
    _Period.all => ('Periode', null, null),
    _Period.thisMonth => ('Bulan ini', ymd(first), null),
    _Period.lastMonth => ('Bulan lalu', ymd(DateTime(now.year, now.month - 1)), ymd(first.subtract(const Duration(days: 1)))),
    _Period.last3 => ('3 bulan terakhir', ymd(DateTime(now.year, now.month - 2)), null),
    _Period.thisYear => ('Tahun ini', ymd(DateTime(now.year)), null),
  };
}

const _periodLabels = {
  _Period.all: 'Semua periode',
  _Period.thisMonth: 'Bulan ini',
  _Period.lastMonth: 'Bulan lalu',
  _Period.last3: '3 bulan terakhir',
  _Period.thisYear: 'Tahun ini',
};

class _TxList extends ConsumerStatefulWidget {
  const _TxList({super.key, this.initialStatus});
  final MemberTransactionStatus? initialStatus;
  @override
  ConsumerState<_TxList> createState() => _TxListState();
}

class _TxListState extends ConsumerState<_TxList> {
  late MemberTransactionStatus? _status = widget.initialStatus;
  CompanyRef? _company;
  _Period _period = _Period.all;
  final _scroll = ScrollController();
  late final _pages = PageLoader<MemberTransactionSummary>(_fetch);

  bool get _filtered => _status != null || _company != null || _period != _Period.all;

  Future<(List<MemberTransactionSummary>, String?)> _fetch(String? cursor) async {
    final (_, from, to) = _periodRange(_period, DateTime.now());
    final r = await ref.read(memberApiProvider).listTransactions(
        cursor: cursor, status: _status, databaseId: _company?.databaseId, from: from, to: to);
    return (r.data, r.meta.nextCursor);
  }

  @override
  void initState() {
    super.initState();
    _scroll.addListener(() {
      if (_scroll.position.extentAfter < 400) _pages.loadMore();
    });
    _pages.reload();
  }

  @override
  void dispose() {
    _scroll.dispose();
    _pages.dispose();
    super.dispose();
  }

  void setStatus(MemberTransactionStatus? s) {
    if (_status == s) return;
    setState(() => _status = s);
    _pages.reload();
  }

  Future<void> _pickCompany() async {
    final list = await ref.read(memberCompaniesProvider.future).catchError((_) => <CompanyRef>[]);
    if (!mounted) return;
    const all = '';
    final v = await showOptionSheet<String>(context,
        title: 'Perusahaan',
        lede: 'Perusahaan tempat akun pelanggan Anda terhubung.',
        selected: _company?.databaseId ?? all,
        options: [('Semua perusahaan', all, null), for (final c in list) (c.name, c.databaseId, 'i-building')]);
    if (v == null || !mounted) return;
    setState(() => _company = v == all ? null : list.firstWhere((c) => c.databaseId == v));
    _pages.reload();
  }

  Future<void> _pickPeriod() async {
    final v = await showOptionSheet<_Period>(context,
        title: 'Periode', selected: _period, options: [for (final p in _Period.values) (_periodLabels[p]!, p, null)]);
    if (v == null || !mounted) return;
    setState(() => _period = v);
    _pages.reload();
  }

  void _clear() {
    setState(() {
      _status = null;
      _company = null;
      _period = _Period.all;
    });
    _pages.reload();
  }

  @override
  Widget build(BuildContext context) {
    const chips = [
      ('Semua', null),
      ('Tertunda', MemberTransactionStatus.pending),
      ('Siap', MemberTransactionStatus.available),
      ('Dikoreksi', MemberTransactionStatus.corrected),
      ('Dibatalkan', MemberTransactionStatus.cancelled),
    ];
    return ListenableBuilder(
      listenable: _pages,
      builder: (context, _) {
        final p = _pages;
        // Hi-fi M-12 kosong: chip dan filter disembunyikan bila belum ada transaksi sama sekali.
        final none = !p.loading && p.error == null && p.items.isEmpty && !_filtered;
        final children = <Widget>[];
        if (p.loading) {
          children.add(const Padding(padding: EdgeInsets.only(top: EgSpace.s4), child: RowSkeleton()));
        } else if (p.error != null) {
          children.add(Padding(
              padding: const EdgeInsets.only(top: EgSpace.s6),
              child: ErrorBody(message: p.error!.userMessage, onRetry: p.reload)));
        } else if (p.items.isEmpty) {
          children.add(_filtered
              ? EmptyState(
                  art: 'ill-empty-receipt',
                  title: 'Tidak ada transaksi',
                  body: 'Belum ada transaksi yang cocok dengan filter ini.',
                  action: 'Hapus filter',
                  onAction: _clear)
              : EmptyState(
                  art: 'ill-empty-receipt',
                  title: 'Belum ada transaksi',
                  body: 'Poin muncul setelah faktur dari akun pelanggan Anda tercatat di sistem.',
                  action: 'Cara poin dihitung',
                  icon: 'i-info',
                  onAction: () => showHowPointsWork(context)));
        } else {
          // Dikelompokkan per bulan (keputusan desain 1 dokumen 08).
          String? month;
          var group = <Widget>[];
          void flush() {
            if (group.isNotEmpty) children.add(RowList(group));
            group = <Widget>[];
          }

          for (final t in p.items) {
            final m = fmtMonthYear(parseDay(t.transDate));
            if (m != month) {
              flush();
              children.add(GroupTitle(m));
              month = m;
            }
            group.add(TxRow(t));
          }
          flush();
          children.add(SizedBox(
            height: 72,
            child: p.more ? const Center(child: SizedBox.square(dimension: 24, child: CircularProgressIndicator(strokeWidth: 2.5, color: EgColors.primary))) : null,
          ));
        }
        final (periodLabel, _, _) = _periodRange(_period, DateTime.now());
        return RefreshIndicator(
          color: EgColors.primary,
          onRefresh: p.reload,
          child: ListView(
            controller: _scroll,
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s4, EgSpace.s6),
            children: [
              if (!none) ...[
                Padding(
                  padding: const EdgeInsets.only(top: EgSpace.s3),
                  child: SizedBox(
                    height: 40,
                    child: ListView(scrollDirection: Axis.horizontal, clipBehavior: Clip.none, children: [
                      for (final (label, s) in chips) EgChip(label, on: _status == s, onTap: () => setStatus(s)),
                    ]),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.only(top: EgSpace.s2),
                  child: Row(children: [
                    Flexible(child: _FilterButton(icon: 'i-building', label: _company?.name ?? 'Semua perusahaan',
                        semantics: 'Filter perusahaan: ${_company?.name ?? 'semua'}', onTap: _pickCompany)),
                    const SizedBox(width: EgSpace.s2),
                    Flexible(child: _FilterButton(icon: 'i-calendar', label: periodLabel,
                        semantics: 'Filter periode: ${_periodLabels[_period]}', onTap: _pickPeriod)),
                  ]),
                ),
              ],
              ...children,
            ],
          ),
        );
      },
    );
  }
}

/// .sortb — tombol filter dengan ikon dan panah.
class _FilterButton extends StatelessWidget {
  const _FilterButton({required this.icon, required this.label, required this.semantics, required this.onTap});
  final String icon;
  final String label;
  final String semantics;
  final VoidCallback onTap;
  @override
  Widget build(BuildContext context) => Semantics(
        button: true,
        label: semantics,
        excludeSemantics: true,
        child: Material(
          color: EgColors.surface,
          shape: StadiumBorder(side: const BorderSide(color: EgColors.lineStrong)),
          child: InkWell(
            customBorder: const StadiumBorder(),
            onTap: onTap,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(EgSpace.s3, 0, EgSpace.s2, 0),
              child: SizedBox(
                height: 40,
                child: Row(mainAxisSize: MainAxisSize.min, children: [
                  EgIcon(icon, size: 18, color: EgColors.primary),
                  const SizedBox(width: 6),
                  Flexible(child: Text(label, maxLines: 1, overflow: TextOverflow.ellipsis, style: inter(600, 13, 18, color: EgColors.primaryInk))),
                  const SizedBox(width: 2),
                  const EgIcon('i-chev-d', size: 18, color: EgColors.text2),
                ]),
              ),
            ),
          ),
        ),
      );
}

// ---------------------------------------------------------------- M-14

class _History extends ConsumerStatefulWidget {
  const _History();
  @override
  ConsumerState<_History> createState() => _HistoryState();
}

class _HistoryState extends ConsumerState<_History> {
  PointHistoryBucket? _bucket;
  final _scroll = ScrollController();
  late final _pages = PageLoader<MemberLedgerEntry>((cursor) async {
    final r = await ref.read(memberApiProvider).pointHistory(cursor: cursor, bucket: _bucket);
    return (r.data, r.meta.nextCursor);
  });

  @override
  void initState() {
    super.initState();
    _scroll.addListener(() {
      if (_scroll.position.extentAfter < 400) _pages.loadMore();
    });
    _pages.reload();
  }

  @override
  void dispose() {
    _scroll.dispose();
    _pages.dispose();
    super.dispose();
  }

  void _set(PointHistoryBucket? b) {
    if (_bucket == b) return;
    setState(() => _bucket = b);
    _pages.reload();
  }

  @override
  Widget build(BuildContext context) {
    const chips = [('Semua', null), ('Siap ditukar', PointHistoryBucket.available), ('Tertunda', PointHistoryBucket.pending)];
    return ListenableBuilder(
      listenable: _pages,
      builder: (context, _) {
        final p = _pages;
        final rows = _bucket == null ? p.items.where((e) => !ledgerMirror(e)).toList() : p.items;
        return RefreshIndicator(
          color: EgColors.primary,
          onRefresh: p.reload,
          child: ListView(
            controller: _scroll,
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s4, EgSpace.s6),
            children: [
              Padding(
                padding: const EdgeInsets.only(top: EgSpace.s3, bottom: EgSpace.s3),
                child: SizedBox(
                  height: 40,
                  child: ListView(scrollDirection: Axis.horizontal, clipBehavior: Clip.none, children: [
                    for (final (label, b) in chips) EgChip(label, on: _bucket == b, onTap: () => _set(b)),
                  ]),
                ),
              ),
              if (p.loading)
                const RowSkeleton()
              else if (p.error != null)
                Padding(padding: const EdgeInsets.only(top: EgSpace.s3), child: ErrorBody(message: p.error!.userMessage, onRetry: p.reload))
              else if (rows.isEmpty)
                EmptyState(
                    art: 'ill-empty-receipt',
                    title: 'Belum ada riwayat poin',
                    body: _bucket == null
                        ? 'Setiap poin yang masuk, ditukar, atau dikoreksi akan tercatat di sini.'
                        : 'Belum ada entri untuk pilihan ini.')
              else ...[
                RowList([for (final e in rows) LedgerRow(e)]),
                SizedBox(
                  height: 72,
                  child: p.more ? const Center(child: SizedBox.square(dimension: 24, child: CircularProgressIndicator(strokeWidth: 2.5, color: EgColors.primary))) : null,
                ),
              ],
            ],
          ),
        );
      },
    );
  }
}
