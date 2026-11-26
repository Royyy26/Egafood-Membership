// Rute aplikasi (go_router). Belum masuk: onboarding (sekali) lalu M-03. Sudah masuk: Beranda.
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import 'core/api/generated/models.g.dart';
import 'core/session.dart';
import 'design/theme.dart';
import 'features/auth/otp_screen.dart';
import 'features/auth/phone_screen.dart';
import 'features/auth/register_screens.dart';
import 'features/home/home_screen.dart';
import 'features/link/link_screens.dart';
import 'features/onboarding/onboarding_screen.dart';
import 'features/status/status_screens.dart';

/// Rute yang boleh dibuka tanpa sesi.
bool _public(String loc) => loc == '/onboarding' || loc.startsWith('/masuk') || loc.startsWith('/daftar');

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
      GoRoute(path: '/masuk', builder: (_, _) => const PhoneScreen()),
      GoRoute(path: '/masuk/kode', builder: (_, _) => const OtpScreen()),
      GoRoute(path: '/masuk/terkunci', builder: (_, st) => LockedScreen(wait: st.extra as Duration?)),
      GoRoute(path: '/daftar/kategori', builder: (_, _) => const CategoryScreen()),
      GoRoute(path: '/daftar/profil', builder: (_, _) => const ProfileScreen()),
      GoRoute(path: '/beranda', builder: (_, _) => const HomeScreen()),
      GoRoute(
        path: '/akun-pelanggan',
        builder: (_, st) => ChoosePathScreen(
          initial: switch (st.uri.queryParameters['jalur']) {
            'no' => LinkPath.customerNo,
            'manual' => LinkPath.manual,
            _ => null,
          },
          firstRun: st.uri.queryParameters['awal'] == '1',
        ),
        routes: [
          GoRoute(path: 'hp', builder: (_, _) => const PhoneResultsScreen()),
          GoRoute(path: 'tidak-ditemukan', builder: (_, _) => const NotFoundScreen()),
          GoRoute(path: 'no-pelanggan', builder: (_, _) => const CustomerNoScreen()),
          GoRoute(path: 'pilih-perusahaan', builder: (_, _) => const CompanyChoiceScreen()),
          GoRoute(path: 'manual', builder: (_, _) => const ManualScreen()),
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
        title: 'Egafood Membership',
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
  Widget build(BuildContext context) => const Scaffold(
        backgroundColor: EgColors.bg,
        body: Center(child: CircularProgressIndicator(color: EgColors.primary)),
      );
}
