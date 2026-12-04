# EGAFOOD MEMBERSHIP — AUDIT ALUR DAN RENCANA REDESIGN

**Tanggal:** 2 Desember 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 2 Desember 2026 ("Ya, mulai"): F-4, F-5, F-6, F-9 lalu R-1; redesign R-1–R-5 selesai dan disetujui 2 Des 2026

## 1. Temuan alur (urut prioritas)

| # | Prioritas | Temuan | Usulan |
|---|---|---|---|
| F-1 | Tinggi | Program bisa diatur aktivasi **Manual**, tetapi tidak ada aksi validasi (A-16, L-6). Poin DO program itu tertahan Pending selamanya. | Putuskan L-6 lalu bangun aksi Validasi. Sebelum itu, pilihan Manual diberi peringatan atau dikunci. |
| F-2 | Tinggi | Push tidak pernah sampai ke HP: aplikasi tidak mendaftarkan token push (`setPushToken` tidak dipakai, belum ada Firebase). Member hanya tahu kabar saat membuka aplikasi. | Pasang Firebase Messaging. Perlu proyek Firebase Egafood dan izin menambah paket. |
| F-3 | Tinggi (rilis) | Hapus akun dari aplikasi belum ada (L-10). Google Play mewajibkan ini untuk aplikasi yang membuat akun. Endpoint `/account/deactivate` baru ada di kontrak. | Putuskan aturan L-10 lalu bangun alurnya. |
| F-4 | Sedang | Admin mencabut mapping, poin dibatalkan karena retur, atau adjustment DO: member tidak menerima notifikasi apa pun. | Tambah tiga jenis notifikasi member. |
| F-5 | Sedang | Menu "Verifikasi member" muncul dengan izin `members:approve` saja, tetapi halamannya juga butuh `members:view`, jadi admin melihat "tidak punya akses". Izin `members:approve` juga tidak dipakai aksi apa pun, karena verifikasi terjadi lewat persetujuan mapping. Menu ini duplikat dari Verifikasi mapping. | Gabungkan ke Verifikasi mapping. Daftar member tetap punya tab "Menunggu verifikasi". |
| F-6 | Sedang | Konfigurasi program tersebar di tiga menu (Aturan poin, Produk program, Pengaturan poin). | Satukan menjadi satu menu "Program poin" dengan tiga tab. |
| F-7 | Sedang | Aksi yang belum dibangun: L-4 status/kategori member, L-5 adjustment umum/bonus, L-7 penyelesaian konflik, L-8 hubungkan customer langsung, I4b-1 DO lepas setelah mapping dicabut. | Perlu keputusan aturan, satu per satu. |
| F-8 | Rendah | Tujuh izin ekspor ada di katalog tanpa fitur: member, ledger, DO, mapping, redemption, log sinkron, audit. | Bangun bila diperlukan, atau keluarkan dari katalog. |
| F-9 | Rendah | Tombol yang nonaktif (mis. Sinkron saat akun terputus) tidak menjelaskan sebabnya. | Tambahkan keterangan pada tombol itu. |

**Sudah baik:** data scope admin, maker-checker, audit log, poin di ledger, siklus redemption beserta notifikasinya, dan mode demo tanpa 2FA (hanya berlaku di development dan loopback).

## 2. UI/UX: masalah utama

- **Admin tidak punya lapisan komponen.** Ada 17 prefiks CSS per layar, 363 `style={{}}` inline, dan 68 warna hex di TSX. Akibatnya setiap layar terasa sedikit berbeda.
- **Teks admin terlalu kecil:** mayoritas 12–13 px.
- **Mobile tanpa skala tipe:** 158 panggilan `inter()`/`mont()` dengan sekitar 20 kombinasi ukuran.
- **Hierarki lemah:** latar, kartu, dan garis sama-sama krem. Kartu dipakai di hampir semua tempat.

## 3. Rencana redesign (bertahap, tiap tahap disetujui)

1. **R-1:** design system v2 dan hi-fi beberapa layar kunci.
   - Warna brand kemasan tetap dipakai, tetapi perannya diatur ulang: permukaan netral hangat, cokelat hanya untuk navigasi dan aksi utama, oranye khusus poin.
   - Skala tipe baru (isi admin 14 px).
   - Kartu hanya untuk objek yang bisa ditindaklanjuti.
2. **R-2:** komponen admin (PageHeader, DataTable, FilterBar, StatusChip, Drawer, Dialog, Form, KPI) dan shell.
3. **R-3:** migrasi layar admin per kelompok menu.
4. **R-4:** fondasi dan layar mobile.
5. **R-5:** cek aksesibilitas dan responsif.

Business logic, API, dan struktur data tidak berubah.

**Catatan:** database demo lokal terhapus oleh pembersihan folder sementara, jadi perlu dibangun ulang sebelum cek visual.

## 4. Yang diajukan

Perbaikan alur F-4, F-5, F-6, F-9 (tanpa keputusan bisnis baru), lalu R-1. F-1, F-2, F-3, F-7 menunggu keputusan atau akses dari Egafood.

## 5. Hasil perbaikan alur (2 Des 2026)

- **F-4:** notifikasi member baru `CUSTOMER_LINK_UNLINKED`, `POINTS_REDUCED` / `POINTS_CANCELLED` (retur atau perubahan DO, pemilik sama), `POINTS_ADJUSTED` (adjustment DO disetujui). Event outbox: `customer_link.unlinked`, `points.reduced`, `points.adjusted`. Aplikasi menampilkan ikon/nada untuk jenis baru.
- **F-5:** menu Verifikasi member dihapus; Member menjadi menu langsung; `/member/verifikasi` dialihkan ke tab "Menunggu verifikasi" dengan tautan ke Verifikasi mapping.
- **F-6:** menu "Program poin" (`/poin/program`) dengan tab Aturan poin, Produk program, Pengaturan poin sesuai izin; rute lama tetap.
- **F-9:** tombol nonaktif (aktivasi/sinkron database, keputusan mapping, ekspor laporan kosong) diberi keterangan.
- Uji: `go test -p 1 ./...` lulus (tambahan cek event di uji mapping dan adjustment), `tsc` + `npm run build` lulus, `flutter analyze` bersih, `flutter test` lulus. Belum dicek di browser (data demo lokal perlu dibangun ulang).

## 6. R-1 Design system v2 (disetujui 2 Des 2026)

Hi-fi: [design/hifi-v2-design-system.html](../design/hifi-v2-design-system.html). Isinya token warna, tipe, aturan pakai, pola daftar dan rekaman admin, serta Beranda dan Detail transaksi mobile.

| # | Keputusan |
|---|---|
| RD-1 | Warna kemasan tetap. Permukaan, garis, dan teks memakai netral hangat. Cokelat untuk navigasi dan aksi utama, oranye khusus angka poin, jagung hanya aksen kecil. Ada nada status kelima, Info (biru), untuk keadaan "diproses". |
| RD-2 | Satu keluarga huruf, Inter, dengan angka tabular. Montserrat dilepas di admin dan mobile, jadi tidak ada font baru yang diunduh. Isi admin minimal 14 px. |
| RD-3 | Struktur memakai garis 1px, tanpa kartu di dalam kartu. Bayangan hanya untuk menu, dialog, dan sheet. Radius 6–8 px di admin, 12–16 px di mobile. |
| RD-4 | Sidebar admin dikelompokkan dengan judul Operasional, Program, dan Pengaturan. Isi menu tidak berubah. |
| RD-5 | Admin dibangun dari komponen bersama (PageHeader, Tabs, FilterBar, DataTable, StatusChip, Facts, Panel, Dialog, Drawer), tanpa gaya inline atau hex di layar. Mobile memakai skala tipe tetap. |

Catatan: pratinjau file lokal belum memuat font Inter, jadi teks tampil dengan font sistem.

## 6a. Hasil R-2 (2 Des 2026)

- `design/egafood-v2.css` (disalin ke admin lewat `sync:design`) menimpa token dan gaya dasar `a-*`: netral hangat, Inter saja, isi 14 px, garis 1px, nada Info biru. Kelas dan struktur layar tidak berubah.
- Montserrat dilepas dari admin. Sidebar diberi judul Operasional, Program, Pengaturan.
- Komponen bersama baru `admin/src/components/ui.tsx`: PageHeader, StatusChip, Facts, Callout, Section, EmptyState. Dipakai layar mulai R-3.
- Cek: `check:design`, `tsc`, `npm run build` lulus. Di browser: Overview, Member, Program poin, Pengguna, Audit log tampil benar.
- Sisa untuk R-3: label KPI Overview masih huruf kapital, tab Program poin masih di atas judul, gaya inline dan hex di layar belum dimigrasi.

## 6b. Hasil R-3 (2 Des 2026)

- `egafood-v2.css` kini dimuat paling akhir, jadi gaya per layar di `app.css` tidak lagi menimpa v2 (mis. ikon menu aktif).
- `app.css`: warna hex diganti token (grafik dan blok kode punya token sendiri), teks sekunder 12 px jadi 13 px, label huruf kapital (KPI Overview, grup laporan, izin) jadi huruf biasa.
- Style inline di layar turun dari 363 ke 183. Jarak dan tipografi memakai kelas utilitas v2 (grid 4 px). Sisanya lebar kolom tabel dan nilai yang dihitung (warna seri grafik, lebar progres); itu tetap inline.
- Tab Program poin pindah ke bawah judul halaman.
- Tidak ada perubahan logika, API, atau data. Cek: `tsc`, `check:design`, `npm run build` lulus. Di browser: Overview, Program poin, Form reward, Database tampil benar (data demo masih kosong).

## 6c. Hasil R-4 (2 Des 2026)

- Token mobile kini dibuat dari `egafood-ui.css` + `egafood-v2.css` (`tool/gen_design.dart`): permukaan netral hangat, tautan cokelat, poin oranye tua, nada Info biru. Variabel khusus admin dilewati.
- Skala tipe tetap Inter: 12/13/14/15/17/20/22/34. Semua `inter()`/`mont()` di layar dipetakan ke skala ini; Montserrat dihapus dari aplikasi (font dan `pubspec.yaml`) dan dari ilustrasi voucher.
- Judul bagian tidak lagi huruf kapital. Kartu memakai garis tanpa bayangan; kartu member di Beranda tanpa bayangan. AlertBox Info memakai nada biru.
- Cek: `flutter analyze` bersih, `flutter test` lulus, `gen_design --check` dan `check:design` lulus. Di browser (build web): Onboarding dan Masuk tampil benar. Layar setelah masuk belum dicek karena database lokal belum punya pengaturan OTP dan data demo.
- `.claude/launch.json` diberi server `member-web` (build/web lewat `tool/serve_web.py`).

## 6d. Hasil R-5 (2 Des 2026)

- **Kontras (WCAG AA 4,5:1):** `--n-500` (angka tab, keterangan kecil, placeholder) digelapkan ke `#73695E`; `--point` memakai `or-700` agar angka poin 14 px terbaca. Pasangan lain lulus (teks sekunder 5,9; info 6,1; status 5,1–5,7). Teks tombol nonaktif tetap rendah (dikecualikan WCAG).
- **Admin pada 1024 px:** 22 halaman dicek otomatis. Tidak ada tombol/tautan tanpa nama, field tanpa label, gambar tanpa alt, atau geser horizontal. Cincin fokus keyboard terlihat; animasi dimatikan saat reduced-motion.
- **Mobile pada 360 px:** Beranda, Transaksi, Reward, Notifikasi, Profil tidak terpotong. Diperbaiki: ikon pintasan Beranda sejajar walau label dua baris; kartu ajakan "Hubungkan akun" memakai pola tugas v2 (terang, garis, tombol cokelat) sehingga hanya kartu poin yang gelap; label huruf kapital (Poin siap ditukar, kategori reward, judul bagian redemption/status) jadi huruf biasa.
- **Belum dicek:** ukuran huruf sistem besar di HP Android (perlu perangkat atau emulator), dan layar yang butuh data DO/program (database Accurate demo belum terhubung).
- Cek: `check:design`, `tsc`, `npm run build`, `gen_design --check`, `flutter analyze`, `flutter test` lulus.

## 6e. Ikon aplikasi (2 Des 2026)

Konsep di [design/logo-konsep.html](../design/logo-konsep.html). **Dipilih: A Jagung Poin** ("A Jagung Poin", 2 Des 2026): tongkol jagung miring dengan kelobot hijau dan percikan poin oranye di latar cokelat tua. Sumber SVG dan generator di `design/app-icon/`; dipakai untuk ikon launcher Android, ikon web aplikasi member, dan favicon admin. Logo korporat tetap dipakai di dalam aplikasi.

## 6f. R-6 Muat dan gerak

Tanpa paket baru; semua gerak berhenti saat "kurangi gerakan" aktif (CSS `prefers-reduced-motion`, Flutter `MediaQuery.disableAnimations`). Logika, API, dan data tidak berubah.

- **Admin:** komponen `SkeletonRows` (baris tabel), `SkeletonCard` (kartu/ringkasan), dan `SkeletonPage` (halaman detail) di `ui.tsx` menggantikan teks "Memuat…". Bentuk menyerupai isi agar tata letak tidak meloncat; `aria-busy` dan label tersembunyi untuk pembaca layar. Teks "Memuat…" di tombol dan pilihan tetap.
- **Mobile:** skeleton di semua daftar (pengganti putaran loading); angka poin di Beranda naik bertahap saat berubah; transisi halaman pudar halus; tanda centang beranimasi dan getar ringan setelah penukaran berhasil; tarik-untuk-muat-ulang di semua daftar.

**Hasil (2 Des 2026):**

- Admin: 30 file layar memakai `SkeletonRows`/`SkeletonCard`/`SkeletonPage`/`SkeletonBlock`; Overview dan detail member/DO/database memakai bentuk halaman (angka kunci + kartu). CSS lama `.m-loading` dan `.o-skel` dihapus.
- Mobile: `EgShimmer` + `SkBox` (kilau sama dengan `.sk`), `LoadingBody` jadi kerangka halaman, `RowSkeleton` dipindah ke `widgets.dart` dan dipakai di leaderboard, penukaran saya, akun terhubung, dan perangkat. `CountUpText` di saldo Beranda (hanya beranimasi saat angka berubah), `EgPopIn` + getar ringan di layar Penukaran diajukan, transisi pudar 300 ms (iOS tetap bawaan agar geser-kembali jalan), `EgPage.onRefresh` dipakai di Saldo poin dan Status penukaran. Putaran loading tersisa hanya di tombol, muat-lebih-banyak, dan layar awal.
- Cek: `tsc`, `check:design`, `npm run build`, `flutter analyze`, `flutter test` (4 tes gerak baru) lulus. Di browser dengan API diperlambat: tabel Member, Overview, Transaksi, grid Reward, Leaderboard tampil sebagai kerangka. Belum dicek di perangkat: getar dan layar Penukaran diajukan (akun demo belum terverifikasi).

## 7. Persetujuan

**Disetujui** 2 Des 2026 ("Ya, mulai"): kerjakan F-4, F-5, F-6, F-9, lalu R-1. F-1, F-2, F-3, F-7 menunggu keputusan atau akses Egafood.

**R-1 disetujui** 2 Des 2026 ("Setujui v2"): RD-1–RD-5 berlaku, lanjut R-2 (komponen admin dan shell).

**R-2 disetujui** 2 Des 2026 ("Yes, start R-3"): lanjut R-3 (migrasi layar admin per kelompok menu).

**R-3 disetujui** 2 Des 2026 ("Yes, start R-4"): lanjut R-4 (mobile v2).

**R-4 disetujui** 2 Des 2026 ("Yes, start R-5"): lanjut R-5 (cek aksesibilitas dan responsif).

**R-5 disetujui** 2 Des 2026 ("Approve R-5"): redesign R-1–R-5 selesai. F-1, F-2, F-3, F-7 tetap menunggu keputusan atau akses Egafood.

**R-6 disetujui** 2 Des 2026 ("Approve R-6"): kerangka muat admin dan mobile, angka saldo naik bertahap, transisi pudar, animasi penukaran berhasil, tarik-untuk-muat-ulang berlaku.

## R-7 Soft depth (3D) aplikasi member — disetujui 2 Des 2026 ("Approve R-7")

Permintaan 2 Des 2026: aplikasi member dibuat "3D" dan lebih ramah. Pilihan pengguna: hanya aplikasi member, gaya soft depth, mockup hi-fi dulu. Acuan: `design/hifi-v3-soft-depth.html` (Beranda, Detail transaksi, Katalog reward, Konfirmasi tukar).

- **SD-1** Warna, huruf, ikon, isi, dan alur v2 tetap. Hanya kedalaman yang berubah.
- **SD-2** Empat tingkat kedalaman dengan bayangan cokelat hangat dan cahaya dari atas: D1 diam, D2 timbul (bisa disentuh), D3 melayang (kartu member dan navigasi bawah), dan cekung (progres, ringkasan angka).
- **SD-3** Tombol utama punya bibir bawah dan turun 2 px saat ditekan (120 ms). Pintasan berupa ubin timbul.
- **SD-4** Kartu member mengilap dan miring maks. 6° mengikuti sentuhan. Mati bila "kurangi gerakan" aktif.
- **SD-5** Navigasi bawah mengambang dengan penanda aktif yang timbul.
- **SD-6** Kontras teks ≥ 4,5:1, area sentuh ≥ 44 dp, tanpa objek 3D sungguhan atau blur berat (ringan di Android kelas bawah).
- **SD-7** Di Flutter: token D1–D3 dan cekung menjadi `EgShadow`. Surface, tombol, kartu member, dan navigasi bawah memakai token tersebut.

### Hasil R-7 (2 Des 2026) — disetujui ("Approve R-7")

- Token: `EgShadow` e1–e4 (D1–D4) dan `EgDepth` di `mobile/lib/design/theme.dart`. Kilau atas, bibir tombol, dan cekungan ditiru dengan gradien karena Flutter tidak punya bayangan inset.
- Komponen: `EgButton` (gradien, bibir, turun 2 dp), `EgPressable`, `Surface(raised:)`/`egCard()`, `EgWell`, `EgDepthBar`, `LeadIcon` cekung, simpul timeline, segmen, chip.
- Layar: kartu member (gradien, kilau, miring 6°), tabungan poin, pintasan, target reward, navigasi mengambang, detail transaksi, kartu dan detail reward, lembar tukar.
- Bisnis, data, dan alur tidak berubah. Uji: `flutter analyze` bersih, 14 tes lolos (baru: `test/depth_test.dart`), `gen_design --check` lolos, build web dicek di 360 px.
- Catatan lingkungan: panel browser uji sering berstatus tersembunyi, sehingga muat ulang saat aplikasi kembali dibuka terpicu berulang dan ketukan kadang tidak diproses. Ketukan diverifikasi lewat widget test.
