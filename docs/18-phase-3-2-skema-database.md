# EGAFOOD MEMBERSHIP & REWARDS — PHASE 3 (Bagian 3.2)
## Skema Database

**Tanggal:** 23 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 23 November 2026, termasuk SK-1–SK-11
**Dasar:**
- Phase 1 A §5 (ERD), §6 (desain database), §4.9 (lapisan anti-poin-ganda), §2.5 (state machine); B §B7 (Contoh 1–5); TD-01–TD-32 (dikonfirmasi lewat TA-2).
- Bagian 3.1 yang sudah disetujui ([17](17-phase-3-1-arsitektur-teknis.md)), terutama §1.1 (aturan untuk hal yang belum diputuskan) dan §1.3 (perubahan dari Phase 2).
- Keputusan Phase 2 di [03 §12](03-phase-2-1-ux-foundation.md) dan dokumen 12–16 (RX, RM, RD, RDB, RO).

**DDL:** [18-skema-sql/](../backend/migrations/) berisi 11 file migrasi berurutan beserta uji asap. Migrasi 0010 ditambahkan dari kontrak API Bagian 3.3 ([19 §7](19-phase-3-3-kontrak-api.md)), dan 0011 dari mesin poin Bagian 3.4 ([20 §9](20-phase-3-4-mesin-poin-sinkron-job.md)); keduanya disetujui 23 November 2026. Saat tahap I-1, file ini dipindah apa adanya ke `backend/migrations/` (format goose).

---

## 1. Ringkasan

- **51 tabel dalam 9 migrasi** (menjadi 53 tabel dalam 11 migrasi setelah 0010 dari Bagian 3.3 dan 0011 dari Bagian 3.4; 0011 tidak menambah tabel). Semuanya diturunkan dari daftar tabel Phase 1 A §6.2, ditambah tabel yang dibutuhkan keputusan Phase 2 (§4).
- **Lapisan anti-poin-ganda L1–L7 Phase 1 menjadi constraint database.** Semuanya sudah diuji (§7).
- **Hal yang belum diputuskan tidak diberi nilai bawaan.** Basis aktivasi, sumber nilai, dan masa berlaku poin wajib diisi saat program dibuat. Tidak ada jawaban bisnis yang tertanam di skema.
- **Kolom yang isinya bergantung pada POC boleh kosong dan diberi tanda.** Jika data wajib untuk perhitungan tidak ada, DO menjadi `NEEDS_REVIEW`, bukan dihitung dengan tebakan (R-02).
- **Hasil uji:** semua migrasi diterapkan di PostgreSQL 17; uji asap **22 dari 22 lulus** (§8). Uji menemukan satu bug yang sudah diperbaiki.

---

## 2. Konvensi

Mengikuti Phase 1 A §6.1 tanpa perubahan, dengan rincian berikut:

| Item | Keputusan |
|---|---|
| ID | `BIGINT GENERATED ALWAYS AS IDENTITY`. Tabel yang terlihat di API punya `public_id UUID` (TD-22) yang dibuat aplikasi sebagai UUIDv7 (SK-7) |
| Uang | `NUMERIC(18,2)`. Kuantitas `NUMERIC(18,4)`. Persentase `NUMERIC(7,4)` **dalam persen** (10.0000 = 10%) |
| Poin | `BIGINT`, bertanda di ledger |
| Status | `TEXT` + `CHECK`. Kode bahasa Inggris di database; label Indonesia hanya di aplikasi (SK-1) |
| Periode | Tanggal mulai inklusif, tanggal akhir eksklusif (`[)`). Tumpang tindih ditolak dengan exclusion constraint |
| Append-only | Ledger, audit log, riwayat mapping, riwayat redemption, mutasi stok, konsumsi lot, payload mentah, dan revisi DO. Dijaga dua lapis: trigger yang menolak `UPDATE`/`DELETE`/`TRUNCATE`, dan role aplikasi tanpa hak `UPDATE`/`DELETE` |
| Tidak dihapus | DO, faktur, retur, accrual, saldo, lot, redemption, approval, member, dan mapping. Role aplikasi tidak punya hak `DELETE` |
| `updated_at` | Diisi trigger, bukan aplikasi |
| Rahasia | Token, host, sesi Accurate, dan rahasia TOTP disimpan sebagai `BYTEA` terenkripsi (envelope, dokumen 17 §8.2). Refresh token dan kode OTP hanya disimpan sebagai hash |

---

## 3. Urutan migrasi

| File | Isi | Tabel |
|---|---|---|
| [0001_platform](../backend/migrations/0001_platform.sql) | Ekstensi `btree_gist`, fungsi `forbid_mutation`, `set_updated_at` | — |
| [0002_admin](../backend/migrations/0002_admin.sql) | Admin, sesi BFF, RBAC, audit, konfigurasi, daftar alasan | `admin_users`, `admin_sessions`, `roles`, `permissions`, `role_permissions`, `admin_user_roles`, `audit_logs`, `system_settings`, `reason_codes` |
| [0003_integration](../backend/migrations/0003_integration.sql) | Akun dan database Accurate, data scope, sinkron, payload mentah, master customer/item | `accurate_accounts`, `accurate_databases`, `admin_data_scopes`, `sync_cursors`, `sync_runs`, `accurate_raw_documents`, `sync_record_errors`, `accurate_customers`, `accurate_items`, `excluded_customers` |
| [0004_transactions](../backend/migrations/0004_transactions.sql) | DO dan revisinya, faktur, retur | `delivery_orders`, `delivery_order_revisions`, `delivery_order_lines`, `sales_invoices`, `sales_invoice_lines`, `sales_returns`, `sales_return_lines` |
| [0005_membership](../backend/migrations/0005_membership.sql) | Member, perangkat, sesi, OTP, mapping, bukti, relasi distributor–agen | `member_users`, `memberships`, `member_devices`, `member_sessions`, `otp_requests`, `membership_customer_mappings`, `mapping_evidence`, `mapping_history`, `distributor_agent_relations` |
| [0006_points](../backend/migrations/0006_points.sql) | Program, produk program, aturan, accrual, ledger, saldo, lot | `loyalty_programs`, `eligible_products`, `point_rule_versions`, `point_accruals`, `point_ledger`, `point_balances`, `point_lots`, `point_lot_consumptions` |
| [0007_rewards](../backend/migrations/0007_rewards.sql) | Katalog, redemption, stok | `reward_categories`, `rewards`, `redemptions`, `redemption_status_history`, `reward_stock_movements` |
| [0008_approval_notification](../backend/migrations/0008_approval_notification.sql) | Mesin approval, outbox, notifikasi | `approval_requests`, `outbox_events`, `notifications` |
| [0009_grants](../backend/migrations/0009_grants.sql) | Hak role aplikasi | — |
| [0010_api_delta](../backend/migrations/0010_api_delta.sql) | Dari kontrak API (dokumen 19 §7, AP-1–AP-3): purpose OTP `AUTH/CHANGE_PHONE/DELETE_ACCOUNT` dan `public_id` OTP, `notifications.category`, pengaturan notifikasi, tiket unggah | `member_notification_preferences`, `upload_tickets` |
| [0011_engine_delta](../backend/migrations/0011_engine_delta.sql) | Dari mesin poin (dokumen 20 §9, MP-1, MP-2, MP-7, MP-10): `evaluation_no`, `posted_absorbed`, masa tunggu dan validasi manual di accrual; hasil evaluasi di DO; customer dikecualikan berperiode; produk program dan pengecualian tidak bisa dihapus | — |

FK yang menunjuk ke tabel di migrasi berikutnya ditambahkan dengan `ALTER TABLE` di migrasi tujuan, misalnya ledger → redemption (0007) dan ledger → approval (0008).

---

## 4. Perubahan terhadap Phase 1 A §6.2

### 4.1 Dari keputusan Phase 2

| Keputusan | Perubahan skema |
|---|---|
| QR Member dihapus | Tidak ada kolom QR |
| Status mapping "Menunggu dokumen member" (RM-3/RM-4) | Status `WAITING_MEMBER_DOCUMENT`; kolom `document_requested_at`, `document_due_at`, `document_request_note` (pesan admin untuk M-09b), `no_response` (penanda "Tidak ada balasan"). Tabel baru `mapping_evidence` dengan `submission_round` untuk membedakan bukti awal dari dokumen tambahan |
| Alasan penolakan dikelola admin (RM-6) | Tabel `reason_codes` (untuk penolakan mapping, penolakan redemption, adjustment) |
| Maker-checker untuk 9 jenis aksi (RM-2, RD-2, RDB-2, Phase 1) | Satu tabel `approval_requests`: maker ≠ checker dijaga `CHECK`, satu pengajuan berjalan per objek dan aksi dijaga indeks unik |
| Adjustment manual tidak dihitung sebagai posting mesin (RD-3) | Kolom `source_type` di ledger. Posting mesin = `ACCRUAL`; adjustment = `MANUAL_ADJUSTMENT` dengan `approval_request_id`. Kolom `posted_*` di accrual hanya diperbarui mesin |
| Tolak redemption boleh tanpa mengembalikan stok (RX-4) | `redemptions.rejected_restock` wajib diisi saat ditolak. Mutasi stok hanya dicatat jika stok dikembalikan |
| Antrean redemption terlama dulu (RX-1) | Indeks `(status, requested_at)` |
| Poin "Ditahan sementara" (RDB-5) | State `ON_HOLD` dengan `hold_reason` wajib (`DATABASE_DEACTIVATED`, `MAPPING_CONFLICT`) |
| Status database di A-02 | `integration_status` menambah `DEACTIVATED` (beda dari "Belum aktif"); `point_processing_status` + alasan jeda (SK-4) |
| Ditukar dan Beredar per perusahaan (RO-3) | `point_lots.accurate_database_id` = asal poin |
| Sinkron ulang rentang tanggal (RDB-2) | `sync_runs.trigger_type = RESYNC_RANGE` dengan `range_from`/`range_to` |
| Overview (dokumen 16 §3.2) | Tidak ada tabel ringkasan; dihitung dari tabel transaksi dengan indeks yang ada (SK-10) |

### 4.2 Dari Phase 1 B dan dokumen 17

| Sumber | Perubahan skema |
|---|---|
| TD-23 `point_type` | Kolom di ledger, saldo (bagian dari PK), dan lot. Nilai yang diizinkan baru `REWARD` |
| TD-29 jenis entri | Semua 11 jenis entri di `CHECK` ledger |
| Contoh 4 (point debt) | Bucket `DEBT` di ledger, `point_balances.point_debt`, `point_accruals.posted_debt`. Perilakunya tetap menunggu OBD-13 |
| TD-30 customer pada DO diganti | `delivery_order_revisions.accurate_customer_id` per revisi |
| TD-31 fingerprint lintas DB | `delivery_orders.fingerprint` + indeks (alert, bukan unik) |
| TD-27 periode mapping | `linked_at`, `unlinked_at` + `CHECK` urutan |
| OBD-05b sumber nilai | `loyalty_programs.value_source` dan `point_accruals.value_source` |
| OBD-13 masa tunggu redemption | `loyalty_programs.redemption_hold_days`, bawaan 0 (dokumen 17 §1.2) |
| Dokumen 17 §5.2 data contoh | `accurate_raw_documents.source` (`ACCURATE` / `FIXTURE`) |
| Dokumen 17 §6.1 BFF | Tabel `admin_sessions` |
| TD-28 pajak dari dokumen | `delivery_order_lines.tax_amount` dan `tax_base_amount` (DPP), keduanya dari dokumen |

---

## 5. Kolom yang menunggu POC atau keputusan

| Kolom | Menunggu | Perilaku sampai diputuskan |
|---|---|---|
| `delivery_orders.inclusive_tax`, `taxable`, `header_cash_discount`; `delivery_order_lines.unit_price`, `disc_percent`, `cash_discount`, `tax_amount`, `tax_base_amount` | P-01 (field `detail.do`) | Boleh NULL. Mapper diisi setelah POC. Data wajib yang tidak ada → `NEEDS_REVIEW` |
| `sales_invoice_lines.delivery_order_number` | P-11 (relasi faktur–DO) | Boleh NULL |
| `sales_invoices.prime_owing`, `is_paid`, `last_payment_date` | P-12 (status lunas) | Boleh NULL; `is_paid` NULL berarti belum pasti |
| `accurate_accounts.accurate_user_id` | POC OAuth | Disimpan sebagai teks |
| `loyalty_programs.activation_basis` | OBD-04 | Wajib diisi, tanpa bawaan |
| `loyalty_programs.value_source` | OBD-05 / 05b | Wajib diisi, tanpa bawaan |
| `loyalty_programs.expiry_policy`, `expiry_months` | OBD-09 | Wajib diisi; `NONE` atau jumlah bulan |
| `loyalty_programs.claim_window_days` | OBD-06 | Wajib diisi |
| `loyalty_programs.redemption_hold_days` | OBD-13 | Bawaan 0 |
| Bucket `DEBT` dan `point_debt` | OBD-13 | Disiapkan; mesin poin baru memakainya setelah OBD-13 diputuskan (Bagian 3.4) |

---

## 6. Kunci konfigurasi (`system_settings`)

Migrasi **tidak mengisi** nilai konfigurasi (SK-10). Nilai awal diisi lewat skrip setup per lingkungan atau layar Konfigurasi sistem, dan setiap perubahan tercatat di audit log. Jika kunci yang wajib belum diisi, fitur yang memakainya menolak berjalan dengan pesan yang jelas.

| Kunci | Sumber | Nilai di dokumen yang disetujui |
|---|---|---|
| `mapping.document_due_days` | RM-3 | 7 (bawaan yang disetujui) |
| `mapping.claim_approval_threshold_points` | RM-2 | Contoh 1.000.000 |
| `mapping.shared_phone_max_customers` | TD-26 | Bawaan 3 |
| `mapping.auto_link_enabled` | OBD-25 | Mengikuti rekomendasi Phase 1 (dokumen 17 §1.2) |
| `points.adjustment_approval_threshold_points` | OBD-23 | Belum diputuskan (contoh Phase 1: 100.000) |
| `redemption.high_value_threshold_points` | RX-5 | Contoh 1.000.000 |
| `reward.low_stock_threshold` | RX-5 | Contoh 3 |
| `sync.last_update_overlap_minutes` | A §4.6 | Contoh 10 |
| `sync.reconcile_window_days` | A §4.9, TD-32 | Contoh 90 |
| `overview.active_member_days` | G-29 / RO-2 | 30 |
| `membership.number_format`, `redemption.number_format` | — | Belum ditentukan |
| `otp.ttl_seconds`, `otp.max_attempts`, `otp.resend_cooldown_seconds` | A §3.5 | Belum ditentukan |

---

## 7. Lapisan anti-poin-ganda di skema

| Lapis (A §4.9) | Constraint |
|---|---|
| L1 Sumber | `UNIQUE (accurate_database_id, accurate_do_id)` di `delivery_orders` |
| L2 Revisi | `UNIQUE (delivery_order_id, payload_hash)` di `delivery_order_revisions` |
| L3 Accrual | `UNIQUE (delivery_order_id, program_id)` di `point_accruals` |
| L4 Ledger | `UNIQUE (idempotency_key)` di `point_ledger` |
| L5 Konkurensi | Advisory lock dan `SELECT … FOR UPDATE` di kode (Bagian 3.4); `point_balances.version` untuk deteksi |
| L6 Target-state | `posted_pending`, `posted_available`, `posted_debt` di accrual; rumus di Bagian 3.4 |
| L7 DB ganda | `UNIQUE (accurate_db_id)` di `accurate_databases` |

Penjaga tambahan:
- `CHECK (bucket_balance_after = bucket_balance_before + points)` di ledger.
- Ledger yang terkait DO wajib membawa `accurate_database_id`, karena setiap transaksi membawa database sumbernya.
- `CHECK (available >= 0)` di saldo (Rule 16).
- Satu customer hanya boleh dimiliki satu mapping yang sedang berjalan.

---

## 8. Pemeriksaan

Semua 9 migrasi diterapkan berurutan pada PostgreSQL 17 di klaster uji sementara. Server PostgreSQL di komputer Anda tidak disentuh. Uji asap [test/smoke_test.sql](../backend/migrations/test/smoke_test.sql) dijalankan sebagai role aplikasi.

| # | Uji | Hasil |
|---|---|---|
| 0 | Contoh 2: target = floor(4.538.888,89 × 10%) = **453.888** | Lulus |
| 1–5 | L1, L2, L3, L4, L7 menolak data ganda | Lulus |
| 6–8 | Ledger dan audit log tidak bisa diubah atau dihapus oleh role aplikasi | Lulus |
| 9 | Saldo available tidak bisa negatif | Lulus |
| 10–11 | Saldo ledger harus konsisten; ledger DO wajib membawa database | Lulus |
| 12–13 | Customer tidak bisa dimiliki dua mapping aktif; "Menunggu dokumen" wajib punya batas waktu | Lulus |
| 14 | Periode aturan poin tidak bisa tumpang tindih | Lulus |
| 15, 20 | Maker ≠ checker; satu pengajuan berjalan per objek | Lulus |
| 16 | Program tidak bisa dibuat tanpa memilih basis aktivasi | Lulus |
| 17 | Penolakan redemption wajib menyatakan stok dikembalikan atau tidak (RX-4) | Lulus |
| 18–19 | Database yang dijeda dan poin ON_HOLD wajib punya alasan | Lulus |
| 21 | RD-3: setelah adjustment manual −1.000, posting mesin tetap 453.888 dan total 452.888 | Lulus |

Tambahan: trigger append-only diuji sebagai pemilik skema (yang punya hak penuh). `UPDATE`, `DELETE`, dan `TRUNCATE … CASCADE` pada ledger tetap ditolak, begitu pula `DELETE` pada audit log.

**Bug yang ditemukan dan diperbaiki.** Database baru hasil discovery berstatus bawaan "dijeda" tanpa alasan, sehingga ditolak oleh constraint-nya sendiri. Alasan bawaan sekarang `NOT_ACTIVATED`.

**Belum diuji di bagian ini:** perilaku mesin poin (delta, aktivasi, retur, utang), konkurensi, dan performa query. Semuanya masuk Bagian 3.4 dan uji tahap I-3.

---

## 9. Di luar skema ini

| Hal | Alasan |
|---|---|
| Tabel antrean job (River) | Dibuat oleh migrasi River sendiri, dengan versi yang dikunci (TA-3) |
| Campaign, banner, bonus campaign | Phase 2 produk menurut matriks Phase 1 §8. Ledger sudah punya jenis `BONUS` |
| Partisi `accurate_raw_documents` | Ditunda sampai volume terlihat (A §6.2: "jika volume besar") |
| Tabel ringkasan untuk Overview dan laporan | Ditunda; dihitung langsung di MVP (SK-10) |
| PIN atau kata sandi member | Tidak dibuat; masuk dengan OTP. Ditambahkan jika diputuskan |
| Isi role dan permission awal | Lewat skrip setup dari matriks Phase 1 §8, bukan migrasi (SK-11) |

---

## 10. Hal yang perlu keputusan

| # | Butir | Usulan |
|---|---|---|
| SK-1 | Kode status bahasa Inggris di database, label Indonesia di aplikasi | Ya. Kode mengikuti Phase 1; teks tampilan sudah ditetapkan di hi-fi |
| SK-2 | Pembeda posting mesin dan adjustment manual (RD-3) lewat `source_type` ledger | Ya. Tidak perlu kolom tambahan |
| SK-3 | Basis aktivasi, sumber nilai, dan masa berlaku poin tanpa nilai bawaan | Ya. Program tidak bisa dibuat tanpa keputusan eksplisit, sehingga tidak ada keputusan bisnis yang diam-diam terisi |
| SK-4 | Status database: `integration_status` + `connection_status` + `discovery_status` + `point_processing_status` | Ya. Satu kolom "Status" di A-02 diturunkan dari keempatnya (dokumen 15 §2) |
| SK-5 | Status mapping baru `WAITING_MEMBER_DOCUMENT` | Ya (RM-3/RM-4) |
| SK-6 | Mapping berstatus `WAITING_MEMBER_DOCUMENT` dan `SUSPENDED` tetap "memegang" customer, sehingga customer itu tidak bisa diajukan member lain | Ya. Phase 1 hanya menyebut `PENDING_VERIFICATION` dan `LINKED`; tanpa ini, customer bisa diklaim orang lain selama menunggu dokumen atau saat suspend. **Perubahan aturan, mohon konfirmasi** |
| SK-7 | UUIDv7 dibuat aplikasi | Ya. PostgreSQL 17 belum punya fungsi UUIDv7 bawaan |
| SK-8 | Harga satuan `NUMERIC(18,2)` sesuai konvensi Phase 1 | Ya untuk sekarang. Jika POC menunjukkan Accurate memakai lebih dari 2 desimal, diubah sebelum go-live (§5) |
| SK-9 | Kolom yang bergantung pada POC boleh NULL dan memicu `NEEDS_REVIEW` | Ya (§5, R-02) |
| SK-10 | Konfigurasi bisnis tidak diisi migrasi; tidak ada tabel ringkasan di MVP | Ya (§6, §9) |
| SK-11 | Role awal dari matriks Phase 1 diisi skrip setup | Ya. Role tetap bisa diubah lewat admin (PRD 13.7) |

---

## 11. Persetujuan

**Disetujui** Product Owner pada 23 November 2026: isi Bagian 3.2, DDL di `18-skema-sql/`, dan SK-1 sampai SK-11. Perubahan aturan SK-6 dicatat di [03 §12](03-phase-2-1-ux-foundation.md). Tambahan migrasi 0010 disetujui 23 November 2026 bersama Bagian 3.3 ([19](19-phase-3-3-kontrak-api.md)); uji asap tetap 22 dari 22 setelah 0010. Tambahan migrasi 0011 disetujui 23 November 2026 bersama Bagian 3.4 ([20](20-phase-3-4-mesin-poin-sinkron-job.md)); uji asap tetap 22 dari 22 dan [test/test_0011.sql](../backend/migrations/test/test_0011.sql) 14 dari 14.

Yang diajukan:

1. Isi Bagian 3.2 dan DDL di `18-skema-sql/`.
2. Usulan SK-1 sampai SK-11, terutama **SK-6** (perubahan aturan).

## 12. Langkah berikutnya (setelah disetujui)

**Bagian 3.3: kontrak API**, berupa OpenAPI untuk endpoint member dan admin, kode error, izin per endpoint, dan pemetaan ke tabel di dokumen ini.
