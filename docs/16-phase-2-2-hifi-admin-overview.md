# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 13)
## Hi-Fi Admin A-01: Overview Dashboard

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RO-1 sampai RO-7
**Dasar:**
- Fondasi desktop ([11](11-phase-2-2-admin-design-system.md)) serta hi-fi A-05, A-03, A-04, dan A-02 ([12](12-phase-2-2-hifi-admin-redemption.md), [13](13-phase-2-2-hifi-admin-mapping.md), [14](14-phase-2-2-hifi-admin-do.md), [15](15-phase-2-2-hifi-admin-database.md)). Semuanya sudah disetujui.
- Wireframe A-01 revisi 2.1b: 14 angka PRD 11.1, 6 grafik, daftar "Perlu tindakan", ringkasan per perusahaan ([03 §5](03-phase-2-1-ux-foundation.md)).
- Phase 1: PRD 12.5 (konsolidasi dan per perusahaan), G-28 (data scope per admin), G-29 (definisi metrik), K-9 (poin ditukar bukan saldo), TD-09 (lot poin), matriks akses, endpoint `GET /admin/dashboard/overview?database_id=&from=&to=`.
- Keputusan Product Owner 23 Nov 2026 sebelum desain dimulai (§3.1).

**File:** [design/hifi-admin-overview.html](../design/hifi-admin-overview.html)

---

## 1. Frame (10, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-01.1 | Konsolidasi | Super Admin, semua perusahaan, 30 hari: pesan kondisi, empat blok angka, grafik Distribusi poin, Perlu tindakan |
| A-01.2 | Ringkasan per perusahaan | Halaman digulir: tabel enam perusahaan dengan koneksi, data sampai, member, DO, poin terbit, poin tertunda |
| A-01.3 | Pilih grafik | Menu enam grafik PRD 11.1, masing-masing dengan keterangan isi |
| A-01.4 | Arahkan ke grafik | Transaksi bulanan, Oktober disorot, tooltip "3.318 DO" |
| A-01.5 | Grafik sebagai tabel | Distribusi poin dalam tabel angka penuh |
| A-01.6 | Pilih periode | Preset (7 hari, 30 hari, bulan ini, bulan lalu, 90 hari) dan rentang tanggal |
| A-01.7 | Satu perusahaan | Super Admin memilih PT EGA MULTI CIPTA; angka, grafik, dan tugas mengikuti cakupan |
| A-01.8 | Admin dengan data scope | Finance (Bayu), terkunci ke PT EGA NUSANTARA BERSATU; tugas hanya milik Finance |
| A-01.9 | Manajemen | Panel kanan menjadi "Antrean tim" (hanya lihat) |
| A-01.10 | Awal program | Database aktif, DO masuk, belum ada member: 1.204 DO menunggu member |

Tidak digambar: memuat ulang (grafik dan angka lama tetap tampil dengan opasitas lebih rendah, tanpa skeleton), empat grafik lain (pola sama dengan dua yang digambar), pesan token Accurate (pola sama dengan pesan sinkron; muncul hanya jika POC membuktikan masa token bisa diketahui).

---

## 2. Koreksi terhadap wireframe A-01

| Butir | Wireframe | Hi-fi | Alasan |
|---|---|---|---|
| Pesan database baru | "Sinkronisasi DO ditahan sampai produk program dikonfigurasi" | "Belum diproses sampai diaktifkan" | Database baru belum sinkron sama sekali sampai diaktifkan; setelah aktif, DO sinkron tetapi poin dijeda (A-02, aktivasi dua tahap) |
| Pesan token Accurate | Tampil di frame utama | Tidak di frame utama | Pada data contoh, akun Accurate sehat (A-02). Kondisi yang sedang terjadi adalah sinkron CV EGAFOOD gagal, jadi pesan itu yang tampil |
| Peran di top bar | "Admin Pusat" | Super Admin | Nama role di matriks akses |
| Member aktif | 1.284 (sama dengan member terhubung) | **1.036** | Definisi baru: ada DO dalam 30 hari (§3.1) |
| Liabilitas Rupiah | Disebut di catatan | Tidak ditampilkan | Keputusan §3.1; nilai Rupiah per poin (OBD-02) belum diputuskan |
| Susunan angka | 13 sel dalam satu strip | Empat blok: Member, Transaksi, Poin, Redemption dan database | Sel sejajar tanpa kelompok sulit dipindai, dan tidak jelas mana angka periode dan mana angka saat ini |
| "DO belum diklaim" | Di Perlu tindakan | Di blok Transaksi | Bukan tugas admin; DO ini menunggu customer mendaftar |
| "Saldo dengan koreksi tertunda" | Di Perlu tindakan | Dihapus | Sudah ditandai di antrean redemption (A-05, penanda risiko); tidak ada aksi terpisah |
| Isi Perlu tindakan | 6 butir | 7 butir, sama dengan badge sidebar: verifikasi member 4, verifikasi mapping 7, konflik 2, redemption 12, approval 3, DO perlu ditinjau 5, error sinkron 3 | Angka di Overview dan di sidebar harus sama |
| Kolom tabel per perusahaan | "Integrasi", "Sinkron terakhir" | "Koneksi", "Data sampai" | Untuk membaca angka yang penting adalah sampai kapan datanya. CV EGAFOOD: 08.57, bukan 09.12 (sama dengan RDB-1) |
| Poin tertunda PT EGA NUSANTARA BERSATU | 17.420.000 | **1.284.500** | Disamakan dengan A-02.9 yang sudah disetujui (37 DO, 1.284.500 poin) |

---

## 3. Definisi angka

### 3.1 Keputusan Product Owner (23 Nov 2026, sebelum desain)

| Butir | Keputusan |
|---|---|
| Member aktif (G-29) | Member terhubung yang punya minimal satu DO yang menghasilkan poin dalam 30 hari terakhir |
| Liabilitas | Ditampilkan dalam poin saja. Nilai Rupiah muncul setelah OBD-02 diputuskan dan diisi di Konfigurasi sistem |
| Isi per role | Angka dan grafik sama untuk semua role. "Perlu tindakan" hanya berisi tugas yang boleh dikerjakan role tersebut |

### 3.2 Definisi setiap angka (usulan untuk backend dan laporan)

| Angka | Definisi | Jenis |
|---|---|---|
| Total member | Akun member terdaftar, dibagi per kategori (Distributor, Agen, Pelanggan) | Saat ini |
| Member aktif | §3.1. Selalu 30 hari terakhir, tidak ikut pemilih periode | Bergulir 30 hari |
| Menunggu verifikasi | Pengajuan verifikasi member yang belum diputuskan | Saat ini |
| Delivery Order | DO dari customer yang terhubung ke member, tanggal DO dalam periode, dengan nilai dihitung > 0 | Periode |
| Nilai dihitung | Jumlah nilai produk program dari DO di atas, setelah diskon dan tanpa pajak (Phase 1 §B7, Contoh 1–3) | Periode |
| DO belum diklaim | DO dari customer yang belum terhubung ke member dan masih dalam masa klaim (OBD-06) | Saat ini |
| Poin diterbitkan | Jumlah entri EARNING mesin poin untuk DO dalam periode, termasuk yang masih tertunda | Periode |
| Ditukar | Poin redemption yang disetujui dalam periode, dikurangi yang dikembalikan | Periode |
| Beredar saat ini | Jumlah saldo siap ditukar semua member saat ini (K-9: bukan akumulasi) | Saat ini |
| Redemption | Jumlah pengajuan redemption dalam periode, semua status | Periode |
| Database aktif | Database berstatus integrasi aktif, dari total database di `db-list` | Saat ini |
| Bermasalah | Database aktif dengan status koneksi selain Terhubung | Saat ini |
| Poin tertunda (per perusahaan) | Jumlah poin PENDING dari DO perusahaan itu | Saat ini |
| Ditukar / Beredar, asal poin (satu perusahaan) | Dihitung dari lot poin (TD-09) yang berasal dari DO perusahaan itu | Periode / saat ini |

### 3.3 Grafik (enam, per bulan, 6 bulan terakhir)

| Grafik | Isi | Bentuk |
|---|---|---|
| Pertumbuhan member | Member baru per bulan, per kategori | Kolom bertumpuk, 3 seri |
| Transaksi bulanan | Jumlah DO (definisi §3.2) | Kolom, 1 seri |
| Penjualan dihitung | Nilai dihitung (definisi §3.2) | Kolom, 1 seri |
| Distribusi poin | Diterbitkan, ditukar, dibatalkan (reversal otomatis) | Kolom berkelompok, 3 seri |
| Tren redemption | Pengajuan per bulan, per status | Kolom bertumpuk |
| Performa perusahaan | Poin terbit 30 hari per perusahaan | Batang horizontal, urut terbesar |

---

## 4. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Urutan: pesan kondisi → angka → grafik → tugas → tabel per perusahaan | Hal yang butuh tindakan dibaca dulu; pesan hanya muncul jika ada kondisinya |
| 2 | Empat blok angka; tiap blok satu angka besar dan dua angka pendukung | 14 angka PRD tetap ada, tetapi mata punya titik masuk per topik |
| 3 | Periode disebut di kepala blok ("Transaksi · 30 hari"); blok tanpa periode berarti angka saat ini | Mencegah salah baca seperti K-9 |
| 4 | Satu layar untuk konsolidasi dan satu perusahaan; cakupan dipilih di top bar dan mengubah semua angka, grafik, tugas, dan badge | PRD 12.5 dan wireframe. Tidak ada nama perusahaan di kode: daftar dari `db-list` |
| 5 | Di cakupan satu perusahaan, blok keempat menjadi status database; jumlah redemption tidak ditampilkan | Satu penukaran bisa memakai poin dari beberapa perusahaan, jadi jumlahnya tidak bisa dibagi |
| 6 | Admin dengan data scope melihat cakupan terkunci, tanpa daftar perusahaan lain | G-28 |
| 7 | "Perlu tindakan" disaring per role dan per data scope; approval yang diajukan sendiri tidak muncul | §3.1, matriks akses, maker ≠ checker |
| 8 | Manajemen melihat "Antrean tim" tanpa tautan aksi | Manajemen hanya punya hak lihat; antrean tetap berguna untuk memantau keterlambatan |
| 9 | Enam grafik lewat satu pemilih, bukan enam panel | Wireframe. Halaman tetap muat satu layar |
| 10 | Grafik selalu per bulan, 6 bulan terakhir; bulan berjalan diberi catatan "s.d. 23" | Tren butuh rentang lebih panjang dari periode angka. Catatan mencegah batang bulan berjalan dibaca sebagai penurunan |
| 11 | Satu sumbu per grafik, kolom maksimal 24 px dengan ujung membulat 4 px, garis bantu tipis | Aturan visualisasi data; data menjadi elemen paling menonjol |
| 12 | Grafik satu seri tanpa kotak keterangan; dua seri atau lebih selalu dengan keterangan | Identitas seri tidak hanya dari warna |
| 13 | Setiap grafik punya tampilan tabel; tooltip hanya tambahan dan juga muncul saat fokus keyboard | Tidak ada angka yang hanya bisa dibaca lewat hover atau warna |
| 14 | Teks label dan angka memakai warna teks, bukan warna seri | Warna seri yang terang tidak terbaca sebagai teks |
| 15 | "Data sampai 23 Nov 2026 10.42" dan "Muat ulang" di kepala halaman; memuat ulang tidak mengosongkan layar | Admin tahu umur angka; layar tidak berkedip |
| 16 | Awal program: pesan menjelaskan kenapa poin 0 meski ada DO, grafik kosong menyebut kapan terisi | Mencegah angka 0 dikira error |

### 4.1 Palet grafik

Warna brand (cokelat tua, oranye) tidak lolos uji untuk seri grafik: cokelat tua terlalu gelap dan kurang warna, oranye terlalu dekat dengan oranye lain. Tiga warna seri baru, dekat dengan nuansa brand, divalidasi dengan skrip uji palet (permukaan putih, semua pasangan):

| Slot | Warna | Dipakai untuk |
|---|---|---|
| `--series-1` | `#A4511E` cokelat bata | Seri utama, Diterbitkan |
| `--series-2` | `#3F7FB8` biru | Ditukar |
| `--series-3` | `#B58A12` kuning tua | Dibatalkan |

Hasil: lightness dan chroma dalam rentang; pemisahan buta warna terburuk ΔE 13,0 (target ≥ 8); penglihatan normal terburuk 15,2 (batas ≥ 15); kontras terhadap putih ≥ 3:1 untuk ketiganya. Ketiganya berbeda dari warna status (hijau, kuning, merah), jadi seri tidak terbaca sebagai status. Usulan: dipindah ke `egafood-admin.css` sebagai token setelah disetujui. Mode gelap belum dirancang.

CSS lain di halaman ini memakai awalan `o-` (blok angka, kartu grafik, tooltip, daftar tugas). Tidak ada ikon baru.

---

## 5. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / bertumpuk | Tidak ada di 10 frame (dicek otomatis). Diperbaiki saat cek: label dan angka di blok angka bertumpuk ("Nilai pembelian dihitung", "Beredar (siap ditukar)"), jadi label dipendekkan dan lebar kolom dibuat tidak sama; baris tabel per perusahaan 50 px; menu pemilih grafik tidak sejajar dengan tombolnya; tooltip menutupi batang yang disorot; grafik satu perusahaan masih memakai angka konsolidasi |
| Tinggi baris | Tabel per perusahaan 48 px; tabel grafik 36 px |
| Kontras teks | Terendah 4,87 (tautan "Muat ulang", sama dengan tautan lain yang sudah disetujui). Teks sumbu grafik memakai warna teks kedua |
| Ukuran huruf | Tidak ada teks kalimat di bawah 12 px; 11 px hanya angka badge |
| Pembaca layar | Grafik `role="img"` dengan label isi, tiap batang punya judul nilai; blok angka berlabel; pesan gagal sinkron `role="alert"`; menu pilihan `menuitemradio` |

Belum diuji: navigasi keyboard nyata, mode gelap, zoom 200%, interaksi tooltip nyata (frame hanya menunjukkan satu keadaan).

---

## 6. Hal yang perlu keputusan

| # | Butir | Usulan (semua disetujui 23 Nov 2026) |
|---|---|---|
| RO-1 | Koreksi terhadap wireframe (§2) | Setujui |
| RO-2 | Definisi angka (§3.2) | Setujui sebagai acuan backend. Dua butir yang paling berpengaruh: DO dihitung hanya yang nilai dihitungnya > 0, dan "Member aktif" selalu 30 hari terakhir |
| RO-3 | Ditukar dan Beredar per perusahaan dihitung dari asal poin | Bergantung pada lot poin (TD-09, masih usulan Phase 1). Jika lot tidak dipakai, kedua angka itu tidak ditampilkan di cakupan satu perusahaan |
| RO-4 | Grafik tetap 6 bulan, tidak ikut pemilih periode | Ya. Alternatif: grafik ikut periode dengan satuan harian atau mingguan |
| RO-5 | "Antrean tim" untuk Manajemen | Ya, hanya lihat. Alternatif: panel disembunyikan untuk Manajemen |
| RO-6 | Tiga warna seri grafik (§4.1) | Setujui sebagai token grafik admin |
| RO-7 | Teks baru | "Data sampai …" · "Muat ulang" · "30 hari terakhir" · "Rentang tanggal…" · "Member aktif" · "Nilai dihitung" · "DO belum diklaim" · "Poin diterbitkan" · "Beredar saat ini" · "Ditukar, asal poin" · "Beredar, asal poin" · "Perlu tindakan" · "Antrean tim" · "hanya lihat" · "lintas perusahaan" · "Ganti grafik" · "Lihat sebagai tabel" · "Lihat sebagai grafik" · "s.d. 23" · "Per perusahaan" · "Data sampai" · "… DO menunggu member." |

Bergantung keputusan atau verifikasi lain:
- **OBD-02** (nilai Rupiah per poin): liabilitas Rupiah ditambahkan setelah diputuskan.
- **OBD-06** (masa klaim): menentukan "DO belum diklaim".
- **OBD-14** (anggaran liabilitas): belum ada indikator batas di Overview.
- **OBD-15** (tanggal mulai program): menentukan bulan pertama grafik.
- **G-29**: "Repeat purchase rate" dan "Customer engagement" masih belum didefinisikan; keduanya untuk menu Laporan, bukan Overview.
- **POC token Accurate**: pesan masa token hanya jika masa token bisa diketahui.
- Data contoh grafik (Juni–November) hanya ilustrasi; tanggal mulai program belum diputuskan.

---

## 7. Persetujuan (23 Nov 2026: butir 1–3 disetujui)

1. Sepuluh frame hi-fi A-01.
2. Koreksi terhadap wireframe (§2) dan definisi angka (§3.2).
3. Usulan RO-1 sampai RO-7.

## 8. Langkah berikutnya (setelah disetujui)

Sesuai rencana yang disetujui: hi-fi admin prioritas selesai (A-05, A-03, A-04, A-02, A-01). Berikutnya **dokumen desain teknis** sebelum coding: arsitektur, skema database, kontrak API admin dan member, adapter Accurate dengan data contoh sampai POC Fase 0, serta urutan implementasi per fase. Tetap tertunda: frame mobile "Ditahan sementara" (RDB-5) dan hi-fi layar admin lain (A-06 sampai A-32), yang bisa dikerjakan bertahap bersamaan dengan coding.
