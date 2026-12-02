// Menerjemahkan design system yang disetujui (folder design/) ke Dart. Satu sumber kebenaran: token dan ikon
// diubah lewat persetujuan desain di design/, lalu file ini dijalankan ulang. Jangan mengubah hasil generate.
//
//   dart run tool/gen_design.dart          tulis ulang lib/design/generated/ dan assets/images/
//   dart run tool/gen_design.dart --check  gagal (kode 1) bila hasil di repo berbeda dari design/
//
// Yang diambil:
//   design/egafood-ui.css   token warna (hex/rgba), spasi (--sN) dan radius (--r-*) dari blok :root
//   design/egafood-v2.css   token v2 (dokumen 47) menimpa nilai di atas; variabel khusus admin (--a-*, --code-*) dilewati
//   design/egafood-icons.js simbol SVG ikon (i-*) dan ilustrasi (ill-*); style CSS diubah menjadi atribut SVG
//   design/assets/          logo dan foto kemasan
import 'dart:io';

final root = Directory.current.path.replaceAll('\\', '/');
final design = '$root/../design';

void main(List<String> args) {
  final checkMode = args.contains('--check');
  final outputs = <String, List<int>>{
    'lib/design/generated/tokens.g.dart': tokens().codeUnits,
    'lib/design/generated/icons.g.dart': icons().codeUnits,
    for (final a in ['egafood-logo.webp', 'maizenaku-box.png'])
      'assets/images/$a': File('$design/assets/$a').readAsBytesSync(),
  };
  var stale = 0;
  outputs.forEach((path, bytes) {
    final f = File('$root/$path');
    final same = f.existsSync() && _eq(f.readAsBytesSync(), bytes);
    if (checkMode) {
      if (!same) {
        stderr.writeln('berbeda dari design/: $path');
        stale++;
      }
      return;
    }
    if (!same) {
      f.parent.createSync(recursive: true);
      f.writeAsBytesSync(bytes);
      stdout.writeln('ditulis: $path');
    }
  });
  if (checkMode && stale > 0) {
    stderr.writeln('Jalankan: dart run tool/gen_design.dart');
    exit(1);
  }
}

bool _eq(List<int> a, List<int> b) {
  if (a.length != b.length) return false;
  for (var i = 0; i < a.length; i++) {
    if (a[i] != b[i]) return false;
  }
  return true;
}

String _camel(String css) {
  final parts = css.split('-').where((p) => p.isNotEmpty).toList();
  return parts.first + parts.skip(1).map((p) => p[0].toUpperCase() + p.substring(1)).join();
}

String tokens() {
  final css = ['egafood-ui.css', 'egafood-v2.css']
      .map((f) => File('$design/$f').readAsStringSync().replaceAll('\r\n', '\n'))
      .join('\n');
  // Semua deklarasi custom property di blok :root (ada lebih dari satu blok).
  final vars = <String, String>{};
  for (final block in RegExp(r':root\{([^}]*)\}').allMatches(css)) {
    final body = block.group(1)!.replaceAll(RegExp(r'/\*.*?\*/', dotAll: true), '');
    for (final m in RegExp(r'--([a-z0-9-]+)\s*:\s*([^;]+);').allMatches(body)) {
      if (m.group(1)!.startsWith('a-') || m.group(1)!.startsWith('code-')) continue;
      vars[m.group(1)!] = m.group(2)!.trim();
    }
  }
  String? resolve(String v, [int depth = 0]) {
    final ref = RegExp(r'^var\(--([a-z0-9-]+)\)$').firstMatch(v);
    if (ref != null && depth < 8) {
      final t = vars[ref.group(1)!];
      return t == null ? null : resolve(t, depth + 1);
    }
    return v;
  }

  String? color(String v) {
    final hex = RegExp(r'^#([0-9A-Fa-f]{6})$').firstMatch(v);
    if (hex != null) return 'Color(0xFF${hex.group(1)!.toUpperCase()})';
    final short = RegExp(r'^#([0-9A-Fa-f]{3})$').firstMatch(v);
    if (short != null) {
      final s = short.group(1)!.split('').map((c) => '$c$c').join().toUpperCase();
      return 'Color(0xFF$s)';
    }
    final rgba = RegExp(r'^rgba\((\d+),\s*(\d+),\s*(\d+),\s*([\d.]+)\)$').firstMatch(v);
    if (rgba != null) {
      final a = (double.parse(rgba.group(4)!) * 255).round().toRadixString(16).padLeft(2, '0').toUpperCase();
      final rgb = [1, 2, 3].map((i) => int.parse(rgba.group(i)!).toRadixString(16).padLeft(2, '0').toUpperCase()).join();
      return 'Color(0x$a$rgb)';
    }
    return null;
  }

  final colors = StringBuffer();
  final space = StringBuffer();
  final radius = StringBuffer();
  vars.forEach((name, raw) {
    final v = resolve(raw);
    if (v == null) return;
    final c = color(v);
    if (c != null) {
      final ref = RegExp(r'^var\(--([a-z0-9-]+)\)$').firstMatch(raw);
      final note = ref != null ? ' // --${ref.group(1)}' : '';
      colors.writeln('  static const ${_camel(name)} = $c;$note');
      return;
    }
    final px = RegExp(r'^(\d+(?:\.\d+)?)px$').firstMatch(v);
    if (px == null) return;
    if (RegExp(r'^s\d+$').hasMatch(name)) space.writeln('  static const double $name = ${px.group(1)};');
    if (name.startsWith('r-')) radius.writeln('  static const double ${_camel(name.substring(2))} = ${px.group(1)};');
  });
  return '''// DIBUAT OTOMATIS oleh tool/gen_design.dart dari design/egafood-ui.css + egafood-v2.css. Jangan diubah langsung.
// ignore_for_file: constant_identifier_names
import 'dart:ui' show Color;

/// Token warna (primitif lalu semantik). Nama sama dengan CSS: --text-2 menjadi text2.
abstract final class EgColors {
$colors}

/// Spasi ritme 4/8 dp (--s1 sampai --s8).
abstract final class EgSpace {
$space}

/// Radius sudut (--r-sm sampai --r-full).
abstract final class EgRadius {
$radius}
''';
}

String icons() {
  final js = File('$design/egafood-icons.js').readAsStringSync().replaceAll('\r\n', '\n');
  final out = StringBuffer();
  final ids = <String>[];
  for (final m in RegExp(r'<symbol id="([^"]+)" viewBox="([^"]+)">(.*?)</symbol>', dotAll: true).allMatches(js)) {
    final id = m.group(1)!;
    if (!(id.startsWith('i-') || id.startsWith('ill-'))) continue;
    var inner = m.group(3)!;
    // style="a:b;c:d" -> a="b" c="d" (flutter_svg tidak membaca var() CSS).
    inner = inner.replaceAllMapped(RegExp(r'style="([^"]*)"'), (s) {
      return s.group(1)!.split(';').where((d) => d.contains(':')).map((d) {
        final i = d.indexOf(':');
        var val = d.substring(i + 1).trim();
        val = val.replaceAll('var(--tint,none)', '{{tint}}').replaceAll('var(--icon-fill,#fff)', '{{fill}}');
        return '${d.substring(0, i).trim()}="$val"';
      }).join(' ');
    });
    final isIcon = id.startsWith('i-');
    final open = isIcon
        ? '<svg xmlns="http://www.w3.org/2000/svg" viewBox="${m.group(2)}" fill="none" stroke="currentColor" '
            'stroke-width="{{sw}}" stroke-linecap="round" stroke-linejoin="round">'
        : '<svg xmlns="http://www.w3.org/2000/svg" viewBox="${m.group(2)}">';
    ids.add(id);
    final svg = '$open$inner</svg>'.replaceAll(r'$', r'\$').replaceAll("'", r"\'");
    out.writeln("  '$id': '$svg',");
  }
  return '''// DIBUAT OTOMATIS oleh tool/gen_design.dart dari design/egafood-icons.js. Jangan diubah langsung.
// Ikon memakai currentColor; {{sw}} = tebal garis, {{tint}} = isian lembut keadaan aktif, {{fill}} = isian roda/lubang.

/// ${ids.length} simbol: ikon (i-*) dan ilustrasi (ill-*).
const egSvg = <String, String>{
$out};
''';
}
