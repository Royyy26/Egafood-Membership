# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-3b1
## Transaksi: Monitoring DO (A-13), Detail DO (A-04), Perlu ditinjau (A-15)

**Tanggal:** 25 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 25 November 2026, termasuk I3b1-1 sampai I3b1-16

**Dasar:**
- Rencana I-3b ([29](29-rencana-i3b-layar-transaksi-program.md)) §2, disetujui 24 Nov 2026 termasuk I3b-1–I3b-8.
- Hi-fi A-13/A-15 ([27](27-phase-2-2-hifi-admin-monitoring-do-tinjau.md), [design](../design/hifi-admin-do-monitoring.html)), disetujui termasuk RV-1–RV-10.
- Hi-fi A-04 ([design](../design/hifi-admin-do.html)), disetujui 23 Nov 2026 termasuk RD-1–RD-6.
- Mesin poin I-3a ([26](26-implementasi-i3a-mesin-poin.md)).

**Lokasi kode:** `D:\Egafood-Membership`, cabang `i-1/fondasi`. Perubahan I-3b1 belum di-commit.

---

## 1. Ringkasan

I-3b1 membuat hasil mesin poin terlihat dan bisa ditindaklanjuti admin:

1. **Monitoring DO (A-13):** satu daftar DO dari semua database dalam cakupan admin, dengan status poin dari mesin.
2. **Detail DO (A-04):** perhitungan, pemeriksaan V1–V10, revisi, ledger, dokumen terkait, data mentah, dan audit. Aksinya: simulasi, sinkron ulang, proses ulang, adjustment, abaikan, dan kembalikan.
3. **Perlu ditinjau (A-15):** antrean DO `NEEDS_REVIEW` dan retur tanpa DO, dengan panel penyelesaian, penautan retur, dan badge sidebar.

Hasil pemeriksaan:

| Pemeriksaan | Hasil |
|---|---|
| Uji Go | Semua paket lulus, termasuk 14 uji baru I-3b1 |
| Uji SQL skema | 76 dari 76 lulus, termasuk 17 uji migrasi 0014 |
| Uji mutasi | 14 mutasi. 13 tertangkap; 1 setara (tidak bisa mengubah hasil) |
| Demo di browser | Semua aksi dicoba ujung ke ujung terhadap API lokal, lalu dibandingkan dengan hi-fi |

Satu bug nyata ditemukan uji dan sudah diperbaiki: perhitungan di Detail DO menjumlahkan baris yang bukan produk program (§5.1).

---

## 2. Yang dibangun

### 2.1 Backend

| Komponen | Isi |
|---|---|
| Migrasi `0014_review_queue.sql` | `review_since`, kolom abaikan DO, penyelesaian tinjauan, kolom tinjau dan `linked_delivery_order_id` retur, status retur `IGNORED`, jenis approval `DO_REVIEW_IGNORE` dan `RETURN_LINK`, indeks antrean. `review_since` baris lama diisi saat migrasi (I3b-7) |
| Paket `internal/transactions` (baru) | Daftar DO dengan `point_status`, `meta.counts`, dan pencarian semua tanggal (RV-1). Detail A-04. Simulasi, proses ulang, sinkron per DO, adjustment, abaikan dan kembalikan DO. Antrean `review-items`. Detail retur, kandidat DO, penautan, dan abaikan retur. Executor approval `DO_POINT_ADJUSTMENT`, `DO_REVIEW_IGNORE`, `RETURN_LINK` |
| `internal/integration/dosync.go` (baru) | Sinkron ulang satu DO (I3-6, RV-5): DO, faktur yang menunjuknya, dan retur tertaut diambil ulang. Retur yang tidak ada lagi di Accurate ditandai `deleted_in_source` |
| Sinkron retur | Upsert tidak menyentuh penautan admin. Bila Accurate kemudian menyebut DO sendiri, referensi Accurate dipakai dan penautan dicatat tidak berlaku (`sales_return.link_superseded`). Retur tanpa referensi dan tanpa produk program ditutup otomatis bila poin database `RUNNING` (RV-4, I3b-8) |
| Mesin | Retur dibaca dari `delivery_order_id` atau, bila kosong, `linked_delivery_order_id`. DO `IGNORED` dilewati |
| Kontrak | 9 operasi baru dan perluasan daftar/detail DO di `openapi.yaml`; skema baru `PointStatus`, `ReviewItem`, `AdminSalesReturn`, `ReturnLinkCandidate`, dan lainnya; checker baru di `permissions.yaml`; dokumen 19 §3.2, §4, §5.2 diperbarui |

### 2.2 Admin

| Layar | Rute | Isi |
|---|---|---|
| A-13 Monitoring DO | `/transaksi/do` | Tab status poin dengan angka dari backend; pencarian nomor DO/customer di semua tanggal (pintasan `/`); filter perusahaan, tanggal, kategori member, dan status lain; pesan nomor sama di beberapa perusahaan; pesan database yang poinnya dijeda; keadaan kosong. Ekspor nonaktif (I3b-6) |
| A-04 Detail DO | `/transaksi/do/[id]` | Header dan aksi; pesan sinkron terblokir, DO dihapus, diabaikan, dan pengajuan yang menunggu; tab Ringkasan, Revisi (dengan perbandingan isi revisi), Ledger, Dokumen terkait, Data mentah, dan Audit; dialog simulasi, adjustment, dan abaikan DO; layar di luar cakupan (A-04.11) |
| A-15 Perlu ditinjau | `/transaksi/perlu-ditinjau` | Tab per kelompok alasan; filter status dan perusahaan; panel DO (penyebab, dokumen, poin dibekukan, langkah penyelesaian, sinkron ulang, menu Proses ulang dan Abaikan DO); panel retur (kandidat DO dengan dampak, catatan, Ajukan penautan, Abaikan retur); keadaan kosong (A-15.5) |
| Sidebar | — | Badge Perlu ditinjau dari `meta.counts.ALL`, diperbarui setelah setiap aksi tinjauan |
| A-28 Log sinkron | `/accurate/log-sinkron` | Nomor DO di baris error membuka Monitoring DO dengan nomor dan perusahaan terisi |

### 2.3 Data demo lokal (tidak di-commit)

| File | Isi |
|---|---|
| `dev-local/seed-i3b1-kode-alasan.sql` | Tiga kode alasan adjustment contoh. Daftar nyata dikelola di Konfigurasi sistem (A-32) |
| `dev-local/setujui-pengajuan.py` | Menyetujui atau menolak pengajuan maker-checker lewat API sebagai Super Admin kedua, selama layar Approval belum ada (I3b-2). Tidak mencetak kata sandi atau token |
| `dev-local/seed-i3a-program-contoh.sql` | Tetap dipakai sampai I-3b2 (I3b-4) |

---

## 3. Cara kerja singkat

- **Status poin satu DO** dihitung backend dari status pemrosesan, state accrual, dan catatan mesin (`point_status`, `point_status_note`). Layar tidak menghitung ulang.
- **Aksi yang mengubah poin selalu lewat approver kedua:** adjustment, abaikan DO yang sudah punya poin, dan penautan retur. Abaikan DO tanpa poin dan abaikan retur langsung berlaku dengan alasan dan audit log.
- **Simulasi tidak memposting** (RD-6). Yang tercatat hanya audit `delivery_order.simulate`.
- **Data scope:** DO dan retur perusahaan lain dijawab 404, sama dengan dokumen yang tidak ada (RD-5).

---

## 4. Keputusan yang perlu persetujuan

| No | Keputusan | Alasan |
|---|---|---|
| I3b1-1 | **Adjustment hanya untuk poin siap ditukar.** DO yang poinnya masih tertunda, belum diklaim, atau ditahan ditolak 409 `POINTS_NOT_AVAILABLE`, dan tombolnya nonaktif dengan keterangan. Hi-fi A-04.4 memperlihatkan adjustment pada DO tertunda | Poin tertunda masih bisa berubah oleh mesin (faktur, retur, aktivasi). Adjustment di bucket tertunda akan bercampur dengan posting mesin saat poin aktif, padahal RD-3 memisahkan keduanya |
| I3b1-2 | **Adjustment manual tidak mengubah state accrual menjadi `ADJUSTED`.** Detail DO menampilkan "Termasuk adjustment manual" dan target mesin terpisah | `ADJUSTED` adalah hasil mesin. Dengan RD-3, adjustment manual dicatat di ledger dengan sumber `MANUAL_ADJUSTMENT` saja |
| I3b1-3 | **Kebijakan kode error.** Keadaan yang menolak aksi memakai 409 `STATE_CONFLICT` dengan `details.reason` (`DO_IGNORED`, `POINTS_PAUSED`, `SYNC_FAILING`, `DATABASE_NOT_ACTIVE`, `NO_MEMBER`, `POINTS_NOT_AVAILABLE`, `DO_NOT_IGNORED`, `RETURN_NOT_IN_REVIEW`). Dua kode baru: `DO_NOT_IN_REVIEW` (409) dan `INSUFFICIENT_BALANCE` (422, `details.available_points`) | Enum kode error tidak membengkak untuk setiap keadaan. Kedua kode baru dipakai di lebih dari satu tempat dan butuh penanganan khusus di layar |
| I3b1-4 | **Tambahan di luar dokumen 27:** `GET …/revisions/{n}/payload`, `GET /admin/sales-returns/{id}`, field `point_status_note`, alasan `DO_IGNORED` | Data mentah per revisi (A-04.5) dan panel retur (A-15.2) membutuhkannya. Setiap pembukaan payload tercatat di audit log |
| I3b1-5 | **Dua kolom tambahan di `delivery_orders`:** `review_resolved_at` dan `review_resolved_reason` | Filter Status: Selesai di A-15 butuh waktu dan cara penyelesaian. Tanpa kolom ini, DO yang selesai sendiri tidak bisa ditampilkan |
| I3b1-6 | **Target poin per revisi tidak disimpan.** Tab Revisi menampilkan perubahan isi, dan entri poin ada di tab Ledger | Mesin menghitung target dari revisi aktif dan hanya memposting selisihnya (TD-07). Menyimpan target lama per revisi berarti menyimpan angka yang tidak pernah dipakai |
| I3b1-7 | **Sinkron per DO menandai retur yang dihapus, bukan DO yang dihapus.** Bila DO sendiri tidak ditemukan, error sinkron dicatat dan penghapusan DO diserahkan ke rekonsiliasi yang sudah ada | Rekonsiliasi DO sudah teruji dan mencatat jejak. Dua jalur penghapusan DO berisiko saling bertentangan |
| I3b1-8 | **Satu sinkron per DO mengunci entitas DO, faktur, dan retur database itu** selama berjalan | Mencegah sinkron terjadwal menulis dokumen yang sama bersamaan. Sinkron terjadwal database itu menunggu beberapa detik |
| I3b1-9 | **`review-items` memakai `page`/`page_size`**, bukan cursor | Antrean menggabungkan dua tabel dan butuh `meta.counts` per tab. Jumlah kasus terbuka diperkirakan kecil |
| I3b1-10 | **Executor mencatat pembuat pengajuan sebagai `reviewed_by` / `ignored_by`.** Approver tercatat di approval | Yang memutuskan isi (DO mana, alasannya) adalah pembuat pengajuan. Approver hanya menyetujui |
| I3b1-11 | **DO yang dikembalikan berstatus Belum dihitung** sampai mesin mengevaluasinya lagi (biasanya beberapa detik) | Status lama tidak boleh ditampilkan seolah masih berlaku |
| I3b1-12 | **`EngineIssue` tanpa `item_id`.** Masalah ditunjuk dengan nomor baris | Kontrak tidak mengizinkan ID integer internal di respons |
| I3b1-13 | **Header A-04 tanpa ID internal Accurate.** Kartu Identitas menampilkan status DO, revisi aktif, waktu evaluasi, dan waktu sinkron | ID internal Accurate tidak ada di kontrak, dan admin tidak memakainya |
| I3b1-14 | **Tautan dari A-28 membuka pencarian di Monitoring DO** (nomor dan perusahaan), bukan Detail DO langsung | Error sinkron hanya membawa nomor dan database. Nomor DO tidak unik antarperusahaan |
| I3b1-15 | **Panel A-15.4 menampilkan nomor dan tanggal retur atas DO, tanpa qty per retur.** Qty total yang melebihi DO tetap disebut di pesan masalah | Dokumen terkait di kontrak tidak membawa qty retur. Qty tidak dikarang di layar |
| I3b1-16 | **Nama member belum menjadi tautan** di A-13, A-04, dan A-15 | Halaman member dibangun di I-4 |

---

## 5. Pemeriksaan

### 5.1 Uji otomatis

| Pemeriksaan | Hasil |
|---|---|
| `go build`, `go vet`, `gofmt` | Bersih |
| `go test ./...` (cluster uji port 55432) | Semua paket lulus |
| Uji `internal/transactions` | 7 uji: daftar, detail, dan data scope; simulasi, proses ulang, dan sinkron per DO; adjustment dengan maker-checker, RD-4, dan `INSUFFICIENT_BALANCE`; abaikan dan kembalikan DO (langsung dan lewat approval); antrean dan penautan retur; aturan kandidat DO; perhitungan hanya baris produk program |
| Uji `internal/integration` | 3 uji: penautan bertahan setelah retur disinkron ulang; retur tanpa produk program ditutup otomatis; sinkron per DO menandai retur yang dihapus |
| Uji `internal/points` (baru di I-3b1) | 4 uji: retur yang ditautkan admin menghitung ulang DO; simulasi tidak memposting; adjustment manual terpisah dari counter mesin (RD-3); DO yang diabaikan tidak dievaluasi |
| Uji emas mesin | 21 dari 21 tetap lulus |
| Uji SQL skema (`scripts/run_sql_tests.sh`, DB baru) | 76 dari 76 lulus (smoke 22, 0011 14, 0012 14, 0013 9, 0014 17) |
| `validate_openapi.py` | 13 dari 13 lulus (109 path, 113 operasi) |
| `check_hardcode.py` | 0 temuan |
| Admin: `tsc --noEmit`, `check:design` | Bersih |

**Bug yang ditemukan:** perhitungan di Detail DO (`calcOf`) menjumlahkan semua baris DO, termasuk produk yang bukan program. Angka poin tidak terpengaruh karena mesin menghitung sendiri, tetapi rincian di layar salah. Sudah diperbaiki dan dijaga `TestCalculationOnlyProgramLines`.

### 5.2 Uji mutasi

Setiap mutasi dimasukkan satu per satu ke kode I-3b1, uji dijalankan, lalu kode dikembalikan.

| Mutasi | Tertangkap oleh |
|---|---|
| B1 Kandidat: DO setelah tanggal retur ikut | TestReviewQueueAndReturnLink |
| B2 Kandidat: DO yang diabaikan ikut | TestLinkCandidateRules |
| B3 Kandidat: sisa qty tidak dikurangi retur lain | TestLinkCandidateRules |
| B4 Kandidat: DO database lain lolos | Setara, lihat di bawah |
| B5 Abaikan DO berpoin tanpa approval | TestIgnoreAndRestoreDO |
| B6 Abaikan DO yang tidak sedang ditinjau | TestIgnoreAndRestoreDO |
| B7 Saldo tidak dicek saat adjustment diajukan | TestAdjustmentMakerChecker |
| B8 Adjustment boleh pada DO yang ditinjau (RD-4) | TestAdjustmentMakerChecker |
| B9 Adjustment boleh pada poin yang belum siap ditukar | TestAdjustmentMakerChecker |
| B10 DO database lain terlihat (RD-5) | TestListDetailAndScope, TestSimulateReprocessSync, TestAdjustmentMakerChecker |
| B11 Pencarian tetap dibatasi tanggal (RV-1) | TestListDetailAndScope |
| B12 Sinkron menimpa keputusan admin atas retur | TestReturnLinkSurvivesResync, TestReturnWithoutProgramItemAutoCloses |
| B13 Retur tanpa produk program tidak ditutup | TestReturnWithoutProgramItemAutoCloses |
| B14 Mesin tidak membaca retur yang ditautkan admin | TestLinkedReturnRecalculates |

Putaran pertama menangkap 9 dari 14. B2, B3, B6, dan B9 adalah celah uji, bukan bug; keempatnya ditutup dengan `TestLinkCandidateRules` dan kasus tambahan, lalu tertangkap di putaran kedua. **B4 setara:** query kandidat sudah menyaring database yang sama, sehingga pemeriksaan database di kode adalah penjaga kedua dan menghapusnya tidak mengubah hasil.

### 5.3 Demo lokal (API 18080 + worker, DB `egafood_ui`, data fixture)

| Langkah | Hasil |
|---|---|
| A-13 | 5 DO dari data I-3a, angka tab sesuai backend, badge Perlu ditinjau 2 |
| A-04 DO-2026-01232 | Rincian 3.825.000 − 45.698,92 = 3.779.301,08 × 10% = 377.930 poin; 10 dari 10 pemeriksaan lolos; perbandingan revisi 1 dan 2 menampilkan perubahan status |
| Simulasi | Selisih 0, "Ledger sudah sesuai", satu entri audit |
| Adjustment −5.000 | Pengajuan tercatat dan tombol terkunci. Setelah disetujui lewat skrip, ledger berisi entri `ADJUSTMENT` −5.000 terpisah dari posting mesin; selisih target − ledger mesin tetap 0 |
| Penautan SR-2026-01002 ke DO-2026-01233 | Pratinjau target 142.500 → 128.250. Setelah disetujui: retur `REVIEWED`, target DO menjadi 128.250, retur hilang dari antrean dan muncul di filter Selesai |
| Abaikan DO-2026-00244 (tanpa poin) | Langsung berlaku, antrean kosong (A-15.5), badge hilang, DO muncul di filter Diabaikan |
| Kembalikan DO-2026-00244 | Mesin mengevaluasi ulang; DO kembali ke Perlu ditinjau |
| DO di luar cakupan | Layar A-04.11 dengan kode `OUT_OF_SCOPE` |
| Tautan dari A-28 | Membuka Monitoring DO dengan nomor dan perusahaan terisi |

Perbaikan dari pemeriksaan di browser: perbandingan revisi kini per field (sebelumnya hanya membandingkan pembungkus payload); angka utama Status poin memakai poin efektif setelah adjustment; baris DO yang belum dihitung tidak lagi disebut "Bukan produk program"; Sinkron ulang disembunyikan pada DO yang diabaikan; teks dampak penautan memakai target sebelum dan sesudah; simulasi hanya dikirim sekali per dialog.

Cara mengulang demo: jalankan `psql … -f dev-local/seed-i3b1-kode-alasan.sql`, lakukan aksi di layar, lalu `python dev-local/setujui-pengajuan.py setujui`.

---

## 6. Risiko dan batasan

| Risiko | Penanganan |
|---|---|
| Layar Approval (A-29) belum ada, jadi adjustment, abaikan DO berpoin, dan penautan retur hanya bisa disetujui lewat API | I3b-2: hi-fi A-29 dikerjakan setelah I-3b1 disetujui, layarnya bersama I-3b2. Sistem belum siap produksi tanpa A-29 |
| Tabel kode alasan kosong di database baru, sehingga dialog adjustment tidak bisa dikirim | Dialog memberi tahu "Belum ada kode alasan di Konfigurasi sistem". Daftar diisi lewat A-32; data contoh hanya di `dev-local/` |
| Membuka tab Revisi mencatat dua entri "Data mentah dibuka" di audit log | Memang membaca payload. Bisa diubah menjadi perbandingan atas permintaan bila audit terasa ramai |
| Mode pengembangan React menjalankan efek dua kali, sehingga sebagian permintaan baca tercatat ganda di audit saat demo | Tidak terjadi di build produksi. Simulasi sudah dijaga agar hanya terkirim sekali |
| Status dan field Accurate asli belum dicoba | Sama dengan I-3a: nilai yang tidak dikenal masuk Perlu ditinjau, tidak ditebak |

---

## 7. Yang tidak termasuk I-3b1

- I-3b2: layar Program poin (A-19–A-21), tahap 2 aktivasi (A-02.7, I3b-3), migrasi 0015.
- Hi-fi dan layar Approval (A-29), Audit log (A-31), Konfigurasi sistem (A-32).
- Ekspor A-13 (I-6). Tautan ke halaman member dan klaim UNCLAIMED (I-4).

---

## 8. Persetujuan

**Disetujui** Product Owner pada 25 November 2026 ("Setujui semua"): hasil I-3b1 dan keputusan I3b1-1 sampai I3b1-16 sesuai rekomendasi. I3b1-1 dan I3b1-2 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:

1. Hasil I-3b1 (§2, §5): layar A-13, A-04, A-15, tautan dari A-28, dan backend pendukungnya.
2. Keputusan I3b1-1 sampai I3b1-16 (§4). I3b1-1 dan I3b1-2 mengubah perilaku dibanding hi-fi A-04.4 dan perlu dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md) bila disetujui.

---

## 9. Langkah berikutnya (setelah disetujui)

1. Hi-fi A-29 Approval (I3b-2).
2. I-3b2 Program dan tahap 2 aktivasi, sesuai dokumen 29 §3.
