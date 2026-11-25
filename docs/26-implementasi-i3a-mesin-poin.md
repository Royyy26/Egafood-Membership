# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-3a
## Mesin poin (backend): evaluasi DO, ledger, saldo, lot, dan job

**Tanggal:** 24 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 24 November 2026, termasuk I3a-1 sampai I3a-16

**Dasar:**
- Rencana I-3 ([25](25-rencana-i3-mesin-poin.md)), disetujui 24 Nov 2026 termasuk I3-1–I3-8.
- Rancangan mesin poin ([20](20-phase-3-4-mesin-poin-sinkron-job.md)), disetujui 23 Nov 2026 termasuk MP-1–MP-10, beserta `docs/20-mesin-poin/model_acuan.py` dan 21 skenario `skenario.yaml`.
- Implementasi I-2 ([22](22-implementasi-i2-integrasi.md)) dan A-26–A-28 ([24](24-implementasi-a26-a28-log-sinkron.md)).

**Lokasi kode:** `D:\Egafood-Membership`, cabang `i-1/fondasi`. Perubahan I-3a belum di-commit.

---

## 1. Ringkasan

I-3a membangun mesin poin di backend tanpa layar baru (I3-1). Setiap DO dievaluasi dalam satu transaksi:

1. Validasi V1–V10.
2. Perhitungan nilai eligible.
3. Penentuan pemilik dan state.
4. Posting selisih target ke ledger.
5. Pembaruan saldo dan lot.

Evaluasi dipicu oleh sinkron DO, faktur, retur, dan penghapusan DO, lalu dijalankan oleh worker River.

Hasilnya diperiksa dengan tiga cara:
- 21 skenario emas `skenario.yaml` dijalankan langsung terhadap ledger PostgreSQL. Semuanya lulus.
- 9 mutasi sengaja dimasukkan ke mesin. Semuanya tertangkap uji.
- Demo lokal dengan data fixture: 5 DO dievaluasi ujung-ke-ujung, dan 10 evaluasi ulang tidak menambah satu baris ledger pun.

Tidak ada angka bisnis, nama perusahaan, atau jumlah database di kode maupun migrasi. Persentase, masa tunggu, dan jendela klaim hanya dibaca dari tabel program. Di lingkungan lokal, tabel itu diisi skrip data contoh di `dev-local/` (I3-2). I-3a tidak menambah migrasi atau endpoint.

Ada 16 keputusan teknis yang perlu persetujuan (§4). Sebagian besar mengisi celah yang tidak diatur dokumen 20. Dua di antaranya perbaikan yang ditemukan saat uji, yaitu I3a-2 dan I3a-15.

---

## 2. Yang dibangun

### 2.1 Paket `backend/internal/points` (baru)

| Berkas | Isi |
|---|---|
| `calc.go` | Perhitungan nilai eligible (dokumen 20 §3.3). Memakai bilangan rasional tepat (`math/big.Rat`) dan pembulatan *half-up* 2 desimal (MP-4). Diskon header dialokasikan proporsional ke baris produk program; sisa pembulatan masuk ke baris neto terbesar. Retur dicocokkan per item dengan sisa qty yang dibawa antarretur. Target poin = floor(nilai × persentase / 100) |
| `evaluate.go` | `Evaluate(doID)`: kunci advisory per DO, validasi V1–V10, pemilihan program dan versi aturan, penentuan pemilik, serta hasil evaluasi di `delivery_orders.last_evaluation` (JSON versi 1, dipakai A-04 di I-3b). `evaluateTx` punya mode *dry run* untuk simulasi A-04.3 (belum diekspos) |
| `decide.go` | Penentuan state: UNCLAIMED, PENDING, ON_HOLD, AVAILABLE, ADJUSTED, REVERSED, EXPIRED_UNCLAIMED. Juga basis aktivasi (INVOICE_ISSUED, INVOICE_PAID, MANUAL), masa tunggu, pergantian pemilik, dan penyimpanan hasil |
| `ledger.go` | Posting *target-state* (§4.2): hanya selisih target dengan yang sudah diposting yang ditulis. Kunci idempoten `ACCRUAL:{accrual}:E{n}:{seq}`. Lot FIFO dan konsumsi lot. Pengurangan siap ditukar mengikuti §4.3: lot sendiri, lalu serap poin hangus, lalu utang, lalu pelunasan. Penambahan mengikuti §4.4: hapus utang sendiri, lalu kembalikan bagian hangus, lalu lot baru, lalu pelunasan. Pelunasan utang FIFO lintas accrual. Counter accrual dan saldo disegarkan dalam transaksi yang sama |
| `maint.go` | Kedaluwarsa lot (`EXPIRY:{lot}`, sekali saja), UNCLAIMED yang lewat tenggat, daftar DO yang masa tunggunya selesai, dan rekonsiliasi saldo empat pemeriksaan (§4.7) |
| `jobs.go` | Enam job (tabel di bawah) dan `Enqueue` dalam transaksi pemanggil |
| `service.go` | Layanan, jam (bisa diganti di uji), tenggat klaim |

| Job | Jadwal / pemicu | Catatan |
|---|---|---|
| `points.evaluate_do` | Sinkron DO, faktur, retur, hapus DO; sweep aktivasi; batch | Maks. 5 percobaan. Percobaan habis → DO masuk Perlu ditinjau (`EVALUATION_FAILED`) |
| `points.evaluate_batch` | Saat jeda dibuka atau database aktif kembali (I3a-16) | Mode `UNEVALUATED` / `ON_HOLD`, 500 DO per halaman, unik per (database, mode) |
| `points.activation_sweep` | Setiap 15 menit | Mengantrekan DO PENDING yang masa tunggunya selesai |
| `points.expire_lots` | Harian | Tidak melakukan apa pun bila semua program `NONE` |
| `unclaimed.expire` | Harian | UNCLAIMED lewat tenggat → EXPIRED_UNCLAIMED, tanpa ledger |
| `balance.reconcile` | Harian | Hanya mencatat peringatan (I3a-11) |

Job `mapping.reassign` dibangun di I-4 dan `points.expiry_reminder` di I-6, sesuai dokumen 25 §3.

### 2.2 Perubahan pada kode I-2

| Berkas | Perubahan |
|---|---|
| `integration/sync.go` | `queueEvaluation`: DO yang berubah (revisi baru, faktur atau retur yang menunjuknya, DO terhapus) ditandai belum dievaluasi. Evaluasinya diantrekan dalam transaksi yang sama bila poin database itu `RUNNING`. Untuk faktur dan retur, DO lama dan DO baru sama-sama diantrekan. Kasusnya: faktur atau retur yang dipindah ke DO lain |
| `integration/sync.go`, `logs.go` | **I3-8:** dokumen yang berhasil disimpan menutup error terbukanya sendiri (`RESOLVED`, tanpa admin). Coba ulang yang berhasil tetap mencatat admin peminta |
| `integration/approvals.go` | Penonaktifan database juga mengosongkan `activation_eligible_since` (I3a-14) |
| `integration/service.go` | Antarmuka `Evaluator` agar paket integrasi tidak bergantung langsung pada paket poin |
| `cmd/membership/main.go` | Mesin poin dipasang di proses API (hanya memasukkan job) dan worker (menjalankan job dan jadwal berkala) |
| `testdata/fixtures/demo.json` | Status DO dan approval diganti ke enum terverifikasi (I3a-15) |

### 2.3 Data contoh lokal (I3-2, tidak di-commit)

`dev-local/seed-i3a-program-contoh.sql` hanya untuk DB `egafood_ui` di cluster uji. Isinya:
- Program `CONTOH_LOKAL`: 10% dari skenario emas, basis `INVOICE_ISSUED`, tanpa masa tunggu dan kedaluwarsa, jendela klaim 90 hari.
- Produk program: item berawalan "Maizenaku".
- Dua member contoh yang dipetakan ke dua customer pertama.
- Status poin database contoh diubah ke `RUNNING`.

Database dipilih lewat parameter alias, bukan ID tetap.

---

## 3. Cara kerja singkat

1. **Kunci.** Urutan kunci: advisory per DO, lalu saldo member (urut id), lalu accrual (§4.6). Dua evaluasi paralel atas DO yang sama berjalan bergantian, dan yang kedua tidak menulis apa pun.
2. **Validasi.** Semua V1–V10 dijalankan dan disimpan. Pemeriksaan yang membuat target 0 (V2, V3, V4, V5, V7) mendahului pemeriksaan yang meminta tinjauan (I3a-1). Perlu ditinjau membekukan accrual: tidak ada posting sampai masalahnya selesai.
3. **Target dan state.** Target dihitung dari revisi terbaru dikurangi retur. State ditentukan dari pemilik (mapping LINKED dan akun VERIFIED), basis aktivasi, masa tunggu, dan status database.
4. **Posting.** Selisih (target, state) dengan counter accrual diposting ke bucket PENDING, AVAILABLE, atau DEBT. Bila tidak ada selisih, tidak ada baris ledger dan nomor evaluasi tidak bertambah.
5. **Simpan.** Kolom hasil hitung baris DO, `processing_status`, `review_reason`, dan `last_evaluation` diperbarui.

---

## 4. Keputusan yang perlu persetujuan

| No | Keputusan | Alasan |
|---|---|---|
| I3a-1 | **Target 0 mendahului Perlu ditinjau.** Bila DO ditolak V2, V3, V4, V5, atau V7 sekaligus punya masalah tinjauan (mis. data tidak lengkap), hasilnya REVERSED/target 0, bukan Perlu ditinjau | DO yang memang tidak berhak poin tidak perlu memenuhi antrean tinjauan. Poin yang sempat diposting langsung dibalik |
| I3a-2 | **Dua perbaikan retur di luar model acuan.** (a) Retur produk bukan program tidak dianggap melebihi DO dan nilainya 0. (b) Beberapa retur atas baris yang sama memakai sisa qty baris; bila totalnya melebihi qty DO → Perlu ditinjau `RETURN_EXCEEDS_DO` | `model_acuan.py` hanya memodelkan satu retur atas produk program. Tanpa (a), retur produk lain memicu tinjauan palsu. Tanpa (b), dua retur bisa mengurangi melebihi qty DO |
| I3a-3 | **`inclusive_tax` kosong pada DO berproduk program → Perlu ditinjau** (`INCOMPLETE_DATA`), tidak ditebak | Pajak termasuk atau tidak mengubah nilai neto. Nilainya tidak ditebak (dokumen 20 §2) |
| I3a-4 | **Arti counter seumur hidup.** `lifetime_earned` = penambahan siap ditukar dan penghapusan utang. `lifetime_reversed` = pengurangan siap ditukar dan pencatatan utang. Pelunasan utang tidak masuk keduanya. `lifetime_expired` = kedaluwarsa | Dokumen 20 tidak merinci. Pelunasan hanya memindahkan poin antarbucket, jadi bila dihitung angka seumur hidup jadi ganda |
| I3a-5 | **Program berstatus ENDED tetap dihitung** untuk DO bertanggal di dalam periodenya. Tanggal `effective_to` inklusif | DO lama yang direvisi setelah program berakhir tetap dihitung dengan aturan periodenya |
| I3a-6 | **Dua alasan tinjauan baru.** `RULE_MISSING`: tidak ada versi aturan pada tanggal DO. `PROGRAM_CHANGED`: tanggal DO bergeser ke program lain padahal accrual sudah ada | Keduanya tidak boleh ditebak. Pindah program butuh keputusan manusia |
| I3a-7 | **Evaluasi tidak pernah mengklaim UNCLAIMED.** Accrual UNCLAIMED tetap UNCLAIMED walau mapping kemudian dibuat. Klaimnya lewat alur klaim (I-4). Bila mapping dicabut, pemilik lama dipertahankan sampai `mapping.reassign` (I-4) | Klaim punya aturan sendiri (tenggat, Contoh 5) dan jejak audit. Tanpa aturan ini, evaluasi bisa memindahkan poin tanpa jejak |
| I3a-8 | **Versi aturan dipilih ulang hanya bila tanggal DO berubah.** Revisi lain memakai versi yang tersimpan di accrual | Perubahan persentase tidak berlaku surut ke DO lama yang direvisi (dokumen 20 §3.4) |
| I3a-9 | **`points.evaluate_do` tanpa kunci unik River** | Kunci unik juga menolak job baru selama job lama berjalan, sehingga revisi yang datang di tengah evaluasi bisa terlewat. Evaluasi ganda aman karena *target-state* dan kunci per DO |
| I3a-10 | **Percobaan habis → `NEEDS_REVIEW` alasan `EVALUATION_FAILED`.** Accrual tidak diubah | Kegagalan teknis yang berulang harus terlihat di antrean tinjauan, bukan hanya di log |
| I3a-11 | **Rekonsiliasi saldo hanya mencatat peringatan** di log, tanpa perbaikan otomatis | Saluran notifikasi ke Finance/Super Admin dibangun di I-6 (outbox). Perbaikan otomatis berisiko menutupi bug |
| I3a-12 | **Tanggal (tenggat klaim, "hari ini") memakai zona waktu server**, sama seperti I-2 | Konsisten dengan sinkron. Zona waktu bisnis bisa dijadikan konfigurasi bila server tidak di WIB |
| I3a-13 | **DO berstatus IGNORED dilewati** tanpa evaluasi | Status ini diberikan admin. Evaluasi tidak boleh membatalkannya |
| I3a-14 | **Penonaktifan database mengosongkan `activation_eligible_since`.** Masa tunggu dihitung ulang setelah database aktif kembali | Selama ON_HOLD poin tidak boleh "matang" diam-diam |
| I3a-15 | **Fixture memakai enum status terverifikasi** (`INVOICED`, `SENT`, `APPROVED`) menggantikan teks tampilan ("Terproses", "Menunggu diproses", "Disetujui") | Dokumen 01 (enum VERIFIED) dan 20 §3.6 memakai enum. Dengan teks tampilan, tidak ada DO fixture yang bisa memenuhi basis `INVOICE_ISSUED`. Hanya data uji yang berubah |
| I3a-16 | **Pemicu `points.evaluate_batch` dipasang bersama tahap 2 aktivasi database** (produk program dan tanggal mulai, A-02.7). I-3a hanya menyediakan job dan halamannya | Di I-2, aktivasi ulang tetap membuat poin `PAUSED`. Satu-satunya jalan ke `RUNNING` adalah tahap 2, yang belum ada layarnya |

---

## 5. Pemeriksaan

### 5.1 Uji otomatis

| Pemeriksaan | Hasil |
|---|---|
| `go build`, `go vet`, `gofmt` | Bersih |
| `go test ./...` (cluster uji port 55432) | Semua paket lulus |
| Skenario emas `TestGoldenScenarios` | 21 dari 21 lulus terhadap PostgreSQL, termasuk saldo dan invariant setiap langkah |
| Uji mesin `internal/points` | 10 uji ujung-ke-ujung, mencakup: Contoh 2/3 dengan retur; Perlu ditinjau yang membekukan; target 0; UNCLAIMED dan tenggat; INVOICE_PAID dengan masa tunggu; aktivasi menunggu akun dan mapping; customer berganti; jeda dan penonaktifan; kedaluwarsa (EC-R8 dan retur yang dibatalkan setelah hangus); 8 evaluasi paralel |
| Uji hitung | Retur di luar model acuan, `inclusive_tax` kosong, pembulatan half-up |
| Uji integrasi I3-8 | Error tertutup sendiri setelah dokumen diperbaiki; Coba ulang yang berhasil mencatat admin |
| Uji SQL skema (`scripts/run_sql_tests.sh`, DB baru) | 59 dari 59 lulus |
| `validate_openapi.py` | 13 dari 13 lulus (kontrak tidak berubah) |
| `check_hardcode.py` | 0 temuan |

### 5.2 Uji mutasi

Setiap mutasi dimasukkan satu per satu, uji dijalankan, lalu kode dikembalikan.

| Mutasi | Tertangkap oleh |
|---|---|
| M1 Poin hangus tidak diserap (retur setelah kedaluwarsa jadi utang) | SC-12, TestExpireLots |
| M2 Utang sendiri tidak dihapus saat target naik | SC-06, SC-14 |
| M3 Utang tidak dilunasi dari poin baru | SC-04, SC-05, SC-21 |
| M4 Bagian hangus tidak dikembalikan saat retur dibatalkan | TestExpireLots |
| M5 Pembulatan dipotong, bukan half-up | SC-02, SC-03, TestMoneyHalfUp, uji Contoh 2/3 |
| M6 Sisa alokasi diskon header dibuang | SC-20 |
| M7 Poin dibulatkan ke atas, bukan floor | SC-02, SC-20, uji Contoh 2/3 |
| M8 Counter accrual lain tidak disegarkan setelah pelunasan | SC-04, SC-05 |
| M9 DO DRAFT tidak ditolak | TestEvaluateZeroAndUnsupported |

M4 awalnya lolos. Ini celah uji, bukan bug, dan ditutup dengan uji retur dibatalkan setelah hangus. M8 adalah bug nyata yang ditemukan skenario emas saat pembangunan dan sudah diperbaiki.

### 5.3 Demo lokal (API 18080 + worker, DB `egafood_ui`, data fixture)

Langkah demo: skrip data contoh dijalankan, lalu sinkron ulang 1–24 Nov diajukan dan disetujui admin kedua (maker-checker). Worker kemudian menjalankan 5 evaluasi:

| DO | Hasil | Penjelasan |
|---|---|---|
| DO-2026-00231 | AVAILABLE, 114.000 poin (Member Contoh A) | 10 × 150.000 diskon 5% = 1.425.000; retur SR-2026-01001 = 285.000; 1.140.000 × 10% |
| DO-2026-01232 | AVAILABLE, 377.930 poin (Member Contoh B) | Dua produk program; produk lain tidak dihitung |
| DO-2026-01233, DO-2026-01234 | UNCLAIMED, 142.500 poin masing-masing | Customer belum terhubung ke member; tenggat 90 hari dari tanggal DO |
| DO-2026-00244 | Perlu ditinjau, `INCOMPLETE_DATA` | Harga satuan dan status pajak kosong di fixture |

Kemudian 10 evaluasi ulang dimasukkan, dua per DO. Semuanya selesai, ledger tetap 2 baris, dan saldo tidak berubah.

Cara mengulang demo: jalankan `psql … -v db_alias='<alias database contoh>' -f dev-local/seed-i3a-program-contoh.sql`, lalu ajukan dan setujui sinkron ulang rentang tanggal di Detail database.

---

## 6. Risiko dan batasan

| Risiko | Penanganan |
|---|---|
| Semua database nyata masih `PAUSED`, jadi mesin baru berjalan di uji dan lokal | Sesuai TD-25. Poin mulai dihitung setelah tahap 2 aktivasi (I3a-16) |
| Nilai status DO, `inclusive_tax`, dan field faktur dari Accurate asli belum dicoba di POC | Mesin hanya memakai enum terverifikasi. Nilai yang tidak dikenal atau kosong masuk Perlu ditinjau, tidak ditebak |
| OBD-04/05 (basis aktivasi dan sumber nilai final) belum diputuskan | Basis dan sumber nilai dibaca dari program. `SALES_INVOICE` masuk Perlu ditinjau (I3-3) |
| Rekonsiliasi hanya mencatat log | Notifikasi dibangun di I-6 (I3a-11) |
| Antrean Perlu ditinjau dan A-04 belum ada di UI | Dibangun di I-3b. Hasil evaluasi sudah tersimpan di `last_evaluation` |
| Kunci advisory memakai `mod(id, 2³¹−1)`, sehingga dua DO bisa berbagi kunci | Hanya membuat keduanya berjalan bergantian, tidak salah hitung |

---

## 7. Yang tidak termasuk I-3a

- Layar A-04, antrean Perlu ditinjau, dan endpoint `POST /admin/delivery-orders/{id}/sync` (I3-6): I-3b.
- Hi-fi A-13 dan A-15: I-3c.
- Adjustment manual dan I3-7 (`INSUFFICIENT_BALANCE`): bersama layar adjustment.
- Klaim UNCLAIMED, `mapping.reassign`: I-4. Penukaran: I-5. Notifikasi dan pengingat kedaluwarsa: I-6.

---

## 8. Persetujuan

**Disetujui** Product Owner pada 24 November 2026 ("Setujui semua"): hasil I-3a dan keputusan I3a-1 sampai I3a-16 sesuai rekomendasi. Aturan yang mengubah perilaku poin dicatat di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:

1. Hasil I-3a (§2, §5).
2. Keputusan I3a-1 sampai I3a-16 (§4).

## 9. Langkah berikutnya (setelah disetujui)

Sesuai I3-1: hi-fi I-3c (A-13 dan A-15) lebih dulu, lalu I-3b (A-04 dan antrean Perlu ditinjau), lalu layar I-3c.
