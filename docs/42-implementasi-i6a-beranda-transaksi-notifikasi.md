# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-6a
## Beranda, transaksi, riwayat poin, notifikasi, dan profil di aplikasi member

**Tanggal:** 27 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 27 November 2026, termasuk I6a-1 sampai I6a-11

**Dasar:** rencana I-6 ([41](41-rencana-i6-beranda-notifikasi-overview.md) §1, I6-1–I6-7), hi-fi `design/hifi-cokelat.html`, `design/hifi-beranda.html`, `design/hifi-profil.html`, kontrak `backend/api/openapi.yaml`.

## 1. Yang dibangun

**Backend:**
- `transactions/member.go`: `GET /membership/history` (cursor, bucket), `GET /membership/network`, `GET /transactions` (status, perusahaan, periode), `GET /transactions/points`, `GET /transactions/{id}` (timeline sesuai basis aktivasi, koreksi, penahanan, riwayat poin DO, rincian perhitungan). Hanya milik member; transaksi belum diklaim tidak tampil.
- `notify/`: lima endpoint `/notifications` (daftar + `unread_count`, baca, baca semua, pengaturan GET/PUT), job `outbox.dispatch` (event → kotak notifikasi → push), job harian `points.expiry_reminder`, adapter push `log` dan `fcm` (FCM HTTP v1, hanya pustaka standar dan golang-jwt yang sudah ada).
- Event baru: `points.available` (saat poin pertama kali siap ditukar), `customer_link.linked/rejected/document_requested`, dan pengingat kedaluwarsa dari `points.expiry_reminder_days`.
- Konfigurasi `PUSH_SENDER` (bawaan `log`) dan `FCM_CREDENTIALS_FILE`. Tanpa migrasi baru.

**Aplikasi** (`features/points/`, `notifications/`, `profile/`, `home/`, `shell/`):
- Navigasi bawah lima tab dengan badge belum dibaca (I6-5).
- M-10 Beranda: kartu member (saldo, Terverifikasi, Tertunda, Akan kedaluwarsa, kategori + ID), pintasan, Target berikutnya, kartu aksi akun pelanggan, transaksi terbaru.
- M-11 Saldo poin, M-12 Transaksi (chip status, filter perusahaan dan periode, per bulan, muat saat digulir), M-14 Riwayat poin, M-13 Detail transaksi.
- M-21 Notifikasi (7 hari terakhir/Lebih lama, tandai dibaca, buka objek terkait), M-23 Profil (identitas, akun pelanggan, distributor/agen, Pengaturan, Keluar), M-25 bagian Pemberitahuan di HP.

## 2. Keputusan yang perlu persetujuan

| # | Keputusan |
|---|---|
| I6a-1 | Aplikasi belum mendaftarkan token FCM dan belum punya banner "izin pemberitahuan dimatikan". Butuh paket firebase (unduhan) dan proyek Firebase. Backend `fcm` sudah siap; mode `log` ditolak di produksi |
| I6a-2 | Push hanya ke perangkat dengan sesi aktif (keluar = berhenti menerima push), jendela 24 jam, tidak dicoba ulang setelah gagal. Token dihapus bila FCM menjawab UNREGISTERED/404 |
| I6a-3 | Kabar akun pelanggan (terhubung, ditolak, dokumen diminta) memakai jenis "Poin dan transaksi" karena tidak ada jenis tersendiri di pengaturan |
| I6a-4 | Pengingat kedaluwarsa: satu per tanggal kedaluwarsa, teks "dalam N hari". Tanpa `points.expiry_reminder_days` tidak ada pengingat |
| I6a-5 | Chip Riwayat poin: Semua / Siap ditukar / Tertunda (filter bucket di API), bukan Diperoleh/Ditukar/Koreksi/Bonus. Entri pasangan aktivasi disembunyikan di "Semua" |
| I6a-6 | Baris M-12 tanpa nama produk (tidak ada di kontrak ringkasan). Pilihan periode: Semua, Bulan ini, Bulan lalu, 3 bulan terakhir, Tahun ini |
| I6a-7 | M-13: baris produk menampilkan jumlah dan nilai dihitung (harga satuan tidak ada di kontrak). Nomor dan jatuh tempo faktur serta "Tanya soal transaksi ini" tidak dibangun. Teks batal memakai nama perusahaan dari data |
| I6a-8 | Beranda: banner promo dan tombol bantuan tidak dibangun. Daftar akun pelanggan pindah ke Profil; Beranda hanya menampilkan kartu aksi bila perlu tindakan. Target berikutnya = reward dengan kekurangan poin terkecil |
| I6a-9 | "Cara poin dihitung" tanpa angka persen; persen tampil di rincian setiap transaksi |
| I6a-10 | Profil tanpa Data profil, Bantuan, dan Syarat & Ketentuan (M-23b, M-26, M-27 di luar I-6a). Bagian distributor/agen hanya tampil bila ada relasi |
| I6a-11 | Badge notifikasi diperbarui saat pindah tab dan setelah membaca (tidak real-time) |

## 3. Pemeriksaan

- `go test -p 1 ./...` lulus (uji baru: `TestMemberTransactions`, `TestMemberNetwork`, `TestNotifications`, `TestExpiryReminder`, event mapping). `TestListDetailAndScope` sekali gagal lalu lulus tiga kali; diduga tabrakan data uji bersama, tidak terkait I-6a.
- `flutter analyze` bersih, `flutter test` lulus (uji baru format dan penyaringan riwayat), `dart run tool/gen_api.dart --check` lulus.
- Demo di browser (412 px, DB `egafood_ui`, member Distributor): Beranda, Saldo poin, Transaksi, Riwayat poin (saldo berjalan cocok), Detail transaksi, Notifikasi (baca satu → badge turun, baca semua → badge hilang, buka penukaran), Profil, dialog Keluar, Pengaturan (sakelar tersimpan di DB lalu dikembalikan). Saat worker baru berjalan, 15 event penukaran lama di outbox ikut menjadi notifikasi.
- Belum dicek di layar: transaksi Tertunda/Dikoreksi/Dibatalkan/Ditahan dan pengingat kedaluwarsa (tidak ada data demo), push FCM nyata, build Android.

## 4. Persetujuan

**Disetujui** Product Owner pada 27 November 2026 ("Setujui semua"): hasil I-6a dan keputusan I6a-1 sampai I6a-11 sesuai usulan. I6a-2, I6a-3, dan I6a-4 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan: hasil I-6a (§1) dan keputusan I6a-1 sampai I6a-11 (§2).

## 5. Langkah berikutnya (setelah disetujui)

I-6b Overview admin (A-01), menunggu "Mulai".
