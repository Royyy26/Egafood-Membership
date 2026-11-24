# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 8)
## Adaptasi Design System untuk Web Admin (Desktop)

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RA-1 sampai RA-7
**Dasar:** Design system mobile yang sudah disetujui ([05](05-phase-2-2-hifi-cokelat-kemasan.md), [06](06-phase-2-2-component-library.md)), wireframe admin Phase 2.1 (A-00 shell, A-01–A-17), dan IA admin di Phase 1 §9.2.
**File:** [design/admin-foundation.html](../design/admin-foundation.html), [design/egafood-admin.css](../design/egafood-admin.css)

---

## 1. Yang dikerjakan

Usulan cara memakai design system yang sama di web admin (Next.js) sebelum hi-fi A-01–A-05 dibuat. Ini **bukan** hi-fi layar admin. Komposisi A-05 di halaman fondasi hanya contoh untuk menguji apakah komponen bekerja bersama di ukuran layar nyata.

| Bagian halaman | Isi |
|---|---|
| A · Prinsip adaptasi | Tabel mobile vs desktop: ukuran kontrol, teks, judul, navigasi, daftar, detail, konfirmasi, warna, sumber database |
| B · Tipografi, kepadatan, grid | 6 ukuran tipe + mono untuk nomor dokumen; baris tabel 48 / 40 px; aturan grid dan jarak |
| C · Komponen | Tombol, input, filter, tab antrean, status + penanda risiko + label perusahaan, pilih baris + aksi massal, pesan halaman, toast, paginasi, dialog alasan wajib, kosong, memuat |
| D · Shell | Sidebar akordeon gelap dengan badge antrean, top bar dengan pemilih cakupan perusahaan (menu terbuka) |
| E · Responsif | Aturan 1440 / 1280 / 1024 / di bawah 1024 |
| F · Contoh A-05 | 1280 × 800 (panel berdampingan) dan 1024 × 768 (panel sebagai drawer) |

Yang **tidak** berubah dari mobile: semua token warna, spasi, radius, elevasi, font, ikon, ilustrasi, dan warna status (CL-5).

---

## 2. Keputusan teknis

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Satu sumber token (`egafood-ui.css`); komponen admin di file terpisah `egafood-admin.css` dengan awalan `a-` | Next.js dan Flutter memakai nama token yang sama; komponen admin tidak bertabrakan dengan komponen mobile |
| 2 | Kontrol 36 px (kecil 32 px), baris tabel 48 px (ringkas 40 px) | Kerja dengan mouse; admin memproses banyak baris per sesi. Tetap di atas batas WCAG 2.5.8 (24 px) |
| 3 | Teks isi 14 px, minimal 12 px. 11 px hanya untuk angka badge dan judul kecil huruf kapital (sama dengan mobile) | Keterbacaan di layar kantor; tidak ada teks kalimat di bawah 12 px |
| 4 | Montserrat hanya untuk judul halaman (24) dan bagian (18); judul kartu dan panel memakai Inter 15 | Layar admin penuh label; terlalu banyak Montserrat membuat tabel ramai |
| 5 | Nomor dokumen (DO, RDM, retur) memakai huruf mono dan tidak pernah dipenggal | Mudah dicocokkan dengan Accurate; 0/O dan 1/l tidak tertukar. Masalah pemenggalan di tanda hubung sudah terjadi di mobile |
| 6 | Pemilih cakupan perusahaan di top bar, berlaku ke semua halaman; label perusahaan di setiap baris transaksi | Aturan proyek: setiap transaksi membawa database asalnya. Isi menu dari tabel database di backend, tidak ada nama perusahaan di kode. Database yang sinkronnya gagal ditandai di menu |
| 7 | Sidebar akordeon: hanya grup aktif terbuka; grup tertutup menampilkan jumlah antrean gabungan | ±35 menu di 10 grup tidak muat sekaligus (wireframe A-00) |
| 8 | Antrean kerja (redemption, verifikasi) memakai panel detail kanan 400 px; entitas besar (DO, member, database) memakai halaman penuh | Admin tidak kehilangan posisi di antrean |
| 9 | Penanda risiko (nilai tinggi, koreksi tertunda, stok rendah) berbentuk kotak bergaris oranye, berbeda dari chip status | Wireframe A-05: baris berisiko tidak ikut persetujuan massal. Bentuk berbeda agar tidak dibaca sebagai status |
| 10 | Aksi massal muncul sebagai bar gelap di atas tabel, dengan kalimat bahwa baris berisiko tidak ikut | Akibat terlihat sebelum menekan |
| 11 | Tindakan yang mengubah poin atau status member memakai dialog dengan alasan wajib; tombol konfirmasi menyebut akibatnya ("Tolak dan kembalikan poin") | Jejak audit (G-28); pola yang sama dengan konfirmasi di aplikasi member |
| 12 | Nama member dan reward yang terlalu panjang dipotong "…" dengan tooltip, agar baris tabel tetap satu tinggi | Di 1280 px dengan panel terbuka, kolom Reward sekitar 170 px ("Voucher belanja Rp100.000" terpotong) |
| 13 | Filter disimpan di URL | Tautan bisa dibagikan antar admin; tombol kembali bekerja |
| 14 | Tujuh ikon baru di sprite: unduh, menu lain (⋮), menu (☰), grafik, tautan, megafon, panah atas | Dibutuhkan untuk ekspor, menu baris, sidebar (Customer mapping, Campaign, Laporan). Gaya sama: grid 24, garis 1,75 |

---

## 3. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar bingkai | Tidak ada di 1280 × 800 dan 1024 × 768, kecuali pemotongan "…" yang disengaja (butir 12), dicek otomatis. Diperbaiki saat cek: nomor RDM terpecah di tanda hubung; nama member menjadi dua baris; nomor HP terpecah; field Perusahaan terpotong 7 px; tabel kerangka melebihi kartu |
| Tinggi baris tabel | Semua baris 48 px di kedua ukuran (tidak ada sel yang membuat baris lebih tinggi) |
| Kontras teks | Terendah 5,06 (chip "Terhubung"). Placeholder pencarian 5,18 · nama member di baris terpilih 5,32 · chip "Ditolak" 5,55 · "Diajukan" 5,63 · badge antrean 6,24 · tombol bahaya 6,54 · teks sidebar redup di cokelat gelap 8,48. Semua ≥ 4,5 (AA) |
| Ukuran huruf | Tidak ada teks kalimat di bawah 12 px; 11 px hanya angka badge, tombol pintasan `/`, dan judul menu "Cakupan data"; 10 px hanya angka badge di sidebar rail |
| Target klik | Tombol 32–36 px; header urut 32 px. Nama member di tabel adalah tautan 16 px di dalam baris yang seluruhnya bisa diklik |

Belum diuji: navigasi keyboard nyata (fokus, Tab, Esc) karena halaman ini statis, mode gelap, zoom browser 200%.

---

## 4. Risiko

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Tabel padat di 1280 px saat panel terbuka | Kolom sempit, nama terpotong | Sidebar otomatis menjadi rail (RA-3); tooltip; kolom opsional bisa disembunyikan per halaman |
| Sidebar gelap terlalu dominan untuk sebagian pengguna | Terasa berat | Alternatif sidebar terang tersedia sebagai pilihan RA-1 |
| Admin bekerja di laptop < 1024 px atau tablet | Layar tidak bisa dipakai | RA-6: pesan minimal 1024 px. Perlu konfirmasi perangkat tim admin |
| Pemotongan nama reward | Admin salah membaca reward yang mirip | Nama lengkap selalu ada di panel detail; kategori di sub-baris |
| Isi pemilih cakupan bergantung pada data database dan hak akses | Admin satu perusahaan melihat data perusahaan lain | Backend menyaring sesuai role (Phase 3); di UI, admin satu perusahaan tidak melihat "Semua perusahaan" |

---

## 5. Hal yang perlu keputusan

| # | Butir | Usulan (semua disetujui 23 Nov 2026) |
|---|---|---|
| RA-1 | Warna sidebar | **Gelap** (cokelat br-950) agar navigasi terpisah jelas dari area kerja krem. Alternatif: sidebar putih dengan garis, lebih netral tetapi kurang berkarakter |
| RA-2 | Kepadatan bawaan | Kontrol 36 px, baris tabel 48 px; versi ringkas 40 px untuk tabel satu baris (ledger, audit log), bisa dipilih per tabel |
| RA-3 | Sidebar saat panel detail terbuka di 1280–1439 px | Otomatis menjadi rail 72 px, bisa dibuka lagi |
| RA-4 | Tujuh ikon baru | Disetujui masuk sprite bersama (ikon mobile tidak berubah) |
| RA-5 | Komposisi A-05 | Diperlakukan sebagai contoh saja. Hi-fi A-05 dengan semua state dibuat di tahap berikutnya |
| RA-6 | Layar di bawah 1024 px | Tidak didukung untuk kerja admin; tampil pesan "Gunakan layar minimal 1024 px". Konfirmasi perangkat tim admin tetap perlu dicek sebelum go-live |
| RA-7 | Teks baru | "Cakupan data", "Gabungan semua database aktif", "Sinkron gagal sejak …", "Baris dengan catatan risiko tidak ikut disetujui massal", "Setujui 2 redemption", "Tolak dan kembalikan poin", "Tidak ada redemption yang menunggu", "Tidak ada hasil untuk filter ini", "Masih memuat dari Accurate…" |

Ditunda ke A-01 (tidak diusulkan di sini): kartu KPI, grafik, dan sparkline Overview Dashboard. Ini akan memakai panduan visualisasi data terpisah saat hi-fi A-01.

Catatan: urutan bawaan antrean di contoh A-05 mengikuti wireframe (terbaru dulu). Untuk antrean kerja, urutan terlama dulu biasanya lebih adil untuk SLA; ini akan diusulkan saat hi-fi A-05, bukan di sini.

---

## 6. Persetujuan (23 Nov 2026: butir 1–2 disetujui)

1. Prinsip adaptasi dan komponen desktop (bagian A–E halaman fondasi).
2. Usulan RA-1 sampai RA-7.

## 7. Langkah berikutnya (setelah disetujui)

Hi-fi web admin lima layar kunci, satu per satu dengan state-nya: A-05 Antrean Redemption, A-03 Verifikasi Mapping, A-04 Detail DO, A-02 Database Management, lalu A-01 Overview Dashboard (terakhir karena butuh keputusan KPI dan grafik).
