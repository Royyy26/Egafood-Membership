# Egafood Membership & Rewards

Program loyalitas Maizenaku: aplikasi member Android (Flutter), web admin (Next.js + BFF), dan backend Go yang
membaca Delivery Order dari beberapa database Accurate Online.

| Folder | Isi |
|---|---|
| `docs/` | Dokumen keputusan per tahap. Mulai dari `docs/00-…` (indeks dan status persetujuan). |
| `backend/` | API, worker (job sinkron Accurate), migrasi, dan kontrak OpenAPI. Lihat `backend/README.md`. |
| `admin/` | Web admin dan BFF. Lihat `admin/README.md`. |
| `design/` | Design system (CSS, ikon, logo) yang disalin ke aplikasi. |
| `wireframes/` | Wireframe dan hi-fi yang sudah disetujui. |
| `scripts/` | Pemeriksaan lintas proyek (hardcode, uji SQL). |

Aturan kerja: setiap tahap harus disetujui sebelum tahap berikutnya dimulai (`docs/03` §0). Tidak ada nama
perusahaan, jumlah database, atau angka bisnis yang ditulis langsung di kode; `scripts/check_hardcode.py`
memeriksanya di CI.
