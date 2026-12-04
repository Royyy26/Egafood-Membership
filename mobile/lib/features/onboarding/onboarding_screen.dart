// M-02 Onboarding: 3 slide, bisa dilewati. Tanpa angka persentase (keputusan I4b-5): besaran poin dibaca dari
// konfigurasi program, dan aplikasi belum punya endpoint untuk itu (I-6). Nama perusahaan tidak ditampilkan.
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

class _Slide {
  const _Slide(this.title, this.lede, this.art);
  final String title;
  final String lede;
  final Widget art;
}

class OnboardingScreen extends ConsumerStatefulWidget {
  const OnboardingScreen({super.key});
  @override
  ConsumerState<OnboardingScreen> createState() => _OnboardingState();
}

class _OnboardingState extends ConsumerState<OnboardingScreen> {
  final _pc = PageController();
  int _i = 0;

  static const _slides = [
    _Slide('Belanja, kumpulkan poin',
        'Setiap faktur pembelian yang tercatat di Egafood otomatis menjadi poin.', _ArtDo()),
    _Slide('Poin tercatat transparan',
        'Nilai faktur Anda dikumpulkan seperti tabungan. Setiap kelipatan nilai yang ditentukan program menjadi 1 poin.',
        _ArtStatus()),
    _Slide('Tukar dengan reward', 'Pilih reward dari katalog di tab Reward, lalu tukar dengan poin yang siap ditukar.',
        _ArtReward()),
  ];

  Future<void> _done() async {
    await ref.read(sessionProvider.notifier).markOnboarded();
    if (mounted) context.go('/masuk');
  }

  @override
  Widget build(BuildContext context) {
    final last = _i == _slides.length - 1;
    return Scaffold(
      backgroundColor: EgColors.bg,
      body: SafeArea(
        child: Column(children: [
          SizedBox(
            height: 56,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s1, 0),
              child: Row(children: [
                const Lockup(),
                const Spacer(),
                if (!last) EgButton.text('Lewati', onPressed: _done),
              ]),
            ),
          ),
          Expanded(
            child: PageView.builder(
              controller: _pc,
              itemCount: _slides.length,
              onPageChanged: (i) => setState(() => _i = i),
              itemBuilder: (_, i) => SingleChildScrollView(
                padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
                child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
                  const SizedBox(height: EgSpace.s2),
                  _slides[i].art,
                  const SizedBox(height: EgSpace.s6),
                  Semantics(header: true, child: Text(_slides[i].title, style: EgText.head)),
                  Lede.text(_slides[i].lede),
                ]),
              ),
            ),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s4, EgSpace.s4, EgSpace.s2),
            child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
              Semantics(
                label: 'Slide ${_i + 1} dari ${_slides.length}',
                child: Row(children: [
                  for (var k = 0; k < _slides.length; k++)
                    AnimatedContainer(
                      duration: const Duration(milliseconds: 200),
                      margin: const EdgeInsets.only(right: 6),
                      width: k == _i ? 18 : 6,
                      height: 6,
                      decoration: BoxDecoration(
                          color: k == _i ? EgColors.br900 : const Color(0x473A160A), borderRadius: BorderRadius.circular(3)),
                    ),
                ]),
              ),
              const SizedBox(height: EgSpace.s3),
              EgButton(last ? 'Mulai' : 'Lanjut',
                  onPressed: last
                      ? _done
                      : () => _pc.nextPage(duration: const Duration(milliseconds: 280), curve: Curves.easeOutCubic)),
            ]),
          ),
        ]),
      ),
    );
  }
}

/// Panel cokelat .onb-art dengan lingkaran dekoratif.
class _ArtPanel extends StatelessWidget {
  const _ArtPanel({required this.children});
  final List<Widget> children;
  @override
  Widget build(BuildContext context) => ExcludeSemantics(
        child: Container(
          height: 340,
          clipBehavior: Clip.antiAlias,
          decoration: BoxDecoration(
              color: EgColors.primary, borderRadius: BorderRadius.circular(EgRadius.sheet), boxShadow: EgShadow.e3),
          child: Stack(children: [
            Positioned(
                right: -130,
                top: -120,
                child: Container(
                    width: 300,
                    height: 300,
                    decoration: BoxDecoration(color: EgColors.br600.withValues(alpha: .6), shape: BoxShape.circle))),
            Positioned(
                left: -90,
                bottom: -120,
                child: Container(
                    width: 240,
                    height: 240,
                    decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: const Color(0x33FFD27A), width: 1.5)))),
            ...children,
          ]),
        ),
      );
}

Widget _whiteCard({required Widget child, double width = 168}) => Container(
      width: width,
      padding: const EdgeInsets.all(EgSpace.s3),
      decoration: BoxDecoration(
        color: EgColors.surface,
        borderRadius: BorderRadius.circular(EgRadius.lg),
        boxShadow: const [BoxShadow(color: Color(0x99140602), offset: Offset(0, 14), blurRadius: 26, spreadRadius: -12)],
      ),
      child: child,
    );

/// Koin poin dekoratif (pengganti foto kemasan produk).
Widget _coin(double h) => Transform.rotate(
      angle: -0.122,
      child: Container(
        width: h * .66,
        height: h * .66,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: EgColors.accent,
          shape: BoxShape.circle,
          border: Border.all(color: EgColors.corn300.withValues(alpha: .55), width: 3),
          boxShadow: const [BoxShadow(color: Color(0x99140602), offset: Offset(0, 18), blurRadius: 30, spreadRadius: -12)],
        ),
        child: EgIcon('i-coin', size: h * .4, stroke: 1.3, color: EgColors.corn300),
      ),
    );

class _ArtDo extends StatelessWidget {
  const _ArtDo();
  @override
  Widget build(BuildContext context) => _ArtPanel(children: [
        Positioned(left: 14, bottom: -30, child: _coin(232)),
        Positioned(
          right: 16,
          top: 24,
          child: _whiteCard(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Row(children: [
                const EgIcon('i-doc', size: 16, color: EgColors.primary),
                const SizedBox(width: 6),
                Text('FAKTUR', style: EgText.over),
              ]),
              const SizedBox(height: 6),
              Text('SI-2026-00231', style: inter(600, 14, 20, color: EgColors.text).copyWith(fontFeatures: tabular)),
              Text('Tercatat di Accurate', style: inter(500, 12, 16, color: EgColors.text2)),
            ]),
          ),
        ),
        Positioned(
          right: 58,
          top: 114,
          child: SvgPicture.string(
              '<svg width="40" height="64" viewBox="0 0 40 64" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M20 2 C 20 22, 6 30, 14 48 L 18 58" stroke="#FFD27A" stroke-width="2" stroke-dasharray="3 5" stroke-linecap="round"/><path d="M12 53 L 18 60 L 24 53" stroke="#FFD27A" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>'),
        ),
        Positioned(
          right: 16,
          top: 186,
          child: Container(
            height: 48,
            padding: const EdgeInsets.fromLTRB(EgSpace.s2, 0, EgSpace.s4, 0),
            decoration: BoxDecoration(
              color: EgColors.accent,
              borderRadius: BorderRadius.circular(EgRadius.full),
              boxShadow: const [BoxShadow(color: Color(0x99140602), offset: Offset(0, 12), blurRadius: 22, spreadRadius: -10)],
            ),
            child: Row(mainAxisSize: MainAxisSize.min, children: [
              Container(
                width: 32,
                height: 32,
                decoration: const BoxDecoration(color: EgColors.br900, shape: BoxShape.circle),
                alignment: Alignment.center,
                child: const EgIcon('i-coin', size: 18, color: EgColors.corn300),
              ),
              const SizedBox(width: EgSpace.s2),
              Text('Poin', style: inter(600, 17, 24, color: EgColors.onAccent)),
            ]),
          ),
        ),
        const Positioned(right: 150, top: 150, child: EgIcon('i-sparkle', size: 16, color: EgColors.corn300)),
        const Positioned(right: 24, top: 246, child: Opacity(opacity: .7, child: EgIcon('i-sparkle', size: 20, color: EgColors.corn300))),
      ]);
}

class _ArtStatus extends StatelessWidget {
  const _ArtStatus();
  @override
  Widget build(BuildContext context) => _ArtPanel(children: [
        Positioned(left: 14, bottom: -30, child: _coin(200)),
        Positioned(
          right: 16,
          top: 28,
          child: _whiteCard(
            width: 190,
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: const [
              StatusChip('Tertunda', tone: Tone.warn, icon: 'i-hourglass'),
              SizedBox(height: 10),
              Padding(padding: EdgeInsets.only(left: 8), child: EgIcon('i-chev-d', size: 16, color: EgColors.iconMuted)),
              SizedBox(height: 10),
              StatusChip('Siap ditukar', tone: Tone.ok, icon: 'i-check-circle'),
            ]),
          ),
        ),
        const Positioned(right: 40, top: 190, child: EgIcon('i-sparkle', size: 20, color: EgColors.corn300)),
      ]);
}

class _ArtReward extends StatelessWidget {
  const _ArtReward();
  @override
  Widget build(BuildContext context) => _ArtPanel(children: [
        Positioned(
          right: 16,
          top: 28,
          child: _whiteCard(
            width: 170,
            child: Column(children: [
              const EgArt('ill-rice', width: 120, height: 104),
              const SizedBox(height: 6),
              Row(mainAxisAlignment: MainAxisAlignment.center, children: [
                Container(
                  width: 20,
                  height: 20,
                  decoration: const BoxDecoration(color: EgColors.point, shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: const EgIcon('i-coin', size: 13, stroke: 2.4, color: EgColors.onAccent),
                ),
                const SizedBox(width: 6),
                Text('Tukar poin', style: inter(600, 13, 18, color: EgColors.text)),
              ]),
            ]),
          ),
        ),
        Positioned(
          left: 24,
          bottom: 28,
          child: _whiteCard(
            width: 120,
            child: const EgArt('ill-stove', width: 96, height: 72),
          ),
        ),
        const Positioned(left: 150, top: 60, child: EgIcon('i-sparkle', size: 16, color: EgColors.corn300)),
        const Positioned(right: 60, bottom: 40, child: Opacity(opacity: .7, child: EgIcon('i-gift', size: 28, color: EgColors.corn300))),
      ]);
}
