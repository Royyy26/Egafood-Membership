# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-3b2
## Program poin (A-19, A-20, A-21), Approval (A-29), dan tahap 2 aktivasi (A-02.7)

**Tanggal:** 25 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 25 November 2026, termasuk I3b2-1 sampai I3b2-15

**Dasar:**
- Rencana I-3b ([29](29-rencana-i3b-layar-transaksi-program.md)) §3, disetujui 24 Nov 2026 termasuk I3b-1–I3b-8.
- Hi-fi A-19–A-21 ([28](28-phase-2-2-hifi-admin-program-poin.md), [design](../design/hifi-admin-program-poin.html)), disetujui termasuk PP-1–PP-12.
- Hi-fi A-29 ([31](31-phase-2-2-hifi-admin-approval.md), [design](../design/hifi-admin-approval.html)), disetujui 25 Nov 2026 termasuk AP-1–AP-12.
- Hi-fi A-02.7 ([15](15-phase-2-2-hifi-admin-database.md)).
- I-3b1 ([30](30-implementasi-i3b1-transaksi.md)), disetujui 25 Nov 2026.

**Lokasi kode:** `D:\Egafood-Membership`, cabang `i-1/fondasi`. Perubahan I-3b1 dan I-3b2 belum di-commit.

---

## 1. Ringkasan

I-3b2 membuat program poin bisa disiapkan dan dinyalakan dari layar, tanpa skrip data contoh:

1. **Pengaturan poin (A-21):** program draf tanpa nilai bawaan, kesiapan program, pengajuan "berlakukan program", kartu program berlaku dengan kolom terkunci, dan laci ubah lewat pengajuan.
2. **Aturan poin (A-19):** daftar versi, versi pertama draf, versi baru lewat pengajuan, detail versi, contoh hitungan.
3. **Produk program (A-20):** pemilih item per database dengan petunjuk nama sama, pengajuan perubahan berperiode, customer dikecualikan, riwayat pengajuan.
4. **Approval (A-29):** kotak masuk maker-checker dengan tiga tab, perbandingan, dampak, jejak, setujui, tolak, batalkan, dan badge sidebar.
5. **Tahap 2 aktivasi (A-02.7):** daftar persiapan di panel database dan tombol "Aktifkan perhitungan poin".

Hasil pemeriksaan:

| Pemeriksaan | Hasil |
|---|---|
| Uji Go | Semua paket lulus, termasuk 6 uji baru I-3b2 |
| Uji SQL skema | 93 dari 93 lulus, termasuk 17 uji migrasi 0015 |
| Uji mutasi | Hanya 1 mutasi, untuk penjaga draf (I3b2-11), dan tertangkap. Putaran uji mutasi penuh seperti I-3b1 belum dilakukan |
| Typecheck admin | `tsc --noEmit` bersih. ESLint tidak punya konfigurasi di repo, jadi tidak dijalankan |
| Demo di browser | Semua alur dicoba ujung ke ujung terhadap API lokal (§5.2) |

Pemeriksaan di browser menemukan sembilan masalah. Semuanya sudah diperbaiki (§5.3), termasuk satu celah keamanan di backend: draf masih bisa diubah lewat API saat pengajuan berlakunya menunggu.

---

## 2. Yang dibangun

### 2.1 Backend

| Komponen | Isi |
|---|---|
| Migrasi `0015_program_config.sql` | `version_no` dan alasan versi aturan; kolom pengakhiran produk program dan customer dikecualikan; kolom keputusan program boleh kosong selama draf (CHECK untuk program berlaku); jenis approval `PROGRAM_CHANGE` dan `ELIGIBLE_PRODUCTS_CHANGE`; `decision_diff`, `cancelled_by`, `cancel_reason`; indeks riwayat approval |
| Paket `internal/programs` (baru) | Program (daftar, detail dengan kolom terkunci dan kesiapan, buat, ubah, ajukan berlaku), versi aturan, produk program dan item Accurate, pencarian customer Accurate, customer dikecualikan. Executor `PROGRAM_CHANGE`, `POINT_RULE_CHANGE`, `ELIGIBLE_PRODUCTS_CHANGE`. Job `programs.expire_approvals` (I3b-5) |
| Mesin approval (`internal/admin/approvals.go`) | Tab `TO_DECIDE`/`MINE`/`HISTORY` dan `meta.counts` (AP-1, AP-4); filter perusahaan dan tanggal keputusan; salinan perbandingan saat ditutup (AP-5); pembatalan oleh sistem (AP-6); `checker_permission` (AP-9) |
| Tahap 2 aktivasi (`internal/integration/points_start.go`) | `points_readiness` di detail database, `POST …/databases/{id}/points/start` (I3b-3): status poin `RUNNING`, retur tanpa referensi ditinjau ulang (I3b-8), lalu `points.evaluate_batch` |
| Kontrak | 15 operasi baru dan perluasan daftar approval serta detail database di `openapi.yaml`; skema baru `Program`, `RuleVersion`, `EligibleProducts`, `ExcludedCustomer`, dan lainnya; 10 kode error baru; checker baru di `permissions.yaml`; dokumen 19 §3.2, §4, §5.2, §6 diperbarui |

### 2.2 Admin

| Layar | Rute | Isi |
|---|---|---|
| A-21 Pengaturan poin | `/poin/pengaturan` | Kartu program berlaku dengan kunci dan alasannya; laci ubah (nama, tanggal berakhir, masa berlaku poin) dengan alasan; formulir draf tanpa pilihan bawaan; kartu Kesiapan program dengan tautan ke langkahnya; dialog Ajukan program berlaku; formulir terkunci dan tampak nonaktif selama pengajuan menunggu |
| A-19 Aturan poin | `/poin/aturan` | Tabel versi dengan petunjuk perubahan dan "ikut umum"; status per versi; kartu Cara poin dihitung; laci versi baru dengan contoh hitungan; laci detail dengan perbandingan dan tautan ke A-29 |
| A-20 Produk program | `/poin/produk-program` | Pemilih database dan program; daftar periode produk program; pemilih item (cari, filter, kotak centang, muat lebih banyak, petunjuk nama sama); dialog pengajuan; tab Customer dikecualikan (laci kecualikan dengan pencarian customer, dialog akhiri); tab Riwayat |
| A-29 Approval | `/sistem/approval` | Tab Menunggu saya, Diajukan saya, Riwayat; filter jenis, perusahaan, hasil, tanggal keputusan; panel ringkasan, batas waktu, perbandingan, dampak, jejak, tautan objek; setujui, tolak, dan batalkan dengan catatan; tautan langsung `?id=` |
| A-02.7 Database | `/accurate/database` | Daftar Persiapan perhitungan poin dari `points_readiness`, jumlah DO yang menunggu dihitung, tombol Aktifkan perhitungan poin |
| Sidebar | — | Badge Approval dari `meta.counts.TO_DECIDE`, diperbarui setelah setiap keputusan |

### 2.3 Skrip uji lokal (scratchpad sesi, tidak di-commit)

Skrip memakai akun uji dari `dev-local/` dan tidak mencetak kata sandi atau token. Isinya: Admin Kedua menyetujui atau mengajukan, sehingga Admin Uji di browser bisa memutuskan. Skrip data contoh I3-2 tidak dipakai lagi (I3b-4): program, aturan, dan produk program di demo dibuat lewat layar.

---

## 3. Cara kerja singkat

- **Program draf** diubah langsung dengan audit. Program berlaku diubah lewat pengajuan `PROGRAM_CHANGE`. Kolom yang dibaca mesin di setiap evaluasi terkunci (PP-8).
- **Versi aturan pertama** dibuat bersama draf dan disetujui saat program diajukan berlaku. Versi berikutnya diajukan lewat `POINT_RULE_CHANGE` dengan tanggal paling cepat besok.
- **Produk program diatur per database**, karena kode item berbeda di setiap database. Konfigurasi pertama boleh berlaku sejak mulai program; perubahan berikutnya paling cepat besok (PP-5).
- **Customer dikecualikan** langsung berlaku dengan alasan dan audit, tanpa persetujuan kedua (PP-7).
- **Tahap 2 aktivasi** tidak butuh persetujuan kedua: program dan produk program sudah melewati maker-checker (I3b-3).
- **Pengajuan yang tanggal berlakunya lewat** dibatalkan sistem dengan catatan "Lewat tanggal berlaku" (I3b-5). Executor juga menolaknya (`RULE_DATE_PASSED`), jadi poin tidak bergantung pada jadwal job.

---

## 4. Keputusan yang perlu persetujuan

| No | Keputusan | Alasan |
|---|---|---|
| I3b2-1 | **`GET /admin/accurate-customers` dibangun sebagai versi minimal** untuk laci Kecualikan customer: cari nomor atau nama (2–100 karakter), maksimal 50 hasil, dengan tanda `excluded_now`. Izin `excluded_customers:edit`. Endpoint ini sudah ada di outline Phase 1 untuk mapping; versi lengkapnya dibangun di I-4 | Dokumen 28 belum merinci sumber daftar customer di A-20.4. Endpoint baru tidak dikarang: yang dipakai adalah endpoint outline dengan isi seminimal mungkin |
| I3b2-2 | **Job pembatalan pengajuan lewat tanggal berjalan setiap jam**, bukan harian seperti tertulis di I3b-5 | Executor sudah menolak pengajuan lewat tanggal, jadi jadwal job tidak memengaruhi poin. Setiap jam membuat daftar A-29 lebih cepat rapi. Biayanya satu query kecil per jam |
| I3b2-3 **(aturan bisnis)** | **Hitung ulang saat konfigurasi berlaku surut.** DO di database yang poinnya `RUNNING` dihitung ulang mulai tanggal berlaku bila: (a) program draf disetujui berlaku, untuk DO dalam periode program; (b) perubahan produk program disetujui dengan tanggal hari ini atau sebelumnya (konfigurasi pertama). Versi aturan baru tidak memicu hitung ulang, karena tanggalnya selalu paling cepat besok | Tanpa ini, DO yang sudah dievaluasi sebelum konfigurasi ada tetap tanpa poin, padahal PP-5 mengizinkan konfigurasi pertama berlaku mundur. Mesin hanya memposting selisih (TD-07), jadi poin yang sudah benar tidak berubah |
| I3b2-4 **(beda dari hi-fi)** | **Langkah persiapan A-02.7:** Sinkron aktif, Item tersinkron, Program berlaku, Produk program disetujui. Hi-fi A-02.7 memuat "Tanggal mulai program" per database dan "Kategori customer" (kategori Accurate dipetakan ke Agen, Distributor, Pelanggan) | Tanggal mulai milik program (A-21), bukan database. Kategori member berasal dari member saat mapping, bukan kategori customer Accurate. Tidak ada data atau keputusan bisnis untuk pemetaan kategori Accurate, jadi langkah itu tidak dikarang |
| I3b2-5 | **"Berlakukan program" memakai jenis `PROGRAM_CHANGE`** dengan payload `activate: true`, bukan jenis approval baru. A-29 menampilkannya sebagai "Berlakukan program …" | Izin checker sama (`point_rules:approve`, PP-9). Jenis approval tidak bertambah |
| I3b2-6 | **Hanya satu program draf pada satu waktu** (`DRAFT_EXISTS`) | A-21 dan kartu kesiapan dirancang untuk satu draf. Dua draf membuka risiko dua program diajukan dengan periode bertumpuk |
| I3b2-7 | **Sepuluh kode error baru** (dokumen 19 §4): `DRAFT_EXISTS`, `PROGRAM_ENDED`, `PROGRAM_OVERLAP`, `FIELD_LOCKED`, `PROGRAM_NOT_READY`, `NO_CHANGES`, `RULE_DATE_PASSED`, `RULE_AFTER_END`, `EXCLUSION_OVERLAP`, `NOT_READY` | Masing-masing butuh pesan sendiri di layar. Keadaan lain memakai `STATE_CONFLICT` dengan `details.reason`, sesuai I3b1-3 |
| I3b2-8 | **ID item dan customer di A-20 adalah ID dari Accurate** (integer, skema `AccurateItemId`/`AccurateCustomerId`), bukan UUID publik | Konvensi "semua ID UUID publik" berlaku untuk ID sistem ini. ID Accurate adalah ID sistem sumber, dan body `ELIGIBLE_PRODUCTS_CHANGE` di dokumen 28 sudah memakai `accurate_item_id` |
| I3b2-9 **(perlu keputusan)** | **Pengecualian yang belum mulai tidak bisa dibatalkan seluruhnya.** Tanggal akhir harus setelah tanggal mulai, jadi periode terpendek 1 hari. Usulan: pengecualian berstatus Terjadwal boleh dibatalkan, tercatat di audit log dan tidak pernah berlaku | Salah pilih customer saat ini hanya bisa diperkecil menjadi satu hari, dan DO pada hari itu tetap tidak berpoin. Belum diubah karena menyangkut aturan bisnis |
| I3b2-10 | **Alasan wajib juga untuk versi pertama aturan** pada program draf | Setiap versi di riwayat A-19 punya alasan. Hi-fi A-19.4 tidak menyebut alasan untuk versi pertama |
| I3b2-11 **(keamanan)** | **Draf terkunci selama pengajuan berlakunya menunggu.** API menolak perubahan draf dan versi pertama dengan 409 `STATE_CONFLICT` (`details.reason = ACTIVATION_PENDING`). Formulir A-21 dan A-19 ikut nonaktif | Tanpa penjaga di API, maker bisa mengubah draf setelah checker memeriksanya, sehingga yang disetujui berbeda dari yang dilihat. Sebelumnya hanya layar yang mengunci |
| I3b2-12 | **A-20:** filter "Yang dipilih" bekerja di layar; pilihan kategori item diambil dari item yang sudah dimuat; tab Riwayat menampilkan pengajuan `ELIGIBLE_PRODUCTS_CHANGE` database itu dan hanya tampil bagi pemegang `approvals:view` | Kontrak tidak punya daftar kategori item, dan kategori tidak dikarang. Pilihan yang belum diajukan hanya ada di layar. Riwayat memakai data approval yang sudah ada, tanpa endpoint baru |
| I3b2-13 | **Tombol Aktifkan perhitungan poin menggantikan Buka detail dan Sinkron** di footer panel A-02.7 hanya selama database menunggu aktivasi poin | Satu aksi utama per keadaan. Setelah poin berjalan, footer kembali seperti semula |
| I3b2-14 | **Pemilihan program di layar Poin:** tautan membawa `?program_id=` (dari kesiapan draf dan dari A-29). Tanpa itu, layar membuka program yang berlaku hari ini. Pemilih program tampil juga di tab Produk program A-20, dan program berlaku yang belum mulai diberi tanda "(mulai …)" | Tanpa ini, tombol "Buat aturan" dan "Pilih produk program" di draf membuka program berlaku, bukan draf. Setelah program berikutnya disetujui, layar juga membuka program yang belum mulai |
| I3b2-15 | **Pesan `BEFORE_START` menjadi "Harus setelah tanggal mulai."** Dialog Akhiri pengecualian memakai tanggal paling awal yang diterima server (sehari setelah mulai, atau besok) | Ketiga pemakaian kode ini berarti "tidak setelah tanggal mulai". Pesan lama ("Sebelum tanggal mulai") salah untuk tanggal yang sama |

---

## 5. Pemeriksaan

### 5.1 Uji otomatis

| Pemeriksaan | Hasil |
|---|---|
| `go build`, `go vet`, `gofmt` | Bersih |
| `go test ./...` (cluster uji port 55432) | Semua paket lulus |
| Uji `internal/programs` | 5 uji: draf ke berlaku (tanpa nilai bawaan, `DRAFT_EXISTS`, kesiapan, versi pertama, maker-checker, salinan perbandingan, kolom terkunci, penjaga draf I3b2-11); versi aturan (tanggal, batal otomatis, `RULE_DATE_PASSED`); produk program (konfigurasi pertama mundur, periode, petunjuk nama sama); customer dikecualikan (tumpang tindih, akhiri); data scope (404) di produk program dan pengecualian; tab approval dan `meta.counts` |
| Uji `internal/integration` | `TestPointsStart`: `NOT_READY` dengan langkah, kesiapan di detail database, status `RUNNING`, klik kedua `STATE_CONFLICT`, retur tanpa produk program ditutup dan retur dengan produk program tetap ditinjau (I3b-8) |
| Uji SQL skema (`scripts/run_sql_tests.sh`, database baru) | 93 dari 93 lulus; `test_0015.sql` 17 dari 17 |
| Uji mutasi | Penjaga draf dimatikan, lalu `TestProgramDraftToActive` gagal sesuai harapan. Kode dikembalikan |

### 5.2 Demo lokal (API 18080 + worker, DB `egafood_ui`, data fixture)

Admin Uji di browser, Admin Kedua lewat skrip:

1. **A-29:** keadaan kosong; pengajuan sendiri di Diajukan saya (batas waktu, perbandingan, dampak, jejak, batalkan); pengajuan Admin Kedua di Menunggu saya dengan badge 1, disetujui, badge hilang; Riwayat dengan salinan perbandingan.
2. **A-19:** versi 2 diajukan pada program berlaku. Tanggal sesudah akhir program ditolak dengan pesan yang benar, tanggal 1 Des 2026 diterima, lalu disetujui Admin Kedua dan berstatus Terjadwal.
3. **A-21:** perubahan masa berlaku poin dari Admin Kedua disetujui di A-29, dan kartu menampilkan 12 bulan.
4. **Tahap 2 PT CONTOH BARU dari nol:**
   - aktivasi sinkron disetujui di A-29, lalu sinkron berjalan;
   - panel A-02.7 menampilkan tiga langkah selesai, Produk program belum, dan tombol nonaktif "Lengkapi 1 langkah lagi";
   - "Pilih produk program" membuka A-20 dengan database terisi; dua item dipilih dan diajukan;
   - pengajuan disetujui Admin Kedua, lalu tombol aktif;
   - setelah "Aktifkan perhitungan poin", status menjadi Poin berjalan dan 4 DO dievaluasi dalam hitungan detik. Hasilnya `UNCLAIMED`, karena customer belum terhubung ke member.
5. **Customer dikecualikan:** cari customer, kecualikan mulai besok (Terjadwal), lalu akhiri.
6. **Program draf baru:**
   - buat draf (tanpa pilihan bawaan);
   - kartu Kesiapan, lalu "Buat aturan" membuka A-19 pada draf, dan versi 1 disimpan langsung;
   - "Pilih produk program" membuka A-20 pada draf;
   - Ajukan program berlaku, lalu formulir terkunci;
   - pengajuan disetujui Admin Kedua, dan program 2027 berlaku mulai 1 Jan 2027 tanpa bertumpuk.

Catatan: fixture PT CONTOH BARU berisi 4 DO, bukan 312 seperti contoh di dokumen 29. Database demo masih memuat program contoh dari I-3a. Karena itu alur "dari database kosong" dicoba per langkah: program draf memakai program kedua, dan tahap 2 memakai program contoh yang sudah berlaku.

### 5.3 Masalah yang ditemukan saat pemeriksaan dan sudah diperbaiki

| Masalah | Perbaikan |
|---|---|
| API menerima perubahan draf saat pengajuan berlakunya menunggu | I3b2-11, dengan uji dan uji mutasi |
| Tombol Aktifkan perhitungan poin gepeng (tinggi 13 px) karena aturan `flex:1` footer panel | Footer memakai kelas kolom yang sama dengan A-29 |
| Isian di laci menempel ke label berikutnya | Jarak 16 px antarisian di semua laci |
| Dialog Akhiri pengecualian menawarkan tanggal yang ditolak server | I3b2-15 |
| "Buat aturan" dan "Pilih produk program" di draf membuka program berlaku | I3b2-14 |
| A-20 tidak bisa memilih produk untuk program draf | Pemilih program di tab Produk program (I3b2-14) |
| Isian nonaktif tampak bisa diubah | Gaya nonaktif mengikuti tombol nonaktif |
| Layar Poin membuka program yang belum mulai setelah program berikutnya disetujui | Bawaan program yang berlaku hari ini (I3b2-14) |
| Catatan "Poin database ini dijeda" muncul untuk program draf | Teks khusus draf |

---

## 6. Risiko dan batasan

| Hal | Dampak | Penanganan |
|---|---|---|
| ~~Putaran uji mutasi penuh belum dilakukan untuk I-3b2~~ | — | Selesai 25 Nov 2026 (§11, I4-10) |
| Navigasi keyboard nyata, mode gelap, dan zoom 200% belum diuji | Sama dengan tahap sebelumnya | Diuji bersama di I-7 |
| Hitung ulang (I3b2-3) pada database besar | Lonjakan job saat program atau produk pertama disetujui | `points.evaluate_batch` bertahap per halaman |
| ~~Pengecualian terjadwal tidak bisa dibatalkan (I3b2-9)~~ | — | Selesai: pembatalan dibangun setelah persetujuan (§10) |
| Item dan customer fixture belum dibandingkan dengan Accurate asli | Field seperti kategori item bisa kosong | Kolom kosong ditampilkan "—", tidak ditebak. Dicek di I-7 |

---

## 7. Yang tidak termasuk I-3b2

| Hal | Tahap |
|---|---|
| Audit log A-31, Konfigurasi sistem A-32 | Menunggu hi-fi |
| A-14 Belum diklaim, klaim saat mapping, `/admin/accurate-customers` versi mapping | I-4 |
| A-17 Ledger poin, A-18 Adjustment dan bonus umum | Butuh hi-fi |
| Pengingat kedaluwarsa ke member | I-6 (outbox) |
| Jeda perhitungan poin manual | Belum ada di hi-fi |

---

## 8. Persetujuan

**Disetujui** Product Owner pada 25 November 2026 ("Setujui semua"): hasil I-3b2 dan keputusan I3b2-1 sampai I3b2-15 sesuai rekomendasi, termasuk usulan I3b2-9 (pengecualian Terjadwal boleh dibatalkan). I3b2-3, I3b2-4, I3b2-9, dan I3b2-11 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md). Pengerjaan I3b2-9 dicatat di §10.

Yang diajukan:
1. Hasil build I-3b2 (§2) dan pemeriksaannya (§5).
2. Keputusan I3b2-1 sampai I3b2-15. Yang perlu perhatian khusus:
   - **I3b2-3** mengubah aturan bisnis (hitung ulang saat konfigurasi berlaku surut);
   - **I3b2-4** berbeda dari hi-fi A-02.7;
   - **I3b2-9** butuh keputusan bisnis;
   - **I3b2-11** adalah perbaikan keamanan di API.
3. Perbedaan dari rencana: job I3b-5 berjalan per jam (I3b2-2).

Setelah disetujui, I3b2-3, I3b2-4, dan I3b2-11 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

## 9. Langkah berikutnya (setelah disetujui)

1. ~~Mengerjakan keputusan I3b2-9 bila disetujui.~~ Selesai 25 Nov 2026 (§10).
2. Usulan: putaran uji mutasi I-3b2, lalu commit I-3b1 dan I-3b2 bila Anda minta.
3. Tahap berikutnya sesuai roadmap (I-4 Mapping dan klaim). Tidak dimulai sebelum Anda setujui.

---

## 10. Pengerjaan I3b2-9 setelah persetujuan (25 Nov 2026)

Usulan I3b2-9 disetujui: pengecualian berstatus Terjadwal boleh dibatalkan, tercatat di audit log, dan tidak pernah berlaku.

**Rancangan.** Pembatalan disimpan sebagai **periode kosong** (`effective_to` = `effective_from`) dengan alasan di `end_reason` dan admin di `ended_by_admin_id`. Baris tidak dihapus (MP-7). Periode kosong tidak cocok dengan tanggal mana pun, jadi query mesin poin (V5), tanda `excluded_now`, dan larangan periode bertumpang tidak perlu diubah. Customer bisa dikecualikan lagi pada periode yang dibatalkan.

| Bagian | Isi |
|---|---|
| Migrasi `0016_exclusion_cancel.sql` | CHECK periode dilonggarkan dari `>` menjadi `>=`; CHECK baru: periode kosong wajib punya alasan. Turun versi ditolak bila sudah ada pembatalan, agar riwayat tidak hilang |
| `POST /admin/excluded-customers/{id}/cancel` | Body `{reason}` 5–500 karakter. Izin `excluded_customers:edit`, data scope. Hanya status `SCHEDULED`; selain itu 409 `STATE_CONFLICT` dengan `details.reason` = status saat ini (`ACTIVE`, `ENDED`, `CANCELLED`). Audit `excluded_customer.cancel` (sebelum: periode; sesudah: alasan). Tidak memicu hitung ulang, karena belum ada DO yang dievaluasi dengan pengecualian itu |
| Status `CANCELLED` | Di respons `ExcludedCustomer` dan filter daftar `status=CANCELLED`. Filter `SCHEDULED` tidak lagi memuat yang dibatalkan |
| `POST /{id}/end` | Pengecualian yang dibatalkan ditolak 409 `STATE_CONFLICT` (`details.reason = CANCELLED`) |
| A-20 tab Customer dikecualikan | Tombol **Batalkan…** pada baris Terjadwal (di samping Akhiri…), dialog dengan alasan wajib dan tombol merah. Baris yang dibatalkan: status "Dibatalkan", kolom periode "Tidak pernah berlaku · dijadwalkan {tanggal}", alasan "dibatalkan: …". Angka di tab hanya menghitung Berlaku dan Terjadwal. Kolom alasan dipersempit agar tabel muat di 1280 px |
| Kontrak | OpenAPI (121 path, `adminCancelExcludedCustomer`), dokumen 19 §3.2 (I-3b2 menambah 16 operasi) |

**Pemeriksaan:**
- Go `TestExcludedCustomers`: alasan terlalu pendek, di luar data scope (404), batal berhasil + audit, batal ulang (409 `CANCELLED`), akhiri setelah batal (409), filter `SCHEDULED`/`CANCELLED`, periode dipakai lagi, pengecualian yang sudah berlaku tidak bisa dibatalkan (409 `ACTIVE`). Uji mutasi: penjaga status dimatikan, uji gagal.
- SQL `test_0016.sql` 6/6: pembatalan tanpa alasan ditolak, periode terbalik tetap ditolak, query V5 tidak cocok, periode bisa dipakai lagi, baris tidak bisa dihapus. Turun versi 0016 ditolak saat ada pembatalan, lalu naik-turun berhasil setelah data uji dibersihkan.
- Seluruh `go test ./...`, uji SQL 99/99, `tsc` bersih.
- Browser 1280×800: Toko Contoh 6-2 di PT CONTOH BARU dijadwalkan 1 Des 2026 lalu dibatalkan. Validasi alasan muncul untuk 3 karakter; setelah dikirim baris menjadi Dibatalkan dan toast tampil.

---

## 11. Uji mutasi I-3b2 (I4-10, 25 Nov 2026)

Setiap mutasi dimasukkan satu per satu, uji paket dijalankan, lalu kode dikembalikan (dicek dengan checksum).

| Mutasi | Tertangkap oleh |
|---|---|
| C1 Draf kedua boleh dibuat (I3b2-6) | TestProgramDraftToActive |
| C2 Kolom terkunci bisa diubah (PP-8) | TestProgramDraftToActive |
| C3 Draf belum siap boleh diajukan | TestProgramDraftToActive |
| C4 Periode program bertumpang lolos | TestProgramGuards |
| C5 Aktivasi tidak menghitung ulang DO (I3b2-3) | TestProgramGuards, TestRuleVersionChange |
| C6 Versi aturan boleh berlaku hari ini (PP-2) | TestRuleVersionChange |
| C7 Versi aturan tidak harus setelah versi terakhir | TestProgramGuards |
| C8 Versi aturan setelah akhir program lolos | TestProgramGuards |
| C9 Executor aturan: tanggal lewat tetap dijalankan | TestRuleVersionChange |
| C10 Produk: perubahan berikutnya boleh mundur (PP-5) | TestEligibleProducts |
| C11 Executor produk: tanggal lewat tetap dijalankan | TestProgramGuards |
| C12 Executor produk: perubahan sejak diajukan diabaikan | TestProgramGuards |
| C13 Produk mundur tidak menghitung ulang (I3b2-3) | TestEligibleProducts |
| C14 Data scope database di layar program | TestEligibleProducts, TestExcludedCustomers |
| C15 Job: versi aturan lewat tanggal tidak dibatalkan (I3b-5) | TestRuleVersionChange |
| C16 Job: perubahan akhir program lewat tanggal tidak dibatalkan | TestProgramGuards |
| C17 `points/start`: database yang sudah berjalan boleh | TestPointsStart |
| C18 `points/start`: langkah belum lengkap boleh | TestPointsStart |
| C19 Approval: maker bisa memutuskan sendiri | TestApprovalEngine |
| C20 Approval: database di luar scope terlihat | TestApprovalEngine |

**Hasil:**
- Putaran pertama menangkap 14 dari 20. C11 tidak valid karena mutasinya membuat kode gagal kompilasi.
- C4, C5, C7, C8, C11, C12, dan C16 adalah celah uji, bukan bug. Ketujuhnya ditutup dengan `TestProgramGuards`.
- Putaran kedua menangkap 20 dari 20.
- **Uji tidak stabil yang ditemukan:** `TestEligibleProducts` menghitung item bernama sama di seluruh DB uji bersama. Item dari putaran uji lain ikut terhitung, sehingga hasilnya bergantung pada data lama (3, bukan 1). Nama item sekarang unik per putaran.
- Akibatnya, di putaran pertama C16 sempat terlihat "tertangkap" padahal hanya terkena uji yang tidak stabil itu.
