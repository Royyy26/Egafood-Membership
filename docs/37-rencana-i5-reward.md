# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-5
## Rencana Tahap I-5: Reward, Penukaran, dan Antrean Redemption

**Tanggal:** 26 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 26 November 2026, termasuk I5-1 sampai I5-12

**Dasar:**
- Roadmap [17 §12](17-phase-3-1-arsitektur-teknis.md): I-5 Reward berisi katalog, penukaran, stok, antrean redemption (A-05), dan aplikasi member kelompok reward. Bisa dikerjakan sebelum POC.
- Alur penukaran Phase 1 §B8 dan edge case EC-RD1–EC-RD10 ([02](02-phase-1-flows-benchmark-edge-cases.md)).
- Hi-fi yang disetujui:
  - M-15 Katalog dan M-17 Konfirmasi ([05](05-phase-2-2-hifi-cokelat-kemasan.md));
  - M-15–M-20 state reward dan penukaran, 16 layar ([09](09-phase-2-2-hifi-reward-penukaran.md), RR-1–RR-4);
  - A-05 Antrean redemption, 13 frame ([12](12-phase-2-2-hifi-admin-redemption.md), RX-1–RX-6);
  - navigasi bawah aplikasi member ([08](08-phase-2-2-hifi-beranda-transaksi.md)).
- Kondisi saat ini (dicek 26 Nov 2026, commit 109dfa5):
  - **Kontrak member dan A-05 sudah ada di `openapi.yaml`, kode belum.** 7 operasi member (`/rewards/*`) dan 8 operasi admin (`/admin/redemptions/*`).
  - **Kontrak katalog admin belum ada.** Dokumen 19 §6 menunda CRUD `/admin/rewards`, `/admin/reward-categories`, penyesuaian stok, dan unggah gambar sampai hi-fi A-22 dan A-23.
  - **A-22 Katalog Reward dan A-23 Form Reward baru punya low-fi** (`wireframes/admin-lowfi-3.html`), belum hi-fi.
  - **Skema sudah ada (0007):** `reward_categories`, `rewards`, `redemptions`, `redemption_status_history`, `reward_stock_movements`. Ledger sudah punya `REDEMPTION` dan `REDEMPTION_REVERSAL`; pemakaian lot FIFO sudah ada di `points/ledger.go`.
  - **Izin sudah ada:** `rewards:*`, `reward_stock:*`, `redemptions:view/approve/fulfil/export`.
  - **Kunci konfigurasi sudah ada:** `redemption.high_value_threshold_points`, `reward.low_stock_threshold` (RX-5), `redemption.number_format`.
  - **Generator Dart belum mendukung parameter header.** `POST /rewards/redeem` memakai header `Idempotency-Key`.

---

## 1. Ringkasan

Sama seperti I-4, I-5 dibagi agar setiap demo cukup kecil. Masing-masing diakhiri demo dan persetujuan.

| Bagian | Isi | Hasil yang bisa didemokan |
|---|---|---|
| **I-5a Backend reward dan A-05** | API member reward dan penukaran, API dan layar admin A-05, data reward contoh lewat SQL lokal | Penukaran lewat skrip API (termasuk rebutan stok terakhir, harga berubah, poin kurang); admin menyetujui, menolak, memproses, mengirim, dan menyelesaikan di A-05; saldo dan stok konsisten |
| **Hi-fi A-22 dan A-23** | Katalog reward admin dan form reward, termasuk kategori, stok, gambar | Frame hi-fi untuk disetujui. Tanpa kode |
| **I-5b Katalog admin dan aplikasi reward** | Kontrak dan layar A-22/A-23, gambar reward, aplikasi member M-15–M-20 dan navigasi bawah | Admin membuat reward, member menukarnya di aplikasi, admin memprosesnya di A-05 |

---

## 2. I-5a Backend reward dan A-05

### 2.1 API member (kontrak dokumen 19 §3, sudah ada)

- `GET /rewards/categories`, `/rewards`, `/rewards/{id}`: hanya reward ACTIVE dalam periode, sesuai kategori member (RR-1). Detail membawa `state` (bisa ditukar, poin kurang, stok habis, bukan untuk kategori, koreksi tertunda, akun belum terverifikasi).
- `POST /rewards/redeem` dalam satu transaksi (Phase 1 §B8):
  - kunci saldo member lalu kunci reward (EC-RD1, EC-RD2);
  - validasi akun VERIFIED, reward aktif dan dalam periode, target kategori (EC-RD10), harga sama dengan `expected_points` (EC-RD3), poin siap ditukar cukup (EC-RD7), stok ≥ 1, tidak ada koreksi tertunda (EC-RD9, I5-4);
  - tulis redemption REQUESTED, ledger `REDEMPTION`, pakai lot FIFO, stok −1, riwayat status, dan event outbox;
  - `Idempotency-Key` wajib; kunci sama dengan isi berbeda dijawab `IDEMPOTENCY_KEY_REUSED`.
- `GET /rewards/redemptions` (kelompok Sedang berjalan/Selesai, RR-2), `GET /rewards/redemptions/{id}`, `POST …/cancel` (hanya REQUESTED, I5-5).

### 2.2 API dan layar admin A-05 (hi-fi 12, kontrak sudah ada)

- Antrean per tab status dengan jumlah, filter (termasuk "Ada catatan risiko"), Diajukan terlama dulu (RX-1).
- Panel detail: reward, stok, saldo member, alamat, akibat ke ledger, riwayat.
- Aksi:
  - setujui satu atau beberapa sekaligus; item dengan koreksi tertunda tidak ikut setujui massal (RX-2);
  - tolak dengan alasan wajib dan pilihan "Kembalikan 1 stok ke katalog" (RX-4), poin dikembalikan;
  - mulai proses, tandai dikirim (kurir, no. resi, tanggal), tandai selesai.
- Setelah setujui atau tolak, item berikutnya terbuka (RX-3). Konflik antar-admin dijawab 409 dan layar meminta muat ulang (A-05.13).
- Badge menu untuk redemption yang menunggu.

### 2.3 Pengembalian poin

Tolak dan batal menulis `REDEMPTION_REVERSAL` dan mengembalikan poin ke lot asalnya (`point_lot_consumptions` negatif). Bila lot asal sudah kedaluwarsa saat dikembalikan, aturannya mengikuti I5-6.

### 2.4 Uji I-5a

- Uji Go untuk setiap jalur: berhasil, PRICE_CHANGED, OUT_OF_STOCK, POINTS_INSUFFICIENT, NOT_FOR_CATEGORY, PENDING_CORRECTION, ACCOUNT_NOT_VERIFIED, idempotensi, dua member berebut stok terakhir (EC-RD1), penukaran bersamaan dengan koreksi DO (EC-RD2), batal, tolak dengan dan tanpa kembalikan stok, setiap transisi status, dan transisi yang tidak sah.
- Rekonsiliasi setelah setiap uji: saldo = jumlah ledger = jumlah sisa lot; stok = stok awal + jumlah `reward_stock_movements`.
- Uji SQL untuk aturan tabel 0007 (riwayat dan pergerakan stok tidak bisa diubah).

---

## 3. Hi-fi A-22 dan A-23

- **A-22 Katalog Reward:** daftar dengan status (Draf, Aktif, Nonaktif), stok dan penanda stok menipis (RX-5), kategori reward, filter, tindakan ubah stok dengan alasan.
- **A-23 Form Reward:** nama, kategori, gambar, deskripsi, syarat, poin, stok awal, periode, target kategori member (kosong = semua, OBD-08), status. Pratinjau kartu seperti di aplikasi.
- Kategori reward (daftar, tambah, ubah urutan, nonaktifkan).
- Bersama hi-fi ini diusulkan kontrak `/admin/rewards`, `/admin/reward-categories`, penyesuaian stok, dan unggah gambar, sama seperti dokumen 35 mengusulkan endpoint A-14.

---

## 4. I-5b Katalog admin dan aplikasi reward

- **Admin:** layar A-22 dan A-23 sesuai hi-fi yang disetujui. Reward contoh dari I-5a tetap bisa diubah di layar ini.
- **Gambar reward:** disimpan lewat `BlobStore` yang sama dengan bukti foto (I4-4), dengan cara akses I5-3.
- **Aplikasi member:**
  - M-15 Katalog (memuat, kosong karena filter, saring "Poin saya cukup" dan kategori);
  - M-16 Detail (tersedia, poin kurang, stok habis, tidak sesuai kategori, koreksi tertunda);
  - M-17 Konfirmasi (memproses, PRICE_CHANGED, OUT_OF_STOCK, POINTS_INSUFFICIENT) dengan `Idempotency-Key` yang tetap sama saat dicoba ulang;
  - M-18 Berhasil, M-19 Penukaran saya, M-20 Detail penukaran (diajukan dengan Batalkan, disetujui, diproses, dikirim, selesai, dibatalkan, ditolak);
  - navigasi bawah (I5-9).
- **Generator Dart** mendukung parameter header (I5-8).

---

## 5. Yang tidak termasuk I-5

| Hal | Alasan dan tahap |
|---|---|
| Status Gagal kirim (`DELIVERY_FAILED`) | OBD-33 belum diputuskan; tidak ada di skema maupun hi-fi |
| Voucher digital (kode dikirim ke member) | Cara pengirimannya belum diputuskan (dokumen 09 §5). I-5 hanya reward barang yang dikirim |
| Batas per member dan jenis pemenuhan per reward | Usulan low-fi 2.1b yang belum diputuskan |
| Pengiriman notifikasi ke member | I-6 (outbox + FCM). I-5 hanya menulis event outbox |
| Saldo dan riwayat poin lengkap di aplikasi (M-11, M-12) | I-6. I-5 menampilkan saldo dari `GET /membership/points` seperti di hi-fi reward |
| Ubah alamat profil | `PATCH /membership/profile` masih terblokir (RN-6). Lihat I5-7 |
| Ekspor redemption dan laporan | A-25 Laporan belum punya hi-fi |
| Detail member A-08 | Belum ada hi-fi. Nama member di A-05 belum menjadi tautan (seperti I4-8) |

---

## 6. Hal yang perlu keputusan

| No | Butir | Usulan |
|---|---|---|
| I5-1 | **Pembagian:** I-5a (backend + A-05), hi-fi A-22/A-23, lalu I-5b (katalog admin + aplikasi), masing-masing dengan demo dan persetujuan | Ya. A-05 dan semua aturan penukaran bisa diuji penuh tanpa katalog admin dan tanpa aplikasi |
| I5-2 | **Data reward contoh untuk I-5a** dibuat lewat SQL di `dev-local/` (tidak di-commit) sampai A-22/A-23 ada | Ya, pola yang sama dengan data program contoh (I3-2). Tidak ada reward yang ditulis di kode |
| I5-3 | **Gambar reward diakses lewat alamat tetap yang bisa di-cache**, bukan URL bertanda tangan berumur pendek seperti bukti foto. Hanya gambar reward berstatus aktif atau nonaktif yang disajikan; draf tidak | Gambar katalog bukan data pribadi. URL bertanda tangan yang berubah setiap kali membuat aplikasi mengunduh ulang gambar yang sama. Alternatif: tetap URL bertanda tangan (lebih ketat, lebih boros data) |
| I5-4 | **Penukaran diblokir selama ada koreksi tertunda** (point debt, rekomendasi OBD-13 dan EC-RD9). Aplikasi menampilkan alasan di M-16 memakai pola M-11 yang sudah disetujui | Ya. Kontrak sudah punya `PENDING_CORRECTION` |
| I5-5 | **OBD-19 memakai rekomendasi Phase 1:** member hanya bisa membatalkan saat Diajukan; setelah disetujui admin hanya bisa ditolak admin | Ya. Kontrak dan hi-fi M-20 sudah mengikuti ini |
| I5-6 | **OBD-32 memakai rekomendasi Phase 1:** poin yang dikembalikan dari lot yang sudah kedaluwarsa menjadi lot baru dengan masa tenggang. Lama tenggang dibaca dari kunci konfigurasi baru `redemption.refund_grace_days` (angka contoh di Phase 1: 30 hari), bukan dari kode | Ya. Tanpa aturan ini, menolak penukaran bisa mengembalikan poin yang langsung hangus. Teks "dikembalikan penuh" di hi-fi 09 sudah mengasumsikannya |
| I5-7 | **Alamat pengiriman** diisi dari alamat profil. "Ubah alamat" di M-17 hanya mengubah alamat untuk penukaran itu (`shipping_address` di kontrak), tidak mengubah profil | Ya. Kontrak sudah menerima alamat per penukaran; ubah profil masih menunggu RN-6 |
| I5-8 | **Generator Dart mendukung parameter header** (saat ini menolak). Aplikasi membuat `Idempotency-Key` sekali per konfirmasi dan memakainya lagi saat mencoba ulang | Ya. Dibutuhkan agar jaringan putus tidak membuat penukaran ganda (keputusan desain 6 dokumen 09) |
| I5-9 | **Navigasi bawah dibangun di I-5b dengan tab yang layarnya sudah ada** (Beranda dan Reward). Transaksi, Notifikasi, dan Profil ditambahkan di I-6. "Penukaran saya" dibuka dari Katalog | Hi-fi 08 punya 5 tab, tetapi tab tanpa layar tidak boleh tampil. Alternatif: tanpa navigasi bawah sampai I-6, Katalog dibuka dari kartu di Beranda |
| I5-10 | **Setiap transisi redemption menulis event outbox** dengan jenis notifikasi Phase 1 §B8 (Reward Redeemed, Processing, Shipped, Completed, Ditolak, Dibatalkan). Pengirimannya di I-6 | Ya. Event tidak hilang walaupun pengirim belum ada |
| I5-11 | **Format nomor penukaran dari `redemption.number_format`** dengan mesin templat yang sama dengan nomor membership (I4a-3). Selama formatnya belum diputuskan, penukaran dijawab 409 `SETTING_REQUIRED`. Data lokal memakai format contoh | Ya. Format nomor tidak boleh dikarang di kode. Hi-fi memakai "RDM-2611-0051" sebagai contoh saja |
| I5-12 | **Reward tidak lewat maker-checker di I-5.** Perubahan harga, stok, dan status dicatat di audit log | Katalog persetujuan (dokumen 31) tidak punya jenis untuk reward dan Phase 1 tidak memintanya. Bila Anda ingin perubahan harga butuh approver kedua, ini diusulkan bersama hi-fi A-23 |

---

## 7. Risiko

| Risiko | Dampak | Penanganan |
|---|---|---|
| Penukaran memotong poin dan stok dalam satu transaksi | Salah urutan kunci bisa membuat deadlock atau saldo tidak konsisten | Urutan kunci tetap (saldo lalu reward), uji rebutan stok dan penukaran bersamaan dengan koreksi DO, rekonsiliasi setelah setiap uji |
| OBD-13, OBD-19, OBD-32 dijalankan dengan rekomendasi | Bila keputusan akhir berbeda, aturan harus diubah | Semua aturan dipusatkan di modul reward dan diuji; angka dari konfigurasi |
| Format nomor penukaran belum diputuskan | Penukaran gagal sampai kunci diisi | I5-11, sama dengan OBD-37 untuk nomor membership |
| Gambar di disk server | Tidak cocok untuk banyak server | Hanya dev/staging (I4-4). Produksi menunggu OBD-40 |
| Aplikasi belum diuji di perangkat Android | Perbedaan kamera, keyboard, dan jaringan belum terlihat | Tetap dicatat; uji perangkat sebelum rilis internal |

---

## 8. Persetujuan

**Disetujui** Product Owner pada 26 November 2026 ("Setujui semua"): rencana I-5 dan keputusan I5-1 sampai I5-12 sesuai usulan. I5-3, I5-4, I5-5, I5-6, I5-9, dan I5-11 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:
1. Rencana I-5: pembagian I-5a, hi-fi A-22/A-23, dan I-5b (§1–§4), serta batas cakupan (§5).
2. Keputusan I5-1 sampai I5-12 (§6). Yang perlu perhatian khusus:
   - **I5-3:** gambar reward lewat alamat tetap, bukan URL bertanda tangan;
   - **I5-4, I5-5, I5-6:** OBD-13, OBD-19, dan OBD-32 dijalankan dengan rekomendasi Phase 1, termasuk kunci konfigurasi baru `redemption.refund_grace_days`;
   - **I5-9:** navigasi bawah hanya dengan tab yang sudah ada.

## 9. Langkah berikutnya (setelah disetujui)

1. Membangun I-5a, lalu demo dan laporan untuk persetujuan.
2. Hi-fi A-22 dan A-23. Tidak dimulai sebelum I-5a disetujui.
