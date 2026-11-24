# EGAFOOD MEMBERSHIP & REWARDS — PHASE 3 (Bagian 3.4)
## Mesin Poin, Sinkron, Job, dan Kasus Uji

**Tanggal:** 23 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 23 November 2026, termasuk MP-1–MP-10 dan migrasi 0011
**Dasar:**
- Phase 1 A §2.5 (state accrual), §2.7 (revisi dan retur), §4.1–4.13 (integrasi Accurate); Phase 1 B §B5–B7 (alur sinkron, validasi, perhitungan, Contoh 1–5), §B9 (edge case).
- Bagian 3.1 ([17](17-phase-3-1-arsitektur-teknis.md)): adapter Accurate §5.1, River untuk job, strategi uji §10.
- Bagian 3.2 ([18](18-phase-3-2-skema-database.md)): tabel, constraint L1–L7, kunci konfigurasi §6.
- Bagian 3.3 ([19](19-phase-3-3-kontrak-api.md)): status transaksi member §2.1, izin checker §5.2.

**File:**
- [20-mesin-poin/model_acuan.py](20-mesin-poin/model_acuan.py): model acuan aturan §3–§4. Bukan kode aplikasi.
- [20-mesin-poin/skenario.yaml](20-mesin-poin/skenario.yaml): 21 skenario dengan angka yang diharapkan. Dipakai lagi sebagai data uji tetap (golden test) mesin poin Go di tahap I-3.
- [18-skema-sql/0011_engine_delta.sql](../backend/migrations/0011_engine_delta.sql): perubahan skema (§9). Sudah disetujui dan dipindah ke folder skema.
- [18-skema-sql/test/test_0011.sql](../backend/migrations/test/test_0011.sql): uji migrasi 0011.

---

## 1. Ringkasan

- **Satu fungsi evaluasi per DO.** Semua pemicu (revisi DO, faktur, retur, mapping, status database, klaim, proses ulang admin) memanggil fungsi yang sama. Fungsi ini menghitung target, lalu memposting selisih antara target dan yang sudah diposting. Karena itu, menjalankannya berkali-kali selalu menghasilkan keadaan akhir yang sama (TD-07).
- **Angka Contoh 1–5 Phase 1 terbukti.** Model acuan menghasilkan 1.000.000, 453.888, 408.500, rangkaian utang Contoh 4, dan klaim Contoh 5 hari ke-53. Ada 21 skenario lulus, termasuk 12 edge case dari Phase 1 B §B9.
- **Pemeriksa sudah diuji balik.** Delapan kesalahan sengaja dimasukkan ke model, dan setiap kesalahan langsung menggagalkan skenario yang tepat (§10).
- **Satu celah ditemukan dan ditutup.** Bila customer pada DO diganti setelah poin dipakai (EC-C5), utang poin harus tetap ada di member lama dan terlunasi dari DO berikutnya. Aturan awal saya tidak melunasinya. SC-21 sekarang menjaga kasus ini.
- **Sinkron hanya memakai operasi adapter yang VERIFIED** (dokumen 17 §5.1). Satu job menangani satu pasangan (database, entitas). Hal yang belum terverifikasi menjadi butir POC, tidak ditebak.
- **18 job River** dengan kunci unik, jadwal, dan perilaku saat gagal (§6).
- **Migrasi 0011:** 9 kolom dan 5 constraint. Lulus di PostgreSQL 17: 14/14 uji khusus, uji asap tetap 22/22, Down mengembalikan skema persis ke 0001–0010.
- **10 butir perlu keputusan (MP-1–MP-10)**, satu di antaranya perubahan aturan (MP-6). Rinciannya di §11.

---

## 2. Keputusan bisnis yang masih terbuka

Mesin poin dirancang agar keputusan berikut cukup diisi sebagai konfigurasi, tanpa mengubah kode. Go-live tetap menunggu semuanya diputuskan.

| Keputusan | Bentuk di mesin | Sampai diputuskan |
|---|---|---|
| OBD-04 basis aktivasi | `loyalty_programs.activation_basis`: `INVOICE_ISSUED`, `INVOICE_PAID`, `MANUAL` (§3.6) | Wajib diisi saat membuat program; tidak ada bawaan |
| OBD-05/05b sumber nilai | `loyalty_programs.value_source` | Rancangan ini merinci `DELIVERY_ORDER`. `SALES_INVOICE` memakai rumus yang sama atas baris faktur dan dirinci setelah P-11 |
| OBD-06 masa klaim | `loyalty_programs.claim_window_days` | Wajib diisi |
| OBD-09 kedaluwarsa | `expiry_policy`, `expiry_months` | Job kedaluwarsa tidak melakukan apa pun bila `NONE` |
| OBD-13 utang poin | Bucket `DEBT` dan urutan §4.4–4.5 (opsi a, MP-3) | Dipakai di uji; go-live menunggu keputusan |
| OBD-13c masa tunggu | `loyalty_programs.redemption_hold_days` (bawaan 0) | Dipakai di syarat aktivasi |
| OBD-28 pergantian pemilik toko | Periode mapping (TD-27) dan MP-6 | Mengikuti rekomendasi Phase 1 |
| OBD-34 reaktivasi database | Pilihan admin saat reaktivasi (§3.6) | Mengikuti rekomendasi Phase 1 |

---

## 3. Evaluasi satu DO

### 3.1 Pemicu

| Pemicu | Sumber | Job |
|---|---|---|
| Revisi DO baru (hash berbeda) | `accurate.sync` entitas DO | `points.evaluate_do` |
| Faktur atau retur yang terkait DO berubah | `accurate.sync` entitas faktur/retur | `points.evaluate_do` untuk setiap DO terkait |
| DO terdeteksi terhapus | `accurate.reconcile_deleted` | `points.evaluate_do` |
| Mapping LINKED, unmapping, SUSPENDED/aktif kembali | Verifikasi admin, maker-checker | `mapping.reassign` → `points.evaluate_do` |
| Database dinonaktifkan, diaktifkan kembali, jeda dibuka | Maker-checker database, konfigurasi produk | `points.evaluate_batch` |
| Waktu (masa tunggu selesai, validasi manual) | `points.activation_sweep`, aksi admin | `points.evaluate_do` |
| Proses ulang | Tombol admin (`delivery_orders:sync`) | `points.evaluate_do` |

Sinkron tidak pernah menulis ledger. Sinkron hanya menyimpan dokumen lalu mengantrekan evaluasi. Dengan begitu, satu-satunya penulis ledger dari DO adalah fungsi evaluasi.

### 3.2 Urutan validasi

Urutan Phase 1 B §B6.1 dipertahankan. Semua pemeriksaan dijalankan (tidak berhenti di kegagalan pertama), sehingga admin melihat seluruh alasan sekaligus. Hasilnya disimpan di `delivery_orders.last_evaluation` (MP-2).

| # | Pemeriksaan | Jika gagal |
|---|---|---|
| V1 | Database `ACTIVE` | Accrual PENDING menjadi `ON_HOLD` (`DATABASE_DEACTIVATED`). Accrual AVAILABLE tetap AVAILABLE (RDB-5) |
| V2 | DO tidak terhapus di sumber | Target 0 |
| V3 | Status dan approval DO bukan `DRAFT`, `UNAPPROVED`, `REJECTED` | Target 0 |
| V4 | Program aktif pada `trans_date` | Target 0 |
| V5 | Customer tidak dikecualikan pada `trans_date` (MP-7) | Target 0 |
| V6 | Mata uang IDR | `NEEDS_REVIEW` |
| V7 | Ada baris dengan produk program pada `trans_date` | Target 0 |
| V8 | Data nilai lengkap (harga, qty, pajak bila harga termasuk pajak) | `NEEDS_REVIEW`, tidak menebak |
| V9 | Ada pemilik (§3.5) | `UNCLAIMED` |
| V10 | Mapping `LINKED` | Tetap `PENDING`, aktivasi tertahan |

- **`NEEDS_REVIEW` membekukan accrual.** Accrual yang sudah ada tidak diubah sampai data diperbaiki di Accurate atau admin meninjaunya. Poin tidak dikurangi hanya karena satu revisi datanya rusak.
- **Database dengan pemrosesan poin `PAUSED`** (TD-25, misalnya produk program belum diisi) tidak dievaluasi sama sekali. DO tetap tersinkron dengan `last_evaluated_at` kosong, lalu `points.evaluate_batch` memprosesnya saat jeda dibuka.

### 3.3 Nilai dihitung

Semua angka memakai `NUMERIC` (Phase 1 B §B7.7). Pembulatan ke 2 desimal memakai half-up.

| Langkah | Rumus |
|---|---|
| Bruto baris | `qty × unit_price` |
| Diskon baris | `cash_discount` bila ada; jika tidak, `round(bruto × disc_percent / 100, 2)` |
| Neto baris | bruto − diskon baris |
| Alokasi diskon faktur | `round(diskon_faktur × neto_baris / Σ neto semua baris, 2)`. Sisa pembulatan masuk ke baris dengan neto terbesar; jika sama besar, ke nomor baris terkecil (MP-4) |
| Pajak (harga termasuk pajak) | Dikurangi `tax_amount` baris dari dokumen (TD-28). Tidak ada tarif di kode. Jika nilai pajak tidak ada → `NEEDS_REVIEW` |
| Nilai dihitung baris | Neto − alokasi − pajak, hanya untuk baris produk program; baris lain 0 |
| Nilai retur | Untuk setiap baris retur yang cocok dengan baris DO: `round(nilai_dihitung_baris × qty_retur / qty_baris, 2)` (OBD-31, MP-4) |
| Retur melebihi qty DO | Dibatasi ke qty DO dan `NEEDS_REVIEW` (EC-R10) |
| Nilai akhir | `max(Σ nilai dihitung − Σ nilai retur, 0)` |

**Koreksi kecil pada langkah antara Contoh 3 (Phase 1 B §B7.4).** Phase 1 menulis 50 × 9.077,78. Hasil kali itu 453.889,00, bukan 453.888,89. Angka 453.888,89 hanya keluar bila nilai dihitung baris dikalikan proporsi qty tanpa membulatkan harga per unit lebih dulu. Rumus di atas memakai cara kedua, dan hasil akhir Phase 1 tidak berubah: nilai 4.085.000,00 dan target 408.500.

### 3.4 Target dan versi aturan

- `target = floor(nilai_akhir × persentase / 100)`, sekali per DO (OBD-16).
- Versi aturan dipilih berdasarkan program, kategori member, dan `trans_date`, lalu disimpan di `point_accruals.rule_version_id` (TD-10). Perubahan persentase tidak menghitung ulang DO lama (EC-P9). Versi aturan baru dipilih hanya jika `trans_date` DO berubah (EC-U5) atau DO diklaim dari UNCLAIMED (MP-5).
- Persentase hanya ada di `point_rule_versions`. Angka 10 di skenario uji berasal dari PRD 9.2 dan hanya ada di data uji.

### 3.5 Pemilik

Pemilik di-resolve setiap evaluasi dari `(accurate_database_id, accurate_customer_id)` pada revisi terakhir (TD-30).

| Keadaan | Hasil |
|---|---|
| Ada mapping `LINKED` atau `SUSPENDED` untuk customer itu, dan `trans_date ≥ linked_at − claim_window_days` | Pemilik = member mapping itu |
| Tidak ada mapping, atau DO lebih tua dari jangkauan mapping | `UNCLAIMED`, `claim_deadline = trans_date + claim_window_days` |
| `UNCLAIMED` melewati `claim_deadline` | `EXPIRED_UNCLAIMED` (job `unclaimed.expire`), tanpa ledger |
| Customer pada DO diganti (EC-C5) | REVERSAL di member lama dan EARNING di member baru (atau UNCLAIMED), dalam satu transaksi |
| Unmapping (Phase 1 B §B4.3 butir 8) | Accrual yang belum siap ditukar menjadi `UNCLAIMED`; yang sudah siap ditukar tetap milik member lama (OBD-28). Tenggat dan cara klaimnya: MP-6 |

**Klaim (Contoh 5).** Saat mapping menjadi `LINKED`, job `mapping.reassign` mencari accrual `UNCLAIMED` customer itu yang **belum pernah dimiliki siapa pun** dan `trans_date ≥ tanggal link − claim_window_days`. Klaim memakai `UPDATE … WHERE membership_id IS NULL`, sehingga klaim ganda hanya menghasilkan satu penugasan (EC-P7). Jika total poin di atas `mapping.claim_approval_threshold_points`, klaim menjadi pengajuan `MAPPING_CLAIM_ABOVE_THRESHOLD` (RM-2), bukan langsung diposting.

### 3.6 State accrual dan aktivasi

State mengikuti diagram Phase 1 A §2.5. Bagi mesin, state menentukan bucket tempat target harus berada.

| State | Bucket target | Arti |
|---|---|---|
| `UNCLAIMED`, `EXPIRED_UNCLAIMED` | tidak ada ledger | Belum milik member mana pun |
| `PENDING`, `ON_HOLD` | PENDING | Tertunda; ON_HOLD tidak bisa aktif sampai dipulihkan |
| `AVAILABLE` | AVAILABLE | Siap ditukar |
| `ADJUSTED` | AVAILABLE | Siap ditukar, lalu target dikoreksi setelah aktivasi. Aplikasi member menampilkan "Dikoreksi" (dokumen 19 §2.1) |
| `REVERSED` | tidak ada (target 0) | Dibatalkan, termasuk target menjadi 0 |

**Syarat aktivasi (PENDING → AVAILABLE).** Semua syarat ini harus terpenuhi:

1. Lolos V1–V10, target > 0, dan bukan ON_HOLD.
2. Akun member `VERIFIED`. Member yang di-suspend tetap mengumpulkan poin, tetapi aktivasinya menunggu (EC-A5).
3. Basis aktivasi program:

| `activation_basis` | Syarat | Data |
|---|---|---|
| `INVOICE_ISSUED` | Status DO `INVOICED` (enum VERIFIED) dan tidak ada faktur terkait yang terhapus. `PARTIAL_INVOICED` tetap tertunda (OBD-29) | `delivery_orders.status`, faktur terkait |
| `INVOICE_PAID` | Syarat di atas, dan semua faktur terkait `is_paid = true`. `is_paid` kosong dianggap belum lunas (P-12) | `sales_invoices` lewat `sales_invoice_lines.delivery_order_id` (P-11) |
| `MANUAL` | `manually_validated_at` terisi oleh admin dengan izin `points.activation:approve` | Aksi admin |

4. Masa tunggu: `activation_eligible_since + redemption_hold_days ≤ sekarang`. Kolom `activation_eligible_since` diisi saat syarat 1–3 pertama kali terpenuhi, dan dikosongkan bila salah satunya gagal lagi.

**Setelah aktivasi.** Jika syarat basis aktivasi tidak terpenuhi lagi (faktur dihapus atau kembali belum lunas), accrual kembali ke PENDING lewat DEACTIVATION (B6.3, EC-D7). Perubahan target setelah aktivasi menjadikan state `ADJUSTED`. ON_HOLD kembali ke PENDING saat database diaktifkan kembali; DO yang berubah selama nonaktif diproses atau tidak sesuai pilihan admin saat reaktivasi (OBD-34).

---

## 4. Posting ledger

### 4.1 Counter dan invarian

Setiap accrual menyimpan counter dari posting mesin untuk **pemilik saat ini** (RD-3: adjustment manual tidak dihitung):

| Counter | Arti |
|---|---|
| `posted_pending` (P) | Σ ledger accrual ini di bucket PENDING |
| `posted_available` (A) | Σ ledger accrual ini di bucket AVAILABLE |
| `posted_debt` (D) | Σ ledger accrual ini di bucket DEBT |
| `posted_absorbed` (W) | Bagian pengurangan yang jatuh pada poin yang sudah kedaluwarsa. Tidak ada ledger-nya (EC-R8, MP-10) |

Invarian setelah setiap evaluasi: **P + A − D − W = target** (jika ada pemilik), dan P, A, D, W ≥ 0. Counter adalah cache dari ledger dan diperbarui dalam transaksi yang sama; `balance.reconcile` memeriksanya setiap hari.

### 4.2 Algoritma

```
evaluate(do):
  lock(do)                                   -- §4.7
  hasil = validasi V1..V10                   -- §3.2
  simpan hasil ke delivery_orders.last_evaluation
  jika NEEDS_REVIEW: selesai (accrual tidak diubah)
  target, state, pemilik = hitung(hasil)     -- §3.3–3.6
  jika accrual belum ada dan target = 0: selesai (MP-2)
  evaluation_no += 1; seq = 1
  jika pemilik berubah: posting(pemilik lama, target 0, REVERSED); counter direset untuk pemilik baru
  posting(pemilik, target, state)
  jika tidak ada baris ledger baru: evaluation_no dikembalikan (evaluasi tanpa perubahan tidak meninggalkan jejak)

posting(m, target, state):
  want_P = target jika state ∈ {PENDING, ON_HOLD} selain itu 0
  want_A = target jika state ∈ {AVAILABLE, ADJUSTED} selain itu 0
  dP = want_P − P;  dA = want_A − (A − D − W)
  jika dP < 0 < dA: pindah = min(−dP, dA)    → ACTIVATION: PENDING −pindah, lalu tambah_available(pindah)
  jika dA < 0 < dP: pindah = min(−dA, dP)    → DEACTIVATION: kurangi_available(pindah), lalu PENDING +pindah
  sisa dP > 0 → EARNING (posting pertama) atau ADJUSTMENT; dP < 0 → REVERSAL (target 0) atau ADJUSTMENT
  sisa dA > 0 → tambah_available; dA < 0 → kurangi_available
```

`EARNING` hanya untuk posting pertama ke seorang pemilik. Berikutnya `ADJUSTMENT`, dan `REVERSAL` bila target menjadi 0. Retur mengisi `related_document_no` dengan nomor retur (Contoh 3).

### 4.3 Mengurangi poin siap ditukar

Urutan pengurangan sebesar X dari satu accrual (Contoh 4, EC-U2, EC-D4, EC-R8):

1. **Lot accrual itu sendiri** yang masih tersisa. Ledger AVAILABLE −, konsumsi lot dicatat.
2. **Bagian yang sudah kedaluwarsa** dari lot accrual itu. W bertambah, tanpa ledger, sehingga retur atas poin yang sudah hangus tidak menimbulkan utang (EC-R8).
3. **Sisanya menjadi utang:** `DEBT_RECORDED` DEBT +sisa.
4. **Pelunasan langsung** dari poin siap ditukar lain milik member itu (§4.4).

### 4.4 Menambah poin siap ditukar dan melunasi utang

Urutan penambahan sebesar Y pada satu accrual:

1. **Hapus utang accrual itu sendiri** lebih dulu (DEBT −). Utang yang lahir dari koreksi turun hilang bila koreksinya dibatalkan (SC-06, SC-14).
2. **Kembalikan W.** Poin yang sudah kedaluwarsa tetap kedaluwarsa; W berkurang tanpa ledger.
3. **Sisanya** menjadi AVAILABLE + dan membentuk lot baru, lalu pelunasan utang dijalankan.

**Pelunasan utang (MP-3).** Setiap posting yang menambah poin siap ditukar menjalankan pelunasan dalam transaksi yang sama. Ini berlaku untuk posting dari aktivasi, koreksi naik, bonus, adjustment manual, dan pengembalian poin redemption. Untuk setiap utang member itu, dari yang tertua: `o = min(utang, available)`. Lalu dua baris ledger yang menunjuk accrual pemilik utang: `DEBT_OFFSET` AVAILABLE −o dan `DEBT_OFFSET` DEBT −o, ditambah konsumsi lot FIFO. Baris 8 Contoh 4 Phase 1 menjadi dua baris karena satu baris ledger = satu bucket.

Utang dihitung per **(member, accrual)**, bukan per pemilik accrual saat ini. Jika customer DO diganti setelah poin dipakai, utangnya tetap di member lama dan terlunasi dari DO member lama berikutnya (SC-21).

Selama utang > 0, saldo siap ditukar selalu 0 karena pelunasan berjalan langsung. Penukaran ditolak (EC-RD9).

### 4.5 Kedaluwarsa

- `points.expire_lots` membaca `point_lots` dengan `expires_at ≤ sekarang` dan sisa > 0. Per lot dibuat ledger `EXPIRATION` (source `EXPIRY`, kunci `EXPIRY:{lot_id}`), sisa lot menjadi 0, dan `lifetime_expired` bertambah.
- `expires_at` dihitung saat lot dibuat dari `expiry_policy` dan `expiry_months` program. Perubahan kebijakan berlaku untuk lot baru (EC-E2).
- Poin yang sudah dipotong untuk redemption tidak terpengaruh (EC-E1).

### 4.6 Idempotensi dan konkurensi

| Lapis | Mekanisme di mesin |
|---|---|
| L1–L3 | Constraint skema (dokumen 18 §7) |
| L4 Ledger | `idempotency_key = ACCRUAL:{accrual_id}:E{evaluation_no}:{seq}` (MP-1). Pelunasan dari sumber lain: `{kunci sumber}:OFFSET:{seq}`. Kedaluwarsa: `EXPIRY:{lot_id}` |
| L5 Konkurensi | Urutan kunci tetap untuk mencegah deadlock: (1) `pg_advisory_xact_lock` per DO; (2) `point_balances … FOR UPDATE` untuk semua member yang terlibat, urut `membership_id`; (3) baris accrual `FOR UPDATE`, urut `id`. Counter dibaca setelah langkah 2. Redemption dan job lain yang menyentuh saldo memakai langkah 2 dengan urutan yang sama |
| L6 Target-state | §4.2. Evaluasi ulang tanpa perubahan tidak menulis apa pun (SC-15) |
| L7 DB ganda | `UNIQUE (accurate_db_id)` |

Satu evaluasi = satu transaksi database. Worker yang mati di tengah evaluasi meninggalkan rollback penuh, dan retry River aman (EC-P6).

### 4.7 Rekonsiliasi saldo

`balance.reconcile` (harian) memeriksa empat hal dan **tidak memperbaiki otomatis**. Selisih apa pun menjadi peringatan untuk Finance dan Super Admin.

1. `point_balances` = Σ ledger per member dan bucket.
2. Σ sisa lot = saldo siap ditukar.
3. Counter accrual = Σ ledger mesin (pemilik saat ini).
4. P + A − D − W = target untuk setiap accrual yang punya pemilik.

---

## 5. Sinkron per database

### 5.1 Struktur

- **Satu job = satu (database, entitas)** (Phase 1 A §4.6). Kegagalan satu database tidak menular ke database lain (EC-X7).
- **Urutan per database:** customer → item → DO → faktur → retur. Ketergantungannya lunak; job entitas berikutnya tidak menunggu.
- **Customer tidak diambil satu per satu saat DO menunjuk customer yang belum tersinkron** (menyimpang dari Phase 1 B §B5.3). Adapter tidak punya operasi ambil-satu-customer yang terverifikasi. Selain itu, pemilik DO di-resolve dari `customer.id` pada DO dan tabel mapping, sehingga data customer tidak diperlukan untuk menghitung poin. Data customer menyusul di sinkron customer berikutnya.
- **Jadwal:** `accurate.sync_dispatch` berjalan tiap menit dan mengantrekan entitas yang jadwalnya sudah tiba. DO, faktur, retur, dan customer mengikuti `accurate_databases.sync_interval_minutes`; item sekali sehari.

### 5.2 Siklus satu entitas

| Langkah | Isi |
|---|---|
| 1 | Buka `sync_runs` (status `RUNNING`). Baca watermark |
| 2 | Pastikan sesi: `CheckSession`; jika tidak valid, `RefreshSession` atau `OpenDatabase` |
| 3 | `List…ChangedSince(watermark − sync.last_update_overlap_minutes)`, urut `lastUpdate` naik (dukungan urutan: P-05), halaman demi halaman |
| 4 | Untuk setiap ID: `Get…` detail. Simpan payload mentah dan hash. Hash sama dengan revisi terakhir → lewati (L2) |
| 5 | Hash berbeda → satu transaksi: revisi baru, baris, upsert dokumen, antrekan `points.evaluate_do` |
| 6 | Error per dokumen (data) → `sync_record_errors`, lanjut ke dokumen berikutnya |
| 7 | Semua halaman selesai → satu transaksi: watermark = `lastUpdate` terbesar yang terproses (bukan jam server), tutup `sync_runs` (`SUCCEEDED` atau `PARTIAL` bila ada error dokumen) |

- **Watermark tidak maju jika job berhenti di tengah.** Job yang diulang mengambil kembali dokumen yang sama, dan hash membuatnya aman (EC-P1, EC-P4).
- **Item** memakai `ListItems` penuh karena operasi item tidak punya filter perubahan yang terverifikasi. Hasilnya untuk layar produk program, bukan untuk perhitungan.
- **Webhook (Phase 2)** hanya mengantrekan sinkron untuk ID tertentu, tidak menggantikan polling.

### 5.3 Faktur dan retur

- Faktur dan retur menunjuk DO lewat **nomor DO di database yang sama** (field VERIFIED di Phase 1 A §4.1). Nomor dicocokkan ke `delivery_orders` per database dan hasilnya disimpan di `delivery_order_id`. Nomor tidak pernah dicocokkan lintas database (EC-R9).
- Nomor tidak ditemukan, atau cocok lebih dari satu DO → `NEEDS_REVIEW` dan antrean Finance. DO tidak diubah.
- Retur tanpa referensi (`NO_INVOICE`) atau retur faktur yang mencakup beberapa DO dengan item sama → `review_status = PENDING_REVIEW` (EC-R4, EC-R5).
- Setiap perubahan faktur atau retur mengantrekan `points.evaluate_do` untuk DO terkait. Retur yang dihapus membuat nilai retur hilang dari perhitungan, sehingga poin pulih (EC-R7).

### 5.4 Rekonsiliasi DO terhapus

| Lapis | Jendela | Jadwal |
|---|---|---|
| Harian | `trans_date` dalam `sync.reconcile_window_days` terakhir | Sekali sehari |
| Penuh | `sync.full_reconcile_window_days` terakhir (MP-9) | Tiap `sync.full_reconcile_interval_days` (TD-32, EC-D6) |

Cara: `ListDeliveryOrderIDs` untuk jendela itu dibandingkan dengan ID lokal. ID lokal yang tidak muncul dicek sekali lagi dengan `GetDeliveryOrder`. Hanya jika Accurate menyatakan dokumen tidak ada, DO ditandai `deleted_in_source` dan dievaluasi (target 0). Respons Accurate untuk DO terhapus menunggu P-04, dan sampai itu terverifikasi adapter `fixture` yang menentukannya.

**Faktur dan retur yang dihapus.** Adapter terverifikasi belum punya daftar ID untuk faktur dan retur. Sampai P-15 terverifikasi (§11, MP-8), penghapusan faktur hanya terdeteksi bila status DO ikut berubah. Penghapusan retur belum terdeteksi otomatis.

### 5.5 Backfill dan sinkron ulang rentang

- **Backfill saat aktivasi** dan **sinkron ulang rentang** (pengajuan `DATABASE_RESYNC_RANGE`) memakai `ListDeliveryOrderIDs` dengan filter `transDate` (VERIFIED di Phase 1 A §4.1; format nilai P-05), lalu `GetDeliveryOrder` per ID melalui langkah 4–5 di atas.
- Backfill mulai dari `accurate_databases.backfill_from_date`, dijalankan bertahap di luar jam kerja (Phase 1 A §4.5).
- Watermark entitas tidak diubah oleh backfill atau sinkron ulang rentang.

### 5.6 Batas laju dan sesi

- Satu token bucket dan satu semaphore **per akun Accurate**, dibagi ke semua database akun itu (TD-21). Target 5 panggilan per detik dan 5 paralel dari batas resmi 8. Nilai ini konfigurasi teknis di environment, bukan `system_settings`.
- Redirect 308 diikuti hanya ke host berakhiran `.accurate.id`, dengan header `Authorization` dan `X-Session-ID` diteruskan, lalu host tersimpan diperbarui (TD-20).
- Respons HTTP 200 dengan `{"s": false}` diperlakukan sebagai error.

### 5.7 Penanganan error

| Kelas (Phase 1 A §4.10) | Tindakan job | Status | Retry |
|---|---|---|---|
| Auth (`invalid_token`, 401) | Perbarui token sekali | Gagal → akun `AUTH_ERROR`, semua job akun dihentikan | Tidak, sampai akun dihubungkan ulang |
| Scope | — | Akun `SCOPE_ERROR` | Tidak |
| Sesi | `RefreshSession` atau `OpenDatabase`, lalu ulang langkah | Gagal → database `SESSION_ERROR` | Ya |
| Host 308 | Ikuti redirect, perbarui host | — | Tidak perlu |
| Batas laju | Tunda job (snooze) dengan backoff dan jitter; tidak dihitung sebagai gagal | — | Ya, tanpa batas percobaan |
| Sementara (502/503/504, timeout) | Retry eksponensial | Setelah 5 kali: `sync_runs` `FAILED`, peringatan | 5 kali |
| Data | `sync_record_errors`, dokumen lain lanjut | `sync_runs` `PARTIAL` | Tombol "Coba ulang" (`sync_logs:sync`) |
| Lisensi | Hentikan sinkron database itu | `LICENSE_EXPIRED`, peringatan | Tidak |

Kode error batas laju dari Accurate belum diketahui (P-06). Sampai diketahui, adapter `fixture` yang mensimulasikannya.

---

## 6. Katalog job

Semua job memakai River di PostgreSQL. Kunci unik mencegah dua job yang sama berjalan bersamaan. Tabel River dibuat oleh alat migrasi River (versi dipatok) di tahap I-1, terpisah dari migrasi aplikasi.

| Job | Pemicu / jadwal | Kunci unik | Isi | Gagal |
|---|---|---|---|---|
| `accurate.token_refresh` | Harian | akun | Perbarui token yang habis dalam waktu dekat (berlaku 15 hari) | Akun `AUTH_ERROR`, peringatan |
| `accurate.discover` | Hubungkan akun, tombol "Muat ulang daftar database" | akun | `ListDatabases`, upsert, tandai `DISCOVERY_MISSING` | Retry 5 kali |
| `accurate.sync_dispatch` | Tiap menit | — | Antrekan `accurate.sync` yang jadwalnya tiba | — |
| `accurate.sync` | Jadwal, manual, webhook | database + entitas | §5.2 | §5.7 |
| `accurate.reconcile_deleted` | Harian; penuh berkala | database + lapis | §5.4 | Retry 5 kali |
| `accurate.resync_range` | Persetujuan checker; aktivasi (backfill) | database | §5.5 | Retry 5 kali, bisa dilanjutkan |
| `points.evaluate_do` | §3.1 | DO | §3–§4, satu transaksi | Retry 5 kali, lalu masuk "Perlu ditinjau" |
| `points.evaluate_batch` | Jeda dibuka, database dinonaktifkan atau diaktifkan kembali | database + alasan | Antrekan `points.evaluate_do` bertahap | Retry |
| `points.activation_sweep` | Berkala | — | Accrual PENDING yang masa tunggunya selesai → evaluasi | Retry |
| `points.expire_lots` | Harian | — | §4.5; tidak berjalan bila semua program `NONE` | Retry |
| `points.expiry_reminder` | Harian | — | Notifikasi lot yang akan kedaluwarsa dalam `points.expiry_reminder_days` | Retry |
| `unclaimed.expire` | Harian | — | UNCLAIMED lewat tenggat → `EXPIRED_UNCLAIMED` | Retry |
| `mapping.reassign` | Mapping LINKED, unmapping disetujui, SUSPENDED/aktif kembali | mapping | Klaim (§3.5) atau lepas, lalu `points.evaluate_do` | Retry |
| `mapping.document_due` | Harian | — | Batas dokumen member lewat → tanpa tanggapan (RM-3) | Retry |
| `outbox.dispatch` | Terus-menerus | event | Kirim notifikasi dan push (TD-14) | Retry, lalu dicatat gagal |
| `uploads.cleanup` | Berkala | — | Tiket unggah kedaluwarsa dan file-nya dihapus | Retry |
| `balance.reconcile` | Harian | — | §4.7 | Peringatan |
| `ops.health_alerts` | Berkala | — | Umur data per database, sinkron gagal berulang (dokumen 17 §9) | — |

Semua jadwal berkala (kecuali yang bersumber dari `system_settings`) adalah konfigurasi teknis di environment.

---

## 7. Konfigurasi

Kunci baru `system_settings` (MP-9). Seperti kunci lain, migrasi tidak mengisinya. Fitur yang membutuhkannya menolak berjalan bila kosong (dokumen 18 §6).

| Kunci | Dipakai | Contoh nilai |
|---|---|---|
| `sync.full_reconcile_window_days` | Rekonsiliasi penuh (TD-32) | 365 |
| `sync.full_reconcile_interval_days` | Rekonsiliasi penuh | 7 |
| `points.expiry_reminder_days` | Pengingat kedaluwarsa | Belum ditentukan; dibutuhkan hanya jika OBD-09 ≠ `NONE` |
| `uploads.ticket_ttl_minutes` | Tiket unggah (migrasi 0010) | 30 |

Kunci lama yang dipakai mesin: `sync.last_update_overlap_minutes`, `sync.reconcile_window_days`, `mapping.claim_approval_threshold_points`, `mapping.document_due_days`.

---

## 8. Kasus uji

### 8.1 Skenario mesin poin

| ID | Isi | Hasil kunci |
|---|---|---|
| SC-01 | Contoh 1 | EARNING +1.000.000, ACTIVATION −/+, tukar 850.000 → siap ditukar 150.000 |
| SC-02 | Contoh 2 | 4.538.888,89 → 453.888 |
| SC-03 | Contoh 3 | Retur 453.888,89, nilai 4.085.000,00, ADJUSTMENT −45.388 |
| SC-04 | Contoh 4 | ADJUSTMENT −150.000, utang 50.000, pelunasan dari DO 70.000 → 20.000 |
| SC-05 | Koreksi naik setelah utang lunas | ADJUSTMENT +200.000 → 220.000 |
| SC-06 | Koreksi naik saat utang belum lunas | Utang −50.000, AVAILABLE +150.000 |
| SC-07 | Contoh 5 | Hari ke-53 dari 90 bisa diklaim; hari ke-91 tidak |
| SC-08 | EC-U1 | ADJUSTMENT PENDING +50.000 |
| SC-09 | EC-D2, EC-D8 | REVERSAL PENDING |
| SC-10 | EC-D3 | REVERSAL AVAILABLE |
| SC-11 | EC-D4 | REVERSAL −150.000, utang 850.000 |
| SC-12 | EC-R8 | Retur setelah kedaluwarsa: tanpa ledger, tanpa utang |
| SC-13 | EC-C5 saat tertunda | REVERSAL di member lama, EARNING di member baru |
| SC-14 | EC-D7, B6.3 | DEACTIVATION dengan utang 850.000, lalu ACTIVATION menghapus utang |
| SC-15 | EC-P5, EC-U6 | Evaluasi ulang tanpa perubahan: tidak ada entri |
| SC-16 | RDB-5 | ON_HOLD tanpa entri |
| SC-17 | EC-U14 | Harga kosong → `NEEDS_REVIEW` |
| SC-18 | EC-R10 | Retur melebihi DO → `NEEDS_REVIEW` |
| SC-19 | TD-28 | Pajak dari dokumen; pajak kosong → `NEEDS_REVIEW` |
| SC-20 | MP-4 | Sisa pembulatan alokasi jatuh ke satu baris |
| SC-21 | EC-C5 setelah poin ditukar | Utang tetap di member lama dan lunas dari DO berikutnya |

Setiap langkah juga memeriksa invarian: saldo = Σ ledger, tidak ada saldo negatif, Σ sisa lot = saldo siap ditukar, P + A − D − W = target, utang per accrual cocok dengan saldo utang, dan kunci ledger unik.

### 8.2 Pemetaan edge case ke lapisan uji

Lapisan mengikuti dokumen 17 §10. "Skenario" = `skenario.yaml`. "Integrasi" = Go dengan PostgreSQL nyata. "Fixture" = adapter `fixture`.

| Kelompok | Edge case | Lapisan | Tahap |
|---|---|---|---|
| Perhitungan | Contoh 1–5, EC-U1, EC-U3, EC-U12, EC-U14, EC-R1, EC-R2, EC-R3, EC-R6, EC-R10, EC-X9 | Skenario + unit Go | I-3 |
| Koreksi dan utang | EC-U2, EC-U4, EC-U7, EC-D2, EC-D3, EC-D4, EC-D7, EC-D8, EC-R7, EC-R8, EC-C5 | Skenario + integrasi | I-3 |
| Pemilik dan klaim | EC-C1, EC-C4, EC-C8, EC-C11, EC-A3, EC-P7, Contoh 5 | Integrasi | I-3, I-4 |
| Validasi | EC-U5, EC-U8, EC-U11, EC-U13, EC-X2, EC-X3, EC-CF1, EC-CF2, EC-P9 | Integrasi | I-3 |
| Idempotensi | EC-P1, EC-P4, EC-P5, EC-U6 | Fixture: sinkron ulang 3×, saldo tidak berubah | I-2, I-3 |
| Konkurensi | EC-P2, EC-P6, EC-RD2 | Integrasi: dua worker paralel, worker dimatikan di tengah | I-3, I-5 |
| Antrean | EC-P3 | Integrasi River: job kedua ditolak | I-2 |
| Faktur | EC-U9, EC-U10 | Fixture | I-3 |
| Retur review | EC-R4, EC-R5, EC-R9 | Fixture | I-2 |
| Database | EC-X1, EC-X4, EC-X5, EC-X6, EC-X7, EC-X8, EC-X10, EC-X11, EC-P8, EC-P13 | Fixture + integrasi | I-2 |
| Integrasi Accurate | EC-I1, EC-I2, EC-I3, EC-I4, EC-I5, EC-D1, EC-D5, EC-D6 | Fixture (skenario sesi gagal, akun putus, DO terhapus) | I-2; perilaku nyata di I-7 |
| Customer | EC-C2, EC-C3, EC-C6, EC-C7, EC-C9, EC-C10, EC-C12, EC-C13 | Integrasi | I-4 |
| Redemption | EC-RD1, EC-RD3, EC-RD4, EC-RD5, EC-RD6, EC-RD7, EC-RD8, EC-RD9, EC-RD10, EC-P10, EC-E1 | Integrasi + E2E | I-5 |
| Akun dan konfigurasi | EC-A1, EC-A2, EC-A4, EC-A5, EC-E2, EC-P11, EC-P12 | Integrasi | I-3, I-4 |
| Rekonsiliasi | Σ ledger = saldo | Job harian + uji | I-3 |

---

## 9. Perubahan skema (migrasi 0011)

| Perubahan | Alasan |
|---|---|
| `point_accruals.evaluation_no` | Kunci ledger per evaluasi (MP-1) |
| `point_accruals.posted_absorbed` | Bagian kedaluwarsa yang terserap retur (EC-R8, MP-10) |
| `point_accruals.activation_eligible_since` | Masa tunggu aktivasi (OBD-13c) |
| `point_accruals.manually_validated_at`, `manually_validated_by_admin_id` | Basis aktivasi `MANUAL` |
| CHECK `posted_pending ≥ 0`, `posted_available ≥ 0` | Invarian §4.1 dijaga juga oleh database |
| `delivery_orders.last_evaluation`, `last_evaluated_at` + indeks DO belum dievaluasi | Hasil V1–V10 per DO (MP-2) dan proses saat jeda dibuka |
| `excluded_customers.effective_from`, `effective_to` + EXCLUDE tumpang tindih | Pengecualian berperiode (MP-7) |
| `REVOKE DELETE` pada `eligible_products`, `excluded_customers` | Riwayat konfigurasi tidak hilang (MP-7) |

Kunci idempotensi tidak butuh perubahan kolom karena `idempotency_key` sudah bertipe teks.

---

## 10. Pemeriksaan

| Pemeriksaan | Hasil |
|---|---|
| `python model_acuan.py` | **21 dari 21 skenario lulus** |
| Uji balik pemeriksa (8 kesalahan sengaja) | **8 dari 8 tertangkap.** Tanpa penyerapan kedaluwarsa → SC-12 gagal. Tanpa hapus utang sendiri → SC-06, SC-14. Tanpa pelunasan → SC-04, SC-05. Target dibulatkan biasa → SC-02. Retur pakai harga per unit dibulatkan → SC-03. Sisa alokasi dibuang → SC-20. Tanpa pasangan aktivasi → SC-01, SC-04, SC-14. Pelunasan hanya untuk pemilik saat ini → SC-21 |
| Migrasi 0001–0011 Up di PostgreSQL 17 (cluster sementara, satu transaksi per file) | Lulus |
| Uji asap skema (`18-skema-sql/test/smoke_test.sql`) setelah 0011 | **22 dari 22** |
| `18-skema-sql/test/test_0011.sql` | **14 dari 14** (kunci baru, counter, validasi manual, JSON evaluasi, periode tumpang tindih, hapus ditolak) |
| Down 0011 | Skema identik dengan 0001–0010 (dibandingkan lewat `pg_dump`), lalu Up ulang lulus |

Uji memakai cluster PostgreSQL sementara di folder kerja sesi, bukan layanan PostgreSQL Anda.

---

## 11. Hal yang perlu keputusan

| No | Usulan | Rekomendasi |
|---|---|---|
| MP-1 | Format kunci ledger `ACCRUAL:{accrual_id}:E{evaluation_no}:{seq}` dan kolom `evaluation_no`, mengganti format Phase 1 L4 `ACCRUAL:{id}:REV:{rev}:{bucket}` | Ya. Format lama bertabrakan saat satu revisi menghasilkan dua baris di bucket yang sama (utang dan pelunasan), saat pemilik berganti, dan saat evaluasi dipicu oleh hal selain revisi DO (faktur, mapping, masa tunggu) |
| MP-2 | Hasil validasi disimpan di `delivery_orders.last_evaluation`; accrual dibuat hanya saat target pertama kali > 0 | Ya. Phase 1 B §B6.1 menaruhnya di accrual, tetapi itu membuat satu accrual untuk setiap DO tanpa produk program di semua database |
| MP-3 | Utang poin dengan pelunasan langsung (urutan §4.3–4.4), utang per (member, accrual), penukaran ditolak saat ada utang | Ya untuk pengembangan dan uji. Ini opsi a OBD-13 (Contoh 4); go-live tetap menunggu OBD-13 |
| MP-4 | Sisa pembulatan alokasi ke baris neto terbesar; nilai retur proporsional qty tanpa harga per unit dibulatkan | Ya. Hasil akhir Contoh 3 tetap 408.500; hanya langkah antara di Phase 1 yang dikoreksi (§3.3) |
| MP-5 | Potensi poin UNCLAIMED memakai aturan umum (kategori kosong); saat diklaim, aturan dipilih ulang dengan kategori member | Ya. Kategori belum diketahui sebelum ada member. Akibatnya, potensi yang tampil di admin bisa berbeda dari poin akhir |
| MP-6 | **Perubahan aturan.** Accrual yang menjadi UNCLAIMED karena unmapping mendapat tenggat `max(trans_date, tanggal unmapping) + claim_window_days`, dan **tidak diklaim otomatis** oleh mapping berikutnya. Admin menetapkannya lewat layar transaksi belum diklaim (`unclaimed:approve`) | Ya. Tanpa ini, DO lama langsung kedaluwarsa saat unmapping. Klaim otomatis juga bisa salah: unmapping karena salah mapping (poin milik pemilik yang benar) dan karena toko pindah tangan (poin milik pemilik lama, EC-C11) tidak bisa dibedakan oleh sistem |
| MP-7 | Konfigurasi tidak memicu hitung ulang otomatis. Evaluasi ulang DO lama memakai konfigurasi yang berlaku pada `trans_date`. Customer dikecualikan diberi periode; produk program dan pengecualian tidak bisa dihapus, hanya diakhiri | Ya. Tanpa periode, menambah pengecualian hari ini akan membatalkan poin DO lama saat DO itu kebetulan direvisi |
| MP-8 | Tambah POC **P-15**: daftar ID dan filter `transDate` di `sales-invoice/list.do` dan `sales-return/list.do`, serta respons `detail.do` untuk faktur/retur terhapus. Setelah terverifikasi, adapter mendapat `ListSalesInvoiceIDs` dan `ListSalesReturnIDs` | Ya. Tanpa itu, faktur atau retur yang dihapus di Accurate tidak selalu terdeteksi (§5.4) |
| MP-9 | Empat kunci konfigurasi baru (§7). Batas laju, retry, dan jadwal job sebagai konfigurasi teknis di environment | Ya |
| MP-10 | Kolom `posted_absorbed`, `activation_eligible_since`, dan validasi manual (§9) | Ya |

---

## 12. Risiko

| Risiko | Dampak | Penanganan |
|---|---|---|
| Field respons `detail.do` berbeda dari dugaan (P-01) | Rumus §3.3 tidak bisa diisi | Mapper ditulis setelah POC. Data yang tidak ada → `NEEDS_REVIEW`, tidak ditebak |
| Faktur atau retur terhapus tidak terdeteksi (P-15) | Poin aktif tetap ada setelah faktur dibatalkan | MP-8; rekonsiliasi saldo dan laporan Finance sebagai pengaman sementara |
| Respons DO terhapus belum diketahui (P-04) | Salah tandai DO sebagai terhapus | DO ditandai hanya bila `GetDeliveryOrder` menyatakan tidak ada, bukan saat gagal karena hal lain |
| Zona waktu `lastUpdate` dan urutan hasil (P-05) | Dokumen terlewat | Overlap watermark dan rekonsiliasi berlapis |
| Cakupan batas laju (P-06) | Sinkron melambat atau ditolak | Batas konservatif per akun; ditunda, tidak dihitung gagal |
| OBD-13 diputuskan selain opsi a | Urutan §4.3–4.4 berubah | Urutan terisolasi di satu modul dan dijaga skenario; keputusan lain cukup mengganti skenario yang diharapkan |

---

## 13. Persetujuan

**Disetujui** Product Owner pada 23 November 2026: rancangan mesin poin, sinkron, katalog job, dan kasus uji; migrasi 0011 (perubahan pada skema 3.2); serta MP-1 sampai MP-10. MP-6 (tenggat dan klaim accrual hasil unmapping) dicatat sebagai perubahan aturan di [03 §12](03-phase-2-1-ux-foundation.md). Butir POC P-15 (MP-8) masuk daftar verifikasi Phase 1 A §4.12. Go-live tetap menunggu OBD-13 (MP-3).

Yang diajukan:

1. Rancangan mesin poin (§3–§4), sinkron (§5), katalog job (§6), dan kasus uji (§8) beserta `model_acuan.py` dan `skenario.yaml`.
2. Usulan perubahan skema 0011 (§9). Ini perubahan pada skema 3.2 yang sudah disetujui.
3. Usulan MP-1 sampai MP-10. MP-6 adalah perubahan aturan Phase 1 B §B4.3 butir 8 dan akan dicatat di [03 §12](03-phase-2-1-ux-foundation.md) bila disetujui.

## 14. Langkah berikutnya (setelah disetujui)

Phase 3 desain teknis selesai. Sebelum tahap I-1 (Fondasi) dimulai, saya akan menanyakan folder proyek permanen, karena kode tidak boleh disimpan di folder sementara sesi ini (dokumen 17 §11). Setelah itu I-1 dikerjakan sesuai dokumen 17 §12, diakhiri demo dan persetujuan sebelum I-2.
