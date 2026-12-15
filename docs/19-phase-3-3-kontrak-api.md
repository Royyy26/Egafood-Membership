# EGAFOOD MEMBERSHIP & REWARDS — PHASE 3 (Bagian 3.3)
## Kontrak API

**Tanggal:** 23 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 23 November 2026, termasuk AP-1–AP-8
**Dasar:**
- Phase 1 A §7 (outline API, termasuk endpoint PRD 16 yang dipertahankan), §8 (matriks izin), §2.6 (penukaran atomik).
- Bagian 3.1 ([17](17-phase-3-1-arsitektur-teknis.md)): BFF admin, OpenAPI sebagai sumber klien TypeScript dan Dart, satu mesin maker-checker.
- Bagian 3.2 ([18](18-phase-3-2-skema-database.md)): tabel, status, dan kunci konfigurasi.
- Keputusan hi-fi mobile (dokumen 07–10: RG, RB, RR, RN) dan admin (dokumen 12–16: RX, RM, RD, RDB, RO).

**File:**
- [19-api/openapi.yaml](../backend/api/openapi.yaml): kontrak OpenAPI 3.1. Saat tahap I-1 pindah ke `backend/api/openapi.yaml`.
- [19-api/permissions.yaml](../backend/api/permissions.yaml): katalog izin, izin checker per jenis pengajuan, dan template role.
- [18-skema-sql/0010_api_delta.sql](../backend/migrations/0010_api_delta.sql): perubahan skema yang muncul dari kontrak ini (§7). Sudah disetujui dan dipindah ke folder skema.
- [19-api/validate_openapi.py](../backend/api/validate_openapi.py): pemeriksa kontrak (§8).

---

## 1. Ringkasan

- **94 operasi dalam 90 path:** 39 untuk aplikasi member, 55 untuk admin. Semua layar hi-fi yang sudah disetujui (M-01–M-29, A-01–A-05) punya endpoint dengan request dan respons lengkap. Fondasi admin (masuk dan 2FA, pengguna, role, data scope, pengajuan, konfigurasi, audit) juga lengkap karena dibutuhkan tahap I-1.
- **Nama endpoint PRD 16 dipertahankan.** Perbedaan dari outline Phase 1 dicatat satu per satu di §3.3.
- **Izin diperiksa per endpoint** dengan kode `modul:aksi` dari katalog 62 izin. Katalog itu diturunkan dari matriks Phase 1 §8.
- **Semua aksi maker-checker memakai satu pola.** Respons 202 berisi pengajuan, dan eksekusi terjadi saat checker menyetujui.
- **Kontrak menuntut 4 perubahan skema kecil** (migrasi 0010, §7): purpose OTP, jenis notifikasi, pengaturan notifikasi, dan tiket unggah. Semuanya sudah diuji di PostgreSQL 17 dan disetujui bersama bagian ini.
- **Hasil pemeriksaan:** 13 dari 13 pemeriksaan kontrak lulus. Hasil itu mencakup 30 pasangan enum API yang dicocokkan dengan CHECK skema. Uji asap skema tetap 22 dari 22 setelah 0010 (§8).

---

## 2. Konvensi

Mengikuti Phase 1 A §7.1, dengan rincian berikut.

| Item | Aturan |
|---|---|
| Base | `/api/v1` untuk member, `/api/v1/admin` untuk admin |
| Autentikasi | Bearer JWT. Audience `member` dan `admin` terpisah; token satu audience ditolak di audience lain. Token admin hanya dipegang BFF Next.js, sedangkan browser memakai cookie HttpOnly dan token CSRF (dokumen 17 §6.1) |
| Envelope | Sukses: `{ "data": …, "meta": {…} }`. Error: `{ "error": { "code", "message", "details" }, "request_id" }` |
| Teks layar | API mengirim **kode** (status, alasan, jenis). Kalimat di layar dibuat aplikasi dari kode itu, sesuai copy yang sudah disetujui. `error.message` untuk log dan developer, bukan untuk ditampilkan |
| ID | Hanya UUID publik. Satu-satunya angka ID yang keluar adalah `accurate_db_id` (ID milik Accurate, bukan ID internal) |
| Nama perusahaan | Selalu dari alias database Accurate (`CompanyRef`), tidak pernah tertanam di kode |
| Uang | String desimal 2 angka, mis. `"4538888.89"` (AP-4). Poin berupa integer |
| Waktu | ISO 8601 UTC. Tanggal dokumen Accurate (`trans_date`) berupa `YYYY-MM-DD` |
| Pagination | Cursor (`cursor`, `limit` ≤ 100) untuk riwayat member dan audit log. Offset (`page`, `page_size` ≤ 100) untuk tabel admin, dengan `meta.total` |
| Idempotency | Header `Idempotency-Key` wajib untuk `POST /rewards/redeem` dan semua aksi yang membuat pengajuan maker-checker. Kunci sama dengan isi berbeda → `IDEMPOTENCY_KEY_REUSED`. Kunci disimpan di `redemptions` dan `approval_requests` (UNIQUE di skema) |
| Data scope | Endpoint bertanda `x-data-scope` hanya mengembalikan data dari database dalam cakupan admin. Data di luar cakupan dan data yang tidak ada sama-sama dijawab `404 NOT_FOUND` (RD-5) |
| Maker-checker | Endpoint bertanda `x-approval: always` selalu menjawab `202` dengan `ApprovalRequest`. Yang bertanda `conditional` menjawab `200` jika di bawah ambang dan `202` jika di atas ambang. Eksekusi terjadi di `POST /admin/approvals/{id}/approve` dalam satu transaksi, setelah data divalidasi ulang |
| Batas laju | Dari konfigurasi `otp.*` dan batas per IP. Respons `429` membawa header `Retry-After` |
| Konfigurasi belum diisi | Fitur yang membutuhkan kunci `system_settings` kosong menjawab `409 SETTING_REQUIRED` (dokumen 18 §6). Tidak ada nilai bawaan tersembunyi di kode |
| Versi | Perubahan yang merusak klien hanya lewat `/api/v2`. Penambahan kolom opsional tidak dianggap merusak; klien wajib mengabaikan kolom yang tidak dikenal |

### 2.1 Status transaksi untuk member

Aplikasi member tidak melihat state accrual mentah. `MemberTransactionStatus` diturunkan sebagai berikut:

| State accrual (skema) | Status di aplikasi | Teks di layar (dokumen 08) |
|---|---|---|
| `PENDING` | `PENDING` | Tertunda |
| `ON_HOLD` | `ON_HOLD` | Ditahan sementara (RDB-5, dokumen 15) |
| `AVAILABLE` | `AVAILABLE` | Siap ditukar |
| `ADJUSTED` | `CORRECTED` | Dikoreksi |
| `REVERSED` | `CANCELLED` | Dibatalkan, poin dicoret |
| `UNCLAIMED`, `EXPIRED_UNCLAIMED` | tidak tampil | Belum milik member mana pun |

---

## 3. Daftar endpoint

Tanda **(+)** berarti endpoint tidak ada di outline Phase 1 dan ditambahkan karena layar hi-fi membutuhkannya. Rincian request dan respons ada di `openapi.yaml`.

### 3.1 Member (39 operasi)

| Method · Path | Layar | Tabel utama | Catatan |
|---|---|---|---|
| POST `/auth/send-otp` | M-03, M-04 | `otp_requests` | Respons sama untuk nomor terdaftar maupun belum (RG-6) |
| POST `/auth/verify-otp` | M-04 | `otp_requests` | Mengembalikan `otp_token` dan `account_state`: NEW, EXISTING, atau BLOCKED |
| POST `/auth/register` | M-05, M-06 | `member_users`, `memberships`, `member_sessions` | Langsung masuk setelah daftar |
| POST `/auth/login` | M-04 | `member_sessions`, `member_devices` | |
| POST `/auth/refresh` | — | `member_sessions` | Refresh token berotasi. Jika token lama dipakai ulang, semua sesi di perangkat itu dicabut |
| POST `/auth/logout` | M-25 | `member_sessions` | |
| GET `/auth/devices`, DELETE `/auth/devices/{device_id}` | M-25 | `member_devices` | |
| POST `/devices/push-token` | — | `member_devices` | `null` berarti izin notifikasi di HP dimatikan |
| GET `/account/deactivation-preview` **(+)** | M-27 | `point_balances`, `membership_customer_mappings`, `redemptions` | Angka asli untuk layar akibat hapus akun |
| POST `/account/deactivate` | M-27 | `member_users` | Butuh OTP `DELETE_ACCOUNT` (RN-3). Ditolak jika masih ada penukaran berjalan |
| GET `/membership/profile` | M-10, M-23 | `memberships` | Tanpa data QR (QR Member dihapus, 03 §12) |
| PATCH `/membership/profile` | M-23b | `memberships` | **Terblokir RN-6** (§6) |
| GET `/membership/points` | M-10, M-11 | `point_balances`, `point_lots`, `point_accruals` | Termasuk poin ditahan, poin minus, dan `data_as_of` |
| GET `/membership/history` | M-14 | `point_ledger` | Satu baris per entri ledger, dengan saldo berjalan |
| GET `/membership/network` **(+)** | M-23 "Distributor saya" | `distributor_agent_relations` | Hanya baca |
| GET `/membership/customer-mapping`, `/{link_id}` | M-09, M-09b, M-23 | `membership_customer_mappings` | Konflik ditampilkan sebagai PENDING (RG-7) |
| POST `/membership/link-customer/phone-candidates` **(+)** | M-08 | `accurate_customers` | Memakai nomor HP terverifikasi milik akun, bukan input |
| POST `/membership/link-customer/phone` **(+)** | M-08 | `membership_customer_mappings` | Hasil per kandidat |
| POST `/membership/link-customer` | M-07b | `membership_customer_mappings` | Hasil: LINKED, PENDING, NEEDS_DATABASE_CHOICE, atau NOT_FOUND |
| POST `/membership/customer-mapping/manual-request` | M-07c | `membership_customer_mappings`, `mapping_evidence` | Wajib pilih perusahaan dan minimal 1 foto (RG-9) |
| POST `/membership/customer-mapping/{link_id}/documents` **(+)** | M-09b | `mapping_evidence`, `mapping_history` | Hanya saat menunggu dokumen (RM-4) |
| POST `/uploads/mapping-evidence` **(+)** | M-07c, M-09b | `upload_tickets` (0010) | URL unggah bertanda tangan ke storage privat |
| GET `/transactions` | M-12 | `delivery_orders`, `point_accruals` | Filter status, perusahaan, dan periode `from`/`to`. Aplikasi menyediakan pilihan per bulan dan rentang tanggal di atas parameter ini (RB-1) |
| GET `/transactions/points` | M-12 kepala | `point_accruals` | Jumlah transaksi dan poin per status |
| GET `/transactions/{id}` | M-13 | `delivery_order_lines`, `point_accruals`, `point_ledger` | Hanya baris produk program, timeline, rincian hitung |
| GET `/rewards/categories`, `/rewards`, `/rewards/{id}` | M-15, M-16 | `reward_categories`, `rewards` | Reward untuk kategori member lain tidak tampil di katalog (RR-1). Tautan langsung ke reward itu menjawab `NOT_FOR_CATEGORY` |
| POST `/rewards/redeem` | M-17, M-18 | `redemptions`, `point_ledger`, `point_lots`, `reward_stock_movements` | Atomik. `expected_points` dibandingkan dengan harga saat ini |
| GET `/rewards/redemptions`, `/{id}` | M-19, M-20 | `redemptions`, `redemption_status_history` | `group=ONGOING/DONE` (RR-2) |
| POST `/rewards/redemptions/{id}/cancel` | M-20 | `redemptions` | Hanya saat REQUESTED (OBD-19) |
| GET `/notifications`, POST `/{id}/read`, POST `/read-all` | M-21 | `notifications` | `meta.unread_count` untuk lencana |
| GET/PUT `/notifications/preferences` **(+)** | M-25 | `member_notification_preferences` (0010) | Tiga jenis (RN-1) |

### 3.2 Admin (55 operasi di kontrak awal; I-3b1 menambah 9, I-3b2 menambah 16)

| Grup | Endpoint | Layar | Izin |
|---|---|---|---|
| Masuk | POST `/admin/auth/login`, `/2fa/verify`, `/refresh`, `/logout`; GET `/admin/me` | A-06 | — (`/me` mengembalikan izin dan data scope untuk menyembunyikan menu) |
| Overview | GET `/admin/dashboard/overview`; GET `/admin/dashboard/charts/{chart}` **(+)** | A-01 | `dashboard:view` |
| Accurate | POST `/admin/integrations/accurate/connect`; GET `/oauth/callback`; GET `/status` | A-02, A-26 | `accurate.account:configure`, `accurate.databases:view` |
| | GET `/databases`, `/databases/{id}`; POST `/databases/refresh` | A-02, A-27 | `accurate.databases:view`, `:configure` |
| | POST `/databases/{id}/activate`, `/deactivate` | A-02 | `accurate.databases:configure` → pengajuan |
| | POST `/databases/{id}/resync-range` **(+)** | A-02 | `accurate.databases:sync` → pengajuan |
| | POST `/databases/{id}/sync`, `/databases/sync-all`, `/databases/{id}/session/reload` **(+)** | A-02 | `accurate.databases:sync` (RDB-4) |
| | POST `/databases/{id}/points/start` **(I-3b2)**: tahap 2 aktivasi, tanpa persetujuan kedua (I3b-3). Detail database membawa `points_readiness` | A-02.7 | `accurate.databases:configure` |
| Mapping | GET `/admin/customer-mappings`, `/{id}`; GET `/admin/mapping-evidence/{id}/url` **(+)** | A-03 | `mappings:view` |
| | POST `/{id}/approve` (pengajuan jika di atas ambang), `/reject`, `/request-documents` **(+)** | A-03 | `mappings:approve` |
| | POST `/{id}/unlink` | A-03 | `mappings.unlink:create` → pengajuan |
| DO | GET `/admin/delivery-orders`, `/{id}`; POST `/{id}/simulate` **(+)** | A-13, A-04 | `delivery_orders:view` |
| | GET `/{id}/revisions/{revision_no}/payload` **(I-3b1)** | A-04 | `delivery_orders:view` (tercatat di audit) |
| | POST `/{id}/reprocess`, `/{id}/sync` **(I-3b1)**, `/{id}/ignore` **(I-3b1)**, `/{id}/restore` **(I-3b1)** | A-04, A-15 | `delivery_orders:sync`; abaikan DO yang sudah punya ledger → pengajuan `DO_REVIEW_IGNORE` |
| | POST `/{id}/adjustments` **(+)** | A-04 | `points.adjustment:create` → pengajuan (RD-2) |
| Perlu ditinjau **(I-3b1)** | GET `/admin/review-items`; GET `/admin/sales-returns/{id}`, `/{id}/link-candidates` | A-15 | `delivery_orders:view` |
| | POST `/admin/sales-returns/{id}/link` (pengajuan `RETURN_LINK`), `/{id}/ignore` | A-15 | `delivery_orders:sync` |
| Redemption | GET `/admin/redemptions`, `/{id}` | A-05 | `redemptions:view` |
| | POST `/{id}/approve`, `/reject`, `/approve-batch` **(+)** | A-05 | `redemptions:approve` |
| | POST `/{id}/process`, `/ship`, `/complete` | A-05 | `redemptions:fulfil` |
| Pengajuan | GET `/admin/approvals`, `/{id}`; POST `/{id}/approve`, `/reject`, `/cancel` **(+)** | A-29 | `approvals:view`, lalu izin checker per jenis (§5.2) |
| | Daftar: filter `tab`, `database_id`, `decided_from`/`decided_to` dan `meta.counts` **(I-3b2, dokumen 31)**. Respons: `checker_permission`, `cancelled_by`, `cancel_reason`; `diff` hanya di detail | A-29, sidebar | sama |
| Program poin **(I-3b2)** | GET/POST `/admin/programs`; GET/PATCH `/admin/programs/{id}`; POST `/{id}/activate` (pengajuan `PROGRAM_CHANGE`) | A-21 | `point_rules:view`, `:edit`; program berlaku → pengajuan `PROGRAM_CHANGE` |
| | GET/POST `/admin/programs/{id}/rule-versions` | A-19 | `point_rules:view`, `:edit`; program berlaku → pengajuan `POINT_RULE_CHANGE` |
| | GET `/admin/programs/{id}/eligible-products`; POST `/{id}/eligible-products/changes` (pengajuan `ELIGIBLE_PRODUCTS_CHANGE`); GET `/admin/accurate-items` | A-20 | `eligible_products:view`, `:edit` |
| | GET/POST `/admin/excluded-customers`; POST `/{id}/end`, `/{id}/cancel` (hanya Terjadwal, I3b2-9); GET `/admin/accurate-customers` (versi minimal, I3b2-1) | A-20 | `excluded_customers:view`, `:edit` |
| Sistem | GET `/admin/settings`; PUT `/admin/settings/{key}` | A-32 | `settings:view`, `settings:edit` |
| | GET `/admin/reason-codes` **(+)** | A-03, A-05 | semua admin |
| | GET `/admin/audit-logs` | A-31 | `audit_logs:view` |
| | GET/POST `/admin/users`; PATCH `/admin/users/{id}` (termasuk data scope) | A-30 | `admin_users:view`, `:edit` |
| | GET/POST `/admin/roles`; PUT `/admin/roles/{id}`; GET `/admin/permissions` | A-30 | `admin_users:view`, `:edit` |

### 3.3 Perbedaan dari outline Phase 1 A §7 (AP-5)

| Outline | Kontrak | Alasan |
|---|---|---|
| `send-otp` purpose `REGISTER/LOGIN/RECOVERY` | purpose `AUTH/CHANGE_PHONE/DELETE_ACCOUNT` | Aplikasi tidak tahu nomor sudah terdaftar sebelum OTP benar (RG-6). `DELETE_ACCOUNT` untuk RN-3 (AP-1) |
| `POST /membership/link-customer` satu jalur | Ditambah `/link-customer/phone-candidates` dan `/link-customer/phone` | Alur nomor HP (TD-24, M-08) baru ada di hi-fi. Jalur No. Pelanggan tetap di path PRD |
| Field `database_public_id` | `database_id` | Semua ID di API sudah UUID publik, sehingga akhiran `public` tidak perlu |
| `/membership/history`, usulan alias `/point-history` | Hanya `/membership/history` | Satu path untuk satu fungsi. Alias tidak ditambahkan |
| `POST /rewards/redeem` dengan `qty` | Tanpa `qty`; satu penukaran = satu reward | Sama dengan skema 3.2 (`redemptions` tanpa kuantitas) dan RX-4 ("kembalikan 1 stok") |
| Filter transaksi `ALL/PENDING/AVAILABLE/CANCELLED/REVERSED` | `PENDING/ON_HOLD/AVAILABLE/CORRECTED/CANCELLED`; tanpa filter = semua | Mengikuti status di hi-fi M-12 dan RDB-5 (§2.1) |
| `GET /membership/profile` + QR payload | Tanpa QR | QR Member dihapus (03 §12) |
| `POST /devices/push-token` | Tetap | — |
| Integrasi Accurate di bawah `/integrations/accurate/...` | `/admin/integrations/accurate/...` | Endpoint ini hanya untuk admin, jadi mengikuti prefix admin dan audience admin |

---

## 4. Katalog kode error

`message` tidak untuk ditampilkan. Aplikasi memetakan `code` ke copy yang sudah disetujui.

| Kode | HTTP | Arti | Contoh pemakaian |
|---|---|---|---|
| `AUTH_REQUIRED` | 401 | Token tidak ada | Semua endpoint bertoken |
| `AUTH_INVALID` | 401 | Token kedaluwarsa atau tidak sah, kata sandi admin salah, atau refresh token dipakai ulang | Masuk admin tidak membedakan email salah dan kata sandi salah |
| `FORBIDDEN` | 403 | Tidak punya izin | Admin tanpa izin modul |
| `ACCOUNT_BLOCKED` | 403 | Akun member diblokir atau dinonaktifkan, atau akun admin ditangguhkan | Layar akun diblokir tanpa alasan (RG-6) |
| `NOT_FOUND` | 404 | Tidak ada atau di luar data scope | RD-5 |
| `VALIDATION_FAILED` | 422 | Input tidak valid; `details.fields` berisi kesalahan per kolom | Formulir |
| `RATE_LIMITED` | 429 | Terlalu sering; lihat `Retry-After` | OTP, pencarian customer, unggah |
| `IDEMPOTENCY_KEY_REUSED` | 422 | Kunci sama dipakai untuk isi berbeda | Tukar poin, pengajuan |
| `STATE_CONFLICT` | 409 | Status data sudah berubah sejak layar dimuat | Admin lain sudah memproses pengajuan |
| `OTP_INVALID` | 400 | Kode salah; `details.attempts_left` | M-04 |
| `OTP_EXPIRED` | 400 | Kode kedaluwarsa | M-04 |
| `OTP_LOCKED` | 429 | Terlalu banyak salah; durasi kunci dari konfigurasi (RG-8) | M-04 |
| `OTP_SEND_FAILED` | 503 | Penyedia OTP gagal mengirim kode; kode tidak berlaku, coba lagi atau pilih SMS (dokumen 52) | M-03, M-04 |
| `OTP_TOKEN_INVALID` | 400 | `otp_token` tidak sah, sudah dipakai, atau purpose-nya tidak cocok | Daftar, masuk, hapus akun |
| `PHONE_ALREADY_REGISTERED` | 409 | Nomor sudah terdaftar saat daftar | M-05 |
| `ACTIVE_REDEMPTION_EXISTS` | 409 | Hapus akun ditahan karena ada penukaran berjalan | M-27 |
| `LINK_NOT_ALLOWED` | 409 | Akun member tidak boleh menghubungkan customer (mis. akun ditangguhkan) | M-07b, M-08 |
| `POINTS_INSUFFICIENT` | 409 | Saldo tersedia kurang; `details.shortfall_points` | M-17 |
| `PRICE_CHANGED` | 409 | Harga poin berubah sejak dilihat; `details.current_points` | M-17 |
| `OUT_OF_STOCK` | 409 | Stok habis | M-17 |
| `REWARD_NOT_AVAILABLE` | 409 | Reward tidak aktif atau di luar periode | M-16, M-17 |
| `NOT_FOR_CATEGORY` | 409 | Reward bukan untuk kategori member (RR-1) | M-16 lewat tautan langsung |
| `PENDING_CORRECTION` | 409 | Ada poin minus, sehingga penukaran ditahan (OBD-13) | M-17 |
| `ACCOUNT_NOT_VERIFIED` | 409 | Akun belum terverifikasi untuk menukar | M-17 |
| `DO_NEEDS_REVIEW` | 409 | Adjustment ditolak karena DO berstatus Perlu ditinjau (RD-4) | A-04 |
| `DO_NOT_IN_REVIEW` | 409 | DO tidak sedang Perlu ditinjau, jadi tidak bisa diabaikan (dokumen 27, I-3b1) | A-15 |
| `INSUFFICIENT_BALANCE` | 422 | Adjustment negatif melebihi saldo tersedia member; `details.available_points` (I3-7, dokumen 29) | A-04 |
| `MAKER_CANNOT_APPROVE` | 403 | Maker mencoba menyetujui pengajuannya sendiri | A-29 |
| `APPROVAL_ALREADY_PENDING` | 409 | Sudah ada pengajuan aktif untuk aksi dan data yang sama | Semua aksi maker-checker |
| `DRAFT_EXISTS` | 409 | Sudah ada program draf; hanya satu draf pada satu waktu (I-3b2) | A-21 |
| `PROGRAM_ENDED` | 409 | Program sudah berakhir, jadi tidak bisa diubah | A-19, A-20, A-21 |
| `PROGRAM_OVERLAP` | 409 | Periode program bertumpang dengan program berlaku lain | A-21 |
| `FIELD_LOCKED` | 422 | Kolom program terkunci sejak program berlaku; `details.fields` (PP-8) | A-21 |
| `PROGRAM_NOT_READY` | 422 | Draf belum lengkap untuk diajukan berlaku; `details.steps` | A-21 |
| `NO_CHANGES` | 422 | Pengajuan tidak mengubah apa pun | A-20, A-21 |
| `RULE_DATE_PASSED` | 422 | Tanggal berlaku versi aturan atau akhir program sudah tiba saat diputuskan (PP-2, I3b-5) | A-29 |
| `RULE_AFTER_END` | 422 | Tanggal berlaku versi aturan sesudah akhir program | A-19 |
| `EXCLUSION_OVERLAP` | 409 | Periode pengecualian bertumpang dengan pengecualian lain customer itu | A-20 |
| `NOT_READY` | 422 | Database belum siap menghitung poin; `details.steps` (I3b-3) | A-02.7 |
| `SETTING_REQUIRED` | 409 | Kunci konfigurasi yang dibutuhkan belum diisi; `details.key` | Mis. ambang klaim mapping |
| `EXPORT_TOO_LARGE` | 422 | Ekspor melebihi batas baris satu file; `details.max_rows` (dokumen 36) | A-14.4 |
| `ACCURATE_UNAVAILABLE` | 502 | Accurate tidak bisa dihubungi | Refresh database, muat ulang sesi |
| `ACCURATE_AUTH_ERROR` | 502 | Accurate menolak token atau izin | Sama |
| `ACCURATE_DISCONNECTED` | 409 | Akun Accurate terputus, sehingga sinkron ditolak (RDB-3) | A-02 |
| `INTERNAL_ERROR` | 500 | Kesalahan tak terduga; hanya `request_id` yang berguna | Semua endpoint |

---

## 5. Izin

### 5.1 Katalog

[permissions.yaml](../backend/api/permissions.yaml) berisi 62 izin `modul:aksi` yang mencakup semua baris matriks Phase 1 §8, termasuk modul yang endpoint-nya baru dirinci nanti. Katalog ini adalah daftar kemampuan sistem, jadi ia bagian dari kode dan bukan data bisnis. Role dibuat dari template di file yang sama satu kali saat provisioning (SK-11). Sesudahnya role diubah lewat A-30.

Pemetaan aksi matriks: V → `:view`, C/E → `:create`/`:edit`, A/R → `:approve` (izin setujui juga mencakup tolak), S → `:sync`, X → `:export`, F → `:configure`. Maker dan checker dipisah menjadi dua izin, mis. `mappings.unlink:create` dan `mappings.unlink:approve`.

### 5.2 Izin checker per jenis pengajuan

| Jenis pengajuan | Diajukan lewat | Izin maker | Izin checker |
|---|---|---|---|
| `DO_POINT_ADJUSTMENT` | `POST /admin/delivery-orders/{id}/adjustments` | `points.adjustment:create` | `points.adjustment:approve` |
| `POINT_ADJUSTMENT`, `BULK_PENDING_REVERSAL` | endpoint Poin (§6) | `points.adjustment:create` | `points.adjustment:approve` |
| `UNMAPPING` | `POST /admin/customer-mappings/{id}/unlink` | `mappings.unlink:create` | `mappings.unlink:approve` |
| `MAPPING_CLAIM_ABOVE_THRESHOLD` | `POST /admin/customer-mappings/{id}/approve` | `mappings:approve` | `mappings.claim:approve` |
| `POINT_RULE_CHANGE` | `POST /admin/programs/{id}/rule-versions` pada program berlaku | `point_rules:edit` | `point_rules:approve` |
| `PROGRAM_CHANGE` | `PATCH /admin/programs/{id}` pada program berlaku, `POST /admin/programs/{id}/activate` (PP-9) | `point_rules:edit` | `point_rules:approve` |
| `ELIGIBLE_PRODUCTS_CHANGE` | `POST /admin/programs/{id}/eligible-products/changes` (PP-5) | `eligible_products:edit` | `eligible_products:approve` |
| `DATABASE_ACTIVATION`, `DATABASE_DEACTIVATION` | `/activate`, `/deactivate` | `accurate.databases:configure` | `accurate.databases:approve` |
| `DATABASE_RESYNC_RANGE` | `/resync-range` | `accurate.databases:sync` | `accurate.databases:approve` |
| `DO_REVIEW_IGNORE` | `POST /admin/delivery-orders/{id}/ignore` bila DO sudah punya entri ledger (RV-2) | `delivery_orders:sync` | `points.adjustment:approve` |
| `RETURN_LINK` | `POST /admin/sales-returns/{id}/link` (RV-3) | `delivery_orders:sync` | `points.adjustment:approve` |

Di semua jenis, checker tidak boleh sama dengan maker. Aturan ini dijaga skema (CHECK) dan API (`MAKER_CANNOT_APPROVE`). Checker juga harus punya data scope atas database pengajuan itu.

### 5.3 Data scope

- Endpoint dengan `x-data-scope` memfilter per `accurate_database_id` sesuai `admin_data_scopes` atau `all_databases`.
- Parameter `database_id` di luar cakupan menjawab 404, bukan 403, agar keberadaan database tidak terungkap (RD-5).
- Overview tanpa `database_id` adalah konsolidasi atas database dalam cakupan, bukan seluruh perusahaan.
- Redemption tidak difilter data scope karena poin member bersifat gabungan lintas perusahaan (TD-23), sehingga satu penukaran tidak milik satu database (AP-8).

---

## 6. Belum dirinci di kontrak ini

Endpoint berikut sudah ada di outline Phase 1, tetapi request dan respons-nya belum ditulis. Alasannya: layarnya belum punya hi-fi, atau keputusan bisnisnya masih terbuka. Semuanya ditambahkan ke `openapi.yaml` saat tahap implementasi modulnya, dengan pola yang sama.

| Kelompok | Endpoint outline | Menunggu |
|---|---|---|
| Member admin | `/admin/members` dan aksi verifikasi, suspend, ganti kategori | Hi-fi A-07–A-09 |
| Mapping lanjutan | `/admin/accurate-customers` untuk mapping (versi minimal pencarian sudah ada sejak I-3b2), `/mapping-duplicates`, `/customer-mappings/{id}/history` | Hi-fi A-10–A-12 |
| Accurate lanjutan | `/sync-logs`, `/sync-errors`, `/sync-errors/{id}/retry`, `/databases/manual` (API Token), `/disconnect` | Hi-fi A-26–A-28 |
| ~~Produk & pengecualian~~ | Dirinci di I-3b2 (§3.2, dokumen 32) | — |
| Poin | `/admin/unclaimed`, `/admin/points/activate-batch`, `/admin/point-ledger`, `/admin/points/adjustments`, `/admin/points/bonus`. Aturan dan masa berlaku poin (`/admin/point-rules`, `/admin/settings/point-expiry` di outline) menjadi bagian `/admin/programs` sejak I-3b2 | Hi-fi A-14, A-16–A-18; OBD-04 |
| Perlu ditinjau | Belum ada di outline Phase 1 | Hi-fi A-15; endpoint dirancang bersama hi-fi-nya |
| Reward | CRUD `/admin/rewards`, `/admin/reward-categories`, `/stock-adjustments`, `/admin/uploads` | Hi-fi A-22, A-23 |
| Laporan | `/admin/reports/{type}`, `/export`, `/admin/exports/{id}` | Hi-fi A-25 |
| Member | `PATCH /membership/profile` (ditulis, tetapi ditandai terblokir) | RN-6: kolom yang boleh diubah member |
| Member | `POST /auth/recovery` (ganti nomor atau perangkat) | Alur pemulihan belum ada di hi-fi |
| Member | PIN saat masuk | OBD-21 |
| Member | `/content/terms`, `/privacy`, `/faq` | Sumber konten (dikelola admin atau statis) belum diputuskan |
| Phase 2 | `/promotions`, `/banners`, `/admin/campaigns`, `/admin/banners` (A-24), `/webhooks/accurate` | Di luar MVP |

---

## 7. Perubahan skema (migrasi 0010)

Kontrak ini menemukan empat kebutuhan yang belum ada di skema 3.2. Perubahannya ada di [0010_api_delta.sql](../backend/migrations/0010_api_delta.sql). Setelah disetujui, file ini dipindah ke `18-skema-sql/` dan tabel bertambah dari 51 menjadi 53 (dokumen 18 §3).

| Butir | Perubahan | Alasan |
|---|---|---|
| AP-1 | `otp_requests.purpose`: `REGISTER/LOGIN` menjadi `AUTH`, ditambah `DELETE_ACCOUNT`. Kolom `public_id` baru | RG-6 dan RN-3. `otp_request_id` dikirim ke aplikasi, sehingga perlu ID publik |
| AP-2 | Kolom `notifications.category` (wajib, tanpa nilai bawaan) dan tabel `member_notification_preferences` | RN-1: pengaturan per jenis. RN-2: `program_info` awal diisi dari centang persetujuan promo saat daftar, yang bawaannya tidak dicentang |
| AP-3 | Tabel `upload_tickets` | Foto bukti diunggah sebelum pengajuan mapping ada, padahal `mapping_evidence.mapping_id` wajib. Tiket yang tidak dipakai dihapus job pembersih beserta file-nya |

Hak akses mengikuti pola 0009. `member_notification_preferences` tidak bisa dihapus role aplikasi. `upload_tickets` boleh dihapus karena datanya sementara.

---

## 8. Pemeriksaan

| Pemeriksaan | Hasil |
|---|---|
| `validate_openapi.py`: 13 pemeriksaan kontrak (versi; semua `$ref`; `operationId` unik; parameter path; skema valid JSON Schema 2020-12; security per audience; izin ada di katalog; template role dan izin checker; Idempotency-Key dan 202 untuk maker-checker; error memakai envelope; tidak ada ID internal integer; 30 pasangan enum API = CHECK SQL; kode error dokumen = enum) | **13 dari 13 lulus** |
| Uji mutasi validator: salinan kontrak sengaja dirusak (status redemption ditambah, status sync dikurangi, purpose OTP lama, ID perangkat integer) | Keempat kerusakan tertangkap |
| Migrasi 0001–0010 di PostgreSQL 17 (cluster sementara, bukan layanan PostgreSQL milik Anda) | Berhasil, Down 0010 juga berhasil |
| Uji 0010 sebagai `membership_app`: purpose lama ditolak, `public_id` wajib, preferensi wajib lengkap, kategori notifikasi wajib dan dibatasi, tiket terpakai wajib punya bukti, preferensi tidak bisa dihapus | 6 penolakan sesuai harapan; data sah tersimpan |
| Uji asap skema 3.2 setelah 0010 | **22 dari 22 lulus** |

Validator bisa dijalankan ulang kapan saja: `python validate_openapi.py` di folder `19-api` (butuh PyYAML dan jsonschema).

Temuan yang sudah diperbaiki selama penyusunan: status `QUEUED` pada sync run tidak ada di skema. Respons sinkron sekarang mengembalikan daftar entitas yang diantrekan, dan baris `sync_runs` baru muncul saat job berjalan.

---

## 9. Hal yang perlu keputusan

| No | Usulan | Rekomendasi |
|---|---|---|
| AP-1 | Purpose OTP `AUTH/CHANGE_PHONE/DELETE_ACCOUNT` dan `public_id` di `otp_requests` (perubahan skema) | Ya. Tanpa ini, RG-6 tidak bisa dipenuhi |
| AP-2 | Jenis notifikasi dan tabel pengaturan notifikasi (perubahan skema) | Ya. Dibutuhkan M-25 |
| AP-3 | Tabel `upload_tickets` (perubahan skema) | Ya. Tanpa ini, foto harus diunggah setelah pengajuan dibuat, padahal M-07c mengunggah lebih dulu |
| AP-4 | Uang sebagai string desimal 2 angka | Ya. Angka pecahan di JSON (float) bisa membulatkan Rupiah secara diam-diam di Dart dan JavaScript |
| AP-5 | Perbedaan dari outline Phase 1 (§3.3) | Ya. Nama endpoint PRD tetap; perbedaan hanya pada purpose OTP, jalur nomor HP, filter status, dan `qty` |
| AP-6 | Template role dan izin checker di `permissions.yaml` (penjabaran SK-11) | Ya, dengan catatan: checker aktivasi database dan unmapping hanya Super Admin. Karena maker ≠ checker, **minimal dua Super Admin aktif** harus ada, atau izin checker diberikan ke role lain lewat A-30 |
| AP-7 | Endpoint di §6 belum dirinci, `PATCH /membership/profile` terblokir RN-6 | Ya. Dirinci saat hi-fi dan keputusannya ada |
| AP-8 | Antrean redemption tidak dibatasi data scope perusahaan | Ya. Poin yang ditukar bisa berasal dari beberapa perusahaan. Akses tetap dibatasi izin `redemptions:*`, yang di template hanya dimiliki Super Admin, Membership Admin, Reward Admin, serta Finance dan Manajemen (lihat saja) |

---

## 10. Persetujuan

**Disetujui** Product Owner pada 23 November 2026: kontrak di `19-api/`, migrasi 0010 (AP-1–AP-3, perubahan pada skema 3.2), dan AP-4 sampai AP-8. AP-8 (redemption tidak dibatasi data scope) dicatat sebagai perubahan aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:

1. Kontrak di `19-api/openapi.yaml` dan katalog izin di `19-api/permissions.yaml`.
2. Usulan perubahan skema 0010 (AP-1 sampai AP-3). Ini perubahan pada skema 3.2 yang sudah disetujui.
3. Usulan AP-4 sampai AP-8.

## 11. Langkah berikutnya (setelah disetujui)

**Bagian 3.4: rancangan mesin poin, sinkron, job, dan kasus uji.** Isinya algoritma target-state per DO, urutan job sinkron per database, jadwal dan retry, rekonsiliasi, serta daftar kasus uji dari Phase 1 B §B7. Setelah 3.4 disetujui, kita masuk ke implementasi tahap I-1, dan sebelum itu saya akan menanyakan folder proyek permanen.
