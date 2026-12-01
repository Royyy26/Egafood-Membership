// Klien API member di-generate dari kontrak backend/api/openapi.yaml (dokumen 17 §4, keputusan I4b-3 dokumen 36).
// Tidak ada model atau endpoint yang ditulis tangan: ubah kontraknya, lalu jalankan ulang.
//
//   dart run tool/gen_api.dart          tulis ulang lib/core/api/generated/
//   dart run tool/gen_api.dart --check  gagal (kode 1) bila hasil di repo berbeda dari kontrak
//
// Cakupan: operasi bertag member-* yang tercantum di [tags], ditambah ErrorEnvelope untuk membaca galat.
// Konstruksi skema yang didukung: object, array, enum string, primitif, $ref, allOf, nullable
// (type: [X, 'null'] atau oneOf dengan null), additionalProperties. Selain itu menjadi Object? dengan komentar.
import 'dart:io';

import 'package:yaml/yaml.dart';

const tags = {'member-auth', 'member-account', 'member-membership', 'member-links', 'member-rewards',
  'member-transactions', 'member-notifications'};
const outDir = 'lib/core/api/generated';

late final Map schemas;
late final Map parameters;
final classes = <String, String>{}; // nama -> kode
final enums = <String, String>{};
final building = <String>{};

void main(List<String> args) {
  final spec = loadYaml(File('../backend/api/openapi.yaml').readAsStringSync()) as Map;
  schemas = (spec['components'] as Map)['schemas'] as Map;
  parameters = (spec['components'] as Map)['parameters'] as Map;

  refType('ErrorEnvelope');
  final api = StringBuffer();
  final paths = spec['paths'] as Map;
  for (final pathEntry in paths.entries) {
    final path = pathEntry.key as String;
    for (final opEntry in (pathEntry.value as Map).entries) {
      final method = opEntry.key as String;
      if (!const {'get', 'post', 'put', 'patch', 'delete'}.contains(method)) continue;
      final op = opEntry.value as Map;
      final opTags = (op['tags'] as List?)?.cast<String>() ?? const [];
      if (!opTags.any(tags.contains)) continue;
      if (op['x-status'] != null) continue; // mis. blocked-RN-6: belum boleh dipakai
      api.write(operation(path, method, op));
    }
  }

  final models = StringBuffer()
    ..writeln(header('Model'))
    ..writeln("// ignore_for_file: constant_identifier_names, prefer_null_aware_operators, unnecessary_cast, use_null_aware_elements\n");
  for (final k in (enums.keys.toList()..sort())) {
    models.writeln(enums[k]);
  }
  for (final k in (classes.keys.toList()..sort())) {
    models.writeln(classes[k]);
  }
  final client = '''${header('Klien')}
// ignore_for_file: unnecessary_cast, use_null_aware_elements
import 'package:dio/dio.dart';

import 'models.g.dart';

/// Operasi member dari openapi.yaml. Permintaan bertanda `extra['auth'] = true` butuh access token member;
/// pemasangan token dan pembaruan sesi dilakukan interceptor di lib/core/api/api_client.dart.
class MemberApi {
  MemberApi(this._dio);
  final Dio _dio;

$api}
''';
  final outputs = {'$outDir/models.g.dart': models.toString(), '$outDir/member_api.g.dart': client};
  final checkMode = args.contains('--check');
  var stale = 0;
  outputs.forEach((p, s) {
    final f = File(p);
    final same = f.existsSync() && f.readAsStringSync() == s;
    if (checkMode) {
      if (!same) {
        stderr.writeln('berbeda dari openapi.yaml: $p');
        stale++;
      }
    } else if (!same) {
      f.parent.createSync(recursive: true);
      f.writeAsStringSync(s);
      stdout.writeln('ditulis: $p');
    }
  });
  if (checkMode && stale > 0) {
    stderr.writeln('Jalankan: dart run tool/gen_api.dart');
    exit(1);
  }
}

String header(String what) => '// DIBUAT OTOMATIS oleh tool/gen_api.dart dari backend/api/openapi.yaml ($what). Jangan diubah langsung.';

// ---------------------------------------------------------------- nama

const reserved = {
  'default', 'in', 'is', 'new', 'class', 'enum', 'extends', 'for', 'if', 'null', 'return', 'switch', 'this', 'true',
  'false', 'var', 'void', 'with', 'final', 'const', 'case', 'do', 'else', 'try', 'catch', 'super', 'values', 'index',
  'hashCode', 'runtimeType', 'toString',
};

String camel(String s) {
  final parts = s.split(RegExp(r'[^A-Za-z0-9]+')).where((p) => p.isNotEmpty).toList();
  if (parts.isEmpty) return 'value';
  final out = parts.first.toLowerCase() + parts.skip(1).map((p) => p[0].toUpperCase() + p.substring(1).toLowerCase()).join();
  return reserved.contains(out) || RegExp(r'^\d').hasMatch(out) ? '${out}Value' : out;
}

String propName(String s) {
  final parts = s.split('_');
  final out = parts.first + parts.skip(1).where((p) => p.isNotEmpty).map((p) => p[0].toUpperCase() + p.substring(1)).join();
  return reserved.contains(out) ? '${out}Value' : out;
}

String pascal(String s) {
  final c = s.split(RegExp(r'[^A-Za-z0-9]+')).where((p) => p.isNotEmpty).map((p) => p[0].toUpperCase() + p.substring(1));
  return c.join();
}

String opName(String operationId) {
  final s = operationId.startsWith('member') ? operationId.substring(6) : operationId;
  return s[0].toLowerCase() + s.substring(1);
}

// ---------------------------------------------------------------- tipe

/// Tipe Dart beserta ekspresi baca (dari JSON) dan tulis (ke JSON).
class T {
  T(this.dart, this.read, this.write, {this.nullable = false});
  final String dart;
  final String Function(String j) read; // j: ekspresi Object? yang tidak null
  final String Function(String v) write; // v: ekspresi bertipe non-null
  final bool nullable;
  T asNullable() => T(dart, read, write, nullable: true);
}

final tString = T('String', (j) => '$j as String', (v) => v);
final tInt = T('int', (j) => '($j as num).toInt()', (v) => v);
final tNum = T('double', (j) => '($j as num).toDouble()', (v) => v);
final tBool = T('bool', (j) => '$j as bool', (v) => v);
final tDateTime = T('DateTime', (j) => 'DateTime.parse($j as String)', (v) => '$v.toUtc().toIso8601String()');
final tAny = T('Object', (j) => j, (v) => v);

T refType(String ref) {
  final name = ref.split('/').last;
  final target = schemas[name] as Map;
  if (isObject(target)) {
    buildClass(name, target);
    return T(name, (j) => '$name.fromJson($j as Map<String, dynamic>)', (v) => '$v.toJson()');
  }
  if (target['enum'] != null && typeName(target) == 'string') {
    buildEnum(name, target['enum'] as List);
    return T(name, (j) => '$name.fromJson($j as String)', (v) => '$v.json');
  }
  return typeOf(target, name);
}

bool isObject(Map s) => s['properties'] != null || s['allOf'] != null || (typeName(s) == 'object' && s['additionalProperties'] == null);

String? typeName(Map s) {
  final t = s['type'];
  if (t is String) return t;
  if (t is List) return t.firstWhere((x) => x != 'null', orElse: () => null) as String?;
  return null;
}

bool nullableSchema(Map s) {
  final t = s['type'];
  if (t is List && t.contains('null')) return true;
  for (final k in ['oneOf', 'anyOf']) {
    final l = s[k] as List?;
    if (l != null && l.any((x) => (x as Map)['type'] == 'null')) return true;
  }
  return false;
}

T typeOf(Map s, String hint) {
  final t = typeOfInner(s, hint);
  return nullableSchema(s) ? t.asNullable() : t;
}

T typeOfInner(Map s, String hint) {
  if (s[r'$ref'] != null) return refType(s[r'$ref'] as String);
  for (final k in ['oneOf', 'anyOf']) {
    final l = (s[k] as List?)?.where((x) => (x as Map)['type'] != 'null').toList();
    if (l != null) {
      if (l.length == 1) return typeOf(l.first as Map, hint);
      return tAny;
    }
  }
  if (s['allOf'] != null) {
    buildClass(hint, s);
    return T(hint, (j) => '$hint.fromJson($j as Map<String, dynamic>)', (v) => '$v.toJson()');
  }
  switch (typeName(s)) {
    case 'string':
      if (s['enum'] != null) {
        buildEnum(hint, s['enum'] as List);
        return T(hint, (j) => '$hint.fromJson($j as String)', (v) => '$v.json');
      }
      return s['format'] == 'date-time' ? tDateTime : tString;
    case 'integer':
      return tInt;
    case 'number':
      return tNum;
    case 'boolean':
      return tBool;
    case 'array':
      final item = typeOf(s['items'] as Map, '${hint}Item');
      final it = item.nullable ? '${item.dart}?' : item.dart;
      final rd = item.nullable ? '(e) => e == null ? null : ${item.read('e')}' : '(e) => ${item.read('e')}';
      final wr = item.nullable ? '(e) => e == null ? null : ${item.write('e')}' : '(e) => ${item.write('e')}';
      return T('List<$it>', (j) => '($j as List).map($rd).toList()', (v) => '$v.map($wr).toList()');
    case 'object':
      final ap = s['additionalProperties'];
      if (s['properties'] == null && ap is Map) {
        final item = typeOf(ap, '${hint}Value');
        return T('Map<String, ${item.dart}>', (j) => '($j as Map).map((k, e) => MapEntry(k as String, ${item.read('e')}))',
            (v) => v);
      }
      if (s['properties'] == null) {
        return T('Map<String, dynamic>', (j) => '($j as Map).cast<String, dynamic>()', (v) => v);
      }
      buildClass(hint, s);
      return T(hint, (j) => '$hint.fromJson($j as Map<String, dynamic>)', (v) => '$v.toJson()');
  }
  return tAny;
}

void buildEnum(String name, List values) {
  if (enums.containsKey(name)) return;
  final vs = values.where((v) => v != null).map((v) => v.toString()).toList();
  final b = StringBuffer()..writeln('enum $name {');
  for (final v in vs) {
    b.writeln("  ${camel(v)}('$v'),");
  }
  b
    ..writeln("  /// Nilai yang belum dikenal aplikasi versi ini.")
    ..writeln("  unknown('');")
    ..writeln()
    ..writeln('  const $name(this.json);')
    ..writeln('  final String json;')
    ..writeln()
    ..writeln('  static $name fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);')
    ..writeln('}');
  enums[name] = b.toString();
}

void buildClass(String name, Map s) {
  if (classes.containsKey(name) || building.contains(name)) return;
  building.add(name);
  // Gabungkan allOf (ref atau inline) menjadi satu daftar properti.
  final props = <String, Map>{};
  final required = <String>{};
  void collect(Map part) {
    if (part[r'$ref'] != null) {
      collect(schemas[(part[r'$ref'] as String).split('/').last] as Map);
      return;
    }
    for (final sub in (part['allOf'] as List? ?? const [])) {
      collect(sub as Map);
    }
    (part['properties'] as Map? ?? const {}).forEach((k, v) => props[k as String] = v as Map);
    required.addAll(((part['required'] as List?) ?? const []).cast<String>());
  }

  collect(s);
  final fields = StringBuffer();
  final ctor = StringBuffer();
  final from = StringBuffer();
  final to = StringBuffer();
  final limits = StringBuffer();
  props.forEach((json, schema) {
    // Batas dari kontrak (maxLength, maximum, maxItems, ...) sebagai konstanta, agar validasi di aplikasi tidak
    // menyalin angka dengan tangan.
    for (final k in const ['minLength', 'maxLength', 'minimum', 'maximum', 'minItems', 'maxItems']) {
      final v = schema[k];
      if (v is num) limits.writeln('  static const ${propName(json)}${k[0].toUpperCase()}${k.substring(1)} = $v;');
    }
    final t = typeOf(schema, '$name${pascal(json)}');
    final f = propName(json);
    final req = required.contains(json);
    final nullable = t.nullable || !req;
    final desc = schema['description'];
    if (desc is String) fields.writeln('  /// ${desc.replaceAll('\n', ' ').trim()}');
    fields.writeln('  final ${t.dart}${nullable ? '?' : ''} $f;');
    ctor.writeln(req ? '    required this.$f,' : '    this.$f,');
    final jv = "j['$json']";
    from.writeln(nullable ? '      $f: $jv == null ? null : ${t.read(jv)},' : '      $f: ${t.read(jv)},');
    if (req) {
      to.writeln(nullable ? "      '$json': $f == null ? null : ${t.write('$f!')}," : "      '$json': ${t.write(f)},");
    } else {
      to.writeln("      if ($f != null) '$json': ${t.write('$f!')},");
    }
  });
  final lim = limits.isEmpty ? '' : '\n$limits';
  final desc = s['description'];
  classes[name] = '''${desc is String ? '/// ${desc.replaceAll('\n', ' ').trim()}\n' : ''}class $name {
  const $name(${props.isEmpty ? '' : '{\n$ctor  }'});

$fields$lim
  factory $name.fromJson(Map<String, dynamic> j) => $name(${props.isEmpty ? '' : '\n$from    '});

  Map<String, dynamic> toJson() => {
$to      };
}
''';
  building.remove(name);
}

// ---------------------------------------------------------------- operasi

String operation(String path, String method, Map op) {
  final id = op['operationId'] as String;
  final name = opName(id);
  final base = pascal(name);
  final params = <Map>[];
  for (final p in (op['parameters'] as List? ?? const [])) {
    final m = p as Map;
    params.add(m[r'$ref'] != null ? parameters[(m[r'$ref'] as String).split('/').last] as Map : m);
  }
  final args = <String>[];
  final named = <String>[];
  final query = StringBuffer();
  final headers = StringBuffer();
  var url = "'$path'";
  for (final p in params) {
    final t = typeOf(p['schema'] as Map, '$base${pascal(p['name'] as String)}');
    final n = propName(p['name'] as String);
    if (p['in'] == 'path') {
      args.add('${t.dart} $n');
      url = url.replaceAll('{${p['name']}}', '\${Uri.encodeComponent($n.toString())}');
    } else if (p['in'] == 'header') {
      // I5-8: header wajib (mis. Idempotency-Key) menjadi parameter bernama; pemanggil menyimpan nilainya
      // agar percobaan ulang memakai nilai yang sama.
      if (p['required'] != true) throw StateError('$id: header opsional ${p['name']} belum didukung generator');
      final h = camel(p['name'] as String);
      named.add('required ${t.dart} $h');
      headers.writeln("        '${p['name']}': ${t.write(h)},");
    } else if (p['in'] == 'query') {
      named.add('${t.dart}? $n');
      query.writeln("        if ($n != null) '${p['name']}': ${t.write(n)},");
    }
  }
  String? bodyExpr;
  final rb = op['requestBody'] as Map?;
  if (rb != null) {
    final schema = ((rb['content'] as Map)['application/json'] as Map)['schema'] as Map;
    final t = typeOf(schema, '${base}Request');
    args.add('${t.dart} body');
    bodyExpr = t.write('body');
  }
  // Respons sukses pertama (2xx). 204 atau tanpa isi = void. Respons berkas (mis. gambar reward) tidak dibuatkan
  // metode: aplikasi memuatnya langsung dari URL.
  T? res;
  for (final e in (op['responses'] as Map).entries) {
    final code = e.key.toString();
    if (!code.startsWith('2')) continue;
    final content = (e.value as Map)['content'] as Map?;
    final json = content?['application/json'] as Map?;
    if (content != null && json == null) return '';
    if (json != null) res = typeOf(json['schema'] as Map, '${base}Response');
    break;
  }
  final auth = (op['security'] as List?)?.isNotEmpty ?? false;
  final ret = res == null ? 'void' : res.dart;
  final sig = [...args, if (named.isNotEmpty || true) '{${[...named, 'CancelToken? cancelToken'].join(', ')}}'].join(', ');
  final summary = (op['summary'] as String?)?.trim() ?? id;
  final b = StringBuffer()
    ..writeln('  /// $summary')
    ..writeln('  ///')
    ..writeln('  /// ${method.toUpperCase()} $path${auth ? ' (token member)' : ''}')
    ..writeln('  Future<$ret> $name($sig) async {')
    ..writeln('    final r = await _dio.request<Object?>(')
    ..writeln('      $url,');
  if (query.isNotEmpty) b.writeln('      queryParameters: {\n$query      },');
  if (bodyExpr != null) b.writeln('      data: $bodyExpr,');
  b
    ..writeln(headers.isEmpty
        ? "      options: Options(method: '${method.toUpperCase()}', extra: {'auth': $auth}),"
        : "      options: Options(method: '${method.toUpperCase()}', extra: {'auth': $auth}, headers: {\n$headers      }),")
    ..writeln('      cancelToken: cancelToken,')
    ..writeln('    );');
  if (res == null) {
    b.writeln('    r.data;');
  } else {
    b.writeln('    return ${res.read('r.data')};');
  }
  b
    ..writeln('  }')
    ..writeln();
  return b.toString();
}
