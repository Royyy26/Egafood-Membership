# 49 — Rencana persiapan deploy dan presentasi direktur

**Status:** disetujui; P-1 sampai P-4 selesai; P-5 selesai; perbaikan AU-1–AU-13 dikerjakan 3 Des; Q-1 diputuskan 4 Des.
**Dasar:** permintaan 3 Des 2026: dummy data sebelum deploy, hapus akun member (syarat Google Play), daftar yang masih kurang, banner Info & Promosi kurang luwes, audit tampilan/UX/alur, catatan dan pembetulan kategori member di admin.

## 1. Temuan

| Permintaan | Kondisi sekarang |
|---|---|
| Deploy besok | Konfigurasi produksi **menolak jalan**: koneksi Accurate asli (`ACCURATE_MODE=http`) belum dibangun, mode data contoh ditolak di produksi, OTP dan push asli belum ada. Yang bisa dideploy besok: **staging/demo** (`APP_ENV=staging`, Accurate data contoh). |
| Dummy data | Data demo sekarang dibuat skrip lokal di `dev-local/` (tidak di-commit, khusus DB lokal). Belum ada perintah seed yang bisa dijalankan di server. |
| Hapus akun | Kontrak API sudah ada (`/account/deactivate`, TD-15: anonimisasi, ledger tetap, poin hangus OBD-38, ditahan bila ada penukaran berjalan), tetapi **belum dibangun** (L-10). Google Play juga minta tautan web untuk permintaan hapus akun. |
| Kategori member | Filter kategori di daftar member **sudah ada**. Kategori ditetapkan saat verifikasi mapping. Ubah kategori dari detail member **belum** dibangun (L-4). |
| Catatan member | **Belum ada** catatan internal admin per member. |
| Banner | Banner hanya gambar penuh satu per satu, tanpa judul, tanpa intipan banner berikutnya. Gambar demo juga polos. |

## 2. Usulan urutan kerja

| # | Pekerjaan | Isi |
|---|---|---|
| P-1 | Perintah `seed-demo` | Perintah di backend, ditolak bila `APP_ENV=production`, aman diulang. Isi: akun admin demo, ±20 member (Distributor/Agen/Customer, berbagai status), faktur 3 bulan dari data contoh Accurate, poin dihitung mesin poin asli, katalog reward, penukaran berbagai status, 3–4 banner dan info dengan gambar yang lebih menarik. Kata sandi demo dibuat acak dan ditulis sekali ke file di server, tidak di repo. |
| P-2 | Catatan dan kategori member | Detail member: catatan internal admin (tidak terlihat member, berurutan, nama dan waktu penulis). Ubah kategori dengan alasan wajib, tercatat di audit log. Daftar member: urut dan filter kategori (filter sudah ada, tambah urutan dan kolom sumber kategori). |
| P-3 | Banner | Carousel dengan intipan banner berikutnya, judul dan periode di atas gambar, tombol "Lihat", transisi halus (tetap hormati "kurangi gerakan"). |
| P-4 | Hapus akun | Layar Profil → Hapus akun: ringkasan akibat (poin hangus, akun terhubung dilepas), konfirmasi OTP, lalu anonimisasi. Halaman web publik "Hapus akun" untuk Google Play. OTP asli menunggu penyedia; di staging memakai OTP log. |
| P-5 | Audit menyeluruh | Cek tampilan, UX, dan alur admin + aplikasi dari awal sampai akhir; hasilnya daftar perbaikan berprioritas untuk disetujui. |

## 3. Keputusan yang dibutuhkan

| Kode | Pertanyaan | Usulan |
|---|---|---|
| DP-1 | Lingkungan deploy besok | Staging/demo dengan dummy data. Produksi setelah Accurate asli, OTP, dan push siap. |
| DP-2 | Ubah kategori (L-4) | Super Admin dan Admin boleh, alasan wajib, tanpa maker-checker. Berlaku untuk faktur **sesudah** tanggal perubahan; poin lama tidak dihitung ulang. |
| DP-3 | Catatan member | Hanya untuk admin, tidak bisa diubah atau dihapus (koreksi = catatan baru), maks. 500 karakter. |
| DP-4 | Hapus akun | Sesuai TD-15/OBD-38: poin hangus, ditolak bila ada penukaran berjalan, data pribadi dianonimkan, faktur dan ledger tetap untuk laporan. |

## 4. Yang masih dibutuhkan dari Egafood

| Kebutuhan | Catatan |
|---|---|
| Akses API Accurate produksi | Blocker utama produksi; setelah itu koneksi asli dibangun dan diuji (POC). |
| Pengirim email | Untuk undangan dan reset kata sandi admin (sekarang lewat tautan manual). Disarankan Google Workspace (domain perusahaan) atau layanan email transaksional; Gmail pribadi dibatasi kuota harian. |
| Nomor WhatsApp untuk OTP dan notifikasi | Harus **WhatsApp Business API** (Meta Cloud API atau mitra resmi/BSP), bukan WhatsApp biasa. Perlu verifikasi Meta Business, nomor khusus (tidak terpasang di HP), dan template pesan yang disetujui Meta. Alternatif cadangan: SMS. |
| Firebase | Proyek Firebase untuk notifikasi push ke HP. |
| Server dan domain | Server/VPS, PostgreSQL dengan backup otomatis, domain + SSL untuk API, web admin, dan gambar. |
| Akun Google Play Console | Sebaiknya akun **organisasi** (atas nama PT, perlu D-U-N-S). Akun pribadi baru wajib uji tertutup 12 penguji selama 14 hari sebelum rilis. |
| Materi Play Store | Kebijakan privasi (URL), S&K resmi (CL-6), formulir Data Safety, ikon dan screenshot toko, tautan hapus akun. |
| Nomor layanan pelanggan (CS) | Untuk Bantuan di aplikasi (L-9). |
| Nilai konfigurasi bisnis | 9 pengaturan wajib di Konfigurasi sistem, aturan poin, katalog reward. |
| Keputusan | DP-1 sampai DP-4 di atas, dan validasi poin manual/otomatis. |

## 5. Persetujuan

**Disetujui** Product Owner pada 3 Desember 2026 ("Setujui semua"): P-1 sampai P-5 dan DP-1 sampai DP-4 sesuai usulan. Dikerjakan berurutan, mulai P-1.

## 6. Catatan pelaksanaan

### P-1 Perintah `seed-demo` (selesai, 3 Des)

**Urutan di server staging** (`APP_ENV=staging`, `ACCURATE_MODE=fixture`, `ACCURATE_FIXTURE_FILE=testdata/fixtures/staging-demo.json`, `BLOB_DIR` terisi):

1. `membership migrate up`
2. `membership provision --email <email Super Admin asli> --name <nama>` → tautan undangan Super Admin asli
3. `membership seed-demo --out <file di luar repo>` → kata sandi demo ditulis sekali ke file itu (izin 0600); simpan lalu hapus file
4. jalankan `api` dan `worker`

**Isi data demo** (tanpa unsur jagung): 2 database Accurate contoh, 26 customer, 219 faktur Sep–2 Des 2026, 5 produk program + 1 bukan program, program tabungan Rp5 jt = 1 poin, 20 member (4 Distributor, 6 Agen, 10 Customer; 15 akun terhubung, 2 menunggu verifikasi, 1 diminta dokumen, 1 ditolak, 2 belum menghubungkan), 88 faktur belum diklaim, 8 reward dengan gambar, 3 banner + 2 info dengan gambar baru, 7 penukaran di semua status.

**Cara kerja:** sinkron Accurate, hitung poin, dan penukaran memakai jalur asli (sinkron data contoh, mesin poin, API login→tukar→langkah admin). Ditolak di produksi dan di luar mode data contoh; database yang sudah berisi member/akun Accurate dilewati.

**Perbaikan ikut:** `provision` gagal di database baru (migrasi 0023 sudah membuat role ADMIN, sehingga SUPER_ADMIN tidak pernah dibuat). Sekarang template role dibuat per kode yang belum ada. Ini memblokir deploy baru sebelum diperbaiki.

**Diuji:** database kosong di cluster lokal → migrate → provision → seed-demo → jalankan ulang (dilewati) → mode produksi (ditolak) → API menyajikan gambar; uji paket admin dan integrasi lulus.

### P-2 Catatan dan kategori member (selesai, 3 Des)

- **Catatan admin** (DP-3): bagian baru "Catatan admin" di Detail member. Hanya admin, terbaru di atas, nama dan waktu penulis, maks. 500 karakter, tidak bisa diubah/dihapus (dikunci juga di database), tercatat di audit log. Endpoint baru `POST /admin/members/{id}/notes` (izin `members:edit`); daftar catatan ikut di detail member. Migrasi 0025.
- **Ubah kategori** (DP-2): endpoint sudah ada sejak V3-4; sekarang tombol "Ubah" juga ada di Detail member (sebelumnya hanya di Member terhubung). Alasan wajib, audit log, berlaku untuk faktur sesudahnya.
- **Daftar member**: pilihan Urutkan (terbaru/terlama bergabung, nama, kategori, poin terbanyak), sumber kategori ("Diisi member" / "Belum ditetapkan admin"), dan penanda jumlah catatan admin.
- **Diuji:** uji backend (izin, validasi, data scope, append-only, urutan) lulus; dicoba di web admin lokal dengan data demo.

### P-3 Banner Info & Promosi (selesai, 3 Des)

- Hanya tampilan aplikasi member (`mobile/lib/features/home/promotions.dart`); data dan API tidak berubah.
- Banner tidak lagi selebar layar: lebar 88% sehingga banner berikutnya terlihat sedikit (mengajak geser), sudut membulat dengan bayangan, banner yang tidak aktif sedikit mengecil saat digeser.
- Judul, ringkasan (periode bila ada, selain itu isi singkat), dan tombol "Lihat" tampil di atas gambar dengan gradasi gelap agar tetap terbaca. Geser otomatis tiap 5 detik, berhenti saat disentuh; "Kurangi gerakan" mematikan geser otomatis dan efek skala.
- **Diuji:** `flutter analyze` bersih, seluruh uji Flutter lulus; dicoba di web member lokal dengan data demo (geser otomatis, ketuk membuka detail, tanpa error konsol).

### P-4 Hapus akun — rancangan (disetujui 3 Des, "Setujui semua")

Kontrak API sudah ada (`GET /account/deactivation-preview`, `POST /account/deactivate` dengan OTP `DELETE_ACCOUNT`); layar mengikuti hi-fi M-27 (dokumen 10). Usulan rinci di luar DP-4:

| No | Hal | Usulan | Alasan |
|---|---|---|---|
| HA-1 | Alur | Pengaturan → Hapus akun: (a) ditahan bila ada penukaran Diajukan/Disetujui/Diproses/Dikirim; (b) peringatan dengan angka nyata + centang; (c) konfirmasi akhir + kode verifikasi ke nomor HP akun. Selesai → keluar ke layar Masuk. | RN-3, EC-A2, hi-fi M-27 |
| HA-2 | Poin tersedia hangus | Dicatat di ledger sebagai jenis entri **baru** `FORFEITURE` (sumber `ACCOUNT_DELETION`); saldo dan lot poin menjadi 0. Butuh migrasi kecil (tambah nilai yang diizinkan). | Ledger append-only; poin beredar di laporan harus turun; tidak memakai "kedaluwarsa" agar laporan kedaluwarsa tidak tercampur |
| HA-3 | Akun pelanggan | Semua mapping aktif dilepas, sama seperti "Lepas" oleh admin: poin tertunda dari akun itu kembali ke "Belum diklaim" sehingga toko bisa diklaim akun baru. Pengajuan yang masih diperiksa ditutup. | Aturan lepas mapping yang sudah ada (02 §B4.4) |
| HA-4 | Yang dihapus | Nama (diganti "Akun dihapus"), nomor HP, email, kata sandi, data usaha (nama toko, PIC, alamat, area), alamat kirim di riwayat penukaran, foto bukti klaim (file dihapus), perangkat, token notifikasi, semua sesi. | TD-15 |
| HA-5 | Yang disimpan | Nomor member (sebagai pseudonim), kategori, tanggal gabung, ledger, faktur, riwayat penukaran tanpa alamat, audit log, catatan admin (append-only, hanya admin). | TD-15, laporan; catatan admin perlu tinjauan legal |
| HA-6 | Daftar ulang | Nomor HP yang sama bisa mendaftar lagi sebagai akun baru; poin lama tidak kembali. | EC-A4 |
| HA-7 | Halaman web publik | `/hapus-akun` di web admin tanpa login: cara menghapus dari aplikasi, data yang dihapus/disimpan, dan kontak layanan member dari Konfigurasi. Butuh endpoint publik baru `GET /public/support` (hanya nomor dan jam layanan). | Google Play (G-34) |
| HA-8 | Admin | Member terhapus tidak tampil di daftar member (sudah begitu); di penukaran dan transaksi lama tampil "Akun dihapus". Audit log `member.account_delete` tanpa data pribadi. | Jejak audit |

Teks akibat (RN-4) tetap perlu tinjauan legal sebelum produksi. OTP di staging memakai OTP log.

### P-4 Hapus akun (selesai, 3 Des)

- **Backend:** `GET /account/deactivation-preview` dan `POST /account/deactivate` dibangun sesuai kontrak; OTP `DELETE_ACCOUNT` diaktifkan (ganti nomor tetap belum). Migrasi 0026: jenis ledger `FORFEITURE`/`ACCOUNT_DELETION`, dan nomor HP boleh kosong hanya untuk akun yang dianonimkan. Endpoint publik baru `GET /public/support` (dibatasi laju per IP).
- **Aplikasi member:** Keamanan & akun → Hapus akun. Tiga keadaan sesuai hi-fi M-27. Karena aplikasi hanya menerima nomor tersamar, member mengetik nomor HP akunnya sebelum kode dikirim; server tetap memeriksa nomor pada kode.
- **Web admin:** halaman publik `/hapus-akun` (tanpa login) untuk tautan Google Play. Ledger menampilkan "Hangus (akun dihapus)".
- **Diuji:** uji integrasi baru (OTP nomor lain/tujuan lain ditolak, ditahan saat ada penukaran, poin dan lot menjadi 0, mapping dilepas, data pribadi dikosongkan, foto bukti dihapus, sesi dicabut, nomor bisa daftar lagi); seluruh uji backend dan Flutter lulus. Dicoba di web member lokal (ditahan, peringatan, nomor salah, hapus berhasil) dan di web admin. Satu member demo di database lokal sudah terhapus karena uji ini; staging tetap memakai seed baru.
- **Belum ada:** penghapusan oleh admin atas permintaan lewat layanan member (halaman publik hanya mengarahkan ke kontak). Riwayat OTP berisi nomor HP tetap tersimpan sebagai catatan teknis. Teks akibat dan halaman publik perlu tinjauan legal sebelum produksi.

### P-5 Audit menyeluruh (3 Des) — daftar perbaikan (disetujui 3 Des, "Setujui semua")

Ditelusuri dengan data demo: 26 layar admin (1440 px) dan 13 layar aplikasi member (390 px). Alur daftar/OTP, penukaran, dan hapus akun sudah diuji pada P-1 sampai P-4. Detail transaksi dan detail reward di aplikasi belum ditangkap ulang.

P1 = sebelum presentasi, P2 = sebaiknya sebelum presentasi, P3 = nanti.

| ID | Prioritas | Layar | Temuan | Usulan |
|---|---|---|---|---|
| AU-1 | P1 | Admin · Belum diklaim | Faktur yang sudah lewat batas klaim masih tampil, berlabel "Berakhir hari ini" (30 Nov, padahal hari ini 3 Des). Kartu "Faktur belum diklaim" 87, sedangkan Overview 84. | Daftar dan ringkasan hanya menghitung faktur yang batas klaimnya belum lewat, sama dengan definisi Overview. Staging juga harus menjalankan proses `worker` supaya tugas harian (kedaluwarsa klaim, aktivasi poin) berjalan. |
| AU-2 | P1 | Admin · Daftar member, Overview | Member yang pengajuannya ditolak (contoh: Eko Purnomo) tetap berstatus "Menunggu verifikasi", padahal tidak ada yang perlu diverifikasi. Akibatnya Overview menghitung 4 menunggu verifikasi, sedangkan antrean hanya berisi 2. | **Perubahan business logic:** status akun kembali menjadi "Terdaftar" bila pengajuan terakhir yang masih berjalan ditolak dan belum ada akun pelanggan yang terhubung. Alasannya, status sekarang menyesatkan dan angka di Overview tidak cocok dengan antrean. |
| AU-3 | P1 | Admin · Belum diklaim, Redemption, Detail faktur, Perlu ditinjau | Kode dokumen internal terlihat oleh pengguna: (MP-5), (OBD-13), (OBD-31), (TD-07), (TD-10), (TD-28). | Hapus kode dari teks layar; kode tetap ada di komentar kode. |
| AU-4 | P2 | Aplikasi · Notifikasi | Member demo tidak punya notifikasi sama sekali, jadi layar Notifikasi kosong saat demo. | `seed-demo` membuat notifikasi dari kejadian demo yang sudah ada: poin masuk, poin siap ditukar, dan status penukaran. |
| AU-5 | P2 | Admin · Daftar member, Member terhubung, Laporan, Redemption | Istilah tidak seragam: kategori "Customer" di beberapa layar, tetapi "Pelanggan" di Overview. Ada juga "Poin pending" dan "Saldo bucket". | Kategori ditulis "Pelanggan", "Poin pending" menjadi "Poin tertunda", "Saldo bucket" menjadi "Saldo setelah". Nama menu tidak diubah. |
| AU-6 | P2 | Admin · Monitoring faktur | Kolom Status Accurate menampilkan kode mentah "INVOICED". Faktur 0 poin yang nilainya masuk tabungan berlabel "Siap ditukar". | Pakai label Indonesia untuk status Accurate. Faktur 0 poin pada program tabungan diberi label "Masuk tabungan". |
| AU-7 | P2 | Admin · Audit log | Tiga aksi baru tampil sebagai kode: `member.account_delete`, `member.category_change`, `member.note_add`. | Tambah label: "Akun member dihapus", "Kategori diubah", "Catatan ditambah". |
| AU-8 | P2 | Admin · Ledger poin | Filter tanggal memakai input bawaan browser (format mengikuti bahasa browser) dan turun ke baris kedua. No. member terpotong menjadi dua baris. | Pakai pemilih periode yang sama dengan Overview dan Laporan. No. member tidak dipotong. |
| AU-9 | P2 | Aplikasi · Beranda | Baris tabungan "Rp3.848.470 dari Rp5.000.000Kurang Rp1.151.530" berdempetan di layar 390 px. | "Kurang …" dipindah ke baris sendiri. |
| AU-10 | P3 | Admin · Overview | Kartu Redemption juga memuat "Database aktif / Bermasalah", padahal keduanya bukan data redemption. | Pindahkan ke catatan di bawah tabel "Per perusahaan". |
| AU-11 | P3 | Aplikasi · Leaderboard | Member dengan 0 poin ikut tampil. Nama lengkap member lain terlihat oleh semua member. | Tampilkan hanya member yang poinnya di atas 0. Penyamaran nama perlu keputusan (Q-1). |
| AU-12 | P3 | Admin · Program poin | Menu bernama "Program poin", tetapi judul halamannya "Aturan poin". | Samakan judul halaman menjadi "Program poin". |
| AU-13 | P3 | Admin · Konfigurasi | Nilai waktu tampil dalam detik mentah (900). | Tambah keterangan yang mudah dibaca, misalnya "15 menit". |

**Disetujui** Product Owner 3 Des 2026 ("Setujui semua"), termasuk perubahan business logic AU-2. Q-1 belum dijawab; AU-11 hanya menyaring member 0 poin, nama tetap seperti sekarang.

**Q-1 (diputuskan 4 Des):** Apakah leaderboard di aplikasi boleh menampilkan nama lengkap member lain, atau disamarkan (misalnya "Agus S.")? Keputusan Product Owner: nama lengkap, tanpa penyamaran. Kode tidak berubah.

### P-5 Perbaikan (selesai, 3 Des)

- AU-1: daftar Belum diklaim menyaring faktur yang sudah lewat batas klaim atau dihapus di Accurate. Angkanya sekarang sama dengan Overview (84).
- AU-2: member kembali ke status Terdaftar bila pengajuan terakhirnya ditolak. Ditambah uji, dan data demo ikut disesuaikan.
- AU-3, AU-5, AU-7, AU-12, AU-13: teks admin dirapikan. Kode dokumen internal dihapus, istilah diseragamkan, label audit dan judul halaman diperbaiki, dan nilai waktu diberi keterangan.
- AU-6: status Accurate tampil dalam bahasa Indonesia. Faktur dengan poin 0 tampil sebagai "Masuk tabungan".
- AU-8: Ledger poin memakai pemilih periode yang sama dengan Laporan, ditambah pilihan "Semua waktu".
- AU-9, AU-10: baris tabungan di Beranda dibuat bisa turun baris. Ringkasan database dipindah ke catatan tabel Per perusahaan.
- AU-11: leaderboard di aplikasi hanya menampilkan member yang punya poin. Leaderboard di admin tetap menampilkan semua member.
- AU-4: tidak perlu perubahan kode. Notifikasi dibuat oleh proses `worker`, jadi staging wajib menjalankan `api` dan `worker` sekaligus.
- Uji: backend lulus semua, `go vet` bersih, Flutter analyze bersih, 24 uji Flutter lulus, tsc admin bersih (di luar `.next`). Layar admin dan aplikasi sudah dicek ulang.
