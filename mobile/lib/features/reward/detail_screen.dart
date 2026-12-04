// M-16 Detail reward, M-17 Konfirmasi penukaran (bottom sheet), dan M-18 Penukaran diajukan
// (hi-fi design/hifi-reward.html dan hifi-cokelat.html, rencana dokumen 37 §4, I5-7, I5-8).
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/format.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import '../auth/register_screens.dart' show memberCategoryLabel;
import 'reward_common.dart';

final rewardDetailProvider = FutureProvider.autoDispose.family<GetRewardResponseData, String>((ref, id) async {
  return (await ref.watch(memberApiProvider).getReward(id)).data;
});

typedef _St = GetRewardResponseDataAvailabilityState;

class RewardDetailScreen extends ConsumerWidget {
  const RewardDetailScreen({super.key, required this.id});
  final String id;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final a = ref.watch(rewardDetailProvider(id));
    final points = ref.watch(pointsProvider).value;
    return a.when(
      skipLoadingOnRefresh: true,
      loading: () => const EgPage(top: EgTopBar(), children: [LoadingBody()]),
      error: (e, _) {
        final x = ApiException.from(e);
        if (x.code == ErrorCode.notFound) {
          return EgPage(top: const EgTopBar(), children: [
            const StatusArt(icon: 'i-gift', tone: ArtTone.neu),
            const SizedBox(height: EgSpace.s6),
            Text('Reward tidak tersedia', textAlign: TextAlign.center, style: EgText.head20),
            Lede.text('Reward ini sudah tidak ada di katalog.', center: true),
            const SizedBox(height: EgSpace.s5),
            Center(child: EgButton('Lihat reward lain', medium: true, onPressed: () => context.pop())),
          ]);
        }
        return EgPage(
            top: const EgTopBar(),
            children: [ErrorBody(message: x.userMessage, onRetry: () => ref.invalidate(rewardDetailProvider(id)))]);
      },
      data: (r) => _Detail(r: r, points: points),
    );
  }
}

class _Detail extends ConsumerWidget {
  const _Detail({required this.r, required this.points});
  final GetRewardResponseData r;
  final PointSummary? points;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final st = r.availability.state;
    final out = st == _St.outOfStock || r.stockStatus == GetRewardResponseDataStockStatus.outOfStock;
    final short = st == _St.insufficientPoints ? (r.availability.shortfallPoints ?? 0) : null;
    final avail = points?.available;
    final member = ref.watch(sessionProvider).member;
    final targets = (r.availability.targetCategories ?? const <MembershipCategory>[]).map(memberCategoryLabel).join(', ');

    final stock = switch (r.stockStatus) {
      GetRewardResponseDataStockStatus.outOfStock => 'Stok habis',
      GetRewardResponseDataStockStatus.low => 'Stok terbatas',
      _ => 'Stok tersedia',
    };

    final footer = <Widget>[];
    if (out) {
      footer.addAll([
        Text('Stok reward ini sedang kosong.', textAlign: TextAlign.center, style: inter(500, 13, 18, color: EgColors.text2)),
        const EgButton('Stok habis', onPressed: null),
        EgButton.text('Lihat reward lain', onPressed: () => context.pop()),
      ]);
    } else if (st == _St.available) {
      footer.addAll([
        if (avail != null) _Sum('Poin Anda', avail, 'Sisa setelah tukar', avail - r.requiredPoints),
        EgButton('Tukar ${fmtPts(r.requiredPoints)} poin', onPressed: () => showRedeemSheet(context, r)),
      ]);
    } else if (short != null) {
      footer.addAll([
        if (avail != null) _Sum('Poin Anda', avail, 'Dibutuhkan', r.requiredPoints),
        EgButton('Kurang ${fmtPts(short)}', onPressed: null),
      ]);
    } else if (st == _St.notForCategory) {
      footer.addAll([
        EgButton(targets.isEmpty ? 'Tidak untuk kategori Anda' : 'Khusus member $targets', onPressed: null),
        EgButton.text('Lihat reward lain', onPressed: () => context.pop()),
      ]);
    } else {
      footer.add(const EgButton('Penukaran belum bisa dilakukan', onPressed: null));
    }

    return EgPage(
      footerStyle: FooterStyle.bar,
      footer: footer,
      children: [
        _Hero(r: r, out: out, targets: st == _St.notForCategory && targets.isNotEmpty ? targets : null),
        const SizedBox(height: EgSpace.s4),
        if (r.category?.name != null) Text(r.category!.name!, style: EgText.over),
        Padding(
          padding: const EdgeInsets.only(top: 2),
          child: Semantics(header: true, child: Text(r.name, style: EgText.head)),
        ),
        const SizedBox(height: EgSpace.s2),
        Row(children: [
          Opacity(opacity: out ? .5 : 1, child: PointsText(r.requiredPoints, size: 18, suffix: ' poin', small: false)),
          const Spacer(),
          Text(stock, style: inter(500, 12, 16, color: out ? EgColors.err : EgColors.text2)),
        ]),
        if (short != null) ...[
          const SizedBox(height: EgSpace.s3),
          Row(children: [
            const EgIcon('i-lock', size: 16, color: EgColors.wait),
            const SizedBox(width: 6),
            Expanded(
              child: Text.rich(TextSpan(style: inter(500, 13, 18, color: EgColors.text), children: [
                const TextSpan(text: 'Kurang '),
                TextSpan(text: fmtPts(short), style: inter(600, 13, 18, color: EgColors.text).copyWith(fontFeatures: tabular)),
                const TextSpan(text: ' poin lagi'),
              ])),
            ),
          ]),
          const SizedBox(height: EgSpace.s2),
          NeedBar(have: r.requiredPoints - short, need: r.requiredPoints, height: 6),
        ],
        if (st == _St.notForCategory) ...[
          const SizedBox(height: EgSpace.s3),
          AlertBox(
            member == null ? 'Reward ini untuk kategori member lain.' : 'Kategori member Anda saat ini: ${memberCategoryLabel(member.category)}.',
            title: targets.isEmpty ? null : 'Khusus member $targets',
          ),
        ],
        if (st == _St.pendingCorrection) ...[
          const SizedBox(height: EgSpace.s3),
          AlertBox('Akan dipotong otomatis dari poin berikutnya yang siap ditukar.',
              tone: Tone.warn, title: 'Ada koreksi tertunda ${fmtPts(points?.pointDebt ?? 0)} poin'),
        ],
        if (st == _St.accountNotVerified) ...[
          const SizedBox(height: EgSpace.s3),
          const AlertBox('Penukaran reward bisa dilakukan setelah akun Anda diverifikasi tim Egafood.',
              tone: Tone.warn, title: 'Akun belum terverifikasi', icon: 'i-hourglass'),
        ],
        if ((r.description ?? '').isNotEmpty) ...[
          const SizedBox(height: EgSpace.s4),
          Text(r.description!, style: inter(400, 14, 20, color: EgColors.text)),
        ],
        if ((r.terms ?? '').isNotEmpty) ...[
          const SizedBox(height: EgSpace.s4),
          Surface(
            padding: const EdgeInsets.all(EgSpace.s4),
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Semantics(header: true, child: Text('Syarat penukaran', style: EgText.title)),
              const SizedBox(height: EgSpace.s2),
              Text(r.terms!, style: inter(400, 13, 18, color: EgColors.text2)),
            ]),
          ),
        ],
      ],
    );
  }
}

/// .hero — foto reward 276 dp di atas latar krem, tombol kembali mengambang.
class _Hero extends StatelessWidget {
  const _Hero({required this.r, required this.out, this.targets});
  final GetRewardResponseData r;
  final bool out;
  final String? targets;
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(top: EgSpace.s2),
        child: Container(
          height: 276,
          decoration: BoxDecoration(
            gradient: const RadialGradient(center: Alignment(-.4, -.6), radius: 1.2, colors: [Color(0xFFFFF9F1), Color(0xFFF3DFC4)]),
            borderRadius: BorderRadius.circular(EgRadius.lg),
            border: Border.all(color: EgDepth.ring),
            boxShadow: EgShadow.e1,
          ),
          clipBehavior: Clip.antiAlias,
          child: Stack(fit: StackFit.expand, children: [
            Padding(
              padding: const EdgeInsets.all(EgSpace.s4),
              child: RewardImage(r.imageUrl, iconSize: 72, dim: out, fit: BoxFit.contain),
            ),
            Positioned(
              left: EgSpace.s2,
              top: EgSpace.s2,
              child: EgIconButton('i-arrow-l', label: 'Kembali', tonal: true, onPressed: () => context.pop()),
            ),
            if (out || targets != null)
              Positioned(
                left: EgSpace.s4,
                bottom: EgSpace.s3,
                child: Container(
                  height: 24,
                  padding: const EdgeInsets.fromLTRB(6, 0, 8, 0),
                  decoration: BoxDecoration(
                      color: out ? EgColors.ink : EgColors.surface, borderRadius: BorderRadius.circular(EgRadius.sm), boxShadow: EgShadow.e1),
                  child: Row(mainAxisSize: MainAxisSize.min, children: [
                    EgIcon(out ? 'i-x' : 'i-user', size: 13, stroke: 2.4, color: out ? Colors.white : EgColors.link),
                    const SizedBox(width: 4),
                    Text(out ? 'Habis' : 'Khusus $targets', style: inter(600, 12, 16, color: out ? Colors.white : EgColors.primaryInk)),
                  ]),
                ),
              ),
          ]),
        ),
      );
}

/// .bsum — dua angka ringkas di atas tombol.
class _Sum extends StatelessWidget {
  const _Sum(this.l1, this.v1, this.l2, this.v2);
  final String l1;
  final int v1;
  final String l2;
  final int v2;
  @override
  Widget build(BuildContext context) {
    Widget part(String l, int v, TextAlign a) => Text.rich(
          TextSpan(style: inter(400, 13, 18, color: EgColors.text2), children: [
            TextSpan(text: '$l '),
            TextSpan(text: fmtPts(v), style: inter(600, 13, 18, color: EgColors.text).copyWith(fontFeatures: tabular)),
          ]),
          textAlign: a,
        );
    return Padding(
      padding: const EdgeInsets.only(bottom: EgSpace.s1),
      child: Row(children: [
        Expanded(child: part(l1, v1, TextAlign.start)),
        Expanded(child: part(l2, v2, TextAlign.end)),
      ]),
    );
  }
}

// ---------------------------------------------------------------- M-17

Future<void> showRedeemSheet(BuildContext context, GetRewardResponseData r) async {
  final done = await showModalBottomSheet<MemberRedemption>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    backgroundColor: EgColors.surface,
    barrierColor: EgColors.scrim,
    elevation: 12,
    showDragHandle: false,
    shape: const RoundedRectangleBorder(borderRadius: BorderRadius.vertical(top: Radius.circular(EgRadius.sheet))),
    builder: (_) => _RedeemSheet(r: r),
  );
  if (done != null && context.mounted) {
    context.pushReplacement('/penukaran/${done.id}/berhasil', extra: done);
  }
}

class _RedeemSheet extends ConsumerStatefulWidget {
  const _RedeemSheet({required this.r});
  final GetRewardResponseData r;
  @override
  ConsumerState<_RedeemSheet> createState() => _RedeemSheetState();
}

enum _SheetIssue { none, priceChanged, insufficient }

class _RedeemSheetState extends ConsumerState<_RedeemSheet> {
  // Satu kunci per konfirmasi; dipakai ulang saat mencoba lagi agar tekan dua kali tetap satu penukaran (EC-P10).
  String _key = newIdempotencyKey();
  late int _price = widget.r.requiredPoints;
  int? _oldPrice;
  ShippingAddress? _addr;
  bool _busy = false;
  _SheetIssue _issue = _SheetIssue.none;
  int? _nowAvail;
  int? _shortfall;
  bool _needAddress = false;

  Future<void> _submit() async {
    final member = ref.read(sessionProvider).member;
    if (_addr == null && (member?.address ?? '').trim().isEmpty) {
      // Alamat diisi dulu, lalu member meninjau sheet dan menekan tombol lagi (tidak langsung dikirim).
      setState(() => _needAddress = true);
      await _editAddress();
      return;
    }
    setState(() => _busy = true);
    try {
      final res = await ref.read(memberApiProvider).redeem(
            RedeemRequest(rewardId: widget.r.id, expectedPoints: _price, shippingAddress: _addr),
            idempotencyKey: _key,
          );
      ref.invalidate(pointsProvider);
      ref.invalidate(ongoingRedemptionsProvider);
      ref.invalidate(rewardDetailProvider(widget.r.id));
      if (mounted) Navigator.of(context).pop(res.data);
    } catch (e) {
      final x = ApiException.from(e);
      if (!mounted) return;
      setState(() => _busy = false);
      await _onError(x);
    }
  }

  Future<void> _onError(ApiException x) async {
    int? val(String k) => (x.details[k] as num?)?.toInt();
    switch (x.code) {
      case ErrorCode.priceChanged:
        final cur = val('current_points');
        if (cur == null) break;
        setState(() {
          _oldPrice ??= _price;
          _price = cur;
          _issue = _SheetIssue.priceChanged;
          _key = newIdempotencyKey(); // isi permintaan berubah: kunci baru.
        });
        ref.invalidate(rewardDetailProvider(widget.r.id));
        return;
      case ErrorCode.pointsInsufficient:
        ref.invalidate(pointsProvider);
        ref.invalidate(rewardDetailProvider(widget.r.id));
        setState(() {
          _issue = _SheetIssue.insufficient;
          _nowAvail = val('available_points');
          _shortfall = val('shortfall_points');
        });
        return;
      case ErrorCode.outOfStock:
        ref.invalidate(rewardDetailProvider(widget.r.id));
        final nav = Navigator.of(context);
        final router = GoRouter.of(context);
        nav.pop();
        final go = await showEgDialog<bool>(
          nav.context,
          icon: 'i-box',
          center: true,
          title: 'Stok reward habis',
          body: 'Maaf, stok ${widget.r.name} baru saja habis. Poin Anda tidak dipotong.',
          actions: const [('Tutup', false), ('Lihat reward lain', true)],
        );
        if (go == true) router.pop();
        return;
      case ErrorCode.validationFailed:
        if (x.field('shipping_address') != null) {
          setState(() => _needAddress = true);
          await _editAddress();
          return;
        }
      case ErrorCode.pendingCorrection:
      case ErrorCode.accountNotVerified:
      case ErrorCode.notForCategory:
      case ErrorCode.rewardNotAvailable:
        ref.invalidate(rewardDetailProvider(widget.r.id));
        ref.invalidate(pointsProvider);
        Navigator.of(context).pop();
        return;
      default:
        break;
    }
    if (!mounted) return;
    final msg = x.isNetwork
        ? 'Tidak ada koneksi internet. Tekan tombol lagi untuk mencoba; poin tidak akan terpotong dua kali.'
        : x.code == ErrorCode.settingRequired
            ? 'Penukaran sedang tidak bisa diproses. Coba lagi nanti atau hubungi tim Egafood.'
            : x.userMessage;
    showEgSnack(context, msg, error: true, icon: x.isNetwork ? 'i-wifi-off' : 'i-alert');
  }

  Future<void> _editAddress() async {
    final member = ref.read(sessionProvider).member;
    final a = await Navigator.of(context).push<ShippingAddress>(MaterialPageRoute(
      fullscreenDialog: true,
      builder: (_) => AddressForm(initial: _addr, name: member?.name, address: member?.address),
    ));
    if (a != null && mounted) {
      setState(() {
        _addr = a;
        _needAddress = false;
        _key = newIdempotencyKey(); // alamat berubah: isi permintaan berubah.
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final r = widget.r;
    final avail = ref.watch(pointsProvider).value?.available;
    final member = ref.watch(sessionProvider).member;
    final insufficient = _issue == _SheetIssue.insufficient;
    final a = _nowAvail ?? avail;

    Widget mathRow(String l, String v, {bool sum = false, bool bad = false}) => Padding(
          padding: EdgeInsets.only(top: sum ? EgSpace.s2 : 0, bottom: sum ? 0 : EgSpace.s2),
          child: Row(children: [
            Expanded(child: Text(l, style: sum ? inter(600, 14, 20, color: EgColors.text) : inter(400, 14, 20, color: EgColors.text2))),
            Text(v,
                style: (sum ? inter(600, 17, 24, color: bad ? EgColors.err : EgColors.primaryInk) : inter(600, 14, 20, color: EgColors.text))
                    .copyWith(fontFeatures: tabular)),
          ]),
        );

    return PopScope(
      canPop: !_busy,
      child: Padding(
        padding: EdgeInsets.only(bottom: MediaQuery.viewInsetsOf(context).bottom),
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s2, EgSpace.s4, EgSpace.s4),
          child: SafeArea(
            top: false,
            child: Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: [
              Center(
                child: Container(
                    width: 32, height: 4, decoration: BoxDecoration(color: EgColors.lineStrong, borderRadius: BorderRadius.circular(2))),
              ),
              const SizedBox(height: EgSpace.s2),
              Row(children: [
                Expanded(child: Semantics(header: true, child: Text('Konfirmasi penukaran', style: EgText.head20))),
                EgIconButton('i-x', label: 'Tutup', onPressed: _busy ? null : () => Navigator.of(context).pop()),
              ]),
              if (_issue == _SheetIssue.priceChanged) ...[
                const SizedBox(height: EgSpace.s2),
                Semantics(
                  liveRegion: true,
                  child: AlertBox('Jumlah poin untuk reward ini berubah menjadi ${fmtPts(_price)}. Lanjutkan?',
                      tone: Tone.warn, title: 'Jumlah poin berubah'),
                ),
              ],
              if (insufficient) ...[
                const SizedBox(height: EgSpace.s2),
                Semantics(
                  liveRegion: true,
                  child: AlertBox(
                      'Poin siap ditukar Anda belum cukup.${_shortfall == null ? '' : ' Kurang ${fmtPts(_shortfall!)} poin.'}',
                      tone: Tone.err,
                      title: 'Poin belum cukup'),
                ),
              ],
              const SizedBox(height: EgSpace.s3),
              Row(children: [
                ClipRRect(
                  borderRadius: BorderRadius.circular(EgRadius.md),
                  child: SizedBox.square(dimension: 64, child: RewardImage(r.imageUrl, iconSize: 28)),
                ),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text(r.name, maxLines: 2, overflow: TextOverflow.ellipsis, style: inter(600, 14, 20, color: EgColors.text)),
                    Text(['1 unit', if (r.category?.name != null) r.category!.name!].join(' · '), style: EgText.cap),
                  ]),
                ),
                const SizedBox(width: EgSpace.s2),
                Column(crossAxisAlignment: CrossAxisAlignment.end, children: [
                  PointsText(_price),
                  if (_oldPrice != null && _oldPrice != _price)
                    Semantics(
                      label: 'Sebelumnya ${fmtPts(_oldPrice!)}',
                      excludeSemantics: true,
                      child: Text(fmtPts(_oldPrice!),
                          style: inter(500, 12, 16, color: EgColors.text2)
                              .copyWith(decoration: TextDecoration.lineThrough, fontFeatures: tabular)),
                    ),
                ]),
              ]),
              const SizedBox(height: EgSpace.s3),
              EgWell(
                soft: true,
                padding: const EdgeInsets.all(EgSpace.s4),
                child: Column(children: [
                  if (insufficient) ...[
                    mathRow('Poin siap ditukar saat ini', a == null ? '–' : fmtPts(a)),
                    mathRow('Dibutuhkan', fmtPts(_price)),
                    const Divider(height: 1, color: EgColors.line),
                    mathRow('Kurang', fmtPts(_shortfall ?? (a == null ? 0 : _price - a)), sum: true, bad: true),
                  ] else ...[
                    mathRow('Poin siap ditukar', a == null ? '–' : fmtPts(a)),
                    mathRow('Ditukar', '−${fmtPts(_price)}'),
                    const Divider(height: 1, color: EgColors.line),
                    mathRow('Sisa poin', a == null ? '–' : fmtPts(a - _price), sum: true),
                  ],
                ]),
              ),
              if (!insufficient) ...[
                const SizedBox(height: EgSpace.s3),
                _AddressBox(addr: _addr, member: member, missing: _needAddress, onEdit: _busy ? null : _editAddress),
                const InfoNote(
                    'Poin langsung dipotong. Jika penukaran ditolak atau Anda batalkan sebelum diproses, poin dikembalikan penuh.',
                    icon: 'i-info'),
                const SizedBox(height: EgSpace.s4),
                Semantics(
                  label: _busy ? 'Memproses penukaran' : null,
                  child: EgButton('Tukar ${fmtPts(_price)} poin', busy: _busy, onPressed: _busy ? null : _submit),
                ),
                if (_issue == _SheetIssue.priceChanged)
                  EgButton.text('Batal', onPressed: _busy ? null : () => Navigator.of(context).pop()),
              ] else ...[
                const SizedBox(height: EgSpace.s4),
                EgButton('Lihat reward lain', onPressed: () {
                  final router = GoRouter.of(context);
                  Navigator.of(context).pop();
                  router.pop();
                }),
              ],
            ]),
          ),
        ),
      ),
    );
  }
}

/// .addr — alamat pengiriman: alamat profil (default, I5-7) atau alamat khusus penukaran ini.
class _AddressBox extends StatelessWidget {
  const _AddressBox({required this.addr, required this.member, required this.missing, required this.onEdit});
  final ShippingAddress? addr;
  final MemberProfile? member;
  final bool missing;
  final VoidCallback? onEdit;
  @override
  Widget build(BuildContext context) {
    final name = addr?.recipientName ?? member?.name ?? '';
    final phone = addr == null ? (member?.phoneMasked ?? '') : fmtPhone(addr!.phoneE164);
    final line = addr?.addressLine ?? member?.address;
    final empty = (line ?? '').trim().isEmpty;
    return Container(
      padding: const EdgeInsets.fromLTRB(EgSpace.s3, EgSpace.s3, EgSpace.s1, EgSpace.s3),
      decoration: BoxDecoration(
        color: EgColors.surface,
        borderRadius: BorderRadius.circular(EgRadius.md),
        border: Border.all(color: missing && empty ? EgColors.err : EgColors.line, width: missing && empty ? 1.5 : 1),
      ),
      child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const LeadIcon('i-pin'),
        const SizedBox(width: EgSpace.s3),
        Expanded(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('Dikirim ke', style: EgText.over),
            if (empty)
              Padding(
                padding: const EdgeInsets.only(top: 2),
                child: Text('Alamat pengiriman belum diisi', style: inter(600, 14, 20, color: missing ? EgColors.err : EgColors.text)),
              )
            else ...[
              Text(name, style: inter(600, 14, 20, color: EgColors.text)),
              if (phone.isNotEmpty) Text(phone, style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
              Text(line!, style: inter(400, 13, 18, color: EgColors.text2)),
              if ((addr?.notes ?? '').isNotEmpty) Text('Catatan: ${addr!.notes}', style: inter(400, 13, 18, color: EgColors.text2)),
            ],
          ]),
        ),
        EgButton.text(empty ? 'Isi' : 'Ubah', medium: true, onPressed: onEdit),
      ]),
    );
  }
}

/// Form alamat untuk satu penukaran ini (I5-7); alamat di profil tidak berubah.
class AddressForm extends StatefulWidget {
  const AddressForm({super.key, this.initial, this.name, this.address});
  final ShippingAddress? initial;
  final String? name;
  final String? address;
  @override
  State<AddressForm> createState() => _AddressFormState();
}

class _AddressFormState extends State<AddressForm> {
  late final _name = TextEditingController(text: widget.initial?.recipientName ?? widget.name ?? '');
  late final _phone = TextEditingController(text: widget.initial == null ? '' : nationalDigits(widget.initial!.phoneE164));
  late final _addr = TextEditingController(text: widget.initial?.addressLine ?? widget.address ?? '');
  late final _notes = TextEditingController(text: widget.initial?.notes ?? '');
  String? _eName, _ePhone, _eAddr;

  @override
  void dispose() {
    for (final c in [_name, _phone, _addr, _notes]) {
      c.dispose();
    }
    super.dispose();
  }

  void _save() {
    final n = _name.text.trim(), a = _addr.text.trim(), d = nationalDigits(_phone.text);
    setState(() {
      _eName = n.length < 2 ? 'Masukkan nama penerima' : null;
      _ePhone = d.isEmpty
          ? 'Masukkan nomor HP penerima'
          : !d.startsWith('8')
              ? 'Nomor HP diawali 8, contoh 812 3456 7890'
              : d.length < 9
                  ? 'Nomor HP belum lengkap'
                  : d.length > 12
                      ? 'Nomor HP terlalu panjang'
                      : null;
      _eAddr = a.length < 5 ? 'Tulis alamat lengkap: jalan, nomor, kota' : null;
    });
    if (_eName != null || _ePhone != null || _eAddr != null) return;
    final notes = _notes.text.trim();
    Navigator.of(context).pop(ShippingAddress(recipientName: n, phoneE164: '+62$d', addressLine: a, notes: notes.isEmpty ? null : notes));
  }

  @override
  Widget build(BuildContext context) => EgPage(
        top: EgTopBar(title: 'Alamat pengiriman', close: true, onBack: () => Navigator.of(context).pop()),
        footer: [EgButton('Pakai alamat ini', onPressed: _save)],
        children: [
          Lede.text('Alamat ini hanya untuk penukaran ini. Alamat di profil Anda tidak berubah.', top: 0),
          const SizedBox(height: EgSpace.s5),
          EgField(
            label: 'Nama penerima',
            error: _eName,
            child: EgInput(controller: _name, error: _eName != null, maxLength: 120, textCapitalization: TextCapitalization.words),
          ),
          const SizedBox(height: EgSpace.s4),
          EgField(
            label: 'Nomor HP penerima',
            error: _ePhone,
            child: EgInput(
              controller: _phone,
              error: _ePhone != null,
              prefixText: '+62',
              number: true,
              keyboardType: TextInputType.phone,
              inputFormatters: [FilteringTextInputFormatter.digitsOnly],
              maxLength: 13,
              hint: '812 3456 7890',
            ),
          ),
          const SizedBox(height: EgSpace.s4),
          EgField(
            label: 'Alamat lengkap',
            error: _eAddr,
            counter: '${_addr.text.length}/500',
            child: EgInput(controller: _addr, error: _eAddr != null, maxLines: 4, maxLength: 500, onChanged: (_) => setState(() {})),
          ),
          const SizedBox(height: EgSpace.s4),
          EgField(
            label: 'Catatan untuk kurir',
            optional: true,
            child: EgInput(controller: _notes, maxLength: 200, hint: 'Contoh: rumah pagar hijau'),
          ),
        ],
      );
}

// ---------------------------------------------------------------- M-18

class RedeemSuccessScreen extends ConsumerWidget {
  const RedeemSuccessScreen({super.key, required this.redemption});
  final MemberRedemption redemption;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final r = redemption;
    final left = ref.watch(pointsProvider).value?.available;
    Widget kv(String k, Widget v, {bool line = true}) => Container(
          constraints: const BoxConstraints(minHeight: 52),
          decoration: BoxDecoration(border: line ? const Border(top: BorderSide(color: EgColors.line)) : null),
          child: Row(children: [
            Expanded(child: Text(k, style: inter(400, 14, 20, color: EgColors.text2))),
            v,
          ]),
        );
    TextStyle numStyle() => inter(600, 14, 20, color: EgColors.text).copyWith(fontFeatures: tabular);
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (did, _) {
        if (!did) context.go('/reward');
      },
      child: EgPage(
        footer: [
          EgButton('Lihat status penukaran', onPressed: () => context.pushReplacement('/penukaran/${r.id}')),
          EgButton.text('Kembali ke katalog', onPressed: () => context.go('/reward')),
        ],
        children: [
          const SizedBox(height: 32),
          const EgPopIn(haptic: true, child: StatusArt(icon: 'i-check-circle', tone: ArtTone.ok)),
          const SizedBox(height: EgSpace.s8),
          Semantics(header: true, child: Text('Penukaran diajukan', textAlign: TextAlign.center, style: EgText.head)),
          Lede.text('${r.rewardName} sedang diproses tim Egafood. Kami kabari setiap ada perkembangan.', center: true),
          const SizedBox(height: EgSpace.s6),
          Surface(
            padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
            child: Column(children: [
              kv(
                'No. penukaran',
                Row(mainAxisSize: MainAxisSize.min, children: [
                  Text(r.redemptionNumber, style: numStyle()),
                  EgIconButton('i-copy', label: 'Salin nomor penukaran', onPressed: () {
                    Clipboard.setData(ClipboardData(text: r.redemptionNumber));
                    showEgSnack(context, 'Nomor penukaran disalin', icon: 'i-check');
                  }),
                ]),
                line: false,
              ),
              kv('Poin ditukar', Text(fmtPts(r.pointsUsed), style: numStyle())),
              kv('Sisa poin siap ditukar', Text(left == null ? '–' : fmtPts(left), style: numStyle())),
            ]),
          ),
        ],
      ),
    );
  }
}
