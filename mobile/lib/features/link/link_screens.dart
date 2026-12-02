// Hubungkan akun pelanggan: M-07 pilih jalur, M-08 hasil via HP (dan tidak ditemukan), M-07b No. Pelanggan
// (+ pilihan perusahaan bila nomor ada di beberapa database), M-07c verifikasi manual. Respons "tidak ditemukan"
// seragam (anti-enumerasi §B4.3). Nama perusahaan selalu dari API (CompanyRef), tidak ada daftar di aplikasi.
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import 'evidence_upload.dart';

/// Daftar pengajuan/hubungan akun pelanggan milik member (Beranda, status).
final customerLinksProvider = FutureProvider.autoDispose<List<MemberCustomerLink>>((ref) async {
  return (await ref.watch(memberApiProvider).listCustomerLinks()).data;
});

class LinkFlow {
  const LinkFlow({this.candidates = const [], this.customerNo, this.choices = const []});
  final List<PhoneCandidatesResponseDataItem> candidates;
  final String? customerNo;
  final List<CompanyRef> choices;
}

final linkFlowProvider = NotifierProvider<LinkFlowNotifier, LinkFlow>(LinkFlowNotifier.new);

class LinkFlowNotifier extends Notifier<LinkFlow> {
  @override
  LinkFlow build() => const LinkFlow();
  void candidates(List<PhoneCandidatesResponseDataItem> c) => state = LinkFlow(candidates: c);
  void choices(String no, List<CompanyRef> c) => state = LinkFlow(candidates: state.candidates, customerNo: no, choices: c);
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
    case LinkResultResult.needsDatabaseChoice:
      context.push('/akun-pelanggan/pilih-perusahaan');
    default:
      context.push('/akun-pelanggan/tidak-ditemukan');
  }
}

enum LinkPath { phone, customerNo, manual }

// ---------------------------------------------------------------- M-07

class ChoosePathScreen extends ConsumerStatefulWidget {
  const ChoosePathScreen({super.key, this.initial, this.firstRun = false});
  final LinkPath? initial;
  final bool firstRun;
  @override
  ConsumerState<ChoosePathScreen> createState() => _ChoosePathState();
}

class _ChoosePathState extends ConsumerState<ChoosePathScreen> {
  late LinkPath _p = widget.initial ?? LinkPath.phone;
  bool _busy = false;

  Future<void> _next() async {
    switch (_p) {
      case LinkPath.customerNo:
        context.push('/akun-pelanggan/no-pelanggan');
      case LinkPath.manual:
        context.push('/akun-pelanggan/manual');
      case LinkPath.phone:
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
  }

  @override
  Widget build(BuildContext context) {
    Widget pick(LinkPath p, String icon, String title, String sub, {String? badge}) => Padding(
          padding: const EdgeInsets.only(bottom: EgSpace.s3),
          child: PickCard(
              selected: _p == p, icon: icon, title: title, subtitle: sub, badge: badge, onTap: () => setState(() => _p = p)),
        );
    return EgPage(
      top: EgTopBar(
          title: 'Akun pelanggan',
          onBack: () => context.canPop() ? context.pop() : context.go('/beranda')),
      footerStyle: FooterStyle.bar,
      children: [
        const AlertBox(
            'Poin dihitung dari Delivery Order atas nama akun pelanggan Anda di Egafood. Hubungkan akun tersebut agar poinnya masuk ke sini.'),
        const SizedBox(height: EgSpace.s4),
        pick(LinkPath.phone, 'i-search', 'Cari dengan nomor HP saya',
            'Kami cocokkan dengan nomor HP yang terdaftar di data pelanggan Egafood.',
            badge: 'Disarankan'),
        pick(LinkPath.customerNo, 'i-idcard', 'Masukkan No. Pelanggan',
            'Tercantum pada dokumen pengiriman atau faktur dari Egafood.'),
        pick(LinkPath.manual, 'i-doc', 'Ajukan verifikasi manual',
            'Unggah foto dokumen pengiriman atau faktur. Diverifikasi tim Egafood.'),
      ],
      footer: [
        EgButton('Lanjut', busy: _busy, onPressed: _next),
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
        EgButton.text('Akun saya tidak ada di sini', expand: true, onPressed: () => context.go('/akun-pelanggan?jalur=no')),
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
              'Kami belum menemukan akun pelanggan dengan nomor ini. Coba masukkan No. Pelanggan, atau ajukan verifikasi manual.',
              center: true),
        ],
        footer: [
          EgButton('Masukkan No. Pelanggan', icon: 'i-idcard', onPressed: () => context.pushReplacement('/akun-pelanggan/no-pelanggan')),
          EgButton.secondary('Ajukan verifikasi manual', icon: 'i-doc', onPressed: () => context.pushReplacement('/akun-pelanggan/manual')),
        ],
      );
}

// ---------------------------------------------------------------- M-07b

class CustomerNoScreen extends ConsumerStatefulWidget {
  const CustomerNoScreen({super.key});
  @override
  ConsumerState<CustomerNoScreen> createState() => _CustomerNoState();
}

class _CustomerNoState extends ConsumerState<CustomerNoScreen> {
  final _c = TextEditingController();
  String? _err;
  bool _busy = false;

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  Future<void> _find() async {
    final no = _c.text.trim();
    if (no.isEmpty) {
      setState(() => _err = 'Masukkan No. Pelanggan');
      return;
    }
    setState(() {
      _err = null;
      _busy = true;
    });
    try {
      final r = await ref.read(memberApiProvider).linkByCustomerNo(LinkByCustomerNoRequest(customerNo: no));
      if (!mounted) return;
      if (r.data.result == LinkResultResult.needsDatabaseChoice) {
        ref.read(linkFlowProvider.notifier).choices(no, r.data.databaseChoices ?? const []);
      }
      goLinkResult(context, ref, r.data);
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      if (a.code == ErrorCode.validationFailed) {
        setState(() => _err = 'Periksa kembali No. Pelanggan');
      } else {
        _showError(context, a);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => EgPage(
        top: const EgTopBar(title: 'Akun pelanggan'),
        children: [
          const SizedBox(height: EgSpace.s2),
          Semantics(header: true, child: Text('Masukkan No. Pelanggan', style: EgText.head20)),
          Lede.text('Tercantum pada dokumen pengiriman atau faktur dari Egafood.'),
          const SizedBox(height: EgSpace.s6),
          EgField(
            label: 'No. Pelanggan',
            error: _err,
            child: EgInput(
              controller: _c,
              hint: 'Contoh: CUST-00125',
              error: _err != null,
              number: true,
              maxLength: LinkByCustomerNoRequest.customerNoMaxLength,
              textCapitalization: TextCapitalization.characters,
              textInputAction: TextInputAction.search,
              onSubmitted: (_) => _find(),
            ),
          ),
          const InfoNote(
              'Jika nomor HP Anda tidak sama dengan data pelanggan, pengajuan diperiksa dulu oleh tim Egafood sebelum terhubung.'),
        ],
        footer: [EgButton('Cari akun', busy: _busy, onPressed: _find)],
      );
}

class CompanyChoiceScreen extends ConsumerStatefulWidget {
  const CompanyChoiceScreen({super.key});
  @override
  ConsumerState<CompanyChoiceScreen> createState() => _CompanyChoiceState();
}

class _CompanyChoiceState extends ConsumerState<CompanyChoiceScreen> {
  String? _db;
  bool _busy = false;

  Future<void> _go() async {
    final f = ref.read(linkFlowProvider);
    setState(() => _busy = true);
    try {
      final r = await ref
          .read(memberApiProvider)
          .linkByCustomerNo(LinkByCustomerNoRequest(customerNo: f.customerNo!, databaseId: _db));
      if (mounted) goLinkResult(context, ref, r.data);
    } catch (x) {
      if (mounted) _showError(context, ApiException.from(x));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final f = ref.watch(linkFlowProvider);
    return EgPage(
      top: const EgTopBar(title: 'Akun pelanggan'),
      footerStyle: FooterStyle.bar,
      children: [
        const SizedBox(height: EgSpace.s2),
        Semantics(header: true, child: Text('Pilih perusahaan', style: EgText.title)),
        Lede([
          const TextSpan(text: 'No. Pelanggan '),
          bold(f.customerNo ?? '', number: true),
          const TextSpan(text: ' terdaftar di lebih dari satu perusahaan Egafood. Pilih tempat Anda berbelanja.'),
        ], top: 4),
        const SizedBox(height: EgSpace.s4),
        for (final c in f.choices)
          Padding(
            padding: const EdgeInsets.only(bottom: EgSpace.s3),
            child: PickCard(
              selected: _db == c.databaseId,
              onTap: () => setState(() => _db = c.databaseId),
              semanticLabel: c.name,
              body: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                CoChip(c.name),
                const SizedBox(height: EgSpace.s2),
                Text('No. Pelanggan ${f.customerNo ?? ''}',
                    style: inter(500, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
              ]),
            ),
          ),
      ],
      footer: [EgButton('Lanjut', busy: _busy, onPressed: _db == null ? null : _go)],
    );
  }
}

// ---------------------------------------------------------------- M-07c

final companiesProvider = FutureProvider.autoDispose<List<CompanyRef>>((ref) async {
  return (await ref.watch(memberApiProvider).listCompanies()).data;
});

class ManualScreen extends ConsumerStatefulWidget {
  const ManualScreen({super.key});
  @override
  ConsumerState<ManualScreen> createState() => _ManualState();
}

class _ManualState extends ConsumerState<ManualScreen> {
  final _no = TextEditingController();
  late final _up = EvidenceUploads(ref, max: ManualLinkRequestRequest.uploadIdsMaxItems);
  CompanyRef? _co;
  String? _coErr, _noErr, _upErr;
  bool _busy = false;

  @override
  void dispose() {
    _no.dispose();
    _up.dispose();
    super.dispose();
  }

  Future<void> _chooseCompany(List<CompanyRef> list) async {
    final c = await showModalBottomSheet<CompanyRef>(
      context: context,
      backgroundColor: EgColors.surface,
      isScrollControlled: true,
      shape: const RoundedRectangleBorder(borderRadius: BorderRadius.vertical(top: Radius.circular(EgRadius.sheet))),
      builder: (c) => SafeArea(
        child: ConstrainedBox(
          constraints: BoxConstraints(maxHeight: MediaQuery.sizeOf(c).height * .7),
          child: ListView(shrinkWrap: true, padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s5, EgSpace.s4, EgSpace.s3), children: [
            Text('Pilih perusahaan', style: EgText.title),
            const SizedBox(height: EgSpace.s3),
            for (final x in list)
              InkWell(
                onTap: () => Navigator.pop(c, x),
                borderRadius: BorderRadius.circular(EgRadius.md),
                child: SizedBox(
                  height: 56,
                  child: Row(children: [
                    LeadIcon('i-building', active: _co?.databaseId == x.databaseId),
                    const SizedBox(width: EgSpace.s3),
                    Expanded(child: Text(x.name, style: inter(600, 14, 20, color: EgColors.text))),
                    if (_co?.databaseId == x.databaseId) const EgIcon('i-check', size: 20, color: EgColors.primary),
                  ]),
                ),
              ),
          ]),
        ),
      ),
    );
    if (c != null) {
      setState(() {
        _co = c;
        _coErr = null;
      });
    }
  }

  Future<void> _submit() async {
    setState(() {
      _coErr = _co == null ? 'Pilih perusahaan' : null;
      // I4a-4: backend mewajibkan No. Pelanggan untuk pengajuan manual.
      _noErr = _no.text.trim().isEmpty ? 'Masukkan No. Pelanggan' : null;
      _upErr = _up.items.isEmpty ? 'Tambahkan minimal ${ManualLinkRequestRequest.uploadIdsMinItems} foto' : null;
    });
    if (_coErr != null || _noErr != null || _upErr != null || !_up.ready) return;
    setState(() => _busy = true);
    try {
      final r = await ref.read(memberApiProvider).manualLinkRequest(
          ManualLinkRequestRequest(databaseId: _co!.databaseId, customerNo: _no.text.trim(), uploadIds: _up.ids));
      ref.invalidate(customerLinksProvider);
      if (mounted) context.go('/status/${r.data.id}');
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      if (a.code == ErrorCode.validationFailed && a.field('customer_no') != null) {
        setState(() => _noErr = a.field('customer_no') == 'NOT_FOUND'
            ? 'No. Pelanggan tidak ditemukan di perusahaan ini. Periksa lagi.'
            : 'Periksa kembali No. Pelanggan');
      } else if (a.code == ErrorCode.validationFailed && a.field('upload_ids') != null) {
        setState(() => _upErr = 'Foto sudah tidak berlaku. Hapus, lalu tambahkan lagi.');
      } else if (a.code == ErrorCode.stateConflict) {
        await showEgDialog<void>(context,
            icon: 'i-hourglass',
            title: 'Akun pelanggan sedang diproses',
            body: 'No. Pelanggan ini sedang dalam pengajuan lain. Coba lagi nanti atau hubungi tim Egafood.',
            actions: [('Tutup', null)]);
      } else {
        _showError(context, a);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final cos = ref.watch(companiesProvider);
    return EgPage(
      top: const EgTopBar(title: 'Akun pelanggan'),
      footerStyle: FooterStyle.bar,
      children: [
        const SizedBox(height: EgSpace.s2),
        Semantics(header: true, child: Text('Ajukan verifikasi manual', style: EgText.head20)),
        Lede.text('Tim Egafood akan mencocokkan dokumen Anda dengan data pelanggan.'),
        const SizedBox(height: EgSpace.s4),
        EgField(
          label: 'Perusahaan',
          error: _coErr ?? (cos.hasError ? 'Daftar perusahaan belum bisa dimuat. Ketuk untuk mencoba lagi.' : null),
          child: Material(
            color: EgColors.surface,
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(EgRadius.lg),
              side: BorderSide(color: _coErr != null ? EgColors.err : EgColors.lineStrong, width: _coErr != null ? 2 : 1.5),
            ),
            child: InkWell(
              borderRadius: BorderRadius.circular(EgRadius.lg),
              onTap: cos.hasValue
                  ? () => _chooseCompany(cos.value!)
                  : cos.hasError
                      ? () => ref.invalidate(companiesProvider)
                      : null,
              child: SizedBox(
                height: 52,
                child: Padding(
                  padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
                  child: Row(children: [
                    const EgIcon('i-building', size: 20, color: EgColors.link),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Text(
                        _co?.name ?? (cos.isLoading ? 'Memuat…' : 'Pilih perusahaan'),
                        overflow: TextOverflow.ellipsis,
                        style: EgText.input.copyWith(color: _co == null ? EgExtra.placeholder : EgColors.text),
                      ),
                    ),
                    const EgIcon('i-chev-d', size: 20, color: EgColors.iconMuted),
                  ]),
                ),
              ),
            ),
          ),
        ),
        const SizedBox(height: EgSpace.s4),
        EgField(
          label: 'No. Pelanggan',
          error: _noErr,
          child: EgInput(
            controller: _no,
            hint: 'Contoh: CUST-00125',
            error: _noErr != null,
            number: true,
            maxLength: ManualLinkRequestRequest.customerNoMaxLength,
            textCapitalization: TextCapitalization.characters,
            onChanged: (_) {
              if (_noErr != null) setState(() => _noErr = null);
            },
          ),
        ),
        const SizedBox(height: EgSpace.s4),
        ListenableBuilder(
          listenable: _up,
          builder: (context, _) => EgField(
            label: 'Foto dokumen pengiriman atau faktur',
            counter: '${_up.items.length} dari ${_up.max}',
            error: _up.errorText ?? (_up.items.isEmpty ? _upErr : null),
            hint: 'Pastikan nama toko dan No. Pelanggan terbaca jelas. $evidenceRulesHint.',
            child: Padding(padding: const EdgeInsets.only(top: 2), child: EvidenceTiles(uploads: _up)),
          ),
        ),
      ],
      footer: [
        ListenableBuilder(
          listenable: _up,
          builder: (context, _) => EgButton(
            _up.busy ? 'Menunggu unggahan selesai…' : 'Kirim pengajuan',
            busy: _busy,
            onPressed: _up.busy || _up.hasFailed ? null : _submit,
          ),
        ),
      ],
    );
  }
}
