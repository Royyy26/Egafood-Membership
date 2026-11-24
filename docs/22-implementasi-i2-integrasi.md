# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-2
## Integrasi Accurate dengan data contoh: akun, discovery, aktivasi dua tahap, sinkron, layar A-02

**Tanggal:** 24 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 24 November 2026, termasuk I2-1–I2-10 sesuai rekomendasi
**Dasar:**
- Bagian 3.1 ([17](17-phase-3-1-arsitektur-teknis.md)): adapter Accurate (`fixture` / `http`), job dan antrean, cakupan I-2 §12.
- Bagian 3.2 ([18](18-phase-3-2-skema-database.md)): tabel akun, database, kursor, run, payload mentah, DO, faktur, retur.
- Bagian 3.3 ([19](19-phase-3-3-kontrak-api.md)): endpoint `/admin/integrations/accurate/*`, maker-checker.
- Bagian 3.4 ([20](20-phase-3-4-mesin-poin-sinkron-job.md)): siklus sinkron §5, kelas error §6, rekonsiliasi.
- Hi-fi A-02 ([15](15-phase-2-2-hifi-admin-database.md), `design/hifi-admin-database.html`), RDB-1–RDB-7.

**Lokasi kode:** `D:\Egafood-Membership` (cabang `i-1/fondasi`, belum ada commit).

---

## 1. Ringkasan

I-2 menyambungkan sistem ke Accurate memakai adapter `fixture` (data contoh dari berkas, tanpa Accurate sungguhan). Super Admin menghubungkan akun lewat alur OAuth, daftar database diambil otomatis, database baru diaktifkan lewat pengajuan yang disetujui Super Admin lain, lalu worker menyinkronkan customer, item, DO, faktur, dan retur per database. Layar A-02 menampilkan semuanya.

Tidak ada nama perusahaan atau jumlah database di kode. Enam database contoh berasal dari `backend/testdata/fixtures/demo.json`. Tidak ada migrasi baru; skema 0001–0012 sudah memuat semua tabel I-2.

Poin belum dihitung. Database yang diaktifkan tetap berstatus "Poin dijeda" sampai tahap 2 (produk program, tanggal mulai) dibangun di I-3. DO yang masuk disimpan dengan `last_evaluated_at` kosong agar dievaluasi sekali di I-3.

---

## 2. Yang dibangun

### 2.1 Backend (`backend/internal/integration`)

| Bagian | Isi |
|---|---|
| Adapter | `accurate.Adapter` dengan implementasi `fixture` (berkas JSON, halaman, kegagalan yang bisa disimulasikan: sesi, lisensi, sementara, batas laju, token). `ACCURATE_MODE=http` ditolak sampai I-7 |
| Akun dan OAuth | `POST /connect` membuat URL otorisasi dengan state bertanda tangan HMAC (10 menit). Callback publik memeriksa state, admin masih aktif dan masih memegang `accurate.account:configure`, menukar kode, menyegel token (AES-256-GCM dengan AAD per akun), lalu mengantrekan discovery |
| Discovery | Upsert database dari `db-list`. Database yang tidak muncul lagi ditandai `DISCOVERY_MISSING` (RDB-6), tidak dihapus. Database milik akun lain dilewati |
| Aktivasi dua tahap | Tahap 1 lewat maker-checker `DATABASE_ACTIVATION`: integrasi `ACTIVE`, poin tetap `PAUSED`. Setelah disetujui: 5 job sinkron + backfill DO sejak tanggal yang diisi admin. Tahap 2 di I-3 |
| Penonaktifan | Maker-checker `DATABASE_DEACTIVATION`: integrasi `DEACTIVATED`, poin dijeda, poin `PENDING` menjadi `ON_HOLD` |
| Sinkron ulang rentang | Maker-checker `DATABASE_RESYNC_RANGE`: DO dalam rentang `transDate` diambil ulang |
| Siklus sinkron | Satu job per (database, entitas), kunci advisory per (database, entitas), watermark `lastUpdate` dengan tumpang tindih dari pengaturan, payload mentah disimpan dengan JSON kanonis + SHA-256, revisi DO (`CREATED`/`UPDATED`/`STATUS`/`DELETED`) |
| Referensi dokumen | Nomor DO di faktur/retur dicari per database. Belum ada → dibiarkan kosong dan diisi saat DO datang. Lebih dari satu → error per dokumen `DO_REFERENCE_AMBIGUOUS`. Retur tanpa referensi → `PENDING_REVIEW` |
| Rekonsiliasi | `DAILY` dan `FULL` dari pengaturan. Item penuh setiap hari; item yang hilang ditandai `deleted_in_source` |
| Kelas error (dokumen 20 §6) | Token ditolak → refresh sekali lalu akun `AUTH_ERROR`. Sesi → buka ulang sekali lalu `SESSION_ERROR` + retry. Lisensi → `LICENSE_EXPIRED`. Batas laju → snooze (run `CANCELLED`, tidak dihitung gagal). Sementara → retry (maks. 5). Data → error per dokumen, run `PARTIAL`. Pengaturan kosong → run `FAILED` `SETTING_REQUIRED` |
| Job (River v0.51) | `discover`, `sync`, `resync_range`, `reconcile`, dan job berkala `sync_dispatch` (tiap menit), `reconcile_dispatch` (harian), `token_refresh` (harian). Worker memilih satu pemimpin untuk job berkala |
| Nomor HP customer | Dinormalisasi ke `+62…` (hanya nomor seluler) untuk pencocokan member di I-4. Nilai asli tetap di payload mentah |
| Binary | `migrate up` juga menerapkan migrasi River. `worker` memakai `WORKER_MAX_WORKERS`. `scheduler` menjadi alias `worker` (I2-2) |

### 2.2 Operasi API (dokumen 19)

| Operasi | Izin |
|---|---|
| `GET /admin/integrations/accurate/oauth/callback` | publik (state bertanda tangan) |
| `POST /connect` | `accurate.account:configure` |
| `GET /status`, `GET /databases`, `GET /databases/{id}` | `accurate.databases:view` |
| `POST /databases/refresh`, `/databases/{id}/activate`, `/databases/{id}/deactivate` | `accurate.databases:configure` |
| `POST /databases/sync-all`, `/databases/{id}/sync`, `/databases/{id}/session/reload`, `/databases/{id}/resync-range` | `accurate.databases:sync` |

Semua aksi tercatat di audit log dengan database asalnya. Database di luar data scope dijawab 404. Pesan asli Accurate tidak dikirim ke browser (P-06).

### 2.3 Web admin (`admin/`)

| Bagian | Isi |
|---|---|
| `/accurate/database` (A-02) | Kepala halaman dengan "Muat ulang daftar" dan "Sinkron semua database aktif"; strip akun dengan scope OAuth; peringatan akun terputus dengan "Hubungkan ulang akun"; status kosong; pencarian dan filter Semua / Aktif / Bermasalah / Baru ditemukan / Dinonaktifkan; tabel Database, Koneksi, Status, Sinkron terakhir, Customer, DO; menu ⋯ per baris |
| Panel detail | Error dengan dampak dan saran tindakan, persiapan tahap 2 (tombol nonaktif sampai I-3), data per database, data terakhir per jenis, riwayat sinkron |
| Dialog | Aktivasi, sinkron ulang rentang, nonaktifkan. Masing-masing membawa satu `Idempotency-Key` per dialog sehingga klik ganda tidak membuat dua pengajuan. Validasi di kolom, kode error backend ditampilkan dalam bahasa Indonesia |
| BFF | Route `/api/accurate/callback` meneruskan redirect OAuth ke backend dan hanya mengalihkan ke origin web admin sendiri. Proxy BFF meneruskan `Idempotency-Key` |
| Shell | Pemilih cakupan top bar kini berisi database untuk admin "semua perusahaan" (I2-5) |

### 2.4 Dokumentasi dan konfigurasi

`backend/README.md` (mode worker, `ACCURATE_FIXTURE_FILE`, `WORKER_MAX_WORKERS`, pengaturan sinkron wajib, redirect URI), `admin/README.md` (callback dan Idempotency-Key), `README.md` root. Kontrak `backend/api/openapi.yaml` diperbarui untuk I2-3, I2-4, dan I2-5 (ditandai "Usulan I2-x").

---

## 3. Keamanan

| Ancaman | Penanganan |
|---|---|
| Token Accurate bocor | Token hanya di backend, disegel AES-256-GCM dengan AAD `accurate-token:<akun>` (sesi database: `accurate-session:<database>`). Browser tidak pernah melihatnya, termasuk saat callback |
| Callback dipalsukan | State HMAC (kunci diturunkan dari `JWT_SIGNING_KEY`) berisi admin, kedaluwarsa 10 menit, dan nonce. Callback menolak state yang rusak atau kedaluwarsa, admin yang sudah nonaktif, atau admin yang izinnya dicabut |
| Open redirect | Backend mengarahkan ke `ADMIN_WEB_BASE_URL` saja; BFF memeriksa ulang bahwa tujuan berada di origin web admin |
| Kode OAuth bocor lewat Referer | Respons callback memakai `Referrer-Policy: no-referrer` dan langsung mengalihkan tanpa menampilkan kode |
| Pengajuan ganda | `Idempotency-Key` per dialog; pengajuan aktif kedua untuk database yang sama ditolak (`APPROVAL_ALREADY_PENDING`) |
| Data lintas perusahaan | Daftar, detail, dan aksi disaring data scope. Database di luar cakupan → 404 |
| Gangguan satu database menular | Satu job per (database, entitas). Sesi gagal di satu database tidak menghentikan yang lain (diuji) |
| Kredensial Accurate | Login dan izin dilakukan admin sendiri di halaman Accurate. Sistem tidak pernah menyimpan atau meminta kata sandi Accurate |

---

## 4. Hal yang perlu keputusan

| No | Usulan | Rekomendasi |
|---|---|---|
| I2-1 | **Callback OAuth lewat BFF.** Redirect URI aplikasi Accurate = `ADMIN_WEB_BASE_URL/api/accurate/callback`; BFF meneruskan ke backend. State ditandatangani HMAC dan berlaku 10 menit, tanpa tabel nonce sekali pakai. Pengulangan state ditahan oleh kode otorisasi Accurate yang sekali pakai | Setujui. Backend tidak perlu dibuka ke internet; nonce sekali pakai bisa ditambahkan di I-7 bila POC P-01 menunjukkan kode Accurate bisa dipakai ulang |
| I2-2 | **Scheduler digabung ke worker.** Dokumen 17 menyebut proses `scheduler` terpisah. River sudah memilih satu pemimpin untuk job berkala, jadi proses terpisah tidak diperlukan. `membership scheduler` tetap ada sebagai alias dengan peringatan di log | Setujui. Satu proses lebih sedikit untuk dioperasikan; tidak ada perubahan perilaku |
| I2-3 | **Field kontrak tambahan:** `customer_count` dan `delivery_order_count` di `AccurateDatabase`, `scopes` di `AccurateAccount`. Hi-fi A-02 yang disetujui menampilkan kolom Customer, DO, dan scope akun, tetapi kontrak 3.3 belum memuatnya. DO yang terhapus di Accurate tidak dihitung | Setujui |
| I2-4 | **Pengaturan sinkron kosong terlihat di A-02.** Saat uji di browser, sinkron terjadwal dibatalkan diam-diam karena `sync.last_update_overlap_minutes` belum diisi: baris tetap tampak sehat. Sekarang kegagalan dicatat sebagai run `FAILED` dengan kode `SETTING_REQUIRED`, baris menampilkan "Gagal sejak …", dan panel menyarankan mengisi Konfigurasi sistem. Kontrak mendapat nilai `suggested_action = CONFIGURE_SETTINGS` | Setujui |
| I2-5 | **Pemilih cakupan untuk admin "semua perusahaan"** berisi database yang pernah diaktifkan (`ACTIVE` atau `DEACTIVATED`). Database yang baru ditemukan belum punya data, jadi tidak ditampilkan. Admin dengan cakupan terbatas tetap melihat database yang diberikan kepadanya | Setujui |
| I2-6 | **Status di A-02.** `display_status` mengikuti RDB-6: database yang hilang dari akun → Bermasalah. Kolom Status menampilkan Poin berjalan / Poin dijeda / Belum aktif / Dinonaktifkan; masalah koneksi tampil di kolom Koneksi. Filter "Bermasalah" juga memuat database yang run terakhirnya gagal (`failing_since`), bukan hanya masalah sesi atau lisensi | Setujui |
| I2-7 | **Normalisasi nomor HP customer Accurate:** disimpan sebagai `+62…` hanya bila nomor seluler Indonesia (awalan 8 setelah kode negara, 9–13 digit). Nomor kantor atau format lain disimpan kosong di kolom ternormalisasi dan tidak dipakai untuk pencocokan otomatis di I-4 | Setujui. Ini aturan pencocokan member, jadi saya ajukan, bukan saya putuskan sendiri |
| I2-8 | **Muat ulang sesi yang tetap gagal** dijawab `200` dengan status koneksi terbaru (`SESSION_ERROR` / `LICENSE_EXPIRED`), bukan `502`. Layar menampilkan "Accurate masih menolak membuka sesi". Token ditolak atau Accurate tidak bisa dihubungi tetap `502` | Setujui |
| I2-9 | **Penyimpangan layar dari hi-fi A-02:** (a) jadwal sinkron diisi dalam menit, tanpa daftar pilihan, karena belum ada pengaturan daftar interval dan nilai pilihan termasuk data bisnis; (b) dialog sinkron ulang tanpa pilihan jenis dokumen, karena backend mengulang DO saja (faktur dan retur ikut lewat sinkron berikutnya); (c) panel detail berupa laci di atas tabel, bukan tabel menyempit dengan sidebar rail; (d) "berikutnya 10.55" tidak ditampilkan di daftar; (e) "terhubung sejak … oleh <nama>" tanpa nama, karena admin yang menghubungkan tidak disimpan di akun (ada di audit log); (f) langkah "Kategori customer" di persiapan tahap 2 belum ditampilkan karena dibangun di I-3/I-4 | Setujui (a)–(f). (c) bisa disamakan dengan hi-fi bila diminta |
| I2-10 | **Belum dibangun di I-2:** halaman Koneksi akun (A-26) dan Log & error sinkron (A-27/A-28). Keduanya belum punya hi-fi, dan Log butuh endpoint baru (daftar run dan error per dokumen dengan filter). Menu tetap menampilkan halaman sementara | Buat hi-fi A-26–A-28 dan usulan endpoint log sebelum layarnya dikerjakan. Saya sarankan dijadwalkan sebelum I-3 |

Keputusan teknis lain yang tidak perlu persetujuan terpisah:

- Sinkron pertama tanpa watermark mulai dari "Ambil dokumen sejak" (`backfill_from_date`); customer diambil semua. DO lama dalam rentang itu diambil oleh backfill berdasarkan `transDate`.
- Konstanta teknis: item disinkron penuh sekali sehari, token diperbarui 3 hari sebelum kedaluwarsa, maks. 5 percobaan job, job yang bentrok kunci ditunda 5–10 detik. Bukan aturan bisnis; bisa dipindah ke pengaturan bila diperlukan.
- Penonaktifan memindahkan poin `PENDING` ke `ON_HOLD`; dampaknya ke saldo dan tampilan member dibangun di I-3 (RDB-5).
- Belum ada: backfill di luar jam kerja, deteksi faktur/retur yang dihapus di Accurate (menunggu P-15, MP-8), rekonsiliasi yang mencatat `SETTING_REQUIRED` sebagai run (saat ini hanya sinkron entitas).
- Langkah CI "migrasi terakhir turun lalu naik" dipindah ke sebelum uji SQL. Masalah lama I-1: uji SQL meninggalkan undangan terbuka yang sengaja ditolak migrasi turun 0012.

---

## 5. Temuan uji ujung ke ujung

Dijalankan di browser dengan API (port 18080) dan worker memakai `demo.json`, dua Super Admin uji:

1. Status kosong A-02.10 → "Hubungkan akun Accurate" → callback lewat BFF → toast "Akun Accurate terhubung" → daftar 6 database muncul setelah discovery di worker.
2. Aktivasi: validasi kolom kosong → pengajuan 202 → baris "Aktivasi menunggu persetujuan" → disetujui Super Admin kedua → "Poin dijeda", sinkron dan backfill berjalan.
3. Temuan I2-4: sinkron terjadwal dibatalkan diam-diam karena pengaturan kosong. Diperbaiki dan diuji ulang: "Gagal sejak …" → "Lihat error" → panel dengan saran. Setelah pengaturan diisi, "Sinkron sekarang" berhasil: 5 customer, 3 item, 5 DO, 2 faktur, 2 retur.
4. Database dengan sesi gagal (data contoh): "Sesi gagal dibuka", panel dampak, "Muat ulang sesi" → pesan Accurate masih menolak.
5. Akun terputus (A-02.5): peringatan halaman, tombol sinkron nonaktif, "Hubungkan ulang akun" memulihkan akun.
6. Menu ⋯, dialog sinkron ulang dan nonaktifkan, Escape menutup dialog, "Sinkron semua database aktif", pemilih cakupan menyaring tabel. Console browser tanpa error.

Perbaikan dari uji: urutan daftar per nama, kolom aksi tidak lagi membuat tabel menggulir ke samping, format waktu ringkas ("Gagal sejak 07.59"), "belum pernah berhasil" untuk database yang belum pernah sinkron, panel dimuat ulang bersama daftar.

---

## 6. Pemeriksaan

| Pemeriksaan | Hasil |
|---|---|
| `go build`, `go vet`, `gofmt` | Lulus |
| Uji integrasi Go (10 uji: connect + callback + discovery, aktivasi butuh checker, sinkron semua entitas dengan halaman, DO terlambat melengkapi faktur dan retur, kelas error, pengaturan kosong terlihat, rekonsiliasi dan rentang, data scope dan izin, sinkron manual dan dispatch, worker ujung ke ujung) + uji unit `display_status` dan nomor HP | Lulus pada database baru, termasuk urutan paket terburuk dan saat diulang |
| Simulasi CI pada database baru (migrasi naik, turun-naik 0012, uji SQL, uji Go) | Uji SQL 22/22, 14/14, 14/14; uji Go lulus |
| `validate_openapi.py` | 13/13 lulus (92 path, 96 operasi, 63 skema, 62 izin) |
| `check_hardcode.py` | 0 temuan |
| Admin: `check:design`, `typecheck`, `build` | Lulus |
| Uji di browser | §5 |

Semua uji memakai cluster PostgreSQL 17 sementara di folder scratchpad (port 55432). Layanan PostgreSQL di mesin ini dan port 8080 tidak disentuh. Akun uji lokal ada di `dev-local/` (diabaikan git).

---

## 7. Risiko

| Risiko | Dampak | Penanganan |
|---|---|---|
| Adapter `fixture` belum dibandingkan dengan Accurate sungguhan | Bentuk respons, kode error, dan batas laju bisa berbeda (P-06, P-15) | Adapter `http` dan POC di I-7; uji yang sama dijalankan ulang dengan data rekaman |
| Pengaturan sinkron belum diisi di lingkungan baru | Semua sinkron gagal | Kini terlihat di A-02 (I2-4). Daftar pengaturan wajib ada di README |
| Log & error sinkron belum ada (I2-10) | Pesan lengkap Accurate hanya bisa dibaca di database | Panel A-02 menunjukkan kode, waktu, dan saran tindakan; layar log dijadwalkan |
| Satu worker memproses banyak database | Antrean panjang bila database bertambah banyak | Batas per instance diatur `WORKER_MAX_WORKERS`; worker bisa diperbanyak |

---

## 8. Cara menjalankan demo

Ikuti `backend/README.md`: cluster PostgreSQL lokal → `membership migrate up` → `membership provision` → isi pengaturan sinkron → jalankan `membership api` dan `membership worker` dengan `ACCURATE_FIXTURE_FILE=testdata/fixtures/demo.json` → `npm run dev` di `admin/` → menu Integrasi Accurate → Database. Aktivasi perlu Super Admin kedua untuk menyetujui.

---

## 9. Persetujuan

**Disetujui** Product Owner pada 24 November 2026: hasil I-2 (§2–§6) serta I2-1 sampai I2-10 sesuai rekomendasi. I2-3, I2-4, dan I2-5 berlaku sebagai perubahan kontrak 3.3 (sudah diterapkan di `backend/api/openapi.yaml`). I2-7 dicatat sebagai aturan baru di [03 §12](03-phase-2-1-ux-foundation.md). I2-9 (c) tetap memakai laci di atas tabel.

Yang diajukan:

1. Hasil I-2 seperti di §2–§6: backend integrasi dengan adapter `fixture`, layar A-02, BFF callback, README.
2. I2-1 sampai I2-10 (§4). I2-3, I2-4, dan I2-5 mengubah kontrak 3.3; I2-7 adalah aturan pencocokan member.

## 10. Langkah berikutnya (setelah disetujui)

1. Commit I-2 bila Anda minta.
2. Hi-fi A-26 (Koneksi akun) dan A-27/A-28 (Log & error sinkron) beserta usulan endpoint log (I2-10).
3. Mulai **I-3 Mesin poin** sesuai dokumen 17 §12.
