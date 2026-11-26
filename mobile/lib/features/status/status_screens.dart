// M-09 Status pengajuan (menunggu, ditolak, terhubung) dan M-09b Dokumen tambahan (status, kirim, terkirim, status
// sudah berubah). Semua isi dari GET /membership/customer-mapping/{link_id}; pesan admin tampil apa adanya.
// Rekap DO yang ikut diklaim (M-09 terhubung) menunggu API transaksi member (I-6).
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../link/evidence_upload.dart';
import '../link/link_screens.dart';

final linkProvider = FutureProvider.autoDispose.family<MemberCustomerLink, String>((ref, id) async {
  return (await ref.watch(memberApiProvider).getCustomerLink(id)).data;
});

List<InlineSpan> _ident(MemberCustomerLink l, {String sep = ' · '}) => [
      if (l.customerNo != null) ...[const TextSpan(text: 'No. Pelanggan '), bold(l.customerNo!, number: true), TextSpan(text: sep)],
      bold(l.company.name),
    ];

StepItem _received(MemberCustomerLink l) => StepItem(EgStepState.done, 'i-check', 'Pengajuan diterima', fmtDateTime(l.submittedAt));
const _linkedNext = StepItem(EgStepState.next, 'i-idcard', 'Akun terhubung', 'Poin dari transaksi sebelumnya akan ikut masuk');

class StatusScreen extends ConsumerWidget {
  const StatusScreen({super.key, required this.linkId});
  final String linkId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final a = ref.watch(linkProvider(linkId));
    void home() => context.go('/beranda');
    final top = EgTopBar(title: 'Status pengajuan', onBack: () => context.canPop() ? context.pop() : home());
    return a.when(
      loading: () => EgPage(top: top, children: const [LoadingBody()]),
      error: (e, _) {
        final x = ApiException.from(e);
        return EgPage(top: top, children: [
          ErrorBody(
              message: x.status == 404 ? 'Pengajuan ini tidak ditemukan.' : x.userMessage,
              onRetry: () => ref.invalidate(linkProvider(linkId))),
        ]);
      },
      data: (l) => RefreshIndicator(
        color: EgColors.primary,
        onRefresh: () => ref.refresh(linkProvider(linkId).future),
        child: _body(context, l, top, home),
      ),
    );
  }

  Widget _body(BuildContext context, MemberCustomerLink l, Widget top, VoidCallback home) {
    Widget title(String t) => Padding(
          padding: const EdgeInsets.only(top: EgSpace.s6),
          child: Semantics(header: true, child: Text(t, textAlign: TextAlign.center, style: EgText.head20)),
        );
    switch (l.status) {
      case MemberCustomerLinkStatus.waitingMemberDocument:
        final d = l.documentRequest;
        final late = d?.dueAt != null && d!.dueAt!.isBefore(DateTime.now());
        return EgPage(top: top, children: [
          const StatusArt(icon: 'i-doc', small: true),
          title('Tim Egafood butuh dokumen tambahan'),
          Lede(_ident(l), center: true),
          if (d?.message != null) _AdminMessage(d!.message!),
          if (d?.dueAt != null)
            Padding(
              padding: const EdgeInsets.only(top: EgSpace.s3),
              child: Row(mainAxisAlignment: MainAxisAlignment.center, children: [
                EgIcon('i-calendar', size: 16, color: late ? EgColors.err : EgColors.wait),
                const SizedBox(width: EgSpace.s2),
                Flexible(
                  child: Text.rich(TextSpan(style: inter(600, 13, 18, color: EgColors.text), children: [
                    TextSpan(text: late ? 'Batas kirim ' : 'Kirim sebelum '),
                    TextSpan(text: fmtDateTime(d!.dueAt!), style: const TextStyle(fontFeatures: tabular)),
                    if (late) TextSpan(text: ' sudah lewat', style: inter(400, 13, 18, color: EgColors.text2)),
                  ])),
                ),
              ]),
            ),
          const SizedBox(height: EgSpace.s4),
          EgSteps([
            _received(l),
            const StepItem(EgStepState.now, 'i-doc', 'Kirim dokumen tambahan', 'Menunggu dokumen dari Anda'),
            const StepItem(EgStepState.next, 'i-hourglass', 'Verifikasi tim Egafood'),
            _linkedNext,
          ]),
        ], footer: [
          EgButton('Kirim dokumen', onPressed: () => context.push('/status/${l.id}/dokumen')),
          EgButton.text('Kembali ke Beranda', expand: true, onPressed: home),
        ]);
      case MemberCustomerLinkStatus.rejected:
        return EgPage(top: top, children: [
          const StatusArt(icon: 'i-alert', tone: ArtTone.err, small: true),
          title('Pengajuan belum bisa disetujui'),
          Lede(_ident(l), center: true),
          if (l.rejectedReasonLabel != null) _Reason(l.rejectedReasonLabel!),
          const SizedBox(height: EgSpace.s4),
          EgSteps([
            _received(l),
            const StepItem(EgStepState.fail, 'i-x', 'Verifikasi tim Egafood', 'Tidak disetujui'),
          ]),
        ], footer: [
          EgButton('Ajukan ulang',
              onPressed: () => context.go(l.customerNo != null ? '/akun-pelanggan?jalur=no' : '/akun-pelanggan')),
          EgButton.text('Kembali ke Beranda', expand: true, onPressed: home),
        ]);
      case MemberCustomerLinkStatus.linked:
        return EgPage(top: top, children: [
          const StatusArt(icon: 'i-check-circle', tone: ArtTone.ok, small: true),
          title('Akun pelanggan terhubung'),
          Lede([
            ..._ident(l, sep: ' di '),
            const TextSpan(text: ' sekarang terhubung. Pembelian berikutnya otomatis menjadi poin.'),
          ], center: true),
        ], footer: [
          EgButton('Lihat Beranda', onPressed: home),
        ]);
      case MemberCustomerLinkStatus.pendingVerification:
        return EgPage(top: top, children: [
          const StatusArt(icon: 'i-hourglass', badge: 'i-shield'),
          title('Pengajuan sedang diverifikasi'),
          Lede([
            const TextSpan(text: 'Tim Egafood sedang mencocokkan data Anda dengan '),
            ..._ident(l, sep: ' di '),
            const TextSpan(text: '.'),
          ], center: true),
          const SizedBox(height: EgSpace.s6),
          EgSteps([
            _received(l),
            const StepItem(EgStepState.now, 'i-hourglass', 'Verifikasi tim Egafood', 'Sedang berjalan'),
            _linkedNext,
          ]),
        ], footer: [
          EgButton.secondary('Kembali ke Beranda', onPressed: home),
        ]);
      default:
        // SUSPENDED / UNLINKED: belum ada hi-fi khusus; tampilan netral tanpa alasan internal.
        return EgPage(top: top, children: [
          const StatusArt(icon: 'i-lock', tone: ArtTone.neu, small: true),
          title('Akun pelanggan tidak aktif'),
          Lede([
            ..._ident(l, sep: ' di '),
            const TextSpan(text: ' sedang tidak terhubung. Hubungi tim Egafood untuk informasi lebih lanjut.'),
          ], center: true),
        ], footer: [
          EgButton.secondary('Kembali ke Beranda', onPressed: home),
        ]);
    }
  }
}

/// .d-msg — pesan admin (kuning: permintaan, bukan penolakan).
class _AdminMessage extends StatelessWidget {
  const _AdminMessage(this.text);
  final String text;
  @override
  Widget build(BuildContext context) => Container(
        margin: const EdgeInsets.only(top: EgSpace.s4),
        padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
        decoration: BoxDecoration(color: EgColors.waitBg, borderRadius: BorderRadius.circular(EgRadius.md)),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text('PESAN DARI TIM EGAFOOD', style: inter(600, 11, 16, color: EgExtra.onWaitBg, ls: .88)),
          const SizedBox(height: 2),
          Text(text, style: inter(500, 13, 18, color: EgExtra.onWaitBg)),
        ]),
      );
}

/// .reason2 — alasan penolakan dari admin.
class _Reason extends StatelessWidget {
  const _Reason(this.text);
  final String text;
  @override
  Widget build(BuildContext context) => Container(
        margin: const EdgeInsets.only(top: EgSpace.s4),
        padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
        decoration: BoxDecoration(color: EgColors.errBg, borderRadius: BorderRadius.circular(EgRadius.md)),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text('ALASAN DARI TIM EGAFOOD', style: inter(600, 11, 16, color: EgExtra.onErrBg, ls: .88)),
          const SizedBox(height: 2),
          Text(text, style: inter(500, 13, 18, color: EgExtra.onErrBg)),
        ]),
      );
}

// ---------------------------------------------------------------- M-09b.3 / .4 / .6

class DocumentsScreen extends ConsumerStatefulWidget {
  const DocumentsScreen({super.key, required this.linkId});
  final String linkId;
  @override
  ConsumerState<DocumentsScreen> createState() => _DocumentsState();
}

class _DocumentsState extends ConsumerState<DocumentsScreen> {
  late final _up = EvidenceUploads(ref, max: SubmitLinkDocumentsRequest.uploadIdsMaxItems);
  final _note = TextEditingController();
  bool _open = false;
  bool _busy = false;
  String? _upErr;

  @override
  void dispose() {
    _up.dispose();
    _note.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    setState(() {
      _busy = true;
      _upErr = null;
    });
    try {
      final note = _note.text.trim();
      final r = await ref.read(memberApiProvider).submitLinkDocuments(
          widget.linkId, SubmitLinkDocumentsRequest(uploadIds: _up.ids, note: note.isEmpty ? null : note));
      ref.invalidate(linkProvider(widget.linkId));
      ref.invalidate(customerLinksProvider);
      if (mounted) context.go('/status/${widget.linkId}/terkirim', extra: (r.data, _up.ids.length));
    } catch (x) {
      final a = ApiException.from(x);
      if (!mounted) return;
      if (a.isNetwork) {
        showEgSnack(context, 'Dokumen belum terkirim. Periksa koneksi internet.',
            icon: 'i-wifi-off', error: true, action: 'Coba lagi', onAction: _send);
      } else if (a.code == ErrorCode.stateConflict) {
        await _changed(a.details['reason'] as String?);
      } else if (a.code == ErrorCode.validationFailed) {
        setState(() => _upErr = 'Foto sudah tidak berlaku. Hapus, lalu tambahkan lagi.');
      } else {
        showEgSnack(context, a.userMessage, icon: 'i-alert', error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// M-09b.6: status sudah berubah (job batas dokumen atau keputusan admin). Foto yang belum terkirim dibuang.
  Future<void> _changed(String? reason) async {
    final decided = reason == MemberCustomerLinkStatus.linked.json || reason == MemberCustomerLinkStatus.rejected.json;
    await showEgDialog<void>(context,
        icon: 'i-hourglass',
        dismissible: false,
        title: decided ? 'Pengajuan sudah diputuskan' : 'Pengajuan sudah diperiksa ulang',
        body: decided
            ? 'Tim Egafood sudah memutuskan pengajuan Anda. Dokumen ini tidak perlu dikirim lagi.'
            : 'Batas pengiriman dokumen sudah lewat, jadi pengajuan Anda kembali diperiksa tim Egafood dengan dokumen yang ada. Dokumen ini tidak perlu dikirim lagi.',
        actions: [('Lihat status', null)]);
    ref.invalidate(linkProvider(widget.linkId));
    ref.invalidate(customerLinksProvider);
    if (mounted) context.go('/status/${widget.linkId}');
  }

  @override
  Widget build(BuildContext context) {
    final l = ref.watch(linkProvider(widget.linkId));
    final msg = l.value?.documentRequest?.message;
    final long = msg != null && msg.length > 110;
    return EgPage(
      top: const EgTopBar(title: 'Kirim dokumen'),
      footerStyle: FooterStyle.bar,
      children: [
        if (msg != null)
          Container(
            padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: EgSpace.s3),
            decoration: BoxDecoration(
                color: EgColors.surface, borderRadius: BorderRadius.circular(EgRadius.md), border: Border.all(color: EgColors.line)),
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('Yang diminta tim Egafood', style: inter(600, 12, 16, color: EgColors.primaryInk)),
              const SizedBox(height: 2),
              Text(long && !_open ? '${msg.substring(0, 110).trimRight()}…' : msg, style: inter(400, 13, 18, color: EgColors.text)),
              if (long)
                InkWell(
                  onTap: () => setState(() => _open = !_open),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(vertical: 6),
                    child: Text(_open ? 'Tutup' : 'Baca selengkapnya', style: inter(600, 13, 18, color: EgColors.link)),
                  ),
                ),
            ]),
          ),
        const SizedBox(height: EgSpace.s4),
        ListenableBuilder(
          listenable: _up,
          builder: (context, _) => EgField(
            label: 'Foto dokumen',
            counter: '${_up.items.length} dari ${_up.max}',
            error: _up.errorText ?? _upErr,
            hint: evidenceRulesHint,
            child: Padding(padding: const EdgeInsets.only(top: 2), child: EvidenceTiles(uploads: _up)),
          ),
        ),
        const SizedBox(height: EgSpace.s4),
        ListenableBuilder(
          listenable: _note,
          builder: (context, _) => EgField(
            label: 'Catatan untuk tim Egafood',
            optional: true,
            counter: '${_note.text.length}/${SubmitLinkDocumentsRequest.noteMaxLength}',
            child: EgInput(controller: _note, maxLines: 5, maxLength: SubmitLinkDocumentsRequest.noteMaxLength),
          ),
        ),
      ],
      footer: [
        ListenableBuilder(
          listenable: _up,
          builder: (context, _) {
            final n = _up.ids.length;
            return EgButton(
              _up.busy ? 'Menunggu unggahan selesai…' : (n == 0 ? 'Tambahkan foto' : 'Kirim $n foto'),
              busy: _busy,
              onPressed: _up.ready ? _send : null,
            );
          },
        ),
      ],
    );
  }
}

// ---------------------------------------------------------------- M-09b.5

class SentScreen extends StatelessWidget {
  const SentScreen({super.key, required this.link, required this.count});
  final MemberCustomerLink link;
  final int count;

  @override
  Widget build(BuildContext context) => EgPage(
        top: EgTopBar(title: 'Status pengajuan', close: true, onBack: () => context.go('/beranda')),
        children: [
          const StatusArt(icon: 'i-check-circle', tone: ArtTone.ok, small: true),
          Padding(
            padding: const EdgeInsets.only(top: EgSpace.s6),
            child: Semantics(header: true, child: Text('Dokumen terkirim', textAlign: TextAlign.center, style: EgText.head20)),
          ),
          Lede([
            TextSpan(text: '$count foto untuk '),
            ..._ident(link, sep: ' di '),
            const TextSpan(text: ' sudah diterima. Pengajuan Anda kembali diperiksa tim Egafood.'),
          ], center: true),
          const SizedBox(height: EgSpace.s6),
          EgSteps([
            _received(link),
            const StepItem(EgStepState.done, 'i-check', 'Dokumen tambahan dikirim', 'Baru saja'),
            const StepItem(EgStepState.now, 'i-hourglass', 'Verifikasi tim Egafood', 'Sedang berjalan'),
            _linkedNext,
          ]),
        ],
        footer: [EgButton('Kembali ke Beranda', onPressed: () => context.go('/beranda'))],
      );
}
