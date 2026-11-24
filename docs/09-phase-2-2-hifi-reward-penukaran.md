# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 6)
## Hi-Fi Kelompok 3: Reward dan Penukaran

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RR-1, RR-2, RR-3, RR-4
**Dasar:** Gaya hi-fi revisi 2 ([05](05-phase-2-2-hifi-cokelat-kemasan.md)), component library ([06](06-phase-2-2-component-library.md)), kelompok pendaftaran ([07](07-phase-2-2-hifi-pendaftaran.md)) dan beranda-transaksi ([08](08-phase-2-2-hifi-beranda-transaksi.md)), semuanya sudah disetujui. Isi mengikuti wireframe Phase 2.1 (M-15 sampai M-20), alur penukaran Phase 1 §B8, edge case EC-RD1–EC-RD10, dan panduan microcopy 03 §7.3.
**File:** [design/hifi-reward.html](../design/hifi-reward.html)

---

## 1. Layar (16)

| Kode | Layar / state | Isi utama |
|---|---|---|
| M-15 | Memuat | Skeleton berbentuk kartu reward; saldo tetap tampil |
| M-15 | Kosong karena filter | "Poin saya cukup" + kategori Elektronik tidak menghasilkan reward; tombol mematikan filter |
| M-16 | Tersedia | Gambar, kategori, nama, poin, stok, deskripsi, syarat, ringkasan "Poin Anda / Sisa setelah tukar", tombol Tukar |
| M-16 | Poin kurang | Progres "Kurang 115.000 poin lagi", tombol nonaktif "Kurang 115.000", "Cara mendapat poin" |
| M-16 | Stok habis | Gambar dan poin diredupkan, flag "Habis", tombol nonaktif, "Lihat reward lain" |
| M-16 | Tidak sesuai kategori | Flag "Khusus Distributor", banner kategori member, tombol nonaktif |
| M-17 | Memproses | Tombol berganti spinner, sheet terkunci |
| M-17 | Error PRICE_CHANGED | Banner, harga lama dicoret, hitungan baru, "Tukar 260.000 poin" / "Batal" |
| M-17 | Error OUT_OF_STOCK | Dialog "Stok reward habis", poin tidak dipotong |
| M-17 | Error POINTS_INSUFFICIENT | Banner, hitungan dengan saldo terbaru, "Lihat reward lain" / "Lihat riwayat poin" |
| M-18 | Penukaran berhasil | Ilustrasi berhasil, teks wireframe, No. penukaran (bisa disalin), sisa poin |
| M-19 | Daftar | Kelompok "Sedang berjalan", chip status, poin |
| M-19 | Kosong | Teks wireframe dengan saldo dan jumlah reward terjangkau |
| M-20 | Diajukan | Timeline, alamat, "Batalkan penukaran" dengan penjelasan batas waktu |
| M-20 | Dibatalkan | Status netral, pesan poin dikembalikan + tautan ke riwayat poin |
| M-20 | Ditolak | Status merah, alasan admin, pesan poin dikembalikan |

Sudah disetujui dan tidak digambar ulang: M-15 Katalog, M-17 Konfirmasi (dokumen 05), M-20 Dikirim dan dialog batalkan (library, dokumen 06).

Tidak digambar: status **Gagal kirim** (menunggu OBD-33) dan **Selesai** (pola sama dengan Dikirim, semua langkah selesai, chip hijau).

---

## 2. Alur angka contoh

Semua layar memakai satu cerita dari data contoh dokumen 08 (saldo 885.000):

| Langkah | Poin siap ditukar |
|---|---|
| Sebelum menukar | 885.000 |
| M-18: RDM-2611-0051 Rice cooker diajukan, −250.000 | 635.000 |
| M-20 dibatalkan **atau** ditolak: pengembalian +250.000 | 885.000 |

M-19 daftar menunjukkan kondisi setelah M-18: RDM-2611-0051 (Diajukan) dan RDM-2611-0042 (Dikirim, dari dokumen 08). Dibatalkan dan ditolak adalah dua kemungkinan hasil untuk penukaran yang sama.

Skenario terpisah (tidak masuk alur di atas): POINTS_INSUFFICIENT memakai angka contoh 03 §7.3 (saldo 130.000, kurang 120.000); PRICE_CHANGED memakai 260.000 dari 03 §7.3; M-19 kosong adalah member yang belum pernah menukar.

---

## 3. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Detail Reward menampilkan "Poin Anda" dan "Sisa setelah tukar" di atas tombol | Akibat menukar terlihat sebelum membuka konfirmasi (wireframe) |
| 2 | Setiap tombol nonaktif menyebut alasan, dan alasannya juga tertulis di luar tombol (progres, kalimat, banner) | Aturan library. Label tombol nonaktif berkontras rendah (3,17, warna library), jadi informasinya tidak boleh hanya di sana |
| 3 | PRICE_CHANGED dan POINTS_INSUFFICIENT tampil di dalam sheet; OUT_OF_STOCK memakai dialog | Dua yang pertama bisa ditindaklanjuti di sheet yang sama (tukar dengan harga baru, cek saldo). Stok habis menghentikan penukaran, jadi sheet ditutup |
| 4 | Setiap error menyatakan bahwa poin belum dipotong | Kekhawatiran utama member saat error adalah kehilangan poin |
| 5 | POINTS_INSUFFICIENT memakai saldo terbaru dari server dan menawarkan "Lihat riwayat poin" | Saldo bisa turun setelah layar dibuka (misalnya koreksi retur); member perlu tahu sebabnya |
| 6 | Saat memproses, tombol tutup dan Ubah alamat nonaktif dan sheet tidak bisa digeser tutup | Mencegah status tidak jelas di tengah transaksi. Ditambah Idempotency-Key (EC-P10) |
| 7 | Kembali dari M-18 menuju katalog, bukan sheet konfirmasi | Mencegah menukar dua kali tanpa sengaja |
| 8 | M-19 dikelompokkan "Sedang berjalan" dan "Selesai" | Member paling sering mencari penukaran yang belum sampai |
| 9 | Di M-20 Diajukan, tombol bawah dipakai untuk "Batalkan penukaran"; Bantuan pindah ke app bar | Satu tombol utama per layar. Kalimat di atasnya menjelaskan batas pembatalan (OBD-19) |
| 10 | Langkah yang tidak terjadi tidak ditampilkan di timeline dibatalkan/ditolak; pengembalian poin menjadi langkah sendiri | Timeline menunjukkan apa yang benar-benar terjadi, termasuk kapan poin kembali |
| 11 | Pesan pengembalian poin berwarna hijau, juga pada penukaran yang ditolak | Merah hanya untuk status Ditolak (CL-5); poin member aman |

CSS: bagian 12 baru di `egafood-ui.css` (isi detail reward, kotak syarat, ringkasan di atas tombol, harga lama dicoret, thumbnail daftar penukaran). Tidak ada token, ikon, atau ilustrasi baru.

---

## 4. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar layar 360 dp | Tidak ada di 16 layar (dicek otomatis; yang terdeteksi hanya label tersembunyi untuk pembaca layar). Diperbaiki saat cek: harga lama dan baru di PRICE_CHANGED disusun atas-bawah agar nama reward tetap satu baris |
| Kontras teks baru | Ringkasan di atas tombol 6,57 · stok 6,01 · harga dicoret 6,57 · "Kurang" merah 6,34 · progres kurang 5,79 · syarat 6,57 · tombol teks 5,32 · "(contoh)" 5,57 |
| Pembaca layar | Harga lama dibaca "Sebelumnya 250.000"; progres poin berlabel persentase; tombol memproses berlabel "Memproses penukaran"; dialog `role="alertdialog"`; timeline punya label Selesai / Sedang berjalan / Belum / Gagal |
| Data contoh | Ilustrasi voucher bertuliskan Rp100.000, jadi reward "khusus Distributor" memakai Maizenaku 5 karton, bukan voucher bernominal lain |

Belum diuji: mode gelap, ukuran huruf sistem terbesar, lanskap.

---

## 5. Hal yang perlu keputusan

| # | Butir | Usulan (semua disetujui 23 Nov 2026) |
|---|---|---|
| RR-1 | Reward untuk kategori member lain | Tetap disembunyikan di katalog (wireframe). Layar "tidak sesuai kategori" hanya untuk tautan langsung. Alternatif: tampilkan di katalog dengan label "Khusus …" sebagai motivasi naik kategori, tetapi ini bisa terasa diskriminatif bagi Agen |
| RR-2 | Pengelompokan M-19 "Sedang berjalan" / "Selesai" | Ya |
| RR-3 | Teks baru | "Belum ada yang bisa ditukar di kategori ini" + penjelasannya · "Tampilkan semua reward" · "Kurang 115.000 poin lagi" · "Stok reward ini sedang kosong." · "Khusus member Distributor" + "Kategori member Anda saat ini: Agen." · "Jumlah poin berubah" · "Poin belum cukup" · "Poin siap ditukar saat ini" · "Maaf, stok Rice cooker 1,8 L baru saja habis. Poin Anda tidak dipotong." · "Bisa dibatalkan selama belum disetujui. Poin dikembalikan penuh." · "Poin 250.000 sudah dikembalikan" + "Poin siap ditukar Anda kembali menjadi 885.000." · "Dibatalkan oleh Anda" · "Poin dikembalikan" |
| RR-4 | Teks "Menunggu persetujuan admin" (dari library) | Dipertahankan agar sama dengan library. Jika ingin lebih ramah: "Menunggu persetujuan tim Egafood" |

Bergantung keputusan lain:
- **OBD-19** (siapa boleh membatalkan, sampai status apa): layar memakai rekomendasi Phase 1, yaitu member boleh membatalkan hanya saat Diajukan.
- **OBD-33** (pengiriman gagal): status "Gagal kirim" belum digambar.
- **OBD-13** (koreksi tertunda): penukaran diblokir saat ada koreksi tertunda memakai pola M-11 yang sudah disetujui (tombol nonaktif + alasan). Belum ada layar M-16 khusus.
- **OBD-32** (pengembalian poin yang lot asalnya sudah kedaluwarsa): teks "dikembalikan penuh" mengasumsikan rekomendasi Phase 1 (lot baru dengan masa tenggang).
- Deskripsi, syarat, dan alasan penolakan diisi admin; kalimat di layar adalah contoh. Voucher digital memakai "dikirim dalam bentuk kode digital" sebagai contoh; cara pengiriman voucher belum diputuskan.

---

## 6. Persetujuan (23 Nov 2026: butir 1–2 disetujui)

1. Enam belas layar hi-fi kelompok reward dan penukaran.
2. Usulan RR-1 sampai RR-4.

## 7. Langkah berikutnya (setelah disetujui)

Kelompok **notifikasi, profil, dan lainnya**: M-21 Notifikasi (daftar dan kosong), M-22 Detail Promo, sisa state M-23 Profil, M-25 Pengaturan, M-26 Bantuan & FAQ, M-27 Hapus Akun. Setelah seluruh layar mobile selesai, lanjut ke hi-fi admin.
