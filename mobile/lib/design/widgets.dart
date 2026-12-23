// Komponen dari component library yang disetujui (design/components.html), diterjemahkan ke Flutter.
// Nama kelas CSS asal ditulis di komentar setiap widget.
import 'package:flutter/services.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:material_ui/material_ui.dart';

import 'generated/icons.g.dart';
import 'theme.dart';

String _svgColor(Color c) =>
    'rgba(${(c.r * 255).round()},${(c.g * 255).round()},${(c.b * 255).round()},${c.a.toStringAsFixed(3)})';

/// .i / .i.md / .i.sm — ikon garis dari egafood-icons.js.
class EgIcon extends StatelessWidget {
  const EgIcon(this.name, {super.key, this.size = 24, this.color, this.stroke, this.tint, this.fill});
  final String name;
  final double size;
  final Color? color;
  final double? stroke;
  final Color? tint;
  final Color? fill;

  @override
  Widget build(BuildContext context) {
    final raw = egSvg[name];
    if (raw == null) return SizedBox.square(dimension: size);
    final sw = stroke ?? (size <= 16 ? 2.2 : size <= 20 ? 1.95 : 1.75);
    final svg = raw
        .replaceAll('{{sw}}', '$sw')
        .replaceAll('{{tint}}', tint == null ? 'none' : _svgColor(tint!))
        .replaceAll('{{fill}}', fill == null ? '#fff' : _svgColor(fill!));
    final c = color ?? IconTheme.of(context).color ?? EgColors.text;
    return ExcludeSemantics(
      child: SvgPicture.string(svg, width: size, height: size, theme: SvgTheme(currentColor: c)),
    );
  }
}

enum EgButtonKind { primary, secondary, tonal, text, accent, danger }

/// .btn.pri / .sec / .ton / .txt — tinggi 52 (atau 40 untuk .md), radius 16.
class EgButton extends StatelessWidget {
  const EgButton(
    this.label, {
    super.key,
    required this.onPressed,
    this.kind = EgButtonKind.primary,
    this.icon,
    this.medium = false,
    this.busy = false,
    this.expand,
  });

  const EgButton.secondary(this.label, {super.key, required this.onPressed, this.icon, this.medium = false, this.busy = false, this.expand})
      : kind = EgButtonKind.secondary;
  const EgButton.text(this.label, {super.key, required this.onPressed, this.icon, this.medium = false, this.busy = false, this.expand})
      : kind = EgButtonKind.text;

  final String label;
  final VoidCallback? onPressed;
  final EgButtonKind kind;
  final String? icon;
  final bool medium;
  final bool busy;
  final bool? expand;

  @override
  Widget build(BuildContext context) {
    final enabled = onPressed != null && !busy;
    return EgPressable(
      enabled: enabled && kind != EgButtonKind.text,
      depth: kind == EgButtonKind.primary || kind == EgButtonKind.accent ? 2.5 : 1.5,
      builder: (context, down) => _build(context, enabled, down),
    );
  }

  Widget _build(BuildContext context, bool enabled, bool down) {
    Color bg, fg;
    Gradient? gradient;
    BoxBorder? border;
    List<BoxShadow>? shadow;
    switch (kind) {
      case EgButtonKind.primary:
        bg = EgColors.primary;
        fg = EgColors.onPrimary;
        gradient = down ? EgDepth.primaryPressed : EgDepth.primary;
        border = Border.all(color: down ? const Color(0x22FFE8C8) : const Color(0x4DFFE8C8), width: 1);
        shadow = down ? EgShadow.lipPressed : EgShadow.lip;
      case EgButtonKind.secondary:
        bg = EgColors.surface;
        fg = EgColors.primaryInk;
        gradient = down ? EgDepth.tilePressed : EgDepth.tile;
        border = Border.all(color: down ? EgColors.lineStrong : const Color(0xFFD5C8B8), width: 1.2);
        shadow = down ? EgShadow.keycapPressed : EgShadow.keycap;
      case EgButtonKind.tonal:
        bg = EgColors.surfaceTint;
        fg = EgColors.primaryInk;
        gradient = EgDepth.tonal;
        border = Border.all(color: EgDepth.ring, width: 1);
        shadow = down ? EgShadow.keycapPressed : EgShadow.pill3d;
      case EgButtonKind.text:
        bg = Colors.transparent;
        fg = EgColors.link;
      case EgButtonKind.accent:
        bg = EgColors.accent;
        fg = EgColors.onAccent;
        gradient = EgDepth.band;
        border = Border.all(color: const Color(0x88FFE6B8), width: 1);
        shadow = down ? EgShadow.keycapPressed : EgShadow.glow;
      case EgButtonKind.danger:
        bg = EgColors.errBg;
        fg = EgColors.err;
        gradient = EgDepth.danger;
        border = Border.all(color: const Color(0x55B3261E), width: 1.1);
        shadow = down ? EgShadow.keycapPressed : EgShadow.dangerLip;
    }
    if (!enabled && !busy) {
      if (kind == EgButtonKind.text) {
        fg = EgColors.n400;
      } else {
        bg = EgColors.surfaceTint;
        fg = EgExtra.disabledFg;
        gradient = null;
        border = null;
        shadow = null;
      }
    }
    final isText = kind == EgButtonKind.text;
    final h = medium ? 40.0 : (isText ? 48.0 : 52.0);
    final r = medium ? EgRadius.md : EgRadius.lg;
    final full = expand ?? !(medium || isText);
    final content = Row(
      mainAxisSize: full ? MainAxisSize.max : MainAxisSize.min,
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        if (busy)
          SizedBox.square(dimension: 18, child: CircularProgressIndicator(strokeWidth: 2.2, color: fg))
        else if (icon != null)
          EgIcon(icon!, size: 20, color: fg),
        if (busy || icon != null) const SizedBox(width: EgSpace.s2),
        Flexible(
          child: Text(label,
              overflow: TextOverflow.ellipsis,
              style: EgText.button.copyWith(color: fg, fontSize: medium || isText ? 14 : 15)),
        ),
      ],
    );
    return Semantics(
      button: true,
      enabled: enabled,
      child: Material(
        color: Colors.transparent,
        child: EgInk(
          height: h,
          decoration: BoxDecoration(
              color: bg, gradient: gradient, borderRadius: BorderRadius.circular(r), border: border, boxShadow: shadow),
          child: InkWell(
            onTap: enabled ? onPressed : null,
            borderRadius: BorderRadius.circular(r),
            splashColor: fg.withValues(alpha: .1),
            highlightColor: fg.withValues(alpha: .06),
            child: Padding(
              padding: EdgeInsets.symmetric(horizontal: isText ? EgSpace.s3 : EgSpace.s4),
              child: content,
            ),
          ),
        ),
      ),
    );
  }
}

/// Pengganti [Ink] untuk permukaan berbayangan: [Ink] dipotong pas di batas Material sehingga bibir 3D dan bayangan
/// bawah hilang. Di sini dekorasi digambar sebagai widget biasa, lalu riak sentuh di Material transparan di atasnya.
class EgInk extends StatelessWidget {
  const EgInk({super.key, this.height, this.decoration, required this.child});
  final double? height;
  final Decoration? decoration;
  final Widget child;
  @override
  Widget build(BuildContext context) => Container(
        height: height,
        decoration: decoration,
        child: Material(type: MaterialType.transparency, child: child),
      );
}

/// .ibtn — tombol ikon bulat 48 dp.
class EgIconButton extends StatelessWidget {
  const EgIconButton(this.icon, {super.key, required this.label, required this.onPressed, this.tonal = false});
  final String icon;
  final String label;
  final VoidCallback? onPressed;
  final bool tonal;

  @override
  Widget build(BuildContext context) => Semantics(
        button: true,
        label: label,
        child: DecoratedBox(
          decoration: tonal
              ? BoxDecoration(
                  gradient: EgDepth.tile,
                  shape: BoxShape.circle,
                  border: Border.all(color: EgDepth.ring),
                  boxShadow: EgShadow.pill3d,
                )
              : const BoxDecoration(),
          child: Material(
            color: Colors.transparent,
            shape: const CircleBorder(),
            child: InkWell(
              customBorder: const CircleBorder(),
              onTap: onPressed,
              child: SizedBox.square(
                  dimension: 48,
                  child: Center(child: EgIcon(icon, color: onPressed == null ? EgColors.n400 : EgColors.primaryInk))),
            ),
          ),
        ),
      );
}

/// header.top — app bar 64 dp: tombol kembali/tutup, judul, dan "Langkah n dari m".
class EgTopBar extends StatelessWidget {
  const EgTopBar({super.key, this.title, this.step, this.onBack, this.close = false});
  final String? title;
  final String? step;
  final VoidCallback? onBack;
  final bool close;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 64,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: EgSpace.s1),
        child: Row(children: [
          EgIconButton(close ? 'i-x' : 'i-arrow-l',
              label: close ? 'Tutup' : 'Kembali', onPressed: onBack ?? () => Navigator.of(context).maybePop()),
          const SizedBox(width: EgSpace.s1),
          Expanded(
            child: title == null
                ? const SizedBox()
                : Semantics(
                    header: true,
                    child: Padding(
                      padding: const EdgeInsets.only(left: EgSpace.s1),
                      child: Text(title!, maxLines: 1, overflow: TextOverflow.ellipsis, style: EgText.appTitle),
                    ),
                  ),
          ),
          if (step != null)
            Padding(padding: const EdgeInsets.only(right: EgSpace.s3), child: Text(step!, style: EgText.cap)),
        ]),
      ),
    );
  }
}

/// .lp.stepbar — progres langkah pendaftaran.
class EgStepBar extends StatelessWidget {
  const EgStepBar({super.key, required this.value, required this.label});
  final double value;
  final String label;

  @override
  Widget build(BuildContext context) => Semantics(
        label: label,
        value: '${(value * 100).round()}%',
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: EgSpace.s4),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(2),
            child: LinearProgressIndicator(
                value: value, minHeight: 4, color: EgColors.primary, backgroundColor: EgColors.surfaceTint),
          ),
        ),
      );
}

enum FooterStyle { foot, bar }

/// Kerangka layar: app bar, isi bergulir (.scroll, padding 0 16 24), dan kaki (.foot atau .bbar).
class EgPage extends StatelessWidget {
  const EgPage({
    super.key,
    this.top,
    required this.children,
    this.footer = const [],
    this.footerStyle = FooterStyle.foot,
    this.scrollController,
    this.overlay,
    this.topPadding = 0,
    this.onRefresh,
  });
  final Widget? top;
  final List<Widget> children;
  final List<Widget> footer;
  final FooterStyle footerStyle;
  final ScrollController? scrollController;
  final Widget? overlay;
  final double topPadding;
  /// Tarik-untuk-muat-ulang (pola sama dengan daftar).
  final Future<void> Function()? onRefresh;

  @override
  Widget build(BuildContext context) {
    final foot = footer.isEmpty
        ? null
        : Container(
            decoration: footerStyle == FooterStyle.bar
                ? const BoxDecoration(color: EgColors.surface, border: Border(top: BorderSide(color: EgColors.line)))
                : null,
            padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s4, EgSpace.s2),
            child: SafeArea(
              top: false,
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (var i = 0; i < footer.length; i++) ...[
                    if (i > 0) SizedBox(height: footerStyle == FooterStyle.bar ? EgSpace.s1 : EgSpace.s2),
                    footer[i],
                  ],
                ],
              ),
            ),
          );
    return Scaffold(
      backgroundColor: EgColors.bg,
      body: Stack(children: [
        SafeArea(
          bottom: false,
          child: Column(children: [
            ?top,
            Expanded(
              child: _refreshable(SingleChildScrollView(
                controller: scrollController,
                physics: onRefresh == null ? null : const AlwaysScrollableScrollPhysics(),
                padding: EdgeInsets.fromLTRB(EgSpace.s4, topPadding, EgSpace.s4, EgSpace.s6),
                child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: children),
              )),
            ),
            ?foot,
          ]),
        ),
        ?overlay,
      ]),
    );
  }

  Widget _refreshable(Widget scroll) =>
      onRefresh == null ? scroll : RefreshIndicator(color: EgColors.primary, onRefresh: onRefresh!, child: scroll);
}

/// .lede
class Lede extends StatelessWidget {
  const Lede(this.spans, {super.key, this.center = false, this.top = EgSpace.s2});
  Lede.text(String s, {super.key, this.center = false, this.top = EgSpace.s2}) : spans = [TextSpan(text: s)];
  final List<InlineSpan> spans;
  final bool center;
  final double top;

  @override
  Widget build(BuildContext context) => Padding(
        padding: EdgeInsets.only(top: top),
        child: Text.rich(TextSpan(style: EgText.lede, children: spans), textAlign: center ? TextAlign.center : null),
      );
}

TextSpan bold(String s, {bool number = false}) =>
    TextSpan(text: s, style: EgText.ledeBold.copyWith(fontFeatures: number ? tabular : null));

/// .field — label, isi, petunjuk/galat. [error] tampil dengan ikon (tidak hanya warna).
class EgField extends StatelessWidget {
  const EgField({super.key, this.label, this.optional = false, required this.child, this.hint, this.error, this.counter});
  final String? label;
  final bool optional;
  final Widget child;
  final String? hint;
  final String? error;
  final String? counter;

  @override
  Widget build(BuildContext context) {
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
      if (label != null || counter != null)
        Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: Row(children: [
            if (label != null)
              Expanded(
                child: Text.rich(TextSpan(text: label, style: EgText.label, children: [
                  if (optional) TextSpan(text: ' (opsional)', style: EgText.label.copyWith(fontWeight: FontWeight.w400, fontVariations: const [], color: EgColors.text2)),
                ])),
              ),
            if (counter != null) Text(counter!, style: inter(400, 13, 18, color: EgColors.text2).copyWith(fontFeatures: tabular)),
          ]),
        ),
      child,
      if (error != null)
        Padding(padding: const EdgeInsets.only(top: 6), child: HintLine(error!, error: true))
      else if (hint != null)
        Padding(padding: const EdgeInsets.only(top: 6), child: HintLine(hint!)),
    ]);
  }
}

/// .hint / .hint.err
class HintLine extends StatelessWidget {
  const HintLine(this.text, {super.key, this.error = false});
  final String text;
  final bool error;

  @override
  Widget build(BuildContext context) {
    final c = error ? EgColors.err : EgColors.text2;
    final row = Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
      Padding(padding: const EdgeInsets.only(top: 0), child: EgIcon(error ? 'i-alert' : 'i-info', size: 16, color: c)),
      const SizedBox(width: 6),
      Expanded(child: Text(text, style: inter(error ? 500 : 400, 12, 16, color: c))),
    ]);
    return error ? Semantics(liveRegion: true, child: row) : row;
  }
}

/// .field .box — kolom isian 52 dp, radius 16, garis 1.5 (fokus 2 cokelat, galat 2 merah).
class EgInput extends StatelessWidget {
  const EgInput({
    super.key,
    required this.controller,
    this.focusNode,
    this.hint,
    this.error = false,
    this.prefixText,
    this.prefixIcon,
    this.keyboardType,
    this.inputFormatters,
    this.maxLines = 1,
    this.maxLength,
    this.textInputAction,
    this.onSubmitted,
    this.onChanged,
    this.autofillHints,
    this.textCapitalization = TextCapitalization.none,
    this.number = false,
    this.semanticLabel,
    this.obscureText = false,
    this.suffix,
  });
  final TextEditingController controller;
  final FocusNode? focusNode;
  final String? hint;
  final bool error;
  final String? prefixText;
  final String? prefixIcon;
  final TextInputType? keyboardType;
  final List<TextInputFormatter>? inputFormatters;
  final int maxLines;
  final int? maxLength;
  final TextInputAction? textInputAction;
  final ValueChanged<String>? onSubmitted;
  final ValueChanged<String>? onChanged;
  final Iterable<String>? autofillHints;
  final TextCapitalization textCapitalization;
  final bool number;
  final String? semanticLabel;
  final bool obscureText;
  final Widget? suffix;

  @override
  Widget build(BuildContext context) {
    OutlineInputBorder b(Color c, double w) =>
        OutlineInputBorder(borderRadius: BorderRadius.circular(EgRadius.lg), borderSide: BorderSide(color: c, width: w));
    final multi = maxLines > 1;
    return DecoratedBox(
      decoration: BoxDecoration(
        gradient: EgDepth.inputWell,
        borderRadius: BorderRadius.circular(EgRadius.lg),
        boxShadow: const [
          BoxShadow(color: Color(0xCCFFFFFF), offset: Offset(0, 1.5), blurRadius: 0),
        ],
      ),
      child: TextField(
        controller: controller,
        focusNode: focusNode,
        keyboardType: keyboardType ?? (multi ? TextInputType.multiline : null),
        inputFormatters: [
          if (maxLength != null) LengthLimitingTextInputFormatter(maxLength),
          ...?inputFormatters,
        ],
        minLines: multi ? 3 : 1,
        maxLines: maxLines,
        textInputAction: textInputAction,
        onSubmitted: onSubmitted,
        onChanged: onChanged,
        autofillHints: autofillHints,
        textCapitalization: textCapitalization,
        obscureText: obscureText,
        enableSuggestions: !obscureText,
        autocorrect: !obscureText,
        style: EgText.input.copyWith(fontFeatures: number ? tabular : null),
        decoration: InputDecoration(
          isDense: true,
          filled: true,
          fillColor: Colors.transparent,
          hoverColor: Colors.transparent,
          focusColor: Colors.transparent,
          hintText: hint,
          hintStyle: EgText.input.copyWith(color: EgExtra.placeholder),
          contentPadding: EdgeInsets.symmetric(horizontal: EgSpace.s4, vertical: multi ? 14 : 15),
          prefixIcon: prefixText != null
              ? Container(
                  margin: const EdgeInsets.only(left: EgSpace.s4, right: 10),
                  padding: const EdgeInsets.only(right: 10),
                  decoration: const BoxDecoration(border: Border(right: BorderSide(color: EgColors.lineStrong))),
                  child: Text(prefixText!, style: EgText.input.copyWith(color: EgColors.text2, fontFeatures: tabular)),
                )
              : prefixIcon != null
                  ? Padding(padding: const EdgeInsets.only(left: EgSpace.s4, right: 10), child: EgIcon(prefixIcon!, size: 20, color: EgColors.iconMuted))
                  : null,
          prefixIconConstraints: const BoxConstraints(minHeight: 22),
          suffixIcon: suffix,
          enabledBorder: b(error ? EgColors.err : EgColors.lineStrong, error ? 2 : 1.4),
          focusedBorder: b(error ? EgColors.err : EgColors.primary, 2),
          border: b(EgColors.lineStrong, 1.4),
          counterText: '',
        ),
      ),
    );
  }
}

/// .rdo
class RadioDot extends StatelessWidget {
  const RadioDot({super.key, required this.on});
  final bool on;
  @override
  Widget build(BuildContext context) => Container(
        width: 20,
        height: 20,
        decoration: BoxDecoration(
            shape: BoxShape.circle, border: Border.all(color: on ? EgColors.primary : EgColors.text2, width: 2)),
        alignment: Alignment.center,
        child: on ? Container(width: 10, height: 10, decoration: const BoxDecoration(shape: BoxShape.circle, color: EgColors.primary)) : null,
      );
}

/// .cbx / .cbx.on / .cbx.err
class CheckMark extends StatelessWidget {
  const CheckMark({super.key, required this.on, this.error = false});
  final bool on;
  final bool error;
  @override
  Widget build(BuildContext context) => Container(
        width: 20,
        height: 20,
        decoration: BoxDecoration(
          color: on ? EgColors.primary : null,
          borderRadius: BorderRadius.circular(6),
          border: on ? null : Border.all(color: error ? EgColors.err : EgColors.text2, width: 2),
        ),
        alignment: Alignment.center,
        child: on ? const EgIcon('i-check', size: 14, stroke: 3, color: Colors.white) : null,
      );
}

/// .pick — kartu pilihan. Seluruh kartu bisa ditekan; pilihan aktif: garis 2 dp, ikon terisi, radio/centang.
class PickCard extends StatelessWidget {
  const PickCard({
    super.key,
    required this.selected,
    required this.onTap,
    this.icon,
    this.title,
    this.subtitle,
    this.badge,
    this.body,
    this.checkbox = false,
    this.semanticLabel,
  });
  final bool selected;
  final VoidCallback onTap;
  final String? icon;
  final String? title;
  final String? subtitle;
  final String? badge;
  final Widget? body;
  final bool checkbox;
  final String? semanticLabel;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      checked: checkbox ? selected : null,
      inMutuallyExclusiveGroup: checkbox ? null : true,
      selected: selected,
      label: semanticLabel,
      child: EgPressable(
        depth: 1.5,
        builder: (context, down) => Material(
          color: Colors.transparent,
          child: EgInk(
            decoration: BoxDecoration(
              gradient: selected ? EgDepth.raised : EgDepth.cardSurface,
              borderRadius: BorderRadius.circular(EgRadius.lg),
              border: Border.all(color: selected ? EgColors.primary : EgDepth.ring, width: selected ? 2 : 1),
              boxShadow: down ? EgShadow.keycapPressed : (selected ? EgShadow.e2 : EgShadow.e1),
            ),
            child: InkWell(
              onTap: onTap,
              borderRadius: BorderRadius.circular(EgRadius.lg),
              child: Padding(
                padding: EdgeInsets.all(selected ? EgSpace.s4 - 1 : EgSpace.s4),
                child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  if (icon != null) ...[
                    LeadIcon(icon!, active: selected),
                    const SizedBox(width: EgSpace.s3),
                  ],
                  Expanded(
                    child: body ??
                        Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                          Wrap(spacing: EgSpace.s2, runSpacing: 4, crossAxisAlignment: WrapCrossAlignment.center, children: [
                            Text(title ?? '', style: inter(600, 15, 22, color: EgColors.text)),
                            if (badge != null) RecBadge(badge!),
                          ]),
                          if (subtitle != null)
                            Padding(padding: const EdgeInsets.only(top: 2), child: Text(subtitle!, style: inter(400, 13, 18, color: EgColors.text2))),
                        ]),
                  ),
                  const SizedBox(width: EgSpace.s3),
                  Padding(
                    padding: const EdgeInsets.only(top: 10),
                    child: checkbox ? CheckMark(on: selected) : RadioDot(on: selected),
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

/// .lead — kotak ikon 3D 42 dp dengan pencahayaan kubah.
class LeadIcon extends StatelessWidget {
  const LeadIcon(this.icon, {super.key, this.active = false});
  final String icon;
  final bool active;
  @override
  Widget build(BuildContext context) => Container(
        width: 42,
        height: 42,
        decoration: BoxDecoration(
          color: active ? EgColors.primary : EgColors.surface,
          gradient: active ? EgDepth.leadActive : EgDepth.tile,
          borderRadius: BorderRadius.circular(EgRadius.md),
          border: Border.all(color: active ? const Color(0x55FFD27A) : EgDepth.ring),
          boxShadow: active ? EgShadow.e2 : EgShadow.pill3d,
        ),
        alignment: Alignment.center,
        child: EgIcon(icon,
            size: 20,
            color: active ? EgColors.corn300 : EgColors.primary,
            tint: active ? const Color(0x38FFD27A) : EgColors.or100),
      );
}

/// .rec — label "Disarankan" 3D micro-pill.
class RecBadge extends StatelessWidget {
  const RecBadge(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(horizontal: EgSpace.s2, vertical: 3),
        decoration: BoxDecoration(
          gradient: EgDepth.pill,
          borderRadius: BorderRadius.circular(6),
          border: Border.all(color: EgDepth.pillRing),
          boxShadow: EgShadow.pill3d,
        ),
        child: Text(text, style: inter(600, 12, 16, color: EgColors.br800, ls: 0.22)),
      );
}

/// .cochip — nama perusahaan (sumber database) pada kartu akun pelanggan.
class CoChip extends StatelessWidget {
  const CoChip(this.name, {super.key});
  final String name;
  @override
  Widget build(BuildContext context) => Container(
        height: 28,
        padding: const EdgeInsets.fromLTRB(8, 0, 10, 0),
        decoration: BoxDecoration(
          gradient: EgDepth.tile,
          borderRadius: BorderRadius.circular(EgRadius.full),
          border: Border.all(color: EgDepth.ring),
          boxShadow: EgShadow.pill3d,
        ),
        child: Row(mainAxisSize: MainAxisSize.min, children: [
          const EgIcon('i-building', size: 16, color: EgColors.link),
          const SizedBox(width: 6),
          Flexible(child: Text(name, overflow: TextOverflow.ellipsis, style: inter(600, 12, 16, color: EgColors.primaryInk))),
        ]),
      );
}

/// .info — catatan kecil berlatar krem dengan kedalaman 3D.
class InfoNote extends StatelessWidget {
  const InfoNote(this.text, {super.key, this.icon = 'i-shield'});
  final String text;
  final String icon;
  @override
  Widget build(BuildContext context) => Container(
        margin: const EdgeInsets.only(top: EgSpace.s3),
        padding: const EdgeInsets.all(EgSpace.s3),
        decoration: BoxDecoration(
          gradient: EgDepth.wellSoft,
          borderRadius: BorderRadius.circular(EgRadius.md),
          border: Border.all(color: EgDepth.ring),
          boxShadow: const [BoxShadow(color: Color(0xCCFFFFFF), offset: Offset(0, 1), blurRadius: 0)],
        ),
        child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Padding(padding: const EdgeInsets.only(top: 1), child: EgIcon(icon, size: 20, color: EgColors.primary)),
          const SizedBox(width: EgSpace.s2),
          Expanded(child: Text(text, style: inter(400, 13, 18, color: EgColors.text2))),
        ]),
      );
}

enum Tone { info, warn, err, ok }

/// .alert.info / .warn / .err / .ok — kotak peringatan 3D halus.
class AlertBox extends StatelessWidget {
  const AlertBox(this.text, {super.key, this.tone = Tone.info, this.title, this.icon});
  final String text;
  final String? title;
  final Tone tone;
  final String? icon;
  @override
  Widget build(BuildContext context) {
    final (bg, fg, ic, defIcon) = switch (tone) {
      Tone.info => (EgColors.infoBg, EgExtra.onInfoBg, EgColors.info, 'i-info'),
      Tone.warn => (EgColors.waitBg, EgExtra.onWaitBg, EgColors.wait, 'i-alert'),
      Tone.err => (EgColors.errBg, EgExtra.onErrBg, EgColors.err, 'i-alert'),
      Tone.ok => (EgColors.okBg, EgExtra.onOkBg, EgColors.ok, 'i-check-circle'),
    };
    return Container(
      padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s3, EgSpace.s3),
      decoration: BoxDecoration(
        color: bg,
        borderRadius: BorderRadius.circular(EgRadius.md),
        border: Border.all(color: ic.withValues(alpha: .24)),
        boxShadow: EgShadow.pill3d,
      ),
      child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Padding(padding: const EdgeInsets.only(top: 1), child: EgIcon(icon ?? defIcon, size: 20, color: ic)),
        const SizedBox(width: EgSpace.s3),
        Expanded(
          child: Text.rich(TextSpan(style: inter(400, 13, 18, color: fg), children: [
            if (title != null) TextSpan(text: '$title\n', style: inter(600, 13, 18, color: fg)),
            TextSpan(text: text),
          ])),
        ),
      ]),
    );
  }
}

enum ArtTone { wait, err, ok, neu }

/// .wait-art — ilustrasi status bulat 3D dengan kubah mengilap.
class StatusArt extends StatelessWidget {
  const StatusArt({super.key, required this.icon, this.tone = ArtTone.wait, this.small = false, this.badge});
  final String icon;
  final ArtTone tone;
  final bool small;
  final String? badge;

  @override
  Widget build(BuildContext context) {
    final (bg, fg, tint) = switch (tone) {
      ArtTone.wait => (EgColors.waitBg, EgColors.wait, EgColors.corn100),
      ArtTone.err => (EgColors.errBg, EgColors.err, EgColors.errBg),
      ArtTone.ok => (EgColors.okBg, EgColors.ok, EgColors.okBg),
      ArtTone.neu => (EgColors.surfaceTint, EgColors.primary, EgColors.or100),
    };
    final size = small ? 112.0 : 128.0;
    final core = small ? 68.0 : 76.0;
    return Padding(
      padding: EdgeInsets.only(top: small ? EgSpace.s4 : EgSpace.s6),
      child: Center(
        child: SizedBox.square(
          dimension: size + 24,
          child: Stack(alignment: Alignment.center, children: [
            CustomPaint(size: Size.square(size + 24), painter: _DashedCircle()),
            Container(
              width: size,
              height: size,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                gradient: RadialGradient(
                  center: const Alignment(-.3, -.4),
                  radius: 1.0,
                  colors: [Colors.white.withValues(alpha: .75), bg],
                ),
                boxShadow: EgShadow.e1,
              ),
            ),
            Container(
              width: core,
              height: core,
              decoration: BoxDecoration(
                gradient: EgDepth.raised,
                shape: BoxShape.circle,
                border: Border.all(color: EgDepth.specularTop, width: 1.5),
                boxShadow: EgShadow.e3,
              ),
              alignment: Alignment.center,
              child: EgIcon(icon, size: small ? 32 : 38, stroke: 1.5, color: fg, tint: tint),
            ),
            if (badge != null)
              Positioned(
                right: 12,
                bottom: 18,
                child: Container(
                  width: 44,
                  height: 44,
                  decoration: BoxDecoration(
                    gradient: EgDepth.leadActive,
                    shape: BoxShape.circle,
                    border: Border.all(color: EgColors.bg, width: 3.5),
                    boxShadow: EgShadow.e2,
                  ),
                  alignment: Alignment.center,
                  child: EgIcon(badge!, size: 20, color: EgColors.corn300),
                ),
              ),
          ]),
        ),
      ),
    );
  }
}

class _DashedCircle extends CustomPainter {
  @override
  void paint(Canvas canvas, Size s) {
    final p = Paint()
      ..color = EgColors.cr400
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5;
    final r = s.width / 2 - 1;
    const n = 56;
    for (var i = 0; i < n; i++) {
      final a = i * 2 * 3.141592653589793 / n;
      canvas.drawArc(Rect.fromCircle(center: s.center(Offset.zero), radius: r), a, 3.14159 / n, false, p);
    }
  }

  @override
  bool shouldRepaint(_) => false;
}

enum EgStepState { done, now, next, fail }

class StepItem {
  const StepItem(this.state, this.icon, this.title, [this.sub]);
  final EgStepState state;
  final String icon;
  final String title;
  final String? sub;
}

/// ol.surface.steps — timeline status.
class EgSteps extends StatelessWidget {
  const EgSteps(this.items, {super.key});
  final List<StepItem> items;

  @override
  Widget build(BuildContext context) {
    return Surface(
      padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s4, EgSpace.s4, EgSpace.s4),
      child: Column(children: [
        for (var i = 0; i < items.length; i++) _row(items[i], i == items.length - 1, i + 1 < items.length ? items[i + 1] : null),
      ]),
    );
  }

  Widget _row(StepItem s, bool last, StepItem? next) {
    final (nodeBg, nodeFg, ring, border) = switch (s.state) {
      EgStepState.done => (EgColors.primary, EgColors.corn300, false, null),
      EgStepState.now => (EgColors.waitBg, EgColors.wait, true, null),
      EgStepState.next => (EgColors.surface, EgColors.iconMuted, false, Border.all(color: EgColors.cr400, width: 1.5)),
      EgStepState.fail => (EgColors.errBg, EgColors.err, false, Border.all(color: EgColors.err, width: 1.5)),
    };
    final prefix = switch (s.state) {
      EgStepState.done => 'Selesai: ',
      EgStepState.now => 'Sedang berjalan: ',
      EgStepState.next => 'Belum: ',
      EgStepState.fail => 'Gagal: ',
    };
    final solidLine = s.state == EgStepState.done;
    return IntrinsicHeight(
      child: Row(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
        SizedBox(
          width: 32,
          child: Column(children: [
            Container(
              width: 32,
              height: 32,
              decoration: BoxDecoration(
                color: nodeBg,
                gradient: s.state == EgStepState.done
                    ? const RadialGradient(center: Alignment(-.3, -.4), colors: [EgColors.br600, EgColors.br800])
                    : null,
                shape: BoxShape.circle,
                border: border,
                boxShadow: ring
                    ? const [BoxShadow(color: EgColors.wait, spreadRadius: 5.5), BoxShadow(color: EgColors.surface, spreadRadius: 4)]
                    : s.state == EgStepState.done
                        ? const [BoxShadow(color: Color(0x802A0F05), offset: Offset(0, 3), blurRadius: 8, spreadRadius: -2)]
                        : null,
              ),
              alignment: Alignment.center,
              child: EgIcon(s.icon, size: 20, color: nodeFg, fill: s.state == EgStepState.done ? EgColors.br700 : null),
            ),
            if (!last)
              Expanded(
                child: Padding(
                  padding: const EdgeInsets.only(top: 2, bottom: 2),
                  child: solidLine
                      ? Container(width: 2, color: EgColors.primary)
                      : CustomPaint(size: const Size(2, double.infinity), painter: _DashLine()),
                ),
              ),
          ]),
        ),
        const SizedBox(width: EgSpace.s3),
        Expanded(
          child: Padding(
            padding: EdgeInsets.only(top: 5, bottom: last ? 0 : EgSpace.s4),
            child: Semantics(
              label: prefix + s.title + (s.sub == null ? '' : '. ${s.sub}'),
              excludeSemantics: true,
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(s.title, style: inter(600, 14, 20, color: s.state == EgStepState.next ? EgColors.text2 : EgColors.text)),
                if (s.sub != null)
                  Padding(
                    padding: const EdgeInsets.only(top: 2),
                    child: Text(s.sub!,
                        style: switch (s.state) {
                          EgStepState.now => inter(600, 12, 16, color: EgColors.wait),
                          EgStepState.fail => inter(500, 12, 16, color: EgColors.err),
                          _ => inter(400, 13, 18, color: EgColors.text2),
                        }.copyWith(fontFeatures: tabular)),
                  ),
              ]),
            ),
          ),
        ),
      ]),
    );
  }
}

class _DashLine extends CustomPainter {
  @override
  void paint(Canvas canvas, Size s) {
    final p = Paint()
      ..color = EgColors.cr400
      ..strokeWidth = 2;
    for (double y = 0; y < s.height; y += 8) {
      canvas.drawLine(Offset(s.width / 2, y), Offset(s.width / 2, (y + 4).clamp(0, s.height)), p);
    }
  }

  @override
  bool shouldRepaint(_) => false;
}

/// .surface / .card — kartu keramik 3D radius 16, gradien cahaya atas, bayangan berlapis. [raised]: timbul D2.
class Surface extends StatelessWidget {
  const Surface({super.key, required this.child, this.padding = EdgeInsets.zero, this.raised = false});
  final Widget child;
  final EdgeInsets padding;
  final bool raised;
  @override
  Widget build(BuildContext context) => Container(
        padding: padding,
        decoration: egCard(raised: raised),
        child: child,
      );
}

/// Dekorasi kartu 3D keramik (dipakai juga oleh Material/Ink kartu yang bisa ditekan).
BoxDecoration egCard({bool raised = false, double radius = EgRadius.lg}) => BoxDecoration(
      color: EgColors.surface,
      gradient: raised ? EgDepth.raised : EgDepth.cardSurface,
      borderRadius: BorderRadius.circular(radius),
      border: Border.all(color: raised ? const Color(0x264A1D0D) : EgDepth.ring, width: 1),
      boxShadow: raised ? EgShadow.e2 : EgShadow.e1,
    );

/// .well — area cekung 3D (ringkasan perhitungan, segmen, lintasan progres).
class EgWell extends StatelessWidget {
  const EgWell({super.key, required this.child, this.padding = EdgeInsets.zero, this.radius = EgRadius.md, this.soft = false});
  final Widget child;
  final EdgeInsets padding;
  final double radius;
  final bool soft;
  @override
  Widget build(BuildContext context) => Container(
        padding: padding,
        decoration: BoxDecoration(
          gradient: soft ? EgDepth.wellSoft : EgDepth.well,
          borderRadius: BorderRadius.circular(radius),
          border: Border.all(color: EgDepth.ring),
          boxShadow: const [BoxShadow(color: Color(0xCCFFFFFF), offset: Offset(0, 1), blurRadius: 0)],
        ),
        child: child,
      );
}

/// .track + .fill — progres 3D: lintasan cekung dalam, silinder cair berkilau, kenop mutiara 3D.
class EgDepthBar extends StatelessWidget {
  const EgDepthBar({super.key, required this.value, this.height = 14});
  final double value;
  final double height;
  @override
  Widget build(BuildContext context) {
    final v = value.clamp(0.0, 1.0);
    final inner = height - 4;
    return Container(
      height: height,
      padding: const EdgeInsets.all(2),
      decoration: BoxDecoration(
        gradient: EgDepth.well,
        borderRadius: BorderRadius.circular(height / 2),
        border: Border.all(color: EgDepth.ring, width: .8),
        boxShadow: const [BoxShadow(color: Color(0xCCFFFFFF), offset: Offset(0, 1), blurRadius: 0)],
      ),
      child: LayoutBuilder(builder: (context, c) {
        final w = v <= 0 ? 0.0 : (c.maxWidth * v).clamp(inner, c.maxWidth);
        return Align(
          alignment: Alignment.centerLeft,
          child: TweenAnimationBuilder<double>(
            tween: Tween(end: w),
            duration: egReduceMotion(context) ? Duration.zero : const Duration(milliseconds: 600),
            curve: EgDepth.curve,
            builder: (context, x, _) => x <= 0
                ? const SizedBox.shrink()
                : Container(
                    width: x,
                    height: inner,
                    alignment: Alignment.centerRight,
                    decoration: BoxDecoration(
                      gradient: EgDepth.fill,
                      borderRadius: BorderRadius.circular(inner / 2),
                      boxShadow: EgShadow.glow,
                    ),
                    child: height >= 12
                        ? Container(
                            width: inner,
                            height: inner,
                            decoration: const BoxDecoration(
                              shape: BoxShape.circle,
                              gradient: RadialGradient(
                                  center: Alignment(-.35, -.45),
                                  colors: [Colors.white, EgColors.corn300, EgColors.or500],
                                  stops: [0, .48, 1]),
                              boxShadow: [BoxShadow(color: Color(0x597A2E00), offset: Offset(0, 1), blurRadius: 3)],
                            ),
                          )
                        : null,
                  ),
          ),
        );
      }),
    );
  }
}

/// .press — turun 1–2 dp saat ditekan (120 ms). [builder] menerima status tekan untuk mengganti bayangan.
/// Tanpa geser saat "kurangi gerakan"; status tekan tetap dikirim.
class EgPressable extends StatefulWidget {
  const EgPressable({super.key, required this.builder, this.enabled = true, this.depth = 1});
  final Widget Function(BuildContext context, bool down) builder;
  final bool enabled;
  final double depth;
  @override
  State<EgPressable> createState() => _EgPressableState();
}

class _EgPressableState extends State<EgPressable> {
  bool _down = false;
  void _set(bool v) {
    if (_down != v && mounted) setState(() => _down = v);
  }

  @override
  Widget build(BuildContext context) {
    final down = widget.enabled && _down;
    final reduce = egReduceMotion(context);
    return Listener(
      onPointerDown: widget.enabled ? (_) => _set(true) : null,
      onPointerUp: (_) => _set(false),
      onPointerCancel: (_) => _set(false),
      child: TweenAnimationBuilder<double>(
        tween: Tween(end: down && !reduce ? widget.depth : 0),
        duration: EgDepth.pressDur,
        curve: EgDepth.curve,
        builder: (context, y, child) => Transform.translate(offset: Offset(0, y), child: child),
        child: widget.builder(context, down),
      ),
    );
  }
}

/// .st — chip status 3D micro-pill dengan ikon.
class StatusChip extends StatelessWidget {
  const StatusChip(this.text, {super.key, required this.tone, required this.icon});
  final String text;
  final Tone tone;
  final String icon;
  @override
  Widget build(BuildContext context) {
    final (bg, fg) = switch (tone) {
      Tone.warn => (EgColors.waitBg, EgColors.wait),
      Tone.ok => (EgColors.okBg, EgColors.ok),
      Tone.err => (EgColors.errBg, EgColors.err),
      Tone.info => (EgColors.surfaceTint, EgColors.primaryInk),
    };
    return Container(
      height: 24,
      padding: const EdgeInsets.fromLTRB(6, 0, 8, 0),
      decoration: BoxDecoration(
        color: bg,
        borderRadius: BorderRadius.circular(EgRadius.full),
        border: Border.all(color: fg.withValues(alpha: .22)),
        boxShadow: EgShadow.pill3d,
      ),
      child: Row(mainAxisSize: MainAxisSize.min, children: [
        EgIcon(icon, size: 14, stroke: 2.4, color: fg),
        const SizedBox(width: 4),
        Text(text, style: inter(600, 12, 16, color: fg)),
      ]),
    );
  }
}

/// .lockup — emblem 3D V-Leaf dan nama aplikasi Ega Vaganza.
class Lockup extends StatelessWidget {
  const Lockup({super.key});
  @override
  Widget build(BuildContext context) => Semantics(
        label: 'Ega Vaganza',
        excludeSemantics: true,
        child: Row(mainAxisSize: MainAxisSize.min, children: [
          Container(
            width: 38,
            height: 38,
            padding: const EdgeInsets.all(5),
            decoration: BoxDecoration(
              gradient: EgDepth.tile,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(color: EgDepth.specularTop, width: 1.2),
              boxShadow: EgShadow.e2,
            ),
            child: SvgPicture.asset('assets/images/egavaganza-mark.svg', fit: BoxFit.contain),
          ),
          const SizedBox(width: 10),
          Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisSize: MainAxisSize.min, children: [
            Text('Ega Vaganza', style: inter(700, 16, 20, color: EgColors.title, ls: -0.3)),
            Text('EGAFOOD REWARDS', style: inter(600, 11, 14, color: EgColors.link, ls: 1.05)),
          ]),
        ]),
      );
}

/// .dlg — dialog 3D keramik 312 dp radius 28. Mengembalikan nilai tombol yang ditekan.
Future<T?> showEgDialog<T>(
  BuildContext context, {
  String? icon,
  required String title,
  required String body,
  required List<(String, T)> actions,
  bool center = false,
  bool dismissible = true,
}) {
  return showDialog<T>(
    context: context,
    barrierDismissible: dismissible,
    barrierColor: EgColors.scrim,
    builder: (c) => Dialog(
      insetPadding: const EdgeInsets.symmetric(horizontal: 24),
      backgroundColor: Colors.transparent,
      elevation: 0,
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 312),
        child: DecoratedBox(
          decoration: BoxDecoration(
            gradient: EgDepth.raised,
            borderRadius: BorderRadius.circular(EgRadius.sheet),
            border: Border.all(color: EgDepth.specularTop, width: 1.2),
            boxShadow: EgShadow.e3,
          ),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(EgSpace.s6, EgSpace.s6, EgSpace.s3, EgSpace.s3),
            child: Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: [
              if (icon != null)
                Padding(
                  padding: const EdgeInsets.only(bottom: EgSpace.s4, right: EgSpace.s3),
                  child: Center(
                    child: Container(
                      width: 52,
                      height: 52,
                      decoration: BoxDecoration(
                        gradient: EgDepth.tile,
                        shape: BoxShape.circle,
                        border: Border.all(color: EgDepth.ring),
                        boxShadow: EgShadow.e2,
                      ),
                      alignment: Alignment.center,
                      child: EgIcon(icon, size: 26, color: EgColors.primary),
                    ),
                  ),
                ),
              Padding(
                padding: const EdgeInsets.only(right: EgSpace.s3),
                child: Text(title, textAlign: center ? TextAlign.center : null, style: inter(650, 20, 28, color: EgColors.title)),
              ),
              Padding(
                padding: const EdgeInsets.only(top: EgSpace.s3, right: EgSpace.s3),
                child: Text(body, textAlign: center ? TextAlign.center : null, style: inter(400, 14, 20, color: EgColors.text2)),
              ),
              const SizedBox(height: EgSpace.s5),
              Wrap(alignment: WrapAlignment.end, spacing: EgSpace.s1, children: [
                for (final a in actions) EgButton.text(a.$1, onPressed: () => Navigator.of(c).pop(a.$2)),
              ]),
            ]),
          ),
        ),
      ),
    ),
  );
}

/// .snack — snackbar gelap dengan ikon dan aksi opsional.
void showEgSnack(BuildContext context, String text, {String icon = 'i-info', bool error = false, String? action, VoidCallback? onAction}) {
  final m = ScaffoldMessenger.of(context);
  m.hideCurrentSnackBar();
  m.showSnackBar(SnackBar(
    padding: const EdgeInsets.fromLTRB(EgSpace.s4, 4, 4, 4),
    margin: const EdgeInsets.fromLTRB(EgSpace.s4, 0, EgSpace.s4, 96),
    duration: Duration(seconds: action == null ? 4 : 8),
    content: Row(children: [
      EgIcon(icon, size: 20, color: error ? EgExtra.errOnInverse : EgExtra.inverseAction),
      const SizedBox(width: EgSpace.s3),
      Expanded(child: Padding(padding: const EdgeInsets.symmetric(vertical: 10), child: Text(text))),
    ]),
    action: action == null ? null : SnackBarAction(label: action, onPressed: onAction ?? () {}),
  ));
}

/// Tampilan isi saat data sedang dimuat atau gagal dimuat.
class LoadingBody extends StatelessWidget {
  const LoadingBody({super.key});
  @override
  Widget build(BuildContext context) => Semantics(
        label: 'Memuat',
        child: const EgShimmer(
          child: Padding(
            padding: EdgeInsets.only(top: EgSpace.s4),
            child: Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.start, children: [
              SkBox(height: 132, radius: EgRadius.lg),
              SizedBox(height: EgSpace.s6),
              SkBox(widthFactor: .45, height: 16),
              SizedBox(height: EgSpace.s3),
              SkBox(widthFactor: 1, height: 12),
              SizedBox(height: EgSpace.s2),
              SkBox(widthFactor: .8, height: 12),
              SizedBox(height: EgSpace.s2),
              SkBox(widthFactor: .6, height: 12),
              SizedBox(height: EgSpace.s6),
              SkBox(height: 88, radius: EgRadius.lg),
            ]),
          ),
        ),
      );
}

class ErrorBody extends StatelessWidget {
  const ErrorBody({super.key, required this.message, required this.onRetry});
  final String message;
  final VoidCallback onRetry;
  @override
  Widget build(BuildContext context) => Column(children: [
        const StatusArt(icon: 'i-wifi-off', tone: ArtTone.neu),
        const SizedBox(height: EgSpace.s6),
        Text('Belum bisa memuat data', textAlign: TextAlign.center, style: EgText.head20),
        Lede.text(message, center: true),
        const SizedBox(height: EgSpace.s5),
        Center(child: EgButton('Coba lagi', kind: EgButtonKind.tonal, medium: true, icon: 'i-refresh', onPressed: onRetry)),
      ]);
}

/// Ilustrasi ill-* dari egafood-icons.js (warna tetap, bukan currentColor).
class EgArt extends StatelessWidget {
  const EgArt(this.name, {super.key, required this.width, required this.height});
  final String name;
  final double width;
  final double height;
  @override
  Widget build(BuildContext context) {
    final raw = egSvg[name];
    if (raw == null) return SizedBox(width: width, height: height);
    final svg = raw.replaceAll('{{sw}}', '1.75').replaceAll('{{tint}}', 'none').replaceAll('{{fill}}', '#fff');
    return ExcludeSemantics(child: SvgPicture.string(svg, width: width, height: height));
  }
}

/// .chip — pilihan tunggal 3D stadium keycap (filter kategori, status).
class EgChip extends StatelessWidget {
  const EgChip(this.label, {super.key, required this.on, required this.onTap});
  final String label;
  final bool on;
  final VoidCallback onTap;
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(right: EgSpace.s2),
        child: Semantics(
          button: true,
          selected: on,
          child: EgPressable(
            depth: 1.5,
            builder: (context, down) => Material(
              color: Colors.transparent,
              child: EgInk(
                decoration: BoxDecoration(
                  gradient: on ? (down ? EgDepth.primaryPressed : EgDepth.primary) : (down ? EgDepth.tilePressed : EgDepth.tile),
                  borderRadius: BorderRadius.circular(EgRadius.full),
                  border: Border.all(color: on ? const Color(0x47FFE8C8) : EgDepth.ring, width: 1.1),
                  boxShadow: down ? EgShadow.keycapPressed : (on ? EgShadow.lipPressed : EgShadow.pill3d),
                ),
                child: InkWell(
                  customBorder: const StadiumBorder(),
                  onTap: onTap,
                  child: Padding(
                    padding: EdgeInsets.fromLTRB(on ? EgSpace.s3 : EgSpace.s4, 0, EgSpace.s4, 0),
                    child: Row(mainAxisSize: MainAxisSize.min, children: [
                      if (on) ...[const EgIcon('i-check', size: 16, color: EgColors.corn300), const SizedBox(width: 6)],
                      Text(label, style: inter(600, 13, 18, color: on ? Colors.white : EgColors.primaryInk)),
                    ]),
                  ),
                ),
              ),
            ),
          ),
        ),
      );
}

// ---------------------------------------------------------------- gerak (R-6)
// Semua gerak berhenti bila "kurangi gerakan"/"hapus animasi" aktif di HP (MediaQuery.disableAnimations).

bool egReduceMotion(BuildContext context) => MediaQuery.maybeDisableAnimationsOf(context) ?? false;

/// .sk — pembungkus kerangka muat. Semua [SkBox] di dalamnya berkilau bersamaan.
class EgShimmer extends StatefulWidget {
  const EgShimmer({super.key, required this.child});
  final Widget child;
  @override
  State<EgShimmer> createState() => _EgShimmerState();
}

class _EgShimmerState extends State<EgShimmer> with SingleTickerProviderStateMixin {
  late final AnimationController _c = AnimationController(vsync: this, duration: const Duration(milliseconds: 1400));

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (egReduceMotion(context)) {
      _c.stop();
      _c.value = 0;
    } else if (!_c.isAnimating) {
      _c.repeat();
    }
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) =>
      _ShimmerScope(anim: egReduceMotion(context) ? null : _c, child: widget.child);
}

class _ShimmerScope extends InheritedWidget {
  const _ShimmerScope({required this.anim, required super.child});
  final Animation<double>? anim;
  @override
  bool updateShouldNotify(_ShimmerScope old) => anim != old.anim;
}

/// Satu balok kerangka. Tanpa [EgShimmer] di atasnya (atau saat kurangi gerakan) tampil diam.
class SkBox extends StatelessWidget {
  const SkBox({super.key, this.width, this.height = 12, this.radius = 6, this.widthFactor});
  final double? width;
  final double height;
  final double radius;
  final double? widthFactor;

  @override
  Widget build(BuildContext context) {
    final anim = context.dependOnInheritedWidgetOfExactType<_ShimmerScope>()?.anim;
    Widget box(double t) => Container(
          width: width,
          height: height,
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(radius),
            color: anim == null ? EgColors.surfaceTint : null,
            gradient: anim == null
                ? null
                : LinearGradient(
                    begin: Alignment(-3 + 4 * t, 0),
                    end: Alignment(-1 + 4 * t, 0),
                    colors: const [EgColors.surfaceTint, EgExtra.skHighlight, EgColors.surfaceTint],
                  ),
          ),
        );
    final b = anim == null ? box(0) : AnimatedBuilder(animation: anim, builder: (_, _) => box(anim.value));
    return widthFactor == null ? b : FractionallySizedBox(widthFactor: widthFactor, alignment: Alignment.centerLeft, child: b);
  }
}

/// Angka yang naik bertahap ke nilai baru (saldo poin). Hanya beranimasi saat nilainya berubah:
/// pertama kali tampil dalam sesi aplikasi, atau setelah saldo bertambah/berkurang.
class CountUpText extends StatefulWidget {
  const CountUpText({super.key, required this.id, required this.value, required this.format, required this.style});
  /// Kunci untuk mengingat angka terakhir yang tampil (mis. 'saldo').
  final String id;
  final int? value;
  final String Function(int? v) format;
  final TextStyle style;
  @override
  State<CountUpText> createState() => _CountUpTextState();
}

class _CountUpTextState extends State<CountUpText> {
  static final _shown = <String, int>{};
  late final int _from = _shown[widget.id] ?? 0;

  @override
  Widget build(BuildContext context) {
    final v = widget.value;
    if (v == null || egReduceMotion(context)) {
      if (v != null) _shown[widget.id] = v;
      return Text(widget.format(v), style: widget.style);
    }
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: _from.toDouble(), end: v.toDouble()),
      duration: Duration(milliseconds: _from == v ? 0 : 900),
      curve: Curves.easeOutCubic,
      onEnd: () => _shown[widget.id] = v,
      builder: (_, x, _) => Text(widget.format(x.round()), style: widget.style),
    );
  }
}

/// Muncul membesar sedikit lalu menetap (tanda berhasil). [haptic] memberi getar ringan sekali.
class EgPopIn extends StatefulWidget {
  const EgPopIn({super.key, required this.child, this.haptic = false});
  final Widget child;
  final bool haptic;
  @override
  State<EgPopIn> createState() => _EgPopInState();
}

class _EgPopInState extends State<EgPopIn> with SingleTickerProviderStateMixin {
  late final AnimationController _c = AnimationController(vsync: this, duration: const Duration(milliseconds: 520));
  late final Animation<double> _scale =
      Tween(begin: .72, end: 1.0).animate(CurvedAnimation(parent: _c, curve: Curves.easeOutBack));
  late final Animation<double> _fade = CurvedAnimation(parent: _c, curve: const Interval(0, .5, curve: Curves.easeOut));

  @override
  void initState() {
    super.initState();
    if (widget.haptic) HapticFeedback.lightImpact();
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (egReduceMotion(context)) {
      _c.value = 1;
    } else if (_c.value == 0 && !_c.isAnimating) {
      _c.forward();
    }
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) =>
      FadeTransition(opacity: _fade, child: ScaleTransition(scale: _scale, child: widget.child));
}

/// Skeleton berbentuk baris transaksi (M-12 memuat).
class RowSkeleton extends StatelessWidget {
  const RowSkeleton({super.key, this.rows = 3});
  final int rows;
  @override
  Widget build(BuildContext context) {
    Widget bar(double w, double h, {double r = 6}) => SkBox(width: w, height: h, radius: r);
    return Semantics(
      label: 'Memuat',
      child: EgShimmer(child: Surface(
        padding: const EdgeInsets.all(EgSpace.s4),
        child: Column(mainAxisSize: MainAxisSize.min, children: [
          for (var i = 0; i < rows; i++) ...[
            if (i > 0) const SizedBox(height: EgSpace.s6),
            Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
              bar(40, 40, r: 12),
              const SizedBox(width: EgSpace.s3),
              Expanded(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  FractionallySizedBox(widthFactor: .62, child: bar(double.infinity, 14)),
                  const SizedBox(height: EgSpace.s2),
                  FractionallySizedBox(widthFactor: .45, child: bar(double.infinity, 10)),
                  const SizedBox(height: EgSpace.s2),
                  bar(84, 22, r: 12),
                ]),
              ),
              bar(68, 14),
            ]),
          ],
        ]),
      )),
    );
  }
}

// ---------------------------------------------------------------- Panduan Interaktif (Spotlight Coach Tour)

/// Satu langkah panduan sorotan interaktif untuk pengguna baru (mendukung pindah tab otomatis).
class CoachStep {
  const CoachStep({
    this.targetKey,
    this.targetRect,
    this.onEnter,
    required this.icon,
    required this.title,
    required this.body,
    this.radius = 20,
  });

  /// Kunci widget target yang disorot (otomatis digulir agar terlihat).
  final GlobalKey? targetKey;

  /// Area sorotan yang diukur pemanggil bila target berada di luar layar ini (mis. tombol tab di dock bawah).
  final Rect? Function()? targetRect;

  /// Aksi otomatis sebelum langkah ditampilkan (mis. pindah tab ke Transaksi / Reward / Notifikasi).
  final Future<void> Function()? onEnter;
  final String icon;
  final String title;
  final String body;
  final double radius;
}

/// Menampilkan overlay panduan sorotan 3D interaktif penuh layar (bisa Lewati / Kembali / Lanjut).
Future<void> showEgCoachTour(BuildContext context, {required List<CoachStep> steps}) {
  if (steps.isEmpty) return Future.value();
  return showGeneralDialog<void>(
    context: context,
    useRootNavigator: true,
    barrierDismissible: false,
    barrierColor: Colors.transparent,
    barrierLabel: 'Panduan Ega Vaganza',
    transitionDuration: egReduceMotion(context) ? Duration.zero : const Duration(milliseconds: 240),
    pageBuilder: (dialogContext, _, _) => _CoachTourOverlay(steps: steps),
    transitionBuilder: (_, anim, _, child) => FadeTransition(opacity: anim, child: child),
  );
}

class _CoachTourOverlay extends StatefulWidget {
  const _CoachTourOverlay({required this.steps});
  final List<CoachStep> steps;

  @override
  State<_CoachTourOverlay> createState() => _CoachTourOverlayState();
}

class _CoachTourOverlayState extends State<_CoachTourOverlay> {
  int _index = 0;
  Rect? _rect;
  bool _measuring = false;
  final _cardKey = GlobalKey();
  double _cardH = 236;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _focusStep(0));
  }

  Future<void> _focusStep(int i) async {
    if (!mounted || i < 0 || i >= widget.steps.length) return;
    setState(() {
      _index = i;
      _measuring = true;
    });
    final step = widget.steps[i];
    if (step.onEnter != null) {
      try {
        await step.onEnter!();
      } catch (_) {}
      await Future<void>.delayed(const Duration(milliseconds: 220));
    }
    if (!mounted) return;
    if (step.targetKey?.currentContext != null) {
      final ro = step.targetKey!.currentContext!.findRenderObject();
      if (ro is RenderBox && ro.hasSize && ro.size.height > 8) {
        try {
          await Scrollable.ensureVisible(
            step.targetKey!.currentContext!,
            duration: egReduceMotion(context) ? Duration.zero : const Duration(milliseconds: 300),
            curve: Curves.easeOutCubic,
            alignment: .2,
          );
        } catch (_) {}
        await Future<void>.delayed(const Duration(milliseconds: 50));
      }
    }
    if (!mounted) return;
    Rect? r;
    if (step.targetRect != null) {
      r = step.targetRect!();
    } else if (step.targetKey?.currentContext != null) {
      final ro = step.targetKey!.currentContext!.findRenderObject();
      if (ro is RenderBox && ro.hasSize && ro.size.width > 8 && ro.size.height > 8) {
        final pos = ro.localToGlobal(Offset.zero);
        r = (pos & ro.size).inflate(6);
      }
    }
    setState(() {
      _rect = r;
      _measuring = false;
    });
    WidgetsBinding.instance.addPostFrameCallback((_) => _measureCard());
  }

  /// Tinggi kartu mengikuti panjang teks dan ukuran huruf perangkat, jadi diukur agar tidak menutupi sorotan.
  void _measureCard() {
    final h = _cardKey.currentContext?.size?.height;
    if (mounted && h != null && (h - _cardH).abs() > .5) setState(() => _cardH = h);
  }

  void _close() => Navigator.of(context, rootNavigator: true).pop();

  @override
  Widget build(BuildContext context) {
    final step = widget.steps[_index];
    final last = _index == widget.steps.length - 1;
    final mq = MediaQuery.of(context);
    final screen = mq.size;
    final pad = mq.padding;
    final r = _rect;

    // Hitung posisi vertikal (top) yang selalu aman dan tidak pernah melompat antar-null.
    final estCardH = _cardH;
    final minTop = pad.top + 16.0;
    final maxTop = (screen.height - pad.bottom - estCardH - 16.0).clamp(minTop, screen.height);
    double cardTop;
    if (r == null) {
      cardTop = ((screen.height - estCardH) / 2).clamp(minTop, maxTop);
    } else {
      final spaceBelow = screen.height - pad.bottom - r.bottom;
      final spaceAbove = r.top - pad.top;
      if (spaceBelow >= estCardH + 20 || spaceBelow >= spaceAbove) {
        cardTop = (r.bottom + 16).clamp(minTop, maxTop);
      } else {
        cardTop = (r.top - estCardH - 16).clamp(minTop, maxTop);
      }
    }

    return Material(
      type: MaterialType.transparency,
      child: Stack(children: [
        // Lapisan gelap dengan lubang sorotan + ring cahaya emas
        Positioned.fill(
          child: CustomPaint(
            painter: _SpotlightPainter(rect: r, radius: step.radius),
          ),
        ),
        // Kartu tooltip 3D melayang
        AnimatedPositioned(
          duration: egReduceMotion(context) ? Duration.zero : const Duration(milliseconds: 260),
          curve: EgDepth.curve,
          left: 16,
          right: 16,
          top: cardTop,
          child: AnimatedOpacity(
            opacity: _measuring ? .65 : 1,
            duration: const Duration(milliseconds: 140),
            child: Container(
              key: _cardKey,
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(22),
                boxShadow: const [
                  BoxShadow(color: Color(0xFF240D05), offset: Offset(0, 4), blurRadius: 0),
                  ...EgShadow.e3,
                ],
              ),
              child: Container(
                padding: const EdgeInsets.all(EgSpace.s4),
                decoration: BoxDecoration(
                  gradient: EgDepth.raised,
                  borderRadius: BorderRadius.circular(22),
                  border: Border.all(color: EgDepth.specularTop, width: 1.4),
                ),
                child: Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: [
                  Row(children: [
                    Container(
                      width: 38,
                      height: 38,
                      decoration: BoxDecoration(
                        gradient: EgDepth.goldCoin,
                        borderRadius: BorderRadius.circular(12),
                        border: Border.all(color: const Color(0xCCFFF2C2), width: 1.5),
                        boxShadow: EgShadow.glow,
                      ),
                      alignment: Alignment.center,
                      child: EgIcon(step.icon, size: 20, color: EgColors.onAccent),
                    ),
                    const SizedBox(width: EgSpace.s3),
                    Expanded(
                      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                        Text('PANDUAN ${_index + 1} DARI ${widget.steps.length}',
                            style: inter(700, 11, 14, color: EgColors.point, ls: 0.9).copyWith(fontFeatures: tabular)),
                        const SizedBox(height: 1),
                        Text(step.title, style: inter(700, 16, 22, color: EgColors.title)),
                      ]),
                    ),
                    TextButton(
                      onPressed: _close,
                      style: TextButton.styleFrom(
                        foregroundColor: EgColors.text2,
                        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
                        minimumSize: const Size(0, 34),
                      ),
                      child: Text('Lewati', style: inter(600, 13, 16, color: EgColors.text2)),
                    ),
                  ]),
                  const SizedBox(height: EgSpace.s3),
                  Text(step.body, style: inter(400, 13.5, 20, color: EgColors.text2)),
                  const SizedBox(height: EgSpace.s4),
                  Row(children: [
                    // Indikator titik langkah 3D; mengecil bila tombol butuh ruang (huruf besar, layar sempit).
                    Expanded(
                      child: FittedBox(
                        fit: BoxFit.scaleDown,
                        alignment: Alignment.centerLeft,
                        child: Row(mainAxisSize: MainAxisSize.min, children: [
                          for (var k = 0; k < widget.steps.length; k++)
                            AnimatedContainer(
                              duration: const Duration(milliseconds: 200),
                              margin: const EdgeInsets.only(right: 4),
                              width: k == _index ? 16 : 6,
                              height: 6,
                              decoration: BoxDecoration(
                                gradient: k == _index ? EgDepth.primary : null,
                                color: k == _index ? null : EgColors.lineStrong,
                                borderRadius: BorderRadius.circular(4),
                              ),
                            ),
                        ]),
                      ),
                    ),
                    const SizedBox(width: EgSpace.s2),
                    if (_index > 0) ...[
                      EgButton.secondary(
                        'Kembali',
                        medium: true,
                        onPressed: () => _focusStep(_index - 1),
                      ),
                      const SizedBox(width: EgSpace.s2),
                    ],
                    EgButton(
                      last ? 'Selesai' : 'Lanjut',
                      medium: true,
                      onPressed: last ? _close : () => _focusStep(_index + 1),
                    ),
                  ]),
                ]),
              ),
            ),
          ),
        ),
      ]),
    );
  }
}

class _SpotlightPainter extends CustomPainter {
  const _SpotlightPainter({required this.rect, required this.radius});
  final Rect? rect;
  final double radius;

  @override
  void paint(Canvas canvas, Size size) {
    final full = Path()..addRect(Offset.zero & size);
    final scrimPaint = Paint()..color = const Color(0xBD1A0B05);
    if (rect == null) {
      canvas.drawPath(full, scrimPaint);
      return;
    }
    final rr = RRect.fromRectAndRadius(rect!, Radius.circular(radius));
    final hole = Path()..addRRect(rr);
    final masked = Path.combine(PathOperation.difference, full, hole);
    canvas.drawPath(masked, scrimPaint);

    // Cahaya lembut keemasan di sekeliling area sorotan
    final glow = Paint()
      ..color = const Color(0x55FFD27A)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 6
      ..maskFilter = const MaskFilter.blur(BlurStyle.normal, 8);
    canvas.drawRRect(rr, glow);

    final rim = Paint()
      ..color = const Color(0xE6FFD88C)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2;
    canvas.drawRRect(rr, rim);
  }

  @override
  bool shouldRepaint(_SpotlightPainter old) => old.rect != rect || old.radius != radius;
}
