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
                DropdownButton<int>(
                  value: _year,
                  underline: const SizedBox.shrink(),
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
                return RefreshIndicator(
                  color: EgColors.primary,
                  onRefresh: () async {
                    ref.invalidate(leaderboardProvider(query));
                  },
                  child: ListView(
                    physics: const AlwaysScrollableScrollPhysics(),
                    padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s4, EgSpace.s6),
                    children: [
                      Surface(
                        padding: const EdgeInsets.all(EgSpace.s4),
                        child: Row(children: [
                          const LeadIcon('i-chart'),
                          const SizedBox(width: EgSpace.s3),
                          Expanded(
                            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                              Text('Peringkat Anda', style: EgText.cap),
                              const SizedBox(height: EgSpace.s1),
                              Text(me == null ? 'Belum ada poin tahun ini' : '#${fmtPts(me.rank)} · ${fmtPts(me.points)} poin',
                                  style: EgText.title),
                            ]),
                          ),
                        ]),
                      ),
                      const SizedBox(height: EgSpace.s4),
                      Text('Peringkat anggota · $_year', style: EgText.title),
                      const SizedBox(height: EgSpace.s2),
                      if (data.rankings.isEmpty)
                        Surface(
                          padding: EdgeInsets.all(EgSpace.s4),
                          child: Text('Belum ada poin yang tercatat untuk tahun ini.', style: EgText.lede),
                        )
                      else
                        Surface(
                          padding: const EdgeInsets.symmetric(horizontal: EgSpace.s3),
                          child: Column(children: [
                            for (var i = 0; i < data.rankings.length; i++) ...[
                              _LeaderboardRow(data.rankings[i], isMe: data.rankings[i].memberId == memberId),
                              if (i < data.rankings.length - 1) const Divider(height: 1, color: EgColors.line),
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

class _LeaderboardRow extends StatelessWidget {
  const _LeaderboardRow(this.entry, {required this.isMe});
  final LeaderboardEntry entry;
  final bool isMe;

  @override
  Widget build(BuildContext context) => Container(
        color: isMe ? EgColors.surfaceTint : null,
        padding: const EdgeInsets.symmetric(vertical: EgSpace.s3, horizontal: EgSpace.s2),
        child: Row(children: [
          SizedBox(width: 42, child: Text('#${fmtPts(entry.rank)}', style: EgText.label)),
          Expanded(
            child: Text('${entry.name}${isMe ? ' (Anda)' : ''}', maxLines: 1, overflow: TextOverflow.ellipsis, style: EgText.body),
          ),
          const SizedBox(width: EgSpace.s2),
          Text(fmtPts(entry.points), style: inter(600, 14, 20, color: EgColors.title)),
        ]),
      );
}
