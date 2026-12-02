// M-21 Notifikasi (hi-fi design/hifi-profil.html, dokumen 10 dan 41 §1). Kotak notifikasi menyimpan semua kabar
// (RN-1); menekan baris menandai dibaca lalu membuka objek terkait. Banner "izin pemberitahuan dimatikan" belum
// dibangun karena aplikasi belum mendaftarkan FCM (dokumen 42).
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../points/points_common.dart';

/// Jumlah belum dibaca untuk badge tab. Dimuat ulang saat tab dibuka dan setelah membaca.
final unreadCountProvider = FutureProvider.autoDispose<int>((ref) async {
  return (await ref.watch(memberApiProvider).listNotifications(limit: 1)).meta.unreadCount;
});

class NotificationsScreen extends ConsumerStatefulWidget {
  const NotificationsScreen({super.key});
  @override
  ConsumerState<NotificationsScreen> createState() => _NotificationsScreenState();
}

class _NotificationsScreenState extends ConsumerState<NotificationsScreen> {
  final _scroll = ScrollController();
  int _unread = 0;
  late final _pages = PageLoader<MemberNotification>((cursor) async {
    final r = await ref.read(memberApiProvider).listNotifications(cursor: cursor);
    _unread = r.meta.unreadCount;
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

  Future<void> _reload() async {
    await _pages.reload();
    ref.invalidate(unreadCountProvider);
  }

  Future<void> _readAll() async {
    try {
      await ref.read(memberApiProvider).readAllNotifications();
      if (!mounted) return;
      await _reload();
      if (mounted) showEgSnack(context, 'Semua notifikasi ditandai dibaca', icon: 'i-check');
    } catch (e) {
      if (!mounted) return;
      final x = ApiException.from(e);
      showEgSnack(context, x.userMessage, error: true, icon: x.isNetwork ? 'i-wifi-off' : 'i-alert');
    }
  }

  Future<void> _open(MemberNotification n) async {
    if (!n.read) {
      // Ditandai dibaca di latar; gagal tidak menghalangi membuka objeknya.
      ref.read(memberApiProvider).readNotification(n.id).then((_) {
        if (mounted) {
          _pages.reload();
          ref.invalidate(unreadCountProvider);
        }
      }, onError: (_) {});
    }
    final t = n.target;
    final id = t?.id;
    final path = switch (t?.screen) {
      MemberNotificationTargetScreen.transaction when id != null => '/transaksi/$id',
      MemberNotificationTargetScreen.redemption when id != null => '/penukaran/$id',
      MemberNotificationTargetScreen.customerLink when id != null => '/status/$id',
      MemberNotificationTargetScreen.points => '/saldo',
      MemberNotificationTargetScreen.reward when id != null => '/reward/$id',
      MemberNotificationTargetScreen.reward => '/reward',
      _ => null,
    };
    if (path == null) return;
    if (path == '/reward') {
      context.go(path);
    } else {
      context.push(path);
    }
  }

  @override
  Widget build(BuildContext context) {
    // Tab tetap hidup di IndexedStack: muat ulang bila jumlah belum dibaca berubah (mis. kabar baru masuk).
    ref.listen(unreadCountProvider, (_, next) {
      final v = next.value;
      if (v != null && v != _unread && !_pages.loading) _pages.reload();
    });
    return Scaffold(
      backgroundColor: EgColors.bg,
      body: SafeArea(
        bottom: false,
        child: ListenableBuilder(
          listenable: _pages,
          builder: (context, _) {
            final p = _pages;
            final now = DateTime.now();
            final week = now.subtract(const Duration(days: 7));
            final recent = p.items.where((n) => n.createdAt.isAfter(week)).toList();
            final older = p.items.where((n) => !n.createdAt.isAfter(week)).toList();
            return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
              SizedBox(
                height: 64,
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s2, 0),
                  child: Row(children: [
                    Expanded(child: Semantics(header: true, child: Text('Notifikasi', style: EgText.head))),
                    if (_unread > 0 && !p.loading) EgButton.text('Tandai semua dibaca', onPressed: _readAll),
                  ]),
                ),
              ),
              Expanded(
                child: RefreshIndicator(
                  color: EgColors.primary,
                  onRefresh: _reload,
                  child: ListView(
                    controller: _scroll,
                    physics: const AlwaysScrollableScrollPhysics(),
                    padding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s4, EgSpace.s6),
                    children: [
                      if (p.loading)
                        const RowSkeleton()
                      else if (p.error != null)
                        Padding(
                          padding: const EdgeInsets.only(top: EgSpace.s6),
                          child: ErrorBody(message: p.error!.userMessage, onRetry: _reload),
                        )
                      else if (p.items.isEmpty)
                        EmptyState(
                          art: 'ill-empty-bell',
                          title: 'Belum ada notifikasi',
                          body: 'Kami kabari di sini saat poin masuk, poin siap ditukar, atau penukaran Anda diproses.',
                          action: 'Atur notifikasi',
                          icon: 'i-sliders',
                          onAction: () => context.push('/pengaturan'),
                        )
                      else ...[
                        if (recent.isNotEmpty) ...[
                          const _Group('7 hari terakhir', first: true),
                          RowList([for (final n in recent) _NotifRow(n, onTap: () => _open(n))]),
                        ],
                        if (older.isNotEmpty) ...[
                          _Group('Lebih lama', first: recent.isEmpty),
                          RowList([for (final n in older) _NotifRow(n, onTap: () => _open(n))]),
                        ],
                        SizedBox(
                          height: 72,
                          child: p.more
                              ? const Center(
                                  child: SizedBox.square(
                                      dimension: 24, child: CircularProgressIndicator(strokeWidth: 2.5, color: EgColors.primary)))
                              : null,
                        ),
                      ],
                    ],
                  ),
                ),
              ),
            ]);
          },
        ),
      ),
    );
  }
}

class _Group extends StatelessWidget {
  const _Group(this.text, {this.first = false});
  final String text;
  final bool first;
  @override
  Widget build(BuildContext context) => Padding(
        padding: EdgeInsets.fromLTRB(EgSpace.s1, first ? EgSpace.s1 : EgSpace.s5, 0, EgSpace.s2),
        child: Semantics(header: true, child: Text(text, style: EgText.over)),
      );
}

/// Ikon dan nada ikon per jenis notifikasi.
(String, Color?, Color?) _look(MemberNotification n) {
  final t = n.type;
  if (t == 'POINTS_AVAILABLE' || t == 'REDEMPTION_APPROVED' || t == 'REDEMPTION_COMPLETED' || t == 'CUSTOMER_LINK_LINKED') {
    return (t.startsWith('POINTS') ? 'i-sparkle' : 'i-check-circle', EgColors.okBg, EgColors.ok);
  }
  if (t == 'POINTS_EXPIRING' || t == 'CUSTOMER_LINK_DOCUMENT_REQUESTED' || t == 'REDEMPTION_REQUESTED') {
    return (t == 'POINTS_EXPIRING' ? 'i-calendar' : t == 'REDEMPTION_REQUESTED' ? 'i-hourglass' : 'i-doc', EgColors.waitBg, EgColors.wait);
  }
  if (t == 'REDEMPTION_REJECTED' || t == 'CUSTOMER_LINK_REJECTED') return ('i-alert', EgColors.errBg, EgColors.err);
  // F-4 (dokumen 47): poin berkurang/dibatalkan, akun pelanggan dilepas, adjustment admin.
  if (t == 'POINTS_REDUCED' || t == 'POINTS_CANCELLED' || t == 'CUSTOMER_LINK_UNLINKED') {
    return ('i-alert', EgColors.waitBg, EgColors.wait);
  }
  if (t == 'POINTS_ADJUSTED') return ('i-wallet', null, null);
  return switch (t) {
    'REDEMPTION_SHIPPED' => ('i-truck', null, null),
    'REDEMPTION_PROCESSING' => ('i-box', null, null),
    'REDEMPTION_CANCELLED' => ('i-x', null, null),
    _ => switch (n.category) {
        MemberNotificationCategory.redemption => ('i-gift', null, null),
        MemberNotificationCategory.programInfo => ('i-megaphone', null, null),
        _ => ('i-bell', null, null),
      },
  };
}

class _NotifRow extends StatelessWidget {
  const _NotifRow(this.n, {required this.onTap});
  final MemberNotification n;
  final VoidCallback onTap;
  @override
  Widget build(BuildContext context) {
    final (icon, bg, fg) = _look(n);
    final when = fmtDayTime(n.createdAt).replaceFirst(', ', ' · ');
    return Semantics(
      button: true,
      label: '${n.read ? '' : 'Belum dibaca. '}${n.title}. ${n.body}. $when',
      excludeSemantics: true,
      child: InkWell(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
          child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            bg == null
                ? LeadIcon(icon)
                : Container(
                    width: 40,
                    height: 40,
                    decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(EgRadius.md)),
                    alignment: Alignment.center,
                    child: EgIcon(icon, size: 20, color: fg!, tint: Colors.white),
                  ),
            const SizedBox(width: EgSpace.s3),
            Expanded(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(n.title, style: inter(n.read ? 500 : 700, 14, 20, color: EgColors.text)),
                const SizedBox(height: 2),
                Text(n.body, style: inter(400, 13, 18, color: EgColors.text2)),
                const SizedBox(height: 4),
                Text(when, style: EgText.cap.copyWith(fontFeatures: tabular)),
              ]),
            ),
            if (!n.read)
              Padding(
                padding: const EdgeInsets.only(left: EgSpace.s2, top: 6),
                child: Container(width: 10, height: 10, decoration: const BoxDecoration(color: EgColors.point, shape: BoxShape.circle)),
              ),
          ]),
        ),
      ),
    );
  }
}
