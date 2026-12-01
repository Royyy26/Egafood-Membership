# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-5a
## Backend reward dan penukaran, serta layar admin A-05 Redemption

**Tanggal:** 26 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 26 November 2026, termasuk I5a-1 sampai I5a-12

**Dasar:**
- Rencana I-5 ([37](37-rencana-i5-reward.md)) §2, disetujui 26 Nov 2026 termasuk I5-1–I5-12.
- Alur penukaran Phase 1 §B8 dan edge case EC-RD1–EC-RD10 ([02](02-phase-1-flows-benchmark-edge-cases.md)).
- Hi-fi A-05 Antrean redemption ([12](12-phase-2-2-hifi-admin-redemption.md), RX-1–RX-6, 13 frame).
- Kontrak [19](19-phase-3-3-kontrak-api.md) (`backend/api/openapi.yaml`): 7 operasi member `/rewards/*` dan 8 operasi admin `/admin/redemptions/*`. Tidak ada endpoint, field, atau kode galat baru.

**Lokasi kode:** `D:\Egafood-Membership`, cabang `i-1/fondasi`. Perubahan sejak commit 109dfa5 (dokumen 37 dan seluruh I-5a) belum di-commit.

---

## 1. Ringkasan

| Bagian | Hasil |
|---|---|
| API member | Kategori reward, katalog, detail reward dengan status ketersediaan per member, penukaran, daftar dan detail penukaran saya, batalkan saat Diajukan |
| API admin | Antrean dengan jumlah per status dan tanda risiko, detail, setujui satu dan massal, tolak, mulai proses, tandai dikirim, tandai selesai |
| Poin | Dompet penukaran di modul poin: potong lot FIFO, kembalikan ke lot asal, lot baru dengan masa tenggang bila lot asal sudah kedaluwarsa (I5-6) |
| Admin A-05 | Layar Reward → Redemption sesuai hi-fi 12: tab status, cari, filter risiko, setujui massal, panel detail, dialog tolak dan kirim, konflik antar-admin, badge menu |
| Data contoh | `dev-local/seed-i5a-reward-contoh.sql` (tidak di-commit, I5-2): 3 kategori, 8 reward, kode alasan tolak, dan nilai contoh kunci konfigurasi |

---

## 2. Yang dibangun

### 2.1 Backend

| Berkas | Isi |
|---|---|
| `internal/rewards/service.go` | Modul reward: pemasangan rute member (di belakang autentikasi member) dan admin (per izin), riwayat status, event outbox, pergerakan stok, pengembalian poin |
| `internal/rewards/member.go` | `GET /rewards/categories`, `/rewards`, `/rewards/{id}`, `POST /rewards/redeem`, `GET /rewards/redemptions`, `/rewards/redemptions/{id}`, `POST …/cancel` |
| `internal/rewards/admin.go` | `GET /admin/redemptions`, `/admin/redemptions/{id}`, `POST …/approve`, `/admin/redemptions/approve-batch`, `…/reject`, `…/process`, `…/ship`, `…/complete` |
| `internal/points/wallet.go` | `OpenWallet` (kunci saldo), `Redeem` (ledger `REDEMPTION`, lot FIFO), `Refund` (ledger `REDEMPTION_REVERSAL`, kembali ke lot asal atau lot baru bertenggang) |
| `internal/members/session.go` | `FormatNumber` dipakai bersama untuk nomor membership dan nomor penukaran (I5-11) |
| `internal/admin/settings.go` | Kunci baru `redemption.refund_grace_days` (I5-6, wajib bila dibutuhkan, 1–3650 hari) |
| `cmd/membership/main.go` | Modul reward dipasang di server API |

**Penukaran (`POST /rewards/redeem`)** berjalan dalam satu transaksi:
1. `Idempotency-Key` wajib. Kunci yang sama dengan reward dan poin yang sama mengembalikan penukaran yang sudah ada (201); isi berbeda dijawab 422 `IDEMPOTENCY_KEY_REUSED`.
2. Kunci saldo member, lalu kunci reward (EC-RD1, EC-RD2).
3. Pemeriksaan berurutan: reward tersedia, kategori member (EC-RD10), akun terverifikasi, harga sama dengan `expected_points` (EC-RD3), stok, koreksi tertunda (I5-4), poin cukup (EC-RD7, dengan `shortfall_points`).
4. Alamat dari profil atau dari permintaan (I5-7), lalu nomor dari `redemption.number_format` (I5-11).
5. Tulis penukaran Diajukan beserta salinan reward dan alamat, ledger dan lot, stok −1, riwayat, event outbox `redemption.requested` (I5-10), dan audit log.

**Urutan kunci:**

| Aksi | Urutan |
|---|---|
| Tukar | saldo → reward |
| Batal dan tolak | saldo → penukaran → reward |
| Setujui, proses, kirim, selesai | penukaran saja |

**Transisi:**

| Aksi | Dari → ke | Izin | Event outbox |
|---|---|---|---|
| Batal (member) | Diajukan → Dibatalkan | member pemilik | `redemption.cancelled` |
| Setujui | Diajukan → Disetujui | `redemptions:approve` | `redemption.approved` |
| Tolak | Diajukan atau Disetujui → Ditolak | `redemptions:approve` | `redemption.rejected` |
| Mulai proses | Disetujui → Diproses | `redemptions:fulfil` | `redemption.processing` |
| Tandai dikirim | Diproses → Dikirim | `redemptions:fulfil` | `redemption.shipped` |
| Tandai selesai | Dikirim → Selesai | `redemptions:fulfil` | `redemption.completed` |

Transisi dari status lain dijawab 409 `STATE_CONFLICT` dengan status sekarang, siapa yang mengubah, dan kapan (A-05.13). Batal dan tolak mengembalikan poin penuh; batal selalu mengembalikan stok, tolak hanya bila "Kembalikan 1 stok ke katalog" dicentang (RX-4).

### 2.2 Admin (Next.js)

| Berkas | Isi |
|---|---|
| `app/(app)/reward/redemption/page.tsx` | Butuh `redemptions:view`. Tombol setujui dan tolak hanya untuk `redemptions:approve`; proses, kirim, dan selesai hanya untuk `redemptions:fulfil` |
| `reward/redemption/RedemptionScreen.tsx` | Tab Diajukan, Disetujui, Diproses, Dikirim (dengan jumlah), Selesai, Ditolak/Dibatalkan. Cari nomor, member, atau reward. Chip "Ada catatan risiko". Centang dan setujui massal. Panel detail: catatan risiko, reward dan stok, member dan saldo, pengiriman, ledger, riwayat, langkah berikutnya. Item berikutnya terbuka setelah keputusan (RX-3). Keadaan kosong dan konflik |
| `reward/redemption/dialogs.tsx` | Dialog tolak (A-05.5) dan tandai dikirim (A-05.8) |
| `reward/redemption/common.tsx` | Tipe kontrak, label status dan risiko, pesan galat |
| `lib/nav.ts`, `components/Shell.tsx` | Badge jumlah Diajukan di menu Redemption |

---

## 3. Keputusan yang perlu persetujuan

| No | Keputusan | Alasan |
|---|---|---|
| I5a-1 | **Kurir diisi teks bebas, dan tanggal kirim adalah waktu disimpan.** Rencana §2.2 menyebut tanggal kirim | Belum ada daftar kurir di konfigurasi. Kontrak `ship` hanya menerima `courier` dan `tracking_number`, tanpa tanggal |
| I5a-2 | **Tanda risiko hanya untuk Diajukan dan Disetujui:** Nilai tinggi (poin ≥ `redemption.high_value_threshold_points`), Stok rendah (stok ≤ `reward.low_stock_threshold`), Koreksi tertunda (utang poin > 0). Bila ambang belum diisi, tandanya tidak muncul. "Baru terhubung" (`ACCOUNT_RECENTLY_LINKED`) tidak pernah dikirim | Ambang dari konfigurasi (RX-5). "Baru terhubung" butuh batas hari yang belum ada sebagai kunci konfigurasi |
| I5a-3 | **Setujui massal melewati semua item bertanda risiko**, bukan hanya koreksi tertunda. Item itu tetap bisa disetujui satu per satu. Satu transaksi untuk 1–100 item; item yang statusnya sudah berubah dilewati dan dilaporkan | Mengikuti hi-fi RX-2 ("item berisiko tidak ikut setujui massal"). Rencana §2.2 hanya menyebut koreksi tertunda |
| I5a-4 | **Alasan tolak memakai kode alasan `REDEMPTION_REJECTION` dari Konfigurasi sistem**, ditambah catatan internal. Member melihat label kode alasan; catatan hanya di riwayat dan audit. Kode yang ditandai "wajib catatan" butuh catatan minimal 5 karakter | Kontrak `reject` memakai `reason_code`. Pola sama dengan A-03. Hi-fi menampilkan teks bebas |
| I5a-5 | **Tab Ditolak/Dibatalkan memakai pilihan Status** (Ditolak atau Dibatalkan) | Filter `status` di kontrak hanya menerima satu nilai |
| I5a-6 | **Elemen hi-fi yang tidak dibuat** (§4) | Tidak ada field, endpoint, atau layar pendukungnya |
| I5a-7 | **Alamat wajib ada.** Bila profil tidak punya alamat dan aplikasi tidak mengirim alamat, penukaran dijawab 422 `shipping_address` `REQUIRED`. Pemeriksaan ini dilakukan sebelum nomor dibuat | I5-7. Alamat diperiksa dulu agar permintaan yang gagal tidak memakai nomor urut |
| I5a-8 | **Nomor penukaran bisa melompat** bila permintaan gagal setelah nomor dibuat (misalnya bentrok di database) | Nomor memakai sequence PostgreSQL yang tidak ikut dibatalkan saat transaksi gagal. Sama dengan nomor membership |
| I5a-9 | **Antrean redemption tidak dibatasi per database Accurate.** Admin dengan `redemptions:view` melihat semua penukaran | Penukaran memakai saldo member, bukan data satu database. Bila perlu dibatasi (misalnya per wilayah distributor), aturannya perlu diputuskan dulu |
| I5a-10 | **Kunci `redemption.refund_grace_days` wajib hanya saat dibutuhkan.** Bila belum diisi, batal atau tolak yang harus mengembalikan poin dari lot kedaluwarsa dijawab 409 `SETTING_REQUIRED`; pengembalian ke lot yang masih berlaku tetap berjalan | I5-6. Masa tenggang tidak boleh dikarang di kode |
| I5a-11 | **Katalog member memakai cursor buram berisi posisi**, 20 item bawaan, maksimal 100, diurutkan poin lalu ID | Kontrak memakai `cursor` dan `limit`. Katalog kecil dan urutannya stabil |
| I5a-12 | **Uji EC-RD2 memakai koreksi tiruan**: transaksi lain memegang kunci saldo dan mencatat utang poin, bukan koreksi DO lengkap | Koreksi DO lengkap butuh DO, program, dan approval yang perlengkapan ujinya ada di paket poin. Yang diuji adalah intinya: penukaran menunggu kunci saldo lalu membaca keadaan sesudah koreksi |

---

## 4. Penyesuaian terhadap hi-fi A-05 (I5a-6)

| Bagian | Hi-fi | Di layar | Alasan |
|---|---|---|---|
| Nama member | Nama dan nomor membership, tautan ke member | Nama dan kategori, tanpa tautan | Kontrak daftar hanya punya `member.name` dan `category`. Layar A-08 belum ada |
| Kolom terakhir tab Disetujui, Diproses, Dikirim | Disetujui oleh, kurir, dsb. | Tidak ada | Tidak ada di kontrak daftar; ada di panel detail |
| Tombol Ekspor | Ada | Tidak ada | Belum ada endpoint ekspor (rencana §5) |
| "Lihat ledger member" | Ada | Tidak ada | Layar ledger member belum ada |
| Filter kategori, tanggal, kurir | Ada | Tidak ada | Kontrak hanya punya `q`, `status`, `has_risk` |
| Gambar reward | Foto | Ikon hadiah | Gambar reward dibangun di I-5b (I5-3) |
| Catatan koreksi tertunda | Sumber koreksi (DO) | Jumlah utang poin saja | Kontrak detail tidak membawa sumber koreksi |
| Alasan tolak | Teks bebas | Kode alasan + catatan internal | I5a-4 |

---

## 5. Cara menjalankan demo

1. Database demo `egafood_ui` di cluster uji lokal. Isi data contoh: `psql -f dev-local/seed-i5a-reward-contoh.sql`.
2. API dan worker dari `backend/` (`membership api`, `membership worker`), admin dari `admin/` (`npm run dev`).
3. Penukaran dari sisi member lewat skrip API (aplikasi reward dibangun di I-5b). OTP dibaca dari log API.

---

## 6. Pemeriksaan

### 6.1 Uji otomatis

| Pemeriksaan | Hasil |
|---|---|
| `go build ./...`, `go vet ./internal/rewards/` | Lulus |
| `go test ./internal/rewards/` (DB uji lokal) | 8 uji lulus |
| `go test ./...` | Semua paket lulus kecuali `programs` yang gagal acak 1 dari 3 kali karena `PROGRAM_OVERLAP`: tanggal acak bertabrakan dengan data uji lama. Paket itu tidak diubah di I-5a |
| `npx tsc --noEmit` (admin) | Bersih |

Isi uji reward:

| Uji | Yang diperiksa |
|---|---|
| `TestCatalog` | Draf, nonaktif, di luar periode, kategori reward nonaktif, dan kategori member lain tidak tampil; tautan langsung ke reward kategori lain menjawab `NOT_FOR_CATEGORY`; status ketersediaan (poin kurang dengan kekurangan, stok habis, belum terverifikasi, koreksi tertunda); filter dan cursor |
| `TestRedeem` | Berhasil; `PRICE_CHANGED`, `OUT_OF_STOCK`, `POINTS_INSUFFICIENT`, `NOT_FOR_CATEGORY`, `ACCOUNT_NOT_VERIFIED`, `PENDING_CORRECTION`, `REWARD_NOT_AVAILABLE`; validasi alamat; alamat profil dan alamat lain; idempotensi dan `IDEMPOTENCY_KEY_REUSED`; `SETTING_REQUIRED` untuk format nomor |
| `TestCancel` | Batal mengembalikan poin dan stok; batal setelah disetujui dan batal milik member lain ditolak |
| `TestAdminQueue` | Urutan Diajukan terlama dulu, jumlah per status, tanda risiko, cari; setujui massal melewati item berisiko dan yang sudah berubah; konflik dengan siapa dan kapan; proses, kirim (validasi), selesai; transisi tidak sah; tolak dengan dan tanpa kembalikan stok; kode alasan wajib catatan; izin |
| `TestRefundFromExpiredLot` | Lot asal kedaluwarsa → lot baru bertenggang; `SETTING_REQUIRED` bila masa tenggang belum diisi |
| `TestConcurrentRedeem` | EC-RD1: 4 member berebut stok terakhir → 1 berhasil, 3 `OUT_OF_STOCK`. Dua penukaran sekaligus dengan poin untuk satu → satu berhasil. Kirim ganda dengan kunci sama → satu penukaran |
| `TestRedeemDuringCorrection` | EC-RD2 (I5a-12): penukaran menunggu kunci saldo, lalu `PENDING_CORRECTION` tanpa memotong poin atau stok; koreksi yang dibatalkan tidak menghalangi penukaran |
| `TestAppendOnly` | Riwayat status dan pergerakan stok tidak bisa diubah atau dihapus oleh role aplikasi (42501). Trigger juga menolak pemilik database (diperiksa manual dalam transaksi yang dibatalkan) |

Setelah setiap uji: rekonsiliasi saldo (saldo = ledger = sisa lot) bersih untuk member uji, dan rekonsiliasi stok (stok = stok awal + jumlah pergerakan, `stock_after` terakhir = stok) untuk setiap reward uji.

### 6.2 Demo lokal (DB `egafood_ui`, admin 1440 × 900)

Member dan reward adalah data contoh.

**Sisi member lewat skrip API:**
1. Harga lama → `PRICE_CHANGED` dengan harga sekarang.
2. Rice cooker oleh Member Contoh B → nomor `RDM-000007`; kirim ulang dengan kunci yang sama → penukaran yang sama.
3. Poin kurang → `POINTS_INSUFFICIENT` dengan kekurangan; reward stok 0 → `OUT_OF_STOCK`.
4. Hendra Wijaya tanpa alamat profil → 422 alamat wajib; dengan alamat lain → `RDM-000008`.
5. Member Contoh A menukar voucher lalu membatalkannya → poin kembali, stok kembali.

**Sisi admin di A-05:**
1. Diajukan 4, badge menu 4, panel detail sesuai A-05.1.
2. Setujui massal 2 item → "2 redemption disetujui. Member mendapat notifikasi.", jumlah tab dan badge berkurang.
3. Tolak tanpa alasan → "Wajib diisi". Tolak `RDM-000005` dengan "Stok barang di gudang sedang kosong" dan tanpa kembalikan stok → "RDM-000005 ditolak. 100.000 poin dikembalikan."; item berikutnya terbuka (RX-3).
4. Konflik: `RDM-000010` disetujui lewat API di belakang layar, lalu Setujui di panel lama → "Sudah disetujui oleh Admin Uji pukul 13.23…" dan "Muat ulang antrean".
5. Disetujui → Mulai proses → Diproses → Tandai dikirim kosong ("Wajib diisi" di kedua kolom) → isi kurir dan resi → Dikirim (kurir, resi dengan tombol salin, riwayat) → Tandai selesai → tab Selesai tanpa tombol aksi.
6. Ditolak: alasan yang dilihat member, "stok tidak dikembalikan", ledger dipotong dan dikembalikan, riwayat. Dibatalkan: ledger dan riwayat pembatalan oleh member.
7. Diajukan kosong: "Tidak ada redemption yang menunggu" dan "Lihat yang disetujui (2)".
8. Database setelah demo: stok voucher 48, rice cooker 23, celemek 39, sesuai jumlah penukaran, pembatalan, dan penolakan tanpa kembalikan stok.

### 6.3 Masalah yang ditemukan dan sudah diperbaiki

| Masalah | Perbaikan |
|---|---|
| Penukaran yang gagal karena alamat kosong tetap memakai nomor urut (nomor `RDM-000006` terlewat di demo) | Alamat diperiksa sebelum nomor dibuat (I5a-7) |
| Uji yang menghapus kunci konfigurasi gagal memulihkannya | Pemulihan memakai upsert |
| Uji jumlah kunci konfigurasi admin masih 24 | Diperbarui menjadi 25 |

### 6.4 Belum diperiksa di browser

- Admin dengan izin terbatas (hanya lihat, atau hanya `redemptions:fulfil`): tombol disembunyikan berdasarkan izin, dan backend menolak aksi tanpa izin (diuji di Go), tetapi tampilannya belum dilihat.
- Cari, chip "Ada catatan risiko", dan halaman berikutnya di layar (diuji di Go lewat API).
- Pesan `SETTING_REQUIRED` untuk masa tenggang di dialog tolak.
- Aplikasi member untuk reward: dibangun di I-5b.

---

## 7. Risiko dan batasan

| Hal | Dampak | Penanganan |
|---|---|---|
| Event outbox ditulis tetapi belum dikirim | Member belum menerima notifikasi status penukaran | I-6 (outbox + FCM), I5-10 |
| Format nomor, masa tenggang, dan ambang risiko masih nilai contoh di data lokal | Penukaran gagal `SETTING_REQUIRED` di lingkungan yang belum diisi | Nilai final ditetapkan di Konfigurasi sistem sebelum go-live (OBD-37, OBD-32) |
| OBD-13, OBD-19, OBD-32 dijalankan dengan rekomendasi Phase 1 | Bila keputusan akhir berbeda, aturan harus diubah | Aturan terpusat di modul reward dan dompet poin, dan sudah diuji |
| Belum ada layar katalog reward admin | Reward hanya bisa dibuat lewat SQL lokal | Hi-fi A-22/A-23, lalu I-5b |
| Uji `programs` kadang gagal karena data uji lama | Bisa menutupi kegagalan sungguhan | Perlu dibersihkan terpisah; tidak terkait I-5a |

---

## 8. Persetujuan

**Disetujui** Product Owner pada 26 November 2026 ("Setujui semua"): hasil I-5a dan keputusan I5a-1 sampai I5a-12 sesuai usulan, termasuk penyesuaian terhadap hi-fi A-05 (§4). I5a-3, I5a-4, I5a-7, dan I5a-9 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:
1. Hasil I-5a (§1–§2) dan pemeriksaannya (§6).
2. Keputusan I5a-1 sampai I5a-12 (§3), termasuk penyesuaian terhadap hi-fi A-05 (§4). Yang perlu perhatian khusus:
   - **I5a-3:** setujui massal melewati semua item bertanda risiko, sesuai hi-fi RX-2;
   - **I5a-4:** alasan tolak memakai kode alasan dari konfigurasi, bukan teks bebas;
   - **I5a-9:** antrean redemption tidak dibatasi per database Accurate.

## 9. Langkah berikutnya (setelah disetujui)

1. Commit pekerjaan I-5 bila Anda minta.
2. Hi-fi A-22 Katalog Reward dan A-23 Form Reward beserta usulan kontraknya (rencana [37 §3](37-rencana-i5-reward.md)). Tidak dimulai sebelum I-5a disetujui.
