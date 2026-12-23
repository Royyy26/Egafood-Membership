// M-15 Katalog reward dan M-19 Penukaran saya (hi-fi design/hifi-reward.html, rencana dokumen 37 §4).
// Satu layar dengan dua tab; saldo di kanan atas dimuat terpisah dari katalog. Urutan "Terdekat" di hi-fi
// tidak dibangun karena API katalog tidak punya parameter urutan (urutan mengikuti admin).
import 'dart:async';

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

class RewardScreen extends ConsumerStatefulWidget {
  const RewardScreen({super.key, this.initialTab = 0});
  final int initialTab;
  @override
  ConsumerState<RewardScreen> createState() => _RewardScreenState();
}

class _RewardScreenState extends ConsumerState<RewardScreen> {
  late int _tab = widget.initialTab;

  @override
  void didUpdateWidget(RewardScreen old) {
    super.didUpdateWidget(old);
    if (old.initialTab != widget.initialTab) _tab = widget.initialTab;
  }

  @override
  Widget build(BuildContext context) {
    final ongoing = ref.watch(ongoingRedemptionsProvider).value?.length;
    return Scaffold(
      backgroundColor: EgColors.bg,
      body: SafeArea(
        bottom: false,
        child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          SizedBox(
            height: 64,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
              child: Row(children: [
                Expanded(child: Semantics(header: true, child: Text('Reward', style: EgText.head))),
                const BalancePill(),
              ]),
            ),
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
            child: SegTabs(index: _tab, badge: ongoing, onChanged: (i) => setState(() => _tab = i)),
          ),
          Expanded(
            child: IndexedStack(index: _tab, children: [
              const _Catalog(),
              _MyRedemptions(onBrowse: () => setState(() => _tab = 0)),
            ]),
          ),
        ]),
      ),
    );
  }
}

// ---------------------------------------------------------------- M-15

class _Catalog extends ConsumerStatefulWidget {
  const _Catalog();
  @override
  ConsumerState<_Catalog> createState() => _CatalogState();
}

class _CatalogState extends ConsumerState<_Catalog> with WidgetsBindingObserver {
  static const _refreshInterval = Duration(minutes: 5);
  String? _cat;
  bool _affordable = false;
  final _items = <MemberReward>[];
  String? _cursor;
  bool _loading = true;
  bool _more = false;
  ApiException? _err;
  int _gen = 0;
  final _scroll = ScrollController();
  Timer? _refreshTimer;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    if (WidgetsBinding.instance.lifecycleState == AppLifecycleState.resumed) {
      _startRefreshTimer();
    }
    _scroll.addListener(() {
      if (_scroll.position.extentAfter < 400) _loadMore();
    });
    _load();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _refreshTimer?.cancel();
    _scroll.dispose();
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      _load();
      _startRefreshTimer();
    } else {
      _refreshTimer?.cancel();
      _refreshTimer = null;
    }
  }

  void _startRefreshTimer() {
    _refreshTimer ??= Timer.periodic(_refreshInterval, (_) => _load());
  }

  Future<void> _load() async {
    final g = ++_gen;
    setState(() {
      _loading = true;
      _err = null;
    });
    try {
      final r = await ref.read(memberApiProvider).listRewards(categoryId: _cat, affordable: _affordable ? true : null);
      if (!mounted || g != _gen) return;
      setState(() {
        _items
          ..clear()
          ..addAll(r.data);
        _cursor = r.meta.nextCursor;
        _loading = false;
      });
    } catch (e) {
      if (!mounted || g != _gen) return;
      setState(() {
        _err = ApiException.from(e);
        _loading = false;
      });
    }
  }

  Future<void> _loadMore() async {
    if (_loading || _more || _cursor == null) return;
    final g = _gen;
    setState(() => _more = true);
    try {
      final r = await ref.read(memberApiProvider).listRewards(cursor: _cursor, categoryId: _cat, affordable: _affordable ? true : null);
      if (!mounted || g != _gen) return;
      setState(() {
        _items.addAll(r.data);
        _cursor = r.meta.nextCursor;
      });
    } catch (_) {
      // Halaman berikutnya gagal: coba lagi saat digulir lagi.
    } finally {
      if (mounted && g == _gen) setState(() => _more = false);
    }
  }

  Future<void> _refresh() async {
    ref.invalidate(pointsProvider);
    ref.invalidate(ongoingRedemptionsProvider);
    await _load();
  }

  void _setCat(String? id) {
    if (_cat == id) return;
    _cat = id;
    _load();
  }

  @override
  Widget build(BuildContext context) {
    final cats = ref.watch(rewardCategoriesProvider).value ?? const [];
    final points = ref.watch(pointsProvider).value;
    final catName = cats.where((c) => c.id == _cat).map((c) => c.name).firstOrNull;
    return RefreshIndicator(
      color: EgColors.primary,
      onRefresh: _refresh,
      child: CustomScrollView(controller: _scroll, physics: const AlwaysScrollableScrollPhysics(), slivers: [
        SliverToBoxAdapter(
          child: Padding(
            padding: const EdgeInsets.only(top: EgSpace.s3),
            child: SizedBox(
              height: 40,
              child: ListView(scrollDirection: Axis.horizontal, clipBehavior: Clip.none, padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4), children: [
                EgChip('Semua', on: _cat == null, onTap: () => _setCat(null)),
                for (final c in cats) EgChip(c.name, on: _cat == c.id, onTap: () => _setCat(c.id)),
              ]),
            ),
          ),
        ),
        SliverToBoxAdapter(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s4, 0),
            child: MergeSemantics(
              child: Row(children: [
                Switch(
                  value: _affordable,
                  activeThumbColor: Colors.white,
                  activeTrackColor: EgColors.primary,
                  inactiveThumbColor: EgColors.text2,
                  inactiveTrackColor: EgColors.bg,
                  trackOutlineColor: WidgetStateProperty.resolveWith((s) => s.contains(WidgetState.selected) ? Colors.transparent : EgColors.text2),
                  onChanged: (v) {
                    _affordable = v;
                    _load();
                  },
                ),
                const SizedBox(width: EgSpace.s2),
                Text('Poin saya cukup', style: inter(500, 14, 20, color: EgColors.text)),
              ]),
            ),
          ),
        ),
        if (points?.redeemBlockedReason != null)
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s4, 0),
              child: _BlockedNote(points!),
            ),
          ),
        if (_loading)
          const _SkeletonGrid()
        else if (_err != null)
          SliverToBoxAdapter(
            child: Padding(padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4), child: ErrorBody(message: _err!.userMessage, onRetry: _load)),
          )
        else if (_items.isEmpty)
          SliverToBoxAdapter(
            child: _Empty(
              title: _affordable
                  ? (catName == null ? 'Belum ada yang bisa ditukar' : 'Belum ada yang bisa ditukar di kategori ini')
                  : (catName == null ? 'Belum ada reward' : 'Belum ada reward di kategori ini'),
              body: _affordable
                  ? 'Matikan filter "Poin saya cukup" untuk melihat semua reward${catName == null ? '' : ' $catName'}, termasuk yang sedang Anda kumpulkan poinnya.'
                  : 'Reward baru akan tampil di sini setelah tersedia.',
              action: _affordable ? 'Tampilkan semua reward' : null,
              onAction: () {
                _affordable = false;
                _load();
              },
            ),
          )
        else ...[
          SliverPadding(
            padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s4, 0),
            sliver: SliverGrid(
              gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
                  crossAxisCount: 2, mainAxisSpacing: EgSpace.s3, crossAxisSpacing: EgSpace.s3, mainAxisExtent: 264),
              delegate: SliverChildBuilderDelegate((_, i) => RewardCard(_items[i]), childCount: _items.length),
            ),
          ),
          SliverToBoxAdapter(
            child: SizedBox(
              height: 72,
              child: _more ? const Center(child: SizedBox.square(dimension: 24, child: CircularProgressIndicator(strokeWidth: 2.5, color: EgColors.primary))) : null,
            ),
          ),
        ],
      ]),
    );
  }
}

/// Penukaran terkunci untuk semua reward (akun belum terverifikasi atau ada koreksi poin tertunda).
class _BlockedNote extends StatelessWidget {
  const _BlockedNote(this.p);
  final PointSummary p;
  @override
  Widget build(BuildContext context) => switch (p.redeemBlockedReason!) {
        PointSummaryRedeemBlockedReason.pendingCorrection => AlertBox(
            'Akan dipotong otomatis dari poin berikutnya yang siap ditukar. Selama itu, penukaran belum bisa dilakukan.',
            tone: Tone.warn,
            title: 'Ada koreksi tertunda ${fmtPts(p.pointDebt)} poin'),
        _ => const AlertBox('Penukaran reward bisa dilakukan setelah akun Anda diverifikasi tim Egafood.',
            tone: Tone.warn, title: 'Akun belum terverifikasi', icon: 'i-hourglass'),
      };
}

/// .rw — kartu reward di grid katalog.
class RewardCard extends StatelessWidget {
  const RewardCard(this.r, {super.key});
  final MemberReward r;
  @override
  Widget build(BuildContext context) {
    final out = r.availability.state == MemberRewardAvailabilityState.outOfStock || r.stockStatus == MemberRewardStockStatus.outOfStock;
    final low = !out && r.stockStatus == MemberRewardStockStatus.low;
    final short = r.availability.state == MemberRewardAvailabilityState.insufficientPoints ? r.availability.shortfallPoints : null;
    final notFor = r.availability.state == MemberRewardAvailabilityState.notForCategory;
    final label = [
      r.name,
      if (r.category?.name != null) r.category!.name!,
      '${fmtPts(r.requiredPoints)} poin',
      if (out) 'stok habis',
      if (low) 'stok terbatas',
      if (short != null) 'kurang ${fmtPts(short)} poin',
      if (notFor) 'tidak untuk kategori Anda',
    ].join(', ');
    return Semantics(
      button: true,
      label: label,
      excludeSemantics: true,
      child: EgPressable(
        depth: 2,
        builder: (context, down) => Material(
          color: Colors.transparent,
          child: EgInk(
            decoration: egCard(raised: !down),
            child: InkWell(
              borderRadius: BorderRadius.circular(EgRadius.lg),
              onTap: () => context.push('/reward/${r.id}'),
              child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
                SizedBox(
                  height: 122,
                  child: Padding(
                    padding: const EdgeInsets.fromLTRB(8, 8, 8, 0),
                    child: Container(
                      decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(14),
                        boxShadow: EgShadow.pill3d,
                      ),
                      child: ClipRRect(
                        borderRadius: BorderRadius.circular(14),
                        child: Stack(fit: StackFit.expand, children: [
                          RewardImage(r.imageUrl, dim: out),
                          if (out) const Positioned(left: 6, top: 6, child: _Flag('Habis', dark: true))
                          else if (low) const Positioned(left: 6, top: 6, child: _Flag('Stok terbatas', red: true, icon: 'i-flame')),
                        ]),
                      ),
                    ),
                  ),
                ),
                Expanded(
                  child: Padding(
                    padding: const EdgeInsets.all(EgSpace.s3),
                    child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                      if (r.category?.name != null)
                        Text(r.category!.name!, maxLines: 1, overflow: TextOverflow.ellipsis, style: EgText.over),
                      const SizedBox(height: 2),
                      SizedBox(
                        height: 40,
                        child: Text(r.name, maxLines: 2, overflow: TextOverflow.ellipsis, style: inter(600, 14, 20, color: EgColors.text)),
                      ),
                      const Spacer(),
                      PointsText(r.requiredPoints),
                      if (short != null) ...[
                        const SizedBox(height: 6),
                        Text('Kurang ${fmtPts(short)}', style: inter(600, 12, 16, color: EgColors.wait).copyWith(fontFeatures: tabular)),
                        const SizedBox(height: 4),
                        NeedBar(have: r.requiredPoints - short, need: r.requiredPoints),
                      ] else if (notFor) ...[
                        const SizedBox(height: 6),
                        Text('Bukan untuk kategori Anda', maxLines: 1, overflow: TextOverflow.ellipsis, style: inter(500, 12, 16, color: EgColors.text2)),
                      ],
                    ]),
                  ),
                ),
              ]),
            ),
          ),
        ),
      ),
    );
  }
}

class _Flag extends StatelessWidget {
  const _Flag(this.text, {this.red = false, this.dark = false, this.icon});
  final String text;
  final bool red;
  final bool dark;
  final String? icon;
  @override
  Widget build(BuildContext context) {
    final grad = red
        ? const LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter, colors: [Color(0xFFD93B32), EgColors.err])
        : dark
            ? const LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter, colors: [Color(0xFF47362C), EgColors.ink])
            : EgDepth.tile;
    final fg = red || dark ? Colors.white : EgColors.primaryInk;
    return Container(
      height: 24,
      padding: EdgeInsets.fromLTRB(icon == null ? 8 : 6, 0, 8, 0),
      decoration: BoxDecoration(
        gradient: grad,
        borderRadius: BorderRadius.circular(EgRadius.sm),
        border: Border.all(color: Colors.white.withValues(alpha: red || dark ? .28 : .8)),
        boxShadow: EgShadow.e2,
      ),
      child: Row(mainAxisSize: MainAxisSize.min, children: [
        if (icon != null) ...[EgIcon(icon!, size: 13, stroke: 2.4, color: fg), const SizedBox(width: 4)],
        Text(text, style: inter(650, 11.5, 16, color: fg)),
      ]),
    );
  }
}

class _SkeletonGrid extends StatelessWidget {
  const _SkeletonGrid();
  @override
  Widget build(BuildContext context) {
    Widget bar(double w, double h) => SkBox(widthFactor: w, height: h, radius: 4);
    return EgShimmer(child: SliverPadding(
      padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s4, 0),
      sliver: SliverGrid(
        gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
            crossAxisCount: 2, mainAxisSpacing: EgSpace.s3, crossAxisSpacing: EgSpace.s3, mainAxisExtent: 264),
        delegate: SliverChildBuilderDelegate(
          (_, i) => Semantics(
            label: i == 0 ? 'Memuat reward' : null,
            child: Surface(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                const SkBox(height: 120, radius: 0),
                Padding(
                  padding: const EdgeInsets.all(EgSpace.s3),
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    bar(.6, 10),
                    const SizedBox(height: 8),
                    bar(.9, 14),
                    const SizedBox(height: 8),
                    bar(.7, 14),
                    const SizedBox(height: 12),
                    bar(.55, 16),
                  ]),
                ),
              ]),
            ),
          ),
          childCount: 4,
        ),
      ),
    ));
  }
}

class _Empty extends StatelessWidget {
  const _Empty({required this.title, required this.body, this.action, this.onAction, this.primary = false});
  final String title;
  final String body;
  final String? action;
  final VoidCallback? onAction;
  final bool primary;
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.fromLTRB(EgSpace.s6, 48, EgSpace.s6, EgSpace.s6),
        child: Column(children: [
          const EgArt('ill-empty-gift', width: 120, height: 104),
          const SizedBox(height: EgSpace.s4),
          Text(title, textAlign: TextAlign.center, style: EgText.title),
          const SizedBox(height: EgSpace.s2),
          Text(body, textAlign: TextAlign.center, style: EgText.lede),
          if (action != null) ...[
            const SizedBox(height: EgSpace.s5),
            EgButton(action!, medium: true, kind: primary ? EgButtonKind.primary : EgButtonKind.secondary, onPressed: onAction),
          ],
        ]),
      );
}

// ---------------------------------------------------------------- M-19

class _MyRedemptions extends ConsumerStatefulWidget {
  const _MyRedemptions({required this.onBrowse});
  final VoidCallback onBrowse;
  @override
  ConsumerState<_MyRedemptions> createState() => _MyRedemptionsState();
}

class _MyRedemptionsState extends ConsumerState<_MyRedemptions> {
  final _done = <MemberRedemption>[];
  String? _cursor;
  bool _doneLoaded = false;
  bool _more = false;

  @override
  void initState() {
    super.initState();
    _loadDone();
  }

  Future<void> _loadDone({bool more = false}) async {
    if (_more && more) return;
    setState(() => _more = true);
    try {
      final r = await ref.read(memberApiProvider).listRedemptions(group: ListRedemptionsGroup.done, cursor: more ? _cursor : null);
      if (!mounted) return;
      setState(() {
        if (!more) _done.clear();
        _done.addAll(r.data);
        _cursor = r.meta.nextCursor;
        _doneLoaded = true;
      });
    } catch (_) {
      if (mounted) setState(() => _doneLoaded = true);
    } finally {
      if (mounted) setState(() => _more = false);
    }
  }

  Future<void> _refresh() async {
    ref.invalidate(pointsProvider);
    await Future.wait([ref.refresh(ongoingRedemptionsProvider.future).then((_) {}, onError: (_) {}), _loadDone()]);
  }

  @override
  Widget build(BuildContext context) {
    final ongoing = ref.watch(ongoingRedemptionsProvider);
    // Daftar berjalan dimuat ulang setelah tukar/batal: ikut muat ulang daftar selesai.
    ref.listen(ongoingRedemptionsProvider, (prev, next) {
      if (next.hasValue && !next.isLoading && prev?.value != next.value) _loadDone();
    });
    final points = ref.watch(pointsProvider).value;
    if (ongoing.isLoading && !ongoing.hasValue || !_doneLoaded) {
      return const Align(
          alignment: Alignment.topCenter,
          child: Padding(padding: EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s4, EgSpace.s4, 0), child: RowSkeleton(rows: 5)));
    }
    if (ongoing.hasError && !ongoing.hasValue) {
      return Padding(
        padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
        child: ErrorBody(message: ApiException.from(ongoing.error!).userMessage, onRetry: _refresh),
      );
    }
    final list = ongoing.value ?? const [];
    return RefreshIndicator(
      color: EgColors.primary,
      onRefresh: _refresh,
      child: ListView(physics: const AlwaysScrollableScrollPhysics(), padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s4, EgSpace.s6), children: [
        if (list.isEmpty && _done.isEmpty)
          _Empty(
            title: 'Belum ada penukaran',
            body: (points?.available ?? 0) > 0
                ? 'Anda punya ${fmtPts(points!.available)} poin siap ditukar. Pilih reward di katalog.'
                : 'Kumpulkan poin dari pembelian Anda, lalu tukarkan dengan reward di katalog.',
            action: 'Lihat reward',
            primary: true,
            onAction: widget.onBrowse,
          ),
        if (list.isNotEmpty) ...[
          const _SectionHead('Sedang berjalan'),
          _RedemptionList(list),
        ],
        if (_done.isNotEmpty) ...[
          const _SectionHead('Selesai'),
          _RedemptionList(_done),
          if (_cursor != null)
            Padding(
              padding: const EdgeInsets.only(top: EgSpace.s3),
              child: Center(child: EgButton.text('Tampilkan lebih banyak', busy: _more, onPressed: () => _loadDone(more: true))),
            ),
        ],
      ]),
    );
  }
}

class _SectionHead extends StatelessWidget {
  const _SectionHead(this.text);
  final String text;
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.fromLTRB(EgSpace.s1, EgSpace.s4, 0, EgSpace.s2),
        child: Semantics(header: true, child: Text(text, style: EgText.title)),
      );
}

class _RedemptionList extends StatelessWidget {
  const _RedemptionList(this.items);
  final List<MemberRedemption> items;
  @override
  Widget build(BuildContext context) => Surface(
        child: Column(children: [
          for (var i = 0; i < items.length; i++) ...[
            if (i > 0) const Divider(height: 1, thickness: 1, color: EgColors.line, indent: 84),
            _RedemptionRow(items[i]),
          ],
        ]),
      );
}

class _RedemptionRow extends StatelessWidget {
  const _RedemptionRow(this.r);
  final MemberRedemption r;
  @override
  Widget build(BuildContext context) {
    final (st, _, _) = redemptionStatus(r.status);
    return Semantics(
      button: true,
      label: '${r.rewardName}, ${r.redemptionNumber}, ${fmtDayMonth(r.requestedAt)}, ${fmtPts(r.pointsUsed)} poin, $st',
      excludeSemantics: true,
      child: InkWell(
        borderRadius: BorderRadius.circular(EgRadius.lg),
        onTap: () => context.push('/penukaran/${r.id}'),
        child: Padding(
          padding: const EdgeInsets.all(EgSpace.s3),
          child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Container(
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(EgRadius.md),
                boxShadow: EgShadow.pill3d,
              ),
              child: ClipRRect(
                borderRadius: BorderRadius.circular(EgRadius.md),
                child: SizedBox.square(dimension: 56, child: RewardImage(r.rewardImageUrl, iconSize: 26)),
              ),
            ),
            const SizedBox(width: EgSpace.s3),
            Expanded(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(r.rewardName, maxLines: 2, overflow: TextOverflow.ellipsis, style: inter(600, 14, 20, color: EgColors.text)),
                const SizedBox(height: 2),
                Text('${r.redemptionNumber} · ${noBreak(fmtDayMonth(r.requestedAt))}',
                    style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
                const SizedBox(height: EgSpace.s2),
                RedemptionChip(r.status),
              ]),
            ),
            const SizedBox(width: EgSpace.s2),
            Text('−${fmtPts(r.pointsUsed)}', style: inter(600, 14, 20, color: EgColors.text).copyWith(fontFeatures: tabular)),
          ]),
        ),
      ),
    );
  }
}
