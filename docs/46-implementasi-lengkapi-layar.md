# EGAFOOD MEMBERSHIP & REWARDS — PELENGKAP LAYAR
## Semua menu admin dan sisa layar aplikasi member

**Tanggal:** 30 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 30 November 2026, termasuk L-1 sampai L-11

**Dasar:** permintaan Product Owner 30 Nov 2026 ("buatin dulu semuanya untuk versi admin dan mobile", lalu "bangun semua dahulu untuk tampilannya"). Dibangun langsung tanpa hi-fi terpisah, memakai design system yang sudah disetujui. Layar membaca data asli dari database. Aksi yang butuh aturan bisnis baru **tidak** dibangun; layar menuliskannya sebagai "menunggu keputusan" (L-4 sampai L-11).

## 1. Yang dibangun

**Admin, menu Sistem**
- **A-32 Konfigurasi** (`/sistem/konfigurasi`): daftar pengaturan per kelompok, tab "Wajib, belum diisi", ubah nilai dengan validasi tipe dan batas.
- **A-31 Audit log** (`/sistem/audit-log`): filter aksi, jenis data, dan pelaku; detail perubahan sebelum/sesudah.
- **A-30 Pengguna & role** (`/sistem/pengguna`): undang admin, ubah role dan cakupan data, tangguhkan/nonaktifkan, buat ulang undangan; buat dan ubah role. Admin tidak bisa memberi izin yang tidak ia pegang, dan tidak bisa mengubah status atau role dirinya sendiri.

**Admin, menu lain**
- **A-07 Daftar member** (`/member`) dan **detail member** (`/member/{id}`): profil, saldo poin, Customer ID per perusahaan, 10 mutasi poin terakhir.
- **A-09 Verifikasi member** (`/member/verifikasi`): member yang menunggu verifikasi, dengan tautan ke Verifikasi mapping. Verifikasinya tetap terjadi lewat persetujuan mapping (A-03).
- **A-16 Validasi poin** (`/transaksi/validasi-poin`): DO dari program berbasis aktivasi Manual yang menunggu validasi. Data demo tidak punya program Manual, jadi layar menampilkan keterangan itu.
- **A-17 Ledger poin** (`/poin/ledger`): semua mutasi poin dengan filter member, perusahaan, jenis, sumber, dan tanggal.
- **A-18 Adjustment & bonus** (`/poin/adjustment`): riwayat adjustment/bonus dari ledger dan daftar pengajuannya.
- **A-10 Konflik & duplikat**, **A-11 Customer Accurate**, **A-12 Riwayat mapping** (`/mapping/konflik`, `/mapping/customer-accurate`, `/mapping/riwayat`).

**Backend**
- Paket baru `internal/adminview`, hanya membaca data:
  - `GET /admin/members`
  - `GET /admin/members/{member_id}`
  - `GET /admin/point-ledger`
  - `GET /admin/points/awaiting-validation`
  - `GET /admin/mapping-history`
  - `GET /admin/mapping-duplicates`
  - `GET /admin/accurate-customers/browse`
- Semua endpoint memakai izin yang sudah ada di katalog dan menerapkan data scope. Semuanya dicatat di `openapi.yaml` (tag `admin-members`).
- `GET /admin/settings` ditambah `type`, `min`, `max`, `max_length`.
- Endpoint baru `GET /admin/audit-logs/facets`.

**Aplikasi member**
- Menu Profil kini berisi Data profil, Pengaturan, Keamanan & akun, Bantuan, dan Syarat & Ketentuan.
- **M-23b Data profil:** hanya lihat.
- **Keamanan & akun:** daftar perangkat yang masuk; perangkat lain bisa dikeluarkan.
- **M-26 Bantuan:** pertanyaan umum dan kontak layanan.
- **M-27 S&K:** versi yang disetujui saat mendaftar.
- Tombol "Tanya soal transaksi ini" di detail transaksi membuka Bantuan dengan nomor DO-nya.
- Kunci build baru `SUPPORT_CONTACT` dan `SUPPORT_HOURS` (lihat `mobile/config/README.md`).

**Perbaikan kecil:** teks halaman "Layar belum tersedia" tidak lagi menyebut kode tahap. Overview dan Laporan tidak lagi membuat `<main>` di dalam `<main>`.

## 2. Keputusan yang perlu persetujuan

| # | Keputusan |
|---|---|
| L-1 | Daftar pengaturan menyertakan tipe dan batas nilai, supaya layar Konfigurasi memeriksa nilai sebelum dikirim. Backend tetap memvalidasi ulang. |
| L-2 | Filter Audit log diambil dari endpoint baru `GET /admin/audit-logs/facets`: aksi, jenis data, dan pelaku yang pernah tercatat dalam data scope. |
| L-3 | Admin dengan cakupan data terbatas hanya melihat member yang punya pengajuan/mapping di perusahaan dalam cakupannya. Saldo poin member tetap ditampilkan utuh, karena saldo milik member, bukan per perusahaan. Customer ID dan mutasi di luar cakupan disembunyikan, disertai keterangan. |
| L-4 | Ubah kategori, tangguhkan, dan nonaktifkan member **belum** dibangun. Perlu diputuskan: siapa yang boleh, apakah butuh maker-checker, dan dampaknya ke poin dan penukaran yang berjalan. |
| L-5 | Membuat adjustment umum (tanpa DO) dan bonus **belum** dibangun: ambang maker-checker (OBD-23) dan aturan bonus belum ditetapkan. Adjustment terikat DO tetap lewat Monitoring DO. |
| L-6 | Tombol Validasi di A-16 **belum** aktif. Perlu diputuskan: validasi langsung atau maker-checker, dan apakah boleh validasi massal. |
| L-7 | Konflik & duplikat dihitung dari data mapping, tanpa tabel kasus baru. Ada dua jenis: (a) satu customer diajukan lebih dari satu member; (b) satu member punya beberapa customer yang berjalan di perusahaan yang sama. Penyelesaian kasus dari layar ini **belum** dibangun. |
| L-8 | Menghubungkan customer ke member langsung oleh admin dari A-11 **belum** dibangun; aturan bukti dan persetujuannya perlu diputuskan. |
| L-9 | Kontak layanan di Bantuan diambil dari konfigurasi build. Bila belum diisi, layar menulis "Kontak layanan member menyusul". Teks pertanyaan umum ditulis tanpa angka bisnis dan perlu ditinjau tim. |
| L-10 | PIN aplikasi dan hapus akun dari aplikasi **belum** dibangun; layar menulis "Belum tersedia". Mengeluarkan perangkat lain sudah berfungsi (API lama). |
| L-11 | Halaman S&K menampilkan versi yang disetujui. Teks resminya menunggu CL-6. |

## 3. Pemeriksaan

- **Backend:** `go test -p 1 ./...` lulus. Uji baru `TestAdminView` lulus:
  - data scope: admin perusahaan B tidak bisa membuka member atau ledger perusahaan A (404, nol baris);
  - kasus konflik terdeteksi;
  - hitungan Customer Accurate benar;
  - filter tidak sah ditolak dengan 422;
  - admin tanpa izin ditolak dengan 403.
- `openapi.yaml` valid (146 path).
- **Admin:** `tsc --noEmit` bersih, `npm run build` lulus. Di browser (Super Admin, data demo), semua 11 layar tampil dengan data asli:
  - Daftar member (9 member, tab status), detail member, Verifikasi member (3 member);
  - Ledger poin (15 mutasi), Adjustment & bonus (1 adjustment), Validasi poin;
  - Konflik & duplikat (tidak ada kasus), Customer Accurate, Riwayat mapping (16 perubahan);
  - Konfigurasi, Audit log, Pengguna & role.
- **Aplikasi member:** `flutter analyze` bersih, `flutter test` lulus, `gen_api --check` lulus, `flutter build web` berhasil.
- **Belum dicek:**
  - layar mobile baru belum dilihat di browser, karena masuk sebagai member butuh nomor HP demo dan OTP;
  - akun admin dengan cakupan terbatas belum dicoba di browser (sudah diuji lewat uji Go).

## 4. Persetujuan

**Disetujui** Product Owner pada 30 November 2026 ("Setujui semua"): hasil §1 dan keputusan L-1 sampai L-11 sesuai usulan. L-3 (data scope member) dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md). Aksi yang ditandai "menunggu keputusan" (L-4 sampai L-11) tetap belum dibangun sampai aturannya ditetapkan.

Yang diajukan: hasil §1 dan keputusan L-1 sampai L-11.
