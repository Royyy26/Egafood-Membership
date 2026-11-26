# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-4b
## Aplikasi member kelompok pendaftaran (Flutter), layar admin A-14, dan perubahan HD-13

**Tanggal:** 26 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 26 November 2026, termasuk I4b-1 sampai I4b-12

**Dasar:**
- Rencana I-4 ([33](33-rencana-i4-member-mapping.md)) §3, disetujui 25 Nov 2026 termasuk I4-1–I4-10.
- Implementasi I-4a ([34](34-implementasi-i4a-member-mapping.md)), disetujui 25 Nov 2026 termasuk I4a-1–I4a-15.
- Hi-fi aplikasi member kelompok pendaftaran (`design/hifi-*.html`, Phase 2.2) dan hi-fi M-09b dan A-14 ([35](35-phase-2-2-hifi-dokumen-tambahan-belum-diklaim.md)), disetujui 26 Nov 2026 termasuk HD-1–HD-13.
- Arsitektur aplikasi [17 §3–§4](17-phase-3-1-arsitektur-teknis.md), kontrak [19](19-phase-3-3-kontrak-api.md) (`backend/api/openapi.yaml`).

**Lokasi kode:** `D:\Egafood-Membership`, cabang `i-1/fondasi`. Perubahan sejak commit 87014ac (I-4a, hi-fi 35, dan seluruh I-4b) belum di-commit.

---

## 1. Ringkasan

I-4b membangun aplikasi member Flutter sampai akun pelanggan terhubung, ditambah layar admin A-14 dan perubahan HD-13 yang disetujui di dokumen 35.

| Bagian | Hasil |
|---|---|
| Aplikasi member (`mobile/`) | Pengenalan 3 slide, masuk dengan OTP (termasuk kode salah, kedaluwarsa, terkunci, akun diblokir), daftar tiga kategori, tiga jalur hubungkan akun pelanggan, status pengajuan (diverifikasi, dokumen diminta, ditolak, terhubung), kirim dokumen tambahan, dan Beranda M-10a berisi status mapping |
| Client API Dart | Di-generate dari `openapi.yaml` oleh generator di repo (I4b-3), 24 operasi member. Tidak ditulis tangan |
| Tema | Token warna, tipografi, bayangan, ikon, dan ilustrasi di-generate dari `design/egafood-ui.css` dan hi-fi |
| Backend | Endpoint baru `GET /membership/companies` (I4b-2), `GET /admin/unclaimed` dan ekspornya (dokumen 35 §4), filter `accurate_customer_id` dan `sort` di daftar DO, kiriman ulang dokumen dijawab 200 (HD-13), kunci konfigurasi `unclaimed.deadline_warning_days` (HD-7) |
| Admin A-14 | Transaksi belum diklaim per customer: ringkasan, filter, tabel, panel detail, ekspor CSV untuk tim sales. Hanya lihat (HD-6) |

---

## 2. Yang dibangun

### 2.1 Aplikasi member (`mobile/`)

Flutter 3.50.1 dengan Riverpod 3, go_router 18, dio 5, flutter_secure_storage, flutter_svg, dan image_picker. Kode tulisan tangan sekitar 4.300 baris; kode hasil generator sekitar 2.100 baris.

| Layar | Rute | Isi |
|---|---|---|
| M-02 Pengenalan | `/onboarding` | 3 slide, Lewati/Lanjut/Mulai. Ditandai selesai di penyimpanan aman |
| M-03 Masuk atau daftar | `/masuk` | Nomor HP +62, validasi saat tombol ditekan, kirim kode lewat WhatsApp |
| M-04 Kode OTP | `/masuk/kode` | 6 kotak, verifikasi otomatis saat lengkap, "Sisa N percobaan", keadaan kedaluwarsa, hitung mundur kirim ulang, "Kirim lewat SMS" setelah jeda, dialog akun diblokir |
| M-04 Terkunci | `/masuk/terkunci` | Hitung mundur dari `Retry-After`, "Coba lagi" aktif setelah habis, "Gunakan nomor lain" |
| M-05 Kategori | `/daftar/kategori` | Distributor, Agen, Pelanggan |
| M-06 Profil | `/daftar/profil` | Kolom sesuai kategori (I4b-6), persetujuan S&K dan Kebijakan Privasi, gulir ke kesalahan pertama |
| M-07 Pilih jalur | `/akun-pelanggan` | Cari dengan nomor HP (disarankan), masukkan No. Pelanggan, verifikasi manual, "Nanti saja" |
| M-08 Hasil HP | `/akun-pelanggan/hp` | Kartu kandidat dengan perusahaan, nama dan nomor disamarkan, pilih satu atau lebih (I4b-9) |
| M-08 Tidak ditemukan | `/akun-pelanggan/tidak-ditemukan` | Arahkan ke No. Pelanggan atau verifikasi manual |
| M-07b No. Pelanggan | `/akun-pelanggan/no-pelanggan` | Termasuk pilih perusahaan bila nomor ada di lebih dari satu database (`NEEDS_DATABASE_CHOICE`) |
| M-07c Verifikasi manual | `/akun-pelanggan/manual` | Perusahaan dari `GET /membership/companies`, No. Pelanggan (I4a-4), 1–3 foto, dialog konflik bila customer sedang diproses |
| M-09 Status | `/status/:id` | Diverifikasi, dokumen diminta (pesan admin, batas kirim), ditolak (alasan, "Ajukan ulang"), terhubung, keadaan lain netral |
| M-09b Kirim dokumen | `/status/:id/dokumen` | Ringkasan permintaan, foto 1–3, catatan 0/500, tombol mengikuti keadaan unggah, dialog 409 bila status berubah |
| M-09b Terkirim | `/status/:id/terkirim` | Linimasa 4 langkah dengan "Baru saja" |
| M-10a Beranda | `/beranda` | Salam, kartu aksi sesuai prioritas, daftar "Akun pelanggan Anda" (I4b-11) |

Bagian inti:

| Berkas | Isi |
|---|---|
| `lib/core/session.dart` | Sesi: access token hanya di memori, refresh token dan ID perangkat di penyimpanan aman. Interceptor menambah Bearer dan menyegarkan token sekali saat 401; penyegaran tunggal untuk permintaan bersamaan |
| `lib/core/api/api_error.dart` | Membaca amplop galat kontrak (`code`, `details`, `Retry-After`, `request_id`) menjadi pesan berbahasa Indonesia |
| `lib/core/config.dart`, `config/*.json` | Alamat API, versi S&K dan privasi, versi aplikasi dari `--dart-define-from-file` (I4b-8) |
| `lib/design/` | `theme.dart`, `widgets.dart` (tombol, kolom, kartu pilihan, linimasa, dialog, dsb.), `generated/` (token dan ikon) |
| `lib/features/link/evidence_upload.dart` | Unggah bukti: cek jenis dari byte awal berkas, batas ukuran dari kontrak, tiket `createEvidenceUpload`, PUT ke URL bertanda tangan, progres, ubin gagal |
| `tool/gen_api.dart`, `tool/gen_design.dart` | Generator. `--check` gagal bila hasil berbeda dari sumber |
| `tool/serve_web.py` | Server pengembangan web: menyajikan `build/web` dan meneruskan `/api/*` ke backend lokal, hanya di 127.0.0.1 |

### 2.2 Backend

| Berkas | Isi |
|---|---|
| `internal/mapping/member.go` | `GET /membership/companies` (I4b-2). HD-13: kiriman ulang dokumen dengan `upload_ids` yang sama dijawab dengan status saat ini tanpa menulis apa pun |
| `internal/transactions/unclaimed.go` | `GET /admin/unclaimed` (ringkasan, filter, urutan batas klaim terdekat) dan `GET /admin/unclaimed/export` (CSV, I4b-7). Accrual hasil unmapping dipisah (I4b-1) |
| `internal/transactions/list.go` | Daftar DO: filter `accurate_customer_id` (wajib bersama `database_id`) dan `sort` |
| `internal/admin/settings.go` | Kunci `unclaimed.deadline_warning_days` (HD-7, opsional, 1–365) |

### 2.3 Admin (Next.js)

| Berkas | Isi |
|---|---|
| `app/(app)/transaksi/belum-diklaim/` | A-14: 4 angka ringkasan, filter perusahaan, HP di Accurate, batas klaim, tabel per customer, panel detail berisi DO tertua dulu, penanda DO yang dilepas dari mapping (I4b-1) |
| `app/api/export/belum-diklaim/route.ts` | Proksi ekspor CSV (I4b-7) |
| `transaksi/do/DoListScreen.tsx` | Menerima tautan dari A-14 (`database_id`, `accurate_customer_id`, `point_status`) sebagai chip filter customer |
| `lib/nav.ts`, `components/Shell.tsx` | Menu Transaksi → Belum diklaim |

### 2.4 Kontrak (`openapi.yaml`)

- Baru: `GET /membership/companies`, `GET /admin/unclaimed`, `GET /admin/unclaimed/export`.
- Daftar DO: parameter `accurate_customer_id` dan `sort`.
- Kode galat baru `EXPORT_TOO_LARGE` (422, `details.max_rows`) dicatat di [19](19-phase-3-3-kontrak-api.md).

---

## 3. Cara menjalankan aplikasi web untuk pemeriksaan

```
cd mobile
flutter build web --dart-define-from-file=config/dev-web.json
python tool/serve_web.py          # http://127.0.0.1:18092, /api diteruskan ke 127.0.0.1:18080
```

Backend tidak memakai CORS. Halaman dan API dibuat satu origin lewat proksi. `DEV_REWRITE_ORIGIN` mengarahkan URL unggah dari backend lokal ke proksi yang sama. Build Android memakai file config lain dengan `API_BASE_URL` lengkap (`mobile/config/README.md`).

---

## 4. Keputusan yang perlu persetujuan

| No | Keputusan | Alasan |
|---|---|---|
| I4b-1 | **DO yang dilepas dari mapping yang dicabut ditandai terpisah di A-14, dan cara menetapkannya ke member belum diputuskan.** Tidak dihitung di potensi poin dan tidak diklaim otomatis (MP-6). A-14 tetap hanya lihat (HD-6). Layar menulis "perlu ditetapkan admin" dan "dibangun di tahap terpisah" | MP-6 menyebut admin menetapkannya lewat layar belum diklaim, sedangkan HD-6 membuat layar itu hanya lihat. Atas arahan Anda ("tandai saja, tetapkan nanti"), konflik ini dicatat dan belum diselesaikan. Sampai diputuskan, DO tersebut tidak punya jalur klaim |
| I4b-2 | **Endpoint baru `GET /membership/companies`** untuk pilihan perusahaan di M-07c: database berstatus ACTIVE, urut nama, hanya ID publik dan alias | Kontrak member belum punya daftar perusahaan. Nama perusahaan tidak boleh ditulis di aplikasi |
| I4b-3 | **Client API Dart dari generator di repo** (`tool/gen_api.dart`), bukan paket generator luar. Enum punya nilai cadangan `unknown`, batas field kontrak (panjang, ukuran, jumlah) menjadi konstanta, `--check` mendeteksi hasil yang usang | Tanpa unduhan tambahan, hasil bisa ditinjau, dan batas validasi aplikasi selalu sama dengan kontrak |
| I4b-4 | **Font Inter dan Montserrat (variable TTF) disimpan di repo** bersama lisensi OFL | Aplikasi tidak bergantung pada unduhan font saat dijalankan |
| I4b-5 | **M-02 tanpa angka poin**: "Setiap pembelian Maizenaku yang tercatat di Egafood otomatis menjadi poin." Teks slide 2 dan 3 disusun dari teks hi-fi yang sudah disetujui | Besaran poin berasal dari program yang bisa berubah. Angka di layar pengenalan akan menjadi data bisnis tertulis di kode |
| I4b-6 | **Pemetaan kolom pendaftaran:** Agen = nama toko → `company_name`, pemilik → `name`, nama distributor (opsional, teks bebas) → `distributor_name_text`; Distributor = perusahaan → `company_name`, PIC → `name` dan `pic_name`, wilayah → `distribution_area`; Pelanggan = nama → `name`. Alamat wajib di ketiga kategori. Email tidak diminta | Kontrak belum punya email dan belum punya pencarian distributor. Kategori final tetap ditentukan admin (G-18) |
| I4b-7 | **Ekspor A-14:** maksimal 50.000 baris per file (lebih dari itu 422 `EXPORT_TOO_LARGE` dengan `details.max_rows`), dicatat di audit sebelum file dikirim, tanpa data kontak (HD-10). Proksi BFF memeriksa `Sec-Fetch-Site` dan token CSRF. Tombol "Salin tautan" di panel tidak dibuat | Batas mencegah ekspor yang membebani server. Browser tidak mengirim `Origin` pada GET satu origin, jadi `Sec-Fetch-Site` menggantikannya. Panel belum punya URL sendiri untuk disalin |
| I4b-8 | **Versi S&K dan Kebijakan Privasi dibaca dari config build.** Nilai uji lokal `draf-2026-11`. Teks S&K dan Privasi tampil tebal tanpa tautan | Teks resmi belum ada (CL-6). Versi yang disimpan saat mendaftar harus mengikuti dokumen yang benar-benar ditampilkan |
| I4b-9 | **M-08: tidak ada kandidat yang tercentang otomatis.** Member memilih sendiri; tombol "Pilih akun Anda" nonaktif sampai ada pilihan | Satu nomor HP bisa terhubung ke beberapa customer milik orang lain (mis. nomor toko bersama). Centang otomatis mendorong member mengklaim akun yang bukan miliknya |
| I4b-10 | **Teks dan elemen yang disesuaikan karena data belum ada** (§5) | Mengikuti aturan "jangan mengarang data" |
| I4b-11 | **M-10a:** salam, satu kartu aksi menurut prioritas (dokumen diminta → sedang diverifikasi → ditolak bila belum ada yang terhubung → ajakan hubungkan bila belum ada yang terhubung), dan daftar "Akun pelanggan Anda" dengan status dan tombol "Tambah". Tanpa saldo, reward, dan navigasi bawah | Rencana I-4 §3: Beranda lengkap dibangun di I-6. Daftar akun dibutuhkan agar member bisa membuka status setiap pengajuan dan menambah akun |
| I4b-12 | **ID paket sementara `com.egafood.egafood_membership`**. Build web hanya untuk pemeriksaan dan mengirim `platform: ANDROID` | ID final mengikuti akun Play Console (belum ada). Kontrak hanya mengenal ANDROID dan IOS |

---

## 5. Penyesuaian terhadap hi-fi (I4b-10)

| Bagian | Hi-fi | Di aplikasi | Alasan |
|---|---|---|---|
| Tombol bantuan (M-03, M-04 terkunci, Beranda) | Ada | Tidak ada | Belum ada data kontak bantuan di API atau konfigurasi |
| M-04 terkunci | Menyebut jumlah percobaan | Teks umum tanpa angka | Jumlah percobaan dari konfigurasi; jawaban terkunci hanya membawa `Retry-After` |
| M-05 kategori | Teks penjelasan | Teks hi-fi apa adanya | Belum ada endpoint konfigurasi teks kategori |
| M-06 Agen | Pencarian distributor | Teks bebas | Belum ada API pencarian distributor |
| M-07c | Kolom catatan | Tidak ada | Hi-fi final tidak memuatnya; kontrak menerima tanpa catatan |
| M-09 diverifikasi | Estimasi waktu | Tidak ada | SLA verifikasi belum diputuskan (OBD-36) |
| M-09 ditolak | Tanggal keputusan | Tanpa tanggal | Kontrak belum punya waktu keputusan |
| M-09 terhubung | Ringkasan DO dan poin | Tidak ada | Dibangun bersama Beranda di I-6 |
| Lembar "Tambah foto" | Tidak ada di hi-fi | Kamera memakai ikon `i-plus`, galeri `i-grid` | Set ikon desain belum punya ikon kamera |

---

## 6. Pemeriksaan

### 6.1 Uji otomatis

| Pemeriksaan | Hasil |
|---|---|
| `flutter analyze` | Tidak ada masalah |
| `flutter test` (normalisasi nomor HP, deteksi jenis gambar, hitung mundur) | 3 lulus |
| `dart run tool/gen_api.dart --check`, `tool/gen_design.dart --check` | Hasil generator sesuai sumber |
| `go build ./...`, `go vet` paket member dan mapping | Lulus |
| `go test` mapping, members, transactions, points, admin (DB uji lokal) | Lulus, termasuk uji `/membership/companies`, HD-13, `/admin/unclaimed`, dan ekspor |

### 6.2 Demo lokal (API 18080 + worker, DB `egafood_ui`, aplikasi web 360 × 800, admin 1440 × 900)

Data customer di DB demo adalah data contoh ("Toko Contoh"). OTP dibaca dari log.

1. Pengenalan 3 slide → M-03 nomor tidak valid → kode salah ("Sisa 2 percobaan") → kode benar → M-05 → M-06 semua kesalahan → daftar Agen → Beranda kartu ajakan.
2. M-07 jalur HP tanpa hasil → "Akun belum ditemukan". M-07b C-01005 → M-09 diverifikasi. Muat ulang halaman: sesi tetap.
3. M-07c: daftar perusahaan dari API, unggah foto, dialog konflik untuk customer yang dipegang member lain, lalu C-06003 di PT CONTOH BARU → M-09 diverifikasi.
4. Admin A-03 meminta dokumen untuk C-06003 → Beranda "Tim Egafood meminta dokumen tambahan" → M-09b status → kirim 1 foto dan catatan → "Dokumen terkirim" → pengajuan kembali ke antrean A-03.
5. Admin menolak C-01005 → status ditolak dengan alasan dan "Ajukan ulang". Admin menyetujui C-06003 → Beranda menampilkan "Terhubung" tanpa kartu aksi, status M-09 terhubung.
6. Daftar Distributor dengan nomor baru → langsung ke M-07; `company_name`, `pic_name`, dan `distribution_area` tersimpan di DB.
7. Daftar Pelanggan dengan nomor yang ada di data customer → M-08 menampilkan 4 kandidat dengan data disamarkan → pilih 1 → M-09 diverifikasi.
8. A-14 menampilkan customer dengan DO belum diklaim; C-06003 hilang dari daftar setelah disetujui (DO-nya ikut diklaim).

### 6.3 Masalah yang ditemukan dan sudah diperbaiki

| Masalah | Perbaikan |
|---|---|
| Setelah daftar, aplikasi ke Beranda, bukan M-07 | Penjaga layar profil tidak lagi mengalihkan bila sesi sudah masuk. Diuji ulang (demo 6) |
| Kolom input berlatar abu-abu saat fokus | Warna hover dan fokus dibuat transparan |
| Lencana "Disarankan" melebar penuh | Lebar mengikuti isi |
| Nomor HP terpotong ke baris baru di tengah | Spasi dan tanda hubung tidak dapat dipotong |
| Nama `StepState` bentrok dengan Material | Diganti `EgStepState` |

### 6.4 Belum diperiksa di browser

- M-04 kedaluwarsa, terkunci, dan dialog akun diblokir: logika sudah ada dan memakai jawaban kontrak, tetapi keadaannya belum dibuat di demo.
- M-07b pilih perusahaan (`NEEDS_DATABASE_CHOICE`), dialog 409 M-09b.6, ubin unggah gagal, dan pesan jaringan putus.
- Build Android (APK) dan perangkat nyata. Pemeriksaan visual hanya lewat build web (I4-5).

---

## 7. Risiko dan batasan

| Hal | Dampak | Penanganan |
|---|---|---|
| DO hasil unmapping belum punya jalur klaim (I4b-1) | Poinnya tertahan sampai kedaluwarsa | Keputusan aturan MP-6 vs HD-6, lalu layar penetapan |
| M-08 menampilkan customer yang sudah dipegang member lain | Member bisa mengajukan, lalu pengajuan masuk verifikasi atau ditolak sebagai konflik (I4a-6) | Perilaku I-4a. Alur konflik menunggu hi-fi A-10–A-12 |
| Versi S&K dan privasi masih draf | Tidak bisa go-live | Teks resmi CL-6, lalu isi config build |
| OTP log-saja, bukti di disk | Tidak bisa go-live | OBD-20 dan OBD-40 (I4-2, I4-4) |
| Belum diuji di perangkat Android | Perbedaan kamera, izin, dan keyboard belum terlihat | Uji perangkat sebelum rilis internal |

---

## 8. Persetujuan

**Disetujui** Product Owner pada 26 November 2026 ("Setujui semua"): hasil I-4b dan keputusan I4b-1 sampai I4b-12 sesuai usulan, termasuk penyesuaian terhadap hi-fi (§5). I4b-1, I4b-6, I4b-9, dan I4b-11 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md). I4b-1 tetap terbuka: cara menetapkan DO hasil unmapping ke member diputuskan terpisah.

Yang diajukan:
1. Hasil I-4b (§1–§3) dan pemeriksaannya (§6).
2. Keputusan I4b-1 sampai I4b-12 (§4), termasuk penyesuaian terhadap hi-fi (§5). Yang perlu perhatian khusus:
   - **I4b-1:** DO hasil unmapping belum punya jalur klaim sampai aturannya diputuskan;
   - **I4b-2 dan I4b-7:** endpoint dan kode galat baru di kontrak;
   - **I4b-6:** pemetaan kolom pendaftaran dan alamat wajib untuk Pelanggan;
   - **I4b-9:** kandidat M-08 tidak tercentang otomatis.

## 9. Langkah berikutnya (setelah disetujui)

1. Commit pekerjaan I-4a sampai I-4b bila Anda minta.
2. Tahap berikutnya sesuai roadmap [17](17-phase-3-1-arsitektur-teknis.md) adalah I-5 Reward. Tidak dimulai sebelum Anda minta.
