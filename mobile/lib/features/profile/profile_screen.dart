// M-23 Profil (hi-fi design/hifi-cokelat.html, dialog Keluar di components.html, dokumen 41 §1): identitas,
// akun pelanggan terhubung, distributor/agen (GET /membership/network), Pengaturan, dan Keluar.
// Menu Data profil (M-23b), Keamanan & akun, Bantuan (M-26), dan Syarat & Ketentuan (M-27): dokumen 46.
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/config.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../home/home_screen.dart' show LinkRow, categoryLabel;
import '../link/link_screens.dart';

final networkProvider = FutureProvider.autoDispose<NetworkResponseData>((ref) async {
  return (await ref.watch(memberApiProvider).network()).data;
});

class MemberProfileScreen extends ConsumerWidget {
  const MemberProfileScreen({super.key});

  Future<void> _signOut(BuildContext context, WidgetRef ref) async {
    final ok = await showEgDialog<bool>(
      context,
      icon: 'i-logout',
      title: 'Keluar dari akun?',
      body: 'Anda perlu masuk lagi dengan nomor HP dan kode verifikasi.',
      actions: const [('Batal', false), ('Keluar', true)],
    );
    if (ok == true) await ref.read(sessionProvider.notifier).signOut();
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final m = ref.watch(sessionProvider).member;
    final links = ref.watch(customerLinksProvider);
    final net = ref.watch(networkProvider).value;
    final name = (m?.companyName?.isNotEmpty ?? false) ? m!.companyName! : (m?.name ?? '');
    final pic = (m?.picName?.isNotEmpty ?? false) ? m!.picName! : (m?.companyName?.isNotEmpty ?? false) ? m!.name : null;
    final verified = m?.accountStatus == MemberProfileAccountStatus.verified;
    Future<void> reload() async {
      ref.invalidate(networkProvider);
      return ref.refresh(customerLinksProvider.future).then((_) {}, onError: (_) {});
    }

    return Scaffold(
      backgroundColor: EgColors.bg,
      body: SafeArea(
        bottom: false,
        child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          SizedBox(
            height: 64,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
              child: Align(alignment: Alignment.centerLeft, child: Semantics(header: true, child: Text('Profil', style: EgText.head))),
            ),
          ),
          Expanded(
            child: RefreshIndicator(
              color: EgColors.primary,
              onRefresh: reload,
              child: ListView(
                physics: const AlwaysScrollableScrollPhysics(),
                padding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s4, EgSpace.s6),
                children: [
                  // .idc — kartu identitas 3D timbul + avatar dome
                  Surface(
                    raised: true,
                    padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s4, EgSpace.s4, EgSpace.s4),
                    child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                      Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
                        Container(
                          width: 58,
                          height: 58,
                          decoration: BoxDecoration(
                            gradient: EgDepth.leadActive,
                            shape: BoxShape.circle,
                            border: Border.all(color: EgColors.corn300.withValues(alpha: .72), width: 1.8),
                            boxShadow: const [
                              BoxShadow(color: EgColors.surface, spreadRadius: 2),
                              BoxShadow(color: EgColors.accent, spreadRadius: 3.5),
                              ...EgShadow.e2,
                            ],
                          ),
                          alignment: Alignment.center,
                          child: ExcludeSemantics(child: Text(initials(name), style: inter(700, 18, 24, color: EgColors.corn300))),
                        ),
                        const SizedBox(width: EgSpace.s3),
                        Expanded(
                          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                            Text(name, style: inter(650, 17, 24, color: EgColors.title)),
                            Text([?pic, if (m != null) categoryLabel(m)].join(' · '),
                                style: inter(400, 13, 18, color: EgColors.text2)),
                            const SizedBox(height: 8),
                            verified
                                ? const StatusChip('Terverifikasi', tone: Tone.ok, icon: 'i-shield')
                                : const StatusChip('Belum terverifikasi', tone: Tone.warn, icon: 'i-hourglass'),
                          ]),
                        ),
                      ]),
                      const SizedBox(height: EgSpace.s4),
                      EgWell(
                        soft: true,
                        padding: const EdgeInsets.fromLTRB(EgSpace.s3, 4, 4, 4),
                        child: Row(children: [
                          Expanded(child: Text('ID member', style: inter(500, 13, 18, color: EgColors.text2))),
                          Text(m?.membershipNumber ?? '', style: inter(650, 14, 20, color: EgColors.title).copyWith(fontFeatures: tabular)),
                          const SizedBox(width: 4),
                          EgIconButton('i-copy', label: 'Salin ID member', tonal: true, onPressed: () {
                            if (m == null) return;
                            Clipboard.setData(ClipboardData(text: m.membershipNumber));
                            showEgSnack(context, 'ID member disalin', icon: 'i-check');
                          }),
                        ]),
                      ),
                    ]),
                  ),
                  const SizedBox(height: EgSpace.s4),
                  SizedBox(
                    height: 48,
                    child: Row(children: [
                      Expanded(child: Semantics(header: true, child: Text('Akun pelanggan terhubung', style: EgText.title))),
                      EgButton.text('Tambah', icon: 'i-plus', onPressed: () => context.push('/akun-pelanggan')),
                    ]),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: EgSpace.s3),
                    child: Text('Poin dihitung otomatis dari faktur milik akun berikut.', style: EgText.cap),
                  ),
                  links.when(
                    skipLoadingOnRefresh: true,
                    loading: () => const RowSkeleton(rows: 2),
                    error: (e, _) => ErrorBody(
                        message: ApiException.from(e).userMessage, onRetry: () => ref.invalidate(customerLinksProvider)),
                    data: (l) {
                      final listed = l.where((x) => x.status != MemberCustomerLinkStatus.unlinked).toList();
                      if (listed.isEmpty) {
                        return Surface(
                          padding: const EdgeInsets.all(EgSpace.s4),
                          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                            Text('Belum ada akun pelanggan yang terhubung.', style: EgText.lede),
                            const SizedBox(height: EgSpace.s3),
                            EgButton.secondary('Hubungkan akun pelanggan', medium: true, onPressed: () => context.push('/akun-pelanggan')),
                          ]),
                        );
                      }
                      return Surface(
                        child: Column(children: [
                          for (var i = 0; i < listed.length; i++) ...[
                            if (i > 0) const Divider(height: 1, indent: 68, color: EgColors.line),
                            LinkRow(listed[i]),
                          ],
                        ]),
                      );
                    },
                  ),
                  ..._network(net),
                  const SizedBox(height: EgSpace.s6),
                  Surface(
                    child: Column(children: [
                      _MenuRow(icon: 'i-idcard', title: 'Data profil', onTap: () => context.push('/profil/data')),
                      const Divider(height: 1, indent: 50, color: EgColors.line),
                      _MenuRow(icon: 'i-sliders', title: 'Pengaturan', onTap: () => context.push('/pengaturan')),
                      const Divider(height: 1, indent: 50, color: EgColors.line),
                      _MenuRow(icon: 'i-lock', title: 'Keamanan & akun', onTap: () => context.push('/profil/keamanan')),
                    ]),
                  ),
                  const SizedBox(height: EgSpace.s4),
                  Surface(
                    child: Column(children: [
                      _MenuRow(icon: 'i-headset', title: 'Bantuan', onTap: () => context.push('/bantuan')),
                      const Divider(height: 1, indent: 50, color: EgColors.line),
                      _MenuRow(icon: 'i-doc', title: 'Syarat & Ketentuan', onTap: () => context.push('/syarat')),
                    ]),
                  ),
                  const SizedBox(height: EgSpace.s4),
                  Surface(
                    child: Semantics(
                      button: true,
                      label: 'Keluar',
                      excludeSemantics: true,
                      child: InkWell(
                        borderRadius: BorderRadius.circular(EgRadius.lg),
                        onTap: () => _signOut(context, ref),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
                          child: Row(children: [
                            Container(
                              width: 36,
                              height: 36,
                              decoration: BoxDecoration(
                                gradient: EgDepth.danger,
                                borderRadius: BorderRadius.circular(11),
                                border: Border.all(color: const Color(0x44B3261E)),
                                boxShadow: EgShadow.pill3d,
                              ),
                              alignment: Alignment.center,
                              child: const EgIcon('i-logout', size: 18, color: EgColors.err),
                            ),
                            const SizedBox(width: EgSpace.s3),
                            Text('Keluar', style: inter(600, 15, 22, color: EgColors.err)),
                          ]),
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(height: EgSpace.s4),
                  Text('Ega Vaganza · Versi ${AppConfig.appVersion}', textAlign: TextAlign.center, style: EgText.cap),
                ],
              ),
            ),
          ),
        ]),
      ),
    );
  }

  /// Distributor saya (agen/pelanggan) atau Agen saya (distributor). Tidak tampil bila tidak ada relasi.
  static List<Widget> _network(NetworkResponseData? n) {
    if (n == null) return const [];
    final d = n.distributor;
    final agents = n.agents ?? const [];
    if (d == null && agents.isEmpty) return const [];
    String since(String? s) => s == null ? '' : 'Sejak ${fmtDate(parseDay(s))}';
    return [
      const SizedBox(height: EgSpace.s4),
      SizedBox(
        height: 48,
        child: Align(
          alignment: Alignment.centerLeft,
          child: Semantics(header: true, child: Text(d != null ? 'Distributor saya' : 'Agen saya', style: EgText.title)),
        ),
      ),
      Surface(
        child: Column(children: [
          if (d != null) _InfoRow(icon: 'i-truck', title: d.name ?? '–', sub: since(d.since)),
          for (var i = 0; i < agents.length; i++) ...[
            if (i > 0 || d != null) const Divider(height: 1, indent: 68, color: EgColors.line),
            _InfoRow(icon: 'i-store', title: agents[i].name ?? '–', sub: since(agents[i].since)),
          ],
        ]),
      ),
    ];
  }
}

class _InfoRow extends StatelessWidget {
  const _InfoRow({required this.icon, required this.title, required this.sub});
  final String icon;
  final String title;
  final String sub;
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
        child: Row(children: [
          LeadIcon(icon),
          const SizedBox(width: EgSpace.s3),
          Expanded(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(title, maxLines: 2, overflow: TextOverflow.ellipsis, style: inter(600, 14, 20, color: EgColors.text)),
              if (sub.isNotEmpty) Text(sub, style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
            ]),
          ),
        ]),
      );
}

class _MenuRow extends StatelessWidget {
  const _MenuRow({required this.icon, required this.title, required this.onTap});
  final String icon;
  final String title;
  final VoidCallback onTap;
  @override
  Widget build(BuildContext context) => Semantics(
        button: true,
        label: title,
        excludeSemantics: true,
        child: InkWell(
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
            child: Row(children: [
              Container(
                width: 36,
                height: 36,
                decoration: BoxDecoration(
                  gradient: EgDepth.tile,
                  borderRadius: BorderRadius.circular(11),
                  border: Border.all(color: EgDepth.ring),
                  boxShadow: EgShadow.pill3d,
                ),
                alignment: Alignment.center,
                child: EgIcon(icon, size: 19, color: EgColors.primary, tint: EgColors.or100),
              ),
              const SizedBox(width: EgSpace.s3),
              Expanded(child: Text(title, style: inter(600, 15, 22, color: EgColors.text))),
              const EgIcon('i-chev-r', size: 20, color: EgColors.iconMuted),
            ]),
          ),
        ),
      );
}
