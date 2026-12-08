import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';

final leaderboardProvider = FutureProvider.autoDispose.family<LeaderboardResponse, (int, int)>((ref, query) async {
  return ref.watch(memberApiProvider).leaderboard(year: query.$1, page: query.$2, pageSize: 50);
});

class LeaderboardScreen extends ConsumerStatefulWidget {
  const LeaderboardScreen({super.key});

  @override
  ConsumerState<LeaderboardScreen> createState() => _LeaderboardScreenState();
}

class _LeaderboardScreenState extends ConsumerState<LeaderboardScreen> {
  final int _currentYear = DateTime.now().year;
  late int _year = _currentYear;
  int _page = 1;

  @override
  Widget build(BuildContext context) {
    final query = (_year, _page);
    final board = ref.watch(leaderboardProvider(query));
    final memberId = ref.watch(sessionProvider).member?.id;

    return Scaffold(
      backgroundColor: EgColors.bg,
      body: SafeArea(
        bottom: false,
        child: Column(children: [
          SizedBox(
            height: 72,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
              child: Row(children: [
                EgIconButton('i-chev-l', label: 'Kembali', onPressed: () => context.pop()),
                const SizedBox(width: EgSpace.s2),
                Expanded(child: Text('Leaderboard tahunan', style: EgText.appTitle)),
                Container(
                  height: 38,
                  padding: const EdgeInsets.symmetric(horizontal: 12),
                  decoration: BoxDecoration(
                    gradient: EgDepth.tile,
                    borderRadius: BorderRadius.circular(EgRadius.full),
                    border: Border.all(color: EgDepth.ring),
                    boxShadow: EgShadow.pill3d,
                  ),
                  child: DropdownButtonHideUnderline(
                    child: DropdownButton<int>(
                      value: _year,
                      style: inter(600, 13, 18, color: EgColors.primaryInk).copyWith(fontFeatures: tabular),
                      borderRadius: BorderRadius.circular(EgRadius.md),
                      items: [
                        for (var y = _currentYear; y >= 2000; y--)
                          DropdownMenuItem(value: y, child: Text('$y')),
                      ],
                      onChanged: (value) {
                        if (value == null) return;
                        setState(() {
                          _year = value;
                          _page = 1;
                        });
                      },
                    ),
                  ),
                ),
              ]),
            ),
          ),
          Expanded(
            child: board.when(
              skipLoadingOnRefresh: true,
              loading: () => const Align(
                  alignment: Alignment.topCenter,
                  child: Padding(padding: EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s4, EgSpace.s4, 0), child: RowSkeleton(rows: 5))),
              error: (error, _) => Padding(
                padding: const EdgeInsets.all(EgSpace.s5),
                child: ErrorBody(
                  message: ApiException.from(error).userMessage,
                  onRetry: () => ref.invalidate(leaderboardProvider(query)),
                ),
              ),
              data: (response) {
                final data = response.data;
                final me = data.me;
                final showPodium = _page == 1 && data.rankings.length >= 3;
                final listEntries = showPodium ? data.rankings.sublist(3) : data.rankings;
                return RefreshIndicator(
                  color: EgColors.primary,
                  onRefresh: () async {
                    ref.invalidate(leaderboardProvider(query));
                  },
                  child: ListView(
                    physics: const AlwaysScrollableScrollPhysics(),
                    padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s4, EgSpace.s6),
                    children: [
                      // Hero 3D kartu peringkat pengguna
                      Container(
                        decoration: BoxDecoration(
                          borderRadius: BorderRadius.circular(EgRadius.xl),
                          boxShadow: const [
                            BoxShadow(color: Color(0xFF1D0902), offset: Offset(0, 3), blurRadius: 0),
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
                          child: Row(children: [
                            Container(
                              width: 48,
                              height: 48,
                              decoration: BoxDecoration(
                                gradient: EgDepth.goldCoin,
                                shape: BoxShape.circle,
                                border: Border.all(color: const Color(0xCCFFF2C2), width: 2),
                                boxShadow: EgShadow.glow,
                              ),
                              alignment: Alignment.center,
                              child: const EgIcon('i-chart', size: 22, color: EgColors.onAccent),
                            ),
                            const SizedBox(width: EgSpace.s3),
                            Expanded(
                              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                                Text('Peringkat Anda · $_year', style: inter(500, 12, 16, color: EgColors.onCard2)),
                                const SizedBox(height: 2),
                                Text(
                                  me == null ? 'Belum ada poin tahun ini' : '#${fmtPts(me.rank)} · ${fmtPts(me.points)} poin',
                                  style: inter(700, 18, 24, color: Colors.white).copyWith(fontFeatures: tabular),
                                ),
                              ]),
                            ),
                          ]),
                        ),
                      ),
                      if (showPodium) ...[
                        const SizedBox(height: EgSpace.s5),
                        _Podium3D(top3: data.rankings.sublist(0, 3), memberId: memberId),
                      ],
                      const SizedBox(height: EgSpace.s5),
                      Text('Peringkat anggota · $_year', style: EgText.title),
                      const SizedBox(height: EgSpace.s2),
                      if (data.rankings.isEmpty)
                        Surface(
                          padding: const EdgeInsets.all(EgSpace.s4),
                          child: Text('Belum ada poin yang tercatat untuk tahun ini.', style: EgText.lede),
                        )
                      else if (listEntries.isNotEmpty)
                        Surface(
                          raised: true,
                          padding: const EdgeInsets.symmetric(horizontal: EgSpace.s2, vertical: EgSpace.s1),
                          child: Column(children: [
                            for (var i = 0; i < listEntries.length; i++) ...[
                              _LeaderboardRow(listEntries[i], isMe: listEntries[i].memberId == memberId),
                              if (i < listEntries.length - 1) const Divider(height: 1, color: EgColors.line),
                            ],
                          ]),
                        ),
                      if (response.meta.total > response.meta.pageSize) ...[
                        const SizedBox(height: EgSpace.s3),
                        Row(mainAxisAlignment: MainAxisAlignment.spaceBetween, children: [
                          EgButton.text(
                            'Sebelumnya',
                            icon: 'i-chev-l',
                            onPressed: _page > 1 ? () => setState(() => _page--) : null,
                          ),
                          Text('${response.meta.page} / ${(response.meta.total / response.meta.pageSize).ceil()}', style: EgText.cap),
                          EgButton.text(
                            'Berikutnya',
                            icon: 'i-chev-r',
                            onPressed: response.meta.page * response.meta.pageSize < response.meta.total
                                ? () => setState(() => _page++)
                                : null,
                          ),
                        ]),
                      ],
                      const SizedBox(height: EgSpace.s4),
                      Text(
                        'Poin dihitung dari transaksi dan bonus bersih yang diposting pada tahun kalender. Nama dan poin terlihat oleh semua anggota.',
                        style: EgText.cap,
                      ),
                    ],
                  ),
                );
              },
            ),
          ),
        ]),
      ),
    );
  }
}

/// Podium 3D Top-3 (Perak #2 kiri, Emas #1 tengah tinggi, Perunggu #3 kanan).
class _Podium3D extends StatelessWidget {
  const _Podium3D({required this.top3, required this.memberId});
  final List<LeaderboardEntry> top3;
  final String? memberId;

  @override
  Widget build(BuildContext context) {
    return Row(crossAxisAlignment: CrossAxisAlignment.end, children: [
      Expanded(child: _Pillar(entry: top3[1], place: 2, height: 92, isMe: top3[1].memberId == memberId)),
      const SizedBox(width: EgSpace.s2),
      Expanded(child: _Pillar(entry: top3[0], place: 1, height: 118, isMe: top3[0].memberId == memberId)),
      const SizedBox(width: EgSpace.s2),
      Expanded(child: _Pillar(entry: top3[2], place: 3, height: 78, isMe: top3[2].memberId == memberId)),
    ]);
  }
}

class _Pillar extends StatelessWidget {
  const _Pillar({required this.entry, required this.place, required this.height, required this.isMe});
  final LeaderboardEntry entry;
  final int place;
  final double height;
  final bool isMe;

  @override
  Widget build(BuildContext context) {
    final (medalGrad, rim, baseCol, pedGrad) = switch (place) {
      1 => (
          EgDepth.goldCoin,
          const Color(0xCCFFF2C2),
          const Color(0xFF9C4206),
          const LinearGradient(
            begin: Alignment.topCenter,
            end: Alignment.bottomCenter,
            colors: [Color(0xFFFFD892), Color(0xFFF39C35), Color(0xFFCC640B)],
          ),
        ),
      2 => (
          const RadialGradient(
            center: Alignment(-.35, -.45),
            colors: [Color(0xFFFFFFFF), Color(0xFFD8DEE4), Color(0xFF8C97A3)],
          ),
          const Color(0xCCFFFFFF),
          const Color(0xFF6B7580),
          const LinearGradient(
            begin: Alignment.topCenter,
            end: Alignment.bottomCenter,
            colors: [Color(0xFFF4F6F8), Color(0xFFDCE2E8), Color(0xFFB5BFC9)],
          ),
        ),
      _ => (
          const RadialGradient(
            center: Alignment(-.35, -.45),
            colors: [Color(0xFFFFDFC4), Color(0xFFD28752), Color(0xFF8C491F)],
          ),
          const Color(0xCCFFE4CC),
          const Color(0xFF6B3513),
          const LinearGradient(
            begin: Alignment.topCenter,
            end: Alignment.bottomCenter,
            colors: [Color(0xFFF6D9C2), Color(0xFFDBA072), Color(0xFFB36D3C)],
          ),
        ),
    };
    final fg = place == 1 ? EgColors.onAccent : (place == 2 ? EgColors.title : Colors.white);
    return Column(mainAxisSize: MainAxisSize.min, children: [
      Container(
        width: place == 1 ? 48 : 40,
        height: place == 1 ? 48 : 40,
        decoration: BoxDecoration(
          gradient: medalGrad,
          shape: BoxShape.circle,
          border: Border.all(color: rim, width: 2),
          boxShadow: [
            BoxShadow(color: baseCol, offset: const Offset(0, 2.5), blurRadius: 0),
            ...EgShadow.e2,
          ],
        ),
        alignment: Alignment.center,
        child: Text('#$place', style: inter(700, place == 1 ? 15 : 13, 18, color: fg).copyWith(fontFeatures: tabular)),
      ),
      const SizedBox(height: 6),
      Text(
        '${entry.name}${isMe ? ' (Anda)' : ''}',
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        textAlign: TextAlign.center,
        style: inter(650, 12, 16, color: isMe ? EgColors.primary : EgColors.title),
      ),
      const SizedBox(height: 6),
      Container(
        height: height,
        width: double.infinity,
        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 10),
        decoration: BoxDecoration(
          gradient: pedGrad,
          borderRadius: const BorderRadius.vertical(top: Radius.circular(16), bottom: Radius.circular(10)),
          border: Border.all(color: rim, width: 1.2),
          boxShadow: [
            BoxShadow(color: baseCol, offset: const Offset(0, 3), blurRadius: 0),
            ...EgShadow.e2,
          ],
        ),
        child: Column(mainAxisAlignment: MainAxisAlignment.center, children: [
          Text(fmtPts(entry.points),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: inter(700, place == 1 ? 15 : 13.5, 18, color: fg).copyWith(fontFeatures: tabular)),
          Text('poin', style: inter(600, 11, 14, color: fg.withValues(alpha: .85))),
        ]),
      ),
    ]);
  }
}

class _LeaderboardRow extends StatelessWidget {
  const _LeaderboardRow(this.entry, {required this.isMe});
  final LeaderboardEntry entry;
  final bool isMe;

  @override
  Widget build(BuildContext context) => Container(
        decoration: isMe
            ? BoxDecoration(
                gradient: EgDepth.pill,
                borderRadius: BorderRadius.circular(EgRadius.md),
                border: Border.all(color: EgDepth.pillRing),
              )
            : null,
        padding: const EdgeInsets.symmetric(vertical: EgSpace.s3, horizontal: EgSpace.s2),
        child: Row(children: [
          Container(
            width: 38,
            height: 28,
            alignment: Alignment.center,
            decoration: BoxDecoration(
              gradient: isMe ? EgDepth.primary : EgDepth.wellSoft,
              borderRadius: BorderRadius.circular(EgRadius.sm),
              border: Border.all(color: EgDepth.ring),
            ),
            child: Text('#${fmtPts(entry.rank)}',
                style: inter(650, 12, 16, color: isMe ? EgColors.corn300 : EgColors.primaryInk).copyWith(fontFeatures: tabular)),
          ),
          const SizedBox(width: EgSpace.s3),
          Expanded(
            child: Text('${entry.name}${isMe ? ' (Anda)' : ''}',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: inter(isMe ? 650 : 500, 14, 20, color: EgColors.text)),
          ),
          const SizedBox(width: EgSpace.s2),
          Text('${fmtPts(entry.points)} pt',
              style: inter(650, 13.5, 20, color: isMe ? EgColors.point : EgColors.title).copyWith(fontFeatures: tabular)),
        ]),
      );
}
