// M-10a Beranda, bagian kartu status mapping saja (I-4b). Saldo, reward, promo, dan navigasi utama menyusul
// bersama Beranda penuh (I-6) karena API poin member belum diimplementasikan; menampilkan saldo 0 di sini akan
// menyesatkan. Varian kartu: belum terhubung, menunggu verifikasi, dokumen diminta (M-09b.1), ditolak (library).
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../link/link_screens.dart';

class HomeScreen extends ConsumerWidget {
  const HomeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final m = ref.watch(sessionProvider).member;
    final links = ref.watch(customerLinksProvider);
    final name = (m?.companyName?.isNotEmpty ?? false) ? m!.companyName! : (m?.name ?? '');
    Future<void> reload() async {
      try {
        final p = await ref.read(memberApiProvider).getProfile();
        ref.read(sessionProvider.notifier).setMember(p.data);
      } catch (_) {}
      return ref.refresh(customerLinksProvider.future).then((_) {}, onError: (_) {});
    }

    if (m == null) {
      // Sesi dipulihkan tanpa profil (mis. sempat offline): muat profil sekali.
      WidgetsBinding.instance.addPostFrameCallback((_) => reload());
    }

    return Scaffold(
      backgroundColor: EgColors.bg,
      body: SafeArea(
        child: Column(children: [
          SizedBox(
            height: 72,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s3, 0),
              child: Row(children: [
                Container(
                  width: 44,
                  height: 44,
                  decoration: const BoxDecoration(
                    color: EgColors.primary,
                    shape: BoxShape.circle,
                    boxShadow: [BoxShadow(color: EgColors.accent, spreadRadius: 3.5), BoxShadow(color: EgColors.bg, spreadRadius: 2)],
                  ),
                  alignment: Alignment.center,
                  child: ExcludeSemantics(child: Text(initials(name), style: mont(700, 15, 18, color: EgColors.corn300))),
                ),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisSize: MainAxisSize.min, children: [
                    Text(greeting(DateTime.now()), style: EgText.cap),
                    Text(name, maxLines: 1, overflow: TextOverflow.ellipsis, style: mont(700, 17, 22, color: EgColors.title, ls: -.17)),
                  ]),
                ),
              ]),
            ),
          ),
          Expanded(
            child: RefreshIndicator(
              color: EgColors.primary,
              onRefresh: reload,
              child: ListView(padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s4, EgSpace.s6), children: [
                links.when(
                  loading: () => const LoadingBody(),
                  error: (e, _) => ErrorBody(
                      message: ApiException.from(e).userMessage, onRetry: () => ref.invalidate(customerLinksProvider)),
                  data: (l) => _LinkSection(links: l),
                ),
              ]),
            ),
          ),
        ]),
      ),
    );
  }
}

class _LinkSection extends StatelessWidget {
  const _LinkSection({required this.links});
  final List<MemberCustomerLink> links;

  MemberCustomerLink? _first(MemberCustomerLinkStatus s) {
    for (final l in links) {
      if (l.status == s) return l;
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final doc = _first(MemberCustomerLinkStatus.waitingMemberDocument);
    final pending = _first(MemberCustomerLinkStatus.pendingVerification);
    final linked = _first(MemberCustomerLinkStatus.linked);
    final rejected = _first(MemberCustomerLinkStatus.rejected);
    // Prinsip P2: kartu aksi paling atas. Yang butuh tindakan member didahulukan.
    final Widget? card = doc != null
        ? _ActionCard.doc(context, doc)
        : pending != null
            ? _ActionCard.wait(pending)
            : linked == null && rejected != null
                ? _ActionCard.rejected(context, rejected)
                : linked == null
                    ? _ActionCard.go(context)
                    : null;
    final listed = links.where((l) => l.status != MemberCustomerLinkStatus.unlinked).toList();
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
      ?card,
      if (listed.isNotEmpty) ...[
        SizedBox(
          height: 48,
          child: Row(children: [
            Expanded(child: Semantics(header: true, child: Text('Akun pelanggan Anda', style: EgText.title))),
            EgButton.text('Tambah', icon: 'i-plus', onPressed: () => context.push('/akun-pelanggan')),
          ]),
        ),
        Surface(
          child: Column(children: [
            for (var i = 0; i < listed.length; i++) ...[
              if (i > 0) const Divider(height: 1, indent: 68, color: EgColors.line),
              _LinkRow(listed[i]),
            ],
          ]),
        ),
      ],
    ]);
  }
}

class _ActionCard extends StatelessWidget {
  const _ActionCard({required this.tone, required this.icon, required this.title, required this.body, this.reason, this.button});
  final String tone;
  final String icon;
  final String title;
  final List<InlineSpan> body;
  final String? reason;
  final Widget? button;

  static List<InlineSpan> _ident(MemberCustomerLink l) => [
        if (l.customerNo != null) ...[
          const TextSpan(text: 'No. Pelanggan '),
          TextSpan(text: l.customerNo, style: const TextStyle(fontFeatures: tabular)),
          const TextSpan(text: ' di '),
        ],
        TextSpan(text: l.company.name),
      ];

  factory _ActionCard.go(BuildContext context) => _ActionCard(
        tone: 'go',
        icon: 'i-idcard',
        title: 'Satu langkah lagi agar pembelian Anda menjadi poin',
        body: const [TextSpan(text: 'Hubungkan akun pelanggan Egafood Anda. Poin dari pembelian sebelumnya juga bisa ikut masuk.')],
        button: EgButton('Hubungkan sekarang', kind: EgButtonKind.accent, medium: true, onPressed: () => context.push('/akun-pelanggan')),
      );

  factory _ActionCard.wait(MemberCustomerLink l) => _ActionCard(
        tone: 'wait',
        icon: 'i-hourglass',
        title: 'Akun pelanggan sedang diverifikasi',
        body: [..._ident(l), const TextSpan(text: ' sedang diperiksa admin.')],
      );

  factory _ActionCard.doc(BuildContext context, MemberCustomerLink l) => _ActionCard(
        tone: 'wait',
        icon: 'i-doc',
        title: 'Tim Egafood meminta dokumen tambahan',
        body: [
          const TextSpan(text: 'Pengajuan '),
          ..._ident(l),
          const TextSpan(text: '.'),
          if (l.documentRequest?.dueAt != null) ...[
            const TextSpan(text: ' Kirim sebelum '),
            TextSpan(
                text: fmtDateTime(l.documentRequest!.dueAt!),
                style: inter(600, 13, 18).copyWith(fontFeatures: tabular)),
            const TextSpan(text: '.'),
          ],
        ],
        button: EgButton.secondary('Lihat permintaan', medium: true, onPressed: () => context.push('/status/${l.id}')),
      );

  factory _ActionCard.rejected(BuildContext context, MemberCustomerLink l) => _ActionCard(
        tone: 'err',
        icon: 'i-alert',
        title: 'Pengajuan belum bisa disetujui',
        body: _ident(l),
        reason: l.rejectedReasonLabel,
        button: EgButton.secondary('Ajukan ulang', medium: true, onPressed: () => context.push('/status/${l.id}')),
      );

  @override
  Widget build(BuildContext context) {
    final go = tone == 'go', wait = tone == 'wait', err = tone == 'err';
    final bg = go ? EgColors.primary : wait ? EgColors.waitBg : EgColors.surface;
    final titleC = go ? Colors.white : EgColors.title;
    final bodyC = go ? EgColors.onCard2 : wait ? EgExtra.onWaitBg : EgColors.text2;
    return Semantics(
      container: true,
      liveRegion: !go,
      child: Container(
        padding: const EdgeInsets.all(EgSpace.s4),
        decoration: BoxDecoration(
          color: bg,
          borderRadius: BorderRadius.circular(EgRadius.lg),
          border: err ? Border.all(color: EgColors.err, width: 1.5) : null,
          boxShadow: go ? EgShadow.e3 : null,
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Container(
              width: 40,
              height: 40,
              decoration: BoxDecoration(
                  color: go ? EgColors.accent : err ? EgColors.errBg : Colors.white, borderRadius: BorderRadius.circular(EgRadius.md)),
              alignment: Alignment.center,
              child: EgIcon(icon,
                  size: 20,
                  color: go ? EgColors.onAccent : err ? EgColors.err : EgColors.wait,
                  tint: go ? EgColors.corn300 : null),
            ),
            const SizedBox(width: EgSpace.s3),
            Expanded(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(title, style: mont(700, 15, 20, color: titleC)),
                const SizedBox(height: 2),
                Text.rich(TextSpan(style: inter(400, 13, 18, color: bodyC), children: body)),
              ]),
            ),
          ]),
          if (reason != null) ...[
            const SizedBox(height: EgSpace.s3),
            Container(
              width: double.infinity,
              padding: const EdgeInsets.symmetric(horizontal: EgSpace.s3, vertical: EgSpace.s2),
              decoration: BoxDecoration(color: EgColors.errBg, borderRadius: BorderRadius.circular(EgRadius.sm)),
              child: Text('Alasan: $reason', style: inter(500, 13, 18, color: EgExtra.onErrBg)),
            ),
          ],
          if (button != null) ...[const SizedBox(height: EgSpace.s3), button!],
        ]),
      ),
    );
  }
}

class _LinkRow extends StatelessWidget {
  const _LinkRow(this.l);
  final MemberCustomerLink l;

  @override
  Widget build(BuildContext context) {
    final (label, tone, icon) = switch (l.status) {
      MemberCustomerLinkStatus.linked => ('Terhubung', Tone.ok, 'i-check-circle'),
      MemberCustomerLinkStatus.pendingVerification => ('Diverifikasi', Tone.warn, 'i-hourglass'),
      MemberCustomerLinkStatus.waitingMemberDocument => ('Dokumen diminta', Tone.warn, 'i-doc'),
      MemberCustomerLinkStatus.rejected => ('Ditolak', Tone.err, 'i-x'),
      _ => ('Tidak aktif', Tone.info, 'i-lock'),
    };
    return InkWell(
      onTap: () => context.push('/status/${l.id}'),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
        child: Row(children: [
          const LeadIcon('i-building'),
          const SizedBox(width: EgSpace.s3),
          Expanded(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(l.company.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: inter(600, 14, 20, color: EgColors.text)),
              const SizedBox(height: 2),
              Text(l.customerNo == null ? 'Lewat nomor HP' : 'No. Pelanggan ${l.customerNo}',
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: inter(400, 12, 16, color: EgColors.text2).copyWith(fontFeatures: tabular)),
              const SizedBox(height: EgSpace.s2),
              StatusChip(label, tone: tone, icon: icon),
            ]),
          ),
          const EgIcon('i-chev-r', size: 20, color: EgColors.iconMuted),
        ]),
      ),
    );
  }
}
