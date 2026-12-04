// Hubungkan akun pelanggan hanya lewat nomor HP akun (V3-3, dokumen 48 §8): M-07 cari, M-08 hasil (dan tidak
// ditemukan). Jalur No. Pelanggan dan verifikasi manual dihapus; HP yang dipakai beberapa customer tetap menjadi
// PENDING untuk diverifikasi admin (RG-7). Respons "tidak ditemukan" seragam (anti-enumerasi §B4.3). Nama perusahaan
// selalu dari API (CompanyRef).
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../home/promotions.dart' show SupportContactCard;

/// Daftar pengajuan/hubungan akun pelanggan milik member (Beranda, status).
final customerLinksProvider = FutureProvider.autoDispose<List<MemberCustomerLink>>((ref) async {
  return (await ref.watch(memberApiProvider).listCustomerLinks()).data;
});

class LinkFlow {
  const LinkFlow({this.candidates = const []});
  final List<PhoneCandidatesResponseDataItem> candidates;
}

final linkFlowProvider = NotifierProvider<LinkFlowNotifier, LinkFlow>(LinkFlowNotifier.new);

class LinkFlowNotifier extends Notifier<LinkFlow> {
  @override
  LinkFlow build() => const LinkFlow();
  void candidates(List<PhoneCandidatesResponseDataItem> c) => state = LinkFlow(candidates: c);
}

void _showError(BuildContext context, ApiException a) {
  if (a.code == ErrorCode.rateLimited) {
    showEgSnack(context,
        a.retryAfter == null
            ? 'Terlalu banyak pencarian. Coba lagi nanti.'
            : 'Terlalu banyak pencarian. Coba lagi dalam ${fmtCountdown(a.retryAfter!)}.',
        icon: 'i-clock');
    return;
  }
  showEgSnack(context, a.userMessage, icon: a.isNetwork ? 'i-wifi-off' : 'i-alert', error: true);
}

/// Pindah layar sesuai hasil pencocokan.
void goLinkResult(BuildContext context, WidgetRef ref, LinkResult r) {
  ref.invalidate(customerLinksProvider);
  switch (r.result) {
    case LinkResultResult.linked:
    case LinkResultResult.pending:
      if (r.link != null) {
        context.go('/status/${r.link!.id}');
      } else {
        context.go('/beranda');
      }
    default:
      context.push('/akun-pelanggan/tidak-ditemukan');
  }
}

// ---------------------------------------------------------------- M-07

class ChoosePathScreen extends ConsumerStatefulWidget {
  const ChoosePathScreen({super.key, this.firstRun = false});
  final bool firstRun;
  @override
  ConsumerState<ChoosePathScreen> createState() => _ChoosePathState();
}

class _ChoosePathState extends ConsumerState<ChoosePathScreen> {
  bool _busy = false;

  Future<void> _find() async {
    setState(() => _busy = true);
    try {
      final r = await ref.read(memberApiProvider).phoneCandidates();
      ref.read(linkFlowProvider.notifier).candidates(r.data);
      if (!mounted) return;
      context.push(r.data.isEmpty ? '/akun-pelanggan/tidak-ditemukan' : '/akun-pelanggan/hp');
    } catch (x) {
      if (mounted) _showError(context, ApiException.from(x));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final phone = ref.watch(sessionProvider).member?.phoneMasked;
    return EgPage(
      top: EgTopBar(
          title: 'Akun pelanggan',
          onBack: () => context.canPop() ? context.pop() : context.go('/beranda')),
      footerStyle: FooterStyle.bar,
      children: [
        const SizedBox(height: EgSpace.s4),
        const StatusArt(icon: 'i-search', tone: ArtTone.neu, small: true),
        const SizedBox(height: EgSpace.s6),
        Semantics(
            header: true, child: Text('Hubungkan akun pelanggan', textAlign: TextAlign.center, style: EgText.head20)),
        Lede([
          const TextSpan(text: 'Kami cari akun pelanggan Egafood yang terdaftar dengan nomor '),
          if (phone != null) bold(noBreak(phone), number: true) else const TextSpan(text: 'HP Anda'),
          const TextSpan(text: '. Poin dari faktur akun tersebut akan masuk ke sini.'),
        ], center: true),
        const SizedBox(height: EgSpace.s6),
        const InfoNote('Nomor HP Anda berbeda dengan yang terdaftar di Egafood? Hubungi tim kami lewat Bantuan.',
            icon: 'i-headset'),
      ],
      footer: [
        EgButton('Cari akun saya', icon: 'i-search', busy: _busy, onPressed: _find),
        EgButton.text('Nanti saja', expand: true, onPressed: () => context.go('/beranda')),
      ],
    );
  }
}

// ---------------------------------------------------------------- M-08

class PhoneResultsScreen extends ConsumerStatefulWidget {
  const PhoneResultsScreen({super.key});
  @override
  ConsumerState<PhoneResultsScreen> createState() => _PhoneResultsState();
}

class _PhoneResultsState extends ConsumerState<PhoneResultsScreen> {
  // Belum ada yang dicentang: member memilih sendiri akun miliknya (keputusan I4b-9).
  final _sel = <String>{};
  bool _busy = false;

  Future<void> _link() async {
    setState(() => _busy = true);
    try {
      final r = await ref.read(memberApiProvider).linkByPhone(LinkByPhoneRequest(candidateIds: _sel.toList()));
      if (!mounted) return;
      final withLink = r.data.where((x) => x.link != null).toList();
      if (withLink.length == 1) {
        goLinkResult(context, ref, withLink.first);
      } else if (withLink.isEmpty) {
        goLinkResult(context, ref, r.data.first);
      } else {
        ref.invalidate(customerLinksProvider);
        final linked = withLink.where((x) => x.result == LinkResultResult.linked).length;
        context.go('/beranda');
        showEgSnack(context,
            linked == withLink.length ? '$linked akun pelanggan terhubung.' : '${withLink.length} akun diajukan. Lihat statusnya di Beranda.',
            icon: 'i-check-circle');
      }
    } catch (x) {
      if (mounted) _showError(context, ApiException.from(x));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final cands = ref.watch(linkFlowProvider).candidates;
    final phone = ref.watch(sessionProvider).member?.phoneMasked;
    final n = _sel.length;
    return EgPage(
      top: const EgTopBar(title: 'Akun pelanggan'),
      footerStyle: FooterStyle.bar,
      children: [
        const SizedBox(height: EgSpace.s2),
        Semantics(header: true, child: Text('Kami menemukan ${cands.length} akun pelanggan', style: EgText.title)),
        Lede([
          if (phone != null) ...[const TextSpan(text: 'dengan nomor '), bold(noBreak(phone), number: true), const TextSpan(text: '. ')],
          const TextSpan(text: 'Pilih yang memang milik Anda.'),
        ], top: 4),
        const SizedBox(height: EgSpace.s4),
        for (final c in cands)
          Padding(
            padding: const EdgeInsets.only(bottom: EgSpace.s3),
            child: PickCard(
              checkbox: true,
              selected: _sel.contains(c.candidateId),
              onTap: () => setState(() => _sel.contains(c.candidateId) ? _sel.remove(c.candidateId) : _sel.add(c.candidateId)),
              semanticLabel: '${c.company.name}, nama disamarkan ${c.customerName}, No. Pelanggan ${c.customerNoMasked}',
              body: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                CoChip(c.company.name),
                const SizedBox(height: EgSpace.s2),
                Text(c.customerName, style: inter(600, 17, 24, color: EgColors.title, ls: .32)),
                const SizedBox(height: 2),
                Text('No. Pelanggan ${c.customerNoMasked}',
                    style: inter(500, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
              ]),
            ),
          ),
        const InfoNote('Nama disamarkan untuk melindungi data pelanggan. Bukan akun Anda? Jangan dipilih.'),
      ],
      footer: [
        EgButton(n == 0 ? 'Pilih akun Anda' : 'Hubungkan $n akun', busy: _busy, onPressed: n == 0 ? null : _link),
        EgButton.text('Akun saya tidak ada di sini', expand: true, onPressed: () => context.push('/akun-pelanggan/tidak-ditemukan')),
      ],
    );
  }
}

class NotFoundScreen extends StatelessWidget {
  const NotFoundScreen({super.key});
  @override
  Widget build(BuildContext context) => EgPage(
        top: const EgTopBar(title: 'Akun pelanggan'),
        children: [
          const StatusArt(icon: 'i-search', tone: ArtTone.neu),
          const SizedBox(height: 28),
          Semantics(header: true, child: Text('Akun belum ditemukan', textAlign: TextAlign.center, style: EgText.head20)),
          Lede.text(
              'Kami belum menemukan akun pelanggan dengan nomor HP Anda. Pastikan nomor ini sama dengan yang terdaftar '
              'di Egafood, atau hubungi tim kami lewat Bantuan agar dibantu menghubungkan akun.',
              center: true),
          const SizedBox(height: EgSpace.s6),
          const SupportContactCard(),
        ],
        footer: [
          EgButton('Buka Bantuan', icon: 'i-headset', onPressed: () => context.push('/bantuan')),
          EgButton.text('Kembali ke Beranda', expand: true, onPressed: () => context.go('/beranda')),
        ],
      );
}
