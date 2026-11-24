# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 4)
## Hi-Fi Kelompok 1: Pendaftaran dan Verifikasi

**Tanggal:** 23 November 2026 · **Status:** Bagian 1 (10 layar utama) DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RG-1, RG-2, RG-4, RG-5; RG-3 masih menunggu jawaban. **Bagian 2 (state wajib, §9–§13) DISETUJUI** 23 Nov 2026, termasuk RG-6, RG-7, RG-9, RG-10, RG-11; RG-8 masih menunggu jawaban
**Dasar:** Hi-fi revisi 2 ([05](05-phase-2-2-hifi-cokelat-kemasan.md)) dan component library ([06](06-phase-2-2-component-library.md)), keduanya disetujui 23 Nov 2026. Isi, urutan, dan teks mengikuti wireframe Phase 2.1 yang disetujui (M-02 sampai M-10a) dan alur [03 §6.1](03-phase-2-1-ux-foundation.md).
**File:** [design/hifi-pendaftaran.html](../design/hifi-pendaftaran.html)

---

## 1. Layar

| Kode | Layar | Isi utama |
|---|---|---|
| M-02 | Onboarding, slide 1 dari 3 | Logo, Lewati, ilustrasi DO menjadi poin, judul, penjelasan 10%, penanda slide, Lanjut |
| M-03 | Masuk atau daftar | Kolom nomor HP dengan prefiks +62 (state fokus), info kanal WhatsApp/SMS, kalimat persetujuan |
| M-04 | Verifikasi OTP, state error | 6 kotak kode merah, pesan "Kode salah. Sisa 3 percobaan.", hitung mundur kirim ulang, Ubah nomor, Kirim lewat SMS |
| M-05 | Pilih kategori (langkah 1 dari 2) | Progres langkah, tiga kartu pilihan Distributor / Agen / Pelanggan |
| M-06 | Lengkapi profil Agen (langkah 2 dari 2) | Empat kolom (satu opsional dengan pencarian), persetujuan S&K, Buat akun |
| M-07 | Hubungkan akun pelanggan | Banner penjelasan asal poin, tiga jalur (HP disarankan), Lanjut / Nanti saja |
| M-08 | Hasil pencarian via HP | Dua akun dari dua perusahaan, nama disamarkan, checkbox per kartu, tombol dengan jumlah akun |
| M-09 | Status pengajuan, menunggu | Ilustrasi menunggu, penjelasan, timeline 3 tahap, Kembali ke Beranda |
| M-10a | Beranda belum terhubung | Kartu aksi "Hubungkan sekarang" di atas saldo nol, reward, dan promo |
| M-10a | Beranda menunggu verifikasi | Kartu aksi berubah menjadi status tanpa tombol |

Di bagian atas halaman ada peta alur yang menunjukkan cabang setelah M-08: terhubung otomatis (ke M-10b), perlu verifikasi (M-09, lalu M-10a menunggu), atau Nanti saja (M-10a).

---

## 2. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | **Ilustrasi onboarding menceritakan asal poin**: kartu Delivery Order → panah → pil "+453.888 poin", dengan kemasan Maizenaku | Sesuai keputusan tanpa QR: poin datang dari DO Accurate. Angka memakai contoh Phase 1 (DO-2026-00231, CV EGAFOOD). Tidak ada aset baru; hanya foto kemasan dan ikon yang sudah ada |
| 2 | **Komponen baru: kartu pilihan** (radio atau checkbox berbentuk kartu) di M-05, M-07, M-08 | Pilihan di layar ini punya deskripsi 1–2 baris; baris `opt` 48 dp di library terlalu sempit. Seluruh kartu bisa ditekan; pilihan aktif ditandai garis tepi 2 px, ikon terisi, dan radio/checkbox, jadi tidak bergantung pada warna saja |
| 3 | Progres "Langkah 1 dari 2" memakai teks di app bar + progress bar linear | Pengguna tahu sisa langkah. Komponen progres linear sudah ada di library |
| 4 | Di M-08, **nama perusahaan tampil sebagai chip** di setiap kartu | Akun dari dua database bisa punya nama toko yang sama setelah disamarkan. Chip membuat sumber database jelas (aturan: setiap transaksi dan akun membawa sumber DB) |
| 5 | Tombol M-08 mengikuti jumlah yang dicentang ("Hubungkan 1 akun", "Hubungkan 2 akun") | Pengguna tahu persis apa yang akan terjadi. Jika tidak ada yang dicentang, tombol nonaktif (teks usulan: lihat RG-4) |
| 6 | Saldo nol di M-10a tampil sebagai kartu putih biasa, bukan kartu member cokelat | Mengikuti wireframe M-10a. Kartu aksi (P2) menjadi satu-satunya elemen menonjol. Kartu member penuh muncul setelah akun terhubung (M-10b) |
| 7 | Header M-10a memakai pola M-10b ("Selamat pagi, Toko Makmur" + Bantuan), bukan "Halo, Toko Makmur / Agen · Member sejak…" dari wireframe | Header Beranda harus sama di kedua varian, mengikuti M-10b yang sudah disetujui |
| 8 | Tombol bawah pada layar autentikasi berada di latar krem (tanpa panel putih); M-06, M-07, M-08 memakai panel putih | Panel putih menandakan isi bisa digulir di bawahnya (formulir dan daftar). Layar pendek tidak perlu pemisah |

---

## 3. Perubahan pada file bersama

| File | Perubahan |
|---|---|
| `egafood-ui.css` | Bagian 9 baru: lockup logo, ilustrasi onboarding, progres langkah, kartu pilihan, prefiks/area kolom teks, teks hukum, baris kirim ulang, ilustrasi menunggu, kartu saldo nol, peta alur |
| `egafood-ui.css` | Judul app bar dibatasi satu baris (elipsis) untuk ukuran huruf besar. Tidak ada judul lain yang terpotong di halaman hi-fi dan library (dicek) |
| `egafood-ui.css` | **Warna placeholder kolom teks** dari `#8F7E71` (3,90:1, di bawah standar) menjadi `#7A6A5E` (5,18:1 di putih). Ikut berlaku di component library |

Tidak ada token warna, ikon, atau ilustrasi baru.

---

## 4. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong atau keluar layar 360 dp | Tidak ada (dicek otomatis di 10 layar). Nomor HP di M-04 dikunci satu baris |
| Kontras teks baru | Lockup "MEMBERSHIP" 4,87 · badge Disarankan 11,79 · teks kartu terpilih 6,37 · progres langkah 6,01 · teks hukum 6,01 / tautan 4,87 · error OTP 5,98 · placeholder 5,18 |
| Target sentuh | Semua tombol, tautan teks (Lewati, Ubah nomor, Kirim lewat SMS), kartu pilihan ≥ 48 dp. Tautan S&K di dalam kalimat mengikuti pola tautan sebaris |
| Pembaca layar | Kartu pilihan memakai `role="radio"`/`"checkbox"` dengan `aria-checked`; kode OTP berlabel "Kode verifikasi, salah"; pesan error `role="alert"`; progres langkah `role="progressbar"`; timeline dengan label tersembunyi |
| Interaksi di halaman | Kartu pilihan bisa diklik; di M-08 jumlah di tombol ikut berubah |

Belum diuji (sama dengan dokumen 05/06): mode gelap, ukuran huruf sistem terbesar, lanskap. Keadaan keyboard terbuka di M-03, M-04, M-06 belum digambar.

---

## 5. State yang belum digambar (dikerjakan di Bagian 2, §9)

Inventaris 03 §4 mewajibkan state berikut. Wireframe 2.1 hanya menggambar satu state per layar, jadi state ini belum punya acuan low-fi:

| Layar | State |
|---|---|
| M-03 | Format nomor salah, akun diblokir |
| M-04 | Kode kedaluwarsa, terkunci setelah 5 percobaan |
| M-06 | Error validasi kolom |
| M-08 | Tidak ditemukan (respons seragam, arahkan ke jalur lain), akun sudah diklaim orang lain / konflik |
| M-09 | Ditolak + alasan, Terhubung + rekap poin yang diklaim (OBD-06) |
| M-07 jalur 2 dan 3 | Layar isi No. Pelanggan dan layar unggah dokumen (belum ada di inventaris 03 §4) |

---

## 6. Hal yang perlu keputusan

| # | Butir | Usulan (RG-1, RG-2, RG-4, RG-5 disetujui 23 Nov 2026) |
|---|---|---|
| RG-1 | Judul app bar M-07 dan M-08 disingkat dari "Hubungkan akun pelanggan" menjadi **"Akun pelanggan"** | Judul lama turun ke dua baris di 360 dp. "Akun pelanggan" sama dengan label pintasan Beranda dan bagian Profil, jadi tetap dikenali |
| RG-2 | Komponen **kartu pilihan** ditambahkan ke component library | Ya, dengan spesifikasi di §2 butir 2 |
| RG-3 | Saat jeda kirim ulang OTP (60 detik) berjalan, apakah "Kirim lewat SMS" ikut menunggu? | **Perlu keputusan tim keamanan/produk.** Wireframe menampilkannya aktif. Jika SMS dihitung sebagai kirim ulang, tombol ikut nonaktif dengan hitung mundur yang sama. Ini menyangkut batas kirim OTP (Phase 1 §B3.2), jadi tidak saya ubah sendiri |
| RG-4 | Teks tombol M-08 saat tidak ada akun yang dicentang | "Pilih akun Anda" (nonaktif) |
| RG-5 | Ilustrasi onboarding memakai angka contoh (DO-2026-00231, +453.888 poin) | Dipakai. Alternatif: tanpa angka, hanya ikon |

Butir terbuka dari dokumen lain yang muncul di layar ini:
- **CL-6** isi kalimat persetujuan S&K (M-03, M-06): masih teks wireframe.
- **OBD-36** "Biasanya selesai dalam 1×24 jam kerja" (M-09).
- **OBD-20** kanal OTP (WhatsApp, SMS).
- **§B12.4 #3** letak No. Pelanggan di cetakan DO/faktur (M-07).
- **OBD-06** claim window, untuk varian Terhubung di M-09.

---

## 7. Persetujuan (23 Nov 2026: butir 1–3 disetujui; RG-3 masih terbuka)

1. Sepuluh layar hi-fi kelompok pendaftaran dan verifikasi.
2. Perubahan pada file bersama (§3), termasuk warna placeholder.
3. Usulan RG-1, RG-2, RG-4, RG-5. RG-3 butuh jawaban terpisah.

## 8. Langkah berikutnya (setelah disetujui)

Usulan: lengkapi state wajib di §5 untuk kelompok ini dulu, karena layar error dan konflik akun termasuk bagian paling berisiko di alur pendaftaran. Setelah itu lanjut ke kelompok **beranda dan transaksi** (M-11, M-12, M-14, sisa state M-10 dan M-13).


---

# BAGIAN 2 · STATE WAJIB (disetujui 23 Nov 2026)

Dikerjakan setelah persetujuan Bagian 1 ("Mulai state pendaftaran"). Layar ada di bagian **C · State wajib** pada [design/hifi-pendaftaran.html](../design/hifi-pendaftaran.html#state). Aturan diambil dari Phase 1 §B3.2 (OTP), §B4.1–B4.3 (mapping), dan panduan microcopy 03 §7.3. Tidak ada wireframe low-fi untuk state ini, jadi semua teks baru berstatus usulan (RG-11).

## 9. Layar state

| Kode | State | Isi | Dasar aturan |
|---|---|---|---|
| M-03 | Format nomor salah | Kolom merah + "Nomor HP belum lengkap" | Teks dari library (disetujui) |
| M-04 | Kode kedaluwarsa | Kotak diredupkan, pesan error, "Kirim ulang kode" aktif, Verifikasi nonaktif | Kode berlaku 5 menit, jeda kirim ulang 60 detik (§B3.2) |
| M-04 | Terkunci | Ilustrasi kunci, penjelasan, hitung mundur, Hubungi bantuan, Gunakan nomor lain | Maks 5 percobaan, lalu kunci sementara (§B3.1–B3.2) |
| M-03 | Akun diblokir | Dialog "Akun tidak dapat digunakan" **setelah OTP benar** | RG-6 |
| M-06 | Error validasi | Kolom wajib kosong + persetujuan belum dicentang, error per kolom | — |
| M-08 | Tidak ditemukan | Ilustrasi pencarian, teks 03 §7.3, dua jalur lain sebagai tombol | Respons seragam, anti-enumerasi (§B4.3 #4) |
| M-07b | Jalur No. Pelanggan | Kolom No. Pelanggan, penjelasan kapan perlu diperiksa admin, Cari akun | Jalur B (§B4.1), auto-link hanya jika HP cocok |
| M-07c | Jalur verifikasi manual | Pilih perusahaan, No. Pelanggan opsional, unggah foto, Kirim pengajuan | Jalur C (§B4.1), selalu manual. RG-9 |
| M-09 | Ditolak | Ilustrasi error, alasan dari admin, timeline dengan langkah gagal, Ajukan ulang | Status REJECTED + alasan (§B4.2) |
| M-09 | Terhubung | Ilustrasi berhasil, rekap "Poin dari transaksi sebelumnya" | Klaim unclaimed + rekap (§B4.2), claim window OBD-06 |

Data contoh tetap dari Phase 1: CUST-00125 di PT EGA MULTI CIPTA, DO-2026-00198 (+120.500). *Rekap di M-09 terhubung diganti menjadi +120.000 Tertunda (Contoh 5 Phase 1), lihat [08](08-phase-2-2-hifi-beranda-transaksi.md) §3, disetujui 23 Nov 2026.*

## 10. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Pola layar status (ilustrasi bulat + judul + penjelasan + aksi) dipakai untuk menunggu, terkunci, tidak ditemukan, ditolak, dan terhubung, dengan warna semantik berbeda (amber, merah, netral, hijau) | Satu pola mudah dikenali. Warna selalu disertai ikon dan judul |
| 2 | Error validasi tampil setelah tombol ditekan, semuanya sekaligus, dan fokus pindah ke error pertama | Tidak menyalahkan pengguna saat masih mengetik; semua yang perlu diperbaiki terlihat dalam satu kali |
| 3 | Layar terkunci menampilkan hitung mundur dan tidak punya tombol "Coba lagi" | Pengguna tahu kapan bisa mencoba lagi; tidak ada tombol yang pasti gagal |
| 4 | Tidak ditemukan langsung menawarkan dua jalur lain sebagai tombol | Pengguna tidak buntu; mengikuti alur §B4.2 (tidak ditemukan → jalur lain) |
| 5 | Pilihan perusahaan saat No. Pelanggan ada di lebih dari satu database memakai pola kartu M-08 | Tidak perlu komponen baru; nama tetap disamarkan |
| 6 | Unggah foto memakai tile 96×112 dengan tombol hapus berarea sentuh 48 dp | Foto terlihat sebelum dikirim; mudah dihapus atau ditambah |

CSS: bagian 10 baru di `egafood-ui.css` (varian warna ilustrasi status, OTP redup, kotak alasan, checkbox error, tile unggah). Tidak ada token, ikon, atau ilustrasi baru.

## 11. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar layar 360 dp | Tidak ada di 10 layar state (dicek otomatis). Nama perusahaan dan nomor HP dikunci satu baris |
| Kontras teks baru | Kotak OTP redup 6,01 · kotak alasan 9,93 · "(contoh)" 5,57 · label foto 17,96 · tile tambah foto 13,83 · ikon kunci 6,54 |
| Pembaca layar | Error memakai `aria-invalid` + `aria-describedby` dan `role="alert"`; dialog `role="alertdialog"`; hitung mundur `role="timer"` tanpa dibacakan tiap detik; langkah gagal di timeline berlabel "Gagal" |

## 12. Hal yang perlu keputusan

| # | Butir | Usulan (RG-6, RG-7, RG-9, RG-10, RG-11 disetujui 23 Nov 2026) |
|---|---|---|
| RG-6 | **Kapan status "akun diblokir" diberitahukan** | Setelah OTP benar, bukan saat nomor diketik. Orang yang hanya tahu nomor tidak bisa mengecek apakah nomor itu terdaftar atau diblokir. Alasan blokir tidak ditampilkan di aplikasi |
| RG-7 | **Konflik akun** (customer sudah diklaim akun lain) dan **HP dipakai banyak pelanggan** (TD-26) tidak punya layar sendiri | Member melihat M-09 "sedang diverifikasi" seperti pengajuan biasa. Aplikasi tidak memberi tahu bahwa akun pelanggan sudah dimiliki orang lain, dan pemilik lama tidak terganggu (§B4.2). Admin menangani di A-10 |
| RG-8 | Durasi kunci setelah 5 kali OTP salah | **Perlu keputusan produk/keamanan.** Layar memakai 15 menit sebagai contoh saja; §B3.2 baru menyebut "kunci sementara" |
| RG-9 | Isi formulir verifikasi manual (M-07c) | Perusahaan wajib (daftar dari database aktif), No. Pelanggan opsional, minimal 1 foto. **Jumlah dan ukuran foto maksimal ditentukan di Phase 3** |
| RG-10 | Kode layar baru **M-07b** (isi No. Pelanggan) dan **M-07c** (verifikasi manual) masuk inventaris 03 §4 | Ya |
| RG-11 | Teks baru (belum ada di wireframe atau panduan microcopy) | "Kode sudah tidak berlaku. Minta kode baru." · "Verifikasi dikunci sementara" + "Kode salah dimasukkan 5 kali. Demi keamanan akun, coba lagi setelah waktu tunggu selesai." · "Akun tidak dapat digunakan" + "Akun dengan nomor ini sedang dinonaktifkan oleh Egafood. Hubungi tim kami untuk informasi lebih lanjut." · "Nama pemilik wajib diisi" · "Centang untuk melanjutkan" · "Akun belum ditemukan" · teks penjelasan M-07b dan M-07c · "Alasan dari tim Egafood" · "Akun pelanggan terhubung" + "Pembelian berikutnya otomatis menjadi poin." |

Masih terbuka dari Bagian 1: **RG-3** (SMS saat jeda kirim ulang). Tombol "Hubungi bantuan" mengarah ke M-26 Bantuan & FAQ (dirancang di 2.3); kanalnya (WhatsApp CS, telepon) belum ditentukan.

## 13. Persetujuan (23 Nov 2026: butir 1–2 disetujui; butir 3 belum dijawab, RG-3 dan RG-8 tetap memakai contoh sebagai penanda)

1. Sepuluh layar state di bagian C.
2. Usulan RG-6, RG-7, RG-9, RG-10, RG-11.
3. Jawaban untuk RG-8 (durasi kunci) dan RG-3 (SMS saat jeda), atau izin memakai contoh sampai Phase 3.

Langkah berikutnya setelah disetujui: kelompok **beranda dan transaksi** (M-11 Detail Saldo, M-12 Transaksi, M-14 Riwayat Poin, sisa state M-10 dan M-13).
