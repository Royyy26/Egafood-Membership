# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 13)
## Hi-Fi Admin A-26 Koneksi akun, A-27 Detail database, A-28 Log & error sinkron

**Tanggal:** 24 November 2026 · **Status:** DISETUJUI oleh Product Owner (24 Nov 2026), termasuk RAL-1 sampai RAL-9 sesuai usulan
**Dasar:**
- Fondasi desktop ([11](11-phase-2-2-admin-design-system.md)) dan hi-fi A-02 ([15](15-phase-2-2-hifi-admin-database.md)). Keduanya sudah disetujui.
- Wireframe A-26, A-27, A-28 (Phase 2.1, `wireframes/admin-lowfi-3.html`).
- I-2 yang sudah disetujui ([22](22-implementasi-i2-integrasi.md)), terutama I2-9 dan I2-10. Perilaku yang digambar dicek ke kode: `backend/internal/integration/sync.go`, `views.go`, `oauth.go`, adapter `accurate.Adapter`, dan migrasi `0003_integration.sql`.
- Katalog izin `backend/api/permissions.yaml` dan kontrak API ([19](19-phase-3-3-kontrak-api.md) §6: endpoint log, error, dan putuskan koneksi ditunda sampai hi-fi ini).

**File:** [design/hifi-admin-accurate-log.html](../design/hifi-admin-accurate-log.html)

Belum ada kode yang diubah. Endpoint dan migrasi di §4 disetujui sebagai rancangan; OpenAPI dan kode diubah saat layarnya dibangun.

---

## 1. Frame (14, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-26.1 | Koneksi akun: terhubung | Status (metode, email akun, terhubung sejak + oleh, masa berlaku token, jumlah database), izin read-only, saran akun khusus integrasi, riwayat dari audit log |
| A-26.2 | Token ditolak | `AUTH_ERROR` sejak 10.20, semua database berhenti, "Hubungkan ulang akun" sebagai tombol utama |
| A-26.3 | Putuskan koneksi | Dampak dengan angka, ketik email akun, alasan, maker-checker |
| A-26.4 | Akun berbeda saat hubungkan ulang | Login dengan akun lain ditolak, koneksi tidak berubah (`ACCOUNT_MISMATCH`, usulan RAL-1) |
| A-27.1 | Detail database: Ringkasan | PT CONTOH BARU, poin dijeda: angka customer/DO/produk program dengan tautan, run terakhir, status |
| A-27.2 | Jadwal & cursor | Cursor per jenis data, tumpang tindih dari pengaturan, rekonsiliasi harian dan penuh, jadwal, webhook "Belum tersedia" |
| A-27.3 | Sesi gagal | CV EGAFOOD `SESSION_ERROR`, isi sama dengan panel A-02.4 |
| A-27.4 | Ubah jadwal | Interval dalam menit, alasan, dampak |
| A-28.1 | Log: Job | Filter database, jenis data, pemicu, hasil, waktu. Baris berjalan, berhasil, sebagian, gagal, dibatalkan karena batas laju, ambil awal, manual, rekonsiliasi, sinkron ulang rentang |
| A-28.2 | Detail run | Laci: semua hitungan, dokumen gagal, catatan bahwa cursor tetap maju |
| A-28.3 | Error terbuka | Satu baris per dokumen, Coba ulang, menu Lihat payload / Lihat run / Abaikan |
| A-28.4 | Abaikan error | Alasan wajib, dampak |
| A-28.5 | Payload dokumen | Laci dengan peringatan data pribadi dan audit |
| A-28.6 | Kosong | Tidak ada error terbuka |

Tidak digambar:
- Memuat: polanya sama dengan A-05.11.
- Tab Log dan Error di A-27: isinya tabel A-28 yang sudah difilter ke satu database.
- Hubungkan dengan API Token (`/databases/manual`, TD-17): hanya dibuat bila POC OAuth gagal.
- Ekspor log (`sync_logs:export`): dijadwalkan bersama laporan di I-6.
- Layar Approval (A-29).

---

## 2. Koreksi terhadap wireframe dan dokumen sebelumnya

| Butir | Wireframe / dokumen | Hi-fi | Alasan |
|---|---|---|---|
| Nomor layar | Dokumen 15 dan 22 menyebut Log sebagai "A-27/A-28" | **A-27 = Detail database, A-28 = Log & error** | Mengikuti wireframe |
| "Refresh terakhir" token (A-26) | Ditampilkan | Diganti "Token berlaku sampai … · diperbarui otomatis"; waktu pembaruan ada di kartu Riwayat (audit log) | Waktu pembaruan token tidak disimpan di tabel akun |
| "Terhubung oleh" (A-26) | Ditampilkan | Tetap, dari kolom baru `last_connected_by_admin_id` (§4.3) | Koreksi I2-9 (e): admin pembuat akun **sudah** disimpan di `created_by_admin_id` sejak I-2. Kolom itu tidak berubah saat dihubungkan ulang oleh admin lain, jadi diusulkan kolom terpisah untuk koneksi terakhir |
| Tab Customer, DO, Produk program (A-27) | Tab di halaman detail | Kartu angka dengan tautan ke layar I-3/I-4 yang difilter ke database ini | Satu data, satu tampilan. Layar tersebut sudah punya filter database |
| Ubah cursor manual (A-27) | Boleh dengan approval | **Dihapus**; diarahkan ke Sinkron ulang rentang tanggal | RAL-4 |
| Webhook (A-27) | "Belum aktif, PERLU VERIFIKASI" | "Belum tersedia, menunggu verifikasi" | Sama; kalimat admin |
| Kolom "Halaman" (A-28) | Ada | **Dihapus** | Jumlah halaman tidak dicatat per run |
| Baris "Sinkron semua: 5 job dibuat" (A-28) | Ada di tabel job | Tidak ada di tabel | Aksi itu tercatat di audit log; tabel hanya berisi run |
| Kolom "Pemicu" (A-28) | Kolom sendiri | Di bawah jenis data, bersama rentang tanggal atau nama admin | Tabel tidak menggulir ke samping |
| Kolom "Berubah" (A-28) | Satu angka | Baru, Berubah, Gagal; "Sama" ada di laci detail | Semua angka itu sudah dicatat per run |

---

## 3. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Token tidak pernah ditampilkan, bahkan sebagian; yang tampil hanya masa berlakunya | Security First. Admin tidak butuh nilai token |
| 2 | Izin ditampilkan per scope dengan arti dalam bahasa admin, dan ditegaskan hanya membaca | Admin bisa memastikan sistem tidak menulis ke Accurate (TD-18) |
| 3 | Masalah akun (A-26.2) dan masalah sesi satu database (A-27.3) dibedakan | Satu token untuk semua database. Sama dengan A-02.4 dan A-02.5 |
| 4 | Dialog putuskan menyebut dampak dengan angka dan tidak menjanjikan pencabutan izin di Accurate | Kemampuan pencabutan lewat API Accurate belum diverifikasi |
| 5 | Konfirmasi ketik memakai email akun Accurate | Yang diputus adalah akun, bukan perusahaan |
| 6 | Detail database menjadi halaman penuh `/accurate/database/{id}`. Laci A-02 tetap ada untuk tampilan cepat dan mendapat tautan "Buka detail" | Jadwal, cursor, dan log tidak muat di laci |
| 7 | Cursor ditulis "Diambil sampai (lastUpdate)" dengan penjelasan tumpang tindih | Admin paham kenapa dokumen yang berubah tetap terambil. Nilai tumpang tindih dibaca dari `sync.last_update_overlap_minutes` |
| 8 | Item ditulis "diambil penuh setiap run" | Adapter membaca item tanpa filter perubahan (`ListItems`) |
| 9 | Rekonsiliasi harian dan penuh ditampilkan dari run rekonsiliasi terakhir beserta rentangnya | Jenis rekonsiliasi tidak disimpan, tapi rentang tanggal disimpan per run. Rentang dan jarak dibaca dari `sync.reconcile_window_days`, `sync.full_reconcile_window_days`, `sync.full_reconcile_interval_days` |
| 10 | "Berikutnya" ditulis "sekitar" | Perkiraan dari run terakhir ditambah interval; jadwal tidak menyimpan waktu run berikutnya |
| 11 | Dibatalkan karena batas laju (`RATE_LIMITED`) dibedakan dari Gagal | Sesuai kode I-2: run berhenti dan dicoba lagi, bukan error data |
| 12 | Laci run sebagian menjelaskan bahwa cursor tetap maju dan dokumen gagal tidak terambil sendiri | Perilaku I-2 (`closeRun`: cursor maju untuk SUCCEEDED dan PARTIAL). Admin tidak menunggu sesuatu yang tidak akan terjadi |
| 13 | Error ditulis per dokumen, dengan nomor bila tersimpan dan ID Accurate bila gagal dibaca | Dokumen yang gagal dibaca tidak punya nomor di sistem |
| 14 | "Coba ulang" mengambil ulang satu dokumen. Berhasil: error selesai. Gagal lagi: error baru di run baru | Riwayat percobaan tetap terlihat |
| 15 | Abaikan wajib alasan 5–500 karakter, tanpa persetujuan kedua | Hanya menutup catatan error, tidak mengubah DO atau poin |
| 16 | Payload dibuka di laci dengan peringatan data pribadi, tercatat di audit log, tanpa tombol Salin | Security First |
| 17 | Badge sidebar "Log & error sinkron" = jumlah error terbuka dalam data scope admin | Sama dengan tab Error terbuka |
| 18 | Jadwal diubah per database dalam menit, dengan alasan dan audit log | Interval adalah data admin, bukan nilai di kode |

CSS: komponen baru halaman ini (kartu, statistik, hitungan run, blok JSON) masih di halaman dengan awalan `c-`. Komponen `b-` disalin dari A-02. Tidak ada token atau ikon baru.

---

## 4. Usulan endpoint dan migrasi (I2-10)

Semua di bawah `/api/v1/admin/integrations/accurate`. Respons dan error mengikuti konvensi dokumen 19: envelope, `NOT_FOUND` untuk data di luar scope, dan `VALIDATION_FAILED` dengan `details.fields`. ID run dan error memakai UUID yang dikodekan dari ID internal, sama seperti `recent_runs` di I-2, jadi tidak perlu kolom baru. Semua daftar dibatasi data scope admin (database yang boleh dilihat).

### 4.1 Log dan error

| Operasi | Izin | Isi |
|---|---|---|
| `GET /sync-runs` | `sync_logs:view` | Filter: `database_id` (boleh lebih dari satu), `entity`, `trigger_type`, `status`, `from`, `to` (waktu mulai), `cursor`, `limit` (≤ 100). Item: `id`, `database {id, name}`, `entity`, `trigger_type`, `triggered_by {id, name} \| null`, `range_from`, `range_to`, `status`, `started_at`, `finished_at`, `fetched_count`, `created_count`, `updated_count`, `unchanged_count`, `failed_count`, `error_code`, `error_summary`. Respons: `next_cursor` |
| `GET /sync-runs/{run_id}` | `sync_logs:view` | Item di atas + `errors` (maksimal 50 error dokumen run ini: `id`, `accurate_id`, `document_number`, `error_code`, `message`, `status`) |
| `GET /sync-errors` | `sync_logs:view` | Filter: `status` (bawaan `OPEN`), `database_id`, `entity`, `error_code`, `cursor`, `limit`. Item: `id`, `database {id, name}`, `entity`, `accurate_id`, `document_number` (null bila dokumen tidak tersimpan), `error_code`, `message`, `status`, `run_id`, `created_at`, `resolved_at`, `resolved_by {id, name}`, `resolution_note`, `has_payload`, `can_retry` |
| `GET /sync-errors/{error_id}/payload` | `sync_logs:sync` | `payload` (JSON asli), `fetched_at`, `source`. Setiap panggilan dicatat di audit log. `404 NOT_FOUND` bila payload tidak tersimpan |
| `POST /sync-errors/{error_id}/retry` | `sync_logs:sync` | Wajib `Idempotency-Key`. `202` dengan `run_id`: job MANUAL yang mengambil ulang satu dokumen lewat `GetDeliveryOrder` / `GetSalesInvoice` / `GetSalesReturn`. Berhasil: error menjadi `RESOLVED`. Gagal: error menjadi `RETRIED` dan error baru dibuat di run tersebut. `409 ALREADY_RUNNING` bila run jenis data yang sama sedang berjalan, `409 ACCURATE_DISCONNECTED` bila akun terputus, `422 VALIDATION_FAILED` untuk Customer dan Item (RAL-6) atau error yang tidak terbuka |
| `POST /sync-errors/{error_id}/ignore` | `sync_logs:sync` | Body `{ "reason": 5–500 karakter }`. Error menjadi `IGNORED` dengan `resolution_note`, `resolved_by`, dan `resolved_at`; dicatat di audit log |

`document_number` diambil dari tabel dokumen (DO, faktur, retur) atau dari payload mentah bila tersimpan, tanpa kolom baru. `can_retry` bernilai benar hanya untuk DO, faktur, dan retur yang berstatus `OPEN`. Badge sidebar memakai `GET /sync-errors?status=OPEN&limit=1` dengan `total`; usulan: `total` ditambahkan di respons daftar ini saja.

### 4.2 Koneksi akun dan jadwal

| Operasi | Izin | Isi |
|---|---|---|
| `GET /status` (perluasan) | `accurate.account:view` | Tambah `connected_by {id, name}`, `last_error_at`, `last_error_code`, `database_count {total, active, new}` |
| `POST /disconnect` | `accurate.account:configure` | Body `{ "confirm_email", "reason" }`. `confirm_email` harus sama dengan email akun (`422` bila tidak). Membuat approval baru `ACCURATE_ACCOUNT_DISCONNECT`; `202` dengan `approval_id`. Saat disetujui: token dihapus (kolom terenkripsi dikosongkan), `connection_status = DISCONNECTED`, status aktif database tidak berubah. `409 APPROVAL_ALREADY_PENDING` bila sudah ada pengajuan |
| Callback OAuth (perubahan) | — | Bila sudah ada akun OAuth yang belum diputus dan `accurate_user_id` berbeda, koneksi ditolak dengan `ACCOUNT_MISMATCH` dan admin diarahkan kembali ke A-26 dengan pesan A-26.4 (RAL-1) |
| `PATCH /databases/{database_id}/schedule` | `accurate.databases:configure` | Body `{ "sync_interval_minutes", "reason" }`. Hanya database aktif. Batas minimum dibaca dari pengaturan bila RAL-3 disetujui. Dicatat di audit log; tanpa approval |

### 4.3 Migrasi 0013 (usulan)

```sql
ALTER TABLE sync_record_errors ADD COLUMN resolution_note TEXT
  CHECK (resolution_note IS NULL OR char_length(resolution_note) BETWEEN 5 AND 500);
ALTER TABLE accurate_accounts ADD COLUMN last_connected_by_admin_id BIGINT REFERENCES admin_users(id);
CREATE INDEX sync_runs_started_idx ON sync_runs (started_at DESC, id DESC);
CREATE INDEX sync_record_errors_open_idx ON sync_record_errors (created_at DESC, id DESC) WHERE status = 'OPEN';
-- approval_requests: tambah 'ACCURATE_ACCOUNT_DISCONNECT' ke CHECK action_type (RAL-2)
```

Juga `permissions.yaml`: `ACCURATE_ACCOUNT_DISCONNECT: accurate.account:configure` di peta checker (RAL-2).

---

## 5. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar bingkai | Tidak ada di 14 frame (dicek otomatis di browser). Diperbaiki saat cek: tabel job melebar 168 px dan tabel error 600 px (kolom database digabung ke kolom dokumen, pemicu dipendekkan, pesan dipotong dengan elipsis); kartu izin terlalu tinggi (dua kolom); A-26.2 kelebihan 64 px |
| Tinggi baris | Semua baris tabel 48 px. Baris dengan kode error semula 52 px; chip dan kode dirapatkan |
| Dialog dan laci | Muat di layar 800 px tanpa gulir halaman. Blok JSON menggulir di dalam laci |
| Ukuran huruf | Tidak ada teks kalimat di bawah 12 px |
| Pembaca layar | Tombol ikon berlabel ("Menu lain …", "Tutup"), tab memakai `role="tab"`, dialog berlabel judul, status punya teks |
| Data contoh | Menyambung dengan A-02 (CV EGAFOOD gagal sejak 09.12, berhasil terakhir 08.57; PT CONTOH BARU 312 DO, 842 customer). Error PT EGA MULTI CIPTA (2) cocok dengan tab Error A-27.2, total 3 cocok dengan badge sidebar |

Belum diuji: navigasi keyboard nyata, mode gelap, zoom 200%.

---

## 6. Hal yang perlu keputusan

| # | Butir | Usulan |
|---|---|---|
| RAL-1 | **Satu akun integrasi.** Saat ini callback OAuth menyimpan akun Accurate kedua sebagai akun terpisah, sehingga sebagian database bisa berpindah akun tanpa disadari | Tolak akun berbeda dengan `ACCOUNT_MISMATCH` (A-26.4). Mengganti akun hanya lewat pemutusan yang disetujui. **Mengubah perilaku I-2**, perlu persetujuan |
| RAL-2 | **Maker-checker untuk putuskan akun** (wireframe meminta approval). Jenis approval baru `ACCURATE_ACCOUNT_DISCONNECT` | Ya. Checker: Super Admin lain yang memegang `accurate.account:configure`. Akibat: perlu minimal dua akun dengan izin itu. **Keputusan bisnis** |
| RAL-3 | **Ubah jadwal** tanpa persetujuan kedua, dan batas minimum interval | Tanpa approval (tidak mengubah poin), wajib alasan dan audit. Batas minimum: kunci pengaturan baru `sync.min_interval_minutes` yang diisi di Konfigurasi sistem; tanpa nilai bawaan di kode. Alternatif: tanpa batas minimum |
| RAL-4 | **Hapus "ubah cursor manual"** dari wireframe A-27 | Sinkron ulang rentang tanggal (RDB-2) sudah mencapai hal yang sama dengan approval dan aman diulang. Mengubah cursor langsung bisa melewatkan dokumen tanpa jejak |
| RAL-5 | **Payload dokumen gagal.** (a) Dokumen yang gagal dibaca saat ini tidak disimpan mentah, sehingga payload-nya tidak bisa dilihat. (b) Siapa yang boleh membuka payload | (a) Simpan payload mentah dokumen gagal di `accurate_raw_documents` (tabel yang sama, append-only, data yang sama dengan dokumen yang berhasil). **Mengubah perilaku sinkron I-2.** (b) Hanya pemegang `sync_logs:sync` (Super Admin dan Finance), bukan peran yang hanya melihat log; nomor telepon tidak disamarkan karena dibutuhkan untuk memeriksa data. Alternatif (b): samarkan nomor telepon |
| RAL-6 | **Coba ulang untuk Customer dan Item** | Tidak tersedia. Adapter tidak punya pengambilan satu dokumen untuk customer dan item, dan endpoint detail customer Accurate belum diverifikasi. Item tetap terambil ulang di run berikutnya (dibaca penuh). Customer yang gagal terambil lagi bila diubah di Accurate. Dicek di POC (P-06) |
| RAL-7 | **Detail database sebagai halaman penuh**; tab Customer/DO/Produk program diganti tautan | Setujui (§2, §3 butir 6) |
| RAL-8 | **Usulan endpoint dan migrasi 0013** (§4) | Setujui sebagai rancangan. OpenAPI diubah dan dibangun setelah disetujui, sebelum atau bersama I-3 |
| RAL-9 | Teks baru | "Koneksi akun Accurate" · "Satu akun Accurate untuk semua database" · "Token berlaku sampai … · diperbarui otomatis sebelum habis" · "Izin yang diberikan" · "Semua izin hanya membaca" · "Disarankan" · "akun khusus integrasi" · "Riwayat koneksi" · "Token ditolak" · "Putuskan akun Accurate?" · "Ketik email akun untuk konfirmasi" · "Ajukan pemutusan" · "Anda login sebagai …, bukan akun integrasi" · "Diambil sampai (lastUpdate)" · "diambil penuh setiap run" · "Rekonsiliasi DO" · "Ubah jadwal…" · "Belum tersedia" · "Log & error sinkron" · "Error terbuka" · "Sebagian" · "Dibatalkan" · "Ambil awal" · "Sinkron ulang" · "Coba ulang" · "Abaikan…" · "Lihat payload" · "Berisi data pribadi customer" · "Tidak ada error terbuka" |

Bergantung verifikasi lain:
- **P-06** (kode error dan batas laju Accurate): teks memakai kode internal.
- **POC OAuth**: nama scope, perilaku token, dan apakah Accurate menyediakan pencabutan izin lewat API.
- **Webhook Accurate**: belum diverifikasi; kartu Webhook tetap "Belum tersedia".
- Nama field payload di A-28.5 adalah contoh.

---

## 7. Persetujuan (24 Nov 2026: butir 1–3 disetujui)

**Disetujui** Product Owner pada 24 November 2026, semua butir sesuai usulan. RAL-1, RAL-2, RAL-3, dan RAL-5 dicatat sebagai perubahan aturan di [03 §12](03-phase-2-1-ux-foundation.md). RAL-3 memakai kunci pengaturan baru `sync.min_interval_minutes` yang diisi di Konfigurasi sistem, tanpa nilai bawaan di kode. RAL-5 (b) memakai usulan utama: nomor telepon tidak disamarkan, dan payload hanya untuk pemegang `sync_logs:sync`.

Butir yang disetujui:
1. Empat belas frame hi-fi A-26, A-27, A-28.
2. Koreksi terhadap wireframe dan dokumen sebelumnya (§2), termasuk koreksi I2-9 (e).
3. Usulan RAL-1 sampai RAL-9. RAL-1 dan RAL-5 (a) mengubah perilaku I-2; RAL-2 adalah keputusan bisnis.

## 8. Langkah berikutnya (setelah disetujui)

Membangun layar A-26–A-28 beserta endpoint dan migrasi 0013 (§4) sebagai pelengkap I-2, atau menggabungkannya ke I-3 Mesin poin. Urutannya mengikuti perintah Anda.
