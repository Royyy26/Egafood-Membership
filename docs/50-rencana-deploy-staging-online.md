# 50 — Rencana deploy staging online (Vercel + Supabase)

**Status:** disetujui 4 Des 2026 ("Setujui semua", DV-1–DV-4); dikerjakan berurutan mulai DS-1.
**Dasar:** permintaan 4 Des 2026: deploy ke Vercel supaya bisa dilihat online, database sementara pakai Firebase atau Supabase. Lingkungan tetap staging/demo sesuai DP-1 (data contoh Accurate, dummy data, OTP demo).

## 1. Temuan

| Bagian | Bisa di Vercel? | Alasan |
|---|---|---|
| Web admin (Next.js) | Ya | Next.js didukung penuh. |
| Web member (Flutter web) | Ya | Hasil build berupa file statis. |
| Backend Go (`api` + `worker`) | **Tidak** | Backend berjalan terus-menerus, memakai antrean tugas di PostgreSQL, dan menyimpan gambar di disk (`BLOB_DIR`). Fungsi Vercel berhenti setelah tiap permintaan dan tidak punya disk tetap. |

| Database | Bisa? | Alasan |
|---|---|---|
| **Supabase** | **Ya** | Supabase adalah PostgreSQL biasa, jadi migrasi dan kode tidak berubah. Sambungan memakai *session pooler* (port 5432), bukan *transaction pooler* (6543), karena antrean tugas butuh sesi tetap. Paket gratis: 500 MB dan proyek dijeda setelah 7 hari tanpa aktivitas. Cukup untuk demo. |
| Firebase | Tidak | Firestore bukan PostgreSQL, jadi backend harus ditulis ulang. Firebase tetap dipakai nanti untuk notifikasi push. |

## 2. Usulan susunan

```
Browser admin ──> Vercel: web admin (BFF) ──┐
HP / web member ─────────────────────────────┼──> Backend Go (api + worker) ──> Supabase PostgreSQL
                                             │      di Railway, disk gambar
Vercel: web member (statis) ─────────────────┘
```

| # | Pekerjaan |
|---|---|
| DS-1 | Commit pekerjaan yang ada, lalu push ke GitHub (branch `i-1/fondasi`). |
| DS-2 | Buat proyek Supabase di region Singapura. Migrasi dan `seed-demo` dijalankan sekali. |
| DS-3 | Tambah Dockerfile backend. Backend jalan di Railway: `api` dan `worker` dalam satu layanan, ditambah volume untuk gambar, region Singapura, `APP_ENV=staging`, `ACCURATE_MODE=fixture`. |
| DS-4 | Dua proyek Vercel: web admin (folder `admin/`) dan web member (hasil build Flutter web), masing-masing diarahkan ke alamat backend. |
| DS-5 | Uji alur online: login admin, login member demo, faktur, poin, penukaran, notifikasi. Hasilnya dicatat di dokumen ini. |

Keamanan: semua rahasia (URL database, kunci sesi, kata sandi demo) hanya disimpan di pengaturan env Railway dan Vercel, tidak di repo. Kata sandi demo tidak ditulis di chat.

## 3. Keputusan yang dibutuhkan

| Kode | Pertanyaan | Usulan |
|---|---|---|
| DV-1 | Tempat backend Go | **Railway**: punya volume, region Singapura, sekitar US$5 per bulan. Alternatif: Fly.io (bayar sesuai pakai) atau Render (paket gratis tidak punya disk dan tidur saat sepi, jadi kurang cocok). |
| DV-2 | Database | Supabase gratis, region Singapura. Diganti ke server Egafood saat produksi. |
| DV-3 | Akun | Anda yang membuat atau login akun Supabase, Railway, dan Vercel. Saya yang mengatur proyek dan env lewat konektor atau CLI. |
| DV-4 | Commit dan push | Commit semua perubahan sekarang (tanpa `.env`, `dev-local/`, dan file rahasia), lalu push ke GitHub. |

## 4. Persetujuan

**Disetujui** Product Owner pada 4 Desember 2026 ("Setujui semua"): DS-1 sampai DS-5 dan DV-1 sampai DV-4 sesuai usulan.

## 5. Catatan pelaksanaan

- **DS-1 (selesai, 4 Des):** semua pekerjaan di-commit dan di-push ke `i-1/fondasi`.
- **DS-2 (selesai, 4 Des):**
  - Proyek Supabase `egafood-staging` dibuat di Singapura (gratis).
  - Ada dua role: `membership_owner` untuk migrasi (dijalankan dari mesin lokal) dan `membership_app` untuk aplikasi. Yang dikirim ke Supabase hanya hash SCRAM.
  - Akses `anon` dan `authenticated` ke skema `public` dicabut, jadi Data API Supabase tidak bisa membaca tabel aplikasi.
  - Hasil: 26 migrasi, `provision`, dan `seed-demo` (20 member, 219 faktur, 7 penukaran).
  - Rahasia dan akun demo disimpan di `dev-local/staging/` (tidak di-commit).
- **DS-3 (disiapkan):**
  - `backend/Dockerfile`, `backend/deploy/start.sh` (menjalankan `worker` dan `api`), dan `backend/railway.json`.
  - Gambar demo ada di `backend/deploy/staging-blobs/`, disalin ke volume saat start.
  - `TRUST_PROXY=false`, karena entri pertama `X-Forwarded-For` bisa dipalsukan.
  - Menunggu layanan Railway dibuat dari dashboard.

## 6. Perubahan DV-1 (disetujui 4 Des: "Pakai Render Free")

Product Owner meminta host backend yang gratis. Pilihan yang cocok untuk backend Go yang berjalan terus:

| Pilihan | Gratis? | Catatan |
|---|---|---|
| **Render (paket Free)** | Ya | Region Singapura. Deploy dari GitHub memakai Dockerfile yang sudah ada. Layanan **tidur setelah ±15 menit tanpa akses**, dan akses pertama butuh ±1 menit untuk bangun. Tidak ada disk tetap, sehingga foto bukti yang diunggah member hilang saat layanan dinyalakan ulang. Gambar demo tetap ada karena disalin ulang tiap start. Tugas `worker` (notifikasi, tugas harian) hanya jalan saat layanan bangun. |
| Koyeb (Free) | Ya | Satu layanan kecil. Region gratis hanya Eropa dan AS, juga bisa tidur. |
| Oracle Cloud (Always Free VM) | Ya | Tidak tidur dan punya disk, tetapi perlu kartu kredit dan pengaturan server manual. |

Usulan: **Render Free** untuk demo. Perubahannya: tambah `render.yaml`, dan `start.sh` mengisi `BLOB_BASE_URL` otomatis dari alamat Render. Supabase dan Vercel tidak berubah. Sebelum presentasi, buka alamat backend sekitar 1 menit lebih awal supaya layanan sudah bangun.

**Disetujui** Product Owner 4 Des 2026: backend memakai Render Free, menggantikan Railway. `railway.json` dihapus.

## 7. Perubahan: semua di VPS Hostinger (disetujui 4 Des, "Setujui semua")

Product Owner sudah membeli **VPS Hostinger KVM 2** dan domain **egafood.tech**, dan meminta frontend, backend, dan database semuanya berjalan di sana. Vercel, Render, dan Supabase tidak dipakai lagi. Lingkungan tetap **staging/demo** (DP-1: data contoh Accurate, dummy data, OTP demo), dan aplikasi member tampil sebagai website dulu.

| Kode | Pekerjaan | Isi |
|---|---|---|
| HV-1 | Akses server | Kunci SSH dibuat di mesin ini. Anda menambahkan kunci publiknya di hPanel (VPS → SSH keys). Login dengan kata sandi root tidak dipakai. Firewall hanya membuka port 22, 80, dan 443. |
| HV-2 | Susunan | Satu Docker Compose: PostgreSQL 17, backend Go (`api` + `worker`), web admin (Next.js), web member (Flutter web, file statis), dan **Caddy** sebagai pintu masuk dengan HTTPS otomatis (Let's Encrypt). Database tidak dibuka ke internet. |
| HV-3 | Alamat | `admin.egafood.tech` untuk web admin, `app.egafood.tech` untuk web member (dengan `/api` diteruskan ke backend), dan `api.egafood.tech` untuk backend (dipakai aplikasi Android nanti). `egafood.tech` dialihkan ke `app.egafood.tech`. |
| HV-4 | DNS | Record A untuk tiga subdomain dan domain utama diarahkan ke IP VPS, diatur di hPanel. |
| HV-5 | Data | Migrasi, `provision`, dan `seed-demo` dijalankan ulang di PostgreSQL VPS. Backup harian `pg_dump` disimpan 7 hari di VPS. Gambar dan unggahan disimpan di volume tetap. |
| HV-6 | Build | Backend dan web admin di-build di VPS dari repo GitHub. Web member di-build di mesin ini (Flutter), lalu dikirim ke VPS. |
| HV-7 | Bersih-bersih | Proyek Supabase `egafood-staging` tidak dipakai lagi. Penghapusannya menunggu konfirmasi Anda terpisah. File Render dan Vercel di repo dihapus. |

**Disetujui** Product Owner 4 Des 2026: HV-1 sampai HV-7. Bagian 6 (Render) dan rencana Vercel dibatalkan.

### Catatan pelaksanaan VPS

- (Digantikan §8) File Docker/Caddy sudah dihapus. Konfigurasi build web member tetap di `mobile/config/staging-vps.json`.
- Kunci pemilik database hanya dipakai saat migrasi (`deploy.sh`) dan tidak disimpan di kontainer backend.
- Caddy menimpa `X-Forwarded-For` dengan IP asli pengunjung, sehingga `TRUST_PROXY=true` aman dipakai.
- File Render dan Vercel, serta gambar seed Supabase, sudah dihapus dari repo.
- Rahasia server disimpan di `dev-local/staging/vps.env` dan kunci SSH di `dev-local/staging/ssh/`. Keduanya tidak di-commit.

## 8. Penyesuaian: VPS ternyata server produksi aplikasi Egafood lain (disetujui 4 Des, "Setujui semua")

Hasil pemeriksaan baca-saja lewat SSH (tidak ada yang diubah):
- Server memakai Ubuntu 26.04, 2 vCPU, RAM 7,7 GB (sisa ±6 GB), dan disk 96 GB (terpakai 13 GB).
- Server sudah menjalankan ERP, HPP, Meeting (LiveKit), Recipe, Aether, dan enam backend Egafood. Semua aplikasi itu ada di `/opt/egafood`, dijalankan lewat **systemd** dengan user `egafood`, dan diproksi oleh **nginx + certbot** di port 80/443.
- PostgreSQL 17 sudah berjalan (hanya localhost) dan firewall `ufw` sudah aktif.
- Domain utama `egafood.tech` dan `www` mengarah ke web hosting Hostinger, bukan ke VPS.

Rencana §7 (Docker + Caddy di 80/443, `ufw` diatur ulang) **akan bentrok** dengan aplikasi produksi tersebut. Penggantinya mengikuti cara server ini:

| Kode | Isi |
|---|---|
| HV-2' | Tanpa Docker dan tanpa Caddy. Backend Go berupa satu binary yang di-build di mesin ini, dengan dua unit systemd (`api` di `127.0.0.1:8095` dan `worker`). Web admin dijalankan Node 22 di `127.0.0.1:3400`, juga lewat systemd. Web member berupa file statis yang dilayani nginx. Semua berjalan dengan user baru `membership`, di folder `/opt/egafood-membership` yang terpisah dari `/opt/egafood`. |
| HV-3' | Tiga file situs nginx **baru**: `admin.egafood.tech`, `app.egafood.tech` (dengan `/api` diteruskan ke backend), dan `api.egafood.tech`. Sertifikat dibuat lewat `certbot --nginx` hanya untuk tiga nama itu. Konfigurasi dicek dengan `nginx -t` sebelum `reload`, tanpa restart. Situs yang sudah ada tidak diubah. **Domain utama `egafood.tech` tidak disentuh.** |
| HV-4' | DNS: hanya record A `admin`, `app`, dan `api` yang diarahkan ke 187.77.119.223. `admin` sudah ada. |
| HV-5' | Database baru `egafood_membership` di PostgreSQL yang sudah ada, dengan role sendiri (pemilik dan aplikasi). Database lain tidak disentuh. Backup harian `pg_dump` khusus database ini, disimpan 7 hari. |
| HV-1' | `ufw` tidak diubah, karena 80/443 sudah dibuka oleh aturan "Nginx Full". Kunci SSH `egafood-deploy` sudah ditambahkan; kunci laptop Anda dibiarkan. |

Risiko untuk aplikasi lain kecil: `nginx reload` berjalan mulus tanpa memutus koneksi, dan beban backend Go + Next.js sekitar 300–500 MB RAM.

**Perhatian:** di hPanel, VPS ini tercatat **berakhir 7 Des 2026**. Semua aplikasi Egafood di server ini ikut berhenti bila tidak diperpanjang.

**Disetujui** Product Owner 4 Des 2026: HV-1' sampai HV-5'. File Docker/Caddy dari §7 dihapus dari repo.

### Catatan pelaksanaan §8 (4 Des, selesai)

- **Alamat:** web admin di https://admin.egafood.tech, web member di https://app.egafood.tech, dan API di https://api.egafood.tech. Record DNS A `app` dan `api` ditambahkan di hPanel; `@` tidak diubah.
- **File di `deploy/vps/`:**
  - `deploy.sh` dijalankan dari mesin ini: `deploy/vps/deploy.sh dev-local/staging/vps.env`. Skrip ini mem-build backend, mengirim file, menulis env server tanpa mencetaknya, membangun admin di server dengan `nice`, menjalankan migrasi, lalu me-restart layanan.
  - `server-setup.sh` membuat user, folder, role, dan database.
  - `systemd/` berisi tiga unit layanan.
  - `nginx/egafood-membership` adalah konfigurasi situs.
  - `backup.sh` dijalankan cron setiap pukul 02.30 dan menyimpan backup 7 hari di `/var/backups/egafood-membership`.
- **Temuan saat pemasangan:** port 443 di server ini dipegang modul *stream* nginx, yang membagi port itu untuk HTTPS dan TURN Meeting.
  - Situs HTTPS mendengar di `127.0.0.1:8443 ssl proxy_protocol`.
  - `certbot --nginx` menulis `listen 443 ssl`, sehingga `reload` gagal. nginx tetap memakai konfigurasi lama, jadi situs lain tidak terganggu.
  - Baris itu sudah diganti. Sertifikat kini dibuat dengan `certbot certonly --nginx -d <nama>`; catatan ini juga ada di file nginx.
- **Data:** migrasi 26 + River 8 berhasil. Isi seed: 20 member, 15 akun terhubung, 3 menunggu verifikasi, 88 faktur belum diklaim, dan 7 penukaran.
  - Akun demo disalin ke `dev-local/staging/vps-seed/` dan sudah dihapus dari server.
  - Kode OTP member (staging) tercatat di log: `journalctl -u membership-api | grep "OTP log-saja"`.
- **Uji DS-5 (4 Des):**
  - Halaman masuk admin dan onboarding member tampil tanpa error di console.
  - `api.egafood.tech/healthz` dan `/readyz` mengembalikan 200, dan HTTP dialihkan ke HTTPS.
  - Backend menerima IP asli pengunjung, bukan 127.0.0.1.
  - Backup manual berhasil.
  - Situs ERP, HPP, Meeting, Resep, dan Aether tetap normal setelah setiap `reload`.
  - Pemakaian RAM ketiga layanan sekitar 90 MB.
  - Login admin dan member belum diuji di browser, karena memasukkan kata sandi diserahkan ke Anda.
