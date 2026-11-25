# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 16)
## Hi-Fi Admin A-29 Approval (kotak masuk maker-checker)

**Tanggal:** 25 November 2026 · **Status:** DISETUJUI oleh Product Owner (25 Nov 2026), termasuk AP-1 sampai AP-12 sesuai usulan
**Dasar:**
- Rencana I-3b ([29](29-rencana-i3b-layar-transaksi-program.md)) butir I3b-2: hi-fi A-29 dikerjakan setelah I-3b1 disetujui, dan layarnya dibangun bersama I-3b2.
- Fondasi desktop ([11](11-phase-2-2-admin-design-system.md)), pola daftar + panel A-15 ([27](27-phase-2-2-hifi-admin-monitoring-do-tinjau.md)), dialog aktivasi A-02.6 (dokumen 15), dan A-19.3 "Tinjau di Approval" ([28](28-phase-2-2-hifi-admin-program-poin.md), keputusan 5: Setujui/Tolak hanya di A-29). Semuanya sudah disetujui.
- Wireframe A-29 (Phase 2.1, `wireframes/admin-lowfi-3.html`).
- Mesin approval yang sudah berjalan sejak I-1. Perilaku yang digambar dicek ke kode: `backend/internal/admin/approvals.go` (siapa melihat, siapa boleh memutuskan, validasi ulang saat Setujui, catatan tolak 5–500 karakter, batal oleh pengaju), executor di `backend/internal/integration/approvals.go` dan `backend/internal/transactions/` (isi perbandingan per jenis, `INSUFFICIENT_BALANCE`), migrasi `0008_approval_notification.sql`, peta checker `approval_checker_permission` dan izin per role di `backend/api/permissions.yaml`.
- Kontrak `GET/POST /admin/approvals…` yang sudah ada ([19](19-phase-3-3-kontrak-api.md) §5.2, `backend/api/openapi.yaml`).

**File:** [design/hifi-admin-approval.html](../design/hifi-admin-approval.html)

Belum ada kode yang diubah. Endpoint dan migrasi di §4 disetujui sebagai rancangan; OpenAPI dan kode diubah saat layarnya dibangun (I-3b2).

---

## 1. Frame (8, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-29.1 | Menunggu saya | Rudi Hartono (Super Admin). Tiga pengajuan, terlama dulu, dengan umur pengajuan. Panel adjustment poin DO-2026-00125: perbandingan saldo siap ditukar dan adjustment manual, alasan pengaju, tautan ke DO, catatan penyetuju, Tolak/Setujui |
| A-29.2 | Aturan poin | Versi 2 (dari A-19): perbandingan Versi 1 lawan Versi 2 per kategori, batas persetujuan 31 Des 2026 |
| A-29.3 | Aktivasi database | PT CONTOH BARU: perbandingan status, jadwal, tanggal awal; bagian "Setelah disetujui" (sinkron mulai, poin tetap dijeda) |
| A-29.4 | Tolak pengajuan | Dialog dengan alasan wajib 5–500 karakter dan dampaknya |
| A-29.5 | Gagal dijalankan | Setujui ditolak backend karena saldo member tinggal 30.000; pengajuan tetap menunggu, Setujui nonaktif, arahan ke Tolak |
| A-29.6 | Diajukan saya | Sari Puspita (Finance) sebagai pengaju: dua menunggu, dua sudah diputuskan; panel tanpa Setujui, dengan jejak dan "Batalkan pengajuan…" |
| A-29.7 | Riwayat | Disetujui, ditolak, dibatalkan pengaju, dan dibatalkan sistem; panel versi 2 lama yang batal otomatis dengan salinan perbandingannya |
| A-29.8 | Kosong | Tidak ada yang menunggu keputusan; toast hasil keputusan terakhir; badge sidebar hilang |

Tidak digambar:
- Jenis lain (abaikan DO berpoin, tautkan retur, nonaktifkan database, sinkron ulang rentang, putuskan akun, produk program, program). Bentuk panelnya sama: ringkasan, perbandingan, pengajuan, objek. Label datanya ada di §3 keputusan 7.
- Konfirmasi "Batalkan pengajuan" (dialog pendek dengan satu tombol, sama dengan dialog lain).
- Keadaan memuat dan galat jaringan (mengikuti pola A-15 yang sudah dibangun).

---

## 2. Koreksi terhadap wireframe

| Butir | Wireframe | Hi-fi | Alasan |
|---|---|---|---|
| Kolom daftar | Diajukan · Jenis · Ringkasan · Pengaju | Diajukan (dengan umur) · Jenis · Ringkasan + perusahaan · Pengaju | Perusahaan selalu tampil di setiap layar yang menyangkut data per database (sama dengan A-13, A-15, A-28). Pengajuan tanpa database menulis "Semua perusahaan" |
| Kolom tabel perbandingan | Field · Sekarang · Diajukan | Data · Sekarang · Setelah disetujui | Backend mengirim `before` dan `after` yang dihitung dari data saat dibuka. "Setelah disetujui" menyebut artinya dengan tepat. Untuk aturan poin: Versi 1 · Versi 2 |
| Nama baris perbandingan | Nama field | Label bahasa admin ("Poin siap ditukar Toko Makmur") | Field teknis tidak dimengerti checker (§3 keputusan 7) |
| Catatan penyetuju | Satu kolom untuk Setujui dan Tolak | Opsional di footer panel untuk Setujui; wajib di dialog untuk Tolak | Sesuai validasi backend: catatan setuju opsional (maks. 500), catatan tolak wajib 5–500 |
| Tab "Menunggu saya (3)" | Angka di tab | Angka di tab dan badge sidebar menu Approval | Sama dengan Perlu ditinjau. Butuh hitungan dari backend (AP-1) |
| "Pengaju tidak bisa menyetujui pengajuannya sendiri" | Teks di bawah tombol | Pengajuan sendiri tidak muncul di Menunggu saya; di Diajukan saya panelnya tanpa Setujui dan menyebut siapa yang akan memutuskan | Lebih jelas daripada tombol yang selalu ditolak. Backend tetap menolak dengan `MAKER_CANNOT_APPROVE` |
| Riwayat | Tab tanpa isi | Hasil, siapa yang memutuskan, pembatalan sistem dibedakan, perbandingan dari salinan | Pengajuan yang selesai harus bisa diperiksa ulang (AP-5, AP-6) |

---

## 3. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Tiga tab: **Menunggu saya** (menunggu, bukan buatan sendiri, izin checker sesuai jenis, dalam data scope), **Diajukan saya** (semua pengajuan sendiri, menunggu dulu), **Riwayat** (yang sudah selesai dan terlihat oleh admin ini) | Mengikuti wireframe. Isi tab pertama sama dengan `can_decide` yang sudah dihitung backend |
| 2 | Menunggu saya diurutkan **terlama dulu**, dengan umur pengajuan | Antrean kerja, sama dengan A-15 (RX-1) |
| 3 | Panel 480 px untuk layar ini (variabel `--a-panel`), bukan 400 px | Tabel perbandingan tiga kolom terlalu sempit di 400 px. Tidak ada token baru |
| 4 | Urutan isi panel: kalimat ringkasan dan perusahaan, **perbandingan**, (dampak bila ada), pengajuan dan alasan, objek | Checker membaca apa yang berubah dulu. Alasan pengaju sebelum tautan objek |
| 5 | Catatan penyetuju dan tombol tetap di footer panel | Selalu terlihat walau isi panel bergulir |
| 6 | **Setujui tanpa dialog konfirmasi**; Tolak lewat dialog dengan alasan wajib | Tabel perbandingan sudah menjadi konfirmasi. Tombol berubah menjadi "Menjalankan…" selama proses. Tolak butuh teks wajib, jadi dialog |
| 7 | Label baris perbandingan dan nilai enum dipetakan di frontend per jenis: `member_available_points` → "Poin siap ditukar {member}", `do_manual_adjustment_points` → "Adjustment manual {No. DO}", `integration_status` → "Status integrasi" (`ACTIVE` → Aktif), `sync_interval_minutes` → "Jadwal sinkron", `backfill_from_date` → "Ambil dokumen sejak", `processing_status` → "Status poin DO", `frozen_points` → "Poin dibekukan", `delivery_order` → "DO asal", `do_target_points` → "Poin DO", `point_processing_status` → "Perhitungan poin", `range` → "Rentang tanggal", `connection_status` → "Status koneksi", `active_databases_stopped` → "Database aktif yang berhenti". Field yang belum punya label tampil dengan nama aslinya dalam huruf mono, tidak disembunyikan | Teks UI, bukan data bisnis. Field baru tidak pernah hilang dari pandangan checker |
| 8 | Bagian "Setelah disetujui" untuk aksi yang memulai proses (aktivasi, nonaktifkan, sinkron ulang rentang, putuskan akun) | Isinya sama dengan dialog yang dilihat pengaju (A-02.6), sehingga keduanya membaca hal yang sama |
| 9 | Gagal dijalankan ditampilkan di panel: penyebab dalam bahasa admin, perbandingan dihitung ulang, Setujui nonaktif dengan alasan, arahan ke Tolak | Backend membatalkan seluruh transaksi dan pengajuan tetap menunggu. Kode teknis tidak ditampilkan |
| 10 | Setelah Setujui atau Tolak: toast hasil, baris keluar dari antrean, panel pindah ke pengajuan berikutnya | Sama dengan A-15 |
| 11 | Pengaju melihat jejak (diajukan → menunggu → diputuskan, dengan catatan) dan siapa yang akan memutuskan **menurut izin**, tanpa nama orang | Nama penyetuju belum pasti sampai ada yang memutuskan |
| 12 | Tautan objek per jenis entitas: `delivery_order` → Detail DO, `accurate_database` → Detail database, `accurate_account` → Koneksi akun. Retur (`sales_return`) belum punya halaman, jadi tautannya ke DO asal di payload | Memakai rute yang sudah ada |
| 13 | Komponen baru di halaman berawalan `q-` (ringkasan, tabel perbandingan, kartu objek, jejak, footer catatan). `c-`, `b-imp`, `m-st` disalin dari hi-fi sebelumnya | Kandidat `egafood-admin.css` saat dibangun. Tidak ada token atau ikon baru |

---

## 4. Usulan endpoint dan migrasi

### 4.1 `GET /admin/approvals` (perluasan endpoint yang ada)

| Parameter / field | Usulan | Untuk |
|---|---|---|
| `tab` | `TO_DECIDE` (menunggu dan `can_decide`), `MINE` (buatan saya, semua status), `HISTORY` (bukan PENDING). Parameter `status`, `action_type`, `mine` tetap berlaku | Tiga tab (AP-1) |
| Urutan | `TO_DECIDE`: `created_at` naik. `MINE`: seperti sekarang (menunggu dulu, terbaru dulu). `HISTORY`: `decided_at` turun | AP-2 |
| `database_id` | Filter perusahaan, dibatasi data scope | Chip Perusahaan (AP-3) |
| `decided_from`, `decided_to` | Rentang tanggal untuk `HISTORY`, bawaan 30 hari terakhir | Chip Diputuskan (AP-3) |
| `meta.counts` | `{ TO_DECIDE, MINE_PENDING }`, dihitung dengan aturan terlihat yang sama | Angka tab dan badge sidebar (AP-4) |
| `checker_permission` di `ApprovalRequest` | Izin checker jenis itu, diambil dari `approval_checker_permission` | Teks "akan diputuskan admin dengan izin …" tanpa peta ganda di frontend |
| `cancelled_by`, `cancel_reason` di `ApprovalRequest` | `MAKER` atau `SYSTEM`, dan alasan pembatalan | Riwayat (AP-6) |

Detail `GET /admin/approvals/{id}`: untuk pengajuan yang sudah selesai, `diff` diisi dari salinan yang disimpan (AP-5), bukan dihitung dari data sekarang.

### 4.2 Migrasi (ditambahkan ke migrasi 0015 I-3b2, usulan)

```sql
ALTER TABLE approval_requests
  ADD COLUMN decision_diff  JSONB,                                    -- salinan perbandingan saat ditutup (AP-5)
  ADD COLUMN cancelled_by   TEXT CHECK (cancelled_by IN ('MAKER','SYSTEM')),
  ADD COLUMN cancel_reason  TEXT,
  ADD CONSTRAINT approval_cancel_ck CHECK ((status = 'CANCELLED') = (cancelled_by IS NOT NULL));
CREATE INDEX approval_requests_decided_idx ON approval_requests (decided_at DESC) WHERE status <> 'PENDING';
```

`decision_diff` ditulis dalam transaksi yang sama dengan keputusan: saat Setujui dihitung sebelum executor berjalan, saat Tolak dan Batal dihitung saat itu. Belum ada data produksi, jadi tidak ada baris lama tanpa salinan.

### 4.3 Admin

- Rute tetap `/sistem/approval` (sudah ada di `nav.ts`), dengan `?id=<uuid>` untuk membuka pengajuan langsung (AP-7). Tab dipilih dari status pengajuan itu.
- Badge sidebar baru `approvals_to_decide`, diambil seperti `review_open`: `GET /approvals?tab=TO_DECIDE&page_size=1`, baca `meta.counts.TO_DECIDE`.

---

## 5. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar bingkai | Tidak ada di 8 frame (dicek otomatis di browser). Diperbaiki saat cek: panel 400 px membuat kolom "Setelah disetujui" terpotong (panel dilebarkan ke 480 px), catatan penyetuju tenggelam di bawah gulir (dipindah ke footer), jarak catatan galat dan judul panel A-29.5 |
| Gulir | Tidak ada gulir ke samping. Isi panel A-29.2 dan A-29.3 bergulir di dalam panel (lebih tinggi 70–100 px); footer tetap terlihat |
| Ukuran huruf | Tidak ada teks kalimat di bawah 12 px |
| Pembaca layar | Tombol ikon berlabel ("Salin tautan pengajuan", "Tutup panel"), tab memakai `role="tab"`, dialog berlabel judul, status punya teks dan ikon, toast `role="status"` |
| Konsol | Tidak ada galat; semua ikon ditemukan |
| Data contoh | Menyambung dengan A-02.6 (PT CONTOH BARU, Database ID 1203402, 15 menit, 1 Nov 2026), A-15.2 (Toko Makmur 885.000 → 865.000 setelah penautan RT-2026-0019), A-19 (versi 2 diajukan Sari Puspita 24 Nov, Distributor 10% → 12%). Izin Finance dicek ke `permissions.yaml`: Sari tidak bisa memutuskan aktivasi database dan aturan poin, jadi badge-nya 0 di A-29.6 |
| Perbandingan | Baris yang digambar untuk adjustment dan aktivasi sama dengan yang dikirim executor sekarang. Perbandingan aturan poin dan program adalah usulan untuk executor I-3b2 |

Belum diuji: navigasi keyboard nyata, mode gelap, zoom 200%.

---

## 6. Hal yang perlu keputusan

| # | Butir | Usulan |
|---|---|---|
| AP-1 | **Parameter `tab` dan hitungan `meta.counts`** di daftar approval (§4.1) | Setujui. Tanpa ini tab Menunggu saya harus menyaring di browser dan badge tidak bisa dihitung |
| AP-2 | **Urutan per tab**: Menunggu saya terlama dulu, Riwayat terbaru diputuskan dulu | Setujui. Sekarang semua tab terbaru dulu |
| AP-3 | **Filter perusahaan dan rentang tanggal keputusan** | Setujui. Riwayat bawaan 30 hari terakhir |
| AP-4 | **Badge sidebar Approval** = jumlah Menunggu saya | Setujui. Badge hilang saat 0 |
| AP-5 | **Salinan perbandingan saat pengajuan ditutup** (`decision_diff`) | Ya. Tanpa salinan, Riwayat akan menampilkan "sekarang" yang sudah berubah dan menyesatkan. Alternatif: Riwayat tanpa perbandingan, hanya ringkasan dan payload |
| AP-6 | **Pembatalan oleh sistem dibedakan dari pembatalan pengaju** (`cancelled_by`, `cancel_reason`) | Ya. Dipakai job PP-2 (pengajuan aturan dan program yang lewat tanggal berlaku) |
| AP-7 | **Tautan langsung** `/sistem/approval?id=…` | Ya. Dipakai tombol salin di panel, tombol "Lihat pengajuan"/"Tinjau di Approval" di A-19, dan penanda "menunggu persetujuan" yang sudah ada di Database, Detail database, Koneksi akun, Detail DO, dan Perlu ditinjau |
| AP-8 | **Setujui tanpa dialog konfirmasi** (§3 keputusan 6) | Ya. Alternatif: dialog konfirmasi hanya untuk aksi yang menghentikan proses (nonaktifkan database, putuskan akun) |
| AP-9 | **Field `checker_permission`** di `ApprovalRequest` | Ya. Sumbernya tetap satu (`permissions.yaml`) |
| AP-10 | **Label perbandingan per jenis** (§3 keputusan 7), field tanpa label tampil dengan nama aslinya | Setujui |
| AP-11 | Koreksi wireframe (§2) dan panel 480 px | Setujui |
| AP-12 | Teks baru | "Approval" · "Menunggu saya" · "Diajukan saya" · "Riwayat" · "menunggu {umur}" · "Semua perusahaan" · "Sekarang" · "Setelah disetujui" · "Dihitung dari data saat ini, bukan saat diajukan." · "Setelah disetujui" (bagian dampak) · "Catatan penyetuju (opsional)" · "Tolak…" · "Setujui" · "Menjalankan…" · "Tolak {jenis} {objek}?" · "Alasan penolakan" · "Tidak bisa dijalankan: …" · "Pengajuan masih menunggu dan tidak ada yang berubah." · "Pengajuan Anda sendiri tidak bisa Anda setujui." · "Batalkan pengajuan…" · "Jejak" · "Dibatalkan otomatis." · "Dibatalkan pengaju" · "Sistem · lewat tanggal berlaku" · "Tidak ada yang menunggu keputusan Anda" · "{jenis} {objek} disetujui dan dijalankan." · Label jenis: Adjustment poin, Adjustment poin DO, Lepas mapping, Aturan poin, Pembatalan poin tertunda massal, Klaim mapping di atas ambang, Aktivasi database, Nonaktifkan database, Sinkron ulang rentang, Putuskan akun Accurate, Abaikan DO berpoin, Tautkan retur, Program, Produk program |

Tidak ada perubahan business logic: siapa boleh melihat, siapa boleh memutuskan, validasi ulang saat Setujui, dan aturan catatan tetap seperti kode sekarang. AP-5 dan AP-6 hanya menambah catatan; AP-1 sampai AP-3 hanya cara menyaring dan mengurutkan.

---

## 7. Persetujuan (25 Nov 2026: butir 1–3 disetujui)

**Disetujui** Product Owner pada 25 November 2026 ("Setujui semua"), semua butir sesuai usulan. AP-5 memakai usulan utama (salinan perbandingan `decision_diff`, bukan Riwayat tanpa perbandingan). AP-8 memakai usulan utama (Setujui tanpa dialog konfirmasi untuk semua jenis). AP-5 dan AP-6 dicatat sebagai perubahan aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Butir yang disetujui:
1. Delapan frame hi-fi A-29.
2. Koreksi terhadap wireframe (§2).
3. Usulan AP-1 sampai AP-12, termasuk endpoint dan kolom migrasi di §4 sebagai rancangan.

## 8. Langkah berikutnya (setelah disetujui)

I-3b2 (rencana dokumen 29): A-19–A-21, A-02.7, migrasi 0015, dan layar A-29 dengan perubahan §4. Dimulai setelah Anda mengatakan "Mulai".
