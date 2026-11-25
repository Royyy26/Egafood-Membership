# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-3b
## Rencana Tahap I-3b: Layar Transaksi, Program Poin, dan Tahap 2 Aktivasi

**Tanggal:** 24 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 24 November 2026, termasuk I3b-1 sampai I3b-8

**Dasar:**
- Rencana I-3 ([25](25-rencana-i3-mesin-poin.md), I3-1–I3-8): I-3b membangun A-04 dan layar I-3c setelah hi-fi-nya disetujui.
- Mesin poin I-3a ([26](26-implementasi-i3a-mesin-poin.md), I3a-1–I3a-16), terutama I3a-16: pemicu `points.evaluate_batch` dipasang bersama tahap 2 aktivasi.
- Hi-fi yang disetujui: A-04 Detail DO ([14](14-phase-2-2-hifi-admin-do.md), RD-1–RD-7), A-13 dan A-15 ([27](27-phase-2-2-hifi-admin-monitoring-do-tinjau.md), RV-1–RV-10, migrasi 0014), A-19–A-21 ([28](28-phase-2-2-hifi-admin-program-poin.md), PP-1–PP-12, migrasi 0015), A-02.7 ([15](15-phase-2-2-hifi-admin-database.md)).
- Kontrak `openapi.yaml`: empat endpoint A-04 sudah ditulis tetapi belum dibangun. Endpoint A-13, A-15, A-19–A-21 baru ada sebagai rancangan di dokumen 27 dan 28.
- Kondisi kode saat ini (dicek 24 Nov 2026): mesin approval dan pendaftaran executor sudah ada (`internal/admin/approvals.go`), tetapi **layar Approval (A-29) belum ada** (I1-7: layar Sistem menunggu hi-fi). Menu Transaksi dan Poin di admin masih halaman "tersedia di tahap I-3".

---

## 1. Ringkasan

I-3b terlalu besar untuk satu tahap: dua migrasi, sekitar 25 endpoint, tujuh layar, perubahan mesin dan sinkron, dan tahap 2 aktivasi database. Usulan saya: dua bagian berurutan, masing-masing dengan demo dan persetujuan sendiri (I3b-1).

| Bagian | Isi | Hasil yang bisa didemokan |
|---|---|---|
| **I-3b1 Transaksi** | A-13 Monitoring DO, A-04 Detail DO, A-15 Perlu ditinjau; migrasi 0014; endpoint daftar, detail, simulasi, proses ulang, sinkron per DO, adjustment, antrean tinjau, abaikan, penautan retur | Di lingkungan lokal dengan program dari skrip data contoh (I3-2): cari DO, buka detail, simulasi, ajukan adjustment, selesaikan kasus Perlu ditinjau |
| **I-3b2 Program dan aktivasi** | A-19, A-20, A-21; migrasi 0015; endpoint program, versi aturan, produk program, customer dikecualikan; tombol "Aktifkan perhitungan poin" di A-02.7 dan pemicu evaluasi | Dari database kosong: buat program draf, aturan, produk program, berlakukan program, aktifkan perhitungan poin PT CONTOH BARU, 312 DO terhitung. Skrip data contoh tidak dipakai lagi |

Di antara keduanya ada satu hal yang perlu keputusan: layar Approval (I3b-2). Hampir semua aksi baru di I-3b memakai maker-checker, dan saat ini persetujuan hanya bisa dilakukan lewat API.

---

## 2. I-3b1 Transaksi

### 2.1 Backend

| Komponen | Isi | Rujukan |
|---|---|---|
| Migrasi 0014 | `review_since`, kolom abaikan DO, kolom tinjau dan `linked_delivery_order_id` retur, `IGNORED` di status retur, jenis approval `DO_REVIEW_IGNORE` dan `RETURN_LINK`, indeks antrean. Nilai `review_since` untuk baris lama diisi dari `last_evaluated_at` / `synced_at` (I3b-7) | 27 §4.3 |
| `GET /admin/delivery-orders` (perluasan) | `point_status`, `member_category`, `q` di semua tanggal, `meta.counts`, kolom ringkasan baru | 27 §4.1, RV-1 |
| `GET /admin/delivery-orders/{id}` | Detail A-04: baris, revisi, perhitungan, pemeriksaan V1–V10, accrual, ledger, dokumen terkait | Kontrak ada, 14 |
| `POST …/simulate` | Hitung ulang tanpa posting; audit (RD-6) | Kontrak ada |
| `POST …/reprocess` | Antrekan `points.evaluate_do` | Kontrak ada |
| `POST …/sync` | Ambil ulang DO, faktur, dan retur yang tertaut lewat `GetDeliveryOrder` / `GetSalesInvoice` / `GetSalesReturn`, lalu evaluasi. 409 bila sinkron database sedang gagal | I3-6, RV-5 |
| `POST …/adjustments` | `DO_POINT_ADJUSTMENT`, selalu maker-checker; 409 `DO_NEEDS_REVIEW`; 422 `INSUFFICIENT_BALANCE` | Kontrak ada, RD-2–RD-4, I3-7 |
| `GET /admin/review-items` | Gabungan DO `NEEDS_REVIEW` dan retur `PENDING_REVIEW`, dengan pengelompokan tab dan `meta.total` untuk badge | 27 §4.2 |
| Abaikan / kembalikan DO | `POST …/ignore` (langsung bila belum ada poin, `DO_REVIEW_IGNORE` bila ada), `POST …/restore` | RV-2 |
| Retur | `GET /admin/sales-returns/{id}/link-candidates`, `POST …/link` (`RETURN_LINK`), `POST …/ignore` | RV-3, RV-7 |
| Mesin | Retur dibaca dari `delivery_order_id` atau, bila kosong, `linked_delivery_order_id`. Executor `DO_POINT_ADJUSTMENT`, `DO_REVIEW_IGNORE`, `RETURN_LINK` | RD-3, RV-3 |
| Sinkron | Upsert retur tidak menyentuh `linked_delivery_order_id`; bila Accurate kemudian menyebut DO sendiri, referensi Accurate dipakai dan penautan dicatat tidak berlaku. Retur tanpa referensi yang tidak memuat produk program ditutup otomatis (RV-4, cara di I3b-8) | 27 §4.2 |
| OpenAPI dan izin | Semua endpoint di atas ditulis di `openapi.yaml`; peta checker baru di `permissions.yaml` | 19 |

### 2.2 Admin

| Layar | Rute | Isi |
|---|---|---|
| A-13 Monitoring DO | `/transaksi/do` | Tab status poin, filter, pencarian semua tanggal, pesan nomor sama, kosong. Ekspor nonaktif (I-6) |
| A-04 Detail DO | `/transaksi/do/[id]` | Frame A-04.1–A-04.11: perhitungan, pemeriksaan, riwayat revisi, ledger, simulasi, adjustment, sinkron ulang, di luar cakupan |
| A-15 Perlu ditinjau | `/transaksi/perlu-ditinjau` | Antrean dengan panel, tab per kelompok alasan, abaikan, penautan retur dengan kandidat dan dampak, badge sidebar |

Tautan dari A-28 (baris error DO) ke A-04 ikut dipasang.

### 2.3 Uji

| Lapis | Isi |
|---|---|
| Endpoint | Setiap endpoint: izin, data scope (DO perusahaan lain = 404, RD-5), validasi, idempotensi |
| Mesin | Uji emas 21 skenario tetap lulus. Uji baru: retur tertaut menghitung ulang DO; abaikan DO berpoin lewat approval; adjustment tidak masuk counter mesin (RD-3); `INSUFFICIENT_BALANCE` |
| Sinkron | Penautan bertahan setelah retur disinkron ulang; retur tanpa produk program ditutup otomatis; sinkron per DO menandai retur yang dihapus |
| Layar | Diperiksa di browser terhadap hi-fi (teks, tinggi baris, data scope, keadaan kosong), seperti A-26–A-28 |
| Pemeriksa | Uji mutasi pada aturan baru (penautan, abaikan, kandidat DO), seperti I-3a |

---

## 3. I-3b2 Program dan aktivasi

### 3.1 Backend

| Komponen | Isi | Rujukan |
|---|---|---|
| Migrasi 0015 | `version_no` dan alasan versi aturan; kolom pengakhiran produk program dan pengecualian; kolom program boleh kosong selama draf; jenis approval `PROGRAM_CHANGE` dan `ELIGIBLE_PRODUCTS_CHANGE` | 28 §4.3 |
| Program | `GET /programs`, `GET /programs/{id}` (dengan kolom terkunci dan kesiapan), `POST /programs`, `PATCH /programs/{id}`, `POST /programs/{id}/activate` | 28 §4.1, PP-8, PP-9 |
| Versi aturan | `GET`/`POST /programs/{id}/rule-versions`; executor `POINT_RULE_CHANGE` (jenis sudah ada) | PP-1, PP-2 |
| Produk program | `GET /accurate-items` dengan petunjuk nama sama, `GET /programs/{id}/eligible-products`, `POST …/eligible-products/changes`; executor `ELIGIBLE_PRODUCTS_CHANGE` | PP-5, PP-6 |
| Customer dikecualikan | `GET`/`POST /excluded-customers`, `POST …/{id}/end` | PP-7 |
| Pengajuan lewat tanggal | Job harian membatalkan pengajuan aturan dan program yang tanggal berlakunya sudah lewat (I3b-5) | PP-2 |
| Tahap 2 aktivasi | Endpoint baru untuk tombol "Aktifkan perhitungan poin" di A-02.7, lalu `points.evaluate_batch` untuk DO yang belum dihitung | I3b-3, I3a-16 |

### 3.2 Admin

| Layar | Rute | Isi |
|---|---|---|
| A-19 Aturan poin | `/poin/aturan` | Daftar versi, laci versi baru, detail versi, kosong |
| A-20 Produk program | `/poin/produk-program` | Pemilih database, daftar pilih item, pengajuan, periode berlaku, tab customer dikecualikan |
| A-21 Pengaturan poin | `/poin/pengaturan` | Kartu program berlaku, laci ubah, program draf dengan kesiapan |
| A-02.7 | `/accurate/database` | Daftar persiapan tahap 2 yang sekarang aktif: tombol langkah membuka A-20, tombol "Aktifkan perhitungan poin" |

### 3.3 Uji

| Lapis | Isi |
|---|---|
| Endpoint | Izin, data scope, validasi tanggal (paling cepat besok, konfigurasi pertama boleh mundur), kolom terkunci (`FIELD_LOCKED`), satu pengajuan terbuka |
| Mesin | Versi aturan baru tidak mengubah DO yang sudah dihitung; aturan umum dipakai untuk kategori kosong dan DO belum diklaim; produk dan pengecualian berperiode memakai konfigurasi pada tanggal DO |
| Alur lengkap | Database PT CONTOH BARU dari kosong sampai 312 DO terhitung, dijalankan di lingkungan lokal tanpa skrip data contoh |

---

## 4. Yang tidak termasuk I-3b

| Hal | Tahap |
|---|---|
| Layar Approval A-29, Audit log A-31, Konfigurasi sistem A-32 | Menunggu hi-fi (I3b-2) |
| A-14 Belum diklaim, klaim saat mapping, unmapping | I-4 |
| A-16 Validasi poin | Setelah OBD-04, hanya bila `MANUAL` dipilih |
| A-17 Ledger poin, A-18 Adjustment dan bonus umum | Butuh hi-fi |
| Ekspor A-13 | I-6 bersama laporan |
| Jeda perhitungan poin manual (`MANUAL`) | Belum ada di hi-fi; dibahas bila dibutuhkan |
| Pengingat kedaluwarsa ke member | I-6 (outbox) |

---

## 5. Hal yang perlu keputusan

| No | Usulan | Rekomendasi |
|---|---|---|
| I3b-1 | **Pembagian dan urutan:** I-3b1 Transaksi lebih dulu, lalu I-3b2 Program dan aktivasi, masing-masing dengan demo dan persetujuan | Ya. Transaksi membuat hasil mesin terlihat dan bisa diuji dengan program dari skrip data contoh. Alternatif: Program dulu, agar skrip contoh tidak dipakai lagi lebih cepat |
| I3b-2 | **Layar Approval (A-29) belum ada.** Semua aksi maker-checker baru (adjustment DO, abaikan DO berpoin, penautan retur, aturan, produk, program) hanya bisa disetujui lewat API | Selama I-3b1, demo menyetujui lewat API dengan skrip di `dev-local/`, seperti demo I-2. Hi-fi A-29 dikerjakan setelah I-3b1 disetujui, dan layarnya dibangun bersama I-3b2. Tanpa A-29, sistem belum bisa dipakai di produksi |
| I3b-3 | **Endpoint tahap 2 aktivasi:** `POST /admin/integrations/accurate/databases/{id}/points/start`, izin `accurate.databases:configure`, **tanpa** persetujuan kedua. Syarat: database aktif, ada program berlaku, produk program disetujui untuk database ini. Bila belum: 422 `NOT_READY` dengan langkah yang kurang. Hasil: status poin `RUNNING`, lalu `points.evaluate_batch` | Ya. Produk program dan program sudah melewati maker-checker; tombol ini hanya menyalakan hasilnya. Alternatif: persetujuan kedua dengan jenis `DATABASE_ACTIVATION` yang sudah ada |
| I3b-4 | **Skrip data contoh I3-2** tetap dipakai selama I-3b1, lalu tidak dipakai lagi setelah I-3b2 (program dibuat lewat layar). File tetap di `dev-local/`, tidak di-commit | Ya |
| I3b-5 | **Pengajuan yang lewat tanggal berlaku (PP-2)** dibatalkan oleh job harian dengan status `CANCELLED` yang sudah ada dan catatan "Lewat tanggal berlaku", tanpa status baru | Ya. Status approval tidak bertambah; layar Approval cukup menampilkan catatan |
| I3b-6 | **Ekspor A-13** tetap nonaktif sampai I-6 | Ya (sama dengan hi-fi) |
| I3b-7 | **`review_since` untuk data lama** diisi saat migrasi dari `last_evaluated_at` (DO) dan `synced_at` (retur) | Ya. Hanya mendekati, tetapi lebih baik daripada kosong. Data produksi belum ada |
| I3b-8 | **Kapan retur tanpa produk program ditutup otomatis (RV-4).** Hanya bila perhitungan poin database itu sudah `RUNNING`. Saat tahap 2 aktivasi dijalankan, retur tanpa referensi di database itu diperiksa ulang | Ya. Selama poin dijeda, produk program belum ada, sehingga semua retur akan tertutup padahal produk programnya bisa dipasang mundur (PP-5) |

---

## 6. Risiko

| Risiko | Dampak | Penanganan |
|---|---|---|
| A-29 belum ada | Fitur maker-checker tidak bisa dipakai pengguna nyata | I3b-2: hi-fi A-29 dijadwalkan sebelum I-3b2 selesai |
| Perubahan mesin (retur tertaut, abaikan DO) merusak hasil lama | Poin salah | Uji emas 21 skenario wajib tetap lulus; uji mutasi untuk aturan baru |
| Kolom program boleh kosong selama draf (0015) | Mesin membaca program tanpa keputusan bisnis | Mesin hanya membaca `ACTIVE` dan `ENDED` (sudah begitu di I-3a); CHECK menolak program berlaku dengan kolom kosong |
| Tahap 2 aktivasi menghitung ratusan DO sekaligus | Lonjakan job | `points.evaluate_batch` bertahap per halaman (sudah ada) |
| Ukuran I-3b1 | Demo terlambat | A-13 dan A-04 dibangun lebih dulu di dalam I-3b1, lalu A-15. Laporan progres bila ada yang tertahan |
| Field respons Accurate nyata berbeda (P-01) | Detail A-04 tidak lengkap di I-7 | Kolom yang tidak ada tampil "tidak tersedia", tidak ditebak |

---

## 7. Persetujuan

**Disetujui** Product Owner pada 24 November 2026 ("Setujui semua"): pembagian I-3b1 dan I-3b2 dengan urutan Transaksi lebih dulu, cakupan keduanya, dan I3b-1 sampai I3b-8 sesuai rekomendasi. I3b-3 (endpoint `points/start`) ditambahkan ke kontrak saat I-3b2. I3b-3, I3b-5, dan I3b-8 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:
1. Pembagian I-3b menjadi I-3b1 dan I-3b2 dengan urutan I3b-1.
2. Cakupan I-3b1 (§2) dan I-3b2 (§3), serta yang tidak termasuk (§4).
3. Butir I3b-1 sampai I3b-8. I3b-3 menambah endpoint baru ke kontrak; I3b-2 menjadwalkan hi-fi A-29.

## 8. Langkah berikutnya (setelah disetujui)

1. Mengerjakan I-3b1, lalu menyerahkan dokumen implementasi, demo, dan laporan.
2. Tidak memulai hi-fi A-29 atau I-3b2 sebelum I-3b1 disetujui, kecuali Anda meminta urutan lain.
