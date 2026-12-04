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

- File deploy ada di `deploy/vps/`: `docker-compose.yml`, `Caddyfile`, `admin.Dockerfile`, `db-init/`, `server-setup.sh`, `deploy.sh`, dan `backup.sh`. Konfigurasi build web member ada di `mobile/config/staging-vps.json`.
- Kunci pemilik database hanya dipakai saat migrasi (`deploy.sh`) dan tidak disimpan di kontainer backend.
- Caddy menimpa `X-Forwarded-For` dengan IP asli pengunjung, sehingga `TRUST_PROXY=true` aman dipakai.
- File Render dan Vercel, serta gambar seed Supabase, sudah dihapus dari repo.
- Rahasia server disimpan di `dev-local/staging/vps.env` dan kunci SSH di `dev-local/staging/ssh/`. Keduanya tidak di-commit.
