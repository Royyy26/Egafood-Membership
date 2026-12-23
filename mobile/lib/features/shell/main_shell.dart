// Navigasi bawah (.nav di design/egafood-ui.css): lima tab (I6-5). Badge Notifikasi = jumlah belum dibaca dari
// GET /notifications (meta.unread_count), dimuat ulang setiap pindah tab.
import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../home/home_screen.dart';
import '../notifications/notifications_screen.dart';
import '../points/points_common.dart';
import '../reward/reward_common.dart';

class MainShell extends ConsumerStatefulWidget {
  const MainShell({super.key, required this.shell});
  final StatefulNavigationShell shell;

  static const _tabs = [
    ('Beranda', 'i-home'),
    ('Transaksi', 'i-receipt'),
    ('Reward', 'i-gift'),
    ('Notifikasi', 'i-bell'),
    ('Profil', 'i-user'),
  ];
  static const _notif = 3;

  /// Posisi tombol tab [i] di layar, diukur dari tombol aslinya (untuk sorotan panduan). Null bila belum tampil.
  static Rect? tabRect(BuildContext context, int i) {
    final box = context.findAncestorStateOfType<_MainShellState>()?._tabKeys[i].currentContext?.findRenderObject();
    return box is RenderBox && box.hasSize ? box.localToGlobal(Offset.zero) & box.size : null;
  }

  @override
  ConsumerState<MainShell> createState() => _MainShellState();
}

class _MainShellState extends ConsumerState<MainShell> with WidgetsBindingObserver {
  static const _refreshInterval = Duration(minutes: 5);
  Timer? _refreshTimer;
  final _tabKeys = List.generate(MainShell._tabs.length, (_) => GlobalKey());

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    if (WidgetsBinding.instance.lifecycleState == AppLifecycleState.resumed) {
      _startRefreshTimer();
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _refreshTimer?.cancel();
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      _refreshMemberData();
      _startRefreshTimer();
    } else {
      _refreshTimer?.cancel();
      _refreshTimer = null;
    }
  }

  void _startRefreshTimer() {
    _refreshTimer ??= Timer.periodic(_refreshInterval, (_) => _refreshMemberData());
  }

  void _refreshMemberData() {
    if (!mounted) return;
    ref.invalidate(pointsProvider);
    ref.invalidate(recentTransactionsProvider);
    ref.invalidate(goalRewardProvider);
    ref.invalidate(ongoingRedemptionsProvider);
    ref.invalidate(rewardCategoriesProvider);
    ref.invalidate(unreadCountProvider);
  }

  @override
  Widget build(BuildContext context) {
    final shell = widget.shell;
    final unread = ref.watch(unreadCountProvider).value ?? 0;
    return Scaffold(
      backgroundColor: EgColors.bg,
      body: shell,
      // 3D Floating Ceramic Dock (kartu D3 radius 26 dengan bevel specular atas & shadow berlapis).
      bottomNavigationBar: ColoredBox(
        color: EgColors.bg,
        child: SafeArea(
          top: false,
          minimum: const EdgeInsets.only(bottom: 14),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(12, 6, 12, 0),
            child: Container(
              height: 72,
              padding: const EdgeInsets.symmetric(horizontal: 6),
              decoration: BoxDecoration(
                gradient: EgDepth.dockSurface,
                borderRadius: BorderRadius.circular(26),
                border: Border.all(color: EgDepth.specularTop, width: 1.4),
                boxShadow: const [
                  BoxShadow(color: Color(0x264A1D0D), offset: Offset(0, 2.5), blurRadius: 0),
                  ...EgShadow.e3,
                ],
              ),
              child: Row(children: [
                for (var i = 0; i < MainShell._tabs.length; i++)
                  Expanded(child: _item(context, ref, i, i == MainShell._notif ? unread : 0)),
              ]),
            ),
          ),
        ),
      ),
    );
  }

  Widget _item(BuildContext context, WidgetRef ref, int i, int badge) {
    final (label, icon) = MainShell._tabs[i];
    final on = widget.shell.currentIndex == i;
    return Semantics(
      button: true,
      selected: on,
      label: badge > 0 ? '$label, $badge belum dibaca' : label,
      excludeSemantics: true,
      child: InkWell(
        key: _tabKeys[i],
        borderRadius: BorderRadius.circular(20),
        onTap: () {
          ref.invalidate(unreadCountProvider);
          widget.shell.goBranch(i, initialLocation: i == widget.shell.currentIndex);
        },
        child: Column(mainAxisAlignment: MainAxisAlignment.center, children: [
          AnimatedContainer(
            duration: egReduceMotion(context) ? Duration.zero : EgDepth.liftDur,
            curve: EgDepth.curve,
            width: 54,
            height: 34,
            transform: Matrix4.translationValues(0, on ? -2.5 : 0, 0),
            decoration: BoxDecoration(
              gradient: on ? EgDepth.pill : null,
              borderRadius: BorderRadius.circular(17),
              border: Border.all(color: on ? EgDepth.pillRing : Colors.transparent, width: 1.1),
              boxShadow: on
                  ? EgShadow.pillActive
                  : const [BoxShadow(color: Color(0x00B54A0A), offset: Offset(0, 4), blurRadius: 10, spreadRadius: -4)],
            ),
            alignment: Alignment.center,
            child: Stack(clipBehavior: Clip.none, children: [
              EgIcon(icon, color: on ? EgColors.primary : EgColors.text2, tint: on ? EgColors.corn300 : null),
              if (badge > 0)
                Positioned(
                  left: 14,
                  top: -7,
                  child: Container(
                    constraints: const BoxConstraints(minWidth: 19),
                    height: 19,
                    padding: const EdgeInsets.symmetric(horizontal: 5),
                    decoration: BoxDecoration(
                      gradient: const RadialGradient(
                        center: Alignment(-.35, -.45),
                        radius: 1.1,
                        colors: [Color(0xFFFF6E61), Color(0xFFD92E26), Color(0xFF991913)],
                      ),
                      borderRadius: BorderRadius.circular(10),
                      border: Border.all(color: EgColors.surface, width: 1.8),
                      boxShadow: EgShadow.badge3d,
                    ),
                    alignment: Alignment.center,
                    child: Text(badge > 99 ? '99+' : '$badge', style: inter(650, 11, 14, color: Colors.white)),
                  ),
                ),
            ]),
          ),
          const SizedBox(height: 2),
          Text(label, maxLines: 1, overflow: TextOverflow.fade, softWrap: false,
              style: inter(on ? 650 : 500, 12, 16, color: on ? EgColors.primary : EgColors.text2)),
        ]),
      ),
    );
  }
}
