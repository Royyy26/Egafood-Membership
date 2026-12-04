# EGAFOOD MEMBERSHIP & REWARDS — PHASE 1: PRODUCT & BUSINESS ANALYSIS

**Status:** **DISETUJUI** oleh Product Owner pada 23 November 2026. Tidak ada kode yang dibuat.

> Cakupan persetujuan: dokumen Phase 1 (Bagian A dan B) sebagai dasar Phase 2. **Keputusan bisnis (OBD) tetap terbuka** sampai diputuskan manajemen. TD yang bergantung pada OBD (mis. TD-11 dan OBD-25) baru final setelah OBD terkait diputuskan.
**Tanggal:** 23 November 2026

## Dokumen

| Dokumen | Isi |
|---|---|
| [01 — Bagian A](01-analisis-tahap-1-egafood-membership.md) | PRD & gap analysis, arsitektur, feasibility Accurate (terverifikasi dokumentasi resmi), ERD, desain database, outline API, RBAC, sitemap awal, roadmap MVP, OBD-01–26, risiko |
| [02 — Bagian B](02-phase-1-flows-benchmark-edge-cases.md) | Benchmark Captain Barbershop, user journey, flow detail, contoh perhitungan poin, edge case, evaluasi tech stack, dependency map, temuan dan keputusan tambahan, review dan kesimpulan |

## Peta 15 Deliverables Phase 1

| # | Deliverable | Lokasi |
|---|---|---|
| 1 | PRD Analysis & Gap Analysis | A §1 (G-01–G-32, konflik K-1–K-9) + B §B12.1 (G-33–G-40) |
| 2 | Business Process Flow | A §2.1, §2.5 (state machine), §2.7 |
| 3 | User Journey | B §B2 |
| 4 | Membership Registration Flow | B §B3 |
| 5 | Customer ID Mapping Flow | B §B4 (+ A §2.2, §4.11) |
| 6 | Accurate Online Integration Feasibility | A §4 (+ checklist POC P-01–P-14 di §4.12) |
| 7 | Multi-Database Synchronization Flow | B §B5 (+ A §4.6) |
| 8 | Delivery Order Processing Flow | B §B6 (+ A §2.3, §4.8) |
| 9 | Loyalty Point Calculation Flow | B §B7 (5 contoh angka) + A §2.4 |
| 10 | Reward Redemption Flow | B §B8 (+ A §2.6) |
| 11 | Edge Case Analysis | B §B9 (identifikasi customer, lintas DB, perubahan DO, pembatalan, retur, duplicate points, redemption, akun/konfigurasi/integrasi) |
| 12 | System Architecture Recommendation | A §3 + B §B10 (evaluasi stack) |
| 13 | Technical Risk & Mitigation | A §12 (R-01–R-18) |
| 14 | Development Dependency Map | B §B11 (+ A §10.2) |
| 15 | Open Business Decisions | A §11 (OBD-01–26) + B §B12.3 (OBD-27–40) |
| — | Benchmark Analysis | B §B1 |
| — | Review & kesimpulan kesiapan Phase 2 | B §B13 |
| — | Decision log teknis | A Lampiran A (TD-01–22) + B §B12.2 (TD-23–32) |
| — | Sumber verifikasi Accurate | A Lampiran B |

## Kesimpulan singkat

**Siap bersyarat** untuk Phase 2. Wireframe dan IA bisa segera dimulai. Design system menunggu brand guideline resmi dan aset Maizenaku. Phase 3 menunggu POC Accurate dan keputusan OBD prioritas P1. Detail ada di B §B13.

## Phase 3: Desain Teknis

| Dokumen | Isi | Status |
|---|---|---|
| [17 — Bagian 3.1](17-phase-3-1-arsitektur-teknis.md) | Arsitektur, struktur monorepo, adapter Accurate (data contoh / HTTP), konfigurasi tanpa hardcode, keamanan, mesin approval, pengujian, tahap implementasi I-1–I-8 | **Disetujui 23 Nov 2026** (TA-1–TA-7) |
| [18 — Bagian 3.2](18-phase-3-2-skema-database.md) | Skema database: 51 tabel dalam 9 migrasi ([18-skema-sql](../backend/migrations/)), constraint L1–L7, kolom yang menunggu POC/OBD, kunci konfigurasi, uji asap | **Disetujui 23 Nov 2026** (SK-1–SK-11) |
| [19 — Bagian 3.3](19-phase-3-3-kontrak-api.md) | Kontrak API: 94 operasi OpenAPI 3.1 ([19-api](../backend/api/)), kode error, katalog izin dan template role, migrasi 0010 (53 tabel), validator | **Disetujui 23 Nov 2026** (AP-1–AP-8) |
| [20 — Bagian 3.4](20-phase-3-4-mesin-poin-sinkron-job.md) | Mesin poin target-state, sinkron per database, 18 job, 21 skenario uji dengan model acuan ([20-mesin-poin](20-mesin-poin/)), migrasi 0011 | **Disetujui 23 Nov 2026** (MP-1–MP-10) |

Catatan: Phase 3 dimulai sebelum POC Accurate dan keputusan OBD P1 (TA-1, menyimpang dari B §B13.2). Go-live tetap menunggu keduanya.

## Implementasi

Kode ada di repositori ini (`backend/`, `admin/`). Setiap tahap diakhiri demo dan persetujuan (dokumen 17 §12).

| Dokumen | Isi | Status |
|---|---|---|
| [21 — I-1 Fondasi](21-implementasi-i1-fondasi.md) | Backend Go (auth admin + 2FA, RBAC, data scope, audit log, mesin approval, pengaturan; 23 operasi), web admin Next.js + BFF (masuk, 2FA, undangan, shell), CI, migrasi 0012 (usulan), uji ujung ke ujung | **Disetujui 24 Nov 2026** (I1-1–I1-8) |
| [22 — I-2 Integrasi](22-implementasi-i2-integrasi.md) | Integrasi Accurate dengan adapter `fixture`: OAuth lewat BFF, discovery, aktivasi dua tahap (maker-checker), sinkron customer/item/DO/faktur/retur dengan River, rekonsiliasi, kelas error; layar A-02 Database; uji ujung ke ujung | **Disetujui 24 Nov 2026** (I2-1–I2-10) |
| [23 — Hi-fi A-26–A-28](23-phase-2-2-hifi-admin-accurate-log.md) | Hi-fi Koneksi akun, Detail database, Log & error sinkron (14 frame, [design](../design/hifi-admin-accurate-log.html)); usulan endpoint log/error, putuskan akun, ubah jadwal, migrasi 0013 (I2-10) | **Disetujui 24 Nov 2026** (RAL-1–RAL-9) |
| [24 — Implementasi A-26–A-28](24-implementasi-a26-a28-log-sinkron.md) | Layar Koneksi akun, Detail database, Log & error sinkron; endpoint log/error, Coba ulang, Abaikan, payload, putuskan akun, ubah jadwal; migrasi 0013; satu error terbuka per dokumen; uji ujung ke ujung | **Disetujui 24 Nov 2026** (IL-1–IL-11) |
| [25 — Rencana I-3](25-rencana-i3-mesin-poin.md) | Rencana tahap Mesin poin: pembagian I-3a (mesin backend), I-3b (A-04 Detail DO), I-3c (hi-fi A-13, A-15, A-19–A-21); job yang dibangun dan ditunda; butir I3-1–I3-8 | **Disetujui 24 Nov 2026** (I3-1–I3-8) |
| [26 — Implementasi I-3a](26-implementasi-i3a-mesin-poin.md) | Mesin poin backend: evaluasi DO V1–V10, perhitungan nilai tepat, ledger target-state, saldo, lot FIFO, utang dan pelunasan, kedaluwarsa, UNCLAIMED, rekonsiliasi; enam job River dan pemicu dari sinkron; error sinkron tertutup sendiri (I3-8); 21 skenario emas, uji mutasi, demo lokal | **Disetujui 24 Nov 2026** (I3a-1–I3a-16) |
| [27 — Hi-fi A-13, A-15](27-phase-2-2-hifi-admin-monitoring-do-tinjau.md) | Hi-fi Monitoring DO dan Perlu ditinjau, I-3c bagian 1 (9 frame, [design](../design/hifi-admin-do-monitoring.html)); usulan perluasan daftar DO, antrean tinjau, abaikan DO/retur, penautan retur, migrasi 0014 | **Disetujui 24 Nov 2026** (RV-1–RV-10) |
| [28 — Hi-fi A-19–A-21](28-phase-2-2-hifi-admin-program-poin.md) | Hi-fi Aturan poin, Produk program & customer dikecualikan, Pengaturan poin, I-3c bagian 2 (11 frame, [design](../design/hifi-admin-program-poin.html)); usulan endpoint program, versi aturan, produk program, pengecualian, migrasi 0015 | **Disetujui 24 Nov 2026** (PP-1–PP-12) |
| [29 — Rencana I-3b](29-rencana-i3b-layar-transaksi-program.md) | Rencana build I-3b dalam dua bagian: I-3b1 Transaksi (A-13, A-04, A-15, migrasi 0014) dan I-3b2 Program dan tahap 2 aktivasi (A-19–A-21, A-02.7, migrasi 0015); layar Approval A-29 belum ada | **Disetujui 24 Nov 2026** (I3b-1–I3b-8) |
| [30 — Implementasi I-3b1](30-implementasi-i3b1-transaksi.md) | Layar Transaksi: Monitoring DO (A-13), Detail DO (A-04), Perlu ditinjau (A-15) dengan badge sidebar, tautan dari A-28; migrasi 0014; endpoint daftar/detail DO, simulasi, sinkron per DO, adjustment, abaikan/kembalikan DO, antrean tinjau, penautan dan abaikan retur; uji, uji mutasi, demo lokal | **Disetujui 25 Nov 2026** (I3b1-1–I3b1-16) |
| [31 — Hi-fi A-29](31-phase-2-2-hifi-admin-approval.md) | Hi-fi Approval, kotak masuk maker-checker (8 frame, [design](../design/hifi-admin-approval.html)); usulan tab dan hitungan di daftar approval, salinan perbandingan saat ditutup, pembatalan oleh sistem, tautan langsung, label perbandingan | **Disetujui 25 Nov 2026** (AP-1–AP-12) |
| [32 — Implementasi I-3b2](32-implementasi-i3b2-program-aktivasi.md) | Program poin: Pengaturan poin (A-21), Aturan poin (A-19), Produk program dan customer dikecualikan (A-20), Approval (A-29) dengan badge sidebar, tahap 2 aktivasi (A-02.7); migrasi 0015 dan 0016 (pembatalan pengecualian terjadwal, I3b2-9); endpoint program, versi aturan, produk program, item dan customer Accurate, customer dikecualikan, `points/start`; uji, demo lokal | **Disetujui 25 Nov 2026** (I3b2-1–I3b2-15) |
| [33 — Rencana I-4](33-rencana-i4-member-mapping.md) | Rencana tahap I-4 dalam tiga langkah: I-4a backend member (OTP log-saja, daftar, sesi, mapping, unggah bukti, klaim UNCLAIMED, `mapping.reassign`) dan layar A-03; hi-fi kecil M-09b dan A-14; I-4b aplikasi Flutter kelompok pendaftaran. Keputusan I4-1–I4-10 (RG-3, penyimpanan bukti, pemasangan Flutter) | **Disetujui 25 Nov 2026** (I4-1–I4-10) |
| [34 — Implementasi I-4a](34-implementasi-i4a-member-mapping.md) | Hasil I-4a: backend member (OTP log-saja, daftar, sesi, perangkat, profil), mapping member (HP, No. Pelanggan, pengajuan manual, unggah bukti), klaim dan pelepasan poin (`mapping.reassign`), migrasi 0017, dan layar A-03 Verifikasi mapping dengan maker-checker. Keputusan I4a-1–I4a-15 | **Disetujui 25 Nov 2026** (I4a-1–I4a-15) |
| [35 — Hi-fi M-09b dan A-14](35-phase-2-2-hifi-dokumen-tambahan-belum-diklaim.md) | Hi-fi kecil I4-7: M-09b dokumen tambahan di aplikasi member (6 frame, hanya kontrak yang ada) dan A-14 Transaksi belum diklaim per customer (5 frame, hanya lihat, ekspor tanpa data kontak). Usulan `GET /admin/unclaimed`, filter `accurate_customer_id`, ekspor, pengaturan `unclaimed.deadline_warning_days`, kiriman ulang dokumen (HD-13). Keputusan HD-1–HD-13 | **Disetujui 26 Nov 2026** (HD-1–HD-13) |
| [36 — Implementasi I-4b](36-implementasi-i4b-aplikasi-member.md) | Hasil I-4b: aplikasi member Flutter kelompok pendaftaran (M-02–M-10a termasuk M-09b), client API Dart hasil generator, endpoint `GET /membership/companies`, layar admin A-14 dengan ekspor CSV, dan kiriman ulang dokumen (HD-13). Keputusan I4b-1–I4b-12 (DO hasil unmapping belum punya jalur klaim, pemetaan kolom pendaftaran, batas ekspor) | **Disetujui 26 Nov 2026** (I4b-1–I4b-12) |
| [37 — Rencana I-5](37-rencana-i5-reward.md) | Rencana tahap Reward dalam tiga langkah: I-5a backend reward dan penukaran serta layar A-05; hi-fi A-22 Katalog Reward dan A-23 Form Reward; I-5b katalog admin dan aplikasi member kelompok reward (M-15–M-20). Keputusan I5-1–I5-12 (gambar reward, OBD-13/19/32 dengan rekomendasi Phase 1, navigasi bawah) | **Disetujui 26 Nov 2026** (I5-1–I5-12) |
| [38 — Implementasi I-5a](38-implementasi-i5a-reward-redemption.md) | Backend reward dan penukaran (katalog member, tukar dengan kunci saldo lalu reward, batal, pengembalian poin termasuk lot bertenggang) dan layar admin A-05 Redemption (antrean per status, tanda risiko, setujui massal, tolak, proses, kirim, selesai, konflik antar-admin). Keputusan I5a-1–I5a-12 | **Disetujui 26 Nov 2026** (I5a-1–I5a-12) |
| [39 — Implementasi A-22/A-23](39-implementasi-a22-a23-katalog-reward.md) | Katalog reward dan form reward di web admin: kontrak dan backend kategori, reward, stok, gambar; layar daftar, laci kategori, form, ubah stok, hapus. Dibangun tanpa hi-fi terpisah. Keputusan A22-1–A22-8 | **Disetujui 26 Nov 2026** (A22-1–A22-8) |
| [40 — Implementasi I-5b aplikasi](40-implementasi-i5b-aplikasi-reward.md) | Aplikasi member M-15–M-20 (katalog, detail, konfirmasi tukar, berhasil, penukaran saya, detail penukaran) dan navigasi bawah Beranda/Reward; header Idempotency-Key di generator; `GET /membership/points`. Keputusan I5b-1–I5b-6 | **Disetujui 26 Nov 2026** (I5b-1–I5b-6) |
| [41 — Rencana I-6](41-rencana-i6-beranda-notifikasi-overview.md) | Rencana tahap Beranda, notifikasi, dan Overview: I-6a backend dan aplikasi member (riwayat poin, transaksi, notifikasi, `outbox.dispatch` dengan push `log`/`fcm`, M-10–M-14, M-21, M-23, M-25 bagian pemberitahuan, navigasi lima tab), I-6b Overview admin A-01; A-25 Laporan jadi tahap sendiri. Butir I6-1–I6-7 | **Disetujui 26 Nov 2026** (I6-1–I6-7) |
| [42 — Implementasi I-6a](42-implementasi-i6a-beranda-transaksi-notifikasi.md) | Hasil I-6a: endpoint riwayat poin, jaringan, transaksi member, dan notifikasi; job `outbox.dispatch` dan pengingat kedaluwarsa; push `log`/`fcm`; aplikasi M-10–M-14, M-21, M-23, M-25 (pemberitahuan) dengan navigasi lima tab. Keputusan I6a-1–I6a-11 | **Disetujui 27 Nov 2026** (I6a-1–I6a-11) |
| [43 — Implementasi I-6b](43-implementasi-i6b-overview-admin.md) | Overview admin A-01: `GET /admin/dashboard/overview` dan `/admin/dashboard/charts/{chart}` dengan definisi angka RO-2, penghitung antrean yang sama dengan badge sidebar, layar konsolidasi dan satu perusahaan (angka, pesan kondisi, enam grafik dengan tabel, Perlu tindakan/Antrean tim, per perusahaan). Keputusan I6b-1–I6b-10 | **Disetujui 30 Nov 2026** (I6b-1–I6b-10) |
| [44 — Rencana I-7](44-rencana-i7-laporan.md) | Rencana Laporan admin A-25: 10 laporan (Performa campaign ditunda, Liabilitas poin ditambah), kontrak `/admin/reports`, ekspor Excel/PDF di latar belakang dengan "Ekspor saya" (migrasi 0018), tanpa hi-fi terpisah. Butir I7-1–I7-9 | **Disetujui 30 Nov 2026** (I7-1–I7-9) |
| [45 — Implementasi I-7](45-implementasi-i7-laporan.md) | Laporan admin A-25: `/admin/reports` (10 laporan, total atas semua baris, data scope), ekspor Excel/PDF di latar belakang dengan "Ekspor saya" dan unduhan teraudit, migrasi 0018, pengaturan `reports.export_retention_days` dan `reports.export_max_rows`, layar `/laporan`. Keputusan I7b-1–I7b-6 | **Disetujui 30 Nov 2026** (I7b-1–I7b-6) |
| [46 — Pelengkap layar](46-implementasi-lengkapi-layar.md) | Semua menu admin yang tersisa (A-07, A-09, A-10–A-12, A-16–A-18, A-30–A-32) dan sisa layar aplikasi member (Data profil, Keamanan & akun, Bantuan, S&K). Paket backend `adminview` (7 endpoint baca). Keputusan L-1–L-11 | **Disetujui 30 Nov 2026** (L-1–L-11) |
| [47 — Audit alur dan redesign](47-audit-alur-dan-redesign.md) | Audit alur admin dan mobile (F-1–F-9), masalah UI, rencana redesign R-1–R-6 | **Disetujui 2 Des 2026** (F-4, F-5, F-6, F-9; R-1 design system v2 RD-1–RD-5; R-2 shell dan komponen; R-3 migrasi layar admin; R-4 mobile v2; R-5 aksesibilitas dan responsif; R-6 muat dan gerak; redesign selesai; R-7 soft depth mobile disetujui, hasil build disetujui) |
| [48 — Rencana revisi V](48-rencana-revisi-v.md) | 8 poin revisi: Rp5 juta = 1 poin (pola tabungan), basis faktur, dua role, tanpa TOTP admin, hubungkan lewat HP, member terhubung, promo, nomor CS; tahap V-1–V-4 | **Rencana disetujui 2 Des 2026** (Q1 tabungan; Q2–Q4 terbuka); V-1 basis faktur dan tabungan poin **disetujui**; V-3 hubungkan lewat HP, kategori oleh admin, Member terhubung **disetujui**; V-4 Info & Promosi dan nomor CS **disetujui**; V-2 dua role, admin tanpa TOTP, member HP + kata sandi, lupa kata sandi **disetujui**; revisi V-1–V-4 selesai |
