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
