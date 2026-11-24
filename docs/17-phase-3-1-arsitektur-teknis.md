# EGAFOOD MEMBERSHIP & REWARDS — PHASE 3 (Bagian 3.1)
## Desain Teknis: Arsitektur, Struktur Kode, dan Rencana Implementasi

**Tanggal:** 23 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 23 November 2026, termasuk TA-1–TA-7
**Dasar:**
- Phase 1 yang sudah disetujui: arsitektur (A §3), integrasi Accurate (A §4), ERD dan desain database (A §5–6), outline API (A §7), matriks akses (A §8), roadmap (A §10), risiko (A §12), keputusan teknis TD-01–TD-32 (A Lampiran A, B §B12.2), evaluasi stack (B §B10).
- Phase 2 yang sudah disetujui: hi-fi mobile ([05](05-phase-2-2-hifi-cokelat-kemasan.md)–[10](10-phase-2-2-hifi-notifikasi-profil.md)), fondasi dan hi-fi admin ([11](11-phase-2-2-admin-design-system.md)–[16](16-phase-2-2-hifi-admin-overview.md)), serta log perubahan aturan ([03 §12](03-phase-2-1-ux-foundation.md)).
- Permintaan Product Owner 23 Nov 2026: implementasi aplikasi member (Flutter), web admin (Next.js), dan backend (Go), bertahap dengan persetujuan; integrasi Accurate di balik adapter dengan data contoh sampai POC Fase 0.

Dokumen ini tidak mengulang isi Phase 1. Isinya keputusan yang dibutuhkan untuk mulai menulis kode, dan cara menangani hal yang belum diputuskan.

---

## 0. Pembagian Phase 3

Phase 3 dibagi empat bagian. Masing-masing diajukan dan disetujui sendiri.

| Bagian | Isi | Status |
|---|---|---|
| **3.1** | Arsitektur, struktur repositori, adapter Accurate, keamanan, pengujian, rencana implementasi (dokumen ini) | **Disetujui 23 Nov 2026** |
| 3.2 | Skema database: DDL per tabel, constraint, indeks, urutan migrasi, termasuk perubahan dari Phase 2 | Belum |
| 3.3 | Kontrak API member dan admin (OpenAPI), kode error, izin per endpoint | Belum |
| 3.4 | Spesifikasi mesin poin, sinkron, job, state machine, dan kasus uji (Contoh 1–5 sebagai uji otomatis) | Belum |

---

## 1. Status input: apa yang sudah dan belum diputuskan

### 1.1 Gerbang Phase 1 yang belum terpenuhi

Phase 1 B §B13.2 (disetujui) menyatakan finalisasi skema dan arsitektur menunggu **hasil POC Accurate** (P-01, P-02, P-11, P-12) dan **keputusan OBD P1**. Keduanya belum ada. Rencana yang disetujui 23 Nov 2026 tetap melanjutkan desain teknis dan coding dengan adapter dan data contoh. Agar tidak ada asumsi yang diperlakukan sebagai keputusan, dokumen ini memakai tiga aturan:

1. Hal yang belum diputuskan dibuat **dapat dikonfigurasi** atau dipilih lewat **strategi** (satu antarmuka, beberapa implementasi). Kode tidak memilih jawaban bisnis.
2. Bagian yang bergantung pada POC tidak dibangun di atas nama field Accurate. Adapter mengembalikan struktur internal; pemetaan dari respons Accurate ditulis setelah POC (§5).
3. Fitur yang tidak bisa dibuat tanpa keputusan ditandai **terblokir** di rencana implementasi (§12), bukan ditebak.

### 1.2 Keputusan bisnis P1 yang masih terbuka

| OBD | Pertanyaan | Penanganan sebelum diputuskan | Yang terblokir |
|---|---|---|---|
| OBD-02 | Nilai Rupiah per poin | Tidak dipakai di perhitungan; liabilitas ditampilkan dalam poin (keputusan 23 Nov) | Laporan liabilitas Rupiah |
| OBD-03 | Hanya produk Maizenaku? | Produk program dipilih per `(database, item)` di admin; tidak ada daftar produk di kode | — |
| OBD-04 | Kapan poin siap ditukar | `activation_basis` per program: `INVOICE_ISSUED` / `INVOICE_PAID` / `MANUAL` (sudah di Phase 1) | Go-live; teks timeline final |
| OBD-05 / 05b | Basis nilai dan sumber nilai (DO atau faktur) | Strategi `ValueSource` dengan dua implementasi (DO, faktur); dipilih per program. Rumus setelah diskon tanpa pajak mengikuti usulan Phase 1 dan Contoh 1–3 | Go-live; mapper P-01/P-02 |
| OBD-13 | Reversal setelah poin dipakai | `point_debt` disiapkan di skema (Phase 1, sudah tampil di hi-fi sebagai "Koreksi tertunda"); masa tunggu redemption sebagai konfigurasi bernilai 0 | Kebijakan final |
| OBD-15 | Tanggal mulai program | `effective_from` program dan `backfill_from_date` per database adalah input admin | Backfill produksi |
| OBD-20 | Provider OTP | Antarmuka `OtpSender`; implementasi log-saja untuk dev/staging | Registrasi produksi |
| OBD-24 | Customer intercompany | Tabel `excluded_customers` dikelola admin | Poin produksi |
| OBD-25 | Auto-link bila HP cocok | Saklar konfigurasi; bawaan mengikuti rekomendasi Phase 1 dan hi-fi yang disetujui (auto bila HP cocok dan tidak dipakai banyak customer) | Kebijakan final |
| OBD-30 | Penjualan tanpa DO | Tidak ada penanganan; hanya DO yang diproses | Ruang lingkup |

**OBD-39 (bahasa backend):** dijawab oleh permintaan Product Owner 23 Nov 2026 (backend Go).
**OBD-40 (hosting dan lokasi data):** masih terbuka; arsitektur di bawah tidak bergantung pada penyedia tertentu.

### 1.3 Perubahan dari Phase 2 yang memengaruhi desain teknis

Semua tercatat di [03 §12](03-phase-2-1-ux-foundation.md). Detailnya masuk ke Bagian 3.2–3.4.

| Perubahan | Dampak teknis |
|---|---|
| QR Member dihapus | Tidak ada field QR di `GET /membership/profile`; tidak ada generator QR |
| Tolak redemption boleh tanpa kembalikan stok (RX-4) | Parameter `restock` di aksi tolak; tercatat di `reward_stock_movements` dan audit |
| Status mapping "Menunggu dokumen member" (RM-3/4) | Status baru, batas waktu dari konfigurasi, job pengembali ke antrean, endpoint unggah dokumen member (M-09b) |
| Maker-checker baru: klaim mapping di atas ambang (RM-2), adjustment atas DO (RD-2), aktivasi/nonaktif database dan sinkron ulang rentang (RDB-2) | Satu mesin approval umum untuk semua aksi (§8.3) |
| `posted` hanya dari entri mesin poin (RD-3) | Kolom sumber entri di ledger; rumus delta di 3.4 |
| Poin "Ditahan sementara" di aplikasi member (RDB-5) | Status ON_HOLD terlihat di API transaksi member |
| Definisi angka Overview (dokumen 16 §3.2) | Query dashboard; bisa dihitung dari tabel transaksi tanpa tabel ringkasan di MVP |

---

## 2. Arsitektur sistem

Arsitektur Phase 1 (A §3.1, TD-01–TD-03) tetap. Perubahan: QR dihapus, adapter Accurate punya mode data contoh, dan web admin memakai lapisan BFF.

```mermaid
flowchart TB
    subgraph Klien
        AND[Aplikasi member<br/>Flutter, Android]
        ADM[Web admin<br/>Next.js]
    end
    subgraph Admin_BFF["Next.js server (BFF)"]
        BFF[Route handler<br/>cookie HttpOnly, CSRF]
    end
    subgraph Backend["Backend Go: satu binary, tiga mode"]
        API[api<br/>REST /api/v1]
        WRK[worker<br/>sync, poin, notifikasi]
        SCH[scheduler<br/>job terjadwal]
        subgraph Modul
            direction LR
            M1[auth] --- M2[membership] --- M3[mapping] --- M4[integration/accurate]
            M5[transactions] --- M6[points] --- M7[rewards] --- M8[notification]
            M9[reporting] --- M10[admin/rbac/approval/audit] --- M11[settings]
        end
        ADP{{Adapter Accurate<br/>HTTP atau data contoh}}
    end
    PG[(PostgreSQL<br/>data + antrean job)]
    OBJ[(Object storage<br/>gambar, bukti, ekspor)]
    FCM[Firebase Cloud Messaging]
    OTP[Penyedia OTP<br/>OBD-20]
    SEC[Secret manager / KMS]
    AOL[Accurate Online]

    AND -->|HTTPS, JWT member| API
    ADM --> BFF -->|HTTPS, JWT admin| API
    API --> PG
    WRK --> PG
    SCH --> PG
    WRK --> ADP --> AOL
    API --> OBJ
    WRK --> FCM
    API --> OTP
    API --> SEC
    WRK --> SEC
```

| Keputusan | Isi | Dasar |
|---|---|---|
| Modular monolith | Satu repositori backend, modul dengan batas package; antarmodul lewat interface | TD-01 |
| Tiga mode proses | `api`, `worker`, `scheduler` dari satu binary | TD-02 |
| Antrean job di PostgreSQL | Job dibuat dalam transaksi yang sama dengan perubahan data | TD-03 |
| Aplikasi member tidak pernah memanggil Accurate | Semua lewat backend | TD-05 |
| Outbox untuk notifikasi | Notifikasi tidak terkirim untuk transaksi yang batal | TD-14 |
| **Baru: BFF di Next.js** | Browser tidak memegang token admin; token disimpan di sisi server Next.js, browser hanya cookie HttpOnly | Phase 1 A §3.4 menyebut BFF sebagai opsi; usulan dipilih (TA-4) |
| **Baru: adapter dua mode** | `ACCURATE_MODE=fixture` untuk dev dan uji, `http` untuk staging dan produksi | §5 |

---

## 3. Struktur repositori

Satu repositori (monorepo) untuk tiga aplikasi, kontrak API, dan dokumen. Kontrak API dan aturan desain berubah bersamaan dengan kode yang memakainya.

```
egafood-membership/
├── backend/                     Go
│   ├── cmd/membership/          main: mode api | worker | scheduler | migrate
│   ├── internal/
│   │   ├── auth/  membership/  mapping/  transactions/  points/
│   │   ├── rewards/  notification/  reporting/  settings/
│   │   ├── admin/               rbac, data scope, approval, audit
│   │   ├── integration/accurate/
│   │   │   ├── client.go        antarmuka adapter (§5)
│   │   │   ├── httpclient/      implementasi nyata (setelah POC)
│   │   │   ├── fixture/         implementasi data contoh
│   │   │   └── mapper/          respons Accurate → struktur internal (setelah P-01)
│   │   └── platform/            db, jobs, outbox, config, log, crypto, httpx
│   ├── migrations/              SQL berversi
│   ├── testdata/fixtures/       data contoh adapter (JSON, struktur internal)
│   └── api/openapi.yaml         kontrak (Bagian 3.3)
├── admin/                       Next.js + TypeScript
│   ├── app/                     halaman per menu A-01…A-32
│   ├── app/api/                 BFF route handler
│   ├── components/              komponen a-* dari egafood-admin.css
│   └── lib/api/                 client hasil generate dari openapi.yaml
├── mobile/                      Flutter
│   ├── lib/features/            per kelompok layar M-01…M-29
│   ├── lib/core/                api client, auth, theme, storage
│   └── lib/design/              token dan komponen dari egafood-ui.css
├── design/                      hi-fi yang sudah disetujui (acuan visual)
├── docs/                        dokumen 00–17 dan berikutnya
└── .github/workflows/           CI per aplikasi
```

**Aturan modul backend:**
- Setiap modul punya `service` (logika), `store` (query), dan `http` (handler). Modul lain hanya memanggil `service` lewat interface.
- Hanya modul `points` yang boleh menulis ke ledger dan saldo (Phase 1 R-12: satu jalur posting).
- Hanya `integration/accurate` yang tahu bentuk data Accurate.
- Query memakai SQL yang ditulis tangan dan di-generate menjadi kode bertipe, bukan ORM, supaya constraint dan lock di Phase 1 §6.3 terlihat jelas.

---

## 4. Teknologi (usulan, TA-3)

Versi persis dikunci di file dependensi saat proyek dibuat (versi stabil saat itu).

| Bagian | Usulan | Alasan |
|---|---|---|
| Backend | Go; router `chi` di atas `net/http`; `pgx` untuk PostgreSQL; `sqlc` untuk query bertipe; `goose` untuk migrasi; `River` untuk antrean job di PostgreSQL; `log/slog` untuk log terstruktur | Semuanya dipakai luas dan sesuai TD-03. River memakai `SKIP LOCKED` seperti usulan Phase 1 |
| Database | PostgreSQL, terkelola (managed) di produksi | Phase 1 B §B10; ledger adalah data keuangan |
| Web admin | Next.js (App Router) + TypeScript; CSS dari `egafood-admin.css` dipakai langsung, bukan framework CSS lain; TanStack Query untuk data; grafik SVG sendiri sesuai spesifikasi A-01 | Tampilan sama persis dengan hi-fi yang disetujui; tidak ada dua sistem desain |
| Aplikasi member | Flutter (Android dulu); Riverpod untuk state; go_router; dio; flutter_secure_storage; firebase_messaging; penyimpanan lokal untuk data terakhir (mode offline M-10) | Pola umum Flutter. Token dan warna dari `egafood-ui.css` diterjemahkan ke `ThemeData` |
| Kontrak API | OpenAPI 3 di `backend/api/openapi.yaml`; client TypeScript dan Dart di-generate | Admin dan aplikasi member selalu sesuai dengan backend |
| Pengujian | Go `testing` + PostgreSQL nyata di container; Playwright untuk admin; `integration_test` Flutter | §10 |
| CI | GitHub Actions: lint, uji, build, pemeriksaan "tanpa hardcode" (§7) | — |

---

## 5. Adapter Accurate

### 5.1 Antarmuka

Adapter mengembalikan **struktur internal milik Egafood Membership**, bukan respons Accurate. Nama kolom internal mengikuti tabel Phase 1 A §6.2. Hanya operasi yang endpoint-nya sudah [VERIFIED] di Phase 1 A §4.1 yang masuk antarmuka.

| Operasi | Endpoint Accurate (Phase 1) | Status |
|---|---|---|
| `ExchangeCode`, `RefreshToken` | `oauth/token` | VERIFIED; rotasi refresh token P-10 |
| `ListDatabases` | `api/db-list.do` | VERIFIED |
| `OpenDatabase`, `CheckSession`, `RefreshSession` | `api/open-db.do`, `db-check-session.do`, `db-refresh-session.do` | VERIFIED; umur sesi P-07 |
| `ListCustomersChangedSince` | `customer/list.do` + `filter.lastUpdate` | VERIFIED |
| `ListItems` | `item/list.do` | VERIFIED |
| `ListDeliveryOrdersChangedSince`, `GetDeliveryOrder` | `delivery-order/list.do`, `delivery-order/detail.do` | Endpoint VERIFIED; field respons detail P-01 |
| `ListSalesInvoicesChangedSince`, `GetSalesInvoice` | `sales-invoice/list.do`, `detail.do` | Endpoint VERIFIED; relasi ke DO P-11, lunas P-12 |
| `ListSalesReturnsChangedSince`, `GetSalesReturn` | `sales-return/list.do`, `detail.do` | VERIFIED |
| `ListDeliveryOrderIDs` (rekonsiliasi) | `delivery-order/list.do` `fields=id` | VERIFIED; perilaku DO terhapus P-04 |

Setiap operasi yang mengambil dokumen juga mengembalikan **payload mentah dan hash-nya**, untuk disimpan di `accurate_raw_documents` (TD-06).

### 5.2 Dua implementasi

| Mode | Dipakai di | Perilaku |
|---|---|---|
| `fixture` | Pengembangan lokal, uji otomatis, demo sebelum POC | Membaca file JSON di `testdata/fixtures/` yang **sudah berbentuk struktur internal**, jadi tidak meniru nama field Accurate. Skenario bisa diatur: DO baru, revisi, retur, DO terhapus, sesi gagal, akun terputus, database baru ditemukan. Payload mentah berisi struktur internal yang sama, ditandai `source: fixture` |
| `http` | Staging (database Accurate trial) dan produksi | Ditulis setelah POC: client HTTP dengan pembatas laju (TD-21), redirect 308 khusus `*.accurate.id` (TD-20), pemetaan error (Phase 1 A §4.10), dan `mapper` dari respons nyata, diuji terhadap contoh respons nyata (R-02) |

Mode `fixture` **ditolak saat start** jika lingkungan adalah produksi. Data contoh tidak pernah tercampur dengan data nyata (Phase 1 B §B10).

### 5.3 Data contoh

Data contoh memakai skenario yang sama dengan hi-fi yang sudah disetujui: enam database (lima aktif, CV EGAFOOD gagal sesi, PT CONTOH BARU baru ditemukan), DO-2026-00231 dengan Contoh 2 (453.888 poin), retur Contoh 3, DO-2026-00244 tanpa harga, dan seterusnya. Nama perusahaan hanya ada di file data contoh, tidak di kode.

---

## 6. Aplikasi

### 6.1 Web admin

- Halaman dibangun dari hi-fi yang disetujui; komponen `a-*` menjadi komponen React dengan nama yang sama.
- **Lapisan BFF:** login, 2FA, dan refresh token terjadi di route handler Next.js. Browser hanya membawa cookie sesi `HttpOnly; Secure; SameSite=Strict` dan token CSRF untuk aksi yang mengubah data.
- **Izin di dua tempat:** menu dan tombol disembunyikan berdasarkan daftar izin dari backend (untuk tampilan), tetapi **backend tetap memeriksa setiap permintaan** (untuk keamanan).
- **Data scope:** pemilih cakupan perusahaan (A-01) dikirim sebagai parameter; backend menolak cakupan di luar data scope admin (G-28), bukan hanya menyembunyikannya.
- Dibuat untuk desktop ≥ 1280 px sesuai fondasi admin; tidak dirancang untuk ponsel.

### 6.2 Aplikasi member

- Struktur per kelompok layar sesuai hi-fi: pendaftaran, beranda dan transaksi, reward dan penukaran, notifikasi dan profil.
- Access token disimpan di memori; refresh token di penyimpanan aman perangkat dan diputar setiap dipakai (Phase 1 A §3.4).
- Data terakhir (saldo, transaksi, katalog) disimpan lokal untuk mode offline (M-10, EC-I3), dengan label waktu data.
- Semua ID yang dikirim dan diterima adalah ID publik (UUID), bukan ID internal (TD-22).
- `membership_id` tidak pernah dikirim dari aplikasi; backend mengambilnya dari token.

---

## 7. Konfigurasi dan aturan "tanpa hardcode"

| Jenis | Tempat | Contoh |
|---|---|---|
| Rahasia dan alamat layanan | Variabel lingkungan / secret manager | Kunci enkripsi, client secret Accurate, kredensial OTP dan FCM |
| Data bisnis | Database, diubah lewat admin, tercatat di audit | Persentase poin per kategori dan periode, program, produk program per database, customer dikecualikan, masa klaim, basis aktivasi, ambang maker-checker, batas waktu dokumen mapping, daftar alasan penolakan, target waktu verifikasi, jadwal sinkron per database |
| Data Accurate | Diambil dari Accurate | Daftar database, nama perusahaan (alias), customer, item |

Pemeriksaan otomatis di CI menolak kode yang memuat nama perusahaan contoh, Database ID contoh, atau persentase poin sebagai literal di luar folder data contoh dan uji.

---

## 8. Keamanan

### 8.1 Autentikasi

Sesuai Phase 1 A §3.4: member dengan OTP + JWT pendek + refresh token berotasi yang terikat perangkat; admin dengan email, kata sandi Argon2id, dan TOTP 2FA wajib untuk role yang bisa mengonfigurasi atau menyetujui; tabel dan audience token member dan admin terpisah (TD-16).

### 8.2 Data

- Token Accurate, host, dan sesi dienkripsi dengan envelope encryption (Phase 1 A §3.4).
- Data pribadi di layar admin disamarkan sesuai hi-fi (nomor HP sebagian); data lengkap hanya untuk role yang berhak dan tercatat di audit saat dibuka.
- Bukti foto mapping disimpan privat di object storage dan diakses dengan URL bertanda tangan berumur pendek.
- Role database aplikasi hanya punya `INSERT, SELECT` pada ledger dan audit log; trigger menolak `UPDATE`/`DELETE` (Phase 1 A §6.2).

### 8.3 Mesin approval (maker-checker)

Satu mekanisme untuk semua aksi yang butuh orang kedua. Aksi diajukan sebagai `approval_request` berisi data aksi; eksekusi terjadi saat disetujui orang lain (maker ≠ checker), dalam satu transaksi dengan pencatatan audit.

| Aksi | Sumber aturan |
|---|---|
| Adjustment di atas ambang (tidak terikat DO) | Phase 1 (OBD-23) |
| Adjustment yang terikat ke DO, berapa pun jumlahnya | RD-2 |
| Unmapping | Phase 1 |
| Perubahan aturan poin | Phase 1 |
| Reversal massal poin tertunda | Phase 1 |
| Klaim poin saat mapping di atas ambang | RM-2 |
| Aktivasi database, nonaktifkan integrasi, sinkron ulang rentang tanggal | RDB-2 |

### 8.4 Perlindungan lain

Pembatas laju untuk OTP, login, pencarian customer, dan penukaran (Phase 1 A §3.5); `Idempotency-Key` wajib untuk penukaran dan adjustment; validasi input di backend; header keamanan HTTP; dependensi dipindai di CI.

---

## 9. Lingkungan dan operasi

| Lingkungan | Adapter Accurate | Data |
|---|---|---|
| Lokal / dev | `fixture` | Data contoh |
| Staging | `http` ke database Accurate trial terpisah | Data uji, bukan data produksi |
| Produksi | `http` ke akun layanan Egafood (TD-04) | Data nyata |

- Log terstruktur dengan `request_id` dan `correlation_id` per job sinkron.
- Metrik per database: durasi sinkron, jumlah dokumen, error, umur data (dipakai A-01 dan A-02).
- Peringatan: token gagal diperbarui, database gagal berulang, umur data melewati batas, saldo tidak sama dengan ledger.
- Cadangan database harian dengan pemulihan ke titik waktu; uji pemulihan sebelum go-live (Phase 1 S7).

---

## 10. Strategi pengujian

| Lapisan | Isi | Kapan |
|---|---|---|
| Unit mesin poin | Contoh 1–5 Phase 1 sebagai uji tetap, termasuk 453.888 dan 408.500; pembulatan; RD-3 | Sejak modul poin dibuat |
| Idempotensi | Sinkron ulang 3× tanpa perubahan saldo; proses paralel DO yang sama | Sejak sinkron dibuat |
| Integrasi | Backend dengan PostgreSQL nyata: constraint, lock, trigger ledger | Setiap modul |
| Kontrak API | Respons diuji terhadap `openapi.yaml` | Setiap endpoint |
| Kontrak adapter | `mapper` diuji terhadap contoh respons Accurate nyata | Setelah POC |
| End-to-end admin | Alur utama dengan Playwright: verifikasi mapping, redemption, detail DO, database | Setiap fitur admin |
| End-to-end mobile | Pendaftaran, saldo, penukaran | Setiap fitur mobile |
| Rekonsiliasi | Σ ledger = saldo untuk semua member | Uji dan job harian |
| Parallel run | Hasil sistem vs hitungan manual Finance, 1 bulan data nyata | Sebelum go-live (Phase 1 S8) |

---

## 11. Yang dibutuhkan sebelum coding dimulai

1. **Folder proyek permanen.** Pekerjaan sekarang ada di folder sementara sesi ini. Kode butuh folder (dan sebaiknya repositori Git) yang Anda pilih.
2. Persetujuan dokumen ini (struktur dan teknologi).
3. Bagian 3.2 (skema) dan 3.3 (kontrak API) disetujui sebelum modul yang memakainya dibuat. Fondasi (§12, I-1) bisa dimulai setelah 3.1 dan 3.2.

---

## 12. Rencana implementasi bertahap

Setiap tahap diakhiri demo dan persetujuan sebelum tahap berikutnya.

| Tahap | Isi | Bisa sebelum POC? | Butuh |
|---|---|---|---|
| **I-1 Fondasi** | Repositori, CI, migrasi awal, konfigurasi, log, auth admin + 2FA, RBAC, data scope, audit log, mesin approval; shell admin (sidebar, top bar, login) | Ya | 3.1, 3.2 |
| **I-2 Integrasi (data contoh)** | Akun Accurate, discovery, aktivasi dua tahap, sinkron customer/item/DO/faktur/retur dengan adapter `fixture`; layar A-02, Log & error sinkron | Ya | 3.2, 3.3, 3.4 |
| **I-3 Mesin poin** | Accrual target-state, ledger, saldo, lot, aktivasi, retur, ON_HOLD, unclaimed; layar A-04, Perlu ditinjau | Ya, dengan strategi nilai dan basis aktivasi yang bisa diganti | 3.4; keputusan OBD-04/05 sebelum go-live |
| **I-4 Member** | OTP (log-saja), pendaftaran, mapping + verifikasi admin (A-03), aplikasi member kelompok pendaftaran | Ya | OBD-20 sebelum go-live |
| **I-5 Reward** | Katalog, penukaran, stok, antrean redemption (A-05), aplikasi member kelompok reward | Ya | — |
| **I-6 Beranda, notifikasi, Overview** | Aplikasi member beranda/transaksi/notifikasi/profil, outbox + FCM, Overview (A-01), laporan dasar | Ya | — |
| **I-7 Integrasi nyata** | Adapter `http`, mapper dari respons nyata, uji di staging dengan database trial | **Tidak** | POC P-01–P-14, akses Accurate dari Egafood |
| **I-8 Pengerasan dan uji terima** | Uji beban, tinjauan keamanan, uji pemulihan, parallel run, UAT | Tidak | I-7, semua OBD P1 |

Layar admin lain (A-06–A-32) dan frame mobile RDB-5 dibuat hi-fi-nya per tahap yang membutuhkannya, dengan persetujuan masing-masing.

---

## 13. Hal yang perlu keputusan

| # | Butir | Usulan |
|---|---|---|
| TA-1 | Melanjutkan desain teknis dan coding sebelum POC dan OBD P1, dengan aturan §1.1 | Ya. Ini menyimpang dari urutan Phase 1 B §B13.2; risikonya dibatasi dengan konfigurasi, strategi, dan adapter data contoh. Go-live tetap menunggu POC dan OBD P1 |
| TA-2 | Konfirmasi TD-01 sampai TD-32 (Phase 1) sebagai keputusan arsitektur | Konfirmasi. Di Phase 1 statusnya masih "Usulan" |
| TA-3 | Teknologi §4 | Setujui sebagai usulan awal; perubahan library kecil tidak perlu persetujuan, perubahan bahasa atau database perlu |
| TA-4 | BFF di Next.js untuk sesi admin | Ya (§6.1) |
| TA-5 | Satu repositori untuk backend, admin, dan aplikasi member | Ya (§3) |
| TA-6 | Data contoh adapter berbentuk struktur internal, bukan tiruan respons Accurate | Ya (§5.2). Mencegah nama field Accurate dikarang |
| TA-7 | Pembagian Phase 3 menjadi 3.1–3.4 dan tahap implementasi I-1 sampai I-8 | Setujui |

Masih terbuka dan tidak diputuskan di sini: OBD P1 di §1.2, OBD-40 (hosting dan lokasi data), dan folder proyek permanen (§11).

---

## 14. Persetujuan

**Disetujui** Product Owner pada 23 November 2026: isi Bagian 3.1 dan TA-1 sampai TA-7. TD-01–TD-32 (Phase 1) kini berstatus keputusan arsitektur (TA-2). OBD P1 di §1.2, OBD-40, dan folder proyek permanen tetap terbuka.

Yang diajukan:

1. Isi Bagian 3.1.
2. Usulan TA-1 sampai TA-7.

## 15. Langkah berikutnya (setelah disetujui)

**Bagian 3.2: skema database**, berupa DDL per tabel dari Phase 1 A §6 ditambah perubahan Phase 2 (§1.3), urutan migrasi, dan tabel konfigurasi.
