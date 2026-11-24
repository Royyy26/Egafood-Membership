# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 12)
## Hi-Fi Admin A-02: Database Management

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RDB-1 sampai RDB-7
**Dasar:**
- Fondasi desktop ([11](11-phase-2-2-admin-design-system.md)) serta pola A-05, A-03, dan A-04 ([12](12-phase-2-2-hifi-admin-redemption.md), [13](13-phase-2-2-hifi-admin-mapping.md), [14](14-phase-2-2-hifi-admin-do.md)). Semuanya sudah disetujui.
- Wireframe A-02 (Phase 2.1) dan alur onboarding database ([03 §6](03-phase-2-1-ux-foundation.md)).
- Phase 1: discovery lewat `db-list.do` (G-22), alur onboarding database baru (§B5.1), sinkron per database dan isolasi kegagalan (§B5.3, Rule 25), TD-25 (poin dijeda sampai produk program dikonfigurasi), validasi V1, penanganan error dan retry, matriks akses, serta edge case EC-P3, EC-P5, EC-P13, dan EC-I3.

**File:** [design/hifi-admin-database.html](../design/hifi-admin-database.html)

---

## 1. Frame (10, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-02.1 | Daftar database | Enam database dari `db-list`: lima aktif, CV EGAFOOD gagal membuka sesi, PT CONTOH BARU baru ditemukan. Strip akun Accurate dengan scope OAuth; filter Semua / Aktif / Bermasalah / Baru ditemukan / Dinonaktifkan |
| A-02.2 | Menu aksi | Menu ⋯ per baris: lihat detail, sinkron ulang rentang tanggal, buka log; aksi yang menghentikan poin dipisah dan menyebut "perlu persetujuan kedua" |
| A-02.3 | Sinkron semua database aktif | Satu job per database dengan tahap masing-masing; toast "Sinkron dimulai untuk 5 database aktif. Setiap database berjalan sendiri." |
| A-02.4 | Sesi database gagal | Panel CV EGAFOOD: kode `SESSION_ERROR`, berhasil terakhir 23 Nov 2026 08.57, riwayat percobaan, percobaan berikutnya, dampak, langkah yang bisa dicoba |
| A-02.5 | Akun Accurate terputus | Pesan tingkat halaman sejak 10.20, tombol "Hubungkan ulang akun", semua aksi sinkron nonaktif |
| A-02.6 | Aktifkan database baru (tahap 1) | Dialog PT CONTOH BARU: jadwal sinkron, tanggal awal dokumen, catatan bahwa poin tetap dijeda (TD-25), "Ajukan aktivasi" |
| A-02.7 | Database aktif, poin dijeda (tahap 2) | Panel daftar persiapan: sinkron aktif, customer dan item tersinkron, produk program dan tanggal mulai belum; "Aktifkan perhitungan poin" nonaktif dengan "Lengkapi 2 langkah lagi" |
| A-02.8 | Sinkron ulang rentang tanggal | Backfill PT EGA MULTI CIPTA 1–31 Okt: jenis dokumen, alasan wajib, penjelasan aman diulang (EC-P5), persetujuan kedua |
| A-02.9 | Nonaktifkan integrasi | PT EGA NUSANTARA BERSATU: dampak dengan angka (37 DO, 1.284.500 poin tertunda ditahan, V1), alasan wajib, persetujuan kedua |
| A-02.10 | Kosong | Belum ada akun Accurate; ajakan "Hubungkan akun Accurate" |

Tidak digambar: memuat (pola sama dengan A-05.11), halaman Koneksi akun (A-26), Log & error sinkron (A-27/A-28), layar persetujuan (A-29), dan `DISCOVERY_MISSING` / `LICENSE_EXPIRED` (polanya sama dengan A-02.4; teksnya ada di §3 butir 6).

---

## 2. Data contoh dan koreksi terhadap wireframe

### 2.1 Koreksi terhadap wireframe A-02

| Butir | Wireframe | Hi-fi | Alasan |
|---|---|---|---|
| Urutan aktivasi | Satu dialog "Konfigurasi & aktifkan": pilih produk program dan mode aktivasi, baru sinkron | **Dua tahap.** Tahap 1 menyalakan sinkron (poin dijeda). Tahap 2 menyalakan perhitungan poin setelah produk program dan tanggal mulai diisi | Produk program dipilih dari item Accurate, dan item baru tersedia setelah sinkron pertama. Urutan wireframe tidak bisa dijalankan. Dua tahap ini adalah alur Phase 1 §B5.1 dan TD-25, bukan aturan baru |
| Mode aktivasi poin di checklist database | Ada | **Dihapus** dari checklist database | Mode aktivasi diatur per program (Phase 1 §B6.2, OBD-04), bukan per database |
| Kolom status | "Integration Status" dan "Point Processing" terpisah | **Satu kolom Status**: Poin berjalan / Poin dijeda / Belum aktif / Dinonaktifkan | Keduanya menjawab satu pertanyaan bagi admin: apakah database ini menghasilkan poin. Detail kedua status tetap ada di panel |
| Peran di top bar | "Admin Integrasi" | **Super Admin** | Tidak ada role Admin Integrasi di matriks akses Phase 1; Database Management dikelola Super Admin (V E S F) |
| Filter | Tidak ada | Semua 6 / Aktif 5 / Bermasalah 1 / Baru ditemukan 1 / Dinonaktifkan 0 | Jumlah database tidak tetap; admin perlu langsung melihat yang bermasalah |
| Waktu sinkron CV EGAFOOD | Terakhir 09.12, "tertinggal 1j30m" | **Gagal sejak 09.12, berhasil terakhir 08.57** | 09.12 adalah percobaan pertama yang gagal, bukan sinkron terakhir yang berhasil |

### 2.2 Koreksi data contoh di frame yang sudah disetujui (RDB-1)

A-03.9 dan A-04.10 menulis sinkron terakhir CV EGAFOOD yang berhasil sebagai **22 Nov 2026 18.30**. Dengan jadwal 15 menit dan kegagalan pertama 09.12 hari ini, angka itu tidak mungkin. Diubah menjadi **23 Nov 2026 08.57** di:

- [hifi-admin-mapping.html](../design/hifi-admin-mapping.html) A-03.9: kepala kolom Accurate ("data 23 Nov 08.57"), banner, dan status suspend ("per 23 Nov 08.57").
- [hifi-admin-do.html](../design/hifi-admin-do.html) A-04.10: banner.

Hanya angka yang berubah; tata letak dan teks lain tetap. Sama dengan cara koreksi RB-2 dan RD-1.

---

## 3. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Nama database dan Database ID diambil dari `db-list`; tidak ada nama perusahaan atau jumlah database di kode | Aturan proyek. Database baru muncul otomatis sebagai "Baru ditemukan" (G-22) |
| 2 | Strip akun menampilkan scope OAuth (`customer_view`, `delivery_order_view`, `sales_invoice_view`, `sales_return_view`, `item_view`) | Admin bisa melihat bahwa sistem hanya membaca data Accurate. Daftar scope mengikuti Phase 1; nama scope persisnya dicek di POC |
| 3 | Kolom Koneksi memakai titik berwarna **dan** teks; database yang gagal menyebut sejak kapan dan kapan terakhir berhasil | Status tidak hanya dibedakan dengan warna. Admin langsung tahu umur data |
| 4 | Tombol Sinkron di baris; aksi lain di menu ⋯. Aksi yang menghentikan poin atau mengubah banyak data dipisah dengan garis | Aksi harian satu klik; aksi berisiko tidak berdampingan dengan aksi harian |
| 5 | "Sinkron semua" membuat satu job per database; setiap baris menunjukkan tahapnya sendiri. Klik saat job berjalan hanya menampilkan "sedang berjalan" | §B5.3 (fan-out per database), Rule 25 (isolasi kegagalan), EC-P3 |
| 6 | Panel error menjawab tiga hal: apa yang gagal, apa akibatnya, apa yang bisa dilakukan. Pesan asli Accurate hanya di log | Kode error Accurate belum diverifikasi (P-06); menafsirkan pesan yang belum diketahui berisiko salah arah. Teks untuk status lain: `AUTH_ERROR` "Akun Accurate terputus" · `LICENSE_EXPIRED` "Lisensi database habis" · `DISCOVERY_MISSING` "Database tidak lagi ada di akun" |
| 7 | Dampak kegagalan ditulis dengan jaminan yang benar: data tidak hilang, sinkron melanjutkan dari titik terakhir, database lain tetap berjalan, aplikasi member tetap memakai data terakhir | Desain watermark Phase 1, Rule 25, EC-I3. Menenangkan admin tanpa janji yang tidak bisa ditepati |
| 8 | Riwayat percobaan dan waktu percobaan berikutnya ditampilkan | Retry eksponensial dari Phase 1. Jarak antarpercobaan di frame (15, 30, 60 menit) hanya contoh |
| 9 | Akun terputus ditampilkan sebagai pesan halaman, bukan per baris; semua aksi sinkron nonaktif | Satu token untuk semua database; per baris akan menampilkan enam error yang sama. Login ulang dilakukan Super Admin sendiri di halaman Accurate; aplikasi tidak menyimpan kata sandi Accurate |
| 10 | Aktivasi dua tahap; tahap 2 berupa daftar persiapan dengan tombol langsung ke tiap langkah | §B5.1, TD-25. Admin tahu persis apa yang kurang |
| 11 | "Aktifkan perhitungan poin" nonaktif sampai daftar lengkap, dengan teks "Lengkapi 2 langkah lagi" | Tombol nonaktif selalu menyebut alasannya (fondasi admin) |
| 12 | Tanggal awal dokumen dan jadwal sinkron adalah input admin | Tidak ada tanggal atau interval di kode. Tanggal awal terkait OBD-15 |
| 13 | Dialog nonaktifkan menyebut angka nyata: jumlah DO dan poin tertunda yang ditahan | V1: poin tertunda menjadi ON_HOLD, tidak dihapus. Mengikuti rekomendasi OBD-18 (bekukan) yang belum diputuskan |
| 14 | Dialog sinkron ulang menjelaskan bahwa pengulangan aman, dan poin bisa naik atau turun jika DO berubah | EC-P5 dan target-state (TD-07). Admin tidak ragu menjalankan ulang |
| 15 | Aktivasi, nonaktifkan, dan sinkron ulang rentang menampilkan "Diteruskan ke Super Admin lain untuk disetujui" | Usulan wireframe; perlu keputusan (RDB-2) |

CSS: komponen halaman ini (strip akun, kolom koneksi, indikator berjalan, daftar persiapan, daftar dampak) masih di halaman dengan awalan `b-`. Tidak ada token atau ikon baru.

---

## 4. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar bingkai | Tidak ada di 10 frame (dicek otomatis). Diperbaiki saat cek: baris tabel 50 px karena chip dua baris (status jadi satu chip); "PT TEPUNG JAGUNG NOMOR SATU" terpecah; tabel melebar 20 px, dan 90 px saat panel terbuka (kolom Customer, DO, dan aksi disembunyikan saat panel terbuka); isi panel error 50 px terlalu tinggi |
| Tinggi baris | Semua baris tabel 48 px (40 px di tabel ringkas) |
| Dialog | Semua dialog muat di layar 800 px tanpa gulir |
| Kontras teks | Teks aktif terendah 4,92 (keterangan frame). Tombol nonaktif 3,17; dikecualikan dari syarat kontras WCAG, dan alasannya tertulis di dekat tombol |
| Ukuran huruf | Tidak ada teks kalimat di bawah 12 px. 10–11 px hanya angka badge |
| Pembaca layar | Tombol ikon berlabel ("Menu lain PT …"); indikator berjalan punya teks; daftar persiapan berlabel (Selesai / Belum) |

Belum diuji: navigasi keyboard nyata, mode gelap, zoom 200%.

---

## 5. Hal yang perlu keputusan

| # | Butir | Usulan (semua disetujui 23 Nov 2026) |
|---|---|---|
| RDB-1 | Koreksi data contoh A-03.9 dan A-04.10 (§2.2) | Setujui sebagai koreksi data contoh; tata letak tidak berubah |
| RDB-2 | Maker-checker untuk aktivasi database, nonaktifkan integrasi, dan sinkron ulang rentang tanggal | Wireframe meminta persetujuan kedua. Daftar maker-checker Phase 1 tidak memuat ketiganya. Usulan: **ya untuk ketiganya**, karena semuanya bisa mengubah atau menahan poin banyak member sekaligus. Akibat: perlu minimal dua akun Super Admin. **Keputusan bisnis.** Disetujui; dicatat di [03 §12](03-phase-2-1-ux-foundation.md) |
| RDB-3 | Sinkron per database saat akun Accurate terputus | Nonaktif dengan alasan, karena pasti gagal. Alternatif: tetap aktif dan gagal dengan pesan |
| RDB-4 | Siapa boleh menekan Sinkron | Mengikuti matriks Phase 1: Super Admin dan Finance (S). Membership Admin dan Manajemen hanya melihat; tombol tidak ditampilkan untuk mereka |
| RDB-5 | Tampilan poin "ditahan" (ON_HOLD) di aplikasi member saat database dinonaktifkan | Belum ada di hi-fi mobile. Usulan: poin tertunda dari database itu tetap terlihat dengan label "Ditahan sementara" dan penjelasan singkat, tanpa nama database. Disetujui; frame tambahan di M-13/M-14 dicatat di [03 §12](03-phase-2-1-ux-foundation.md). Terkait OBD-18 |
| RDB-6 | Database yang hilang dari `db-list` (`DISCOVERY_MISSING`) | Tidak dihapus dari daftar; berstatus bermasalah dengan data historis tetap tersimpan (G-22) |
| RDB-7 | Teks baru | "Database Accurate" · "Akun Accurate terhubung" · "Kelola koneksi" · "Sinkron semua database aktif" · "Setiap database berjalan sendiri" · "Sesi gagal dibuka" · "Gagal sejak …" · "berhasil terakhir …" · "Lihat error" · "Muat ulang sesi" · "Hubungkan ulang akun" · "Poin berjalan" · "Poin dijeda" · "Baru ditemukan" · "Aktifkan sinkron …?" · "Ambil dokumen sejak" · "Ajukan aktivasi" · "Aktifkan perhitungan poin" · "Lengkapi 2 langkah lagi" · "Sinkron ulang …" · "Ajukan sinkron ulang" · "Nonaktifkan …?" · "Ajukan penonaktifan" · "Diteruskan ke Super Admin lain untuk disetujui" · "Hubungkan akun Accurate" |

Bergantung keputusan atau verifikasi lain:
- **OBD-15** (tanggal mulai program dan backfill): "1 Nov 2026" di A-02.6 adalah contoh.
- **OBD-18** (nasib poin tertunda dari database yang dinonaktifkan): desain mengikuti rekomendasi ON_HOLD.
- **OBD-04** (mode aktivasi per program): tidak ditampilkan di halaman ini.
- **P-06** (kode error dan rate limit Accurate): teks panel error memakai status internal, bukan pesan Accurate.
- **P-07** (umur `session` dari `open-db`): tombol "Muat ulang sesi" mengasumsikan sesi bisa dibuka ulang tanpa login ulang (Phase 1: `db-refresh-session` / `open-db`). Perlu dibuktikan di POC.
- **Nama scope OAuth**: dari Phase 1; dicek di POC.
- Layar terkait: Koneksi akun (A-26), Log & error sinkron (A-27, A-28), Approval (A-29).

---

## 6. Persetujuan (23 Nov 2026: butir 1–3 disetujui)

1. Sepuluh frame hi-fi A-02.
2. Koreksi terhadap wireframe (§2.1) dan koreksi data contoh di A-03.9 dan A-04.10 (§2.2).
3. Usulan RDB-1 sampai RDB-7. RDB-2 adalah keputusan bisnis.

## 7. Langkah berikutnya (setelah disetujui)

Hi-fi **A-01 Overview Dashboard**. Sebelum mulai, perlu daftar KPI yang dipakai manajemen. Usulan daftar akan diajukan dulu untuk dipilih, bukan langsung dikunci di desain.
