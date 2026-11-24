# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 11)
## Hi-Fi Admin A-04: Detail Delivery Order

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RD-1 sampai RD-7
**Dasar:**
- Fondasi desktop ([11](11-phase-2-2-admin-design-system.md)) serta pola A-05 dan A-03 ([12](12-phase-2-2-hifi-admin-redemption.md), [13](13-phase-2-2-hifi-admin-mapping.md)). Semuanya sudah disetujui.
- Wireframe A-04 (Phase 2.1).
- Aturan Phase 1: urutan validasi V1–V10 (§B6.1), aktivasi (§B6.2), algoritma target-state beserta Contoh 1–3 (§B7), revisi dan retur (Bagian A §2.7), serta matriks akses.
- Hi-fi transaksi aplikasi member ([08](08-phase-2-2-hifi-beranda-transaksi.md)).

**File:** [design/hifi-admin-do.html](../design/hifi-admin-do.html)

---

## 1. Frame (11, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-04.1 | Ringkasan | DO-2026-00231: perhitungan per baris barang, rumus porsi diskon faktur, hasil pemeriksaan V1–V10 dalam satu baris, status poin empat tahap, identitas |
| A-04.2 | Revisi | Daftar revisi dengan target, selisih, entri ledger, dan payload_hash; perbandingan revisi 2 dengan revisi 1 |
| A-04.3 | Hitung ulang (simulasi) | Target hasil simulasi dibandingkan dengan yang sudah diposting; tidak memposting apa pun |
| A-04.4 | Ajukan adjustment | Jenis, jumlah, alasan, penjelasan, pratinjau 453.888 → 408.500, diteruskan ke approver kedua |
| A-04.5 | Data mentah | Payload per revisi, hanya baca, beserta sumber dan hash |
| A-04.6 | Ledger | DO-2026-00098: target dibandingkan dengan isi ledger, lalu empat entri dari EARNING sampai ADJUSTMENT retur |
| A-04.7 | Dokumen terkait | Faktur dan retur dengan pengaruhnya ke poin; perhitungan retur; akibat untuk member |
| A-04.8 | DO dihapus di Accurate | DO-2026-00071: revisi 2 menurunkan target ke 0, lalu REVERSAL −80.000 di bucket Tertunda |
| A-04.9 | Perlu ditinjau | DO-2026-00244: harga kosong (V8), pemeriksaan terbuka, tombol utama Sinkron ulang |
| A-04.10 | Sinkron perusahaan gagal | Pesan gagal sinkron dengan tanggal data terakhir; Sinkron ulang nonaktif |
| A-04.11 | Di luar cakupan data | Admin satu perusahaan; tidak ada data DO yang ditampilkan |

Tidak digambar:
- tab Audit (pola audit log dirancang terpisah);
- daftar Monitoring DO;
- DO yang ditahan karena database nonaktif (V1);
- DO dengan faktur parsial (OBD-29);
- DO belum diklaim (V9, menu Belum diklaim);
- konsumsi lot poin oleh penukaran;
- layar persetujuan adjustment (menu Sistem › Approval);
- memuat.

---

## 2. Data contoh dan koreksi terhadap wireframe

Ketiga DO milik Toko Makmur, dengan angka yang sama persis seperti di aplikasi member:

| DO | Admin | Aplikasi member |
|---|---|---|
| DO-2026-00231 · CV EGAFOOD · 12 Nov | Contoh 2 Phase 1: 453.888 tertunda, faktur INV-2026-01187, jatuh tempo 14 Des | M-13 tertunda, M-14 satu entri +453.888 |
| DO-2026-00098 · PT EGA MULTI CIPTA · 20 Okt | 150.000 siap ditukar 25 Okt, retur RT-2026-0012 −15.000 pada 19 Nov | M-13 dikoreksi, M-14, saldo 900.000 → 885.000 |
| DO-2026-00071 · CV EGAFOOD · 5 Okt | +80.000 tertunda, terhapus di Accurate 7 Okt, REVERSAL −80.000 | M-13 dibatalkan |

| Butir | Wireframe | Hi-fi | Alasan |
|---|---|---|---|
| Revisi 2 DO-2026-00231 | Qty 520 → 500, menghasilkan dua entri (+472.645 dan −18.757) | **Status berubah SENT → INVOICED** karena faktur terbit; selisih 0; tidak ada entri | Riwayat poin member (M-14) yang sudah disetujui hanya punya satu entri +453.888. Wireframe sendiri menyebut revisi 1 hanya ilustrasi. Revisi yang mengubah poin ditunjukkan di A-04.8 |
| Status Accurate | SENT, padahal faktur sudah terbit | INVOICED | Phase 1 §B6.2. Nilai status yang pasti perlu diverifikasi di POC |
| Role di top bar | "Admin Keuangan" | "Finance" | Nama role di matriks akses Phase 1 |
| Kolom "Program" | Kolom terpisah | Keterangan di bawah nama barang | Tabel muat di 1280 px tanpa gulir horizontal |

---

## 3. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Halaman penuh dengan tab, bukan panel | DO adalah entitas besar (fondasi #8). Tab mengikuti wireframe |
| 2 | Nomor DO hanya label. Identitas yang ditampilkan adalah perusahaan + ID internal | Dua database boleh punya nomor DO yang sama (wireframe) |
| 3 | Admin melihat dua desimal dan rumus porsi diskon faktur. Member melihat angka bulat | Finance mencocokkan dengan hitungan manual (parallel run S8). Floor sekali per DO tetap terlihat |
| 4 | Pemeriksaan V1–V10 diringkas jika semuanya lolos dan dibuka otomatis jika ada yang gagal | Ringkasan tetap pendek; masalah langsung terlihat |
| 5 | Status poin memakai empat tahap yang sama dengan timeline member | Admin dan member membaca cerita yang sama saat menangani pertanyaan |
| 6 | Tab Revisi menampilkan target, selisih, dan entri ledger per revisi | Pola target-state (TD-07) terlihat: hanya selisih yang diposting |
| 7 | Tab Ledger diawali ringkasan target dibandingkan dengan isi ledger | Selisih langsung terlihat tanpa menghitung |
| 8 | Entri ledger di halaman DO diurutkan terlama dulu | Terbaca sebagai riwayat satu DO. Menu Ledger poin tetap terbaru dulu |
| 9 | Jenis entri memakai nama sistem (EARNING, ACTIVATION, …) | Finance mencocokkan dengan laporan. Member tetap melihat bahasa sehari-hari |
| 10 | Hitung ulang adalah simulasi. Koreksi manual hanya lewat "Ajukan adjustment" | Wireframe. Tidak ada tombol yang diam-diam memposting |
| 11 | Dialog adjustment mengarahkan ke Accurate jika penyebabnya bisa dicatat di sana. Bucket mengikuti status poin DO | Mencegah adjustment untuk hal yang seharusnya revisi atau retur; admin tidak salah memilih bucket |
| 12 | Data mentah hanya baca dan disimpan per revisi beserta hash | Jejak audit (prinsip 7 Phase 1) |
| 13 | DO berdata tidak lengkap berstatus Perlu ditinjau. Poinnya tidak dibuat 0 dan tidak ditebak | V8 dan R-01. Tombol utama Sinkron ulang setelah DO diperbaiki di Accurate |
| 14 | DO dari database yang sinkronnya gagal menyebut tanggal data yang dipakai. Sinkron ulang per DO nonaktif dengan alasan | Sama dengan A-03.9. Sinkron per DO memakai koneksi yang sama |
| 15 | Akses di luar cakupan tidak menampilkan data apa pun | G-28. Perusahaan, customer, dan angka DO tidak bocor ke admin lain |

CSS: komponen detail entitas masih di halaman ini dengan awalan `d-`:
- kepala kartu, blok perhitungan, ringkasan target dan ledger, tag jenis entri, hash;
- daftar pemeriksaan dua kolom, blok kode, pemilih segmen, pratinjau perubahan.

Usulan: komponen ini dipindah ke `egafood-admin.css` bersama komponen `v-` dari A-03 setelah disetujui, karena A-02 dan Detail member memakai pola yang sama. Tidak ada token, ikon, atau ilustrasi baru.

---

## 4. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / gulir horizontal | Tidak ada di 11 frame (dicek otomatis) |
| Tinggi baris | Tabel biasa 48 px, ringkas 40 px. Diperbaiki saat cek: tabel perhitungan semula ringkas tetapi barisnya punya dua baris teks (44 px), sekarang memakai 48 px |
| Tinggi halaman | Hampir semua frame muat di 800 px. A-04.10 lebih tinggi 42 px karena pesan gagal sinkron (gulir biasa). Diperbaiki saat cek: baris meta di kepala halaman terpecah dua; label "Diubah di Accurate" terpecah; kartu identitas diringkas karena perusahaan dan customer sudah ada di kepala halaman |
| Kontras teks | Terendah 4,87 (tautan kembali, sama dengan A-03). "Siap ditukar" 5,06 · nama member 5,32 · angka negatif 5,61 · "Tertunda" 5,63 · nomor baris kode ±5,5. Semua ≥ 4,5 |
| Ukuran huruf | Tidak ada teks kalimat di bawah 12 px. 11 px hanya angka badge |
| Pembaca layar | Tanda pemeriksaan berlabel (Lolos / Gagal); tab memakai `role="tab"`; pemilih jenis adjustment memakai `role="radiogroup"`; blok kode berlabel; tombol nonaktif menyebut alasan |

Belum diuji: navigasi keyboard nyata, mode gelap, dan zoom 200%.

---

## 5. Hal yang perlu keputusan

| # | Butir | Usulan (semua disetujui 23 Nov 2026) |
|---|---|---|
| RD-1 | Koreksi data contoh revisi DO-2026-00231 (§2) | Disetujui sebagai koreksi data contoh; tata letak tidak berubah |
| RD-2 | Kapan adjustment manual atas DO butuh approver kedua | Wireframe: selalu. Phase 1: hanya di atas ambang (OBD-23). Usulan: **selalu** untuk adjustment yang terikat ke DO, karena menimpa hasil hitung otomatis. Disetujui; dicatat di [03 §12](03-phase-2-1-ux-foundation.md) |
| RD-3 | Adjustment manual dan mesin poin | Adjustment manual **tidak** ikut dihitung sebagai "sudah diposting" saat mesin menghitung selisih revisi (Phase 1 §B7.1). Jika ikut dihitung, revisi DO berikutnya akan membatalkannya diam-diam. Tab Ledger menampilkannya terpisah dari selisih target. Disetujui; dicatat di [03 §12](03-phase-2-1-ux-foundation.md) |
| RD-4 | Adjustment saat DO berstatus Perlu ditinjau | Nonaktif dengan alasan; perbaikan di Accurate dulu |
| RD-5 | Pesan untuk DO di luar cakupan dan DO yang tidak ada | Sama: "DO ini di luar cakupan data Anda", agar tidak bisa dipakai menebak nomor DO perusahaan lain |
| RD-6 | Jejak simulasi | Hanya di audit log (siapa, kapan, DO, hasil); tidak membuat entri ledger |
| RD-7 | Teks baru | "Perhitungan poin" · "Nilai dihitung" · "Porsi diskon faktur" · "× 10%, dibulatkan ke bawah sekali per DO" · "10 dari 10 pemeriksaan lolos" · "Aktif saat faktur lunas" · "Hitung ulang (simulasi)" · "Hasil simulasi …" · "Ledger sudah sesuai. Tidak ada yang perlu diposting." · "Ajukan adjustment" · "Selisih target − ledger" · "Entri ledger tidak pernah diubah atau dihapus" · "DO ini tidak ada lagi di Accurate" · "Periksa ulang di Accurate" · "Harga satuan … kosong di Accurate" · "DO ini di luar cakupan data Anda" |

Bergantung keputusan atau verifikasi lain:
- **OBD-04** (mode aktivasi): "faktur lunas" adalah contoh. Timeline mengikuti mode yang dipilih.
- **OBD-23** (ambang adjustment), terkait RD-2.
- **OBD-31** (nilai retur dari harga neto asli DO) dan **OBD-13** (koreksi setelah poin dipakai).
- **P-01** (nama field `detail.do`): payload di A-04.5 hanya memakai field yang sudah disebut di Phase 1, dan sisanya menunggu POC.
- **P-02 / R-01**: seberapa sering harga DO kosong menentukan beban menu Perlu ditinjau.
- **Deteksi DO terhapus**: perilaku pasti Accurate masih PERLU VERIFIKASI (Phase 1 §2.7).
- **Status INVOICED** di DO: perlu verifikasi POC.

---

## 6. Persetujuan (23 Nov 2026: butir 1–3 disetujui)

1. Sebelas frame hi-fi A-04.
2. Koreksi terhadap wireframe (§2).
3. Usulan RD-1 sampai RD-7. RD-2 adalah keputusan bisnis; RD-3 adalah perubahan rumus teknis.

## 7. Langkah berikutnya (setelah disetujui)

Hi-fi **A-02 Database Management**: daftar database Accurate, status koneksi dan sinkron per database, serta tambah database baru tanpa nama atau jumlah perusahaan di kode.
