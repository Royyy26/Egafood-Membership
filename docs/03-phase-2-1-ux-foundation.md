# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.1
## UX Foundation, Information Architecture, User Flow, dan Wireframe Low-Fidelity

**Tanggal:** 23 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 23 November 2026
**Dasar:** Phase 1 (disetujui), lihat [00-phase-1-index.md](00-phase-1-index.md)
**Wireframe:** [wireframes/mobile-lowfi.html](../wireframes/mobile-lowfi.html) · [wireframes/admin-lowfi.html](../wireframes/admin-lowfi.html) · 2.1b: [admin-lowfi-2.html](../wireframes/admin-lowfi-2.html) · [admin-lowfi-3.html](../wireframes/admin-lowfi-3.html)

---

## 0. Pembagian Phase 2

Phase 2 dipecah menjadi tiga tahap, masing-masing dengan titik persetujuan. Bagian yang bergantung pada brand guideline tidak dikerjakan dengan tebakan.

| Tahap | Isi | Prasyarat | Status |
|---|---|---|---|
| **2.1 (dokumen ini)** | Prinsip desain, navigasi, IA final, inventaris layar & state, user flow, panduan microcopy, aksesibilitas, wireframe low-fi mobile & admin | Phase 1 disetujui | **Disetujui 23 Nov 2026** |
| 2.2 | Design direction (moodboard 2–3 alternatif), color palette, typography, design tokens, component library | **Brand guideline resmi Egafood + aset dan warna kemasan Maizenaku** | Bagian 1 (studi brand + 3 arah visual) selesai, lihat [04](04-phase-2-2-brand-study-design-direction.md); arah **C. Cokelat Kemasan** dipilih 23 Nov 2026. Bagian 2 (hi-fi + fondasi design system) revisi 2 **disetujui** 23 Nov 2026, lihat [05](05-phase-2-2-hifi-cokelat-kemasan.md). Bagian 3 (component library mobile) **disetujui** 23 Nov 2026, lihat [06](06-phase-2-2-component-library.md). Bagian 4 (hi-fi kelompok pendaftaran dan verifikasi) **disetujui** 23 Nov 2026; state wajibnya (Bagian 2 dokumen 07) **disetujui** 23 Nov 2026, lihat [07](07-phase-2-2-hifi-pendaftaran.md). Bagian 5 (hi-fi kelompok beranda dan transaksi) **disetujui** 23 Nov 2026, lihat [08](08-phase-2-2-hifi-beranda-transaksi.md). Bagian 6 (hi-fi kelompok reward dan penukaran) **disetujui** 23 Nov 2026, lihat [09](09-phase-2-2-hifi-reward-penukaran.md). Bagian 7 (hi-fi kelompok notifikasi, profil, dan lainnya) **disetujui** 23 Nov 2026; seluruh hi-fi mobile selesai, lihat [10](10-phase-2-2-hifi-notifikasi-profil.md). Bagian 8 (adaptasi design system untuk web admin desktop) **disetujui** 23 Nov 2026, termasuk RA-1–RA-7. Bagian 9 (hi-fi admin A-05 Antrean Redemption) **disetujui** 23 Nov 2026, termasuk RX-1–RX-6. Bagian 10 (hi-fi admin A-03 Verifikasi Mapping) **disetujui** 23 Nov 2026, termasuk RM-1–RM-7. Bagian 11 (hi-fi admin A-04 Detail DO) **disetujui** 23 Nov 2026, termasuk RD-1–RD-7. Bagian 12 (hi-fi admin A-02 Database Management) **disetujui** 23 Nov 2026, termasuk RDB-1–RDB-7. Bagian 13 (hi-fi admin A-01 Overview Dashboard) **disetujui** 23 Nov 2026, termasuk RO-1–RO-7; hi-fi admin prioritas selesai. Lihat [11](11-phase-2-2-admin-design-system.md), [12](12-phase-2-2-hifi-admin-redemption.md), [13](13-phase-2-2-hifi-admin-mapping.md), [14](14-phase-2-2-hifi-admin-do.md), [15](15-phase-2-2-hifi-admin-database.md), [16](16-phase-2-2-hifi-admin-overview.md) |
| 2.3 | High-fidelity mobile & admin (desktop + tablet), interactive prototype, handoff spec | 2.1 + 2.2 disetujui; keputusan tool desain (lihat §10) | — |

**Phase 3 (desain teknis):** Bagian 3.1 (arsitektur) **disetujui** 23 Nov 2026, lihat [17](17-phase-3-1-arsitektur-teknis.md). Bagian 3.2 (skema database) **disetujui** 23 Nov 2026, lihat [18](18-phase-3-2-skema-database.md). Bagian 3.3 (kontrak API) **disetujui** 23 Nov 2026, termasuk AP-1–AP-8, lihat [19](19-phase-3-3-kontrak-api.md). Bagian 3.4 (mesin poin, sinkron, job) **disetujui** 23 Nov 2026, termasuk MP-1–MP-10, lihat [20](20-phase-3-4-mesin-poin-sinkron-job.md).

**Implementasi:** I-1 Fondasi **disetujui** 24 Nov 2026, termasuk migrasi 0012 dan I1-1–I1-8, lihat [21](21-implementasi-i1-fondasi.md). I-2 Integrasi (data contoh) **disetujui** 24 Nov 2026, termasuk I2-1–I2-10, lihat [22](22-implementasi-i2-integrasi.md). Hi-fi A-26 Koneksi akun, A-27 Detail database, dan A-28 Log & error sinkron beserta usulan endpoint log dan migrasi 0013 **disetujui** 24 Nov 2026, termasuk RAL-1–RAL-9, lihat [23](23-phase-2-2-hifi-admin-accurate-log.md). Hasil build A-26–A-28 (endpoint, migrasi 0013, tiga layar) **disetujui** 24 Nov 2026, termasuk IL-1–IL-11, lihat [24](24-implementasi-a26-a28-log-sinkron.md). Rencana I-3 Mesin poin (I-3a mesin, I-3b A-04, I-3c hi-fi lanjutan) **disetujui** 24 Nov 2026, termasuk I3-1–I3-8, lihat [25](25-rencana-i3-mesin-poin.md). Hasil I-3a Mesin poin (backend) **disetujui** 24 Nov 2026, termasuk I3a-1–I3a-16, lihat [26](26-implementasi-i3a-mesin-poin.md). Hi-fi A-13 Monitoring DO dan A-15 Perlu ditinjau (I-3c bagian 1) beserta usulan endpoint dan migrasi 0014 **disetujui** 24 Nov 2026, termasuk RV-1–RV-10, lihat [27](27-phase-2-2-hifi-admin-monitoring-do-tinjau.md). Hi-fi A-19 Aturan poin, A-20 Produk program, dan A-21 Pengaturan poin (I-3c bagian 2) beserta usulan endpoint dan migrasi 0015 **disetujui** 24 Nov 2026, termasuk PP-1–PP-12, lihat [28](28-phase-2-2-hifi-admin-program-poin.md). Rencana I-3b (I-3b1 Transaksi, lalu I-3b2 Program dan tahap 2 aktivasi) **disetujui** 24 Nov 2026, termasuk I3b-1–I3b-8, lihat [29](29-rencana-i3b-layar-transaksi-program.md). Hasil I-3b1 Transaksi (A-13 Monitoring DO, A-04 Detail DO, A-15 Perlu ditinjau, migrasi 0014) **disetujui** 25 Nov 2026, termasuk I3b1-1–I3b1-16, lihat [30](30-implementasi-i3b1-transaksi.md). Hi-fi A-29 Approval beserta usulan perluasan daftar approval dan kolom `decision_diff`, `cancelled_by`, `cancel_reason` **disetujui** 25 Nov 2026, termasuk AP-1–AP-12, lihat [31](31-phase-2-2-hifi-admin-approval.md). Hasil I-3b2 Program poin dan tahap 2 aktivasi (A-19–A-21, A-29, A-02.7, migrasi 0015) **disetujui** 25 Nov 2026, termasuk I3b2-1–I3b2-15, lihat [32](32-implementasi-i3b2-program-aktivasi.md). Rencana I-4 Member dan mapping **disetujui** 25 Nov 2026, termasuk I4-1–I4-10, lihat [33](33-rencana-i4-member-mapping.md). Hasil I-4a Backend member, mapping, klaim poin, dan A-03 Verifikasi mapping (migrasi 0017) **disetujui** 25 Nov 2026, termasuk I4a-1–I4a-15, lihat [34](34-implementasi-i4a-member-mapping.md). Hi-fi M-09b Dokumen tambahan dan A-14 Transaksi belum diklaim beserta usulan `GET /admin/unclaimed`, ekspor, dan pengaturan `unclaimed.deadline_warning_days` **disetujui** 26 Nov 2026, termasuk HD-1–HD-13, lihat [35](35-phase-2-2-hifi-dokumen-tambahan-belum-diklaim.md). Hasil I-4b Aplikasi member kelompok pendaftaran (Flutter M-02–M-10a termasuk M-09b), A-14 Transaksi belum diklaim, endpoint `GET /membership/companies`, dan HD-13 **disetujui** 26 Nov 2026, termasuk I4b-1–I4b-12, lihat [36](36-implementasi-i4b-aplikasi-member.md). Rencana I-5 Reward (I-5a backend dan A-05, hi-fi A-22/A-23, I-5b katalog admin dan aplikasi reward) **disetujui** 26 Nov 2026, termasuk I5-1–I5-12, lihat [37](37-rencana-i5-reward.md). I-5a Backend reward dan A-05 Redemption **disetujui** 26 Nov 2026, termasuk I5a-1–I5a-12, lihat [38](38-implementasi-i5a-reward-redemption.md). A-22 Katalog reward dan A-23 Form reward (dibangun tanpa hi-fi terpisah) **disetujui** 26 Nov 2026, termasuk A22-1–A22-8, lihat [39](39-implementasi-a22-a23-katalog-reward.md). Hasil I-5b aplikasi member (M-15–M-20, navigasi bawah Beranda/Reward, `GET /membership/points`, header Idempotency-Key di generator) **disetujui** 26 Nov 2026, termasuk I5b-1–I5b-6, lihat [40](40-implementasi-i5b-aplikasi-reward.md). Rencana I-6 Beranda, notifikasi, dan Overview (I-6a backend dan aplikasi member, I-6b Overview A-01; A-25 Laporan tahap sendiri) **disetujui** 26 Nov 2026, termasuk I6-1–I6-7, lihat [41](41-rencana-i6-beranda-notifikasi-overview.md). Hasil I-6a (endpoint riwayat poin, jaringan, transaksi member, notifikasi, `outbox.dispatch`, push `log`/`fcm`, aplikasi M-10–M-14, M-21, M-23, M-25 bagian pemberitahuan, navigasi lima tab) **disetujui** 27 Nov 2026, termasuk I6a-1–I6a-11, lihat [42](42-implementasi-i6a-beranda-transaksi-notifikasi.md). Hasil I-6b Overview admin A-01 (`GET /admin/dashboard/overview`, `/admin/dashboard/charts/{chart}`, layar konsolidasi dan satu perusahaan) **disetujui** 30 Nov 2026, termasuk I6b-1–I6b-10, lihat [43](43-implementasi-i6b-overview-admin.md). Tahap I-6 selesai. Rencana I-7 Laporan A-25 (10 laporan, kontrak `/admin/reports` dan `/admin/exports`, ekspor Excel/PDF di latar belakang, migrasi 0018, tanpa hi-fi terpisah) **disetujui** 30 Nov 2026, termasuk I7-1–I7-9, lihat [44](44-rencana-i7-laporan.md). I-7 Laporan A-25 (layar `/laporan`, ekspor Excel/PDF dengan "Ekspor saya", unduhan teraudit) **disetujui** 30 Nov 2026, termasuk I7b-1–I7b-6, lihat [45](45-implementasi-i7-laporan.md); tahap I-7 selesai. Pelengkap layar (semua menu admin tersisa A-07, A-09, A-10–A-12, A-16–A-18, A-30–A-32, dan Data profil, Keamanan & akun, Bantuan, S&K di aplikasi member; aksi yang butuh aturan baru belum dibangun) **disetujui** 30 Nov 2026, termasuk L-1–L-11, lihat [46](46-implementasi-lengkapi-layar.md). Audit alur dan rencana redesign **disetujui** 2 Des 2026: perbaikan F-4, F-5, F-6, F-9 lalu R-1 design system v2, lihat [47](47-audit-alur-dan-redesign.md). Design system v2 ([hi-fi](../design/hifi-v2-design-system.html), RD-1–RD-5) **disetujui** 2 Des 2026 dan menggantikan arah visual dokumen 05/06/11 untuk tampilan; struktur layar dan alur tetap. R-2 (lapisan `egafood-v2.css`, sidebar berkelompok, komponen bersama `ui.tsx`) **disetujui** 2 Des 2026. R-3 (migrasi layar admin ke v2) **disetujui** 2 Des 2026; lanjut R-4 mobile. R-4 (token dan skala tipe mobile v2, tanpa Montserrat) **disetujui** 2 Des 2026. R-5 (kontras WCAG AA, cek admin 1024 px dan mobile 360 px) **disetujui** 2 Des 2026; redesign R-1–R-5 selesai. R-6 (kerangka muat admin/mobile, gerak halus yang berhenti saat kurangi gerakan) **disetujui** 2 Des 2026. R-7 soft depth (3D) aplikasi member (SD-1–SD-7, design/hifi-v3-soft-depth.html) **disetujui** 2 Des 2026; hasil build di Flutter **disetujui** 2 Des 2026. Rencana revisi V (V-1–V-4) **disetujui** 2 Des 2026, lihat [48](48-rencana-revisi-v.md). V-1 (faktur sebagai dokumen poin, pola tabungan Rupiah per poin, migrasi 0020) **disetujui** 2 Des 2026. V-3 (daftar tanpa kategori, hubungkan hanya lewat HP, kategori oleh admin, layar Member terhubung, migrasi 0021) **disetujui** 2 Des 2026. V-4 (Info & Promosi, nomor CS, migrasi 0022) **disetujui** 2 Des 2026 (dokumen 48 §11). Desain V-2 (dua role, admin tanpa TOTP, member HP + kata sandi, lupa kata sandi) **disetujui** 2 Des 2026 (dokumen 48 §12); hasil build (migrasi 0023–0024) **disetujui** 2 Des 2026 (dokumen 48 §13); revisi V-1–V-4 selesai.

Wireframe di tahap ini **sengaja abu-abu**, tanpa warna brand, ikon final, atau tipografi final. Tujuannya mengunci struktur, urutan informasi, dan alur sebelum visual.

---

## 1. Prinsip Desain Egafood Membership

Prinsip ini diturunkan dari PRD 18.2/18.7, temuan benchmark (Bagian B §B1.6), dan karakter pengguna (pemilik toko, distributor, agen).

| # | Prinsip | Artinya di layar |
|---|---|---|
| P1 | **Angka poin selalu jujur dan bisa ditelusuri** | Setiap angka poin punya asal (No. DO, perusahaan, alasan). Σ riwayat = saldo. Tidak ada label teknis (`null`, kode error) di UI |
| P2 | **Status sebelum promosi** | Jika akun atau mapping belum selesai, kartu aksi itu tampil paling atas di Beranda, di atas banner promo |
| P3 | **Jelaskan "Pending" di tempat** | Setiap transaksi Pending menampilkan timeline langkah yang sudah dan belum terpenuhi, tanpa perlu menghubungi CS |
| P4 | **Satu layar, satu tugas utama** | Satu tombol primer per layar. Aksi sekunder sebagai teks/outline |
| P5 | **Tenang dan lega, bukan ramai** | Whitespace sebagai pemisah. Kartu hanya untuk objek yang bisa ditindaklanjuti (reward, transaksi). Tanpa latar berornamen, tanpa gradient berlebihan |
| P6 | **Dibangun untuk HP menengah dan sinyal lemah** | Skeleton, cache data terakhir, gambar terkompresi, ukuran teks bisa diperbesar |
| P7 | **Bahasa toko, bukan bahasa sistem** | "Poin siap ditukar", bukan "Available". "Menunggu pembayaran faktur", bukan "INVOICE_PAID pending" |

---

## 2. Keputusan Navigasi (OBD-27)

**Default yang dipakai di wireframe:** mengikuti PRD 18.3: **Beranda · Transaksi · Reward · Notifikasi · Profil** (5 tab, tanpa tombol tengah).

Alasan:
- Aksi utama benchmark (Scan) belum ada di MVP Egafood. Scan-to-Earn baru ada di Phase 3, sehingga tombol tengah tanpa fungsi akan menjadi anti-pattern.
- Notifikasi sebagai tab sesuai PRD. Badge jumlah belum dibaca menggantikan ikon lonceng di header.
- Profil sebagai tab karena berisi fitur penting yang sering dipakai (akun pelanggan terhubung / Customer ID Mapping), bukan hanya pengaturan.

Jika manajemen memilih pola benchmark, perubahan hanya terjadi di shell navigasi dan tidak mengubah isi layar.

---

## 3. Information Architecture Final — Mobile

Perubahan dibanding sitemap awal (Bagian A §9.1) ditandai **(Δ)**.

```
Egafood Membership (Android)
├── Splash
├── Onboarding (maks. 3 slide, bisa dilewati)
├── Auth
│   ├── Masuk/Daftar (satu layar input nomor HP; sistem menentukan login atau registrasi)   (Δ digabung)
│   ├── Verifikasi OTP
│   ├── Pilih Kategori
│   ├── Lengkapi Profil (form per kategori)
│   ├── Persetujuan S&K + Privasi (checkbox di langkah profil, link ke teks penuh)          (Δ digabung)
│   └── Bantuan masuk / Ganti nomor HP
├── [Beranda]
│   ├── Kartu aksi wajib (verifikasi / hubungkan akun pelanggan), hanya bila belum selesai
│   ├── Kartu Member + Saldo (Poin siap ditukar · Pending · Akan kedaluwarsa) → Detail Saldo
│   ├── Pintasan: Transaksi · Riwayat Poin · Tukar Poin · Akun Pelanggan                     (Δ 4 pintasan; QR Member dihapus, lihat §12)
│   ├── Progres reward ("Butuh X poin lagi untuk …")
│   ├── Reward pilihan (carousel horizontal)
│   ├── Promo (banner)
│   └── Transaksi terbaru (3)
│   └── Detail Saldo → "Cara poin dihitung"
├── [Transaksi]
│   ├── Tab: Transaksi | Riwayat Poin                                                        (Δ Riwayat Poin pindah ke sini)
│   ├── Transaksi: filter status (Semua/Pending/Siap/Dibatalkan/Dikoreksi) + filter perusahaan
│   │   └── Detail Transaksi (produk eligible vs tidak, perhitungan, timeline status, riwayat koreksi)
│   └── Riwayat Poin: 1 entri ledger = 1 baris, saldo berjalan, referensi
├── [Reward]
│   ├── Tab: Katalog | Penukaran Saya
│   ├── Katalog: chip kategori (7 kategori PRD) + toggle "Poin saya cukup"
│   │   └── Detail Reward → Konfirmasi (bottom sheet + alamat) → Berhasil
│   └── Penukaran Saya → Detail Penukaran (pelacak status + resi)
├── [Notifikasi]
│   └── Daftar (dikelompokkan per hari) → deep link ke transaksi/penukaran/promo
└── [Profil]
    ├── Kartu identitas (QR Member dihapus, lihat §12)
    ├── Akun Pelanggan Terhubung (daftar mapping per perusahaan + status) → Hubungkan baru
    │   ├── Cari dengan nomor HP saya (default, TD-24)
    │   ├── Masukkan No. Pelanggan
    │   └── Ajukan verifikasi manual (unggah bukti)
    ├── Jaringan (Distributor: daftar agen; Agen: distributor), read-only
    ├── Data Profil
    ├── Pengaturan (notifikasi, PIN/biometrik, perangkat)
    ├── Bantuan & FAQ · Hubungi Kami
    ├── Syarat & Ketentuan · Kebijakan Privasi
    ├── Hapus Akun (G-34)
    ├── Keluar
    └── Versi aplikasi
```

**Promosi:** PRD 10.11 menyediakan "Promotion Detail". Di MVP, promosi diakses dari banner Beranda menuju layar Detail Promo (tidak ada tab sendiri).

---

## 4. Inventaris Layar Mobile & State

Legenda state: **D** default · **L** loading (skeleton) · **E** empty · **Er** error · **Off** offline (data cache) · **S** success · **X** khusus.

| ID | Layar | PRD | State yang wajib dirancang | Wireframe 2.1 |
|---|---|---|---|---|
| M-01 | Splash | 10.1 | D | — (trivial) |
| M-02 | Onboarding | 10.1 | D | ✅ |
| M-03 | Masuk/Daftar | 10.2 | D, Er (format salah), X (akun diblokir) | ✅ |
| M-04 | OTP | 4.1 | D, Er (salah/kedaluwarsa), X (terkunci, cooldown kirim ulang) | ✅ |
| M-05 | Pilih Kategori | 4.1 | D | ✅ |
| M-06 | Lengkapi Profil | 4.2 | D, Er (validasi field) | ✅ |
| M-07 | Hubungkan Akun Pelanggan (pilih jalur) | 8.2 | D | ✅ |
| M-07b | Isi No. Pelanggan *(ditambahkan 23 Nov 2026, RG-10 dokumen 07)* | 8.2 | D, X (>1 perusahaan → pilih perusahaan), E (→ M-08 tidak ditemukan) | — (hi-fi langsung) |
| M-07c | Ajukan Verifikasi Manual *(ditambahkan 23 Nov 2026, RG-10 dokumen 07)* | 8.2 | D, Er (validasi) | — (hi-fi langsung) |
| M-08 | Hasil cari via HP | 8.2 | D, E (tidak ditemukan → jalur lain), X (>1 perusahaan) | ✅ |
| M-09 | Status Pengajuan Mapping | 8.4 | X (Pending / Ditolak + alasan / Terhubung) | ✅ (Pending) |
| M-10 | Beranda | 5.1 | D (terverifikasi), X (belum verifikasi), L, Off | ✅ (2 varian) |
| M-11 | Detail Saldo | 5.2 | D, X (ada point debt, OBD-13) | ✅ |
| M-12 | Transaksi | 10.5 | D, E, L, Er | ✅ |
| M-13 | Detail Transaksi | 10.5 | D, X (Pending dengan timeline / Dikoreksi / Dibatalkan) | ✅ (Pending) |
| M-14 | Riwayat Poin | 10.6 | D, E, L | ✅ |
| M-15 | Katalog Reward | 10.7 | D, E, L | ✅ |
| M-16 | Detail Reward | 10.8 | D, X (poin kurang / stok habis / tidak sesuai kategori) | ✅ |
| M-17 | Konfirmasi Penukaran | 10.9 | D, Er (PRICE_CHANGED, OUT_OF_STOCK, POINTS_INSUFFICIENT) | ✅ |
| M-18 | Penukaran Berhasil | 10.9 | S | ✅ |
| M-19 | Penukaran Saya | 10.9 | D, E | ✅ (E) |
| M-20 | Detail Penukaran | 10.9 | D, X (Ditolak + refund / Dibatalkan) | ✅ |
| M-21 | Notifikasi | 10.10 | D, E | ✅ |
| M-22 | Detail Promo | 10.11 | D | — (2.3) |
| M-23 | Profil | 10.4 | D | ✅ |
| ~~M-24~~ | ~~QR Member (layar penuh)~~ | 10.4 | — | **Dihapus** (§12) |
| M-25 | Pengaturan | 18.4 | D | — (2.3) |
| M-26 | Bantuan & FAQ | 18.4 | D | — (2.3) |
| M-27 | Hapus Akun | G-34 | D, X (konfirmasi ganda, peringatan poin hangus) | — (2.3) |
| M-28 | Error & offline global | 18.6 | Er (server), Off (tanpa koneksi) | ✅ |
| M-29 | Skeleton loading pola umum | 18.6 | L | ✅ |

---

## 5. Information Architecture & Inventaris — Web Admin

IA admin mengikuti Bagian A §9.2 tanpa perubahan struktur. Prinsip layout admin:
- **Sidebar kiri** (modul) + **top bar** (pemilih **cakupan perusahaan**: "Semua perusahaan" atau satu database, sesuai data scope admin, G-28) + area konten.
- **Tabel sebagai pola utama** (filter di atas, aksi massal, kolom bisa diatur, ekspor). **Detail sebagai panel/halaman** dengan tab.
- **Antrean kerja** (verifikasi, mapping, redemption, needs review, approval) memakai pola *inbox*: daftar di kiri, detail di kanan.
- Tablet (≥768 px): sidebar menjadi rail ikon, tabel berubah menjadi daftar kartu untuk kolom yang tidak muat.

Layar kritis yang di-wireframe di 2.1:

| ID | Layar | Alasan kritis |
|---|---|---|
| A-01 | Overview Dashboard (consolidated/per perusahaan) | PRD 11.1, 12.5 |
| A-02 | Accurate → Database Management | Inti integrasi multi-DB (PRD 12) |
| A-03 | Verifikasi Mapping (side-by-side) | Pencegah poin salah orang (G-04) |
| A-04 | Detail DO (baris, revisi, accrual, ledger) | Transparansi perhitungan & audit |
| A-05 | Antrean Redemption | Operasional reward |

Layar admin lainnya (±20 layar, Bagian A §18.5 / §9.2) dirancang di 2.3 memakai pola yang sama.

### 5.1 Tambahan Phase 2.1b: seluruh layar admin low-fi (23 Nov 2026)

**Status:** **DISETUJUI** oleh Product Owner pada 23 November 2026. Usulan tambahan dan pertanyaan di bawah tetap terbuka sampai diputuskan.

Dikerjakan setelah 2.1 disetujui, sambil menunggu brand guideline. Wireframe: [admin-lowfi-2.html](../wireframes/admin-lowfi-2.html) dan [admin-lowfi-3.html](../wireframes/admin-lowfi-3.html).

| ID | Layar | Rujukan |
|---|---|---|
| A-06 | Login & 2FA | Keamanan (Bagian A) |
| A-07 | Daftar Member | PRD 11.2 |
| A-08 | Detail Member (tab: ringkasan, akun pelanggan, transaksi, ledger, redemption, sesi, audit) | PRD 11.2, TD-27 |
| A-09 | Verifikasi Member (inbox) | PRD 11.2, G-18 |
| A-10 | Konflik & Duplikat Mapping | PRD 11.3, TD-26, TD-27 |
| A-11 | Customer Accurate per database + mapping manual | PRD 11.3 |
| A-12 | Riwayat Mapping | PRD 11.3 |
| A-13 | Monitoring DO | PRD 11.4, 12.5 |
| A-14 | Transaksi Belum Diklaim | OBD-06 |
| A-15 | Perlu Ditinjau (retur tanpa referensi, non-IDR, DO berubah setelah ditukar, dugaan duplikat lintas DB) | Bagian B §B9 |
| A-16 | Validasi Poin (hanya mode MANUAL) | PRD 13.3, OBD-04 |
| A-17 | Ledger Poin | PRD 15.9 |
| A-18 | Adjustment & Bonus | PRD 11.5, OBD-13 |
| A-19 | Aturan Poin berversi | PRD 11.5 |
| A-20 | Produk Program & Customer Dikecualikan per database | TD-25 |
| A-21 | Pengaturan Poin (aktivasi, kedaluwarsa, claim window, ambang approval) | OBD-04, OBD-06 |
| A-22 | Katalog Reward | PRD 11.6 |
| A-23 | Form Reward | PRD 11.6, 15.10 |
| A-24 | Campaign & Banner | PRD 11.8 (pasca-MVP sesuai roadmap) |
| A-25 | Laporan (11 laporan) | PRD 11.9, 12.5 |
| A-26 | Koneksi Akun Accurate | PRD 12.1, 15.3 |
| A-27 | Detail Database (jadwal, cursor, rekonsiliasi, webhook) | PRD 12.6 |
| A-28 | Log & Error Sinkronisasi + "Sinkron semua database aktif" | PRD 12.4 |
| A-29 | Approval (maker-checker, tampilan diff) | Bagian A |
| A-30 | Pengguna & Role (cakupan data, 2FA) | PRD 13 |
| A-31 | Audit Log | PRD 15.13 |
| A-32 | Konfigurasi Sistem | Aturan F/G instruksi proyek |

Perubahan pola di 2.1b:
- **Sidebar akordeon.** Dengan ±35 menu, hanya grup yang aktif yang terbuka. Grup yang tertutup menampilkan total badge tugas yang menunggu. A-01–A-05 masih memakai sidebar versi lama; akan diseragamkan di 2.3.
- **Revisi A-01.** Versi 2.1 hanya punya 4 KPI, sehingga belum memenuhi PRD 11.1. Sekarang 14 angka PRD tampil dalam satu strip ringkas, dan 6 grafik PRD lewat pemilih grafik.
- **Revisi A-02.** Tombol "Sinkron semua database aktif" ditambahkan (PRD 12.4).

Usulan tambahan yang perlu persetujuan, karena tidak ada di PRD:
- "Batas per member" dan "Jenis pemenuhan" (barang dikirim vs voucher digital) pada reward.
- "Batas bonus per member" dan "Perkiraan biaya" pada campaign.
- Ambang "redemption nilai tinggi".

Pertanyaan baru:
1. Apakah member yang di-suspend tetap mendapat akrual poin, atau hanya tidak bisa menukar?
2. Apakah semua kategori member butuh verifikasi akun, atau hanya Distributor?
3. Apakah ada SSO perusahaan untuk login admin?
4. Berapa lama audit log disimpan?
5. Apakah reward tetap global, atau ada reward khusus per perusahaan?
6. Bagaimana aturan poin bila kategori member berubah: mengikuti kategori pada tanggal DO?

---

## 6. User Flow Kritis

### 6.1 Pengguna baru sampai poin pertama terlihat

```mermaid
flowchart LR
    A[Onboarding] --> B[Masuk/Daftar: No HP] --> C[OTP] --> D[Pilih kategori] --> E[Lengkapi profil + S&K]
    E --> F{Hubungkan akun pelanggan sekarang?}
    F -- Ya --> G[Cari via HP] --> H{Ditemukan?}
    H -- Ya, HP cocok --> I[Terhubung otomatis] --> K[Beranda: poin lama yang bisa diklaim tampil Pending]
    H -- Ya, perlu verifikasi --> J[Status: Menunggu verifikasi] --> K2[Beranda + kartu aksi status]
    H -- Tidak --> L[Coba No. Pelanggan / Ajukan manual] --> J
    F -- Nanti --> K3[Beranda + kartu aksi 'Hubungkan akun pelanggan']
```

### 6.2 "Kenapa poin saya belum bisa dipakai?"

```mermaid
flowchart LR
    A[Beranda: Pending 453.888] --> B[Detail Saldo] --> C[Daftar transaksi Pending] --> D[Detail Transaksi]
    D --> E[Timeline: DO tercatat ✓ · Faktur terbit ✓ · Pembayaran lunas ⏳]
    E --> F[Teks: 'Poin siap ditukar setelah faktur INV-… lunas']
```

### 6.3 Tukar poin

```mermaid
flowchart LR
    A[Katalog, toggle 'Poin saya cukup'] --> B[Detail Reward] --> C[Bottom sheet konfirmasi<br/>saldo sebelum/sesudah + alamat] --> D{Server validasi}
    D -- OK --> E[Berhasil + No. Penukaran] --> F[Penukaran Saya → pelacak status]
    D -- Harga berubah/stok habis/poin kurang --> G[Pesan spesifik + aksi berikutnya]
```

### 6.4 Admin: verifikasi mapping

```mermaid
flowchart LR
    A[Antrean Verifikasi] --> B[Pilih pengajuan] --> C[Panel side-by-side:<br/>data registrasi vs data Accurate + indikator risiko]
    C --> D{Keputusan}
    D -- Setujui --> E[Terhubung + klaim transaksi unclaimed + notifikasi member]
    D -- Tolak --> F[Alasan wajib → notifikasi member]
    D -- Minta info --> G[Pesan ke member, status tetap Pending]
```

### 6.5 Admin: menambah database Accurate baru

```mermaid
flowchart LR
    A[Database Management] --> B[Refresh daftar database] --> C[DB baru: 'Ditemukan, belum aktif']
    C --> D[Aktifkan: pilih jadwal sync + tanggal backfill] --> E[Sync pelanggan & item]
    E --> F{Produk eligible dikonfigurasi?}
    F -- Belum --> G[Banner: 'Perhitungan poin dijeda sampai produk Maizenaku dipilih' → tombol konfigurasi]
    F -- Sudah --> H[Perhitungan poin aktif]
```

---

## 7. Panduan Microcopy

### 7.1 Istilah (UI ↔ sistem)

| Istilah sistem | Teks UI (Bahasa Indonesia) |
|---|---|
| Available Points | **Poin siap ditukar** |
| Pending Points | **Poin tertunda** (dengan penjelasan "menunggu …") |
| Expiring Points | **Akan kedaluwarsa** |
| Redeemed | **Sudah ditukar** |
| Reversed | **Dibatalkan** (DO batal/hapus) |
| Adjustment | **Dikoreksi** (DO berubah/retur) |
| Unclaimed → claimed | **Poin dari transaksi sebelumnya** |
| Customer ID Mapping | **Akun pelanggan terhubung** |
| Membership ID | **ID Member** |
| Database perusahaan | **Perusahaan** (contoh: "PT EGA MULTI CIPTA") |
| Point debt (OBD-13) | **Koreksi tertunda** (akan dipotong dari poin berikutnya) |

### 7.2 Teks timeline Pending (bergantung OBD-04)

Komponen timeline dirancang generik dengan 3–4 langkah. Isi teks mengikuti mode aktivasi:

| Mode | Langkah timeline | Teks status |
|---|---|---|
| `INVOICE_ISSUED` | DO tercatat → Faktur terbit → Poin siap | "Poin siap setelah faktur diterbitkan" |
| `INVOICE_PAID` (dipakai sebagai contoh di wireframe) | DO tercatat → Faktur terbit → Pembayaran lunas → Poin siap | "Poin siap setelah faktur INV-… lunas" |
| `MANUAL` | DO tercatat → Diverifikasi tim Egafood → Poin siap | "Sedang diverifikasi tim Egafood" |
| Akun/mapping belum verified | + langkah "Akun terverifikasi" | "Selesaikan verifikasi akun agar poin bisa dipakai" |

### 7.3 Pesan error (contoh)

| Kode | Teks |
|---|---|
| `POINTS_INSUFFICIENT` | "Poin siap ditukar Anda belum cukup. Kurang 120.000 poin." |
| `OUT_OF_STOCK` | "Maaf, stok reward ini baru saja habis." |
| `PRICE_CHANGED` | "Jumlah poin untuk reward ini berubah menjadi 260.000. Lanjutkan?" |
| OTP salah | "Kode salah. Sisa 3 percobaan." |
| Tidak ditemukan (mapping) | "Kami belum menemukan akun pelanggan dengan nomor ini. Coba masukkan No. Pelanggan, atau ajukan verifikasi manual." (respons seragam, anti-enumerasi) |
| Offline | "Anda sedang offline. Menampilkan data terakhir (diperbarui 10:42)." |

Aturan umum: kalimat aktif, tanpa menyalahkan pengguna, selalu ada langkah berikutnya, tanpa kode teknis.

---

## 8. Aksesibilitas & Device

| Aspek | Standar (usulan) |
|---|---|
| Lebar layar | Dirancang di 360 dp, diuji 320–480 dp. Teks tidak terpotong pada font scale 130% |
| Target sentuh | Minimal 48×48 dp |
| Kontras | WCAG 2.1 AA (4,5:1 teks normal, 3:1 teks besar/ikon). **Wajib diuji pada palet brand di 2.2** (merah tua/hijau di latar terang) |
| Warna bukan satu-satunya penanda | Status poin selalu punya teks/ikon, bukan hanya warna hijau/merah |
| Angka | Pemisah ribuan titik (1.000.000), tanpa singkatan pada saldo utama |
| Android minimum | Usulan Android 8.0 (API 26)+, dikonfirmasi berdasarkan data perangkat pengguna (OBD-41) |
| Performa | Gambar reward ≤150 KB (WebP), skeleton < 300 ms, cache saldo & transaksi untuk offline |
| Gerak | Animasi ≤ 250 ms, fungsional (transisi, feedback), menghormati pengaturan "kurangi animasi" |

---

## 9. Arah Visual (hipotesis untuk 2.2, BELUM diterapkan)

- **Tema terang**, latar putih/krem lembut. Premium dicapai lewat restraint, bukan tema gelap ala benchmark.
- **Warna brand Egafood** (merah tua wordmark, hijau daun) sebagai aksen terbatas: satu warna primer untuk aksi, satu untuk status positif. Warna kemasan **Maizenaku** dipakai pada elemen program (kartu member/program). Menunggu aset resmi.
- **Hijau ≠ "berhasil" otomatis.** Jika hijau adalah warna brand, warna status sukses perlu dibedakan (hue atau ikon) agar tidak ambigu. Diputuskan di 2.2.
- Tipografi: satu keluarga sans-serif dengan angka tabular untuk poin. Kandidat diajukan di 2.2 setelah melihat font brand resmi.

---

## 10. Keputusan & Pertanyaan Phase 2

| ID | Pertanyaan | Rekomendasi | Dibutuhkan untuk |
|---|---|---|---|
| OBD-27 | Navigasi PRD vs benchmark | PRD (dipakai di wireframe) | Konfirmasi di 2.1 |
| OBD-41 | Versi Android minimum | Android 8.0+ (API 26) | 2.3 / Phase 6 |
| OBD-42 | Bahasa aplikasi: hanya Indonesia atau + Inggris | Indonesia saja di MVP, struktur siap i18n | 2.3 |
| OBD-43 | Tool desain hi-fi & prototype: **Figma** (perlu otorisasi koneksi Figma di sesi ini) atau prototype HTML interaktif | Figma, standar handoff untuk tim Flutter/Next.js | 2.3 |
| OBD-44 | Tema terang (rekomendasi) vs gelap seperti benchmark | Terang | 2.2 |
| — | Brand guideline resmi + aset Maizenaku | **Wajib** | 2.2 |

> Penomoran OBD dilanjutkan dari Phase 1 (OBD-01–40). OBD-41 sampai 44 di sini baru.

---

## 11. Cara Mereview Wireframe

1. Buka [wireframes/mobile-lowfi.html](../wireframes/mobile-lowfi.html) dan [wireframes/admin-lowfi.html](../wireframes/admin-lowfi.html) di browser.
2. Setiap layar punya **ID (M-xx/A-xx)** dan **catatan** di bawahnya (rujukan PRD, keputusan, state lain).
3. Yang perlu dinilai: **urutan informasi, isi layar, alur, istilah**. Jangan menilai warna, font, atau ikon (sengaja netral).
4. Komentar cukup dengan ID layar. Contoh: "M-10: pindahkan progres reward ke atas pintasan".

---

## 12. Log Perubahan Setelah Persetujuan

| Tanggal | Perubahan | Diputuskan oleh | Alasan | Dampak |
|---|---|---|---|---|
| 23 Nov 2026 | **QR Member dihapus dari MVP** (kartu/tombol QR di Beranda, pintasan "QR Member", QR di Profil, layar M-24) | Product Owner | Poin dihitung otomatis dari Delivery Order di Accurate; tidak ada proses scan oleh kasir, sales, atau admin, sehingga QR tidak punya fungsi | Mengubah PRD 10.4 (QR di profil) dan 18.6 (komponen "QR Membership"). Membatalkan usulan G-26 "QR statis di MVP" dan field QR payload pada `GET /membership/profile` (Bagian A §7). Pintasan keempat diganti **Akun Pelanggan** (status Customer ID Mapping). Item roadmap jangka panjang "QR kemasan / Scan-to-Earn" (PRD 20 Phase 3) tidak terpengaruh dan tetap di luar MVP |
| 23 Nov 2026 | **Penolakan redemption boleh tanpa mengembalikan stok** (RX-4, dokumen 12) | Product Owner | Jika alasan penolakan adalah stok fisik kosong, menambah stok sistem +1 membuat katalog menampilkan stok yang tidak ada | Mengubah Phase 1 §B8 (REJECTED: stok +1) menjadi stok +1 **kecuali admin mematikan pilihan "Kembalikan 1 stok ke katalog"**. Pengembalian poin tidak berubah (selalu penuh). Pilihan admin dicatat di audit log dan `reward_stock_movements`. Pembatalan oleh member tetap stok +1 |
| 23 Nov 2026 | **Status mapping baru "Menunggu dokumen member"** (RM-3 dan RM-4, dokumen 13) | Product Owner | Bukti member kadang belum cukup tetapi belum layak ditolak; admin perlu meminta dokumen tanpa menutup pengajuan | Menambah status di alur mapping Phase 1 §B4. Batas balasan bawaan 7 hari (Konfigurasi sistem); setelah lewat, pengajuan kembali ke antrean verifikasi dengan penanda "Tidak ada balasan", **tidak** ditolak otomatis. Aplikasi member butuh layar baru M-09b (pesan admin + unggah dokumen) |
| 23 Nov 2026 | **Maker-checker untuk klaim poin saat mapping** (RM-2, dokumen 13) | Product Owner | Mapping yang mengklaim banyak DO lama langsung memindahkan poin dalam jumlah besar | Menambah daftar maker-checker Phase 1: jika total poin yang diklaim saat mapping di atas ambang (Konfigurasi sistem, contoh 1.000.000), persetujuan admin pertama menjadi "diajukan" dan keputusan akhir oleh approver kedua |
| 23 Nov 2026 | **Adjustment manual atas DO selalu lewat approver kedua** (RD-2, dokumen 14) | Product Owner | Adjustment yang terikat ke DO menimpa hasil hitung otomatis mesin poin | Mengubah maker-checker Phase 1 (hanya di atas ambang OBD-23) menjadi: adjustment yang terikat ke DO **selalu** butuh approver kedua (maker ≠ checker), berapa pun jumlahnya. Ambang OBD-23 tetap berlaku untuk adjustment yang tidak terikat ke DO |
| 23 Nov 2026 | **Adjustment manual dikecualikan dari hitungan "sudah diposting" mesin poin** (RD-3, dokumen 14) | Product Owner | Jika ikut dihitung, revisi DO berikutnya akan membatalkan adjustment manual tanpa terlihat | Mengubah rumus Phase 1 §B7.1: `posted` = Σ entri ledger accrual yang dibuat mesin poin saja (EARNING, ACTIVATION, ADJUSTMENT/REVERSAL otomatis). Adjustment manual dicatat dengan sumber terpisah dan tetap masuk saldo member, tetapi tidak memengaruhi `delta` revisi. Tab Ledger DO menampilkannya terpisah dari selisih target |
| 23 Nov 2026 | **Maker-checker untuk aktivasi database, nonaktifkan integrasi, dan sinkron ulang rentang tanggal** (RDB-2, dokumen 15) | Product Owner | Ketiga aksi bisa mengubah atau menahan poin banyak member sekaligus | Menambah daftar maker-checker Phase 1: ketiga aksi diajukan oleh satu Super Admin dan diputuskan oleh Super Admin lain (maker ≠ checker). Akibat operasional: minimal dua akun Super Admin aktif. Masuk ke inbox Approval (A-29) |
| 23 Nov 2026 | **Poin "Ditahan sementara" ditampilkan di aplikasi member** (RDB-5, dokumen 15) | Product Owner | Saat database dinonaktifkan, poin tertunda menjadi ON_HOLD (V1); member perlu tahu kenapa poin tidak bergerak | Menambah state di hi-fi mobile M-13/M-14: poin tertunda dari database itu tetap terlihat dengan label "Ditahan sementara" dan penjelasan singkat, tanpa nama database. Frame mobile tambahan dibuat menyusul. Mengikuti rekomendasi OBD-18 (bekukan), yang belum diputuskan |
| 23 Nov 2026 | **Definisi "Member aktif" dan tampilan liabilitas di Overview** (G-29, dokumen 16 §3.1) | Product Owner | PRD belum mendefinisikan member aktif; nilai Rupiah per poin (OBD-02) belum diputuskan | Member aktif = member terhubung dengan minimal satu DO yang menghasilkan poin dalam 30 hari terakhir. Liabilitas di Overview hanya dalam poin sampai OBD-02 diputuskan. Isi Overview sama untuk semua role, kecuali "Perlu tindakan" yang disaring per role dan data scope |
| 23 Nov 2026 | **Desain teknis dan coding dimulai sebelum POC Accurate dan keputusan OBD P1** (TA-1, dokumen 17 §1.1) | Product Owner | Rencana implementasi bertahap disetujui; integrasi Accurate di balik adapter dengan data contoh | Menyimpang dari urutan Phase 1 B §B13.2. Hal yang belum diputuskan dibuat konfigurasi/strategi dan ditandai terblokir; mapper respons Accurate ditulis setelah POC; go-live tetap menunggu POC P-01–P-14 dan OBD P1. TD-01–TD-32 dikonfirmasi sebagai keputusan arsitektur (TA-2) |
| 23 Nov 2026 | **Mapping yang menunggu dokumen member atau disuspend tetap memegang customer** (SK-6, dokumen 18 §10) | Product Owner | Tanpa aturan ini, customer bisa diajukan member lain selama mapping menunggu dokumen tambahan (RM-3) atau sedang disuspend | Memperluas aturan Phase 1 A §6.2 "satu customer hanya satu mapping aktif": status yang memegang customer kini `PENDING_VERIFICATION`, `WAITING_MEMBER_DOCUMENT`, `LINKED`, `SUSPENDED`. Dijaga indeks unik `mcm_customer_active_uq`. Customer baru bisa diajukan member lain setelah mapping ditolak atau di-unmap |
| 23 Nov 2026 | **Antrean redemption tidak dibatasi data scope perusahaan** (AP-8, dokumen 19 §5.3) | Product Owner | Poin member gabungan lintas perusahaan (TD-23), sehingga satu penukaran tidak milik satu database | Pengecualian dari aturan Phase 1 A §8 "scope berlaku pada semua data transaksional". Akses redemption hanya dibatasi izin `redemptions:*`. Data lain (DO, mapping, database, Overview, pengajuan) tetap dibatasi data scope |
| 23 Nov 2026 | **Accrual yang menjadi UNCLAIMED karena unmapping mendapat tenggat baru dan tidak diklaim otomatis** (MP-6, dokumen 20 §3.5) | Product Owner | Tanpa tenggat baru, DO lama langsung kedaluwarsa saat unmapping. Sistem juga tidak bisa membedakan unmapping karena salah mapping (poin milik pemilik yang benar) dari pergantian pemilik toko (poin milik pemilik lama, EC-C11) | Melengkapi Phase 1 B §B4.3 butir 8. Tenggat = `max(trans_date, tanggal unmapping) + claim_window_days`. Accrual itu ditetapkan admin lewat layar transaksi belum diklaim (`unclaimed:approve`); klaim otomatis saat LINKED hanya untuk accrual yang belum pernah dimiliki member mana pun |
| 24 Nov 2026 | **2FA wajib untuk semua admin** (I1-3, dokumen 21 §8) | Product Owner | Semua role admin melihat data member dan transaksi lintas perusahaan; kata sandi saja tidak cukup | Memperketat dokumen 17 §8 (sebelumnya 2FA wajib hanya untuk role yang bisa mengonfigurasi atau menyetujui) dan Phase 1 A §3.4. Admin baru wajib mengaktifkan TOTP saat masuk pertama kali; tanpa 2FA tidak ada sesi |
| 24 Nov 2026 | **Template Super Admin memegang semua izin katalog** (I1-4 opsi A, dokumen 21 §6.2) | Product Owner | Aturan anti-eskalasi (izin role yang diberikan harus dimiliki pemberi) membuat Super Admin tidak bisa memberi role Admin Membership dan Marketing | Mengubah matriks Phase 1 A §8: `mappings.unlink:create` dan `rewards:edit_content` ditambahkan ke template Super Admin. Pemisahan tugas tetap dijaga mesin approval: Super Admin yang mengajukan tidak bisa menyetujui pengajuannya sendiri (maker ≠ checker) |
| 24 Nov 2026 | **Nomor HP customer Accurate dinormalisasi ke +62 hanya untuk nomor seluler** (I2-7, dokumen 22 §4) | Product Owner | Pencocokan member dengan customer Accurate (I-4) butuh format nomor yang seragam; nomor kantor atau format tak dikenal tidak boleh memicu kecocokan otomatis | Nomor dengan awalan 8 setelah kode negara dan 9–13 digit nasional disimpan sebagai `+62…`. Nomor lain disimpan kosong di kolom ternormalisasi dan tidak dipakai untuk pencocokan otomatis; nilai asli tetap tersimpan |
| 24 Nov 2026 | **Satu akun Accurate integrasi untuk seluruh sistem** (RAL-1, dokumen 23) | Product Owner | Menyimpan akun kedua sebagai akun terpisah membuat sebagian database bisa berpindah akun tanpa disadari | Mengubah perilaku I-2: callback OAuth menolak akun Accurate yang berbeda dari akun yang belum diputus (`ACCOUNT_MISMATCH`). Mengganti akun hanya lewat pemutusan yang disetujui, lalu menghubungkan akun baru |
| 24 Nov 2026 | **Maker-checker untuk memutus akun Accurate** (RAL-2, dokumen 23) | Product Owner | Memutus akun menghentikan sinkron semua database sekaligus | Menambah daftar maker-checker: jenis approval `ACCURATE_ACCOUNT_DISCONNECT`, diajukan dengan ketik email akun dan alasan, diputuskan Super Admin lain yang memegang `accurate.account:configure`. Akibat operasional: minimal dua admin dengan izin itu |
| 24 Nov 2026 | **Ubah jadwal sinkron tanpa persetujuan kedua, dengan batas minimum dari pengaturan** (RAL-3, dokumen 23) | Product Owner | Interval tidak mengubah poin, tetapi interval terlalu pendek berisiko terkena batas laju Accurate | Wajib alasan dan audit log. Kunci pengaturan baru `sync.min_interval_minutes` diisi di Konfigurasi sistem, tanpa nilai bawaan di kode |
| 24 Nov 2026 | **Payload mentah dokumen yang gagal dibaca disimpan; payload hanya dibuka pemegang `sync_logs:sync`** (RAL-5, dokumen 23) | Product Owner | Admin perlu melihat apa yang dikirim Accurate untuk dokumen yang gagal; payload berisi data pribadi customer | Mengubah perilaku sinkron I-2: dokumen gagal disimpan di `accurate_raw_documents` (append-only). Membuka payload tercatat di audit log; nomor telepon tidak disamarkan; peran yang hanya memegang `sync_logs:view` tidak bisa membukanya |
| 24 Nov 2026 | **Satu error sinkron terbuka per dokumen** (IL-1, dokumen 24) | Product Owner | Dokumen rusak yang sama tercatat ulang setiap run sehingga badge dan daftar error membengkak | Mengubah perilaku pencatatan error I-2: saat dokumen gagal lagi, error terbuka lama ditandai `RETRIED` oleh sistem dan error baru dicatat; indeks unik di 0013 menjaganya. Error tidak selesai otomatis bila dokumen kemudian berhasil (tetap lewat Coba ulang atau Abaikan) |
| 24 Nov 2026 | **Minimum interval sinkron juga berlaku saat aktivasi database** (IL-8, dokumen 24) | Product Owner | Satu aturan untuk semua tempat jadwal diisi | Dialog aktivasi A-02 menolak interval di bawah `sync.min_interval_minutes`; pengaturan kosong → `SETTING_REQUIRED` |
| 24 Nov 2026 | **Adjustment manual tidak boleh membuat saldo bucket negatif dan tidak membuat utang poin** (I3-7, dokumen 25) | Product Owner | Dokumen 20 hanya mengatur pelunasan untuk adjustment positif; utang dari adjustment manual tidak ada di Phase 1 dan tidak terlihat oleh maker | Pengajuan adjustment manual (termasuk `DO_POINT_ADJUSTMENT`) ditolak 422 `INSUFFICIENT_BALANCE` bila hasilnya membuat bucket negatif, diperiksa saat diajukan dan saat dieksekusi |
| 24 Nov 2026 | **Error sinkron dokumen selesai sendiri** (I3-8, IL-1 b, dokumen 25) | Product Owner | Error lama yang sudah diperbaiki di Accurate membingungkan antrean | Error `OPEN` ditandai `RESOLVED` tanpa admin bila dokumen yang sama berhasil disimpan di run berikutnya |
| 24 Nov 2026 | **DO yang tidak berhak poin langsung bertarget 0, tidak masuk Perlu ditinjau** (I3a-1, dokumen 26) | Product Owner | DO yang ditolak V2, V3, V4, V5, atau V7 tidak perlu ditinjau manusia | Hasilnya REVERSED/target 0 walau ada masalah data lain; poin yang sempat diposting dibalik |
| 24 Nov 2026 | **Retur produk bukan program bernilai 0; beberapa retur atas satu baris dibatasi qty DO** (I3a-2, dokumen 26) | Product Owner | Model acuan hanya memodelkan satu retur atas produk program | Retur produk lain tidak memicu tinjauan; total retur melebihi qty DO → Perlu ditinjau `RETURN_EXCEEDS_DO` |
| 24 Nov 2026 | **Data yang tidak bisa ditebak masuk Perlu ditinjau** (I3a-3, I3a-6, dokumen 26) | Product Owner | Nilai tidak ditebak (dokumen 20 §2) | `inclusive_tax` kosong → `INCOMPLETE_DATA`; tanpa versi aturan → `RULE_MISSING`; tanggal DO pindah program → `PROGRAM_CHANGED` |
| 24 Nov 2026 | **Program ENDED tetap dihitung untuk DO dalam periodenya; `effective_to` inklusif** (I3a-5, dokumen 26) | Product Owner | Revisi DO lama setelah program berakhir tetap memakai aturan periodenya | Program aktif dicari dengan status ACTIVE atau ENDED pada tanggal DO |
| 24 Nov 2026 | **Evaluasi tidak mengklaim UNCLAIMED; mapping dicabut tidak memindahkan poin** (I3a-7, dokumen 26) | Product Owner | Klaim dan pemindahan punya aturan dan jejak audit sendiri | Klaim lewat alur I-4; pemilik lama dipertahankan sampai `mapping.reassign` (I-4) |
| 24 Nov 2026 | **Penonaktifan database memulai ulang masa tunggu** (I3a-14, dokumen 26) | Product Owner | Poin ON_HOLD tidak boleh matang diam-diam | `activation_eligible_since` dikosongkan; masa tunggu dihitung lagi setelah aktif kembali |
| 24 Nov 2026 | **Abaikan DO di Perlu ditinjau: langsung bila belum ada poin, maker-checker bila sudah ada poin** (RV-2, dokumen 27) | Product Owner | DO yang diabaikan tidak dihitung lagi; poin yang sudah tercatat menjadi tetap | Wajib alasan 5–500 karakter dan audit. DO dengan poin tercatat → approval baru `DO_REVIEW_IGNORE` (checker `points.adjustment:approve`). DO diabaikan bisa dikembalikan ke evaluasi |
| 24 Nov 2026 | **Penautan retur tanpa DO lewat maker-checker** (RV-3, RV-7, dokumen 27) | Product Owner | Admin memilih poin siapa yang dikurangi, sama beratnya dengan adjustment terikat DO (RD-2) | Approval baru `RETURN_LINK` (checker `points.adjustment:approve`). Penautan disimpan terpisah dari referensi Accurate agar bertahan saat sinkron ulang. Pilihan "adjustment manual" di A-15 diganti penautan; adjustment tetap di A-04. Abaikan retur cukup alasan dan audit |
| 24 Nov 2026 | **Retur tanpa referensi yang tidak memuat produk program ditutup otomatis** (RV-4, dokumen 27) | Product Owner | Retur seperti itu tidak berdampak poin dan hanya memenuhi antrean | Mengubah perilaku sinkron I-2: retur tanpa referensi DO hanya `PENDING_REVIEW` bila memuat produk program |
| 24 Nov 2026 | **Sinkron ulang satu DO ikut mengambil ulang faktur dan retur yang tertaut** (RV-5, dokumen 27) | Product Owner | Satu-satunya cara mendeteksi retur yang dihapus di Accurate sampai P-15 terverifikasi | Memperluas I3-6; retur yang sudah dihapus ditandai `deleted_in_source` |
| 24 Nov 2026 | **Setiap versi aturan poin wajib punya persentase umum** (PP-1, dokumen 28) | Product Owner | DO yang belum diklaim tidak punya kategori dan selalu memakai aturan umum (MP-5) | Kategori tanpa persentase sendiri memakai persentase umum. Satu versi berisi semua kategori dengan satu tanggal berlaku |
| 24 Nov 2026 | **Versi aturan dan perubahan program berlaku paling cepat besok; pengajuan yang lewat tanggal batal** (PP-2, dokumen 28) | Product Owner | Versi dicatat saat DO pertama dihitung, sehingga versi yang berlaku hari ini tidak mengenai DO hari ini yang sudah dihitung | Persetujuan pada atau setelah tanggal berlaku ditolak `RULE_DATE_PASSED`. Versi pertama program draf berlaku sejak tanggal mulai program |
| 24 Nov 2026 | **Kategori member untuk aturan poin = kategori saat DO pertama dihitung** (PP-4, dokumen 28) | Product Owner | Riwayat kategori member per tanggal tidak disimpan; ini perilaku mesin I-3a | Mengoreksi catatan wireframe A-19 ("kategori pada tanggal DO"). DO yang diklaim dihitung ulang dengan kategori member saat klaim (MP-5) |
| 24 Nov 2026 | **Perubahan produk program lewat maker-checker** (PP-5, dokumen 28) | Product Owner | Produk program menentukan poin semua DO satu database | Approval baru `ELIGIBLE_PRODUCTS_CHANGE` (checker `eligible_products:approve`). Konfigurasi pertama sebuah database boleh berlaku sejak tanggal mulai program; perubahan berikutnya paling cepat besok |
| 24 Nov 2026 | **Customer dikecualikan tanpa persetujuan kedua, paling cepat besok** (PP-7, dokumen 28) | Product Owner | Katalog tidak punya izin approve untuk pengecualian, dan pengecualian tidak berlaku surut | Pemegang `excluded_customers:edit`, alasan 5–500 karakter, audit. Mengakhiri pengecualian juga paling cepat besok |
| 24 Nov 2026 | **Basis aktivasi, masa tunggu, masa klaim, dan sumber nilai terkunci setelah program berlaku** (PP-8, dokumen 28) | Product Owner | Mesin membaca nilai ini setiap evaluasi, sehingga perubahan ikut mengubah DO tertunda atau DO lama yang sudah diklaim | Setelah berlaku hanya nama, tanggal berakhir, dan masa berlaku poin (untuk poin baru) yang bisa diubah. Mengoreksi klaim wireframe A-21 bahwa mode aktivasi dicatat per accrual |
| 24 Nov 2026 | **Perubahan program berlaku lewat maker-checker; program draf diubah langsung** (PP-9, dokumen 28) | Product Owner | Program menentukan poin semua member | Approval baru `PROGRAM_CHANGE` (maker `point_rules:edit`, checker `point_rules:approve`), juga untuk memberlakukan program draf. Kolom keputusan bisnis boleh kosong selama draf, wajib saat berlaku (SK-3) |
| 24 Nov 2026 | **Menyalakan perhitungan poin database (tahap 2 aktivasi) tanpa persetujuan kedua** (I3b-3, dokumen 29) | Product Owner | Program dan produk program database itu sudah melewati maker-checker; tombol hanya menyalakan hasilnya | Izin `accurate.databases:configure`, dengan audit. Ditolak `NOT_READY` bila database belum aktif, belum ada program berlaku, atau produk program belum disetujui. Setelah menyala, DO yang belum dihitung dievaluasi bertahap |
| 24 Nov 2026 | **Pengajuan aturan dan program yang lewat tanggal berlaku dibatalkan sistem** (I3b-5, dokumen 29) | Product Owner | Menjalankan PP-2 tanpa status approval baru | Job harian mengubah pengajuan menjadi `CANCELLED` dengan catatan "Lewat tanggal berlaku" |
| 24 Nov 2026 | **Retur tanpa produk program ditutup otomatis hanya bila perhitungan poin database berjalan** (I3b-8, dokumen 29) | Product Owner | Selama poin dijeda produk program belum ada, padahal konfigurasi pertama boleh berlaku mundur (PP-5) | Melengkapi RV-4. Saat tahap 2 aktivasi, retur tanpa referensi di database itu diperiksa ulang |
| 25 Nov 2026 | **Adjustment manual DO hanya untuk poin siap ditukar** (I3b1-1, dokumen 30; berbeda dari hi-fi A-04.4) | Product Owner | Poin tertunda masih bisa berubah oleh mesin; adjustment di bucket tertunda akan bercampur dengan posting mesin, padahal RD-3 memisahkan keduanya | Pengajuan `DO_POINT_ADJUSTMENT` ditolak 409 `STATE_CONFLICT` `details.reason = POINTS_NOT_AVAILABLE` bila poin DO belum siap ditukar; tombol di A-04 nonaktif dengan keterangan. Bucket adjustment selalu siap ditukar |
| 25 Nov 2026 | **Adjustment manual tidak mengubah state accrual menjadi `ADJUSTED`** (I3b1-2, dokumen 30) | Product Owner | `ADJUSTED` adalah hasil mesin; adjustment manual dicatat terpisah (RD-3) | Ledger mencatat entri dengan sumber `MANUAL_ADJUSTMENT`; Detail DO menampilkan poin efektif dan menyebut adjustment manual serta target mesin secara terpisah |
| 25 Nov 2026 | **Perbandingan pengajuan disimpan saat pengajuan ditutup** (AP-5, dokumen 31) | Product Owner | Perbandingan dihitung dari data saat dibuka; untuk pengajuan yang sudah selesai angka "sekarang" sudah berubah dan menyesatkan | Kolom `approval_requests.decision_diff` ditulis dalam transaksi keputusan (Setujui: sebelum executor berjalan; Tolak dan Batal: saat itu). Detail pengajuan yang selesai memakai salinan ini |
| 25 Nov 2026 | **Pembatalan oleh sistem dibedakan dari pembatalan pengaju** (AP-6, dokumen 31) | Product Owner | Riwayat dan audit harus menyebut siapa yang menutup pengajuan; job PP-2 (I3b-5) membatalkan tanpa admin | Kolom `cancelled_by` (`MAKER`/`SYSTEM`) dan `cancel_reason`, wajib terisi untuk status `CANCELLED`. Job lewat tanggal berlaku menulis `SYSTEM` dan "Lewat tanggal berlaku" |
| 25 Nov 2026 | **Hitung ulang saat konfigurasi berlaku surut** (I3b2-3, dokumen 32) | Product Owner | PP-5 mengizinkan konfigurasi pertama berlaku mundur; tanpa hitung ulang, DO yang sudah dievaluasi sebelumnya tetap tanpa poin | DO di database yang poinnya `RUNNING` dihitung ulang mulai tanggal berlaku saat program draf disetujui berlaku atau perubahan produk program bertanggal hari ini atau sebelumnya disetujui. Mesin hanya memposting selisih (TD-07) |
| 25 Nov 2026 | **Langkah persiapan A-02.7 berbeda dari hi-fi** (I3b2-4, dokumen 32) | Product Owner | Tanggal mulai milik program, bukan database; kategori member berasal dari mapping, bukan kategori customer Accurate | Langkah: Sinkron aktif, Item tersinkron, Program berlaku, Produk program disetujui. Langkah "Tanggal mulai program" dan "Kategori customer" di hi-fi A-02.7 tidak dibangun |
| 25 Nov 2026 | **Pengecualian customer yang belum mulai boleh dibatalkan** (I3b2-9, dokumen 32) | Product Owner | Salah pilih customer sebelumnya hanya bisa diperkecil menjadi satu hari, dan DO pada hari itu tetap tidak berpoin | Pengecualian berstatus Terjadwal bisa dibatalkan dengan alasan, tercatat di audit log, dan tidak pernah berlaku. Pengecualian yang sudah berlaku tetap hanya bisa diakhiri |
| 25 Nov 2026 | **Draf program terkunci selama pengajuan berlakunya menunggu** (I3b2-11, dokumen 32) | Product Owner | Yang disetujui checker harus sama dengan yang ia periksa | API menolak perubahan draf dan versi pertama aturan dengan 409 `STATE_CONFLICT` (`ACTIVATION_PENDING`) sampai pengajuan diputuskan atau dibatalkan |
| 25 Nov 2026 | **OTP log-saja hanya di luar produksi** (I4-2, dokumen 33) | Product Owner | Penyedia OTP (OBD-20) belum dipilih | Kode OTP ditulis ke log server untuk dev/staging; server produksi menolak berjalan dengan pengirim log |
| 25 Nov 2026 | **"Kirim lewat SMS" ikut menunggu jeda kirim ulang** (I4-3, menjawab RG-3 dokumen 07) | Product Owner | Mencegah penyalahgunaan dan biaya SMS | Di M-04 tombol SMS nonaktif dengan hitung mundur yang sama dengan Kirim ulang; kirim lewat SMS dihitung sebagai kirim ulang |
| 25 Nov 2026 | **Mapping menunggu checker bila klaim di atas ambang** (I4-6, dokumen 33) | Product Owner | Mapping tanpa klaim membingungkan member (RM-2) | Mapping tetap PENDING sampai `MAPPING_CLAIM_ABOVE_THRESHOLD` diputuskan; bila ditolak checker, mapping kembali ke antrean A-03 dengan catatan penolakan |
| 25 Nov 2026 | **Pengajuan manual wajib No. Pelanggan** (I4a-4, dokumen 34) | Product Owner | Setiap mapping harus menunjuk satu customer; pengajuan tanpa customer butuh desain admin memilih customer | `POST /membership/customer-mapping/manual-request` tanpa `customer_no` dijawab 422 `REQUIRED` |
| 25 Nov 2026 | **Akun VERIFIED saat mapping pertama terhubung** (I4a-5, dokumen 34) | Product Owner | Phase 1 §B3.3; pencabutan status akun karena unmapping tidak diatur | Status akun menjadi VERIFIED pada mapping `LINKED` pertama dan tetap VERIFIED setelah unmapping |
| 25 Nov 2026 | **Customer yang sudah dipegang member lain ditolak tanpa kasus konflik** (I4a-6, dokumen 34) | Product Owner | Satu mapping aktif per customer (SK-6); alur konflik menunggu hi-fi A-10–A-12 | Pengajuan kedua dijawab 409 `STATE_CONFLICT` (`CUSTOMER_UNAVAILABLE`) dan percobaannya tercatat di audit log |
| 25 Nov 2026 | **Satu jawaban NOT_FOUND untuk pencarian akun pelanggan** (I4a-8, dokumen 34) | Product Owner | Anti-enumerasi data customer | No. Pelanggan yang tidak ada, ada di perusahaan lain, atau customer yang dikecualikan dijawab sama |
| 25 Nov 2026 | **A-03 berbeda dari hi-fi** (I4a-14, dokumen 34 §5) | Product Owner | Tidak ada field atau keputusan untuk bagian itu | Tanpa nomor pengajuan, kolom hasil pemeriksaan, penanda target 1×24 jam, daftar customer dengan HP sama, dan centang jenis dokumen; member hanya melihat label alasan penolakan |
| 26 Nov 2026 | **A-14 hanya untuk melihat; klaim DO belum diklaim hanya lewat mapping** (HD-6, dokumen 35) | Product Owner | Klaim punya masa klaim, ambang, dan approver kedua sendiri (RM-2, MP-6) | Tidak ada aksi assign atau tolak di A-14; izin `unclaimed:approve` tidak dipakai |
| 26 Nov 2026 | **Nomor kontak customer yang belum menjadi member tidak ditampilkan dan tidak diekspor** (HD-9, HD-10, dokumen 35) | Product Owner | Belum ada dasar persetujuan komunikasi; data kontak dikelola di Accurate | A-14 hanya menulis HP Ada atau Kosong; ekspor CSV tanpa HP, WhatsApp, email, dan alamat, dan setiap ekspor tercatat di audit log |
| 26 Nov 2026 | **Kiriman ulang dokumen member dengan foto yang sama dijawab sukses** (HD-13, dokumen 35) | Product Owner | Endpoint dokumen belum mendukung Idempotency-Key; tiket unggah sekali pakai menjadi kuncinya | Bila semua `upload_ids` sudah terpakai untuk mapping itu oleh member yang sama, backend mengembalikan status saat ini tanpa menulis apa pun (dibuat di I-4b) |
| 26 Nov 2026 | **DO yang dilepas dari mapping yang dicabut ditandai terpisah di A-14; cara menetapkannya ke member belum diputuskan** (I4b-1, dokumen 36) | Product Owner | MP-6 meminta penetapan oleh admin di layar belum diklaim, HD-6 membuat layar itu hanya lihat | Tidak dihitung di potensi poin, tidak diklaim otomatis, ditulis "perlu ditetapkan admin". Keputusan aturannya terbuka |
| 26 Nov 2026 | **Pemetaan kolom pendaftaran per kategori** (I4b-6, dokumen 36) | Product Owner | Kontrak belum punya email dan pencarian distributor | Agen: nama toko → `company_name`, pemilik → `name`, distributor teks bebas. Distributor: perusahaan → `company_name`, PIC → `name` dan `pic_name`, wilayah → `distribution_area`. Pelanggan: nama → `name`. Alamat wajib di ketiganya; email tidak diminta |
| 26 Nov 2026 | **Kandidat akun pelanggan lewat HP tidak tercentang otomatis** (I4b-9, dokumen 36) | Product Owner | Satu nomor HP bisa tercatat di customer milik orang lain | Member memilih sendiri; tombol nonaktif sampai ada pilihan |
| 26 Nov 2026 | **Beranda M-10a sebelum I-6 hanya berisi status mapping** (I4b-11, dokumen 36) | Product Owner | Saldo, reward, dan navigasi dibangun di I-6 | Satu kartu aksi menurut prioritas (dokumen diminta → diverifikasi → ditolak → ajakan hubungkan) dan daftar "Akun pelanggan Anda" |
| 26 Nov 2026 | **Gambar reward disajikan lewat alamat tetap yang bisa di-cache** (I5-3, dokumen 37) | Product Owner | Gambar katalog bukan data pribadi; URL bertanda tangan membuat gambar diunduh ulang | Hanya gambar reward aktif atau nonaktif; draf tidak disajikan. Bukti foto mapping tetap lewat URL bertanda tangan |
| 26 Nov 2026 | **Penukaran diblokir selama ada koreksi tertunda** (I5-4, rekomendasi OBD-13, EC-RD9) | Product Owner | Mencegah poin yang akan dikoreksi ikut ditukar | Kontrak menjawab `PENDING_CORRECTION`; M-16 menampilkan alasannya |
| 26 Nov 2026 | **Member hanya bisa membatalkan penukaran saat Diajukan** (I5-5, rekomendasi OBD-19) | Product Owner | Setelah disetujui, barang mulai disiapkan | Setelah disetujui hanya admin yang bisa menolak, dengan poin dikembalikan |
| 26 Nov 2026 | **Poin yang dikembalikan dari lot kedaluwarsa menjadi lot baru dengan masa tenggang** (I5-6, rekomendasi OBD-32) | Product Owner | Tanpa ini, menolak penukaran bisa mengembalikan poin yang langsung hangus | Lama tenggang dari kunci konfigurasi baru `redemption.refund_grace_days` |
| 26 Nov 2026 | **Navigasi bawah aplikasi member hanya menampilkan tab yang layarnya sudah ada** (I5-9, dokumen 37) | Product Owner | Tab tanpa layar tidak boleh tampil | I-5b: Beranda dan Reward. Transaksi, Notifikasi, Profil ditambahkan di I-6 |
| 26 Nov 2026 | **Penukaran ditolak selama format nomor penukaran belum diisi** (I5-11, dokumen 37) | Product Owner | Format nomor tidak boleh dikarang di kode | 409 `SETTING_REQUIRED` sampai `redemption.number_format` diisi |
| 26 Nov 2026 | **Setujui massal di A-05 melewati semua penukaran bertanda risiko** (I5a-3, dokumen 38, hi-fi RX-2) | Product Owner | Nilai tinggi, stok rendah, dan koreksi tertunda perlu dilihat satu per satu | Item bertanda risiko tetap bisa disetujui satu per satu dari panel detail |
| 26 Nov 2026 | **Alasan tolak penukaran memakai kode alasan `REDEMPTION_REJECTION` dari Konfigurasi sistem** (I5a-4, dokumen 38) | Product Owner | Kontrak memakai `reason_code`; pola sama dengan A-03 | Member melihat label kode alasan; catatan internal hanya di riwayat dan audit |
| 26 Nov 2026 | **Penukaran butuh alamat pengiriman** dari profil atau dikirim aplikasi (I5a-7, dokumen 38) | Product Owner | Reward barang harus bisa dikirim | Tanpa alamat dijawab 422 `shipping_address` `REQUIRED`, diperiksa sebelum nomor dibuat |
| 26 Nov 2026 | **Antrean redemption tidak dibatasi per database Accurate** (I5a-9, dokumen 38) | Product Owner | Penukaran memakai saldo member, bukan data satu database | Admin dengan `redemptions:view` melihat semua penukaran. Pembatasan lain diputuskan terpisah bila dibutuhkan |
| 26 Nov 2026 | **Marketing hanya mengubah isi reward** (A22-2, dokumen 39) | Product Owner | `rewards:edit_content` untuk teks dan gambar; harga, stok, periode, dan status tetap di Reward Admin | Nama, deskripsi, syarat, dan gambar. Field lain terkunci di form dan ditolak backend (403) |
| 26 Nov 2026 | **Reward yang pernah ditukar tidak bisa dihapus** (A22-3, dokumen 39) | Product Owner | PRD 11.6; riwayat penukaran harus tetap utuh | Hanya reward tanpa penukaran yang bisa dihapus (hapus lunak). Selain itu dinonaktifkan |
| 26 Nov 2026 | **Stok reward hanya berubah lewat penyesuaian bercatatan** (A22-4, dokumen 39) | Product Owner | Setiap selisih stok bisa ditelusuri | Catatan 5–200 karakter, stok tidak boleh negatif, batas 1.000.000. Pergerakan stok tidak bisa diubah atau dihapus |
| 26 Nov 2026 | **Reward di kategori nonaktif tidak tampil di aplikasi** (A22-5, dokumen 39) | Product Owner | Kategori bisa disembunyikan sekaligus tanpa mengubah tiap reward | Kategori nonaktif tidak bisa dipilih untuk reward lain. Nama kategori unik tanpa membedakan huruf besar |
| 26 Nov 2026 | **Satu Idempotency-Key per konfirmasi penukaran** (I5b-2, dokumen 40) | Product Owner | Tekan dua kali atau coba lagi setelah jaringan putus tetap menghasilkan satu penukaran | Kunci dipakai ulang saat mencoba lagi; kunci baru hanya bila harga baru diterima atau alamat diubah |
| 26 Nov 2026 | **Alamat diisi dulu, penukaran tidak terkirim otomatis** (I5b-3, dokumen 40) | Product Owner | Member melihat alamat pengiriman sebelum poin dipotong | Bila alamat profil kosong, tombol Tukar membuka form alamat lalu kembali ke konfirmasi; member menekan Tukar lagi |
| 26 Nov 2026 | **Navigasi bawah lima tab** (I6-5, dokumen 41) | Product Owner | Semua layar tab dibangun di I-6a, jadi I5-9 (hanya tab yang ada) tidak berlaku lagi | Beranda, Transaksi, Reward, Notifikasi, Profil sesuai hi-fi |
| 26 Nov 2026 | **A-25 Laporan menjadi tahap sendiri** (I6-6, dokumen 41) | Product Owner | A-25 belum punya hi-fi maupun kontrak | "Laporan dasar" I-6 dipenuhi A-01 (angka, enam grafik, tampilan tabel). A-25 dimulai setelah I-6 dari usulan kontrak |
| 27 Nov 2026 | **Push hanya ke perangkat dengan sesi aktif** (I6a-2, dokumen 42) | Product Owner | Member yang keluar tidak menerima kabar di HP itu | Jendela kirim 24 jam, tidak dicoba ulang setelah gagal; token dihapus bila FCM menjawab UNREGISTERED/404. Kotak Notifikasi tetap menyimpan semua kabar (RN-1) |
| 27 Nov 2026 | **Kabar akun pelanggan termasuk jenis "Poin dan transaksi"** (I6a-3, dokumen 42) | Product Owner | Pengaturan hanya punya tiga jenis | Terhubung, ditolak, dan dokumen diminta mengikuti sakelar Poin dan transaksi |
| 27 Nov 2026 | **Satu pengingat per tanggal kedaluwarsa** (I6a-4, dokumen 42) | Product Owner | Mencegah pengingat berulang | Dikirim `points.expiry_reminder_days` hari sebelumnya dengan teks "dalam N hari"; tanpa pengaturan itu tidak ada pengingat |
| 30 Nov 2026 | **Definisi "DO dihitung" dan "member aktif" di Overview** (I6b-1, dokumen 43) | Product Owner | Angka Overview harus konsisten dengan mesin poin | DO tidak dihapus, status proses OK, nilai dihitung > 0, dan punya accrual member yang tidak dibatalkan. Member aktif = punya poin > 0 dari DO tersebut dalam 30 hari terakhir |
| 30 Nov 2026 | **"Perlu tindakan" mengikuti izin aksi** (I6b-6, dokumen 43) | Product Owner | Admin hanya melihat tugas yang bisa ia kerjakan | Admin dengan minimal satu izin aksi hanya melihat tugas yang boleh ia kerjakan; admin hanya lihat melihat "Antrean tim" tanpa tautan. Jumlah memakai filter yang sama dengan badge sidebar |
| 30 Nov 2026 | **Sepuluh laporan A-25** (I7-1, dokumen 44) | Product Owner | Daftar lengkap PRD 11.9 tidak ada di repo; campaign di luar MVP | Performa campaign ditunda bersama A-24; Liabilitas poin (dalam poin) ditambahkan |
| 30 Nov 2026 | **Laporan dan ekspor tanpa HP/email** (I7-6, dokumen 44) | Product Owner | Sama dengan HD-10, mengurangi sebaran data pribadi | Nama member/customer tetap tampil; setiap ekspor dicatat di audit log beserta filternya; teks dari Accurate diamankan dari formula injection |
| 30 Nov 2026 | **Performa produk setelah retur** (I7b-2, dokumen 45) | Product Owner | Total per produk harus sama dengan Penjualan dan mesin poin | Nilai dan jumlah per produk dikurangi retur item yang menunjuk DO (retur diabaikan atau terhapus di sumber tidak dihitung) |
| 30 Nov 2026 | **Data scope member** (L-3, dokumen 46) | Product Owner | Admin dengan cakupan terbatas tidak boleh melihat member perusahaan lain | Admin terbatas hanya melihat member yang punya pengajuan/mapping di perusahaan dalam cakupannya; saldo poin member tampil utuh, Customer ID dan mutasi di luar cakupan disembunyikan dengan keterangan |
