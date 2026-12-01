# EGAFOOD MEMBERSHIP & REWARDS — RENCANA I-7
## Laporan admin A-25

**Tanggal:** 30 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 30 November 2026, termasuk I7-1 sampai I7-9

**Dasar:** aturan I6-6 ([03 §12](03-phase-2-1-ux-foundation.md), [41](41-rencana-i6-beranda-notifikasi-overview.md)): A-25 dimulai setelah I-6 dari usulan kontrak. Low-fi A-25 di `wireframes/admin-lowfi-3.html`. Outline kontrak [19 §6](19-phase-3-3-kontrak-api.md): `/admin/reports/{type}`, `/export`, `/admin/exports/{id}`. Izin `reports:view` dan `reports:export` sudah ada di katalog.

## 1. Cakupan

Satu tahap, satu kali lapor:
- **Backend:** endpoint laporan, ekspor di latar belakang (Excel dan PDF), migrasi 0018 untuk daftar ekspor.
- **Admin:** layar A-25 dibangun langsung dari low-fi dan design system admin, tanpa hi-fi terpisah (pola sama dengan A-22/A-23).

Tidak termasuk: Performa campaign (A-24 di luar MVP), liabilitas Rupiah (OBD-02 belum diputuskan), laporan terjadwal lewat email.

## 2. Daftar laporan

Semua laporan bisa dilihat secara konsolidasi atau per perusahaan, mengikuti data scope admin. Semua memakai periode tanggal. Angka dihitung dengan definisi Overview (I6b-1 sampai I6b-3), jadi totalnya sama dengan A-01.

| # | Laporan | Baris | Filter tambahan |
|---|---|---|---|
| 1 | Registrasi member | Per member baru: tanggal daftar, kategori, status akun, jumlah akun pelanggan terhubung | Kategori, status |
| 2 | Pertumbuhan member | Per bulan: member baru per kategori dan total kumulatif | Kategori |
| 3 | Aktivitas customer | Per customer Accurate: jumlah DO dihitung, nilai, poin terbit, DO terakhir, status mapping | Kategori, status mapping |
| 4 | Transaksi DO | Per DO dihitung: nomor, tanggal, customer, nilai dihitung, poin, status poin | Status poin |
| 5 | Penjualan | Per perusahaan per bulan: jumlah DO dan nilai dihitung | — |
| 6 | Performa produk | Per produk program: jumlah, nilai dihitung, jumlah DO, dari revisi DO terakhir | Perusahaan |
| 7 | Distribusi poin | Per perusahaan: DO, nilai dihitung, poin terbit, tertunda, dibatalkan (contoh tabel di low-fi) | Status poin |
| 8 | Penukaran poin | Per redemption: tanggal, member, reward, poin, status | Status |
| 9 | Performa reward | Per reward: jumlah penukaran, poin terpakai, stok sekarang | Kategori reward |
| 10 | Liabilitas poin | Per perusahaan: poin siap ditukar, tertunda, dan jadwal kedaluwarsa 3 bulan ke depan (dalam poin) | — |

## 3. Usulan kontrak

Semua memakai izin `reports:view`, kecuali ekspor yang memakai `reports:export`. Respons berbentuk tabel generik supaya satu layar bisa menampilkan semua laporan.

- `GET /admin/reports`: daftar jenis laporan dan filter yang didukung tiap jenis.
- `GET /admin/reports/{type}?from&to&database_id&…&cursor`: `columns[] {key, label, kind: TEXT|INT|MONEY|DATE|STATUS}`, `rows[]`, `totals`, `next_cursor`. Paging 50 baris per halaman, totals dihitung atas semua baris.
- `POST /admin/reports/{type}/export` `{format: XLSX|PDF, filters}` dengan `Idempotency-Key` → 202 `{export}`.
- `GET /admin/exports`: daftar "Ekspor saya" milik admin yang sedang masuk.
- `GET /admin/exports/{id}`: status ekspor. `GET /admin/exports/{id}/file`: unduh file lewat tautan bertanda tangan berumur pendek, hanya untuk pemilik ekspor.

Migrasi 0018 `report_exports`: pemilik, jenis laporan, format, filter (jsonb), status `QUEUED/RUNNING/DONE/FAILED/EXPIRED`, jumlah baris, kunci file, error, waktu dibuat, selesai, dan kedaluwarsa. Job worker `reports.export` membuat file ke penyimpanan blob yang sudah ada.

## 4. Keputusan yang perlu persetujuan

| # | Keputusan |
|---|---|
| I7-1 | PRD 11.9 menyebut 11 laporan, tetapi daftar lengkapnya tidak ada di repo. Low-fi memuat 10, termasuk Performa campaign. Usulan: Performa campaign ditunda bersama A-24, lalu Liabilitas poin (R-11, OBD-14) ditambahkan. Mohon koreksi bila daftar PRD berbeda |
| I7-2 | A-25 dibangun tanpa hi-fi terpisah, dari low-fi dan design system admin |
| I7-3 | Excel (.xlsx) dan PDF dibuat dengan pustaka standar Go, tanpa paket baru (paket baru perlu diunduh). PDF berupa tabel sederhana dengan font standar PDF. Bila nanti perlu tampilan PDF yang lebih kaya, butuh paket dan izin unduh |
| I7-4 | Semua ekspor berjalan di latar belakang dan muncul di "Ekspor saya". File disimpan sesuai pengaturan baru `reports.export_retention_days` (usulan nilai awal 7), lalu dihapus |
| I7-5 | Batas baris per ekspor diatur lewat pengaturan baru `reports.export_max_rows` (usulan nilai awal 100.000). Ekspor yang melebihi batas ditolak dengan pesan agar periodenya dipersempit |
| I7-6 | Laporan dan ekspor tidak memuat nomor HP atau email, sama dengan HD-10. Nama member dan customer tetap tampil. Setiap ekspor dicatat di audit log beserta filternya. Teks dari Accurate diamankan dari formula injection seperti ekspor belum diklaim |
| I7-7 | Template role tidak diubah. Semua template, termasuk Management, sudah memegang `reports:view` dan `reports:export`. "Read-only" untuk Management (PRD 13.6) berarti tidak mengubah data, dan ekspor tidak mengubah data |
| I7-8 | Penukaran poin dan Performa reward selalu lintas perusahaan, karena reward tidak terikat perusahaan (sama dengan I6b-3). Di cakupan satu perusahaan, kedua laporan menampilkan keterangan itu |
| I7-9 | Laporan 2 dan 5 hanya per bulan; laporan lain berupa daftar baris. Grafik hanya muncul pada laporan per bulan dan Distribusi poin, memakai komponen grafik A-01 |

## 5. Persetujuan

**Disetujui** Product Owner pada 30 November 2026 ("Setujui semua"): cakupan §1, daftar laporan §2, usulan kontrak §3, dan keputusan I7-1 sampai I7-9 sesuai usulan. I7-1 (Performa campaign ditunda, Liabilitas poin ditambah) dan I7-6 (laporan dan ekspor tanpa HP/email, ekspor masuk audit log) dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

## 6. Langkah berikutnya (setelah disetujui)

Membangun I-7 sesuai §1–§4, menguji di DB demo, lalu melapor dengan dokumen implementasi singkat.
