// Navigasi bawah (.nav di design/egafood-ui.css): lima tab (I6-5). Badge Notifikasi = jumlah belum dibaca dari
// GET /notifications (meta.unread_count), dimuat ulang setiap pindah tab.
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../notifications/notifications_screen.dart';

class MainShell extends ConsumerWidget {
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

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final unread = ref.watch(unreadCountProvider).value ?? 0;
    return Scaffold(
      backgroundColor: EgColors.bg,
      body: shell,
      bottomNavigationBar: DecoratedBox(
        decoration: const BoxDecoration(
          color: EgColors.surface,
          boxShadow: [
            BoxShadow(color: EgColors.line, offset: Offset(0, -1)),
            BoxShadow(color: Color(0x592A0F05), offset: Offset(0, -8), blurRadius: 16, spreadRadius: -14),
          ],
        ),
        child: SafeArea(
          top: false,
          child: SizedBox(
            height: 80,
            child: Row(children: [
              for (var i = 0; i < _tabs.length; i++) Expanded(child: _item(context, ref, i, i == _notif ? unread : 0)),
            ]),
          ),
        ),
      ),
    );
  }

  Widget _item(BuildContext context, WidgetRef ref, int i, int badge) {
    final (label, icon) = _tabs[i];
    final on = shell.currentIndex == i;
    return Semantics(
      button: true,
      selected: on,
      label: badge > 0 ? '$label, $badge belum dibaca' : label,
      excludeSemantics: true,
      child: InkWell(
        borderRadius: BorderRadius.circular(EgRadius.lg),
        onTap: () {
          ref.invalidate(unreadCountProvider);
          shell.goBranch(i, initialLocation: i == shell.currentIndex);
        },
        child: Column(mainAxisAlignment: MainAxisAlignment.center, children: [
          AnimatedContainer(
            duration: const Duration(milliseconds: 200),
            width: 64,
            height: 32,
            decoration: BoxDecoration(color: on ? EgColors.surfaceTint : Colors.transparent, borderRadius: BorderRadius.circular(16)),
            alignment: Alignment.center,
            child: Stack(clipBehavior: Clip.none, children: [
              EgIcon(icon, color: on ? EgColors.title : EgColors.text2, tint: on ? EgColors.corn300 : null),
              if (badge > 0)
                Positioned(
                  left: 14,
                  top: -6,
                  child: Container(
                    constraints: const BoxConstraints(minWidth: 18),
                    height: 18,
                    padding: const EdgeInsets.symmetric(horizontal: 5),
                    decoration: BoxDecoration(
                      color: EgColors.err,
                      borderRadius: BorderRadius.circular(9),
                      border: Border.all(color: EgColors.surface, width: 2),
                    ),
                    alignment: Alignment.center,
                    child: Text(badge > 99 ? '99+' : '$badge', style: inter(700, 10, 12, color: Colors.white)),
                  ),
                ),
            ]),
          ),
          const SizedBox(height: EgSpace.s1),
          Text(label, style: inter(on ? 700 : 500, 12, 16, color: on ? EgColors.title : EgColors.text2)),
        ]),
      ),
    );
  }
}
