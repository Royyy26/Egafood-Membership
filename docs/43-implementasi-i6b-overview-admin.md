# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-6b
## Overview admin A-01

**Tanggal:** 27 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 30 November 2026, termasuk I6b-1 sampai I6b-10

**Dasar:** rencana I-6 ([41](41-rencana-i6-beranda-notifikasi-overview.md) §1), hi-fi A-01 `design/hifi-admin-overview.html` ([16](16-phase-2-2-hifi-admin-overview.md), RO-1–RO-7, definisi angka RO-2 §3.2), kontrak `backend/api/openapi.yaml` (`adminOverview`, `adminOverviewChart`). Kontrak tidak berubah. Tanpa migrasi.

## 1. Yang dibangun

**Backend** (`internal/dashboard`):
- `GET /admin/dashboard/overview` (izin `dashboard:view`, data scope; `database_id` di luar scope → 404; periode bawaan 30 hari terakhir, maksimal 366 hari).
- `GET /admin/dashboard/charts/{chart}` untuk enam grafik, per bulan, 6 bulan terakhir, bulan berjalan `partial` dengan `through_date`.
- Penghitung antrean milik modul masing-masing (`mapping.PendingQueue`, `rewards.RequestedQueue`, `transactions.OpenReviews`, `integration.OpenSyncErrors`, `admin.ApprovalQueue`). Filternya sama dengan badge sidebar, jadi angka "Perlu tindakan" dan badge selalu sama.

**Admin** (`app/(app)/_overview/OverviewScreen.tsx`, halaman `/`):
- Kepala: "Data sampai … · Muat ulang". Memuat ulang tidak mengosongkan layar.
- Pemilih periode: 7 hari, 30 hari, bulan ini, bulan lalu, 90 hari, rentang tanggal.
- Pesan kondisi: koneksi bermasalah, database belum aktif, DO menunggu member.
- Empat blok angka. Di cakupan satu perusahaan, blok keempat menjadi status database, dan Ditukar/Beredar dihitung menurut asal poin.
- Grafik dengan pemilih, keterangan seri, tooltip saat diarahkan dan saat fokus keyboard, serta tampilan tabel. Pilihan grafik dan tampilan diingat di browser.
- "Perlu tindakan", atau "Antrean tim" (hanya lihat) untuk admin yang hanya punya izin lihat.
- Tabel per perusahaan. Klik baris mengganti cakupan di top bar.
- Admin yang dibatasi ke satu perusahaan otomatis melihat perusahaan itu.
- Palet seri `--series-1..3` dari dokumen 16 §4.1 dipindah ke `app.css`.

## 2. Keputusan yang perlu persetujuan

| # | Keputusan |
|---|---|
| I6b-1 | "DO dihitung" = DO tidak dihapus di Accurate, status proses OK (bukan sedang ditinjau atau diabaikan), nilai dihitung > 0, dan punya accrual milik member yang tidak dibatalkan. "Member aktif" memakai DO yang sama dengan poin > 0 dalam 30 hari terakhir |
| I6b-2 | Total member di konsolidasi tanpa data scope = semua akun yang belum dinonaktifkan. Di cakupan terbatas = member dengan mapping Terhubung ke database dalam cakupan. Menunggu verifikasi: status akun `PENDING_VERIFICATION` (konsolidasi penuh) atau pengajuan mapping yang menunggu di database cakupan |
| I6b-3 | Ditukar = poin penukaran yang disetujui dalam periode dan tidak dikembalikan. Beredar = saldo siap ditukar (konsolidasi penuh) atau sisa lot yang belum kedaluwarsa dari database cakupan (RO-3). Jumlah redemption selalu lintas perusahaan |
| I6b-4 | "Bermasalah" = database aktif yang status A-02-nya Bermasalah, koneksi sesinya tidak Terhubung, akun Accurate tidak terhubung, atau sinkron terakhirnya gagal. Di tabel per perusahaan baris ini tampil `PROBLEM` ("Bermasalah"), jadi kolom Koneksi bisa berbeda dari kolom Status A-02 |
| I6b-5 | "Perlu tindakan" tanpa "Verifikasi member" dan "Konflik mapping": verifikasi member berjalan lewat mapping (I4a-5) dan konflik belum punya antrean. Error sinkron = semua error terbuka (sama dengan badge), bukan "24 jam". Penanda "lewat target" tidak dibangun (target waktu belum ada di konfigurasi). Butir berjumlah 0 tidak ditampilkan |
| I6b-6 | Admin yang punya minimal satu izin aksi hanya melihat tugas yang boleh ia kerjakan. Admin tanpa izin aksi melihat semua antrean yang boleh ia lihat sebagai "Antrean tim", tanpa tautan. Approval untuk admin hanya lihat = semua pengajuan PENDING dalam data scope |
| I6b-7 | Tabel per perusahaan mengikuti kontrak: Koneksi, Data sampai, DO, Nilai dihitung, Poin terbit, Poin tertunda. Kolom "Member terhubung" dari hi-fi tidak ada di kontrak. Nomor Database ID di subjudul juga tidak ditampilkan |
| I6b-8 | Blok Database di cakupan satu perusahaan: Data sampai, Poin tertunda, Koneksi. "Sinkron berikutnya" dan "Jadwal sinkron" tidak ada di kontrak Overview |
| I6b-9 | Grafik Tren redemption dikelompokkan tiga (Berjalan, Selesai, Ditolak atau batal) agar cukup dengan tiga warna seri tervalidasi. Performa perusahaan = total poin terbit 6 bulan per perusahaan (kontrak per bulan), bukan "30 hari". Dibatalkan = entri REVERSAL otomatis menurut bulan pencatatan |
| I6b-10 | `data_as_of` = sinkron berhasil terlama dari database aktif dalam cakupan. Bila belum ada, waktu saat dihitung |

## 3. Pemeriksaan

- `go test -p 1 ./...` lulus. Uji baru: `TestOverview` (angka RO-2, data scope, 404, validasi periode, antrean kerja vs antrean tim, satu perusahaan, member aktif tidak ikut periode) dan `TestCharts`. Uji `transactions` sekali gagal karena tanggal program uji acak bertabrakan di DB uji bersama, lalu lulus tiga kali berturut-turut.
- Admin: `tsc --noEmit` bersih, `npm run build` lulus.
- API di DB `egafood_ui`: jumlah "Perlu tindakan" sama dengan badge sidebar (mapping 1, ditinjau 2, lainnya 0). Jumlah poin terbit per perusahaan sama dengan total konsolidasi. Cakupan satu perusahaan tanpa per_company. Database tak dikenal → 404.
- Demo di browser (1280 px, Super Admin, DB `egafood_ui`):
  - Konsolidasi: pesan koneksi bermasalah dan 3 database belum aktif, empat blok angka, Distribusi poin dengan tooltip, Perlu tindakan sama dengan badge sidebar, tabel enam perusahaan.
  - Pemilih grafik dan Tren redemption bertumpuk dengan keterangan; tampilan tabel.
  - Klik baris perusahaan: cakupan top bar berganti, blok Database, tabel per perusahaan disembunyikan.
  - Periode Bulan lalu: angka periode 0, angka saat ini tetap.
  - Tidak ada teks terpotong. Diperbaiki saat demo: tabel per perusahaan melebar 17 px, jadi periode pindah dari judul kolom ke kepala kartu.
- Catatan: badge sidebar masih dihitung untuk seluruh data scope, belum mengikuti cakupan top bar (sejak I-2). Di cakupan satu perusahaan, badge bisa lebih besar dari "Perlu tindakan".
- Belum dicek: admin Manajemen nyata (tidak ada akun demo), data lebih dari satu bulan (data demo hanya November), mode gelap.

## 4. Persetujuan

**Disetujui** Product Owner pada 30 November 2026 ("Setujui semua"): hasil I-6b dan keputusan I6b-1 sampai I6b-10 sesuai usulan. I6b-1 dan I6b-6 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md). Tahap I-6 selesai.

Yang diajukan: hasil I-6b (§1) dan keputusan I6b-1 sampai I6b-10 (§2).

## 5. Langkah berikutnya (setelah disetujui)

Tahap I-6 selesai. Tahap berikutnya menunggu "Mulai": A-25 Laporan atau layar lain dari daftar Phase 2.
