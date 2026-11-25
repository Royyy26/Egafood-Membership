# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 14)
## Hi-Fi Admin A-13 Monitoring DO dan A-15 Perlu ditinjau (I-3c bagian 1)

**Tanggal:** 24 November 2026 · **Status:** DISETUJUI oleh Product Owner (24 Nov 2026), termasuk RV-1 sampai RV-10 sesuai usulan
**Dasar:**
- Rencana I-3 ([25](25-rencana-i3-mesin-poin.md)), I-3c dan I3-1: hi-fi A-13 dan A-15 disetujui sebelum A-04 dibangun.
- Fondasi desktop ([11](11-phase-2-2-admin-design-system.md)), hi-fi Detail DO A-04 ([14](14-phase-2-2-hifi-admin-do.md)) dan hi-fi A-26–A-28 ([23](23-phase-2-2-hifi-admin-accurate-log.md)). Semuanya sudah disetujui.
- Wireframe A-13 dan A-15 (Phase 2.1, `wireframes/admin-lowfi-2.html`).
- Mesin poin I-3a yang sudah disetujui ([26](26-implementasi-i3a-mesin-poin.md)). Perilaku yang digambar dicek ke kode: `backend/internal/points/` (kode masalah, state accrual), `backend/internal/integration/sync.go` (retur tanpa referensi), migrasi `0004_transactions.sql`, `0006_points.sql`, `0011_engine_delta.sql`.
- Kontrak `GET /admin/delivery-orders` yang sudah ada ([19](19-phase-3-3-kontrak-api.md), `backend/api/openapi.yaml`).

**File:** [design/hifi-admin-do-monitoring.html](../design/hifi-admin-do-monitoring.html)

Belum ada kode yang diubah. Endpoint dan migrasi di §4 disetujui sebagai rancangan; OpenAPI dan kode diubah saat layarnya dibangun (I-3b).

A-19 Aturan poin, A-20 Produk program, dan A-21 Pengaturan poin adalah bagian 2 I-3c, dengan persetujuan terpisah.

---

## 1. Frame (9, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-13.1 | Semua DO | 30 hari terakhir, semua perusahaan. Kolom: tanggal, No. DO + perusahaan, customer + member, status Accurate, nilai dihitung, poin, status poin. Dua DO-2026-00231 dari dua perusahaan ditandai "nomor sama" |
| A-13.2 | Cari nomor DO | Kata kunci mencari di semua tanggal; pesan "Nomor ini ada di 2 perusahaan" |
| A-13.3 | Belum dihitung | Tab DO dari database yang poinnya dijeda (PT CONTOH BARU, 312 DO), dengan tautan ke Detail database A-27 |
| A-13.4 | Tidak ada hasil | Admin satu perusahaan (Sari Puspita, Finance, PT EGA MULTI CIPTA) mencari DO perusahaan lain; hasilnya sama dengan nomor yang tidak ada |
| A-15.1 | Daftar dan detail | Antrean 5 kasus, panel DO-2026-00244 (harga kosong), menu lain terbuka (Proses ulang, Abaikan DO…) |
| A-15.2 | Retur tanpa DO | Panel RT-2026-0019: pilih DO asal dari kandidat, dampak poin dihitung, catatan wajib, maker-checker |
| A-15.3 | Abaikan retur | Dialog untuk RT-2026-0021 yang tidak punya kandidat DO; alasan wajib |
| A-15.4 | DO dengan poin dibekukan | Panel DO-2026-00188: dua retur 30 + 30 pcs atas DO 50 pcs; 50.000 poin siap ditukar dibekukan |
| A-15.5 | Kosong | Tidak ada yang perlu ditinjau; badge sidebar hilang |

Baris di A-13 membuka Detail DO (A-04) sebagai halaman penuh. A-15 memakai pola daftar + panel dari A-05.

Tidak digambar:
- Memuat: polanya sama dengan A-05.11.
- Filter "Status lain" terbuka: isinya Ditahan, Dibatalkan, Lewat batas klaim, Diabaikan.
- Filter Status: Selesai / Diabaikan di A-15: tabel yang sama dengan kolom tambahan "Diselesaikan oleh".
- Ekspor A-13 (`delivery_orders:export`): dijadwalkan bersama laporan di I-6. Tombolnya tampil nonaktif.
- A-14 Belum diklaim dan A-16 Validasi poin: di luar I-3c.

---

## 2. Koreksi terhadap wireframe

| Butir | Wireframe | Hi-fi | Alasan |
|---|---|---|---|
| Tab A-13 | Diproses · Ditahan · Belum diklaim · Perlu ditinjau · Dibatalkan · Tanpa produk program | Tertunda · Siap ditukar · Belum diklaim · Perlu ditinjau · Tanpa poin · Belum dihitung; status lain di filter "Status lain" | Tab mengikuti state accrual mesin I-3a (`PENDING`, `AVAILABLE`/`ADJUSTED`, `UNCLAIMED`, …). "Diproses" tidak punya arti tunggal di mesin |
| Kolom "Status pemrosesan" | Kolom sendiri | Digabung ke "Status poin", alasan di baris kedua | Satu status per DO lebih mudah dibaca. Tabel tidak menggulir ke samping |
| Kolom "Perusahaan" | Kolom pertama | Di bawah nomor DO, selalu tampil | Sama dengan A-28. Tetap tidak bisa disembunyikan |
| DO dari database yang poinnya dijeda | "Ditahan · produk belum dikonfigurasi" | "Belum dihitung · poin dijeda" | Ditahan (`ON_HOLD`) adalah state accrual lain. DO di database yang dijeda belum dievaluasi sama sekali (TD-25) |
| Kategori A-15 | Retur tanpa referensi · Non-IDR · DO berubah setelah poin ditukar · Dugaan duplikat lintas DB | Data DO · Retur · Program & aturan · Gagal diproses | Tab mengikuti kode masalah yang benar-benar dikeluarkan mesin (§3). Dua kategori wireframe dihapus (RV-6) |
| DO-2026-00188 | "DO berubah setelah poin ditukar, −50.000 koreksi tertunda" | "Retur melebihi qty DO, 50.000 dibekukan" | Koreksi setelah poin ditukar dijalankan otomatis oleh mesin lewat utang poin (dokumen 20). Kasus yang memang masuk antrean adalah retur melebihi qty DO (EC-R10) |
| Tindakan retur tanpa DO | Pilih DO asal · Buat adjustment manual · Abaikan | Pilih DO asal (penautan) · Abaikan | RV-7 |
| Nilai koreksi RT-2026-0019 | Rp190.000 (nilai retur) → −19.000 | 20 × Rp10.000 neto DO-2026-00125 = Rp200.000 → −20.000 | Retur dinilai dengan harga neto asli DO (OBD-31), bukan nilai di dokumen retur |
| Kolom "Dampak poin" A-15 | Angka atau "?" | "Poin dibekukan": poin yang tidak berubah selama kasus terbuka | Dampak sebenarnya baru diketahui setelah perbaikan. Dampak penautan dihitung di panel per kandidat |

---

## 3. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Status Accurate ditampilkan apa adanya (enum, huruf mono), terpisah dari status poin | Accurate tidak punya status "Delivered" (K-1). Admin bisa mencocokkan dengan Accurate |
| 2 | Nilai dihitung dua desimal, poin bilangan bulat | Sama dengan A-04 |
| 3 | Pemetaan status poin ke chip: Poin tertunda (`PENDING`), Siap ditukar (`AVAILABLE`, dan `ADJUSTED` dengan baris kedua "dikoreksi"), Belum diklaim (`UNCLAIMED`), Ditahan (`ON_HOLD`), Dibatalkan (`REVERSED`), Lewat batas klaim (`EXPIRED_UNCLAIMED`), Perlu ditinjau (`NEEDS_REVIEW`), Diabaikan (`IGNORED`), Tanpa poin (dievaluasi, target 0), Belum dihitung (belum dievaluasi) | Satu daftar status untuk A-04, A-13, dan A-15 |
| 4 | Baris kedua status poin memakai alasan dari mesin dalam bahasa admin ("harga satuan kosong", "mata uang USD", "tanpa produk program", "batas klaim 10 Feb 2027") | Admin tidak perlu membuka detail untuk tahu penyebabnya |
| 5 | "Belum dihitung" dibedakan dari "Tanpa poin" | DO di database yang dijeda bukan DO tanpa poin; mencampurnya membuat admin mengira tidak ada poin yang tertunda |
| 6 | Pencarian mencari di semua tanggal (RV-1) | Admin yang mencari nomor tertentu biasanya tidak tahu tanggalnya |
| 7 | Hasil pencarian dengan nomor yang sama di beberapa perusahaan diberi pesan | Nomor DO hanya label; dua nomor sama adalah dua DO |
| 8 | Data di luar cakupan admin tidak muncul, dan hasilnya sama dengan nomor yang tidak ada | G-28, RD-5 |
| 9 | Perlu ditinjau adalah satu antrean untuk DO dan retur, urut terlama dulu | Dua sumber yang sama-sama perlu Finance. Urutan sama dengan RX-1 |
| 10 | Panel menulis penyebab, data dokumen, langkah penyelesaian, dan poin yang dibekukan | Perbaikan hampir selalu di Accurate; panel memberi tahu caranya |
| 11 | Tombol utama untuk masalah data DO adalah "Sinkron ulang DO" (I3-6), "Proses ulang" di menu lain | Data harus diambil ulang setelah diperbaiki di Accurate. Proses ulang hanya menghitung lagi data tersimpan |
| 12 | Penautan retur memperlihatkan kandidat DO dengan dampak poin dan saldo member sebelum diajukan | Admin memutuskan poin siapa yang berkurang; angkanya harus terlihat |
| 13 | Kandidat DO: customer, perusahaan, dan barang yang sama, tanggal DO tidak setelah tanggal retur, masih punya sisa qty | Kandidat lain tidak masuk akal secara data |
| 14 | Abaikan selalu wajib alasan 5–500 karakter dan tercatat di audit log | Sama dengan A-28.4 |
| 15 | Kasus yang selesai sendiri (sinkron berikutnya mengambil data yang sudah dilengkapi) keluar dari antrean tanpa tindakan admin | Mesin sudah mengevaluasi ulang setiap DO yang berubah |
| 16 | Badge sidebar "Perlu ditinjau" = jumlah kasus terbuka dalam cakupan admin | Sama dengan tab Semua |

Pengelompokan tab A-15 dari kode masalah mesin:

| Tab | Kode | Label di layar | Tindakan utama |
|---|---|---|---|
| Data DO | `INCOMPLETE_DATA` | Data DO tidak lengkap | Sinkron ulang DO |
| Data DO | `CURRENCY_NOT_IDR` | Mata uang bukan IDR | Abaikan DO (aturan non-IDR menunggu keputusan bisnis) |
| Retur | `RETURN_EXCEEDS_DO` | Retur melebihi qty DO | Sinkron ulang DO + retur terkait |
| Retur | retur `PENDING_REVIEW` | Retur tanpa DO | Tautkan ke DO asal, atau Abaikan |
| Program & aturan | `MULTIPLE_PROGRAMS`, `VALUE_SOURCE_UNSUPPORTED`, `RULE_MISSING`, `PROGRAM_CHANGED` | Lebih dari satu program · Sumber nilai belum didukung · Aturan poin tidak ada · Program DO berubah | Perbaiki di A-19/A-21, lalu Proses ulang |
| Gagal diproses | `EVALUATION_FAILED` | Gagal diproses | Proses ulang; bila gagal lagi, laporkan ke tim teknis |

Tab "Program & aturan" dan "Gagal diproses" kosong di data contoh. Panelnya mengikuti pola A-15.1.

CSS: komponen baru halaman ini (status dua baris, kandidat DO, tabel mini retur) masih di halaman dengan awalan `m-`. Komponen `c-`, `b-`, dan `v-rad` disalin dari hi-fi sebelumnya. Tidak ada token atau ikon baru.

---

## 4. Usulan endpoint dan migrasi

Semua di bawah `/api/v1/admin`. Respons dan error mengikuti konvensi dokumen 19: envelope, `NOT_FOUND` untuk data di luar cakupan, `VALIDATION_FAILED` dengan `details.fields`, `Idempotency-Key` wajib untuk POST yang mengubah data. Semua daftar dibatasi cakupan data admin.

### 4.1 Monitoring DO (perluasan endpoint yang ada)

| Operasi | Izin | Isi |
|---|---|---|
| `GET /delivery-orders` (perluasan) | `delivery_orders:view` | Parameter baru `point_status` (`PENDING`, `AVAILABLE` termasuk `ADJUSTED`, `UNCLAIMED`, `ON_HOLD`, `REVERSED`, `EXPIRED_UNCLAIMED`, `NO_POINTS`, `NOT_EVALUATED`, `NEEDS_REVIEW`, `IGNORED`) dan `member_category`. Bila `q` diisi, filter tanggal diabaikan (RV-1). Item baru: `accurate_status`, `point_status`, `review_reason`, `last_evaluated_at`. `meta.counts` per `point_status` untuk angka tab. `processing_status` dan `accrual_state` tetap ada |

`point_status` diturunkan dari data yang sudah ada: `processing_status`, state accrual, dan `last_evaluation`. Tidak perlu kolom baru.

### 4.2 Perlu ditinjau

| Operasi | Izin | Isi |
|---|---|---|
| `GET /review-items` | `delivery_orders:view` | Gabungan DO `NEEDS_REVIEW` dan retur `PENDING_REVIEW`. Filter: `kind` (`DELIVERY_ORDER`, `SALES_RETURN`), `group` (tab), `status` (`OPEN` bawaan, `RESOLVED`, `IGNORED`), `database_id`, `cursor`, `limit`. Item: `kind`, `id`, `document_number`, `company`, `reason_code`, `reason_detail`, `review_since`, `frozen_points`, `customer`, `member`. `meta.total` untuk badge |
| `POST /delivery-orders/{id}/ignore` | `delivery_orders:sync` | Body `{ "reason" }`. DO menjadi `IGNORED` dan tidak dievaluasi lagi. Tanpa poin yang sudah tercatat: langsung, dengan audit. Dengan poin: approval baru `DO_REVIEW_IGNORE` (RV-2). `409 DO_NOT_IN_REVIEW` bila DO tidak sedang ditinjau |
| `POST /delivery-orders/{id}/restore` | `delivery_orders:sync` | Mengembalikan DO `IGNORED` ke evaluasi berikutnya. Dengan audit |
| `GET /sales-returns/{id}/link-candidates` | `delivery_orders:view` | Kandidat DO sesuai §3 butir 13, masing-masing dengan `remaining_qty` per barang dan dampak hasil simulasi (`point_delta`, saldo member sebelum dan sesudah). Memakai simulasi yang sama dengan `/delivery-orders/simulate` |
| `POST /sales-returns/{id}/link` | `delivery_orders:sync` | Body `{ "delivery_order_id", "note" }`. Membuat approval baru `RETURN_LINK` (RV-3). Saat disetujui: retur ditautkan ke DO, `review_status = REVIEWED`, DO dievaluasi ulang. `409 APPROVAL_ALREADY_PENDING` |
| `POST /sales-returns/{id}/ignore` | `delivery_orders:sync` | Body `{ "reason" }`. Retur menjadi `IGNORED`, dengan audit. Tanpa approval |
| `POST /delivery-orders/{id}/sync` (I3-6, perluasan) | `delivery_orders:sync` | Selain DO, mengambil ulang faktur dan retur yang tertaut lewat `GetSalesInvoice` / `GetSalesReturn`. Retur yang ternyata sudah dihapus ditandai `deleted_in_source` (RV-5) |

Izin: semua tindakan memakai `delivery_orders:sync` yang sudah ada (Super Admin dan Finance). Checker `DO_REVIEW_IGNORE` dan `RETURN_LINK`: `points.adjustment:approve`, sama dengan `DO_POINT_ADJUSTMENT`.

**Penautan harus bertahan setelah sinkron ulang.** Saat ini upsert retur di `sync.go` menimpa `delivery_order_id` dengan hasil resolusi dari Accurate setiap kali retur berubah. Penautan admin akan hilang bila disimpan di kolom yang sama. Usulan: kolom terpisah `linked_delivery_order_id`, dan DO efektif = hasil resolusi Accurate bila ada, selain itu penautan admin. Bila retur di Accurate kemudian menyebut DO sendiri, referensi Accurate yang dipakai dan penautan admin dicatat sebagai tidak berlaku.

### 4.3 Migrasi 0014 (usulan)

```sql
ALTER TABLE delivery_orders
  ADD COLUMN review_since       TIMESTAMPTZ,            -- diisi saat masuk NEEDS_REVIEW, dikosongkan saat keluar
  ADD COLUMN ignored_by_admin_id BIGINT REFERENCES admin_users(id),
  ADD COLUMN ignored_at          TIMESTAMPTZ,
  ADD COLUMN ignore_reason       TEXT CHECK (ignore_reason IS NULL OR char_length(ignore_reason) BETWEEN 5 AND 500);
ALTER TABLE sales_returns
  ADD COLUMN review_since             TIMESTAMPTZ,
  ADD COLUMN linked_delivery_order_id BIGINT REFERENCES delivery_orders(id),
  ADD COLUMN reviewed_by_admin_id     BIGINT REFERENCES admin_users(id),
  ADD COLUMN reviewed_at              TIMESTAMPTZ,
  ADD COLUMN review_note              TEXT CHECK (review_note IS NULL OR char_length(review_note) BETWEEN 5 AND 500);
-- sales_returns.review_status: tambah 'IGNORED' ke CHECK
-- approval_requests.action_type: tambah 'DO_REVIEW_IGNORE', 'RETURN_LINK'
CREATE INDEX sales_returns_review_idx ON sales_returns (review_since) WHERE review_status = 'PENDING_REVIEW';
```

Juga `permissions.yaml`: `DO_REVIEW_IGNORE` dan `RETURN_LINK` → `points.adjustment:approve` di peta checker.

---

## 5. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar bingkai | Tidak ada di 9 frame (dicek otomatis di browser). Diperbaiki saat cek: tab A-13 melebar 27 px ("Poin tertunda" menjadi "Tertunda"), placeholder pencarian terpotong, panel A-15.2 kelebihan 67 px, menu A-15.4 menutupi peringatan (menu dilepas dari frame itu) |
| Tinggi baris | Semua baris tabel 48 px. Baris dengan chip status semula 50 px; chip dirapatkan menjadi 18 px |
| Gulir | Tidak ada gulir ke samping. Tabel A-13.1 menggulir ke bawah di dalam kartu, seperti tabel lain |
| Ukuran huruf | Tidak ada teks kalimat di bawah 12 px. Angka badge 10–11 px mengikuti fondasi |
| Pembaca layar | Tombol ikon berlabel ("Menu lain …", "Tutup panel", "Halaman berikutnya"), tab memakai `role="tab"`, pilihan DO memakai `role="radiogroup"`, dialog berlabel judul, status punya teks |
| Data contoh | Menyambung dengan A-04 (DO-2026-00231 CV EGAFOOD 4.538.888,89 / 453.888; Toko Makmur siap ditukar 885.000; DO-2026-00098 sisa 135 setelah RT-2026-0012), A-27.1 (PT CONTOH BARU 312 DO), dan badge Perlu ditinjau 5 di semua hi-fi |

Belum diuji: navigasi keyboard nyata, mode gelap, zoom 200%.

---

## 6. Hal yang perlu keputusan

| # | Butir | Usulan |
|---|---|---|
| RV-1 | **Pencarian A-13 di semua tanggal** | Ya. Filter tanggal kembali saat kata kunci dihapus |
| RV-2 | **Abaikan DO.** DO yang diabaikan tidak dihitung lagi, termasuk bila datanya diperbaiki kemudian (sampai dikembalikan) | Tanpa poin tercatat: langsung, wajib alasan. Sudah ada poin: maker-checker `DO_REVIEW_IGNORE`, karena poin itu menjadi tetap. **Keputusan bisnis** |
| RV-3 | **Penautan retur lewat maker-checker** (`RETURN_LINK`) | Ya. Admin memilih poin siapa yang dikurangi, sama beratnya dengan adjustment terikat DO (RD-2). Alternatif: tanpa approval, hanya audit |
| RV-4 | **Retur tanpa referensi yang tidak memuat produk program** | Ditutup otomatis oleh sistem (`NOT_REQUIRED`), tidak masuk antrean. Tidak berdampak poin. Alternatif: tetap masuk antrean. **Mengubah perilaku sinkron I-2** |
| RV-5 | **Sinkron ulang DO ikut mengambil faktur dan retur yang tertaut** | Ya. Satu-satunya cara saat ini untuk mendeteksi retur yang dihapus sampai P-15 terverifikasi. Memakai operasi adapter yang sudah ada |
| RV-6 | **Hapus dua kategori wireframe A-15**: "DO berubah setelah poin ditukar" dan "Dugaan duplikat lintas DB" | Yang pertama sudah ditangani otomatis oleh mesin (utang poin). Yang kedua butuh fingerprint TD-31 yang belum dihitung; ditunda sampai ada |
| RV-7 | **Ganti pilihan "Buat adjustment manual"** di retur tanpa DO dengan penautan | Penautan menjaga jejak retur Accurate dan dihitung ulang oleh mesin. Adjustment manual tetap ada di A-04 |
| RV-8 | **Tab A-13 berdasarkan status poin** dan penggabungan kolom "Status pemrosesan" (§2) | Setujui |
| RV-9 | **Usulan endpoint dan migrasi 0014** (§4), termasuk kolom `linked_delivery_order_id` dan perubahan upsert retur | Setujui sebagai rancangan. OpenAPI dan kode dibangun di I-3b |
| RV-10 | Teks baru | "Monitoring DO" · "Nilai dihitung (Rp)" · "Status poin" · "Poin tertunda" · "Siap ditukar · dikoreksi" · "Belum dihitung" · "poin dijeda di database ini" · "Tanpa poin" · "nomor sama" · "Nomor ini ada di 2 perusahaan" · "Tidak ada DO yang cocok" · "Perlu ditinjau" · "Poin dibekukan" · "Data DO tidak lengkap" · "Mata uang bukan IDR" · "Retur melebihi qty DO" · "Retur tanpa DO" · "Cara menyelesaikan" · "Sinkron ulang DO" · "Proses ulang" · "Abaikan DO…" · "Pilih DO asal" · "Ajukan penautan" · "Abaikan retur" · "Tidak ada yang perlu ditinjau" |

Bergantung verifikasi lain:
- **P-15** (daftar ID faktur dan retur, respons dokumen terhapus): sampai terverifikasi, penghapusan retur hanya terdeteksi lewat Sinkron ulang DO (RV-5).
- **Aturan mata uang non-IDR**: menunggu keputusan bisnis; sampai itu, DO non-IDR hanya bisa ditinjau atau diabaikan.
- **TD-31** (fingerprint lintas DB): belum dihitung; kategori duplikat ditambahkan setelah ada.

---

## 7. Persetujuan (24 Nov 2026: butir 1–3 disetujui)

**Disetujui** Product Owner pada 24 November 2026 ("Setujui semua"), semua butir sesuai usulan. RV-2, RV-3, RV-4, dan RV-5 dicatat sebagai perubahan aturan di [03 §12](03-phase-2-1-ux-foundation.md). RV-2 memakai usulan utama: abaikan DO tanpa poin tercatat langsung dengan alasan, DO yang sudah punya poin lewat maker-checker `DO_REVIEW_IGNORE`. RV-3 memakai usulan utama (maker-checker `RETURN_LINK`). RV-4 memakai usulan utama (retur tanpa produk program ditutup otomatis).

Butir yang disetujui:
1. Sembilan frame hi-fi A-13 dan A-15.
2. Koreksi terhadap wireframe (§2).
3. Usulan RV-1 sampai RV-10. RV-2 adalah keputusan bisnis; RV-4 mengubah perilaku sinkron I-2.

## 8. Langkah berikutnya (setelah disetujui)

Hi-fi I-3c bagian 2: A-19 Aturan poin, A-20 Produk program, A-21 Pengaturan poin, dengan persetujuan terpisah. Setelah itu I-3b membangun A-04, A-13, A-15, dan layar I-3c lainnya beserta endpoint dan migrasi 0014. Urutannya mengikuti perintah Anda.
