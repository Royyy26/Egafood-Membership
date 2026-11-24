# EGAFOOD MEMBERSHIP & REWARDS — ANALISIS TAHAP 1

**Dokumen:** Analisis Fondasi sebelum Desain, Implementasi Database, Backend, dan Android
**Acuan:** Master PRD Egafood Membership v2.0 (November 2026)
**Tanggal analisis:** 23 November 2026
**Status:** DRAFT untuk review Product Owner & Manajemen. Tidak ada keputusan bisnis di dokumen ini yang dianggap final.

> **Phase 1 — Bagian A.** Dokumen ini dilengkapi oleh [Bagian B](02-phase-1-flows-benchmark-edge-cases.md): benchmark Captain Barbershop, user journey, flow detail, edge case, dependency map, temuan G-33–G-40, TD-23–TD-32, OBD-27–OBD-40, dan kesimpulan kesiapan Phase 2. Jika ada perbedaan, **Bagian B adalah yang terbaru**. Peta deliverables ada di [00-phase-1-index.md](00-phase-1-index.md). Sitemap di §9 akan difinalkan di Phase 2 dengan masukan benchmark (Bagian B §B1).

---

## 0. Cara Membaca Dokumen Ini

### 0.1 Label yang dipakai

| Label | Arti |
|---|---|
| **[VERIFIED]** | Dikonfirmasi langsung dari dokumentasi resmi Accurate Online (sumber di Lampiran B). |
| **[VERIFIED-PARSIAL]** | Kemampuan terbukti ada, tetapi detail (format payload, semantik nilai) belum terdokumentasi publik dan harus diuji di POC. |
| **[PERLU VERIFIKASI]** | Belum ada bukti resmi. Tidak boleh dijadikan dasar desain sampai diuji. |
| **[ASUMSI]** | Asumsi kerja dari analis. Wajib dikonfirmasi. |
| **[REKOMENDASI]** | Usulan analis, bukan keputusan. |
| **TD-xx** | Technical Decision (keputusan teknis yang diusulkan), dicatat di Lampiran A. |
| **OBD-xx** | Open Business Decision, didaftar di Bagian 11. |
| **G-xx** | Gap atau temuan di PRD (Bagian 1). |
| **R-xx** | Risiko teknis (Bagian 12). |

### 0.2 Ringkasan Eksekutif

1. **Dynamic Database Discovery bisa dilakukan dengan OAuth.** Satu token OAuth bisa mengambil daftar seluruh database yang dapat diakses akun lewat `GET https://account.accurate.id/api/db-list.do` [VERIFIED]. Ini menjawab PRD 24.11. Cara lain, API Token, terikat ke **satu database per token** [VERIFIED-PARSIAL], jadi hanya cocok sebagai fallback dengan registrasi manual per database.
2. **Ada tiga temuan kritis yang bisa mengubah business logic:**
   - **Status DO di Accurate tidak punya nilai "Delivered".** Enum status DO yang terdokumentasi adalah `DRAFT, INVOICED, PARTIAL_INVOICED, REJECTED, SENT, UNAPPROVED` [VERIFIED]. Option A (Delivered Based) di PRD 9.5 tidak bisa dipenuhi secara native. Option B (Invoice) dan Option C (Payment) bisa didukung karena baris Faktur Penjualan menyimpan referensi `deliveryOrderNumber` [VERIFIED] dan tersedia filter `outstanding` serta webhook `SALES_INVOICE_OWING` [VERIFIED].
   - **Endpoint list DO tidak mengembalikan nilai uang.** Field list DO tidak memuat `totalAmount` atau `subTotal`. Nilai harga ada di level baris (`detailItem[].unitPrice`, diskon) [VERIFIED-PARSIAL]. Artinya setiap DO wajib diambil lewat `detail.do`, dan **keandalan harga di DO** harus dibuktikan di POC (G-01, R-01).
   - **Ada konflik aturan: reversal vs saldo tidak boleh negatif.** Rule 16 melarang saldo negatif, sementara 9.6 mewajibkan reversal. Kalau poin dari sebuah DO sudah ditukar lalu DO dibatalkan, kedua aturan tidak bisa dipenuhi sekaligus. Perlu keputusan bisnis (OBD-13).
3. **Ekonomi program perlu dicek manajemen.** Dengan 10% dan Rp1 = 1 poin, liabilitas reward setara **10% omzet eligible**. Nilai ini besar untuk produk FMCG. Business rule tidak saya ubah, tetapi saya angkat sebagai OBD-02 dan OBD-14.
4. **Arsitektur yang direkomendasikan adalah modular monolith Go** (satu codebase, tiga proses: `api`, `worker`, `scheduler`) di atas PostgreSQL dengan job queue berbasis PostgreSQL. "Service" di PRD 14.1 diperlakukan sebagai **modul**, bukan microservice (TD-01).
5. **Anti-double-points dijaga di tiga lapis:** (a) unique constraint `(accurate_database_id, accurate_do_id)`, (b) satu *point accrual* per DO dengan perhitungan **target-state** (ledger hanya memposting selisih), dan (c) `idempotency_key` unik di ledger (TD-07, TD-08).
6. **Fase 0 (Discovery & POC Accurate, sekitar 2 minggu) wajib dijalankan sebelum MVP.** Tujuannya memverifikasi 14 item [PERLU VERIFIKASI] di Bagian 4.12 dengan data nyata dari kelima database.

---

## 1. PRD ANALYSIS & GAP ANALYSIS

### 1.1 Pemahaman Kebutuhan Bisnis

| Aspek | Pemahaman |
|---|---|
| Tujuan inti | Loyalty program berbasis transaksi riil (DO Accurate) untuk Maizenaku, otomatis tanpa input ulang. |
| Sumber kebenaran transaksi | Accurate Online. Membership **tidak pernah** mengubah data Accurate (Rule 20). |
| Identitas penerima poin | `(Accurate Database ID + Accurate Customer Internal ID)` yang ter-mapping ke membership terverifikasi. **Bukan nama.** |
| Penerima poin | Customer yang tercantum di DO. Bukan distributor induk (PRD 3.5). |
| Mekanika poin | Eligible Amount × persentase (default 10%), lalu Pending, lalu Available setelah validasi final. |
| Multi-perusahaan | Jumlah database dinamis, tidak hardcode, independen satu sama lain, dan setiap transaksi wajib membawa identitas database sumber. |
| Integritas | Ledger append-only, koreksi lewat transaksi koreksi, audit log untuk semua perubahan. |

### 1.2 Evaluasi Fitur (ringkas)

| Modul | Kelengkapan PRD | Catatan |
|---|---|---|
| Registrasi & Auth | Baik | Provider OTP (SMS atau WhatsApp), kebijakan PIN/password, dan definisi "Device Management" belum ditentukan. |
| Customer ID Mapping | Baik secara konsep | **Faktor verifikasi kepemilikan belum didefinisikan** (G-04). Ini celah fraud terbesar. |
| Integrasi Accurate | Sangat baik secara prinsip | Perlu disesuaikan dengan kemampuan API nyata (Bagian 4). |
| Point System | Baik | Desain ledger multi-bucket, lot untuk expiry, dan snapshot aturan belum didefinisikan (G-08, G-09, G-12). |
| DO Processing | Baik | Belum menangani DO yang dihapus, header discount, PPN inklusif, dan DO antarperusahaan grup (G-16, G-19, G-20, G-23). |
| Rewards & Redemption | Baik | Mekanisme hold vs deduct, siapa boleh membatalkan, dan biaya kirim belum ditentukan. |
| Campaign | Cukup | Aturan stacking (campaign + kategori) dan tanggal acuan bonus belum ditentukan. |
| RBAC | Baik | Pembatasan data per database perusahaan ("Database Access Restrictions" di 17.2) belum diterjemahkan ke model peran. |
| Reporting | Cukup | Definisi metrik (mis. "Repeat Purchase Rate", "Customer Engagement") belum ada. |
| Privacy | Cukup | Perlu diselaraskan dengan UU PDP No. 27/2022 (retensi, hak hapus vs ledger yang wajib disimpan). |

### 1.3 Gap Analysis (requirement belum lengkap)

| ID | Area | Gap / Temuan | Dampak | Rekomendasi |
|---|---|---|---|---|
| **G-01** | DO Amount | PRD mengasumsikan DO membawa nilai transaksi (7.7). List DO di Accurate tidak memuat total. Nilai hanya ada di baris (`unitPrice`, `itemDiscPercent`, `itemCashDiscount`) [VERIFIED-PARSIAL]. Belum terbukti apakah DO selalu diisi harga oleh tim sales/gudang Egafood. | Kalau harga DO kosong atau tidak akurat, poin salah hitung. | POC: ambil sampel DO dari kelima database. Jika harga DO tidak andal, **basis nilai pindah ke baris Faktur Penjualan** yang mereferensikan DO (OBD-05b). |
| **G-02** | Point Activation | Option A "DO Delivered" tidak ada padanannya di enum status DO Accurate [VERIFIED]. Arti nilai `SENT` belum terdokumentasi. | Rekomendasi PRD 9.5 ("DO Delivered → Invoice Validation") tidak bisa diimplementasikan apa adanya. | Opsi realistis: **B (Faktur terbit)** atau **C (Faktur lunas)**. Option A hanya mungkin bila Egafood memakai custom field (`charField`/`dateField`) sebagai penanda terkirim (OBD-04). |
| **G-03** | Fase vs Aturan | PRD 9.5 merekomendasikan validasi faktur, tetapi "Invoice Validation" baru muncul di Phase 2 (PRD 20). | Di MVP tidak ada mekanisme Pending → Available. | Masukkan **sinkronisasi Faktur Penjualan (read-only) ke MVP** sebagai basis aktivasi, atau sediakan approval batch manual oleh Finance di MVP (OBD-04). |
| **G-04** | Mapping Security | Customer Number tercetak di DO/faktur, sehingga siapa pun yang melihat dokumen bisa mengklaimnya. PRD 8.2 langkah 11 ("mencocokkan informasi") belum mendefinisikan faktor pencocokan. | Poin bisa jatuh ke akun yang salah. Ini melanggar prinsip utama PRD 8.1. | Auto-link **hanya** jika nomor HP yang sudah diverifikasi OTP sama dengan `mobilePhone`/`whatsappNo` customer di Accurate (setelah normalisasi). Selain itu masuk verifikasi manual admin. Tidak ada pencocokan berbasis nama (TD-11). |
| **G-05** | State Machine | Ada dua status yang berdiri sendiri: Account Status (4.4) dan Mapping Status (8.4). Relasinya belum didefinisikan. | Ambigu kapan poin boleh Available. | Aturan: poin **Available** hanya jika `account_status = VERIFIED` **dan** `mapping_status = LINKED` **dan** syarat transaksi final terpenuhi. Poin Pending boleh tercatat sebelum itu. |
| **G-06** | Program Start | Tidak ada "tanggal mulai program". Unclaimed Transactions berpotensi menarik DO lama dari sebelum program berjalan. | Liabilitas poin historis tak terduga. | Tambah konfigurasi `program_effective_date` per program. DO dengan `transDate` sebelum tanggal itu tidak dihitung (OBD-15). |
| **G-07** | Claim Window | Batas klaim Unclaimed bisa dikonfigurasi (8.5), tetapi titik acuannya (tanggal DO, tanggal sync, atau tanggal registrasi) belum ditentukan. | Implementasi bisa salah tafsir. | Acuan: `transDate` DO. Klaim valid jika `link_date − transDate ≤ claim_window_days` (OBD-06). |
| **G-08** | Ledger Design | Field ledger PRD (Previous/New Balance) mengasumsikan satu saldo, padahal ada lebih dari satu bucket (Pending, Available, dst.). | Saldo sebelum/sesudah menjadi ambigu. | Setiap entri ledger mencatat `bucket` (PENDING/AVAILABLE) beserta saldo bucket sebelum dan sesudah. Transisi Pending → Available = dua baris dalam satu transaksi DB (TD-08). |
| **G-09** | Point Status | Status poin per-unit (6.3) dan expiry FIFO butuh pelacakan per "lot" perolehan. | Poin yang kedaluwarsa tidak bisa dihitung dengan benar. | Model `point_lots` + `point_lot_consumptions` disiapkan sejak MVP, walaupun default "tidak kedaluwarsa" (TD-09). |
| **G-10** | Reversal vs Rule 16 | Lihat OBD-13. | Konflik aturan. | Opsi di Bagian 11. |
| **G-11** | Tanggal Acuan Aturan | Persentase punya Effective Date (6.2), tetapi tanggal acuannya belum disebut: tanggal DO, tanggal sync, atau tanggal faktur. | DO yang direvisi bisa dihitung dengan aturan berbeda. | Acuan: `transDate` DO. Saat DO direvisi, dipakai **snapshot aturan** yang sama dengan perhitungan pertama (TD-10). |
| **G-12** | Rounding | Pembulatan poin belum ditentukan. | Selisih kecil, tetapi menumpuk dan mengganggu rekonsiliasi. | Bulatkan ke bawah (floor) di level **DO**, bukan per baris (OBD-16). |
| **G-13** | Product Eligibility | Master barang ada **per database**. Item "Maizenaku 100 gr" punya `id` berbeda di PT EGA MULTI CIPTA dan CV EGAFOOD. Eligibility berdasarkan "Product Name" (9.3) rawan salah. | Produk eligible tidak terdeteksi, atau produk lain ikut terhitung. | Eligibility disimpan sebagai `(accurate_database_id, accurate_item_id)`. UI admin membantu memilih dari hasil sync item per database, dengan pencarian `no`/`name`/`itemCategory`. Nama hanya alat bantu, bukan kunci (TD-12). |
| **G-14** | Header Discount | DO dan faktur punya diskon level header (`cashDiscount`, `cashDiscPercent`) [VERIFIED]. Jika satu DO berisi produk Maizenaku dan non-Maizenaku, diskon header harus dialokasikan. | Eligible amount kelebihan atau kekurangan. | Alokasi pro-rata terhadap nilai neto baris (OBD-05). |
| **G-15** | PPN | DO punya flag `taxable` dan `inclusiveTax` [VERIFIED]. Jika harga sudah termasuk PPN, nilai neto harus diekstrak. | Salah hitung sebesar ~11%. | Rumus eksplisit di Bagian 2.4. Perlakuan pajak = OBD-05. |
| **G-16** | Intercompany | DO antarperusahaan grup Egafood (misalnya PT TEPUNG JAGUNG NOMOR SATU menjual ke PT EGA MULTI CIPTA) akan terbaca sebagai customer biasa. | Poin diberikan ke entitas internal. | Daftar **Excluded Customers** per database (internal/intercompany) yang tidak pernah menghasilkan poin. |
| **G-17** | Jangkauan Program | Agen atau customer yang membeli **dari distributor** (bukan langsung dari entitas Egafood) tidak punya DO di Accurate Egafood. | Hanya pembeli langsung yang bisa mendapat poin. Kategori "Customer" mungkin jarang mendapat poin. | Perlu dikomunikasikan di T&C. Solusi jangka panjang ada di Phase 3 (Scan-to-Earn atau integrasi distributor) (OBD-17). |
| **G-18** | Kategori Member | Kategori dipilih user, bisa juga dari kategori customer Accurate (`category`) dan keputusan admin (3.4). Prioritasnya belum jelas. | Persentase per kategori bisa salah. | Urutan: keputusan admin > kategori Accurate (saran) > pilihan user (awal). Perubahan kategori **tidak** menghitung ulang poin yang sudah tercatat. |
| **G-19** | DO Dihapus | PRD membahas DO "dibatalkan", padahal di Accurate DO juga bisa **dihapus** (`delivery-order/delete.do` ada [VERIFIED]). Sync inkremental berbasis `lastUpdate` tidak bisa mendeteksi record yang hilang. | Poin dari DO yang dihapus tetap aktif. | Job rekonsiliasi berkala yang membandingkan daftar ID lokal vs Accurate, lalu konfirmasi via `detail.do` (Bagian 4.9). |
| **G-20** | DO Draft/Approval | DO punya `approvalStatus` (DRAFT, UNAPPROVED, APPROVED, REJECTED) [VERIFIED]. PRD tidak menyebut DO berstatus draft. | Poin Pending muncul dari DO yang belum sah. | Accrual hanya dibuat jika status DO bukan `DRAFT`/`UNAPPROVED`/`REJECTED` (OBD-04). |
| **G-21** | Database Dinonaktifkan | PRD 7.5 menyatakan database nonaktif tidak menghasilkan poin. Nasib poin **Pending** yang sudah ada dari database tersebut belum ditentukan. | Ambigu. | Rekomendasi: Pending dibekukan (tidak diproses) dan tidak dihapus. Admin bisa memilih "reverse all pending" dengan alasan (OBD-18). |
| **G-22** | Database Hilang dari Akses | Database bisa hilang dari `db-list` karena akses dicabut atau lisensi habis (`expired`, `accessibleUntil` ada di respons [VERIFIED]). | Sync gagal terus-menerus. | Status `DISCOVERY_MISSING` dan alert ke Super Admin. Data historis tetap disimpan. |
| **G-23** | Akun Accurate Pemilik Token | Token OAuth terikat ke satu user Accurate. Jika karyawan tersebut keluar, integrasi putus. | Single point of failure. | Gunakan **akun layanan khusus** (misalnya `integrasi.membership@…`) dengan akses ADMIN ke semua database yang diperlukan (TD-04). |
| **G-24** | Redemption | Belum didefinisikan: siapa boleh *Cancel* (member/admin) dan sampai status apa, siapa menanggung ongkos kirim, dan pengambilan di kantor vs pengiriman. | Alur operasional reward belum lengkap. | OBD-19. |
| **G-25** | Privacy vs Ledger | Hak hapus akun (17.5) bertentangan dengan kewajiban ledger tidak boleh dihapus (6.5). | Konflik kepatuhan. | Deaktivasi akun = anonimisasi PII. Ledger dan transaksi tetap disimpan dengan referensi pseudonim (TD-15). |
| **G-26** | QR & Campaign di MVP | PRD 10.4 dan 10.11 menampilkan QR serta Promotions di layar MVP, sedangkan roadmap menempatkannya di Phase 2. | Konflik scope. | MVP: QR **ditampilkan** (statis, berisi Membership ID). Banner promosi statis dikelola admin. Logic bonus campaign baru ada di Phase 2. |
| **G-27** | Admin Menambah Member | PRD 11.2 membolehkan admin membuat member, sedangkan registrasi wajib OTP. | Akun tanpa verifikasi pemilik. | Akun yang dibuat admin berstatus `INVITED`. Member melakukan aktivasi via OTP ke nomor tersebut. |
| **G-28** | Data Access per Perusahaan | PRD 17.2 menyebut "Database Access Restrictions", tetapi RBAC 13.x belum membatasi admin per perusahaan. | Admin CV Egafood bisa melihat data PT lain. | Tambah **data scope** per admin user: daftar database yang boleh diakses, atau "ALL" (Bagian 8). |
| **G-29** | Metrik | "Repeat Purchase Rate", "Customer Engagement", dan "Monthly Active Members" belum punya definisi. | Laporan tidak konsisten. | Definisikan di fase desain laporan. Contoh: MAM = member dengan sesi aplikasi ≥1 dalam 30 hari. |
| **G-30** | OTP Provider | Provider OTP, channel (SMS/WhatsApp), dan biaya belum ditentukan. | Biaya operasional dan deliverability. | OBD-20. |
| **G-31** | Retur | Retur di Accurate punya `returnType` (DELIVERY, INVOICE, INVOICE_DP, NO_INVOICE) dan referensi `deliveryOrderNumber`/`invoiceNumber` [VERIFIED]. Retur `NO_INVOICE` tidak menunjuk dokumen asal. | Retur tanpa referensi tidak bisa dikaitkan ke DO. | Retur dengan referensi akan mengoreksi accrual DO terkait. Retur tanpa referensi masuk antrean review manual (OBD-12). |
| **G-32** | Multi-currency | Field `currency` dan `rate` ada di DO [VERIFIED]. PRD diam soal ini. | Poin dari transaksi valas salah. | [ASUMSI] hanya IDR yang eligible. Transaksi non-IDR ditandai `NEEDS_REVIEW`. |

### 1.4 Potensi Konflik Antarfitur

| # | Konflik | Bagian PRD | Resolusi yang diusulkan |
|---|---|---|---|
| K-1 | Reversal wajib vs saldo tidak boleh negatif | 9.6 vs Rule 16 | OBD-13 (opsi: point debt, offset, atau write-off). |
| K-2 | Rekomendasi "DO Delivered" vs status Accurate | 9.5 vs API | G-02 / OBD-04. |
| K-3 | Invoice Validation (Phase 2) vs aktivasi poin di MVP | 9.5 vs 20 | G-03. |
| K-4 | "Pengurangan poin secara atomik" vs "poin dikunci" | 10.9 langkah 6 vs paragraf akhir | TD-13: **deduct saat request** (ledger REDEMPTION), refund lewat ledger `REDEMPTION_REVERSAL` saat ditolak atau dibatalkan. Tanpa status "lock" terpisah. |
| K-5 | Hak hapus akun vs ledger permanen | 17.5 vs 6.5 | G-25 / TD-15. |
| K-6 | QR dan Promotions di layar MVP vs roadmap | 10.4/10.11 vs 20 | G-26. |
| K-7 | Perubahan kategori member vs persentase per kategori | 3.4 vs 6.2 | Snapshot aturan per accrual (TD-10). Perubahan kategori hanya berlaku untuk DO berikutnya. |
| K-8 | Menghapus reward tanpa histori vs audit | 11.6 vs Rule 21 | Soft delete dengan audit log, hard delete hanya jika tidak ada referensi. |
| K-9 | Dashboard menampilkan "Redeemed Points" sebagai saldo | 5.2 | "Redeemed" adalah **akumulasi historis**, bukan saldo yang bisa dipakai. Label UI harus jelas. |

### 1.5 Rekomendasi Penyempurnaan Sistem (ringkas)

1. Tambahkan **Fase 0 — POC Integrasi Accurate** sebelum MVP.
2. Tetapkan **satu basis nilai** (DO line atau Invoice line) berdasarkan hasil POC.
3. Tetapkan **faktor verifikasi kepemilikan Customer ID** (G-04).
4. Tambahkan **Program Effective Date**, **Excluded Customers**, dan **Point Debt Policy**.
5. Tambahkan **data scope per database** pada RBAC.
6. Jalankan **maker-checker** (persetujuan oleh orang kedua) untuk manual adjustment di atas ambang tertentu dan untuk unmapping.
7. Jadikan **raw payload Accurate** (JSONB) sebagai jejak audit setiap perhitungan poin, sehingga setiap poin bisa ditelusuri ke versi dokumen sumber yang menghasilkannya.

---

## 2. BUSINESS PROCESS FLOW

### 2.1 End-to-End (alur utama)

```mermaid
flowchart LR
    A[Customer Registration<br/>OTP HP] --> B[Customer ID Mapping<br/>DB + Customer Internal ID]
    B --> C{Verifikasi kepemilikan}
    C -- HP cocok di Accurate --> D[LINKED]
    C -- Tidak cocok --> E[PENDING_VERIFICATION<br/>Admin review]
    E -- Approve --> D
    E -- Reject --> X[REJECTED]

    S[Accurate: DO dibuat/diubah] --> T[Sync Worker per DB<br/>list.do lastUpdate + detail.do]
    T --> U[Simpan raw + normalisasi DO]
    U --> V{Identifikasi customer<br/>DB + customer.id}
    V -- Ada mapping LINKED --> W[Product Eligibility<br/>DB + item.id]
    V -- Tidak ada --> UC[Unclaimed Accrual]
    W --> Y[Hitung Eligible Amount<br/>& Points 10% rule snapshot]
    Y --> Z[Ledger: EARNING ke bucket PENDING]
    Z --> AA{Validasi final<br/>sesuai OBD-04}
    AA -- Terpenuhi & akun VERIFIED --> AB[Ledger: PENDING→AVAILABLE]
    AB --> AC[Reward Redemption]
    D -. Claim unclaimed dalam window .-> UC
    UC -. di-assign ke membership .-> Z
```

### 2.2 Registrasi & Customer ID Mapping

```mermaid
sequenceDiagram
    actor M as Member (Android)
    participant API as Backend API
    participant DB as Membership DB
    participant ADM as Membership Admin

    M->>API: send-otp(phone)
    API-->>M: OTP (rate-limited)
    M->>API: verify-otp → register(kategori, data profil)
    API->>DB: user + membership (status REGISTERED → PENDING_VERIFICATION)
    M->>API: link-customer(customer_no, [database opsional])
    API->>DB: cari di accurate_customers (DB aktif saja)
    alt 0 hasil
        API-->>M: "Tidak ditemukan" → opsi ajukan manual (upload bukti DO/faktur)
    else >1 database cocok
        API-->>M: pilih perusahaan (alias DB, nama customer DI-MASK)
    end
    API->>DB: cek mapping aktif lain untuk (db, customer_id)
    alt Sudah dipakai akun lain
        API->>DB: mapping PENDING (flag CONFLICT) → antrean admin
    else HP terverifikasi == mobilePhone/whatsappNo Accurate
        API->>DB: mapping LINKED (auto, verified_by=SYSTEM_RULE)
    else
        API->>DB: mapping PENDING_VERIFICATION
        ADM->>API: approve / reject (+alasan)
    end
    API->>DB: Claim unclaimed accruals dalam claim window
    API-->>M: notifikasi hasil
```

**Aturan kunci:**
- Pencarian customer menggunakan **cache lokal hasil sync** (`accurate_customers`), bukan memanggil Accurate secara real-time (supaya tidak terkena rate limit dan lebih cepat).
- Data customer Accurate yang ditampilkan ke user **sebelum** terverifikasi harus di-mask (misalnya "Toko M***ur"), agar endpoint ini tidak menjadi alat pengintaian data pelanggan.
- Satu `(database, customer_id)` hanya boleh punya **satu mapping aktif** (`PENDING_VERIFICATION` atau `LINKED`). Ini ditegakkan oleh partial unique index (Bagian 6).
- Satu membership **boleh** punya banyak mapping lintas database (PRD 8.3), masing-masing diverifikasi sendiri.

### 2.3 Pemrosesan Delivery Order → Poin

```mermaid
flowchart TD
    A[DO berubah di Accurate] --> B[Sync: list.do filter lastUpdate ≥ watermark − overlap]
    B --> C[detail.do per DO id]
    C --> D{payload_hash berubah?}
    D -- Tidak --> Z1[Skip: idempotent]
    D -- Ya --> E[Simpan revisi DO + baris]
    E --> F{DB aktif & DO valid?<br/>bukan DRAFT/UNAPPROVED/REJECTED<br/>transDate ≥ program start<br/>customer bukan excluded<br/>currency IDR}
    F -- Tidak --> G[Target points = 0]
    F -- Ya --> H[Hitung eligible amount per baris eligible]
    H --> I[Target points = floor(eligible × pct snapshot)]
    G --> J[Bandingkan dengan points yang sudah diposting untuk accrual ini]
    I --> J
    J -- Selisih = 0 --> Z2[Tidak ada ledger baru]
    J -- Selisih ≠ 0 --> K[Ledger delta: EARNING / ADJUSTMENT / REVERSAL<br/>idempotency_key = accrual_id:revision]
    K --> L{Accrual punya membership?}
    L -- Tidak --> M[Status UNCLAIMED]
    L -- Ya --> N[Bucket PENDING / AVAILABLE sesuai state]
```

**Prinsip target-state (TD-07):** sistem tidak menambah poin secara inkremental setiap kali sync. Untuk setiap DO, sistem menghitung *berapa seharusnya* poinnya, lalu memposting **selisih** terhadap yang sudah tercatat. Sync ulang 100 kali menghasilkan hasil yang sama (idempotent). DO yang dibatalkan berarti target 0, sehingga otomatis terjadi reversal.

### 2.4 Rumus Eligible Amount (usulan, menunggu OBD-05)

Per baris DO yang eligible (item ada di `eligible_products` untuk database tersebut):

```
gross_line        = quantity × unitPrice
line_discount     = itemCashDiscount  (atau gross_line × itemDiscPercent/100)   [semantik field: PERLU VERIFIKASI]
net_line          = gross_line − line_discount
header_disc_alloc = header_cash_discount × (net_line / Σ net_line seluruh baris DO)   ← alokasi pro-rata (G-14)
net_after_disc    = net_line − header_disc_alloc
eligible_line     = inclusiveTax ? net_after_disc / (1 + tarif_PPN) : net_after_disc  ← jika OBD-05 = tanpa pajak
Eligible Amount   = Σ eligible_line (ongkir & biaya tambahan TIDAK termasuk)
Earned Points     = floor(Eligible Amount × pct_snapshot)        (+ bonus campaign Phase 2)
```

> Tarif PPN dan cara Accurate menyimpan diskon wajib diuji di POC, karena response schema `detail.do` tidak dipublikasikan di OpenAPI resmi.

### 2.5 State Machine

**Account Status** (PRD 4.4, ditambah `INVITED` untuk G-27):
`INVITED → REGISTERED → PENDING_VERIFICATION → VERIFIED | REJECTED`; `VERIFIED ↔ SUSPENDED`; `* → INACTIVE` (deaktivasi/anonimisasi).

**Mapping Status** (PRD 8.4): `UNLINKED → PENDING_VERIFICATION → LINKED | REJECTED`; `LINKED ↔ SUSPENDED`; `LINKED → UNLINKED` (unmapping, wajib otorisasi dan alasan).

**Point Accrual (per DO)**:

```mermaid
stateDiagram-v2
    [*] --> UNCLAIMED: DO tanpa mapping
    [*] --> PENDING: DO dengan mapping
    UNCLAIMED --> PENDING: Member LINKED dalam claim window
    UNCLAIMED --> EXPIRED_UNCLAIMED: Lewat claim window
    PENDING --> AVAILABLE: Validasi final + akun VERIFIED
    PENDING --> REVERSED: DO batal/hapus/target 0
    AVAILABLE --> ADJUSTED: DO revisi / retur parsial (delta)
    ADJUSTED --> AVAILABLE
    AVAILABLE --> REVERSED: DO batal/hapus/retur penuh
    PENDING --> ON_HOLD: DB dinonaktifkan / konflik mapping
    ON_HOLD --> PENDING: Dipulihkan admin
```

Status **Redeemed** dan **Expired** di PRD 6.3 dilacak di level **point lot** (berapa dari lot sudah dikonsumsi atau kedaluwarsa), bukan di level accrual (TD-09).

**Redemption** (PRD 10.9): `REQUESTED → APPROVED → PROCESSING → SHIPPED → COMPLETED`; `REQUESTED/APPROVED → REJECTED` (refund poin); `REQUESTED → CANCELLED` (oleh member, OBD-19, refund poin).

### 2.6 Redemption (atomik)

Dalam **satu transaksi database**:
1. `SELECT … FOR UPDATE` pada `point_balances` (member) dan `rewards` (stok).
2. Validasi: akun VERIFIED, reward aktif dan sesuai target kategori, `available ≥ required_points`, `stock ≥ 1`.
3. Insert `redemptions` (nomor unik, `idempotency_key` dari header client).
4. Ledger `REDEMPTION` (−poin, bucket AVAILABLE), konsumsi lot FIFO (yang paling cepat kedaluwarsa dulu).
5. Kurangi stok dan catat `reward_stock_movements`.
6. Tulis `outbox_events` (notifikasi). Commit.

Request ganda dengan `Idempotency-Key` yang sama mengembalikan hasil yang sama, tanpa redemption kedua.

### 2.7 Reversal, Revisi, dan Retur

| Kejadian di Accurate | Deteksi | Efek |
|---|---|---|
| DO diubah (qty/harga/item) | `lastUpdate` berubah dan `payload_hash` berbeda | Hitung ulang target, posting delta (ADJUSTMENT +/−). |
| DO di-reject/kembali ke draft | Status atau approvalStatus | Target 0, reversal. |
| DO dihapus | Rekonsiliasi: ID hilang dari list dan `detail.do` gagal (perilaku pasti: PERLU VERIFIKASI) | Target 0, REVERSAL, dan tandai `deleted_in_source`. |
| Retur dengan referensi DO/Faktur | Sync `sales-return` | Kurangi target accrual DO terkait sebesar nilai eligible yang diretur. |
| Retur tanpa referensi | Sync `sales-return` (`returnType = NO_INVOICE`) | Antrean review manual Finance. |
| Faktur dibatalkan/dihapus (jika basis aktivasi = faktur) | Sync faktur + rekonsiliasi | Accrual kembali ke PENDING (jika belum dipakai) atau mengikuti OBD-13. |

---

## 3. SYSTEM ARCHITECTURE RECOMMENDATION

### 3.1 Gambaran Komponen

```mermaid
flowchart TB
    subgraph Clients
        AND[Android App<br/>Flutter]
        WEB[Admin Dashboard<br/>Next.js + TS]
    end
    subgraph Edge
        GW[Reverse Proxy / TLS<br/>rate limit, WAF dasar]
    end
    subgraph Backend["Go Modular Monolith (satu repo, satu binary, 3 mode)"]
        APIP[api process<br/>REST /api/v1]
        WRK[worker process<br/>sync, points, notif]
        SCH[scheduler process<br/>cron enqueue]
        subgraph Modules
            M1[auth] --- M2[membership] --- M3[mapping]
            M4[accurate-integration] --- M5[transactions] --- M6[points/ledger]
            M7[rewards/redemption] --- M8[campaign] --- M9[notification]
            M10[reporting] --- M11[admin-rbac/audit]
        end
    end
    PG[(PostgreSQL<br/>OLTP + job queue)]
    OBJ[(Object Storage<br/>gambar reward, banner, export)]
    FCM[Firebase Cloud Messaging]
    OTP[OTP Provider<br/>SMS/WhatsApp]
    KMS[Secret Manager / KMS<br/>enkripsi token Accurate]
    AOL[Accurate Online<br/>account.accurate.id + host per DB]

    AND --> GW --> APIP
    WEB --> GW
    APIP --> PG
    WRK --> PG
    SCH --> PG
    WRK --> AOL
    APIP -. OAuth callback .-> AOL
    WRK --> FCM
    APIP --> OTP
    APIP --> OBJ
    WRK --> KMS
    APIP --> KMS
```

### 3.2 Keputusan Arsitektur Utama

| TD | Keputusan | Alasan | Alternatif yang ditolak |
|---|---|---|---|
| **TD-01** | **Modular monolith** di Go. 15 "service" di PRD 14.1 menjadi **modul** dengan batas package yang tegas, antar modul hanya lewat interface. | Tim kecil, domain sangat transaksional (ledger butuh transaksi ACID lintas modul: redemption + stok + ledger). Microservice menambah distributed transaction dan beban operasional tanpa manfaat di skala awal. Modul tetap bisa dipecah nanti. | Microservices sejak awal. |
| **TD-02** | Satu binary dengan 3 mode proses: `api`, `worker`, `scheduler`. | Sinkronisasi tidak membebani request user (PRD 19.1). Worker bisa di-scale terpisah. | Goroutine sync di dalam proses API. |
| **TD-03** | **Job queue berbasis PostgreSQL** (mis. library River untuk Go, atau tabel `jobs` + `SELECT … FOR UPDATE SKIP LOCKED`). Redis opsional untuk cache dan rate limit. | Job dan perubahan data bisa di-commit dalam **satu transaksi** (transactional enqueue), tanpa infrastruktur tambahan. Volume Egafood (ribuan DO/hari) jauh di bawah batas Postgres. | RabbitMQ/Kafka di MVP. |
| **TD-04** | Integrasi Accurate memakai **akun layanan khusus** Egafood dengan akses ADMIN ke semua database. | Menghindari ketergantungan pada akun pribadi karyawan (G-23). | Akun pribadi Super Admin. |
| **TD-05** | Aplikasi Android **tidak pernah** berkomunikasi dengan Accurate. Semua lewat backend. | Keamanan token, kontrol rate limit, konsistensi. | — |
| **TD-06** | **Staging layer**: setiap dokumen Accurate disimpan mentah (JSONB + hash) sebelum dinormalisasi. | Audit "poin ini berasal dari versi DO mana", bisa reprocess tanpa memanggil Accurate lagi, dan debugging mapping field. | Langsung normalisasi tanpa raw. |
| **TD-07** | Perhitungan poin **target-state + delta posting** per DO. | Idempotent secara alami dan menangani update, cancel, maupun retur dengan satu algoritma. | Event inkremental ("tambah X poin setiap ada event"). |
| **TD-14** | **Transactional outbox** untuk notifikasi dan event lintas modul. | Notifikasi tidak hilang dan tidak terkirim untuk transaksi yang di-rollback. | Kirim FCM langsung di dalam transaksi. |

### 3.3 Background Workers (daftar job)

| Job | Pemicu | Isi | Konkurensi |
|---|---|---|---|
| `accurate.token.refresh` | Terjadwal harian; refresh ≥1 hari sebelum expire | `POST /oauth/token grant_type=refresh_token` [VERIFIED] | 1 per akun |
| `accurate.db.discover` | Manual (Refresh) + harian | `db-list.do`, upsert `accurate_databases`, tandai yang hilang | 1 per akun |
| `accurate.db.session.ensure` | Sebelum batch sync | `db-check-session.do` / `db-refresh-session.do` / `open-db.do` [VERIFIED] | per DB |
| `accurate.sync.customers` | Terjadwal (mis. tiap 30 menit) + manual | Incremental `customer/list.do` filter `lastUpdate` | per DB, independen |
| `accurate.sync.items` | Terjadwal harian + manual | `item/list.do` (untuk UI eligibility) | per DB |
| `accurate.sync.delivery_orders` | Terjadwal (mis. tiap 10–15 menit) + manual + webhook (Phase 2) | list lalu `detail.do` per ID | per DB, independen |
| `accurate.sync.sales_invoices` | Terjadwal | untuk aktivasi (OBD-04) | per DB |
| `accurate.sync.sales_returns` | Terjadwal | untuk koreksi | per DB |
| `accurate.reconcile` | Harian (malam) | Deteksi dokumen terhapus dalam jendela N hari | per DB |
| `points.process_accrual` | Di-enqueue oleh sync | Target-state calculation + ledger delta | dikunci per DO |
| `points.activate` | Di-enqueue oleh sync faktur + terjadwal | Pending → Available | dikunci per member |
| `points.expire` | Harian | Expire lot yang lewat masa berlaku | dikunci per member |
| `points.expiry_reminder` | Harian | Notifikasi H-30/H-7 (konfigurasi) | — |
| `unclaimed.expire` | Harian | Unclaimed lewat window menjadi `EXPIRED_UNCLAIMED` | — |
| `notification.dispatch` | Outbox poller | FCM + inbox | paralel |
| `report.export` | Manual | Excel/PDF ke object storage | antre |

**Isolasi kegagalan per database (PRD 7.8, 12.6, Rule 25):** setiap job sync membawa `accurate_database_id` dan dieksekusi sebagai job terpisah. Error di satu DB hanya menandai job DB tersebut (retry dengan exponential backoff, lalu dead-letter setelah N kali). "Sync All Active Databases" = enqueue N job independen, **bukan** satu loop besar.

### 3.4 Authentication

| Sisi | Mekanisme |
|---|---|
| Member (Android) | OTP HP → JWT access token (umur pendek, mis. 15 menit) + refresh token **opaque** yang disimpan di DB (hash) dengan **rotation** dan deteksi reuse (PRD 17.1). Refresh token terikat ke `device_id`. Opsional PIN 6 digit/biometrik untuk login ulang (OBD-21). |
| Admin (Web) | Email + password (Argon2id) + **TOTP 2FA wajib** untuk role dengan izin Configure/Approve [REKOMENDASI]. Session cookie `HttpOnly`/`Secure`/`SameSite` via BFF Next.js, atau JWT dengan refresh. |
| Accurate | OAuth 2.0 Authorization Code (platform *Website*) [VERIFIED]. Token dienkripsi dengan envelope encryption (KMS/secret manager). PRD 15.3 `token_reference` = pointer ke secret terenkripsi. |
| Pemisahan | `member_users` dan `admin_users` di **tabel terpisah**, dengan audience JWT berbeda (TD-16). |

### 3.5 Keamanan & Observability (ringkas)

- Rate limit: OTP (per HP, per IP, per device), login, link-customer (anti-enumerasi), redeem.
- Validasi ownership di setiap endpoint member: `membership_id` diambil dari token, **tidak pernah** dari parameter.
- Structured logging dengan `correlation_id` per job sync dan per request. Metrik per DB: durasi sync, jumlah record, error rate, lag watermark.
- Alert: token Accurate gagal refresh, DB gagal sync > X kali, lag sync > Y jam, saldo negatif terdeteksi (seharusnya mustahil), selisih rekonsiliasi.

---

## 4. ACCURATE ONLINE INTEGRATION FEASIBILITY ANALYSIS

> Sumber utama: halaman resmi `accurate.id/api-integration/*` dan OpenAPI resmi `https://account.accurate.id/open-api/json.do` (versi skema **1.6100.5146**, diunduh 23 Nov 2026). Lihat Lampiran B.

### 4.1 Ringkasan Kemampuan Terverifikasi

| Kebutuhan PRD | Kemampuan Accurate | Status |
|---|---|---|
| Autentikasi akun administrator | OAuth 2.0: `GET https://account.accurate.id/oauth/authorize` (params `client_id`, `response_type=code`, `redirect_uri`, `scope`), tukar code di `POST https://account.accurate.id/oauth/token` dengan Basic Auth `client_id:client_secret` | [VERIFIED] |
| Masa berlaku token | Access token expire **15 hari**, `expires_in: 1295999`. Refresh token tersedia pada flow Authorization Code. Disarankan refresh minimal 1 hari sebelum expire | [VERIFIED] |
| Database Discovery | `GET https://account.accurate.id/api/db-list.do` (Bearer) mengembalikan array database: `id`, `alias`, `admin`, `dataAccessType`, `expired`, `trial`, `licenseEnd`, `accessibleUntil`, dll | [VERIFIED] |
| Database Selection | `GET /api/open-db.do?id={dbId}` mengembalikan `session`, `host`, `admin`, `accessibleUntil` | [VERIFIED] |
| Session management | `db-check-session.do`, `db-refresh-session.do`, `db-status.do`, `db-detail.do` | [VERIFIED] (endpoint ada; perilaku umur session: PERLU VERIFIKASI) |
| Akses data per database | Header `Authorization: Bearer {token}` + `X-Session-ID: {session}` ke `{host}/accurate/api/...` | [VERIFIED] |
| Customer sync | `customer/list.do`, `customer/detail.do`. Filter `filter.lastUpdate`, `filter.no`, `filter.suspended`, `filter.customerCategoryId`. Field list mencakup `id`, `customerNo`, `name`, `mobilePhone`, `whatsappNo`, `email`, `category`, `suspended`, `lastUpdate`, `billAddress` | [VERIFIED] (field list dari contoh kode resmi Accurate) |
| DO sync | `delivery-order/list.do`, `delivery-order/detail.do`. Filter `filter.lastUpdate` (op `GREATER_EQUAL_THAN`, dll., format `dd/MM/yyyy HH:mm:ss`), `filter.status`, `filter.customerId`, `filter.transDate`, `sp.page`, `sp.pageSize`, `sp.sort` | [VERIFIED] |
| Status DO | Enum: `DRAFT, INVOICED, PARTIAL_INVOICED, REJECTED, SENT, UNAPPROVED`. Approval: `DRAFT, UNAPPROVED, APPROVED, REJECTED, NEXTUSER_TOAPPROVED` | [VERIFIED] (arti `SENT`: PERLU VERIFIKASI) |
| Nilai DO | Field list DO **tidak** memuat total. Baris DO (dari skema save) memuat `itemNo`, `quantity`, `itemUnitName`, `unitPrice`, `itemDiscPercent`, `itemCashDiscount`, `salesOrderNumber`, `useTax1..3`. Header: `cashDiscount`, `cashDiscPercent`, `taxable`, `inclusiveTax`, `currencyCode`, `rate` | [VERIFIED-PARSIAL]: nama field response `detail.do` harus dikonfirmasi lewat call nyata |
| Relasi DO → Faktur | Baris Faktur Penjualan punya `deliveryOrderNumber`. Faktur punya filter `outstanding`, `lastPaymentDate`, field `primeOwing`, `totalAmount`, `statusName` | [VERIFIED] (nama field) |
| Retur | `sales-return/list.do`/`detail.do`. `returnType: DELIVERY, INVOICE, INVOICE_DP, NO_INVOICE`. Referensi `deliveryOrderNumber`, `invoiceNumber` | [VERIFIED] |
| Item master | `item/list.do`, `item/detail.do`, `item-category/list.do` | [VERIFIED] |
| Webhook | Ada tipe webhook termasuk `DELIVERY_ORDER`, `CUSTOMER`, `SALES_INVOICE`, `SALES_INVOICE_OWING`, `SALES_RETURN`, `SALES_RECEIPT`, `ITEM`. Ada `webhook-history.do` (khusus token developer aplikasi, rentang ≤24 jam) dan `webhook-renew.do` (memperpanjang masa aktif webhook) | [VERIFIED-PARSIAL]: cara registrasi URL, format payload, signature, dan masa aktif ada di Area Developer (perlu login), belum terverifikasi |
| Rate limit | Maks **8 panggilan API per detik** dan **8 proses paralel** | [VERIFIED] (cakupan per token/per DB/per aplikasi: PERLU VERIFIKASI) |
| Perpindahan host | Host bisa berubah dan mengembalikan **HTTP 308**. Client wajib follow redirect, mempertahankan method, **dan meneruskan header Authorization** | [VERIFIED] |
| API Token (alternatif OAuth) | Untuk pemakaian internal organisasi, tanpa refresh token. Header `Authorization: Bearer {api_token}`, `X-Api-Timestamp`, `X-Api-Signature = HMAC-SHA256(secret, timestamp)`. Host di-resolve via `account.accurate.id/api/api-token.do` dengan field `d.database.host` (**satu database per token**) | [VERIFIED-PARSIAL] (disebut di halaman OAuth resmi; detail dari repo contoh resmi `aol-integration/accurate-schema-mcp`) |
| Error | `invalid_token`, `insufficient_scope`, "Parameter session harus diisi". Accurate juga bisa membalas HTTP 200 dengan `{"s": false}` | [VERIFIED] |

### 4.2 Accurate Account Authentication — rekomendasi

**TD-17: OAuth 2.0 Authorization Code sebagai metode utama. API Token sebagai fallback per database.**

| Kriteria | OAuth Authorization Code | API Token |
|---|---|---|
| Dynamic Database Discovery (PRD 7.4) | **Ya.** Satu token, `db-list.do` mengembalikan semua DB yang bisa diakses akun | Tidak. Satu token per database, registrasi manual |
| Database baru tanpa ubah kode (Rule 27) | Ya, cukup klik "Refresh database list" | Ya, tetapi admin harus membuat token baru di Accurate dan mendaftarkannya |
| Pemeliharaan token | Refresh berkala (15 hari) | Tanpa refresh, tetapi secret per DB harus dikelola |
| Kesesuaian PRD 7.3 ("menghubungkan akun", "memberikan otorisasi") | Persis | Sebagian |

**Alur koneksi (Web Admin):**
1. Super Admin klik "Hubungkan Akun Accurate". Backend membuat `state` acak (anti-CSRF, disimpan di server) lalu redirect ke `https://account.accurate.id/oauth/authorize?client_id=…&response_type=code&redirect_uri=…&scope=…&state=…`. *(Dukungan parameter `state` tidak disebut di dokumentasi. Jika tidak dikembalikan Accurate, gunakan session cookie terikat. PERLU VERIFIKASI.)*
2. Callback ke backend (`/api/v1/integrations/accurate/oauth/callback`). Backend menukar code di `/oauth/token` (server-side, client secret tidak pernah ke browser).
3. Simpan `access_token`, `refresh_token`, `expires_at`, `scope`, dan identitas user Accurate (`user.id`, `user.email`) terenkripsi.
4. Langsung jalankan `db.discover`.

**Scope minimum (read-only, prinsip least privilege, TD-18):**
`customer_view delivery_order_view sales_invoice_view sales_return_view item_view` ditambah opsional `sales_receipt_view` (jika OBD-04 = lunas dan butuh detail pembayaran) dan `customer_category_view`.
Sistem **tidak meminta** scope `_save` atau `_delete`, sehingga secara teknis Membership tidak mungkin mengubah data Accurate (menegakkan Rule 20 di level otorisasi).

**Registrasi aplikasi:** didaftarkan di Area Developer (`https://account.accurate.id/developer`) dengan platform *Website* (mendukung Authorization Code dan Implicit [VERIFIED]). Platform Android hanya mendukung Implicit, dan karena itu **tidak dipakai** (TD-05).

### 4.3 Database Discovery, Selection, Activation

```mermaid
sequenceDiagram
    participant SA as Super Admin
    participant BE as Backend
    participant AOL as account.accurate.id
    SA->>BE: Refresh database list
    BE->>AOL: GET /api/db-list.do (Bearer)
    AOL-->>BE: [{id, alias, admin, expired, accessibleUntil, ...}]
    BE->>BE: Upsert accurate_databases by accurate_db_id<br/>baru → DISCOVERED (integration INACTIVE)<br/>tidak ada lagi → DISCOVERY_MISSING
    SA->>BE: Activate DB X (pilih jadwal sync)
    BE->>AOL: GET /api/open-db.do?id=X
    AOL-->>BE: {session, host}
    BE->>BE: simpan host+session (terenkripsi), status CONNECTED, ACTIVE
    BE->>BE: enqueue initial sync (customers → items → DO backfill)
```

**Aturan:**
- Database baru hasil discovery **tidak otomatis aktif**. Super Admin harus mengaktifkannya secara eksplisit (mencegah DB uji atau sample ikut menghasilkan poin). DB dengan `sample: true`/`demo: true` ditandai di UI.
- Nama perusahaan diambil dari `alias` dan **tidak pernah hardcode**. Alias bisa berubah di Accurate, jadi kunci tetap `accurate_db_id`.
- **Unik global** pada `accurate_db_id` (TD-19): jika dua akun Accurate terhubung ke database yang sama, DB itu tetap hanya punya satu record dan satu "akun pemilik" sync. Ini mencegah double sync yang berujung double points.
- **Fallback manual (PRD 7.4):** form "Tambah Database via API Token" (auth_type = `API_TOKEN`). Model data yang sama, beda strategi autentikasi (Strategy pattern di modul integrasi).

### 4.4 Session & Host Handling

- `session` dan `host` disimpan per database. Sebelum batch sync, jalankan `db-check-session.do`. Jika tidak valid, `db-refresh-session.do` atau `open-db.do` ulang.
- **HTTP 308 [VERIFIED]:** HTTP client Go secara default **tidak meneruskan header `Authorization`** saat redirect ke host yang bukan domain atau subdomain dari host asal. Perlu `CheckRedirect` kustom yang meneruskan `Authorization` dan `X-Session-ID` **hanya** jika host tujuan berakhiran `.accurate.id`, lalu memperbarui `host` tersimpan setelah 308 (TD-20).
- Respons `{"s": false}` dengan HTTP 200 diperlakukan sebagai error dan dipetakan ke kode internal (Bagian 4.10).

### 4.5 Rate Limit Strategy

- Batas resmi: 8 call per detik dan 8 paralel [VERIFIED]. Cakupannya (per token, per DB, atau per aplikasi) **belum terdokumentasi**, jadi asumsi konservatif (TD-21): **satu token bucket 8 rps dan satu semaphore 8 slot per akun Accurate (per token)**, dibagi ke semua database dari akun tersebut. Target operasional 5 rps / 5 paralel untuk menyisakan ruang bagi pemakaian Accurate lain milik Egafood.
- Estimasi beban: misalkan 5 DB × 1.000 DO/hari = 5.000 `detail.do` + ±250 `list.do` (page 20). Pada 5 rps butuh ±17,5 menit/hari. **Masih sangat layak.** Backfill awal (misalnya 12 bulan histori) dijalankan bertahap di malam hari.
- Pada error rate limit: backoff eksponensial dengan jitter. Job sync bersifat resumable (watermark dan halaman disimpan).

### 4.6 Multi-Database Synchronization

| Aspek | Desain |
|---|---|
| Independensi | 1 job = 1 (database, entity). Kegagalan tidak menular ke DB lain. |
| Cursor | `sync_cursors(database_id, entity, watermark_last_update)`. Query: `filter.lastUpdate.op=GREATER_EQUAL_THAN`, `filter.lastUpdate.val = watermark − overlap (mis. 10 menit)`, `sp.sort=lastUpdate|asc` *(sort berdasarkan lastUpdate: PERLU VERIFIKASI)*. |
| Overlap | Granularitas `lastUpdate` adalah detik. Overlap menjamin tidak ada record terlewat, dan duplikatnya aman karena idempotent (hash). |
| Zona waktu | Format `dd/MM/yyyy HH:mm:ss` tanpa zona. [ASUMSI] WIB, wajib diverifikasi. Simpan internal dalam UTC. |
| Watermark maju | Watermark hanya maju setelah **semua** halaman dan detail berhasil diproses dan di-commit. |
| Manual sync | "Sync Selected Database" = enqueue job DB itu. "Sync All Active" = enqueue N job. Keduanya tercatat di `sync_runs` beserta `triggered_by`. |
| Initial/backfill | Rentang `transDate` yang dikonfigurasi (≥ `program_effective_date` − claim window). |

### 4.7 Customer Synchronization

- Incremental `customer/list.do` dengan `fields=id,customerNo,name,mobilePhone,whatsappNo,email,category,suspended,lastUpdate,billAddress,branch` (pemilihan field via parameter `fields` [VERIFIED]).
- Normalisasi nomor HP ke E.164 (`+62…`) untuk pencocokan di G-04. Simpan versi asli juga.
- `suspended = true` di Accurate memunculkan peringatan pada mapping terkait. Perubahan status mapping otomatis = OBD-22.
- Customer **tidak pernah dihapus** di sisi Membership. Jika hilang di Accurate, ditandai `deleted_in_source`.

### 4.8 Delivery Order Synchronization

1. `delivery-order/list.do` (fields: `id, number, transDate, customer, customerNo, statusName, approvalStatus, lastUpdate, currency`) dengan watermark.
2. Untuk setiap `id`: `delivery-order/detail.do?id=…`, simpan raw ke `accurate_raw_documents` beserta `payload_hash` (SHA-256 dari JSON kanonis).
3. Jika hash sama dengan revisi terakhir, berhenti (idempotent).
4. Jika berbeda, buat `delivery_order_revisions` baru, upsert `delivery_orders` dan baris, lalu enqueue `points.process_accrual(do_id)`.
5. Identitas transaksi: **`(accurate_database_id, accurate_do_id)`**. `number` hanya untuk tampilan dan pencarian (Rule 26) [VERIFIED bahwa `id` dan `number` adalah field terpisah].

### 4.9 Duplicate Prevention & Transaction Reversal

**Lapisan anti-double-points:**

| Lapis | Mekanisme |
|---|---|
| L1 Sumber | `UNIQUE (accurate_database_id, accurate_do_id)` pada `delivery_orders`. |
| L2 Revisi | `UNIQUE (delivery_order_id, payload_hash)` pada revisi. Payload yang sama tidak diproses dua kali. |
| L3 Accrual | `UNIQUE (delivery_order_id, program_id)` pada `point_accruals`. Satu DO hanya punya satu accrual per program. |
| L4 Ledger | `UNIQUE (idempotency_key)` pada `point_ledger`, dengan format `ACCRUAL:{accrual_id}:REV:{revision_no}:{bucket}`. |
| L5 Konkurensi | `pg_advisory_xact_lock(hash(delivery_order_id))` saat memproses accrual, dan `SELECT … FOR UPDATE` pada `point_balances`. |
| L6 Target-state | Delta = target − Σ posting sebelumnya, sehingga reprocessing selalu konvergen. |
| L7 DB ganda | `UNIQUE (accurate_db_id)` global (TD-19). |

**Deteksi DO yang dihapus (G-19):** `accurate.reconcile` harian mengambil semua `id` DO di jendela `transDate` N hari terakhir (konfigurasi, misalnya 90 hari) dari list.do (`fields=id`, halaman besar), lalu membandingkan dengan lokal. ID lokal yang tidak ada di Accurate dicek ulang lewat `detail.do`. Jika gagal karena not found, tandai `deleted_in_source` dan target 0, yang menghasilkan reversal. *(Perilaku respons `detail.do` untuk ID terhapus: PERLU VERIFIKASI.)*
Webhook `DELIVERY_ORDER` (Phase 2) bisa mempercepat deteksi, **jika** payload-nya terbukti memuat aksi hapus.

### 4.10 Synchronization Error Handling

| Kelas error | Contoh | Penanganan |
|---|---|---|
| Auth | `invalid_token`, 401 | Coba refresh token sekali. Jika gagal, status akun `AUTH_ERROR`, hentikan semua sync akun itu, alert Super Admin (perlu re-connect). |
| Scope | `insufficient_scope` | Status `SCOPE_ERROR`, alert. Reconnect dengan scope yang benar. |
| Session | "Parameter session harus diisi", session invalid | `db-refresh-session` / `open-db`, lalu retry. |
| Host | 308 | Follow redirect + update host (TD-20). |
| Rate limit | (kode persisnya PERLU VERIFIKASI) | Backoff + jitter, job tidak dianggap gagal. |
| Transient | 502/503/504, timeout | Retry eksponensial (maks 5), lalu dead-letter. |
| Data | Field tidak sesuai, currency non-IDR, item tidak dikenal | Record ke `sync_record_errors` (status `NEEDS_REVIEW`). **Record lain tetap diproses.** |
| Lisensi | `expired: true` / lewat `accessibleUntil` | Status DB `LICENSE_EXPIRED`, sync dihentikan, alert. |

Semua tercatat di `sync_runs` (ringkasan) dan `sync_record_errors` (per record, dengan tombol "Retry" di admin). Ini memenuhi PRD 7.9.

### 4.11 Customer ID Mapping (integrasi)

- Kunci mapping: `(accurate_database_id, accurate_customer_id)` dengan `accurate_customer_id` = `customer.id` Accurate (internal, numerik). `customerNo` disimpan sebagai atribut, karena **nomor bisa diubah** di Accurate, sementara ID internal tetap. *(Imutabilitas `id`: diasumsikan sebagai primary key Accurate. Konfirmasi di POC.)*
- DO menunjuk customer via objek `customer` (memuat `id`) dan `customerNo` [VERIFIED, nama field]. Identifikasi **selalu** memakai `customer.id`.

### 4.12 Checklist Verifikasi POC (Fase 0)

| # | Yang diverifikasi | Cara |
|---|---|---|
| P-01 | Struktur response `delivery-order/detail.do` (nama field baris, harga, diskon, pajak, `customer.id`) | Call nyata ke 5 DB, sampel ≥50 DO per DB |
| P-02 | Apakah harga DO selalu terisi dan sama dengan faktur | Bandingkan DO vs faktur untuk sampel yang sama |
| P-03 | Arti status `SENT` dan transisi status DO | Uji dengan tim operasional Accurate Egafood |
| P-04 | Respons `detail.do` untuk DO yang dihapus | Uji di DB sandbox/trial |
| P-05 | Zona waktu `lastUpdate` dan dukungan `sp.sort=lastUpdate` | Uji |
| P-06 | Cakupan rate limit (per token/DB/app) dan kode errornya | Uji beban terkontrol atau tanyakan ke email support API Accurate (tercantum di halaman Informasi Kesalahan API) |
| P-07 | Umur `session` dari `open-db` | Observasi |
| P-08 | Webhook: cara registrasi, format payload, signature, masa aktif, aksi delete | Area Developer + uji |
| P-09 | Parameter `state` di OAuth authorize | Uji |
| P-10 | Apakah refresh token berotasi | Uji refresh 2× |
| P-11 | Field relasi faktur → DO di response `sales-invoice/detail.do` | Call nyata |
| P-12 | Status lunas: `primeOwing = 0` / `outstanding = false` | Call nyata |
| P-13 | Item Maizenaku di tiap DB (`item.id`, `no`, kategori) | Inventarisasi bersama tim Egafood |
| P-14 | Kualitas data HP di master customer (persentase terisi) | Profiling, karena menentukan efektivitas auto-link (G-04) |
| P-15 | Daftar ID dan filter `transDate` di `sales-invoice/list.do` dan `sales-return/list.do`; respons `detail.do` untuk faktur/retur terhapus (ditambahkan 23 Nov 2026, dokumen 20 MP-8) | Call nyata dan uji di DB sandbox/trial |

### 4.13 Keterbatasan & Alternatif Teknis

| Keterbatasan | Alternatif realistis |
|---|---|
| Tidak ada status "Delivered" | Basis aktivasi Faktur (B) atau Lunas (C). Jika Egafood tetap butuh A: custom field Accurate (`charField`/`dateField`) diisi tim gudang, dan Membership membaca field itu. |
| List DO tanpa nilai | Wajib `detail.do` per DO (biaya call masih jauh dalam batas). |
| Deteksi hapus | Rekonsiliasi berkala (+ webhook bila terbukti). |
| Response schema tidak terdokumentasi | Raw payload disimpan; mapper field dibuat dari hasil POC dan diberi contract test terhadap sampel nyata. |
| Rate limit | Token bucket + semaphore per akun, sync bertahap. |
| Discovery hanya via OAuth | Fallback registrasi manual via API Token. |

---

## 5. PROPOSED ERD

### 5.1 Integrasi & Transaksi

```mermaid
erDiagram
    ACCURATE_ACCOUNTS ||--o{ ACCURATE_DATABASES : "owns sync of"
    ACCURATE_DATABASES ||--o{ SYNC_CURSORS : has
    ACCURATE_DATABASES ||--o{ SYNC_RUNS : has
    SYNC_RUNS ||--o{ SYNC_RECORD_ERRORS : has
    ACCURATE_DATABASES ||--o{ ACCURATE_RAW_DOCUMENTS : stores
    ACCURATE_DATABASES ||--o{ ACCURATE_CUSTOMERS : has
    ACCURATE_DATABASES ||--o{ ACCURATE_ITEMS : has
    ACCURATE_DATABASES ||--o{ DELIVERY_ORDERS : has
    ACCURATE_DATABASES ||--o{ SALES_INVOICES : has
    ACCURATE_DATABASES ||--o{ SALES_RETURNS : has
    ACCURATE_DATABASES ||--o{ EXCLUDED_CUSTOMERS : has
    DELIVERY_ORDERS ||--o{ DELIVERY_ORDER_REVISIONS : versions
    DELIVERY_ORDER_REVISIONS ||--o{ DELIVERY_ORDER_LINES : contains
    ACCURATE_CUSTOMERS ||--o{ DELIVERY_ORDERS : "is customer of"
    ACCURATE_ITEMS ||--o{ DELIVERY_ORDER_LINES : "item"
    SALES_INVOICES ||--o{ SALES_INVOICE_LINES : contains
    SALES_INVOICE_LINES }o--o| DELIVERY_ORDERS : "references DO"
    SALES_RETURNS ||--o{ SALES_RETURN_LINES : contains
    SALES_RETURNS }o--o| DELIVERY_ORDERS : "references"
    LOYALTY_PROGRAMS ||--o{ ELIGIBLE_PRODUCTS : defines
    ACCURATE_ITEMS ||--o{ ELIGIBLE_PRODUCTS : "is eligible"

    ACCURATE_DATABASES {
        bigint id PK
        bigint accurate_account_id FK
        bigint accurate_db_id UK "global unique"
        text alias
        text host_enc
        text session_enc
        text connection_status
        text integration_status
        text discovery_status
        timestamptz last_success_sync_at
        timestamptz last_failed_sync_at
    }
    DELIVERY_ORDERS {
        bigint id PK
        bigint accurate_database_id FK
        bigint accurate_do_id "UK with db"
        text do_number
        date trans_date
        bigint accurate_customer_id
        text status
        text approval_status
        int current_revision_no
        bool deleted_in_source
    }
```

### 5.2 Membership, Poin, Reward

```mermaid
erDiagram
    MEMBER_USERS ||--|| MEMBERSHIPS : has
    MEMBERSHIPS ||--o{ MEMBERSHIP_CUSTOMER_MAPPINGS : links
    ACCURATE_CUSTOMERS ||--o{ MEMBERSHIP_CUSTOMER_MAPPINGS : "mapped by"
    MEMBERSHIP_CUSTOMER_MAPPINGS ||--o{ MAPPING_HISTORY : logs
    MEMBERSHIPS ||--o{ DISTRIBUTOR_AGENT_RELATIONS : "distributor/agent"
    MEMBER_USERS ||--o{ MEMBER_DEVICES : uses
    MEMBER_USERS ||--o{ MEMBER_SESSIONS : has

    DELIVERY_ORDERS ||--o| POINT_ACCRUALS : "earns (per program)"
    MEMBERSHIPS ||--o{ POINT_ACCRUALS : "receives (nullable=unclaimed)"
    POINT_RULE_VERSIONS ||--o{ POINT_ACCRUALS : "snapshot"
    MEMBERSHIPS ||--|| POINT_BALANCES : has
    MEMBERSHIPS ||--o{ POINT_LEDGER : has
    POINT_ACCRUALS ||--o{ POINT_LEDGER : "posts"
    MEMBERSHIPS ||--o{ POINT_LOTS : has
    POINT_LEDGER ||--o| POINT_LOTS : "creates (earning/bonus)"
    POINT_LOTS ||--o{ POINT_LOT_CONSUMPTIONS : consumed
    POINT_LEDGER ||--o{ POINT_LOT_CONSUMPTIONS : "by (redeem/expire/reverse)"

    REWARD_CATEGORIES ||--o{ REWARDS : groups
    REWARDS ||--o{ REWARD_STOCK_MOVEMENTS : tracks
    MEMBERSHIPS ||--o{ REDEMPTIONS : requests
    REWARDS ||--o{ REDEMPTIONS : "redeemed as"
    REDEMPTIONS ||--o{ REDEMPTION_STATUS_HISTORY : logs
    REDEMPTIONS ||--o{ POINT_LEDGER : "debit/refund"
    CAMPAIGNS ||--o{ POINT_LEDGER : "bonus (Phase 2)"

    POINT_LEDGER {
        bigint id PK
        uuid ledger_uid UK
        bigint membership_id FK
        text entry_type "EARNING|REDEMPTION|BONUS|ADJUSTMENT|REVERSAL|EXPIRATION|REDEMPTION_REVERSAL|ACTIVATION"
        text bucket "PENDING|AVAILABLE"
        bigint points "signed"
        bigint bucket_balance_before
        bigint bucket_balance_after
        text source_type
        bigint source_id
        bigint accurate_database_id "nullable, wajib jika dari DO"
        bigint delivery_order_id "Related DO"
        text reason
        text idempotency_key UK
        text created_by_type
        bigint created_by_id
        timestamptz created_at
    }
```

### 5.3 Admin, RBAC, Audit

```mermaid
erDiagram
    ADMIN_USERS ||--o{ ADMIN_USER_ROLES : has
    ROLES ||--o{ ADMIN_USER_ROLES : assigned
    ROLES ||--o{ ROLE_PERMISSIONS : grants
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : in
    ADMIN_USERS ||--o{ ADMIN_DATA_SCOPES : "allowed DBs"
    ACCURATE_DATABASES ||--o{ ADMIN_DATA_SCOPES : scoped
    ADMIN_USERS ||--o{ AUDIT_LOGS : performs
    ADMIN_USERS ||--o{ APPROVAL_REQUESTS : "maker/checker"
```

---

## 6. DATABASE DESIGN RECOMMENDATION

### 6.1 Konvensi

| Item | Keputusan |
|---|---|
| PK | `BIGINT GENERATED ALWAYS AS IDENTITY` untuk internal. `UUID` (v7) sebagai `public_id` untuk ID yang terekspos ke API/mobile (tidak bisa ditebak) (TD-22). |
| Uang | `NUMERIC(18,2)`. **Tidak pernah** `float`. |
| Poin | `BIGINT` (poin integer). |
| Kuantitas | `NUMERIC(18,4)`. |
| Waktu | `TIMESTAMPTZ` (UTC). Tanggal dokumen Accurate (`transDate`) disimpan sebagai `DATE`, plus `*_raw` teks aslinya. |
| Status | `TEXT` + `CHECK` constraint (lebih mudah dimigrasi daripada `ENUM` Postgres). |
| Soft delete | `deleted_at` hanya untuk master (rewards, campaigns). **Tidak ada** soft/hard delete pada ledger, accrual, dan transaksi. |
| Identitas database sumber | Setiap tabel transaksi dari Accurate punya `accurate_database_id BIGINT NOT NULL REFERENCES accurate_databases(id)`. Ditambah `accurate_database_id` pada ledger yang berasal dari DO. |
| Migrasi | Versioned migrations (mis. `golang-migrate`/`goose`), tanpa perubahan skema manual. |

### 6.2 Tabel Inti & Constraint Penting

**Integrasi**

| Tabel | Kolom kunci | Constraint / Index |
|---|---|---|
| `accurate_accounts` | `auth_type (OAUTH/API_TOKEN)`, `accurate_user_id`, `accurate_user_email`, `access_token_enc`, `refresh_token_enc`, `token_expires_at`, `scopes`, `connection_status`, `last_connected_at` | `UNIQUE(auth_type, accurate_user_id)` |
| `accurate_databases` | lihat ERD; + `is_admin`, `data_access_type`, `is_sample`, `license_end`, `accessible_until`, `sync_schedule (cron/interval)`, `backfill_from_date` | `UNIQUE(accurate_db_id)`; index `(integration_status)` |
| `sync_cursors` | `database_id, entity, watermark_last_update, last_run_id` | `PK(database_id, entity)` |
| `sync_runs` | `database_id, entity, trigger (SCHEDULED/MANUAL/WEBHOOK/RECONCILE), triggered_by, started_at, finished_at, status, fetched, created, updated, unchanged, failed, error_summary` | index `(database_id, started_at DESC)` |
| `sync_record_errors` | `sync_run_id, database_id, entity, accurate_id, error_code, message, payload_ref, status (OPEN/RETRIED/IGNORED/RESOLVED)` | index `(status, database_id)` |
| `accurate_raw_documents` | `database_id, entity, accurate_id, payload JSONB, payload_hash, fetched_at` | `UNIQUE(database_id, entity, accurate_id, payload_hash)`. Partisi per bulan jika volume besar. |
| `accurate_customers` | `database_id, accurate_customer_id, customer_no, name, mobile_phone, mobile_phone_e164, whatsapp_no_e164, email, category_name, suspended, address, accurate_last_update, deleted_in_source, synced_at` | `UNIQUE(database_id, accurate_customer_id)`; index `(database_id, customer_no)`; index `(mobile_phone_e164)`, `(whatsapp_no_e164)` |
| `accurate_items` | `database_id, accurate_item_id, item_no, name, category_name, suspended` | `UNIQUE(database_id, accurate_item_id)` |
| `excluded_customers` | `database_id, accurate_customer_id, reason, created_by` | `UNIQUE(database_id, accurate_customer_id)` |

**Transaksi**

| Tabel | Kolom kunci | Constraint |
|---|---|---|
| `delivery_orders` | lihat ERD; + `customer_no`, `currency_code`, `inclusive_tax`, `taxable`, `header_cash_discount`, `accurate_last_update`, `total_gross`, `total_eligible_amount`, `processing_status (OK/NEEDS_REVIEW/IGNORED)` | **`UNIQUE(accurate_database_id, accurate_do_id)`**; index `(accurate_database_id, accurate_customer_id, trans_date)`; index `(do_number)` |
| `delivery_order_revisions` | `delivery_order_id, revision_no, raw_document_id, payload_hash, detected_at, change_type (CREATED/UPDATED/STATUS/DELETED)` | `UNIQUE(delivery_order_id, revision_no)`, `UNIQUE(delivery_order_id, payload_hash)` |
| `delivery_order_lines` | `revision_id, accurate_line_id, accurate_item_id, item_no, item_name, quantity, unit_name, unit_price, disc_percent, cash_discount, header_disc_alloc, net_amount, tax_amount, is_eligible, eligible_amount` | index `(revision_id)` |
| `sales_invoices` / `_lines` | `accurate_database_id, accurate_invoice_id, number, trans_date, status_name, total_amount, prime_owing, is_paid, last_payment_date`; baris: `delivery_order_number`, `delivery_order_id (resolved)` | `UNIQUE(accurate_database_id, accurate_invoice_id)` |
| `sales_returns` / `_lines` | `return_type, invoice_number, delivery_order_number, delivery_order_id (resolved), review_status` | `UNIQUE(accurate_database_id, accurate_return_id)` |

> PRD 15.7 `transactions` dan 15.8 `transaction_items` dipetakan ke `delivery_orders` dan `delivery_order_lines`. Nama spesifik dipakai karena sumbernya kini lebih dari satu jenis dokumen (DO, faktur, retur). Field PRD tetap ada semua: `do_number`, `customer_id` → `accurate_customer_id`, `total_amount` → `total_gross`, `eligible_amount` → `total_eligible_amount`, `transaction_status` → `status`, `sync_status` → `processing_status`, `source` → turunan dari `accurate_database_id`.

**Membership**

| Tabel | Kolom kunci | Constraint |
|---|---|---|
| `member_users` | `public_id, name, phone_e164, email, password_hash/pin_hash (nullable), account_status, consent_tnc_version, consent_privacy_version, consent_at, deactivated_at, anonymized_at` | `UNIQUE(phone_e164) WHERE anonymized_at IS NULL` |
| `memberships` | `user_id, membership_number, category (DISTRIBUTOR/AGENT/CUSTOMER), category_source, status, joined_at, verified_at, verified_by` + profil per kategori (`company_name`, `pic_name`, `address`, `distribution_area`, …) | `UNIQUE(membership_number)`, `UNIQUE(user_id)` |
| `membership_customer_mappings` | `membership_id, accurate_database_id, accurate_customer_id, customer_no_snapshot, status, match_method (AUTO_PHONE/MANUAL/ADMIN), verified_by, verified_at, rejected_reason, unlinked_at` | **`UNIQUE(accurate_database_id, accurate_customer_id) WHERE status IN ('PENDING_VERIFICATION','LINKED')`** (Rule: tidak boleh multi-akun aktif). Pengecualian hanya lewat approval admin, dicatat sebagai override. |
| `mapping_history` | append-only perubahan status mapping | — |
| `distributor_agent_relations` | `distributor_membership_id, agent_membership_id, effective_from, effective_to, created_by` | `UNIQUE(agent_membership_id) WHERE effective_to IS NULL` (satu distributor aktif per agen, [ASUMSI] OBD-07) |

**Poin**

| Tabel | Kolom kunci | Constraint |
|---|---|---|
| `loyalty_programs` | `code (mis. MAIZENAKU)`, `effective_from`, `effective_to`, `claim_window_days`, `activation_basis (INVOICE_ISSUED/INVOICE_PAID/MANUAL)`, `expiry_policy` | `UNIQUE(code)` |
| `eligible_products` | `program_id, accurate_database_id, accurate_item_id, effective_from, effective_to` | `UNIQUE(program_id, accurate_database_id, accurate_item_id, effective_from)` |
| `point_rule_versions` | `program_id, category (nullable=default), percentage NUMERIC(7,4), effective_from, effective_to, created_by, approved_by` | exclusion constraint: tidak boleh ada periode tumpang tindih untuk `(program, category)` |
| `point_accruals` | `delivery_order_id, program_id, membership_id (nullable), accurate_database_id, rule_version_id, eligible_amount, target_points, posted_pending, posted_available, state, claim_deadline, activated_at` | **`UNIQUE(delivery_order_id, program_id)`** |
| `point_ledger` | lihat ERD | `UNIQUE(idempotency_key)`; index `(membership_id, created_at DESC)`; **trigger yang menolak UPDATE/DELETE**; role DB aplikasi hanya diberi `INSERT, SELECT` |
| `point_balances` | `membership_id PK, pending, available, lifetime_earned, lifetime_redeemed, lifetime_expired, lifetime_reversed, point_debt, version` | `CHECK (available >= 0)` (menegakkan Rule 16), `CHECK (pending >= 0)` |
| `point_lots` | `membership_id, source_ledger_id, original_points, remaining_points, earned_at, expires_at (nullable)` | `CHECK (remaining_points >= 0)`; index `(membership_id, expires_at NULLS LAST, earned_at)` untuk FIFO |
| `point_lot_consumptions` | `lot_id, ledger_id, points` | — |

> `CHECK (available >= 0)` membuat setiap operasi yang akan membuat saldo negatif **gagal di level database**. Penanganan reversal yang melebihi saldo diatur lewat `point_debt` sesuai OBD-13.

**Reward & lainnya:** `reward_categories`, `rewards (required_points, stock, status, start_at, end_at, target_categories[], terms)`, `reward_stock_movements`, `redemptions (redemption_number UNIQUE, idempotency_key UNIQUE per membership, points_used, status, shipping_address_snapshot JSONB, tracking_number, courier)`, `redemption_status_history`, `campaigns`, `banners`, `notifications`, `member_devices (fcm_token)`, `outbox_events`, `otp_requests`, `member_sessions (refresh_token_hash, device_id, rotated_from, revoked_at)`, `admin_users`, `roles`, `permissions`, `role_permissions`, `admin_user_roles`, `admin_data_scopes`, `approval_requests`, `audit_logs (append-only: actor, action, entity_type, entity_id, before JSONB, after JSONB, ip, user_agent, correlation_id)`, `system_settings`.

### 6.3 Integritas Transaksi (aturan implementasi)

1. Setiap perubahan saldo = **satu transaksi DB** yang memuat: lock `point_balances` → insert ledger → update balance → (insert/consume lot) → insert outbox.
2. Urutan lock tetap (balance member, lalu stok reward) untuk mencegah deadlock.
3. Isolation `READ COMMITTED` + row lock eksplisit sudah cukup. `SERIALIZABLE` tidak diperlukan.
4. Job rekonsiliasi harian: `Σ ledger per bucket == point_balances` untuk setiap member. Selisih menjadi alert kritis.
5. Saldo tidak disimpan di tabel `memberships`. `point_balances` adalah proyeksi dari ledger yang diperbarui secara sinkron.

---

## 7. API SPECIFICATION OUTLINE

> Semua endpoint di bawah adalah **API internal Egafood Membership**, bukan endpoint Accurate. Endpoint PRD 16 dipertahankan. Tambahan ditandai **(+)**.

### 7.1 Konvensi

- Base `/api/v1`. Member: `/api/v1/...`. Admin: `/api/v1/admin/...`. Webhook: `/api/v1/webhooks/...`.
- Auth: `Authorization: Bearer <JWT>`. Audience `member` dan `admin` dipisah.
- Envelope respons: `{ "data": …, "meta": { "next_cursor": … } }`. Error: `{ "error": { "code": "POINTS_INSUFFICIENT", "message": "...", "details": {...} }, "request_id": "..." }`.
- Pagination berbasis cursor untuk riwayat (ledger, transaksi), offset untuk tabel admin.
- `Idempotency-Key` **wajib** untuk `POST /rewards/redeem`, adjustment, dan bonus.
- ID publik memakai UUID. Tidak ada ID internal berurutan yang terekspos ke mobile.
- Dokumentasi OpenAPI 3 di-generate dari kode, dengan contract test.

### 7.2 Member (Android)

| Method | Path | Keterangan |
|---|---|---|
| POST | `/auth/send-otp` | purpose: `REGISTER/LOGIN/RECOVERY`. Rate limited. |
| POST | `/auth/verify-otp` | Mengembalikan `otp_token` sekali pakai |
| POST | `/auth/register` | Butuh `otp_token`, kategori, profil, consent |
| POST | `/auth/login` | OTP (dan PIN bila OBD-21) |
| POST | `/auth/refresh` | Rotation |
| POST | `/auth/logout` | Revoke session device |
| POST | `/auth/recovery` **(+)** | Ganti nomor HP/device (dengan verifikasi) |
| GET/DELETE | `/auth/devices` **(+)** | Device Management (PRD 4.3) |
| POST | `/account/deactivate` **(+)** | Deaktivasi + anonimisasi (G-25) |
| GET | `/membership/profile` | + QR payload (Membership ID) |
| PATCH | `/membership/profile` **(+)** | Field non-identitas |
| GET | `/membership/points` | `{available, pending, expiring_soon[], lifetime_*}` |
| GET | `/membership/history` | **Point history (ledger)**, filter `entry_type`. *(Nama PRD ambigu; diusulkan alias `/membership/point-history`)* |
| POST | `/membership/link-customer` | `{customer_no, database_public_id?}` → hasil: `LINKED / PENDING / NEEDS_DATABASE_CHOICE / NOT_FOUND` |
| GET | `/membership/customer-mapping` | Daftar mapping + status |
| POST | `/membership/customer-mapping/manual-request` **(+)** | Ajukan verifikasi manual + lampiran bukti |
| GET | `/transactions` | Filter status: `ALL/PENDING/AVAILABLE/CANCELLED/REVERSED`, perusahaan, tanggal |
| GET | `/transactions/{id}` | Detail DO + baris eligible + timeline poin |
| GET | `/transactions/points` | Ringkasan poin per transaksi |
| GET | `/rewards` | Filter kategori, `affordable=true` |
| GET | `/rewards/{id}` | |
| GET | `/rewards/categories` **(+)** | |
| POST | `/rewards/redeem` | `Idempotency-Key`; `{reward_id, qty, shipping_address}` |
| GET | `/rewards/redemptions` | |
| GET | `/rewards/redemptions/{id}` | + status history |
| POST | `/rewards/redemptions/{id}/cancel` **(+)** | Sesuai OBD-19 |
| GET | `/notifications`, POST `/notifications/{id}/read`, POST `/notifications/read-all` **(+)** | |
| POST | `/devices/push-token` **(+)** | Token FCM |
| GET | `/promotions`, `/promotions/{id}`, `/banners` **(+)** | |
| GET | `/content/terms`, `/content/privacy`, `/content/faq` **(+)** | Help Center |

### 7.3 Admin (Web)

| Grup | Endpoint utama |
|---|---|
| Auth | `POST /admin/auth/login`, `/admin/auth/2fa/verify`, `/admin/auth/refresh`, `/admin/auth/logout` |
| Dashboard | `GET /admin/dashboard/overview?database_id=&from=&to=` (consolidated atau per-company) |
| Member | `GET/POST /admin/members`, `GET/PATCH /admin/members/{id}`, `POST …/{id}/verify`, `/reject`, `/suspend`, `/reactivate`, `/deactivate`, `/change-category`, `GET …/{id}/transactions`, `/points`, `/redemptions` |
| Mapping | `GET /admin/customer-mappings?status=`, `POST …/{id}/approve`, `/reject`, `/unlink` (maker-checker), `GET /admin/accurate-customers?database_id=&q=`, `GET …/mapping-duplicates`, `GET …/{id}/history` |
| Integrasi Accurate | **PRD 16.5 dipertahankan:** `POST /integrations/accurate/connect` *(mengembalikan `authorize_url`)*, `GET …/oauth/callback` **(+)**, `GET …/status`, `GET …/databases`, `POST …/databases/refresh`, `POST …/databases/{id}/activate`, `/deactivate`, `/sync` (`?entity=`), `POST …/sync-all`, `GET …/sync-logs`; **(+)** `POST …/databases/manual` (API Token), `GET …/databases/{id}`, `GET …/sync-errors`, `POST …/sync-errors/{id}/retry`, `POST …/disconnect` |
| Produk eligible | `GET/POST/DELETE /admin/programs/{id}/eligible-products`, `GET /admin/accurate-items?database_id=&q=` |
| Excluded customers | `GET/POST/DELETE /admin/excluded-customers` |
| Transaksi/DO | `GET /admin/delivery-orders?database_id=&customer=&status=&from=&to=`, `GET …/{id}` (+ revisi, raw, accrual), `POST …/{id}/reprocess`; `GET /admin/unclaimed` |
| Poin | `GET/POST /admin/point-rules` (versioned), `GET /admin/point-ledger`, `POST /admin/points/adjustments` (alasan wajib, `Idempotency-Key`, approval di atas ambang), `POST /admin/points/bonus`, `POST /admin/points/activate-batch` (jika aktivasi manual), `GET/PUT /admin/settings/point-expiry` |
| Rewards | CRUD `/admin/rewards`, `/admin/reward-categories`, `POST /admin/rewards/{id}/stock-adjustments`, `POST /admin/uploads` (presigned URL) |
| Redemption | `GET /admin/redemptions`, `POST …/{id}/approve`, `/reject`, `/process`, `/ship` (`tracking_number`), `/complete` |
| Campaign (Phase 2) | CRUD `/admin/campaigns`, `/admin/banners` |
| Reports | `GET /admin/reports/{type}?view=consolidated|per_company&...`, `POST /admin/reports/{type}/export?format=xlsx|pdf` (async job), `GET /admin/exports/{id}` |
| RBAC | CRUD `/admin/users`, `/admin/roles`, `GET /admin/permissions`, `PUT /admin/users/{id}/data-scope` |
| Audit | `GET /admin/audit-logs` |
| Approval | `GET /admin/approvals`, `POST …/{id}/approve`, `/reject` |
| System | `GET/PUT /admin/settings` |

### 7.4 Webhook (Phase 2)

`POST /api/v1/webhooks/accurate`. Webhook **hanya pemicu**: payload diverifikasi (mekanisme signature: PERLU VERIFIKASI P-08), dicatat, lalu meng-enqueue sync dokumen terkait. Data tetap diambil ulang lewat `detail.do` (webhook bukan source of truth).

---

## 8. ROLE & PERMISSION MATRIX

**Legenda:** V=View, C=Create, E=Edit, D=Delete, A=Approve, R=Reject, X=Export, S=Synchronize, F=Configure. "—" = tidak ada akses.
**Data scope:** setiap admin punya `ALL` atau daftar database perusahaan tertentu (G-28). Scope berlaku pada semua data transaksional.

| Modul | Super Admin | Membership Admin | Finance | Marketing | Reward Admin | Management/BOD |
|---|---|---|---|---|---|---|
| Overview Dashboard | V | V | V | V | V | V |
| Member Management | V C E D A R X | V C E A R X | V | — | V (nama/alamat untuk kirim) | V |
| Customer Verification & Mapping | V C E A R X | V C E A R X | V | — | — | V |
| Unmapping | A (checker) | C (maker) | — | — | — | — |
| Accurate Account Connection | V C E D F | — | V | — | — | — |
| Database Management | V E S F | V | V S | — | — | V |
| Sync Logs & Errors | V S X | V | V S X | — | — | — |
| DO / Transaction Monitoring | V X S | V X | V X S | V (agregat) | — | V X |
| Unclaimed Transactions | V A R X | V A R X | V X | — | — | V |
| Eligible Products | V C E D F | V | V C E A | — | — | V |
| Excluded Customers | V C E D | V | V C E D | — | — | V |
| Point Rules (persentase, expiry) | V C E F A | V | V C E (maker) | V | — | V |
| Point Ledger | V X | V X | V X | — | — | V X |
| Manual Adjustment / Reversal | V C A R | V C (maker) | V C A R | — | — | — |
| Bonus Points (manual) | V C A | V C (maker) | V A | V C (maker) | — | — |
| Invoice/Point Validation (aktivasi) | V A | — | V A R | — | — | V |
| Rewards Catalog (data) | V C E D | V | V | V E (konten) | V C E D | V |
| Stock Management | V E | — | V | — | V C E | V |
| Redemption Management | V A R E X | V A R E X | V X | — | V A R E X | V |
| Campaign & Banner (Phase 2) | V C E D A | V | V A (budget bonus) | V C E D | — | V |
| Reports | V X | V X (member) | V X (finansial) | V X (campaign) | V X (reward) | V X |
| Admin User & Role Management | V C E D F | — | — | — | — | — |
| System Configuration | V E F | — | — | — | — | — |
| Audit Logs | V X | V (modulnya) | V (modulnya) | — | — | V |

**Catatan:**
- Matriks ini adalah **template default**. PRD 13.7 mengharuskan role kustom, sehingga permission disimpan sebagai `module:action` (mis. `points.adjustment:approve`) dan role dibuat via UI.
- **Maker-checker** [REKOMENDASI]: maker ≠ checker untuk adjustment > ambang (OBD-23), unmapping, perubahan point rule, dan reverse massal pending.
- Super Admin tetap tercatat di audit log dan **tidak** bisa mengedit atau menghapus ledger maupun audit log (tidak ada endpoint-nya).
- Management/BOD: read-only by default (PRD 13.6).

---

## 9. UI/UX SITEMAP

> **Status benchmark:** screenshot Captain Barbershop **belum diterima**. Brand guideline atau color palette resmi Egafood **belum diterima**. Sitemap di bawah berbasis PRD 18. Analisis pola benchmark (layout kartu poin, katalog, redemption, navigasi) akan ditambahkan sebagai addendum setelah screenshot diterima, **tanpa** mengambil logo, warna, tipografi, ilustrasi, atau copy Captain Barbershop.

### 9.1 Mobile (Android, Flutter)

```
Egafood Membership (Android)
├── Splash
├── Onboarding (3 slide: Belanja Maizenaku → Poin otomatis dari transaksi → Tukar reward)
├── Auth
│   ├── Masuk (Nomor HP)
│   ├── Daftar (Nomor HP)
│   ├── Verifikasi OTP
│   ├── Pilih Kategori (Distributor / Agen / Customer)
│   ├── Lengkapi Profil (form dinamis per kategori, PRD 4.2)
│   ├── Persetujuan T&C + Privacy
│   └── Pemulihan Akun
├── [Tab 1] Home
│   ├── Kartu Member (nama, Membership ID, kategori, status verifikasi)
│   ├── Kartu Saldo Poin (Available besar; Pending, Expiring kecil) → Detail Saldo
│   ├── Banner (status verifikasi/mapping jika belum lengkap = prioritas tertinggi)
│   ├── Quick Actions: Transaksi · Riwayat Poin · Jelajahi Reward · Tukar · Profil · Promo
│   ├── Reward Progress ("butuh X poin lagi untuk <reward>")
│   ├── Featured Rewards (carousel)
│   ├── Promo Banner
│   ├── Transaksi Terbaru (3)
│   └── Notifikasi Terbaru
│   └── Detail Saldo Poin
│       ├── Penjelasan "Kenapa poin saya Pending?" (timeline: DO → Faktur/Lunas → Available)
│       └── Poin akan kedaluwarsa (per tanggal)
├── [Tab 2] Transaksi
│   ├── Daftar Transaksi (filter: Semua/Pending/Available/Dibatalkan/Direversal; filter perusahaan)
│   ├── Detail Transaksi (perusahaan, No DO, tanggal, produk eligible vs tidak, eligible amount, poin, timeline status)
│   └── Riwayat Poin (ledger: earned/redeemed/bonus/expired/reversed, masing-masing dengan referensi)
├── [Tab 3] Reward
│   ├── Katalog (kategori PRD 10.7, filter "bisa ditukar sekarang")
│   ├── Detail Reward
│   ├── Konfirmasi Penukaran (ringkasan poin sebelum/sesudah, alamat kirim)
│   ├── Sukses Penukaran (Redemption ID)
│   └── Riwayat Penukaran → Detail (status tracker + resi)
├── [Tab 4] Notifikasi
│   └── Notification Center → deep link ke objek terkait
└── [Tab 5] Profil
    ├── Profil Member + QR Membership
    ├── Customer ID Mapping
    │   ├── Daftar mapping (per perusahaan + status)
    │   ├── Hubungkan Customer ID (input → pilih perusahaan jika perlu → hasil)
    │   └── Ajukan Verifikasi Manual (upload bukti)
    ├── Jaringan (Distributor: daftar agen; Agen: distributor terkait), read-only
    ├── Pengaturan (notifikasi, PIN/biometrik, perangkat)
    ├── Bantuan (FAQ, cara kerja poin, kontak)
    ├── Syarat & Ketentuan, Kebijakan Privasi
    ├── Nonaktifkan Akun
    └── Keluar
```

**Prinsip UX khusus domain (bukan dari benchmark):**
- **Transparansi poin Pending** adalah sumber pertanyaan support terbesar. Setiap transaksi menampilkan timeline status beserta alasan.
- **Status onboarding yang belum selesai** (akun belum diverifikasi, mapping belum ada) ditampilkan sebagai kartu aksi persisten di Home, bukan tersembunyi di Profil.
- Angka poin besar (jutaan): format `1.000.000` dengan pemisah ribuan Indonesia, tanpa singkatan "1jt" di saldo utama.
- Distributor dan Agen adalah pengguna B2B (pemilik toko). Prioritaskan keterbacaan (ukuran teks, kontras), kinerja di Android kelas menengah ke bawah, dan koneksi lambat (skeleton, cache).

### 9.2 Web Admin (Next.js)

```
Egafood Membership Admin
├── Login → 2FA
├── Overview Dashboard (toggle Consolidated / Per-Company)
├── Members
│   ├── Daftar Member (filter kategori/status/perusahaan)
│   ├── Detail Member (profil · mapping · transaksi · ledger · redemption · audit)
│   └── Antrean Verifikasi Member
├── Customer Mapping
│   ├── Antrean Verifikasi Mapping (dengan side-by-side data registrasi vs Accurate)
│   ├── Konflik/Duplikat
│   ├── Accurate Customers (browser per database)
│   └── Riwayat Mapping
├── Transactions
│   ├── DO Monitoring (per DB, status pemrosesan)
│   ├── Detail DO (baris, revisi, raw payload, accrual, ledger)
│   ├── Unclaimed Transactions
│   └── Needs Review (retur tanpa referensi, non-IDR, data error)
├── Points
│   ├── Point Rules (versi, periode, kategori)
│   ├── Program & Eligible Products (per database)
│   ├── Excluded Customers
│   ├── Point Ledger
│   ├── Adjustments & Bonus (form + approval)
│   ├── Activation/Validation (jika manual)
│   └── Expiry Settings
├── Rewards
│   ├── Katalog Reward · Kategori · Stok
│   └── Redemptions (kanban/tabel per status, detail + resi)
├── Campaigns (Phase 2) · Banners
├── Reports (registrasi, growth, aktivitas, transaksi, DO, sales, produk, poin, redemption, reward, campaign) → Export Excel/PDF
├── Integration Management
│   └── Accurate Online
│       ├── Account Connection (status token, scope, expiry, reconnect, disconnect)
│       ├── Database Management (tabel PRD 12.2 + aksi PRD 12.3)
│       ├── Database Detail (jadwal sync, cursor, statistik, customer, DO)
│       ├── Sync Logs
│       └── Sync Errors (retry/ignore)
├── Approvals (maker-checker inbox)
├── Users & Roles (user, role, permission, data scope)
├── Audit Logs
└── System Configuration
```

### 9.3 Yang dibutuhkan sebelum fase desain visual

1. Screenshot benchmark Captain Barbershop.
2. Brand guideline resmi Egafood: logo, palet warna (HEX), tipografi, serta aset Maizenaku dan aturan co-branding.
3. Konfirmasi bahasa aplikasi (Bahasa Indonesia saja, atau ID + EN).
4. Foto reward awal untuk katalog.

---

## 10. MVP DEVELOPMENT ROADMAP

### 10.1 Fase

| Fase | Fokus | Isi |
|---|---|---|
| **Fase 0 — Discovery & POC** (±2 minggu) **(+)** | Menghilangkan ketidakpastian integrasi | Registrasi aplikasi di Accurate Developer, OAuth ke akun layanan, `db-list` ke 5 DB, checklist P-01…P-14, inventaris item Maizenaku per DB, profiling data HP customer, **workshop keputusan OBD prioritas tinggi**, brand guideline dan benchmark diterima. |
| **Phase 1 — MVP** | Loyalty berjalan end-to-end | Sesuai PRD 20 Phase 1, **ditambah**: sync Faktur (read-only) sebagai basis aktivasi (G-03), rekonsiliasi DO terhapus, excluded customers, program effective date, data scope admin, QR statis, dan banner statis. |
| **Phase 2 — Enhancement** | Sesuai PRD 20 | Campaign & Bonus Engine, Advanced Analytics, Advanced Expiration (reminder, multi-kebijakan), Advanced Redemption (multi-qty, e-voucher), webhook Accurate, Improved Integration Monitoring, QR scan oleh admin/sales. |
| **Phase 3 — Loyalty Ecosystem** | Sesuai PRD 20 | QR kemasan, Scan-to-Earn, Referral, Gamification, Tier Membership, Personalized Promotions, produk Egafood lain, POS dan Marketplace integration, Advanced Customer Analytics, iOS. |

### 10.2 Dependency Antarfitur (MVP)

```mermaid
flowchart LR
    F0[Fase 0 POC + OBD kritis] --> A1[Fondasi: repo, CI/CD, infra, DB migration, audit, RBAC]
    A1 --> A2[Accurate Connection + Discovery + Session]
    A2 --> A3[Sync Customers + Items]
    A3 --> A4[Eligible Products + Excluded Customers + Program]
    A2 --> A5[Sync DO + revisions + reconcile]
    A4 --> A6[Point Engine: accrual target-state + ledger + balances + lots]
    A5 --> A6
    A1 --> B1[Member Auth OTP + Registration]
    B1 --> B2[Customer ID Mapping + Verification Admin]
    A3 --> B2
    B2 --> A7[Unclaimed claim]
    A6 --> A7
    A5 --> A8[Sync Invoices/Returns → Activation & Correction]
    A6 --> A8
    A6 --> C1[Rewards Catalog + Redemption + Redemption Admin]
    A6 --> D1[Mobile: Home, Points, Transactions, History]
    C1 --> D2[Mobile: Rewards & Redemption]
    A6 --> E1[Notifications outbox + FCM]
    A6 --> R1[Basic Reports + Overview Dashboard]
    D1 --> UAT[UAT + Parallel Run]
    D2 --> UAT
    A8 --> UAT
    R1 --> UAT
    UAT --> GO[Go-Live bertahap]
```

### 10.3 Urutan Pengerjaan (sprint 2 minggu, estimasi indikatif)

> Estimasi mengasumsikan tim sekitar 1 backend senior + 1 backend, 1 Flutter, 1 web, 1 QA, 1 UI/UX paruh waktu. Durasi final ditentukan setelah Fase 0.

| Sprint | Backend / Integrasi | Web Admin | Mobile | Desain |
|---|---|---|---|---|
| S0 (Fase 0) | POC Accurate, keputusan TD | — | — | Benchmark analysis, design direction |
| S1 | Fondasi, skema inti, RBAC, audit, auth admin | Shell admin, login, users/roles | Setup project, design system tokens | Design system + wireframe utama |
| S2 | OAuth Accurate, discovery, session, rate limiter, sync customer/item | Accurate Connection, Database Management | Auth (OTP, register, kategori) | UI Home, Points, Mapping |
| S3 | Sync DO + revisi + rekonsiliasi, eligibility, excluded | DO Monitoring, Eligible Products, Sync Logs/Errors | Profil, Customer ID Mapping | UI Transaksi, Reward |
| S4 | Point engine (accrual, ledger, balance, lot), unclaimed | Mapping verification queue, Member mgmt, Point rules | Home, Saldo, Transaksi, Riwayat Poin | UI Admin detail |
| S5 | Sync faktur/retur, aktivasi, koreksi, adjustment + approval | Ledger, Adjustment, Unclaimed, Activation | Reward catalog, Redemption | — |
| S6 | Redemption, stok, notifikasi (outbox+FCM), laporan dasar | Rewards, Redemption mgmt, Overview, Reports | Notifikasi, polishing, empty/error states | Review UI |
| S7 | Hardening: load test, security review, backup/restore drill | — | Beta tertutup (internal) | — |
| S8 | **Parallel run**: bandingkan perhitungan poin sistem vs hitung manual Finance untuk 1 bulan data nyata | UAT | UAT | — |
| Go-live | Bertahap: 1 database dulu, lalu semua | | Play Store (closed → open testing → production) | |

**Kriteria Go-Live (usulan):** selisih parallel run = 0 untuk sampel yang disepakati, rekonsiliasi ledger = 0, tidak ada double points pada uji sync ulang ×3, dan semua acceptance criteria PRD 22 lulus.

---

## 11. OPEN BUSINESS DECISIONS

Prioritas: **P1** = memblokir desain database/engine, harus diputuskan di Fase 0. **P2** = memblokir fitur tertentu di MVP. **P3** = bisa menunggu Phase 2.

| ID | Pertanyaan | Opsi | Rekomendasi analis | Prio | Pemilik |
|---|---|---|---|---|---|
| OBD-01 (PRD 24.1) | Persentase per kategori? | Sama 10% / berbeda | 10% semua, dapat dikonfigurasi (sistem tetap mendukung per kategori) | P2 | Manajemen |
| OBD-02 (24.2) | Rp1 = 1 poin? **Dan berapa nilai rupiah 1 poin saat ditukar?** | — | Pisahkan "rasio earning" dan "nilai redemption". Tentukan nilai poin untuk perhitungan liabilitas | P1 | Manajemen + Finance |
| OBD-03 (24.3) | Hanya produk Maizenaku? | — | Ya, per `(database, item_id)` | P1 | Manajemen |
| OBD-04 (24.4) | Kapan Available? | B Faktur terbit / C Faktur lunas / A dengan custom field / manual Finance | **C (lunas)** untuk distributor/agen dengan termin kredit (risiko piutang tak tertagih paling rendah). Minimal **B**. A hanya jika custom field disiplin diisi. Juga: DO `DRAFT/UNAPPROVED/REJECTED` tidak menghasilkan Pending | **P1** | Manajemen + Finance |
| OBD-05 (24.5) | Basis nominal | sebelum/sesudah diskon, dengan/tanpa PPN | Setelah diskon baris + alokasi diskon header, **tanpa PPN**, tanpa ongkir | P1 | Finance |
| OBD-05b | Sumber nilai: DO atau Faktur? | DO line / Invoice line | Tergantung P-02. Jika harga DO tidak andal, pakai faktur | P1 | Finance + Tim Teknis |
| OBD-06 (24.6) | Klaim transaksi sebelum registrasi? Berapa lama? | — | Ya. Window 90 hari dari `transDate` (contoh), dapat dikonfigurasi | P2 | Manajemen |
| OBD-07 (24.7) | Hierarki distributor–agen? Agen boleh punya >1 distributor? | — | Relasi untuk reporting saja, 1 distributor aktif per agen | P3 | Sales |
| OBD-08 (24.8) | Reward sama untuk semua kategori? | — | Kombinasi umum + eksklusif (field `target_categories`) | P2 | Marketing |
| OBD-09 (24.9) | Masa berlaku poin? | Tidak / 12 / 24 / custom | Tentukan sebelum go-live karena memengaruhi T&C. Sistem mendukung semua opsi | P2 | Manajemen |
| OBD-10 (24.10) | Customer di beberapa DB | — | Multi-mapping, tiap mapping diverifikasi sendiri | P2 | Membership Admin |
| OBD-11 (24.11) | Discovery database | — | **Terjawab:** OAuth `db-list.do` [VERIFIED]. Fallback API Token per DB | — | — |
| OBD-12 (24.12) | Retur/pembatalan | — | Reversal sebesar nilai eligible yang dikoreksi. Retur tanpa referensi direview Finance | P2 | Finance |
| **OBD-13** (baru) | Reversal saat poin sudah ditukar (konflik Rule 16) | (a) **Point debt**: saldo Available tetap ≥0, kekurangan dicatat sebagai `point_debt` yang dipotong otomatis dari perolehan berikutnya. (b) Write-off oleh Finance. (c) Blokir redemption sampai poin Available ≥ X hari | **(a) + (c)**: debt otomatis + masa tunggu sejak Available | **P1** | Finance + Manajemen |
| **OBD-14** (baru) | Anggaran/plafon liabilitas reward | — | Laporan "Outstanding Points × nilai poin" di dashboard Finance | P2 | Finance |
| **OBD-15** (baru) | Tanggal mulai program & backfill | — | Tanggal resmi peluncuran. Tanpa poin retroaktif sebelum itu | P1 | Manajemen |
| **OBD-16** (baru) | Pembulatan | floor / round | Floor per DO | P2 | Finance |
| **OBD-17** (baru) | Pembeli dari distributor (tidak ada DO Egafood) | Tidak dapat poin / Phase 3 | Dikomunikasikan di T&C MVP | P2 | Manajemen |
| **OBD-18** (baru) | Nasib Pending dari DB yang dinonaktifkan | Bekukan / reverse | Bekukan (ON_HOLD) | P3 | Manajemen |
| **OBD-19** (baru) | Redemption: siapa boleh cancel, ongkir, pickup vs kirim, alamat | — | Member boleh cancel saat `REQUESTED`. Ongkir ditanggung Egafood. Alamat per redemption | P2 | Reward Admin |
| **OBD-20** (baru) | OTP: SMS atau WhatsApp, provider | — | WhatsApp utama + SMS fallback | P1 | IT + Finance |
| **OBD-21** (baru) | Login: OTP saja atau OTP + PIN/password | — | OTP untuk registrasi/perangkat baru, PIN 6 digit untuk login harian (hemat biaya OTP) | P2 | Product Owner |
| **OBD-22** (baru) | Customer `suspended` di Accurate → mapping? | Otomatis suspend / hanya alert | Alert + review admin | P3 | Membership Admin |
| **OBD-23** (baru) | Ambang maker-checker untuk adjustment | — | Mis. > 100.000 poin atau setiap reversal manual | P2 | Finance |
| **OBD-24** (baru) | Daftar customer intercompany yang dikecualikan | — | Disiapkan Finance per database | P1 | Finance |
| **OBD-25** (baru) | Aturan auto-link mapping (HP harus cocok)? | Auto bila HP cocok / selalu manual | Auto bila HP cocok, selain itu manual | P1 | Manajemen + Membership Admin |
| **OBD-26** (baru) | Campaign bonus: stacking dengan persentase kategori? acuan tanggal? | — | Additive, acuan `transDate` (Phase 2) | P3 | Marketing |

---

## 12. TECHNICAL RISKS & MITIGATION

| ID | Risiko | Kemungkinan | Dampak | Mitigasi |
|---|---|---|---|---|
| R-01 | Harga di DO kosong atau tidak sama dengan faktur | Sedang | Tinggi | POC P-02. Desain engine mendukung basis DO **atau** faktur (strategy per program). |
| R-02 | Response schema `detail.do` berubah (skema tidak dipublikasi) | Sedang | Tinggi | Raw payload disimpan, mapper terisolasi, contract test dengan sampel nyata, alert jika field wajib hilang (record menjadi NEEDS_REVIEW, bukan poin salah). |
| R-03 | Double points akibat sync ulang, race, atau DB terhubung dua kali | Rendah (dengan desain) | Sangat tinggi | 7 lapis di Bagian 4.9, uji sync ulang dan uji konkurensi sebagai kriteria go-live. |
| R-04 | Poin dari DO yang dihapus tidak ter-reverse | Sedang | Tinggi | Rekonsiliasi harian, dan aktivasi berbasis faktur/lunas memperkecil jendela risiko. |
| R-05 | Token OAuth gagal refresh, sync berhenti diam-diam | Sedang | Tinggi | Refresh H-1, alert multi-kanal, dashboard status token, akun layanan khusus (TD-04). |
| R-06 | Rate limit terlampaui (cakupan tidak diketahui), mengganggu operasional Accurate Egafood lain | Sedang | Sedang | Limiter konservatif 5 rps/5 paralel per akun, backfill di malam hari, tanya Accurate (P-06). |
| R-07 | Perpindahan host (308) memutus integrasi karena header Authorization hilang | Sedang | Tinggi | `CheckRedirect` kustom (TD-20) dan uji otomatis. |
| R-08 | Fraud klaim Customer ID milik orang lain | Tinggi tanpa kontrol | Tinggi | Auto-link hanya bila HP cocok, masking data, rate limit, verifikasi manual, audit (G-04). |
| R-09 | Kolusi internal (DO fiktif lalu dihapus setelah poin ditukar) | Rendah–Sedang | Tinggi | Aktivasi berbasis lunas, masa tunggu redemption, point debt, laporan anomali (lonjakan poin per customer). |
| R-10 | Kualitas data HP di Accurate rendah, sehingga hampir semua mapping manual | Tinggi | Sedang | Profiling P-14, kapasitas tim verifikasi, program pembersihan data customer di Accurate. |
| R-11 | Liabilitas poin 10% membebani keuangan | Sedang | Tinggi | OBD-02/14, laporan liabilitas real-time, konfigurasi persentase dan expiry. |
| R-12 | Saldo tidak konsisten dengan ledger (bug) | Rendah | Tinggi | Satu jalur posting (service tunggal), constraint DB, rekonsiliasi harian, ledger immutable via trigger dan permission. |
| R-13 | Kebocoran token Accurate memberi akses ke seluruh data keuangan grup | Rendah | Sangat tinggi | Scope read-only, envelope encryption, secret manager, akses server terbatas, rotasi/disconnect cepat, audit. |
| R-14 | Biaya dan deliverability OTP | Sedang | Sedang | WhatsApp + SMS fallback, rate limit, PIN untuk login harian (OBD-21). |
| R-15 | Ketidakpatuhan UU PDP | Sedang | Tinggi | Consent versioning, anonimisasi, retensi terdokumentasi, minimisasi data (field sensitif seperti NPWP/KTP tidak disinkronkan). |
| R-16 | Zona waktu `lastUpdate` salah sehingga record terlewat | Sedang | Sedang | Overlap watermark, rekonsiliasi, POC P-05. |
| R-17 | Scope creep Phase 2/3 ke MVP | Tinggi | Sedang | Scope MVP dibekukan setelah Fase 0, dengan change request formal. |
| R-18 | Ketergantungan pada perubahan kebijakan atau harga API Accurate | Rendah | Tinggi | Abstraksi modul integrasi, monitoring pengumuman Accurate, kontak resmi support API Accurate. |

---

## LAMPIRAN A — Decision Log (Technical Decisions)

| ID | Keputusan | Status |
|---|---|---|
| TD-01 | Modular monolith Go | Usulan |
| TD-02 | Satu binary, mode `api`/`worker`/`scheduler` | Usulan |
| TD-03 | Job queue berbasis PostgreSQL | Usulan |
| TD-04 | Akun layanan Accurate khusus | Usulan (butuh persetujuan IT Egafood) |
| TD-05 | Mobile tidak pernah mengakses Accurate | Usulan |
| TD-06 | Raw payload staging (JSONB + hash) | Usulan |
| TD-07 | Target-state accrual + delta posting | Usulan |
| TD-08 | Ledger per bucket + idempotency key unik + immutable | Usulan |
| TD-09 | Point lots untuk expiry FIFO sejak MVP | Usulan |
| TD-10 | Snapshot versi aturan poin per accrual, acuan `transDate` | Usulan |
| TD-11 | Auto-link mapping hanya jika HP terverifikasi cocok, tidak pernah berdasarkan nama | Usulan (menunggu OBD-25) |
| TD-12 | Eligibility per `(database_id, item_id)` | Usulan |
| TD-13 | Redemption = deduct saat request, refund via ledger | Usulan |
| TD-14 | Transactional outbox untuk notifikasi | Usulan |
| TD-15 | Deaktivasi = anonimisasi PII, ledger dipertahankan | Usulan (perlu review legal) |
| TD-16 | Tabel dan audience JWT terpisah untuk member vs admin | Usulan |
| TD-17 | OAuth Authorization Code utama, API Token fallback | Usulan |
| TD-18 | Scope Accurate read-only saja | Usulan |
| TD-19 | `accurate_db_id` unik global | Usulan |
| TD-20 | `CheckRedirect` kustom untuk 308 di `*.accurate.id` | Usulan |
| TD-21 | Rate limiter per akun Accurate: 5 rps, 5 paralel (batas resmi 8/8) | Usulan |
| TD-22 | BIGINT internal + UUIDv7 publik | Usulan |

## LAMPIRAN B — Sumber Verifikasi Accurate Online

Semua diakses pada 23 November 2026:

- [Integrasi API Accurate Online (indeks)](https://accurate.id/api-integration/)
- [OAuth — Otentikasi dan Otorisasi](https://accurate.id/api-integration/oauth/): authorize/token URL, grant types, expiry 15 hari, refresh token, serta keberadaan API Token sebagai alternatif.
- [Contoh Penggunaan API](https://accurate.id/api-integration/api-example/): `db-list.do`, `open-db.do`, `X-Session-ID`, format respons list (`sp.page`, `pageSize`, `rowCount`), serta tautan OpenAPI dan SwaggerHub.
- [Pendaftaran Aplikasi](https://accurate.id/api-integration/app-register/): platform Website/Android/iOS dan grant type yang didukung.
- [Batasan Pemanggilan API](https://accurate.id/api-integration/batasan-pemanggilan-api/): 8 call/detik, 8 paralel.
- [Response Code 308](https://accurate.id/api-integration/informasi-terkait-response-code-308/): perpindahan host, follow redirect, meneruskan Authorization.
- [Informasi Kesalahan API](https://accurate.id/api-integration/error-info/)
- [Scope OAuth](https://accurate.id/api-integration/scope/)
- [OpenAPI resmi Accurate Online Public API](https://account.accurate.id/open-api/json.do), versi 1.6100.5146: endpoint `delivery-order`, `customer`, `sales-invoice`, `sales-return`, `item`, `db-*`, `webhook-*`, enum status DO, filter `lastUpdate`, daftar scope, dan field `save.do`.
- [SwaggerHub Accurate Online Public API](https://app.swaggerhub.com/apis/cpssoft/accurate-online_public_api/)
- [Repo contoh resmi `aol-integration/accurate-schema-mcp`](https://github.com/aol-integration/accurate-schema-mcp): skema auth API Token (`X-Api-Timestamp`, `X-Api-Signature` HMAC-SHA256, `api-token.do`, `d.database.host`) dan daftar field respons `list.do` yang terverifikasi.

**Yang tidak bisa diakses publik dan wajib dicek di Area Developer (login):** dokumentasi lengkap API Token, konfigurasi webhook (registrasi URL, payload, signature, masa aktif), dan contoh response `detail.do`.
