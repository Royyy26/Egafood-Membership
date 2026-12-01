# EGAFOOD MEMBERSHIP & REWARDS — RENCANA I-6
## Beranda, transaksi, notifikasi, profil, dan Overview admin

**Tanggal:** 26 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 26 November 2026, termasuk I6-1 sampai I6-7

**Dasar:** dokumen 17 §12 (I-6: aplikasi member beranda/transaksi/notifikasi/profil, outbox + FCM, Overview A-01, laporan dasar). Hi-fi yang dipakai sudah disetujui 23 Nov 2026: [08](08-phase-2-2-hifi-beranda-transaksi.md) (M-10–M-14), [10](10-phase-2-2-hifi-notifikasi-profil.md) (M-21, M-23, M-25), [16](16-phase-2-2-hifi-admin-overview.md) (A-01). Kontrak semua endpoint sudah ada di `backend/api/openapi.yaml`.

## 1. Pembagian

| Langkah | Isi | Hasil untuk demo |
|---|---|---|
| **I-6a Member** | Backend: `GET /membership/history`, `/membership/network`, `/transactions`, `/transactions/points`, `/transactions/{id}`, 5 operasi `/notifications`, job `outbox.dispatch` (event → kotak notifikasi + push). Aplikasi: navigasi bawah lengkap, M-10 Beranda penuh, M-11 Detail saldo, M-12 Transaksi + M-14 Riwayat poin, M-13 Detail transaksi, M-21 Notifikasi, M-23 Profil + Keluar, M-25 bagian pemberitahuan | Satu demo aplikasi + backend, lalu persetujuan |
| **I-6b Admin** | Backend `GET /admin/dashboard/overview` dan `/admin/dashboard/charts/{chart}` (definisi angka RO-2). Layar A-01 Overview semua frame dokumen 16 | Demo, lalu persetujuan |

Setiap langkah: kode, tes, demo di browser, dokumen hasil singkat.

## 2. Notifikasi dan push

- Event yang sudah ditulis ke `outbox_events` (penukaran diajukan, disetujui/diproses/dikirim/selesai, ditolak, dibatalkan) diubah menjadi notifikasi oleh `outbox.dispatch`.
- Event baru di I-6a: poin siap ditukar (saat DO aktif), poin akan kedaluwarsa (memakai `points.expiry_reminder_days`, tidak dikirim bila kosong), status akun pelanggan (terhubung, ditolak, dokumen diminta).
- Kotak notifikasi selalu menyimpan semua kabar. Pengaturan per jenis (RN-1) hanya mematikan push. Promo mati sejak awal (RN-2), tetapi belum ada pengirim promo (A-24 pasca-MVP).
- Push lewat adapter seperti OTP: `log` (dicatat saja, untuk lokal dan staging) dan `fcm` (FCM HTTP v1). Kredensial akun layanan Firebase dibaca dari konfigurasi, tidak ada di repositori.

## 3. Yang tidak termasuk I-6

- M-22 Detail promo dan A-24 Campaign (pasca-MVP).
- M-23b Data profil (RN-6 menunggu aturan kolom), M-26 Bantuan & FAQ, M-27 Hapus akun (RN-4 masih menunggu legal).
- Notifikasi untuk admin (peringatan Finance, approval). Tetap lewat badge sidebar seperti sekarang.
- A-25 Laporan (lihat I6-6).

## 4. Hal yang perlu keputusan

| # | Usulan |
|---|---|
| I6-1 | I-6 dibagi dua langkah (§1), masing-masing satu demo dan satu persetujuan |
| I6-2 | Push memakai adapter `log` dulu. Adapter `fcm` dibangun dan aktif hanya bila kredensial Firebase diisi. Uji push nyata menunggu proyek Firebase dari Egafood |
| I6-3 | Jenis notifikasi I-6: penukaran, poin siap ditukar, poin akan kedaluwarsa, status akun pelanggan (§2) |
| I6-4 | Judul dan isi notifikasi ditulis sebagai teks aplikasi per jenis (panduan microcopy 03 §7). Angka dan nama diambil dari data |
| I6-5 | Navigasi bawah lima tab sesuai hi-fi: Beranda, Transaksi, Reward, Notifikasi, Profil (melengkapi I5-9) |
| I6-6 | A-25 Laporan (11 laporan, ekspor Excel/PDF) belum punya hi-fi maupun kontrak, jadi tidak masuk I-6. "Laporan dasar" di I-6 dipenuhi oleh A-01: angka, enam grafik, dan "Tampilkan sebagai tabel". A-25 dibuat sebagai tahap sendiri setelah I-6, mulai dari usulan kontrak |
| I6-7 | Pengaturan M-25 di I-6 hanya bagian pemberitahuan. Keamanan (PIN, perangkat), ganti nomor HP, dan hapus akun menyusul |

## 5. Risiko

- Push nyata tidak bisa diuji tanpa proyek Firebase (I6-2). Di web, push tidak diuji. Izin pemberitahuan Android diuji saat build Android.
- Angka Overview bergantung pada data contoh `fixture`. Kebenaran terhadap data Accurate nyata baru teruji di I-7.

## 6. Persetujuan

**Disetujui** Product Owner pada 26 November 2026 ("Setujui semua"): pembagian, cakupan notifikasi, batas tahap, dan I6-1 sampai I6-7 sesuai usulan. I6-5 dan I6-6 dicatat di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan: pembagian I-6 (§1), cakupan notifikasi (§2), batas tahap (§3), dan I6-1 sampai I6-7.

## 7. Langkah berikutnya (setelah disetujui)

Mulai I-6a.
