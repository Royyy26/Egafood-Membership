# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 15)
## Hi-Fi Admin A-19 Aturan poin, A-20 Produk program, A-21 Pengaturan poin (I-3c bagian 2)

**Tanggal:** 24 November 2026 · **Status:** DISETUJUI oleh Product Owner (24 Nov 2026), termasuk PP-1 sampai PP-12 sesuai usulan
**Dasar:**
- Rencana I-3 ([25](25-rencana-i3-mesin-poin.md)): I-3c memuat layar tahap 2 aktivasi (A-19, A-20, A-21). Bagian 1 (A-13, A-15) sudah disetujui ([27](27-phase-2-2-hifi-admin-monitoring-do-tinjau.md)).
- Fondasi desktop ([11](11-phase-2-2-admin-design-system.md)), hi-fi Database A-02 ([15](15-phase-2-2-hifi-admin-database.md), terutama A-02.7 daftar persiapan tahap 2), Detail DO A-04 ([14](14-phase-2-2-hifi-admin-do.md)).
- Wireframe A-19, A-20, A-21 (Phase 2.1, `wireframes/admin-lowfi-3.html`).
- Mesin poin I-3a ([26](26-implementasi-i3a-mesin-poin.md)) dan dokumen 20. Perilaku yang digambar dicek ke kode: `backend/internal/points/evaluate.go` (`pickRule`, `resolveOwner`, pembacaan program), `calc.go` (pembulatan), `ledger.go` (lot dan kedaluwarsa), migrasi `0003`, `0006`, `0011`, katalog `backend/internal/admin/settings.go`, `backend/api/permissions.yaml`.
- Kontrak API ([19](19-phase-3-3-kontrak-api.md) §6: `/admin/programs/{id}/eligible-products`, `/admin/accurate-items`, `/admin/excluded-customers`, `/admin/point-rules`, `/admin/settings/point-expiry` ditunda sampai hi-fi ini).

**File:** [design/hifi-admin-program-poin.html](../design/hifi-admin-program-poin.html)

Belum ada kode yang diubah. Endpoint dan migrasi di §4 disetujui sebagai rancangan; OpenAPI dan kode diubah saat layarnya dibangun (I-3b).

---

## 1. Frame (11, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-19.1 | Aturan poin: daftar versi | Versi 2 (Distributor 12% mulai 1 Jan 2027) menunggu persetujuan, versi 1 berlaku sejak 1 Nov 2026. Kolom umum, Distributor, Agen, Pelanggan ("ikut umum"). Tombol Versi baru nonaktif dengan alasan. Kartu "Cara poin dihitung" |
| A-19.2 | Versi baru | Laci maker (Finance): tanggal berlaku paling cepat besok, persentase per kategori, contoh dampak, alasan, diteruskan ke Super Admin |
| A-19.3 | Detail versi | Laci: tabel versi 1 vs versi 2, tanggal berlaku, data pengajuan, batal otomatis bila lewat tanggal, "Tinjau di Approval" |
| A-19.4 | Belum ada aturan | Program draf: "Buat versi pertama", berlaku sejak tanggal mulai program |
| A-20.1 | Pilih produk program | PT CONTOH BARU pertama kali: 156 item, 2 dipilih, petunjuk "Nama sama dengan produk program di 4 database lain", bilah ajukan |
| A-20.2 | Ajukan produk program | Dialog: item terpilih, tanggal mulai (boleh mundur sampai tanggal mulai program), dampak 312 DO, catatan, maker-checker |
| A-20.3 | Produk program berlaku | PT EGA MULTI CIPTA: periode per item, satu tambahan menunggu persetujuan, satu item berakhir; tombol Ubah nonaktif dengan alasan |
| A-20.4 | Customer dikecualikan | Tab pengecualian + laci "Kecualikan customer": tanggal paling cepat besok, dampak, alasan |
| A-21.1 | Pengaturan program | Kartu Program, Aktivasi poin, Masa berlaku poin, Klaim transaksi lama, Sumber nilai, Ambang persetujuan. Tiga kartu terkunci dengan alasan |
| A-21.2 | Ubah pengaturan | Laci: nama, tanggal berakhir, masa berlaku poin (12 bulan), dampak hanya untuk poin baru, peringatan pengingat belum diisi, maker-checker |
| A-21.3 | Program draf | Formulir tanpa nilai bawaan untuk keputusan bisnis, daftar kesiapan, "Ajukan program berlaku" nonaktif |

Tidak digambar:
- Memuat: polanya sama dengan A-05.11.
- Tab Riwayat di A-20: tabel audit dengan pola A-28.
- Mengakhiri pengecualian customer dan menghentikan produk program: laci yang sama dengan A-20.4 dan daftar pilih A-20.1.
- Error validasi tanggal (misalnya tanggal hari ini): pesan di bawah kolom dengan pola `.hint.err` fondasi; teksnya di §6 PP-12.
- Layar Approval (A-29) dan Konfigurasi sistem (A-32).

---

## 2. Koreksi terhadap wireframe

| Butir | Wireframe | Hi-fi | Alasan |
|---|---|---|---|
| Aturan per database (A-19) | "Opsional per database" | **Dihapus** | `point_rule_versions` milik program, tanpa database (PP-3) |
| Kolom persentase (A-19) | Distributor, Agen, Pelanggan | Ditambah **Umum** (wajib); kategori boleh kosong = "ikut umum" | Mesin memakai aturan kategori, lalu aturan umum. DO yang belum diklaim selalu memakai aturan umum (MP-5). Tanpa aturan umum, DO belum diklaim masuk Perlu ditinjau `RULE_MISSING` |
| Kolom Pembulatan (A-19) | Per versi | Teks tetap di kartu "Cara poin dihitung" | Pembulatan ke bawah sekali per DO adalah aturan mesin (OBD-16), bukan kolom versi |
| Kategori member di tengah periode (A-19) | "Kategori pada tanggal DO (perlu konfirmasi)" | "Kategori member saat DO pertama dihitung" | Perilaku mesin: versi aturan dicatat di accrual saat pertama dihitung (TD-10) dan dipilih ulang hanya bila tanggal DO berubah atau DO diklaim. Riwayat kategori per tanggal tidak disimpan (PP-4) |
| DO PT CONTOH BARU (A-20) | "DO-nya ditahan (61 DO)" | "312 DO menunggu dihitung" | Sama dengan A-13.3 dan A-27.1. DO di database yang dijeda belum dievaluasi, bukan `ON_HOLD` |
| Kolom Satuan (A-20) | Ada | **Dihapus** | Satuan item tidak disinkron (`accurate_items`) |
| Saran sistem (A-20) | Nama mengandung "MAIZENAKU"; "Kemungkinan bukan produk jual" | "Nama sama dengan produk program di N database lain" | Kata kunci merek di kode adalah data bisnis yang di-hardcode. Petunjuk dari data yang sudah disetujui (PP-6) |
| Muat ulang item (A-20) | Tombol | **Dihapus** | Item diambil penuh setiap sinkron (A-27) |
| Hitung ulang rentang (A-20) | Dengan approval | **Tidak perlu** | Produk program dan pengecualian berperiode (MP-7); evaluasi memakai konfigurasi pada tanggal DO |
| Aktivasi "Berlaku untuk: Semua database" (A-21) | Pilihan per database | Satu nilai per program | Kolom milik program (Phase 1 §B6.2, catatan A-02.7) |
| "Kedaluwarsa tiap akhir tahun" (A-21) | Pilihan | **Dihapus** | `expiry_policy` hanya `NONE` dan `MONTHS_FROM_ACTIVATION` (OBD-09) |
| "Batas tertunda maksimum 180 hari, lalu Perlu ditinjau" (A-21) | Ada | **Dihapus** | Tidak ada di dokumen 20 maupun mesin. Bila dibutuhkan, diusulkan sebagai aturan baru terpisah |
| "Pengingat 30 dan 7 hari" (A-21) | Dua nilai | Satu kunci `points.expiry_reminder_days` di Konfigurasi sistem | Katalog pengaturan yang sudah ada |
| Ambang approval (A-21) | Diubah di layar ini | Ditampilkan, diubah di Konfigurasi sistem (A-32) | Kunci `points.adjustment_approval_threshold_points` dan `redemption.high_value_threshold_points` sudah ada di sana |
| "DO tertunda tetap memakai mode lama (dicatat per accrual)" (A-21) | Klaim wireframe | **Tidak benar untuk skema sekarang** | Basis aktivasi tidak disimpan per accrual; mesin membaca nilai program setiap evaluasi. Karena itu kolomnya dikunci (PP-8) |

---

## 3. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Satu versi = persentase umum + per kategori, dengan satu tanggal berlaku | Satu pengajuan, tidak ada keadaan setengah berubah. Skema menyimpan satu baris per kategori; versi adalah kelompok baris dengan tanggal yang sama |
| 2 | Versi lama berakhir sehari sebelum versi baru, setelah versi baru disetujui | Skema menolak periode tumpang tindih per kategori |
| 3 | Satu pengajuan terbuka per program (aturan) dan per database (produk program) | Indeks `approval_requests_one_pending_uq` yang sudah ada. Tombol nonaktif dengan alasan |
| 4 | Contoh dampak dihitung dari persentase yang diisi (Rp1.000.000 → poin) | Admin melihat arti angkanya tanpa angka tetap di kode |
| 5 | Keputusan Setujui/Tolak hanya di A-29 | Satu tempat untuk semua maker-checker; laci detail hanya membuka pengajuan |
| 6 | Versi pertama pada program draf berlaku sejak tanggal mulai program, disimpan tanpa persetujuan kedua | Belum ada poin yang dihitung; persetujuan terjadi saat program diberlakukan |
| 7 | Database dipilih di atas halaman produk program, bukan di top bar | Produk program selalu milik satu database. Pemilih cakupan top bar tetap untuk filter daftar |
| 8 | Item ditangguhkan atau dihapus di Accurate disembunyikan bawaan, bisa ditampilkan | Item tersebut biasanya tidak dijual lagi |
| 9 | Pengajuan produk program memenuhi langkah "Pilih produk program" dan "Tanggal mulai program" di A-02.7; "Aktifkan perhitungan poin" tetap tombol terpisah di A-02.7 | Admin bisa memeriksa sekali lagi sebelum ratusan DO dihitung (I3a-16) |
| 10 | Menghentikan produk program atau pengecualian = mengakhiri periodenya; baris lama tetap tampil | `DELETE` dicabut dari tabel ini (MP-7) |
| 11 | Pengaturan program dikelompokkan dalam kartu dengan nilai dalam bahasa admin; kunci teknis tidak tampil | Sama dengan A-26/A-27 |
| 12 | Kolom terkunci menampilkan alasan di kartunya | Admin tahu kenapa tidak bisa diubah dan apa jalan lainnya |
| 13 | Program draf tidak punya nilai terpilih untuk keputusan bisnis | SK-3 |
| 14 | Daftar kesiapan program memakai pola A-02.7 | Satu pola untuk "apa yang kurang sebelum bisa berjalan" |

CSS: komponen baru halaman ini (persentase, tabel perbandingan, kartu pengaturan, catatan terkunci, bilah pilih, petunjuk item) masih di halaman dengan awalan `p-`. Komponen `c-`, `b-`, `v-`, dan `m-st` disalin dari hi-fi sebelumnya. Tidak ada token atau ikon baru.

---

## 4. Usulan endpoint dan migrasi

Semua di bawah `/api/v1/admin`, mengikuti konvensi dokumen 19 (envelope, `VALIDATION_FAILED` dengan `details.fields`, `Idempotency-Key` untuk POST yang mengubah data, `NOT_FOUND` untuk database di luar cakupan). Nama dan izin memakai yang sudah ada di outline dan katalog bila ada.

### 4.1 Program dan aturan

| Operasi | Izin | Isi |
|---|---|---|
| `GET /programs` | `point_rules:view` | Daftar program: `id`, `code`, `name`, `status`, `effective_from`, `effective_to` |
| `GET /programs/{id}` | `point_rules:view` | Semua kolom program, `locked_fields` (kolom yang terkunci dan alasannya), `readiness` (langkah kesiapan untuk draf), `pending_change` (pengajuan terbuka) |
| `POST /programs` | `point_rules:edit` | Membuat program `DRAFT`. Semua kolom keputusan bisnis wajib dikirim tanpa bawaan (SK-3); boleh `null` selama draf |
| `PATCH /programs/{id}` | `point_rules:edit` | Draf: langsung disimpan, dengan audit. Berlaku: hanya `name`, `effective_to` (paling cepat besok), `expiry_policy`/`expiry_months`; membuat approval baru `PROGRAM_CHANGE`. Kolom terkunci → `422 FIELD_LOCKED` |
| `POST /programs/{id}/activate` | `point_rules:edit` | Draf → approval `PROGRAM_CHANGE` dengan perubahan status. `422 PROGRAM_NOT_READY` dengan daftar langkah yang kurang |
| `GET /programs/{id}/rule-versions` | `point_rules:view` | Versi dikelompokkan per `version_no`: tanggal berlaku, persentase per kategori (`null` = ikut umum), status (`ACTIVE`, `SCHEDULED`, `ENDED`, `PENDING`), pengaju, penyetuju |
| `POST /programs/{id}/rule-versions` | `point_rules:edit` | Body `{ effective_from, general_percentage, categories: {DISTRIBUTOR, AGENT, CUSTOMER}, reason }`. Program berlaku: approval `POINT_RULE_CHANGE` (sudah ada), `effective_from` paling cepat besok. Program draf: versi pertama langsung, `effective_from` = mulai program. `409 APPROVAL_ALREADY_PENDING` |

Saat `POINT_RULE_CHANGE` atau `PROGRAM_CHANGE` disetujui pada atau setelah tanggal berlakunya, eksekusi ditolak dengan `RULE_DATE_PASSED` dan pengajuan menjadi kedaluwarsa; job harian menandai pengajuan seperti itu (PP-2).

### 4.2 Produk program dan customer dikecualikan

| Operasi | Izin | Isi |
|---|---|---|
| `GET /accurate-items` | `eligible_products:view` | Filter `database_id` (wajib), `q`, `category`, `include_suspended`, `selected_only`, `cursor`, `limit`. Item: `id`, `item_no`, `name`, `category_name`, `suspended`, `deleted_in_source`, `is_program_product` (pada hari ini), `same_name_program_databases` (jumlah database lain dengan produk program bernama sama, dibandingkan setelah huruf kecil dan spasi dirapikan) |
| `GET /programs/{id}/eligible-products` | `eligible_products:view` | Filter `database_id`. Baris per periode: item, `effective_from`, `effective_to`, status, pembuat. `pending_change` bila ada |
| `POST /programs/{id}/eligible-products/changes` | `eligible_products:edit` | Body `{ database_id, add: [accurate_item_id], remove: [accurate_item_id], effective_from, note }`. Approval baru `ELIGIBLE_PRODUCTS_CHANGE` (checker `eligible_products:approve`). `effective_from`: konfigurasi pertama database boleh sejak mulai program, selanjutnya paling cepat besok (PP-5). Saat disetujui: baris baru dan `effective_to` untuk item yang dihentikan, dalam satu transaksi |
| `GET /excluded-customers` | `excluded_customers:view` | Filter `database_id`, `status` (berlaku, terjadwal, berakhir) |
| `POST /excluded-customers` | `excluded_customers:edit` | Body `{ database_id, accurate_customer_id, effective_from, reason }`. Paling cepat besok. Langsung berlaku, dengan audit (PP-7). Respons menyebut member terhubung bila ada |
| `POST /excluded-customers/{id}/end` | `excluded_customers:edit` | Body `{ effective_to, reason }`. Paling cepat besok |

Peta checker `permissions.yaml`: `PROGRAM_CHANGE: point_rules:approve`, `ELIGIBLE_PRODUCTS_CHANGE: eligible_products:approve`.

### 4.3 Migrasi 0015 (usulan)

```sql
ALTER TABLE point_rule_versions
  ADD COLUMN version_no    INTEGER CHECK (version_no > 0),   -- nomor versi per program; sama untuk semua kategori satu versi
  ADD COLUMN change_reason TEXT CHECK (change_reason IS NULL OR char_length(change_reason) BETWEEN 5 AND 500);
ALTER TABLE eligible_products
  ADD COLUMN approval_request_id BIGINT REFERENCES approval_requests(id),
  ADD COLUMN ended_by_admin_id   BIGINT REFERENCES admin_users(id);
ALTER TABLE excluded_customers
  ADD COLUMN ended_by_admin_id BIGINT REFERENCES admin_users(id),
  ADD COLUMN end_reason        TEXT CHECK (end_reason IS NULL OR char_length(end_reason) BETWEEN 5 AND 500);
ALTER TABLE loyalty_programs
  ADD COLUMN activated_by_approval_id BIGINT REFERENCES approval_requests(id);
-- loyalty_programs: kolom keputusan bisnis boleh NULL selama DRAFT, wajib saat ACTIVE/ENDED
--   (CHECK status = 'DRAFT' OR (activation_basis, value_source, claim_window_days, expiry_policy IS NOT NULL))
-- approval_requests.action_type: tambah 'PROGRAM_CHANGE', 'ELIGIBLE_PRODUCTS_CHANGE'
```

Perubahan kolom `NOT NULL` di `loyalty_programs` ke "wajib saat berlaku" diperlukan agar program draf bisa disimpan sebelum keputusan bisnis diambil. Mesin hanya membaca program `ACTIVE` dan `ENDED`, jadi tidak terpengaruh.

---

## 5. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar bingkai | Tidak ada di 11 frame (dicek otomatis di browser). Diperbaiki saat cek: tabel aturan melebar 92 px di kolom kiri (tata letak diubah: tabel selebar halaman, kartu penjelasan di bawah), laci A-21.2 kelebihan 100 px dan A-19.2 17 px, kolom "Tidak kedaluwarsa" terpotong, jarak antar-kolom di laci |
| Tinggi baris | Semua baris tabel 48 px. Baris customer dikecualikan semula 50 px (kode mono di baris kedua) |
| Gulir | Tidak ada gulir ke samping. Daftar 156 item menggulir ke bawah di dalam kartu, bilah ajukan tetap terlihat |
| Ukuran huruf | Tidak ada teks kalimat di bawah 12 px (label kecil "belum diklaim" semula 10 px, diperbaiki) |
| Pembaca layar | Tombol ikon berlabel, kotak centang memakai `role="checkbox"` dengan `aria-checked` (termasuk `mixed`), pilihan memakai `role="radiogroup"`, dialog dan laci berlabel judul |
| Data contoh | Menyambung dengan A-02.7 (PT CONTOH BARU 156 item, 312 DO), A-04 (aturan Agen versi 1 10%), A-13 (Program 10%) |

Belum diuji: navigasi keyboard nyata, mode gelap, zoom 200%.

---

## 6. Hal yang perlu keputusan

| # | Butir | Usulan |
|---|---|---|
| PP-1 | **Persentase umum wajib di setiap versi**; kategori boleh kosong (ikut umum) | Ya. Tanpa itu DO belum diklaim masuk Perlu ditinjau |
| PP-2 | **Tanggal berlaku versi baru paling cepat besok**; pengajuan yang belum disetujui saat tanggalnya tiba batal (`RULE_DATE_PASSED`) | Ya. Versi dicatat saat DO pertama dihitung, jadi versi yang berlaku hari ini tidak akan mengenai DO hari ini yang sudah dihitung |
| PP-3 | **Aturan poin tidak per database** (wireframe dihapus) | Ya. Mengikuti skema. Kebutuhan beda persentase per perusahaan dibahas bila muncul |
| PP-4 | **Kategori member yang dipakai: kategori saat DO pertama dihitung** (perilaku mesin sekarang), bukan kategori pada tanggal DO | Konfirmasi bisnis. Alternatif butuh riwayat kategori member dan mengubah mesin |
| PP-5 | **Produk program lewat maker-checker** (`ELIGIBLE_PRODUCTS_CHANGE`). Tanggal mulai: konfigurasi pertama sebuah database boleh mundur sampai tanggal mulai program; perubahan berikutnya paling cepat besok | Ya. Produk program menentukan poin semua DO database itu. Mundur hanya untuk database yang DO-nya belum pernah dihitung |
| PP-6 | **Petunjuk item dari data** (nama sama dengan produk program di database lain), tanpa kata kunci di kode | Ya. No Hardcoded Business Data |
| PP-7 | **Customer dikecualikan tanpa persetujuan kedua**, paling cepat besok, alasan wajib | Katalog tidak punya izin approve untuk ini, dan pengecualian tidak berlaku surut. Alternatif: maker-checker dengan izin baru. **Keputusan bisnis** |
| PP-8 | **Kolom terkunci setelah program berlaku**: basis aktivasi, masa tunggu, masa klaim, sumber nilai | Ya. Mesin membaca nilai ini setiap evaluasi, sehingga perubahan ikut mengubah DO yang masih tertunda (aktivasi, masa tunggu) atau DO lama yang sudah diklaim (masa klaim). Mengubahnya butuh program baru atau snapshot per accrual; dibahas bila diperlukan. **Mengoreksi klaim wireframe** |
| PP-9 | **Perubahan program berlaku lewat maker-checker** (`PROGRAM_CHANGE`, maker `point_rules:edit`, checker `point_rules:approve`); program draf diubah langsung | Ya. Memakai izin yang sudah ada; tidak ada izin baru |
| PP-10 | **Kolom wireframe yang dihapus atau dipindah** (§2): kedaluwarsa akhir tahun, batas tertunda 180 hari, satuan, muat ulang item, hitung ulang rentang; ambang dan pengingat di Konfigurasi sistem | Setujui |
| PP-11 | **Usulan endpoint dan migrasi 0015** (§4), termasuk kolom program boleh kosong selama draf | Setujui sebagai rancangan. OpenAPI dan kode dibangun di I-3b |
| PP-12 | Teks baru | "Aturan poin" · "Versi baru" · "Berlaku untuk DO bertanggal mulai" · "Umum · belum diklaim" · "ikut umum" · "berakhir bila versi 2 disetujui" · "Cara poin dihitung" · "Ajukan versi" · "Tinjau di Approval" · "Batal otomatis bila belum disetujui pada …" · "Belum ada aturan poin" · "Buat versi pertama" · "Produk program" · "Nama sama dengan produk program di N database lain" · "Item ditangguhkan" · "Ajukan produk program" · "Customer dikecualikan" · "Kecualikan customer" · "Paling cepat besok" · "Pengaturan poin" · "Aktivasi poin" · "Masa berlaku poin" · "Klaim transaksi lama" · "Sumber nilai" · "Ambang persetujuan" · "Terkunci sejak program berlaku …" · "Ubah pengaturan" · "Kesiapan program" · "Ajukan program berlaku" · "Belum dipilih · tidak ada pilihan bawaan" · error: "Tanggal paling cepat besok (…)" · "Persentase umum wajib diisi" · "Persentase 0–100, maksimal 4 angka di belakang koma" |

Bergantung keputusan dan verifikasi lain:
- **OBD-04, OBD-06, OBD-09, OBD-05b, OBD-13c**: nilai program. Layar tidak mengisi apa pun sendiri; program tidak bisa diberlakukan sebelum semua diisi.
- **P-11** (nilai dari faktur): pilihan Faktur tetap nonaktif.
- **OBD-15** (tanggal mulai program): "1 Nov 2026" adalah contoh.

---

## 7. Persetujuan (24 Nov 2026: butir 1–3 disetujui)

**Disetujui** Product Owner pada 24 November 2026 ("Setujui semua"), semua butir sesuai usulan. PP-1, PP-2, PP-4, PP-5, PP-7, PP-8, dan PP-9 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md). PP-4 memakai perilaku mesin sekarang (kategori saat DO pertama dihitung). PP-7 memakai usulan utama (pengecualian customer tanpa persetujuan kedua).

Butir yang disetujui:
1. Sebelas frame hi-fi A-19, A-20, A-21.
2. Koreksi terhadap wireframe (§2).
3. Usulan PP-1 sampai PP-12. PP-4 dan PP-7 adalah keputusan bisnis; PP-8 mengoreksi klaim wireframe tentang mode aktivasi.

## 8. Langkah berikutnya (setelah disetujui)

Semua hi-fi I-3c selesai. Berikutnya I-3b: membangun A-04 Detail DO, A-13, A-15, A-19, A-20, A-21 beserta endpoint dan migrasi 0014–0015, lalu memasang tahap 2 aktivasi database (I3a-16). Rencana build disusun dulu dan diajukan untuk persetujuan, sama seperti dokumen 25. Urutannya mengikuti perintah Anda.
