# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-1
## Fondasi: repositori, CI, auth admin + 2FA, RBAC, data scope, audit, approval, shell admin

**Tanggal:** 23 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 24 November 2026, termasuk migrasi 0012 dan I1-1–I1-8 (I1-4 opsi A)
**Dasar:**
- Bagian 3.1 ([17](17-phase-3-1-arsitektur-teknis.md)): struktur monorepo §4, keamanan §8, mesin approval §9, pengujian §10, cakupan I-1 §12.
- Bagian 3.2 ([18](18-phase-3-2-skema-database.md)): tabel admin, role, izin, audit, approval, pengaturan.
- Bagian 3.3 ([19](19-phase-3-3-kontrak-api.md)): kontrak endpoint admin, kode error, katalog izin, template role.
- Fondasi admin ([11](11-phase-2-2-admin-design-system.md)): sidebar, top bar, pemilih cakupan, menu pengguna.

**Lokasi kode:** `D:\Egafood-Membership` (git, cabang `i-1/fondasi`, belum ada commit).

---

## 1. Ringkasan

- **Backend Go berjalan** sebagai satu binary dengan mode `api`, `worker`, `scheduler`, `migrate`, `provision`. Ada 23 operasi API admin untuk auth, profil, RBAC, pengguna, role, audit log, approval, pengaturan, dan kode alasan.
- **Auth admin lengkap:** undangan, kata sandi Argon2id, 2FA TOTP wajib, sesi yang bisa dicabut seketika, refresh token berotasi dengan deteksi pemakaian ulang, penguncian akun, dan batas laju.
- **RBAC dan data scope ditegakkan di backend.** Izin dan cakupan dimuat ulang setiap permintaan. Admin tidak bisa memberi izin atau cakupan yang tidak ia miliki (anti-eskalasi).
- **Audit log** ditulis dalam transaksi yang sama dengan perubahan datanya. **Mesin approval** siap dipakai modul berikutnya: maker ≠ checker, idempotensi, satu pengajuan terbuka per entitas.
- **Web admin Next.js** dengan BFF: halaman masuk, 2FA (QR dibuat di server), terima undangan, shell (sidebar, top bar, pemilih cakupan, menu pengguna, mode rail), dan halaman sementara untuk menu tahap berikutnya.
- **Diuji ujung ke ujung di browser** pada database PostgreSQL sementara. Uji ini menemukan dua hal: satu bug (sudah diperbaiki, §6.1) dan satu konflik aturan yang perlu keputusan Anda (I1-4, §6.2).
- **8 butir perlu keputusan (I1-1 sampai I1-8)** di §8. Dua di antaranya mengubah aturan yang sudah disetujui (I1-3, I1-4).

---

## 2. Yang dibangun

### 2.1 Backend (`backend/`)

| Bagian | Isi |
|---|---|
| Binary | `cmd/membership`: `api`, `worker`, `scheduler` (diam sampai I-2), `migrate up/down/status/up-to N`, `provision`. API menolak berjalan bila skema lebih lama dari migrasi di binary |
| Konfigurasi | `internal/platform/config`: semua dari variabel lingkungan, divalidasi saat mulai. Tidak ada nama perusahaan atau jumlah database di kode |
| HTTP | Router chi, amplop error dokumen 19 §4, `request_id`, log akses JSON (`log/slog`), header keamanan, pemulihan panic, batas laju per IP dan path |
| Kriptografi | Argon2id (m=19456, t=2, p=1), AES-256-GCM dengan AAD untuk rahasia TOTP, token acak + hash SHA-256 untuk refresh dan undangan, ID publik opaque untuk audit log dan kursor |
| Katalog izin | `api/permissions.yaml` (62 izin, 6 template role) disinkronkan ke tabel `permissions` setiap API mulai |
| Provisioning | `membership provision` membuat template role (sekali, bila tabel role kosong) dan Super Admin pertama, lalu mencetak tautan undangan satu kali |
| Migrasi | 0001–0011 yang sudah disetujui, ditambah usulan **0012** (§5) |

### 2.2 Operasi API

| Kelompok | Operasi | Izin |
|---|---|---|
| Auth | `POST /admin/auth/login`, `/2fa/verify`, `/refresh`, `/logout`, `/invitations/accept` | publik (batas laju) / sesi |
| Profil | `GET /admin/me`, `GET /admin/reason-codes` | sesi |
| Pengguna | `GET/POST /admin/users`, `PATCH /admin/users/{id}`, `POST /admin/users/{id}/invitation` | `admin_users:view` / `:edit` |
| Role | `GET/POST /admin/roles`, `PUT /admin/roles/{id}`, `GET /admin/permissions` | `admin_users:view` / `:edit` |
| Audit | `GET /admin/audit-logs` (filter, kursor) | `audit_logs:view` |
| Approval | `GET /admin/approvals`, `GET /{id}`, `POST /{id}/approve`, `/reject`, `/cancel` | `approvals:view` + izin checker per jenis aksi |
| Pengaturan | `GET /admin/settings`, `PUT /admin/settings/{key}` | `settings:view` / `:edit` |

Dua operasi undangan belum ada di kontrak yang disetujui. Keduanya diusulkan di I1-1 dan sudah ditulis di `openapi.yaml` (94 → 96 operasi).

### 2.3 Web admin (`admin/`)

| Bagian | Isi |
|---|---|
| Stack | Next.js 16.4.6, React 19.3.1, TypeScript 5.9.3. Font Inter, Montserrat, JetBrains Mono di-host sendiri |
| BFF | Cookie sesi dan challenge 2FA disegel AES-256-GCM, `HttpOnly`, `SameSite=Strict`. CSRF double-submit + pemeriksaan `Origin`. Token akses diperbarui otomatis (satu permintaan refresh untuk banyak tab) |
| Halaman | `/masuk`, `/masuk/2fa` (aktivasi dengan QR dan kunci manual, atau verifikasi), `/undangan` (token di fragmen URL, dihapus dari address bar setelah dibaca) |
| Shell | Sidebar accordion sesuai izin, mode rail tersimpan, breadcrumb, pemilih cakupan data, menu pengguna dengan Keluar, pesan "Layar terlalu sempit" di bawah 1024 px (RA-6) |
| Halaman sementara | Setiap menu menampilkan judul dan tahap yang membangunnya, tanpa data contoh. Halaman tanpa izin menampilkan "Anda tidak punya akses". Overview dialihkan ke menu pertama yang boleh dibuka bila admin tidak punya `dashboard:view` |
| Header | CSP (`default-src 'self'`, `frame-ancestors 'none'`, dst.), `X-Frame-Options: DENY`, `nosniff`, `Referrer-Policy: no-referrer`, `Permissions-Policy`, HSTS di produksi |

### 2.4 CI dan repositori

| File | Isi |
|---|---|
| `.github/workflows/backend.yml` | Pemeriksaan hardcode, validasi OpenAPI, gofmt, go vet, build, migrasi naik, uji SQL sebagai role aplikasi, migrasi terakhir turun lalu naik lagi, uji Go dengan PostgreSQL 17 |
| `.github/workflows/admin.yml` | `npm ci`, pemeriksaan sinkron design system, typecheck, build produksi |
| `scripts/check_hardcode.py` | Mencari nama perusahaan contoh, ID database, dan persentase literal di kode. Daftar di `scripts/hardcode-denylist.txt` |
| `scripts/run_sql_tests.sh` | Menjalankan uji skema berurutan dan gagal bila ada baris GAGAL |
| `README.md` (root, backend, admin), `.gitignore`, `.gitattributes`, `admin/.env.example` | Cara menjalankan, variabel lingkungan, cluster PostgreSQL lokal yang tidak menyentuh layanan yang sudah ada |

Workflow CI belum pernah dijalankan di GitHub karena repositori belum punya remote. Langkah yang sama sudah dijalankan manual di mesin ini (§7).

---

## 3. Keamanan

| Ancaman | Penanganan |
|---|---|
| Tebak kata sandi | Batas laju per IP; akun terkunci 15 menit setelah 5 gagal (bisa diatur); pesan gagal selalu sama ("Email atau kata sandi salah"); email tak dikenal tetap menjalankan hash agar waktunya sama |
| Kata sandi bocor | 2FA TOTP wajib untuk semua admin (I1-3). Kode yang sama tidak bisa dipakai dua kali (`totp_last_used_step`) |
| Token dicuri | Token akses 10 menit. Refresh token berotasi; pemakaian ulang token lama mencabut semua sesi admin itu. Sesi dicek ke database setiap permintaan, jadi Keluar dan penonaktifan berlaku seketika |
| XSS membaca token | Token hanya di cookie `HttpOnly` yang disegel; JavaScript tidak pernah melihatnya. CSP membatasi sumber skrip |
| CSRF | `SameSite=Strict`, pemeriksaan `Origin`, dan header `x-csrf-token` untuk semua aksi yang mengubah data |
| Eskalasi hak | Admin hanya bisa memberi role yang izinnya ia miliki semua, dan cakupan database yang ia miliki. Tidak bisa mengubah status, role, atau cakupan dirinya sendiri |
| Data lintas perusahaan | Data scope dimuat ulang tiap permintaan. Database di luar cakupan dijawab "tidak ditemukan" (RD-5) |
| Maker = checker | Ditolak di mesin approval (`MAKER_CANNOT_APPROVE`), bukan hanya disembunyikan di UI |
| Tautan undangan bocor lewat log | Token di fragmen URL (`#token=`) sehingga tidak terkirim ke server web, sekali pakai, berlaku 72 jam, disimpan sebagai hash |

---

## 4. Konfigurasi

19 kunci pengaturan sistem dari dokumen 18 §6 bisa dibaca dan diubah lewat API, divalidasi per kunci, dan setiap perubahan masuk audit log. Kunci wajib yang belum diisi menghasilkan `409 SETTING_REQUIRED` saat fitur yang membutuhkannya dipanggil, bukan nilai bawaan yang ditebak. Batas validasi angka adalah batas teknis (mis. tidak negatif), bukan nilai bisnis.

---

## 5. Usulan migrasi 0012

| Perubahan | Alasan |
|---|---|
| Tabel `admin_invitations` (hash token, kedaluwarsa, diterima, dibatalkan) dengan indeks unik satu undangan terbuka per admin | Alur undangan (I1-1). Kata sandi tidak pernah dikirim lewat email atau chat |
| `admin_users.password_hash` boleh kosong | Admin yang belum menerima undangan belum punya kata sandi |
| `admin_users.totp_last_used_step` | Mencegah kode TOTP yang sama dipakai dua kali dalam 30 detik |
| `roles.public_id`, `admin_sessions.public_id` (UUID) | Kontrak API tidak boleh memakai ID integer internal (validator dokumen 19). Klaim `sid` di token akses memakai ID publik sesi |

Uji: 14/14 di `migrations/test/test_0012.sql`. Down mengembalikan skema persis ke versi 11.

---

## 6. Temuan uji ujung ke ujung

Alur yang diuji di browser: provisioning → buka tautan undangan → atur kata sandi → masuk dengan kata sandi salah (pesan umum) → masuk benar → aktivasi 2FA dengan QR → shell dan menu sesuai izin → pemilih cakupan → mode rail → menu pengguna → Keluar → halaman terlindung dialihkan ke `/masuk` → masuk lagi dengan 2FA biasa → panggilan API lewat BFF → alamat tak dikenal (404). Audit log mencatat `invitation_accept`, `login_failed`, `totp_enabled`, `login`, dan `logout` dengan IP dan `request_id`.

### 6.1 Bug yang sudah diperbaiki

Halaman undangan menampilkan "Tautan tidak berlaku" untuk tautan yang sah. Di mode pengembangan React menjalankan efek dua kali. Pembacaan pertama mengambil token lalu menghapus fragmen URL, dan pembacaan kedua melihat URL tanpa token. Perbaikan: token dibaca sekali dan disimpan. Bug ini tidak muncul di build produksi, tetapi kodenya rapuh sehingga tetap diperbaiki.

### 6.2 Konflik aturan: Super Admin tidak bisa memberi dua role template

Template Super Admin dari matriks Phase 1 A §8 tidak memuat dua izin: `mappings.unlink:create` (dimiliki Admin Membership) dan `rewards:edit_content` (dimiliki Marketing). Aturan anti-eskalasi mensyaratkan izin role yang diberikan ⊆ izin pemberi. Akibatnya, saat diuji:

| Super Admin membuat admin dengan role | Hasil |
|---|---|
| Finance | Berhasil |
| Admin Reward | Berhasil |
| Admin Membership | Ditolak: `tidak bisa memberi izin yang tidak dimiliki: mappings.unlink:create` |
| Marketing | Ditolak: `tidak bisa memberi izin yang tidak dimiliki: rewards:edit_content` |

Tidak ada admin lain yang bisa memberi role itu, jadi Admin Membership dan Marketing tidak pernah bisa dibuat. Aturan bisnis tidak saya ubah sendiri. Pilihannya ada di I1-4.

---

## 7. Pemeriksaan

| Pemeriksaan | Hasil |
|---|---|
| `go build`, `go vet`, `gofmt` | Lulus |
| Uji unit Go (kripto, TOTP vektor RFC 6238, codec opaque, katalog) | Lulus |
| Uji integrasi Go (9 uji: undangan → login → refresh → logout, penguncian, izin dan anti-eskalasi, data scope, kursor audit, mesin approval, pengaturan, provisioning idempoten, Super Admin memberi setiap template role) | Lulus, bisa diulang. Uji terakhir ditambahkan setelah persetujuan I1-4 dan terbukti gagal dengan template lama |
| Uji mutasi: tiga penjaga dimatikan sengaja (maker = checker, `canManage` saat kirim ulang undangan, deteksi pemakaian ulang refresh token) | Ketiganya langsung menggagalkan uji |
| Uji SQL pada database baru (`scripts/run_sql_tests.sh`) | Uji asap 22/22, 0011 14/14, 0012 14/14 |
| Migrasi 0012 turun | Skema sama persis dengan versi 11 |
| `validate_openapi.py` | 13/13 lulus (92 path, 96 operasi, 63 skema, 62 izin) |
| `check_hardcode.py` | 0 temuan; nama perusahaan yang ditanam sengaja tertangkap |
| Admin: `check:design`, `typecheck`, `build` | Lulus |
| BFF: login dari origin lain, POST tanpa token CSRF, BFF ke path `auth/` | 403, 403, 404 |
| Uji ujung ke ujung di browser | §6 |

Semua uji memakai cluster PostgreSQL 17 sementara di folder scratchpad (port 55432). Layanan PostgreSQL yang sudah ada di mesin ini tidak disentuh. Akun uji lokal ada di `dev-local/akun-uji-lokal.txt` (diabaikan git).

---

## 8. Hal yang perlu keputusan

| No | Usulan | Rekomendasi |
|---|---|---|
| I1-1 | **Alur undangan admin.** Admin baru dibuat tanpa kata sandi. Sistem membuat tautan sekali pakai (72 jam) yang dikirim pembuat lewat saluran internal. Dua operasi baru di kontrak: terima undangan dan kirim ulang undangan. Tabel `admin_invitations` (0012) | Setujui. Kata sandi awal tidak pernah dibuat atau dikirim orang lain |
| I1-2 | **Kolom tambahan migrasi 0012** (§5): `roles.public_id`, `admin_sessions.public_id`, `admin_users.totp_last_used_step` | Setujui |
| I1-3 | **2FA wajib untuk semua admin.** Dokumen 17 §8 mewajibkan 2FA hanya untuk role yang bisa mengonfigurasi atau menyetujui. Diusulkan berlaku untuk semua admin, karena semua role melihat data member dan transaksi lintas perusahaan. Perubahan aturan, dicatat di 03 §12 bila disetujui | Setujui |
| I1-4 | **Template Super Admin vs anti-eskalasi** (§6.2). (A) Tambahkan `mappings.unlink:create` dan `rewards:edit_content` ke template Super Admin, sehingga Super Admin memegang semua izin. Ini mengubah matriks Phase 1 A §8. (B) Pertahankan matriks dan beri pengecualian anti-eskalasi untuk pemegang `admin_users:edit`. Ini melemahkan perlindungan eskalasi untuk semua role yang bisa mengelola admin. (C) Pertahankan keduanya. Admin Membership dan Marketing tidak bisa dibuat | **A.** Pemisahan maker-checker tetap dijaga mesin approval (maker ≠ checker), jadi Super Admin yang memegang izin maker tetap tidak bisa menyetujui pengajuannya sendiri. Perubahan aturan, dicatat di 03 §12 bila disetujui |
| I1-5 | **Akun terkunci menjawab `429 RATE_LIMITED` dengan `Retry-After`.** Admin tahu harus menunggu berapa lama. Konsekuensinya: setelah 5 percobaan salah, penyerang tahu email itu terdaftar. Alternatif: tetap `401` umum dan admin tidak diberi tahu soal penguncian | Setujui 429. Penguncian sudah membatasi tebakan, dan web admin bukan layanan publik |
| I1-6 | **Kode error duplikat:** email admin yang sudah dipakai → `422 VALIDATION_FAILED` dengan `fields.email = TAKEN` (ditampilkan di bawah kolom). Kode role yang sudah dipakai → `409 STATE_CONFLICT`. Kontrak 3.3 belum menyebutkan keduanya | Setujui |
| I1-7 | **Layar tanpa hi-fi.** Masuk, 2FA, dan terima undangan (A-06) dibuat dari komponen fondasi tanpa hi-fi tersendiri. Layar Sistem (A-29–A-32) belum dibuat. API-nya sudah ada, menunggu hi-fi. Menu "Campaign & banner" disembunyikan karena di luar MVP dan belum punya izin | Setujui A-06 sesuai yang terlihat di demo. Hi-fi A-29–A-32 dibuat sebelum layarnya dikerjakan |
| I1-8 | **Penyimpangan teknis dari dokumen 17:** (a) query SQL ditulis tangan dengan `pgx`, bukan `sqlc`. Query I-1 sedikit dan sebagian dinamis (filter audit, data scope). `sqlc` bisa ditambah saat modul transaksi di I-2/I-3. (b) River baru dipasang di I-2, saat job pertama ada. (c) Batas laju disimpan di memori per instance. Cukup untuk satu instance API, perlu penyimpanan bersama bila API diperbanyak. (d) CSP masih `'unsafe-inline'` untuk skrip Next.js. Nonce per permintaan dijadwalkan di I-8 | Setujui (a)–(d) |

Keputusan teknis lain yang tidak perlu persetujuan terpisah:

- Pengajuan approval menampilkan `entity: null` sampai modul pemilik entitas (I-2 dst.) menyediakan resolver nama.
- Baris audit tanpa database (login, pengguna, pengaturan) terlihat oleh semua pemegang `audit_logs:view`. Baris dengan database tetap disaring data scope.
- `number_format` di pengaturan divalidasi sebagai teks. Daftar format yang sah ditetapkan saat laporan dibuat (I-6).
- Uji SQL dan uji Go memakai database terpisah: uji SQL mengisi tabel role, sedangkan uji Go menjalankan provisioning di database kosong.
- Pemilih cakupan data untuk admin "semua database" baru berisi "Semua perusahaan" sampai daftar database ada di I-2.

---

## 9. Risiko

| Risiko | Dampak | Penanganan |
|---|---|---|
| Workflow CI belum pernah jalan di GitHub | Bisa ada perbedaan lingkungan (mis. versi `psql`) | Langkahnya sudah dijalankan manual. Dijalankan saat remote dibuat |
| Kunci `DATA_ENCRYPTION_KEY` hilang atau diganti | Semua admin harus mengatur ulang 2FA | Kunci disimpan di secret manager (dokumen 17 §8). Rotasi kunci dengan dua kunci aktif dijadwalkan di I-8 |
| Batas laju per instance (I1-8c) | Penyerang mendapat jatah lebih bila API lebih dari satu instance | Penguncian akun di database tetap berlaku lintas instance |
| Template role hanya dibuat saat provisioning pertama | Perubahan template (mis. I1-4) tidak otomatis masuk lingkungan yang sudah diprovisioning | Belum ada lingkungan selain uji lokal. Bila nanti ada, perubahan dilakukan lewat API role dan tercatat di audit log |

---

## 10. Cara menjalankan demo

Lihat `backend/README.md` dan `admin/README.md`. Ringkasnya: buat cluster PostgreSQL lokal → `membership migrate up` → `membership provision --email … --name …` → `membership api` → di `admin/`, isi `.env.local` lalu `npm run dev` → buka tautan undangan yang dicetak provisioning.

---

## 11. Persetujuan

**Disetujui** Product Owner pada 24 November 2026: hasil I-1 (§2–§7), migrasi 0012 (perubahan pada skema 3.2 dan kontrak 3.3), serta I1-1 sampai I1-8 sesuai rekomendasi. I1-4 memakai opsi A: `mappings.unlink:create` dan `rewards:edit_content` ditambahkan ke template Super Admin, diterapkan di `backend/api/permissions.yaml` dan dijaga uji `TestSuperAdminCanGrantEveryTemplate`. I1-3 dan I1-4 dicatat sebagai perubahan aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:

1. Hasil I-1 seperti di §2–§7: backend, web admin, CI, dan README.
2. Usulan migrasi 0012 (§5). Ini perubahan pada skema 3.2 dan kontrak 3.3 yang sudah disetujui.
3. I1-1 sampai I1-8 (§8). I1-3 dan I1-4 mengubah aturan yang sudah disetujui dan dicatat di [03 §12](03-phase-2-1-ux-foundation.md) bila disetujui. I1-4 harus diputuskan sebelum I-2, karena perlu diterapkan di template sebelum ada lingkungan selain uji lokal.

## 12. Langkah berikutnya (setelah disetujui)

1. ~~Terapkan keputusan I1-4 di `permissions.yaml` dan tambahkan uji~~ Selesai 24 Nov 2026 (§11).
2. Commit I-1 bila Anda minta.
3. Mulai **I-2 Integrasi (data contoh)** sesuai dokumen 17 §12: akun Accurate, discovery, aktivasi dua tahap, sinkron dengan adapter `fixture`, River, layar A-02 dan Log & error sinkron. Hi-fi layar yang belum ada diajukan dulu.
