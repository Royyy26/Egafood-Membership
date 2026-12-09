// Rute aplikasi (go_router). Belum masuk: onboarding (sekali) lalu M-03. Sudah masuk: navigasi bawah lima tab
// (Beranda, Transaksi, Reward, Notifikasi, Profil; I6-5); layar detail dibuka di atas navigasi bawah.
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import 'core/api/generated/models.g.dart';
import 'core/session.dart';
import 'design/theme.dart';
import 'features/auth/otp_screen.dart';
import 'features/auth/password_screens.dart';
import 'features/auth/phone_screen.dart';
import 'features/auth/register_screens.dart';
import 'features/home/home_screen.dart';
import 'features/home/promotions.dart';
import 'features/link/link_screens.dart';
import 'features/notifications/notifications_screen.dart';
import 'features/onboarding/onboarding_screen.dart';
import 'features/points/balance_screen.dart';
import 'features/points/leaderboard_screen.dart';
import 'features/points/transaction_detail_screen.dart';
import 'features/points/transactions_screen.dart';
import 'features/profile/account_screens.dart';
import 'features/profile/delete_account_screen.dart';
import 'features/profile/profile_screen.dart';
import 'features/profile/settings_screen.dart';
import 'features/reward/detail_screen.dart';
import 'features/reward/redemption_screen.dart';
import 'features/reward/reward_screen.dart';
import 'features/shell/main_shell.dart';
import 'features/status/status_screens.dart';

/// Rute yang boleh dibuka tanpa sesi.
bool _public(String loc) =>
    loc == '/onboarding' || loc == '/syarat' || loc.startsWith('/masuk') || loc.startsWith('/daftar') || loc.startsWith('/lupa-sandi');

final routerProvider = Provider<GoRouter>((ref) {
  final refresh = ValueNotifier(0);
  ref.listen(sessionProvider, (_, _) => refresh.value++);
  ref.onDispose(refresh.dispose);
  return GoRouter(
    initialLocation: '/beranda',
    refreshListenable: refresh,
    redirect: (context, state) {
      final s = ref.read(sessionProvider);
      final loc = state.matchedLocation;
      if (s.status == SessionStatus.loading) return loc == '/memuat' ? null : '/memuat';
      if (s.status == SessionStatus.signedOut) {
        if (_public(loc)) return null;
        return s.onboarded ? '/masuk' : '/onboarding';
      }
      if (loc == '/memuat' || loc == '/onboarding' || loc.startsWith('/masuk')) return '/beranda';
      return null;
    },
    routes: [
      GoRoute(path: '/memuat', builder: (_, _) => const _Splash()),
      GoRoute(path: '/onboarding', builder: (_, _) => const OnboardingScreen()),
      GoRoute(path: '/masuk', builder: (_, _) => const LoginScreen()),
      GoRoute(path: '/daftar', builder: (_, _) => const PhoneScreen()),
      GoRoute(path: '/lupa-sandi', builder: (_, _) => const PhoneScreen(reset: true)),
      GoRoute(path: '/lupa-sandi/baru', builder: (_, _) => const NewPasswordScreen()),
      GoRoute(path: '/masuk/kode', builder: (_, _) => const OtpScreen()),
      GoRoute(path: '/masuk/terkunci', builder: (_, st) => LockedScreen(wait: st.extra as Duration?)),
      GoRoute(path: '/daftar/profil', builder: (_, _) => const ProfileScreen()),
      StatefulShellRoute.indexedStack(
        builder: (_, _, shell) => MainShell(shell: shell),
        branches: [
          StatefulShellBranch(routes: [GoRoute(path: '/beranda', builder: (_, _) => const HomeScreen())]),
          StatefulShellBranch(routes: [
            GoRoute(
              path: '/transaksi',
              builder: (_, st) => TransactionsScreen(
                initialTab: st.uri.queryParameters['tab'] == 'riwayat' ? 1 : 0,
                initialStatus: MemberTransactionStatus.values
                    .where((v) => v != MemberTransactionStatus.unknown && v.json == st.uri.queryParameters['status'])
                    .firstOrNull,
              ),
            ),
          ]),
          StatefulShellBranch(routes: [
            GoRoute(
              path: '/reward',
              builder: (_, st) => RewardScreen(initialTab: st.uri.queryParameters['tab'] == 'penukaran' ? 1 : 0),
            ),
          ]),
          StatefulShellBranch(routes: [GoRoute(path: '/notifikasi', builder: (_, _) => const NotificationsScreen())]),
          StatefulShellBranch(routes: [GoRoute(path: '/profil', builder: (_, _) => const MemberProfileScreen())]),
        ],
      ),
      GoRoute(path: '/transaksi/:id', builder: (_, st) => TransactionDetailScreen(id: st.pathParameters['id']!)),
      GoRoute(path: '/saldo', builder: (_, _) => const BalanceScreen()),
      GoRoute(path: '/leaderboard', builder: (_, _) => const LeaderboardScreen()),
      GoRoute(path: '/info', builder: (_, _) => const InfoListScreen()),
      GoRoute(path: '/info/:id', builder: (_, st) => InfoDetailScreen(id: st.pathParameters['id']!)),
      GoRoute(path: '/pengaturan', builder: (_, _) => const SettingsScreen()),
      GoRoute(path: '/profil/data', builder: (_, _) => const ProfileDataScreen()),
      GoRoute(path: '/profil/keamanan', builder: (_, _) => const SecurityScreen()),
      GoRoute(path: '/profil/hapus-akun', builder: (_, _) => const DeleteAccountScreen()),
      GoRoute(path: '/bantuan', builder: (_, st) => HelpScreen(transaction: st.uri.queryParameters['transaksi'])),
      GoRoute(
        path: '/syarat',
        builder: (_, st) => TermsScreen(initialTab: st.uri.queryParameters['tab'] == 'privacy' ? 1 : 0),
      ),
      GoRoute(path: '/reward/:id', builder: (_, st) => RewardDetailScreen(id: st.pathParameters['id']!)),
      GoRoute(
        path: '/penukaran/:id',
        builder: (_, st) => RedemptionDetailScreen(id: st.pathParameters['id']!),
        routes: [
          GoRoute(
            path: 'berhasil',
            redirect: (_, st) => st.extra is MemberRedemption ? null : '/penukaran/${st.pathParameters['id']}',
            builder: (_, st) => RedeemSuccessScreen(redemption: st.extra as MemberRedemption),
          ),
        ],
      ),
      GoRoute(
        path: '/akun-pelanggan',
        builder: (_, st) => ChoosePathScreen(firstRun: st.uri.queryParameters['awal'] == '1'),
        routes: [
          GoRoute(path: 'hp', builder: (_, _) => const PhoneResultsScreen()),
          GoRoute(path: 'tidak-ditemukan', builder: (_, _) => const NotFoundScreen()),
        ],
      ),
      GoRoute(
        path: '/status/:id',
        builder: (_, st) => StatusScreen(linkId: st.pathParameters['id']!),
        routes: [
          GoRoute(path: 'dokumen', builder: (_, st) => DocumentsScreen(linkId: st.pathParameters['id']!)),
          GoRoute(
            path: 'terkirim',
            redirect: (_, st) => st.extra is (MemberCustomerLink, int) ? null : '/status/${st.pathParameters['id']}',
            builder: (_, st) {
              final (link, n) = st.extra as (MemberCustomerLink, int);
              return SentScreen(link: link, count: n);
            },
          ),
        ],
      ),
    ],
  );
});

class EgApp extends ConsumerWidget {
  const EgApp({super.key});
  @override
  Widget build(BuildContext context, WidgetRef ref) => MaterialApp.router(
        title: 'Ega Vaganza',
        debugShowCheckedModeBanner: false,
        theme: egTheme(),
        routerConfig: ref.watch(routerProvider),
        locale: const Locale('id'),
        builder: (context, child) => MediaQuery.withClampedTextScaling(maxScaleFactor: 1.3, child: child!),
      );
}

class _Splash extends StatelessWidget {
  const _Splash();
  @override
  Widget build(BuildContext context) => Scaffold(
        backgroundColor: EgColors.bg,
        body: Center(
          child: Column(mainAxisSize: MainAxisSize.min, children: [
            Container(
              width: 86,
              height: 86,
              padding: const EdgeInsets.all(14),
              decoration: BoxDecoration(
                gradient: EgDepth.raised,
                borderRadius: BorderRadius.circular(26),
                border: Border.all(color: EgDepth.specularTop, width: 1.5),
                boxShadow: EgShadow.e3,
              ),
              child: SvgPicture.asset('assets/images/egavaganza-mark.svg', fit: BoxFit.contain),
            ),
            const SizedBox(height: EgSpace.s4),
            Text('Ega Vaganza', style: inter(700, 22, 28, color: EgColors.title, ls: -0.4)),
            const SizedBox(height: 2),
            Text('EGAFOOD REWARDS', style: inter(600, 11, 16, color: EgColors.link, ls: 1.4)),
            const SizedBox(height: EgSpace.s6),
            const SizedBox.square(
              dimension: 24,
              child: CircularProgressIndicator(strokeWidth: 2.5, color: EgColors.primary),
            ),
          ]),
        ),
      );
}
