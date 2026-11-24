# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 2)
## Hi-Fi Arah C "Cokelat Kemasan" dan Fondasi Design System

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI revisi 2 oleh Product Owner (23 Nov 2026)
**Dasar:** OBD-45 diputuskan **C. Cokelat Kemasan**. Masukan berikutnya:
1. Iterasi 1: "UI terlalu dasar dan generik; ikon dan elemen harus lebih detail."
2. Revisi 2: "Tidak ada QR Member karena poin dari DO Accurate; UI/UX dikerjakan secara profesional."

**File:** [design/hifi-cokelat.html](../design/hifi-cokelat.html)

---

## 1. Ringkasan revisi 2

| # | Perubahan | Alasan |
|---|---|---|
| 1 | **QR Member dihapus** dari Beranda (tombol kanan atas dan pintasan), Profil, dan set ikon | Keputusan Product Owner: poin masuk otomatis dari Delivery Order Accurate, tidak ada pemindaian. Dicatat di [03 §12](03-phase-2-1-ux-foundation.md) |
| 2 | Pintasan ke-4 menjadi **Akun pelanggan** | Status keterhubungan No. Pelanggan Accurate per perusahaan menentukan DO mana yang menghasilkan poin, jadi layak diakses cepat |
| 3 | Tombol kanan atas Beranda menjadi **Bantuan** | Satu-satunya aksi global yang belum ada di navigasi bawah |
| 4 | Frame diganti ke **Android 360×800 dp** dengan status bar, navigation bar 80 dp, dan area gestur Android | Aplikasi mobile hanya Android. 360 dp lebih sempit dari 375, jadi tata letak teruji di ukuran yang lebih ketat |
| 5 | **Token semantik** (primary, title, accent, link, ok/wait/err, scrim, dll.) di atas token primitif | Komponen tidak memakai kode warna langsung; jika warna resmi berbeda, cukup ganti nilai primitif |
| 6 | **Ritme spasi 4/8 dp**, tingkatan 8 / 16 / 24, margin layar 16 | Jarak sebelumnya acak (14, 15, 18 px) dan membuat layar terasa tidak rapi |
| 7 | **Ikon 3 ukuran saja** (24 / 20 / 16) dengan ketebalan garis disesuaikan per ukuran; isian lembut (duotone) hanya untuk keadaan aktif | Ukuran ikon sebelumnya campur (13, 16, 18, 20, 24). Disiplin outline vs isian membuat hierarki jelas |
| 8 | **Target sentuh 48×48 dp** untuk semua kontrol, termasuk tombol salin dan tombol teks | Standar Android; sebelumnya beberapa tombol 32–42 px |
| 9 | **State lengkap**: tekan (lapisan 10% tanpa menggeser layout), fokus (cincin oranye 3 px), nonaktif, memuat | Sebelumnya hanya tampilan diam |
| 10 | **Aksesibilitas**: label pada setiap tombol ikon, ikon dekoratif disembunyikan dari pembaca layar, timeline punya label tersembunyi (Selesai / Sedang berjalan / Belum), chip terpilih memakai ikon centang | Status tidak bergantung pada warna saja |
| 11 | Teks terkecil 11 sp (hanya label kapital), teks isi minimal 12 sp | Sebelumnya ada teks 10–10,5 px |
| 12 | Switch nonaktif memakai garis tepi gelap (kontras 6,0) | Track krem sebelumnya hampir tidak terlihat (1,3:1) |
| 13 | Flag "Bisa ditukar" di katalog dihapus | Dengan saldo 885.000 hampir semua reward bisa ditukar, jadi flag itu tidak memberi informasi. Yang ditandai hanya pengecualian |
| 14 | Baris transaksi: chip status pindah ke bawah nama perusahaan, tanggal di bawah jumlah poin | Nama perusahaan (sumber database) tidak terpotong di layar 360 dp |
| 15 | Judul app bar rata kiri | Konvensi Android (Material 3) |
| 16 | **Layar baru: M-17 Konfirmasi Penukaran** (bottom sheet) dan **M-23 Profil** | Melengkapi alur tukar poin dan menunjukkan Profil tanpa QR |

Struktur informasi, urutan, dan angka tetap dari wireframe Phase 2.1 yang disetujui. Dua contoh data baru untuk mengisi layar: transaksi kedua di Beranda (DO-2026-00198, PT EGA MULTI CIPTA, +120.500, siap ditukar; *diganti DO-2026-00125 +1.000.000 agar saldo bisa direkonsiliasi, lihat [08](08-phase-2-2-hifi-beranda-transaksi.md) §3, disetujui 23 Nov 2026*) dan "Kurang 2.615.000" pada kulkas (3.500.000 − 885.000).

---

## 2. Layar

| Kode | Layar | Catatan |
|---|---|---|
| M-10b | Beranda | Kartu member: saldo, tertunda, akan kedaluwarsa (satu tombol ke Riwayat poin), pita kategori + ID. Pintasan: Transaksi, Riwayat poin, Tukar poin, Akun pelanggan |
| M-13 | Detail Transaksi (tertunda) | Ringkasan + nomor DO yang bisa disalin, timeline 4 tahap, struk perhitungan (Contoh 2 Phase 1), tombol bantuan di bawah |
| M-15 | Katalog Reward | Tab Katalog / Penukaran saya, chip kategori, switch "Poin saya cukup", urutkan, grid 2 kolom dengan status terjangkau/belum |
| M-17 | Konfirmasi Penukaran | Bottom sheet di atas Detail Reward, scrim 56%. Hitungan 885.000 − 250.000 = 635.000, alamat kirim, penjelasan potong-dan-kembalikan (TD-13), tombol "Tukar 250.000 poin" |
| M-23 | Profil | Identitas (tanpa QR), ID member bisa disalin, akun pelanggan terhubung per perusahaan, menu (setiap item sekali), Keluar terpisah |

---

## 3. Token warna

### Primitif
| Token | Hex |
|---|---|
| brown-950 / 900 / 800 / 700 / 600 | `#2A0F05` / `#3A160A` / `#4A1D0D` / `#5A2410` / `#6E3118` |
| orange-500 / 600 / 700 / 100 | `#E77C16` / `#C9650C` / `#B54A0A` / `#FDE6CC` |
| corn-300 / 400 / 100 | `#FFD27A` / `#FEB453` / `#FFF1D2` |
| cream-0 / 50 / 100 / 200 / 300 / 400 | `#FFFFFF` / `#FFFBF5` / `#FBF4E9` / `#F4E6D2` / `#EAD6BA` / `#D9BF9D` |
| ink / ink-2 / ink-3 | `#24170F` / `#6B5A4E` / `#9C8B7E` |
| green / amber / red (+ latar) | `#1A733B` (`#E3F1E7`) / `#8A5300` (`#FFF0D4`) / `#B3261E` (`#FCE8E6`) |

### Semantik (dipakai komponen)
| Token | Nilai | Pemakaian |
|---|---|---|
| `primary` / `on-primary` | brown-700 / putih | Kartu member, tombol utama, chip terpilih |
| `title` | brown-900 | Judul layar dan bagian |
| `accent` / `on-accent` | orange-500 / brown-950 | Pita kartu, banner, koin poin |
| `link` | orange-700 | Tombol teks dan tautan |
| `bg` / `surface` / `surface-tint` | cream-100 / putih / cream-200 | Latar, kartu, bidang lembut |
| `text` / `text-2` / `icon-muted` | ink / ink-2 / ink-3 | Teks isi / sekunder / ikon dekoratif |
| `ok` / `wait` / `err` | green / amber / red | Siap & terhubung / tertunda / error |
| `scrim` | rgba(36,23,15,.56) | Di belakang sheet dan dialog |

Semua kode warna masih **PERLU VERIFIKASI** dengan tim brand.

### Uji kontras (WCAG 2.1 AA: teks 4,5:1, non-teks 3:1)
| Pasangan | Rasio |
|---|---|
| Putih di brown-700 | 12,39 |
| corn-300 di brown-700 | 8,71 |
| `#F3D3B2` (nama brand di kartu) di brown-700 | 8,72 |
| `#E8C4A0` (label kartu) di brown-700 | 7,57 |
| brown-950 di orange-500 (pita) | 6,24 |
| brown-900 di orange-500 (teks banner) | 5,61 |
| ink-2 di putih / di cream-100 | 6,57 / 6,01 |
| orange-700 di putih / di cream-100 | 5,32 / 4,87 |
| Tertunda / Siap / Error di latar chip | 5,63 / 5,06 / 5,55 |
| Putih di merah (badge notifikasi) | 6,54 |
| Isi progres orange-600 terhadap track cream-200 (non-teks) | 3,20 |
| Garis switch nonaktif ink-2 di cream-100 (non-teks) | 6,01 |
| ink-3 di putih | 3,28: hanya ikon dekoratif |
| Putih di orange-500 | 2,88: **dilarang** |

---

## 4. Fondasi

| Aspek | Aturan |
|---|---|
| Spasi | 4, 8, 12, 16, 20, 24, 32 dp. Dalam grup 8, antar-komponen 16, antar-bagian 24. Margin layar 16 |
| Radius | 8 chip kecil · 12 tile/lead · 16 kartu, tombol, input · 20 kartu member, banner · 28 bottom sheet |
| Ikon | 24 navigasi & app bar · 20 daftar & tombol · 16 chip & teks. Grid 24, garis 1,75; ketebalan disesuaikan agar tampil ±1,6 px di semua ukuran. Isian lembut hanya untuk keadaan aktif |
| Target sentuh | Minimal 48×48 dp. Ikon kecil (mis. salin 20 dp) diberi area 48 |
| Elevasi | e1 kartu & daftar · e2 struk · e3 kartu member · sheet bayangan ke atas. Semua berwarna cokelat |
| Gerak | 100 ms untuk state tekan, 200 ms untuk switch dan perubahan kecil, kurva standar Material. Semua animasi mati jika "kurangi gerakan" aktif |
| Komponen Android | Status bar 32, top app bar 64, navigation bar 80 (indikator pill 64×32), area gestur 20, bottom sheet radius 28 dengan handle 32×4 |

## 5. Tipografi

Montserrat (judul dan angka, angka tabular) + Inter (isi). Mengikuti rekomendasi OBD-46 karena belum ada keputusan lain. Ukuran dalam sp agar ikut pengaturan ukuran huruf sistem.

| Gaya | Spesifikasi |
|---|---|
| Display (saldo) | Montserrat 800 · 36/40 |
| Headline (judul tab utama) | Montserrat 700 · 22/28 |
| Judul app bar | Montserrat 700 · 20/28 |
| Title (judul bagian) | Montserrat 700 · 16/22 |
| Body | Inter 400–600 · 14/20 |
| Caption | Inter 500 · 12/16 |
| Overline | Inter 600 · 11/16 · kapital, tracking 0,08 em |

---

## 6. Yang belum diuji atau belum diputuskan

| Butir | Status |
|---|---|
| Ukuran huruf sistem terbesar (200%) dan mode lanskap | Belum diuji; dilakukan di prototipe / Flutter |
| Mode gelap | Belum dirancang. Perlu keputusan apakah masuk rilis 1 (terkait OBD-44) |
| Alamat pengiriman di M-17 | Tombol "Ubah" mengikuti wireframe yang disetujui. Sumber alamat (data Accurate atau diisi member) masih perlu dipastikan di Phase 3 |
| Ilustrasi reward | Gambar sementara. Saat produksi memakai foto produk yang diunggah admin (A-23) |
| Foto kemasan Maizenaku dan logo Egafood | Resolusi rendah (dipotong dari poster, logo 128 px). Dibutuhkan file resmi |
| Kode warna | Perkiraan dari poster dan situs |

---

## 7. Persetujuan (23 Nov 2026: ketiga butir disetujui)

1. Penghapusan QR Member dan penggantinya (pintasan Akun pelanggan, tombol Bantuan di Beranda).
2. Gaya visual revisi 2 pada lima layar ini sebagai acuan untuk layar mobile lain.
3. Fondasi design system di bagian 3–5 (token, spasi, ikon, tipografi).

## 8. Langkah berikutnya (setelah disetujui)

1. Component library lengkap: dialog, toast, empty state, skeleton loading, error/offline.
2. Terapkan ke seluruh layar mobile M-01–M-29.
3. Turunkan gaya ke web admin (tabel padat, sidebar, panel detail) dengan token yang sama.
