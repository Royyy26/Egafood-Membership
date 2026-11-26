// Format tampilan berbahasa Indonesia (tanggal "23 Nov 2026, 10.12", nomor HP "+62 812-3456-4567").
const _bulan = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];

String two(int n) => n.toString().padLeft(2, '0');

/// Tanggal dan jam waktu lokal perangkat.
String fmtDateTime(DateTime t) {
  final l = t.toLocal();
  return '${l.day} ${_bulan[l.month - 1]} ${l.year}, ${two(l.hour)}.${two(l.minute)}';
}

/// "0:42", "14:59", atau "1:02:03" untuk hitung mundur.
String fmtCountdown(Duration d) {
  final s = d.inSeconds < 0 ? 0 : d.inSeconds;
  final h = s ~/ 3600, m = (s % 3600) ~/ 60, r = s % 60;
  return h > 0 ? '$h:${two(m)}:${two(r)}' : '$m:${two(r)}';
}

/// Angka lokal setelah +62 (tanpa 0/62 di depan), hanya digit.
String nationalDigits(String input) {
  var d = input.replaceAll(RegExp(r'\D'), '');
  if (d.startsWith('62')) d = d.substring(2);
  if (d.startsWith('0')) d = d.substring(1);
  return d;
}

/// +62 812-3456-4567 dari +6281234564567.
String fmtPhone(String e164) {
  if (!e164.startsWith('+62')) return e164;
  final d = e164.substring(3);
  if (d.length < 7) return e164;
  final a = d.substring(0, 3), b = d.substring(3, 7), c = d.substring(7);
  return '+62 $a-$b${c.isEmpty ? '' : '-$c'}';
}

/// Untuk teks berjalan: spasi dan tanda hubung tidak boleh dipotong ke baris baru.
String noBreak(String s) => s.replaceAll(' ', '\u00A0').replaceAll('-', '\u2011');

/// Inisial avatar dari nama (maks. dua huruf).
String initials(String name) {
  final w = name.trim().split(RegExp(r'\s+')).where((s) => s.isNotEmpty).toList();
  if (w.isEmpty) return '?';
  return (w.length == 1 ? w.first.substring(0, w.first.length.clamp(0, 2)) : '${w[0][0]}${w[1][0]}').toUpperCase();
}

/// Salam sesuai jam perangkat.
String greeting(DateTime now) {
  final h = now.hour;
  if (h < 11) return 'Selamat pagi,';
  if (h < 15) return 'Selamat siang,';
  if (h < 18) return 'Selamat sore,';
  return 'Selamat malam,';
}
