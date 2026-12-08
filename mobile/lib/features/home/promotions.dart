// V4-6 Info & Promosi (dokumen 48 §10; banner diperbarui dokumen 49 P-3): karusel banner dengan titik halaman dan deretan kartu info di Beranda,
// daftar /info, dan detail /info/:id. Isi dari GET /membership/promotions (hanya item aktif dalam periode tayang);
// bagian ini disembunyikan bila kosong atau gagal dimuat agar Beranda tetap bersih. Kontak layanan member
// (support.cs_phone / support.cs_hours) dibaca dari GET /membership/support.
import 'dart:async';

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

final promotionsProvider = FutureProvider.autoDispose<List<MemberPromotion>>(
    (ref) async => (await ref.watch(memberApiProvider).listPromotions()).data);

final supportProvider = FutureProvider.autoDispose<MemberSupport>((ref) async => (await ref.watch(memberApiProvider).getSupport()).data);

const _bannerRatio = 16 / 7;
const _autoplay = Duration(seconds: 5);

String? _period(MemberPromotion p) {
  final e = p.endAt;
  if (e == null) return null;
  return 'Berlaku sampai ${fmtDate(e.toLocal())}';
}

/// Gambar promosi; tanpa gambar atau gagal dimuat: latar krem dengan ikon.
class _PromoImage extends StatelessWidget {
  const _PromoImage(this.url, {this.iconSize = 32});
  final String? url;
  final double iconSize;
  @override
  Widget build(BuildContext context) {
    final fallback =
        Center(child: EgIcon('i-megaphone', size: iconSize, stroke: 1.5, color: EgColors.cr400, tint: EgColors.surfaceTint));
    return DecoratedBox(
      decoration: const BoxDecoration(
        gradient: RadialGradient(center: Alignment(-.4, -.6), radius: 1.2, colors: [Color(0xFFFFF9F1), Color(0xFFF3DFC4)]),
      ),
      child: url == null
          ? fallback
          : Image.network(AppConfig.mediaUrl(url!), fit: BoxFit.cover, width: double.infinity, height: double.infinity,
              errorBuilder: (_, _, _) => fallback, loadingBuilder: (_, child, p) => p == null ? child : fallback),
    );
  }
}

/// Bagian Beranda: judul "Info & Promosi", karusel banner, lalu kartu info yang bisa digeser.
class HomePromotions extends ConsumerWidget {
  const HomePromotions({super.key});
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final list = ref.watch(promotionsProvider).value ?? const [];
    if (list.isEmpty) return const SizedBox.shrink();
    final banners = [for (final p in list) if (p.kind == MemberPromotionKind.banner) p];
    final infos = [for (final p in list) if (p.kind == MemberPromotionKind.info) p];
    return Padding(
      padding: const EdgeInsets.only(top: EgSpace.s4),
      child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
        SizedBox(
          height: 48,
          child: Row(children: [
            Expanded(child: Semantics(header: true, child: Text('Info & Promosi', style: EgText.title))),
            EgButton.text('Lihat semua', onPressed: () => context.push('/info')),
          ]),
        ),
        if (banners.isNotEmpty) _BannerCarousel(banners),
        if (infos.isNotEmpty) ...[
          if (banners.isNotEmpty) const SizedBox(height: EgSpace.s4),
          SizedBox(
            height: 196,
            child: ListView.separated(
              scrollDirection: Axis.horizontal,
              clipBehavior: Clip.none,
              itemCount: infos.length,
              separatorBuilder: (_, _) => const SizedBox(width: EgSpace.s3),
              itemBuilder: (_, i) => SizedBox(width: 208, child: _InfoCard(infos[i])),
            ),
          ),
        ],
      ]),
    );
  }
}

class _BannerCarousel extends StatefulWidget {
  const _BannerCarousel(this.items);
  final List<MemberPromotion> items;
  @override
  State<_BannerCarousel> createState() => _BannerCarouselState();
}

/// Dokumen 49 P-3: banner sedikit lebih sempit dari layar sehingga banner berikutnya mengintip, judul dan periode
/// tampil di atas gambar dengan tombol "Lihat", dan banner yang tidak aktif sedikit mengecil saat digeser.
/// "Kurangi gerakan" mematikan geser otomatis dan efek skala.
class _BannerCarouselState extends State<_BannerCarousel> {
  static const _peek = .88;
  static const _gap = EgSpace.s3;
  late PageController _page = _controller();
  Timer? _timer;
  int _i = 0;
  bool _held = false;

  PageController _controller() => PageController(viewportFraction: widget.items.length > 1 ? _peek : 1);

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _restart();
  }

  @override
  void didUpdateWidget(_BannerCarousel old) {
    super.didUpdateWidget(old);
    if ((old.items.length > 1) != (widget.items.length > 1)) {
      _page.dispose();
      _page = _controller();
    }
    if (_i >= widget.items.length) _i = 0;
    _restart();
  }

  /// Geser otomatis tiap 5 detik; berhenti saat "kurangi gerakan" aktif, saat disentuh, atau bila hanya satu banner.
  void _restart() {
    _timer?.cancel();
    if (widget.items.length < 2 || egReduceMotion(context)) return;
    _timer = Timer.periodic(_autoplay, (_) {
      if (_held || !_page.hasClients || !mounted) return;
      final next = (_i + 1) % widget.items.length;
      _page.animateToPage(next, duration: Duration(milliseconds: next == 0 ? 650 : 500), curve: EgDepth.curve);
    });
  }

  @override
  void dispose() {
    _timer?.cancel();
    _page.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final n = widget.items.length;
    final still = egReduceMotion(context);
    return LayoutBuilder(builder: (context, c) {
      final pageW = c.maxWidth * (n > 1 ? _peek : 1);
      final h = (n > 1 ? pageW - _gap : pageW) / _bannerRatio;
      return Column(children: [
        SizedBox(
          height: h + 12, // ruang bayangan di bawah kartu
          child: Listener(
            onPointerDown: (_) => _held = true,
            onPointerUp: (_) => _held = false,
            onPointerCancel: (_) => _held = false,
            child: PageView.builder(
              controller: _page,
              padEnds: false,
              clipBehavior: Clip.none,
              itemCount: n,
              onPageChanged: (i) => setState(() => _i = i),
              itemBuilder: (context, i) {
                final card = Padding(
                  padding: EdgeInsets.only(right: n > 1 ? _gap : 0, bottom: 12),
                  child: _BannerCard(widget.items[i], index: i, count: n),
                );
                if (still || n < 2) return card;
                // Banner yang menjauh dari posisi aktif mengecil sampai 94% (mengikuti posisi geser, bukan waktu).
                return AnimatedBuilder(
                  animation: _page,
                  builder: (context, child) {
                    var pos = _i.toDouble();
                    if (_page.hasClients && _page.position.haveDimensions) {
                      final p = _page.position;
                      // Tanpa padEnds, banner terakhir rata kanan sebelum mencapai halaman n-1 penuh.
                      pos = p.pixels >= p.maxScrollExtent - .5 ? (n - 1).toDouble() : _page.page ?? pos;
                    }
                    final t = (1 - (pos - i).abs()).clamp(0.0, 1.0);
                    return Transform.scale(scale: .94 + .06 * t, alignment: Alignment.centerLeft, child: child);
                  },
                  child: card,
                );
              },
            ),
          ),
        ),
        if (n > 1)
          ExcludeSemantics(
            child: Row(mainAxisAlignment: MainAxisAlignment.center, children: [
              for (var i = 0; i < n; i++)
                AnimatedContainer(
                  duration: still ? Duration.zero : const Duration(milliseconds: 250),
                  margin: const EdgeInsets.symmetric(horizontal: 3),
                  width: i == _i ? 22 : 6,
                  height: 6,
                  decoration: BoxDecoration(
                    gradient: i == _i ? EgDepth.primary : null,
                    color: i == _i ? null : EgColors.cr300,
                    borderRadius: BorderRadius.circular(EgRadius.full),
                    boxShadow: i == _i ? EgShadow.pill3d : null,
                  ),
                ),
            ]),
          ),
      ]);
    });
  }
}

/// Satu banner: gambar penuh, gradasi gelap dari kiri, lalu judul, periode, dan tombol "Lihat".
/// Seluruh kartu satu target sentuh; pembaca layar membaca judul dan periode sekaligus.
class _BannerCard extends StatelessWidget {
  const _BannerCard(this.p, {required this.index, required this.count});
  final MemberPromotion p;
  final int index, count;
  @override
  Widget build(BuildContext context) {
    final per = _period(p);
    final sub = per ?? p.body; // tanpa periode: ringkasan isi
    final radius = BorderRadius.circular(EgRadius.lg);
    return Semantics(
      button: true,
      label: ['Banner ${index + 1} dari $count', p.title, ?per].join(', '),
      excludeSemantics: true,
      child: EgPressable(
        depth: 2,
        builder: (context, down) => DecoratedBox(
          decoration: BoxDecoration(
            borderRadius: radius,
            boxShadow: down
                ? EgShadow.keycapPressed
                : const [
                    BoxShadow(color: Color(0xFF1D0902), offset: Offset(0, 3), blurRadius: 0),
                    ...EgShadow.e3,
                  ],
          ),
          child: ClipRRect(
            borderRadius: radius,
            child: Material(
              color: EgColors.br800,
              child: InkWell(
                onTap: () => context.push('/info/${p.id}'),
                child: Stack(fit: StackFit.expand, children: [
                  _PromoImage(p.imageUrl, iconSize: 40),
                  const DecoratedBox(
                    decoration: BoxDecoration(
                      gradient: LinearGradient(
                        begin: Alignment.centerLeft,
                        end: Alignment.centerRight,
                        colors: [Color(0xEB2A0F05), Color(0x9E2A0F05), Color(0x002A0F05)],
                        stops: [0, .48, .82],
                      ),
                    ),
                  ),
                  // Teks dibatasi 1,3× agar tetap muat di tinggi banner; detail /info menampilkan teks penuh.
                  MediaQuery.withClampedTextScaling(
                    maxScaleFactor: 1.3,
                    child: Padding(
                      padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s3, EgSpace.s3),
                      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                        const Spacer(),
                        FractionallySizedBox(
                          widthFactor: .66,
                          alignment: Alignment.centerLeft,
                          child: Text(p.title, maxLines: 2, overflow: TextOverflow.ellipsis,
                              style: inter(700, 17, 22, color: EgColors.n0)),
                        ),
                        const SizedBox(height: 4),
                        Row(crossAxisAlignment: CrossAxisAlignment.center, children: [
                          Expanded(
                            child: sub == null
                                ? const SizedBox.shrink()
                                : Text(sub, maxLines: 1, overflow: TextOverflow.ellipsis,
                                    style: inter(500, 12, 16, color: const Color(0xD9FFFFFF))),
                          ),
                          const SizedBox(width: EgSpace.s2),
                          DecoratedBox(
                            decoration: BoxDecoration(
                              gradient: EgDepth.tile,
                              borderRadius: BorderRadius.circular(EgRadius.full),
                              border: Border.all(color: EgDepth.specularTop),
                              boxShadow: EgShadow.keycap,
                            ),
                            child: Padding(
                              padding: const EdgeInsets.fromLTRB(12, 6, 8, 6),
                              child: Row(mainAxisSize: MainAxisSize.min, children: [
                                Text('Lihat', style: inter(650, 13, 16, color: EgColors.primaryInk)),
                                const SizedBox(width: 2),
                                const EgIcon('i-chev-r', size: 16, color: EgColors.primaryInk),
                              ]),
                            ),
                          ),
                        ]),
                      ]),
                    ),
                  ),
                  IgnorePointer(
                    child: DecoratedBox(
                      decoration: BoxDecoration(
                        borderRadius: radius,
                        border: Border.all(color: const Color(0x47FFE2A8), width: 1.1),
                      ),
                    ),
                  ),
                ]),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _InfoCard extends StatelessWidget {
  const _InfoCard(this.p);
  final MemberPromotion p;
  @override
  Widget build(BuildContext context) {
    final per = _period(p);
    return Semantics(
      button: true,
      label: [p.title, ?per].join(', '),
      excludeSemantics: true,
      child: EgPressable(
        depth: 1.5,
        builder: (context, down) => Material(
          color: Colors.transparent,
          child: Ink(
            decoration: egCard(raised: !down),
            child: InkWell(
              borderRadius: BorderRadius.circular(EgRadius.lg),
              onTap: () => context.push('/info/${p.id}'),
              child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
                SizedBox(
                  height: 118,
                  child: Padding(
                    padding: const EdgeInsets.fromLTRB(8, 8, 8, 0),
                    child: Container(
                      decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(12),
                        boxShadow: EgShadow.pill3d,
                      ),
                      child: ClipRRect(borderRadius: BorderRadius.circular(12), child: _PromoImage(p.imageUrl)),
                    ),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(EgSpace.s3, EgSpace.s2, EgSpace.s3, EgSpace.s3),
                  child: Text(p.title, maxLines: 2, overflow: TextOverflow.ellipsis, style: inter(600, 14, 20, color: EgColors.text)),
                ),
              ]),
            ),
          ),
        ),
      ),
    );
  }
}

// ---------------- Daftar dan detail ----------------

class InfoListScreen extends ConsumerWidget {
  const InfoListScreen({super.key});
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final s = ref.watch(promotionsProvider);
    return EgPage(
      top: EgTopBar(title: 'Info & Promosi', onBack: () => context.canPop() ? context.pop() : context.go('/beranda')),
      onRefresh: () => ref.refresh(promotionsProvider.future).then((_) {}, onError: (_) {}),
      children: [
        const SizedBox(height: EgSpace.s2),
        ...s.when(
          skipLoadingOnRefresh: true,
          loading: () => const [RowSkeleton()],
          error: (e, _) => [ErrorBody(message: ApiException.from(e).userMessage, onRetry: () => ref.invalidate(promotionsProvider))],
          data: (list) => list.isEmpty
              ? [
                  const StatusArt(icon: 'i-megaphone', tone: ArtTone.neu),
                  const SizedBox(height: 28),
                  Text('Belum ada info atau promosi', textAlign: TextAlign.center, style: EgText.head20),
                  Lede.text('Info dan promosi terbaru akan tampil di sini.', center: true),
                ]
              : [
                  for (final p in list) ...[
                    _ListItem(p),
                    const SizedBox(height: EgSpace.s3),
                  ],
                ],
        ),
      ],
    );
  }
}

class _ListItem extends StatelessWidget {
  const _ListItem(this.p);
  final MemberPromotion p;
  @override
  Widget build(BuildContext context) {
    final banner = p.kind == MemberPromotionKind.banner;
    final per = _period(p);
    return Semantics(
      button: true,
      label: [p.title, ?per].join(', '),
      excludeSemantics: true,
      child: Material(
        color: Colors.transparent,
        child: Ink(
          decoration: egCard(),
          child: InkWell(
            borderRadius: BorderRadius.circular(EgRadius.lg),
            onTap: () => context.push('/info/${p.id}'),
            child: Padding(
              padding: const EdgeInsets.all(EgSpace.s3),
              child: Row(children: [
                ClipRRect(
                  borderRadius: BorderRadius.circular(10),
                  child: SizedBox(width: banner ? 112 : 72, height: banner ? 49 : 54, child: _PromoImage(p.imageUrl, iconSize: 22)),
                ),
                const SizedBox(width: EgSpace.s3),
                Expanded(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text(p.title, maxLines: 2, overflow: TextOverflow.ellipsis, style: inter(600, 14, 20, color: EgColors.text)),
                    if (per != null) Text(per, style: EgText.cap),
                  ]),
                ),
                const EgIcon('i-chev-r', size: 20, color: EgColors.iconMuted),
              ]),
            ),
          ),
        ),
      ),
    );
  }
}

class InfoDetailScreen extends ConsumerWidget {
  const InfoDetailScreen({super.key, required this.id});
  final String id;
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final s = ref.watch(promotionsProvider);
    void back() => context.canPop() ? context.pop() : context.go('/info');
    return s.when(
      skipLoadingOnRefresh: true,
      loading: () => EgPage(top: EgTopBar(title: 'Info & Promosi', onBack: back), children: const [RowSkeleton()]),
      error: (e, _) => EgPage(top: EgTopBar(title: 'Info & Promosi', onBack: back), children: [
        ErrorBody(message: ApiException.from(e).userMessage, onRetry: () => ref.invalidate(promotionsProvider)),
      ]),
      data: (list) {
        final p = list.where((x) => x.id == id).firstOrNull;
        if (p == null) {
          // Sudah berakhir atau dinonaktifkan admin sejak daftar dibuka.
          return EgPage(top: EgTopBar(title: 'Info & Promosi', onBack: back), children: [
            const StatusArt(icon: 'i-clock', tone: ArtTone.neu),
            const SizedBox(height: 28),
            Text('Info ini sudah tidak tersedia', textAlign: TextAlign.center, style: EgText.head20),
            Lede.text('Periode tayangnya mungkin sudah berakhir. Lihat info dan promosi lain yang masih berlaku.', center: true),
          ], footer: [
            EgButton('Lihat semua info', onPressed: () => context.go('/info')),
          ]);
        }
        final per = _period(p);
        return EgPage(top: EgTopBar(title: 'Info & Promosi', onBack: back), children: [
          const SizedBox(height: EgSpace.s2),
          if (p.imageUrl != null)
            Container(
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(EgRadius.lg),
                boxShadow: EgShadow.e3,
              ),
              child: AspectRatio(
                aspectRatio: p.kind == MemberPromotionKind.banner ? _bannerRatio : 4 / 3,
                child: ClipRRect(borderRadius: BorderRadius.circular(EgRadius.lg), child: _PromoImage(p.imageUrl, iconSize: 40)),
              ),
            ),
          const SizedBox(height: EgSpace.s4),
          Semantics(header: true, child: Text(p.title, style: EgText.head)),
          if (per != null) ...[
            const SizedBox(height: EgSpace.s1),
            Row(children: [
              const EgIcon('i-calendar', size: 16, color: EgColors.iconMuted),
              const SizedBox(width: 6),
              Text(per, style: EgText.cap),
            ]),
          ],
          if (p.body != null && p.body!.isNotEmpty) ...[
            const SizedBox(height: EgSpace.s4),
            SelectableText(p.body!, style: inter(400, 15, 24, color: EgColors.text)),
          ],
          const SizedBox(height: EgSpace.s6),
        ]);
      },
    );
  }
}

// ---------------- Kontak layanan member ----------------

/// Kartu kontak layanan member (Bantuan dan "Akun belum ditemukan"). Nomor dari Konfigurasi sistem
/// (support.cs_phone); bila belum diisi, memakai nilai build SUPPORT_CONTACT, lalu pesan "menyusul".
class SupportContactCard extends ConsumerWidget {
  const SupportContactCard({super.key});
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final s = ref.watch(supportProvider).value;
    final phone = s?.csPhone;
    final contact = phone != null ? fmtPhone(phone) : AppConfig.supportContact;
    final hours = s?.csHours ?? (phone == null ? AppConfig.supportHours : '');
    final copy = phone ?? contact;
    return Surface(
      padding: const EdgeInsets.all(EgSpace.s4),
      child: contact.isEmpty
          ? Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
              const LeadIcon('i-headset'),
              const SizedBox(width: EgSpace.s3),
              Expanded(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Text('Kontak layanan member menyusul', style: inter(600, 14, 20, color: EgColors.text)),
                  Text('Saluran dan jam layanan sedang ditetapkan. Sementara itu, lihat pertanyaan umum di Bantuan.',
                      style: inter(400, 13, 18, color: EgColors.text2)),
                ]),
              ),
            ])
          : Row(children: [
              const LeadIcon('i-headset'),
              const SizedBox(width: EgSpace.s3),
              Expanded(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Text('Layanan member', style: EgText.cap),
                  Text(contact, style: inter(600, 15, 22, color: EgColors.text).copyWith(fontFeatures: tabular)),
                  if (hours.isNotEmpty) Text(hours, style: inter(400, 13, 18, color: EgColors.text2)),
                ]),
              ),
              EgIconButton('i-copy', label: 'Salin nomor layanan member', onPressed: () {
                Clipboard.setData(ClipboardData(text: copy));
                showEgSnack(context, 'Nomor disalin', icon: 'i-check');
              }),
            ]),
    );
  }
}
