# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-7
## Laporan admin A-25

**Tanggal:** 30 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 30 November 2026, termasuk I7b-1 sampai I7b-6

**Dasar:** rencana I-7 ([44](44-rencana-i7-laporan.md), I7-1–I7-9). Kontrak `backend/api/openapi.yaml` ditambah tag `admin-reports`. Migrasi 0018 `report_exports`.

## 1. Yang dibangun

**Backend** (`internal/dashboard`):
- `GET /admin/reports` (definisi 10 laporan: kolom, filter, grafik) dan `GET /admin/reports/{type}` (50 baris per halaman dengan cursor, total atas semua baris, data scope dan cakupan top bar). Izin `reports:view`.
- `POST /admin/reports/{type}/export` (Idempotency-Key, XLSX/PDF, 202), `GET /admin/exports`, `GET /admin/exports/{id}`, `GET /admin/exports/{id}/file`. Izin `reports:export`. Ekspor dan unduhan masuk audit log.
- Job `reports.export` (tanpa ulang otomatis) dan job berkala `reports.export_cleanup` tiap jam (file kedaluwarsa dihapus, status `EXPIRED`).
- Pengaturan baru wajib: `reports.export_retention_days` dan `reports.export_max_rows` (tanpa nilai → 409 `SETTING_REQUIRED`).
- Excel dan PDF dibuat dengan pustaka standar Go. Excel: angka tetap numerik, format ribuan dan tanggal, header dibekukan. PDF: A4 lanskap, total, nomor halaman.

**Admin:** layar `/laporan` (menu Laporan): daftar laporan per kelompok, periode (preset Overview dan rentang tanggal), filter, grafik, tabel dengan baris total, "Muat lebih banyak", tombol Ekspor Excel/PDF, dan kartu "Ekspor saya" (status dipantau sampai selesai, tombol Unduh). Unduhan lewat route `/api/export/laporan/{id}` (asal sama dan token CSRF).

## 2. Keputusan yang perlu persetujuan

| # | Keputusan |
|---|---|
| I7b-1 | Unduhan file tidak memakai tautan bertanda tangan (rencana §3), tetapi dialirkan backend setelah cek pemilik, status, dan masa simpan, lewat route BFF. Alasan: file tidak pernah punya URL yang bisa dibagikan, dan setiap unduhan tercatat di audit log |
| I7b-2 | Performa produk dihitung setelah retur, sama dengan mesin poin: nilai dan jumlah per produk dikurangi retur item tersebut. Ditemukan saat demo: tanpa ini totalnya Rp285.000 lebih besar dari Penjualan. Kolom Jumlah tidak dijumlah di baris total karena satuan bisa berbeda |
| I7b-3 | Filter "Status poin" dan "Perusahaan" tidak dibuat di Performa produk dan Distribusi poin: perusahaan dipilih lewat cakupan top bar, dan status poin tidak bermakna per produk/perusahaan |
| I7b-4 | Performa reward menghitung penukaran yang tidak ditolak atau dibatalkan |
| I7b-5 | Liabilitas poin: lot tanpa perusahaan asal (penyesuaian manual) tampil sebagai baris "Tanpa perusahaan asal", hanya di konsolidasi tanpa data scope. Laporan ini juga punya grafik saldo per perusahaan (tambahan dari I7-9) |
| I7b-6 | Teks dari Accurate di Excel disimpan sebagai teks biasa (inline string), jadi tidak pernah dijalankan sebagai rumus |

## 3. Pemeriksaan

- Uji Go `TestReports`, `TestExports`, `TestRenderFormat` lulus; `go test -p 1 ./...` lulus; `points` dan `transactions` sekali gagal karena data uji acak bertabrakan di DB uji bersama, lalu lulus dua kali berturut-turut. Admin: `tsc --noEmit` bersih, `npm run build` lulus.
- API di DB `egafood_ui` (Super Admin): 10 laporan merespons. Total nilai dihitung sama di Aktivitas customer, Transaksi DO, Penjualan, Performa produk, dan Distribusi poin (Rp11.548.602,16; 1.154.860 poin). Filter tidak dikenal → 422.
- Ekspor Penjualan (XLSX), Liabilitas poin (PDF), Transaksi DO (PDF): kunci idempotensi sama mengembalikan ekspor yang sama, ketiganya selesai, file valid, tanpa HP/email.
- Browser (1280 px, Super Admin): Registrasi member dan Penjualan tampil dengan baris total, "Ekspor saya" menampilkan tiga ekspor siap diunduh. Grafik tidak muncul karena data demo hanya satu bulan (grafik butuh minimal dua bulan).
- Belum dicek: akun admin dengan data scope terbatas di browser, data lebih dari satu bulan, tombol Unduh di browser (unduhan sudah diuji lewat API).

## 4. Persetujuan

**Disetujui** Product Owner pada 30 November 2026 ("Setujui semua"): hasil I-7 dan keputusan I7b-1 sampai I7b-6 sesuai usulan. I7b-2 (Performa produk setelah retur) dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md). Tahap I-7 selesai.

Yang diajukan: hasil I-7 (§1) dan keputusan I7b-1 sampai I7b-6 (§2).

## 4a. Tambahan setelah persetujuan: pagination (30 Nov 2026)

**Dikonfirmasi** Product Owner pada 30 November 2026 ("Sudah sesuai").

Atas permintaan Product Owner, "Muat lebih banyak" di tabel laporan diganti pagination bernomor (komponen `a-pg` design system: ‹ 1 2 3 … ›). `GET /admin/reports/{type}` menerima `page` dan `page_size` (bawaan 50, maksimal 100; konvensi dokumen 19 §2) dan mengembalikan `page` serta `page_size`; `cursor` lama tetap diterima. Ganti laporan, periode, filter, atau cakupan → kembali ke halaman 1. Baris total tetap dihitung dari semua baris. Grafik tampil bila semua baris muat di satu halaman.

Pemeriksaan: uji Go `TestReports` (halaman 2 dan 3, `page=0` → 422) lulus; `tsc --noEmit` dan `npm run build` lulus; di browser dengan ukuran halaman sementara 3 baris: Registrasi member 9 baris → 3 halaman, pindah halaman, dan kembali ke halaman 1 saat periode diganti.

## 5. Langkah berikutnya (setelah disetujui)

Tahap I-7 selesai. Tahap berikutnya menunggu "Mulai".
