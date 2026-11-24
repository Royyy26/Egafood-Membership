# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI A-26–A-28
## Koneksi akun, Detail database, Log & error sinkron

**Tanggal:** 24 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 24 November 2026, termasuk IL-1–IL-11 sesuai rekomendasi
**Dasar:**
- Hi-fi A-26–A-28 ([23](23-phase-2-2-hifi-admin-accurate-log.md), `design/hifi-admin-accurate-log.html`), disetujui 24 Nov 2026 termasuk RAL-1–RAL-9.
- Kontrak API ([19](19-phase-3-3-kontrak-api.md)), siklus sinkron ([20](20-phase-3-4-mesin-poin-sinkron-job.md)), implementasi I-2 ([22](22-implementasi-i2-integrasi.md)).

**Lokasi kode:** `D:\Egafood-Membership` (cabang `i-1/fondasi`, belum ada commit).

---

## 1. Ringkasan

Tiga layar Integrasi Accurate yang di I-2 masih halaman sementara kini berfungsi:

- **A-26 Koneksi akun** (`/accurate/koneksi`): status akun, izin, riwayat, hubungkan ulang, putuskan akun lewat maker-checker.
- **A-27 Detail database** (`/accurate/database/{id}`): ringkasan, jadwal dan cursor, log dan error satu database, ubah jadwal.
- **A-28 Log & error sinkron** (`/accurate/log-sinkron`): daftar run, detail run, error per dokumen dengan Coba ulang, Abaikan, dan Lihat payload.

Endpoint dan migrasi 0013 mengikuti dokumen 23 §4. Penyimpangan dan temuan uji ada di §4 dan perlu persetujuan. Tidak ada nama perusahaan, jumlah database, atau angka bisnis di kode. Batas minimum jadwal, tumpang tindih, dan rentang rekonsiliasi dibaca dari Konfigurasi sistem.

---

## 2. Yang dibangun

### 2.1 Backend (`backend/internal/integration`)

| Bagian | Isi |
|---|---|
| Log run | `GET /sync-runs` (filter database berulang, jenis data, pemicu, hasil, rentang waktu; cursor; maks. 100), `GET /sync-runs/{id}` dengan maks. 50 error dokumen |
| Error dokumen | `GET /sync-errors` (bawaan `OPEN`, `meta.total` untuk badge), `GET /sync-errors/{id}/payload` (izin `sync_logs:sync`, setiap buka diaudit), `POST /sync-errors/{id}/retry` (wajib `Idempotency-Key`, job unik per error), `POST /sync-errors/{id}/ignore` (alasan 5–500 karakter, diaudit) |
| Coba ulang | Job MANUAL mengambil ulang satu DO, faktur, atau retur. Cursor tidak berubah. Berhasil → `RESOLVED`; gagal lagi → `RETRIED` dan error baru di run itu. Customer dan Item tidak bisa dicoba ulang (RAL-6, `NOT_RETRYABLE`) |
| Satu error terbuka per dokumen | Temuan uji (IL-1): run yang menemui dokumen gagal yang sama menandai error lama `RETRIED` sebelum mencatat yang baru. Dijaga indeks unik parsial di 0013 |
| Satu akun integrasi (RAL-1) | Callback dengan akun Accurate lain ditolak `ACCOUNT_MISMATCH` selama akun lama belum diputuskan; tidak ada baris yang tersimpan dan penolakan diaudit (`accurate_account.connect_rejected`) |
| Putuskan akun (RAL-2) | `POST /disconnect` membuat pengajuan `ACCURATE_ACCOUNT_DISCONNECT`. Saat disetujui: token dan sesi database dikosongkan, akun `DISCONNECTED`, status aktif database tidak berubah. Sinkron dan Coba ulang ditolak `ACCURATE_DISCONNECTED` sampai akun dihubungkan lagi |
| Ubah jadwal (RAL-3) | `PATCH /databases/{id}/schedule`: hanya database aktif, minimum dari `sync.min_interval_minutes` (kosong → `SETTING_REQUIRED`, tidak ada nilai bawaan), alasan wajib, diaudit, tanpa approval |
| Status akun | `GET /status` ditambah `connected_by`, `last_error_at`, `last_error_code`, `database_count {total, active, new}` |
| Perbaikan I-2 | Audit `accurate_account.error` kini memakai ID publik akun dan hanya dicatat sekali saat status berubah (sebelumnya bisa berulang) |

### 2.2 Migrasi 0013 (`backend/migrations/0013_sync_log.sql`)

Sesuai dokumen 23 §4.3: `resolution_note` (5–500), `last_connected_by_admin_id`, indeks `sync_runs_started_idx` dan `sync_record_errors_open_idx`, `ACCURATE_ACCOUNT_DISCONNECT` di CHECK `approval_requests`. Tambahan dari IL-1: perapian error terbuka ganda lama dan indeks unik `sync_record_errors_one_open_idx (accurate_database_id, entity, accurate_id) WHERE status = 'OPEN'`. Migrasi turun menghapus indeks dan kolom; perapian data tidak dikembalikan.

### 2.3 Web admin (`admin/src/app/(app)/accurate/`)

| Bagian | Isi |
|---|---|
| `koneksi` (A-26) | Status, izin per scope dengan arti, saran akun khusus integrasi, riwayat dari audit log (6 terakhir, tautan Audit log). Hasil callback (`?akun=`) tampil di sini, termasuk catatan tetap untuk akun berbeda. Dialog Putuskan: dampak dengan angka, ketik email akun, alasan |
| `database/[id]` (A-27) | Kepala dengan status dan aksi (Muat ulang sesi, Sinkron sekarang, Hubungkan ulang akun, menu Sinkron ulang / Ubah jadwal / Nonaktifkan). Tab Ringkasan, Jadwal & cursor, Log, Error. Tab Log dan Error memakai komponen A-28 yang dikunci ke satu database |
| `log-sinkron` (A-28) | Tab Job dan Error terbuka, filter, halaman dengan cursor, muat ulang otomatis selama ada run berjalan, laci run, laci payload, dialog Abaikan. Tautan dari A-02/A-27 membawa `?database_id=…&tab=error` |
| A-02 | Laci mendapat "Buka detail"; menu baris mendapat "Buka halaman detail" dan "Lihat log". Hasil callback dipindah ke A-26 |
| Shell | Badge "Log & error sinkron" = error terbuka dalam data scope (sama dengan tab); remah roti memuat nama database |
| Bersama | `common.tsx` (tipe, format, teks error, komponen kartu/laci/menu/filter), `dialogs.tsx` (aktivasi, sinkron ulang, nonaktifkan, ubah jadwal). CSS `c-*` dari hi-fi dipindah ke `app.css` |

### 2.4 Kontrak dan dokumentasi

`backend/api/openapi.yaml`: semua path dan skema baru, `meta.total` di daftar error, jenis pengajuan `ACCURATE_ACCOUNT_DISCONNECT`, hasil callback `akun-berbeda` (penolakan `ACCOUNT_MISMATCH` disampaikan lewat pengalihan ke A-26, bukan respons JSON). `validate_openapi.py` kini mengenal `x-permission: 'any-of: …'` (IL-5) dan `accurate_id` sebagai ID Accurate, bukan ID internal. README backend dan admin diperbarui.

---

## 3. Keamanan

| Ancaman | Penanganan |
|---|---|
| Payload berisi data pribadi | Hanya `sync_logs:sync`; setiap buka tercatat di audit log; laci tanpa tombol Salin dengan peringatan (RAL-5) |
| Akun lain mengambil alih integrasi | Akun berbeda ditolak `ACCOUNT_MISMATCH`, tanpa menyimpan token (RAL-1) |
| Pemutusan sepihak | Maker-checker dengan konfirmasi email akun dan alasan (RAL-2) |
| Data lintas perusahaan | Run, error, payload, dan Coba ulang disaring data scope; di luar cakupan → 404 (diuji) |
| Klik ganda Coba ulang | Kunci baru per klik ditambah job unik per error di backend |
| Token Accurate | Tidak pernah dikirim ke browser; A-26 hanya menampilkan masa berlaku |

---

## 4. Hal yang perlu keputusan

| No | Usulan | Rekomendasi |
|---|---|---|
| IL-1 | **Satu error terbuka per dokumen.** Uji di browser menemukan dokumen rusak yang sama tercatat ulang setiap run (rekonsiliasi dan sinkron DO), sehingga badge bertambah terus dan A-28.3 ("satu baris per dokumen") tidak terpenuhi. Perbaikan: error lama ditandai `RETRIED` (tanpa admin) sebelum error baru dicatat, seperti aturan Coba ulang (dokumen 23 butir 14); indeks unik parsial menjaganya; migrasi merapikan error ganda yang sudah ada. **(b)** Belum dibangun: error otomatis `RESOLVED` bila dokumen yang sama kemudian berhasil di run biasa | Setujui. (b) tetap manual (Coba ulang atau Abaikan) sampai ada kebutuhan; dibahas lagi di I-3 |
| IL-2 | **Respons Coba ulang:** `202 {error, queued}`, bukan `run_id`, karena run baru dibuat saat job berjalan. Bila jenis data yang sama sedang berjalan, job menunggu dan dicoba lagi otomatis (bukan `409 ALREADY_RUNNING`). Error yang sudah tidak terbuka dijawab `409 CONFLICT` (dokumen 23: `422`), karena keadaannya berubah, bukan isian salah | Setujui. Layar memuat ulang daftar saat `409` |
| IL-3 | **Konfirmasi putuskan:** body `{confirm, reason}` (dokumen 23: `confirm_email`). Bila akun tidak punya email, admin mengetik `PUTUSKAN` | Setujui |
| IL-4 | **`document_number` hanya dari tabel dokumen**, tanpa membaca payload mentah. Dokumen yang gagal sebelum pernah tersimpan tampil dengan ID Accurate | Setujui. Membaca payload per baris membuat daftar lambat dan isi payload rusak belum tentu bisa dipercaya |
| IL-5 | **`GET /status` boleh dengan `accurate.account:view` atau `accurate.databases:view`** (dokumen 23: hanya yang pertama). A-02 memakai endpoint ini untuk strip akun; tanpa perluasan, admin yang hanya boleh melihat database kehilangan strip itu | Setujui |
| IL-6 | **Kode error `ACCURATE_DISCONNECTED`.** Sejak I-2 backend menjawab `ACCOUNT_DISCONNECTED`, berbeda dengan dokumen 19 §4 dan dokumen 23. Kini diselaraskan ke `ACCURATE_DISCONNECTED` untuk respons HTTP. Nilai `ACCOUNT_DISCONNECTED` tetap dipakai sebagai alasan lewati di "Sinkron semua" dan kode status run (enum terpisah) | Setujui |
| IL-7 | **Database pindah ke akun baru.** Setelah akun lama diputuskan dan akun baru dihubungkan, discovery memindahkan database yang sama ke akun baru (turunan RAL-1). Tanpa ini database lama tetap tertaut ke akun terputus | Setujui |
| IL-8 | **Minimum interval saat aktivasi.** `sync.min_interval_minutes` baru diterapkan di Ubah jadwal (RAL-3). Dialog aktivasi A-02 belum memeriksanya | Terapkan juga di aktivasi pada langkah berikutnya, agar satu aturan berlaku di dua tempat |
| IL-9 | **Penyimpangan A-27 dari hi-fi:** (a) angka "DO menunggu" tidak ditampilkan karena DO baru dievaluasi di I-3; (b) jenis rekonsiliasi (harian/penuh) ditebak dari panjang rentang terhadap pengaturan, karena jenisnya tidak disimpan per run (dokumen 23 butir 9); (c) "Berikutnya sekitar …" dihitung dari run terjadwal terakhir | Setujui (a)–(c) |
| IL-10 | **Kalimat laci run sebagian** (teks RAL-9): "Dokumen yang gagal tidak diambil lagi otomatis kecuali diubah di Accurate." Uji menunjukkan rekonsiliasi DO membaca ulang DO dalam rentangnya. Usulan: "…kecuali diubah di Accurate atau terbaca lagi oleh rekonsiliasi DO." | Setujui perubahan kalimat; belum saya ubah karena teks sudah disetujui |
| IL-11 | **Panjang `Idempotency-Key`.** Kontrak: 16–100 karakter. Kode sejak I-1 menerima 8–200 (semua pengajuan maker-checker dan Coba ulang). Layar selalu mengirim UUID (36 karakter) | Ketatkan kode ke 16–100 sesuai kontrak pada langkah berikutnya |

Keputusan teknis lain yang tidak perlu persetujuan terpisah:

- Badge sidebar dan jumlah di tab dimuat ulang setiap 60 detik dan setiap kali daftar error terbuka dimuat.
- Role aplikasi tetap punya hak `DELETE` di `sync_record_errors` (dari I-2); tidak dipakai kode. Bisa dicabut di migrasi berikutnya bila diinginkan.
- Penolakan akun berbeda tercatat di audit log tanpa ID entitas (akunnya tidak disimpan), sehingga riwayat A-26 menyaring berdasarkan jenis entitas.
- Cursor tidak bisa diubah manual (RAL-4); A-27 mengarahkan ke Sinkron ulang rentang tanggal.

---

## 5. Temuan uji ujung ke ujung

Dijalankan di browser (1366×860 dan 1024×768) dengan API port 18080 dan worker memakai salinan `demo.json` berisi dua DO bertanggal rusak:

1. A-26: status, izin, riwayat. "Hubungkan ulang" → callback → toast, baris riwayat baru, penanda "Mengambil daftar". Dialog Putuskan: tombol nonaktif selama email tidak cocok (tidak saya ajukan; alur persetujuan diuji di Go).
2. A-27 PT EGA MULTI CIPTA: ringkasan, catatan poin dijeda, tab Jadwal & cursor dengan tumpang tindih dan rekonsiliasi dari pengaturan. Ubah jadwal: `SETTING_REQUIRED` saat minimum kosong → diisi nilai uji 15 → 10 menit ditolak di kolom → 30 menit tersimpan, "Berikutnya" ikut berubah.
3. A-27 CV EGAFOOD (sesi gagal): pesan, kode status, saran tindakan, tombol utama Muat ulang sesi.
4. A-28: daftar run dan laci run sebagian, payload dengan peringatan, Coba ulang (error lama `RETRIED` atas nama admin, error baru terbuka), Abaikan dengan alasan (badge dan tab turun ke 1), konflik `409` saat run terjadwal mendahului klik.
5. Tidak ada luapan halaman di 1024 px. Tabel log menggulir di dalam wadahnya, sama seperti tabel admin lain.

Perbaikan dari uji: IL-1; jumlah di tab dan badge ikut daftar; rentang yang melewati tahun ditulis dengan tahun ("25 Nov 2025–24 Nov 2026"); daftar error dimuat ulang setelah konflik.

---

## 6. Pemeriksaan

| Pemeriksaan | Hasil |
|---|---|
| `go build`, `go vet`, `gofmt` | Lulus |
| Uji Go (`internal/...`), termasuk 4 uji baru: log/error/Coba ulang/Abaikan, putuskan akun dan satu akun, jadwal, satu error terbuka per dokumen | Lulus, juga tanpa cache |
| Migrasi 0013 di database baru, turun lalu naik | Lulus |
| Uji SQL (`scripts/run_sql_tests.sh`) | smoke, 0011, 0012 lulus; 0013: 9/9 |
| `validate_openapi.py` | 13/13 lulus (100 path, 104 operasi, 69 skema, 62 izin) |
| `check_hardcode.py` | 0 temuan |
| Admin: `typecheck`, `check:design`, `build` | Lulus |
| Uji di browser | §5 |

Semua uji memakai cluster PostgreSQL 17 sementara di folder scratchpad (port 55432). Layanan PostgreSQL di mesin ini dan port 8080 tidak disentuh. Nilai `sync.min_interval_minutes` = 15 hanya diisi di database uji lokal.

---

## 7. Risiko

| Risiko | Dampak | Penanganan |
|---|---|---|
| Adapter `fixture` belum dibandingkan dengan Accurate sungguhan | Bentuk error dan pengambilan satu dokumen bisa berbeda | Diuji ulang di I-7 (P-06) |
| `sync.min_interval_minutes` belum diisi di lingkungan baru | Ubah jadwal ditolak | Pesan jelas di dialog; daftar pengaturan di README |
| Error lama tidak selesai sendiri (IL-1 b) | Error dokumen yang sudah diperbaiki di Accurate tetap terbuka sampai dicoba ulang atau diabaikan | Coba ulang satu klik; dibahas di I-3 |
| Job sinkron yang gagal karena sesi dicoba ulang River beberapa kali | Banyak baris "Gagal" di log untuk satu masalah | Perilaku I-2; bisa dirapikan bersama I-7 |

---

## 8. Persetujuan

**Disetujui** Product Owner pada 24 November 2026: hasil §2–§6 serta IL-1 sampai IL-11 sesuai rekomendasi. IL-1 b (error selesai otomatis) tetap manual dan dibahas lagi di I-3. IL-1 dicatat sebagai perubahan perilaku di [03 §12](03-phase-2-1-ux-foundation.md). IL-8, IL-10, dan IL-11 diterapkan setelah persetujuan (§10).

Yang diajukan:

1. Hasil §2–§6: endpoint dan migrasi 0013, layar A-26, A-27, A-28, perubahan A-02 dan Shell.
2. IL-1 sampai IL-11 (§4). IL-1 mengubah perilaku pencatatan error I-2; IL-6 menyelaraskan kode error dengan kontrak; IL-8 dan IL-11 adalah langkah lanjutan yang saya kerjakan setelah disetujui.

## 9. Langkah berikutnya

1. Commit bila Anda minta.
2. Mulai **I-3 Mesin poin** sesuai dokumen 17 §12, atas perintah Anda.

## 10. Diterapkan setelah persetujuan

| No | Perubahan | Uji |
|---|---|---|
| IL-8 | Aktivasi memakai pemeriksaan interval yang sama dengan Ubah jadwal (`checkInterval`): minimum dari `sync.min_interval_minutes`, maks. 10080 menit, pengaturan kosong → `SETTING_REQUIRED`. Kontrak aktivasi diperbarui | Uji Go (aktivasi 14 menit ditolak `BELOW_MINIMUM`); di browser, dialog aktivasi menolak 10 menit tanpa membuat pengajuan |
| IL-10 | Kalimat laci run sebagian untuk run DO dan rekonsiliasi DO: "…kecuali diubah di Accurate atau terbaca lagi oleh rekonsiliasi DO." Run faktur dan retur tetap memakai kalimat lama karena rekonsiliasi hanya membaca DO | Diperiksa di browser |
| IL-11 | `Idempotency-Key` 16–100 karakter di semua pengajuan maker-checker dan Coba ulang (`admin.ValidIdempotencyKey`). BFF meneruskan kunci sampai 100 karakter. Layar selalu mengirim UUID (36 karakter) | Uji Go (15 dan 101 karakter ditolak); kunci uji diperpanjang |

Pemeriksaan ulang: `go vet`, `gofmt`, semua uji Go (tanpa cache), `validate_openapi.py` 13/13, `check_hardcode.py` 0 temuan, typecheck admin: lulus.
