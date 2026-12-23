# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 5)
## Hi-Fi Kelompok 2: Beranda dan Transaksi

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RB-1, RB-2, RB-3, RB-4
**Dasar:** Gaya hi-fi revisi 2 ([05](05-phase-2-2-hifi-cokelat-kemasan.md)), component library ([06](06-phase-2-2-component-library.md)), dan kelompok pendaftaran ([07](07-phase-2-2-hifi-pendaftaran.md)), semuanya sudah disetujui. Teks dan angka mengikuti wireframe Phase 2.1 (M-11 sampai M-14) dan contoh perhitungan Phase 1 §B7.
**File:** [design/hifi-beranda.html](../design/hifi-beranda.html)

---

## 1. Layar (12)

| Kode | Layar / state | Isi utama |
|---|---|---|
| M-10 | Beranda offline | Banner offline (teks library) + "Diperbarui 10.42" di bawah kartu member (CL-1) |
| M-11 | Detail saldo | Saldo 885.000, empat baris (Tertunda, Akan kedaluwarsa, Sudah ditukar, Total diperoleh), kartu "Cara poin dihitung", tombol Tukar poin |
| M-11 | Detail saldo, koreksi tertunda | Banner koreksi tertunda 50.000, saldo 0, tombol Tukar poin nonaktif dengan alasan |
| M-12 | Transaksi | Tab Transaksi / Riwayat poin, chip status, filter periode, daftar per bulan |
| M-12 | Filter perusahaan | **Dihapus 23 Des 2026** atas permintaan pemilik: member tidak perlu memilih perusahaan. Nama perusahaan tetap tampil di baris transaksi |
| M-12 | Kosong | Ilustrasi, teks wireframe, tombol "Cara poin dihitung" |
| M-12 | Memuat | Skeleton berbentuk baris transaksi |
| M-12 | Error server | Pola library dengan ID referensi |
| M-13 | Detail transaksi, dikoreksi | Poin bersih, penjelasan retur, riwayat poin DO ini, rincian perhitungan |
| M-13 | Detail transaksi, dibatalkan | Poin dicoret, penjelasan, riwayat poin DO ini |
| M-14 | Riwayat poin | Satu entri ledger per baris, saldo berjalan, chip status untuk entri tertunda |

M-13 tertunda sudah disetujui di dokumen 05. M-14 kosong, memuat, dan error memakai pola M-12 dengan teks "Belum ada riwayat poin".

---

## 2. Rekonsiliasi angka contoh

Semua layar memakai satu set data yang bisa dicocokkan (prinsip P1):

| Entri | Poin | Saldo siap ditukar |
|---|---|---|
| DO-2026-00098 siap ditukar (25 Okt) | +150.000 | 150.000 |
| DO-2026-00125 siap ditukar (15 Nov) | +1.000.000 | 1.150.000 |
| Ditukar Rice cooker RDM-2611-0042 (18 Nov) | −250.000 | 900.000 |
| Koreksi retur RT-2026-0012 atas DO-2026-00098 (19 Nov) | −15.000 | **885.000** |
| DO-2026-00231 tertunda (12 Nov) | +453.888 | tetap (tertunda) |

Total diperoleh = 150.000 + 1.000.000 + 453.888 − 15.000 = **1.588.888**. DO-2026-00071 (+80.000) dibatalkan saat masih tertunda, jadi tidak memengaruhi angka di atas.

Varian koreksi tertunda memakai Contoh 4 Phase 1 (§B7.5) sebagai skenario terpisah: 1.000.000 diperoleh, 850.000 ditukar, DO direvisi menjadi 800 pcs → saldo 0, koreksi tertunda 50.000.

---

## 3. Koreksi data contoh pada layar yang sudah disetujui

Saat menyusun rekonsiliasi, saya menemukan kesalahan saya sendiri di data contoh hi-fi revisi 2:

| Layar | Sebelum | Sesudah | Alasan |
|---|---|---|---|
| M-10b Beranda (dokumen 05) | Transaksi kedua DO-2026-00198, +120.500, Siap ditukar, 28 Okt | **DO-2026-00125, +1.000.000, Siap ditukar, 02 Nov** (dari wireframe M-12) | DO-2026-00198 tidak ada di Riwayat poin, sehingga saldo 885.000 tidak bisa direkonsiliasi |
| M-09 Terhubung (dokumen 07) | DO-2026-00198, +120.500, Siap ditukar, 28 Okt | **+120.000, Tertunda, 10 Okt** | Mengikuti Contoh 5 Phase 1 (§B7.6): poin yang diklaim masuk sebagai Tertunda lalu mengikuti aturan aktivasi biasa. Nomor DO tetap contoh |

Hanya data contoh yang berubah. Tata letak, komponen, dan teks tidak berubah. Dokumen 05 dan 07 mencatat angka lama; dokumen ini menggantikannya.

---

## 4. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Daftar transaksi dikelompokkan per bulan, filter periode default "Periode" (semua) | Wireframe menampilkan "Nov 2026" tetapi daftarnya berisi transaksi Oktober. Default semua periode + judul bulan menyelesaikan kontradiksi itu (RB-1) |
| 2 | Setiap baris transaksi dan riwayat membawa nama perusahaan | Aturan proyek: setiap transaksi membawa sumber database |
| 3 | Daftar perusahaan di filter dibentuk dari akun pelanggan yang terhubung milik member (**tidak berlaku lagi sejak 23 Des 2026**, filter dihapus) | Tidak ada daftar perusahaan tetap di aplikasi; jumlah database bisa bertambah |
| 4 | "Dikoreksi" dan "Dibatalkan" memakai chip netral dengan ikon berbeda; poin DO yang dibatalkan dicoret | Keduanya bukan kesalahan pengguna. Status tidak hanya dibedakan dengan warna |
| 5 | Saldo berjalan di Riwayat poin hanya muncul pada entri yang mengubah poin siap ditukar | Entri tertunda belum mengubah saldo; menampilkan saldo di sana akan membingungkan |
| 6 | Bagian "Riwayat koreksi" di M-13 menjadi "Riwayat poin transaksi ini" + "Poin bersih" | Satu pola untuk dikoreksi dan dibatalkan; angka langsung bisa dijumlahkan |
| 7 | Di M-11, hanya baris Tertunda dan Koreksi tertunda yang bisa ditekan | Hanya dua baris itu yang punya halaman penjelasan (daftar transaksi tertunda, penyebab koreksi) |
| 8 | Tombol Tukar poin nonaktif saat ada koreksi tertunda, dengan alasan di atasnya | Aturan library: tombol nonaktif selalu menyebut alasan |

CSS: bagian 11 baru di `egafood-ui.css` (poin negatif/dicoret, stempel waktu, filter, baris poin bersih, kartu cara hitung). Tidak ada token, ikon, atau ilustrasi baru.

---

## 5. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar layar 360 dp | Tidak ada di 12 layar (dicek otomatis). Diperbaiki saat cek: label filter, baris produk, tanggal, dan nomor retur tidak lagi terpecah |
| Kontras teks baru | Stempel waktu 6,01 · tautan "Pelajari selengkapnya" 5,32 (awalnya 4,33 di latar krem, latar kartu diganti putih) · poin dicoret 6,57 · saldo berjalan 6,57 · alasan tombol nonaktif 6,57 · judul bulan 6,01 |
| Pembaca layar | Poin dicoret berlabel "80.000 poin, dibatalkan"; chip filter memakai `aria-pressed`; sheet `role="dialog"`; skeleton `aria-busy` |
| Halaman lain | Perubahan CSS tidak memotong teks di hi-fi revisi 2 dan halaman pendaftaran |

Belum diuji: mode gelap, ukuran huruf sistem terbesar, lanskap.

---

## 6. Hal yang perlu keputusan

| # | Butir | Usulan (semua disetujui 23 Nov 2026) |
|---|---|---|
| RB-1 | Filter periode di M-12 | Default semua periode dengan judul per bulan. Pilihan periode (per bulan, rentang tanggal) disusun bersama API di Phase 3 |
| RB-2 | Koreksi data contoh M-10b dan M-09 (§3) | Disetujui sebagai pengganti angka lama |
| RB-3 | Teks baru | "Poin dikoreksi karena ada retur … Poin dihitung ulang dari barang yang tidak diretur." · "DO dibatalkan oleh Egafood" + "Poin dari Delivery Order ini ikut dibatalkan. Poin ini belum siap ditukar, jadi saldo poin siap ditukar Anda tidak berkurang." · "Ada koreksi tertunda 50.000 poin" + "Akan dipotong otomatis dari poin berikutnya yang siap ditukar." · "Penukaran dibuka kembali setelah koreksi tertunda lunas." · "Perusahaan tempat akun pelanggan Anda terhubung." · "Riwayat poin transaksi ini" · "Poin bersih" |
| RB-4 | Tombol "Cara poin dihitung" di Transaksi kosong | Ya, agar layar kosong punya langkah berikutnya (aturan library) |

Bergantung keputusan lain:
- **OBD-13** (point debt): seluruh varian koreksi tertunda, termasuk penguncian penukaran (EC-RD9).
- **OBD-04** (dasar aktivasi): teks "setelah faktur terkait lunas".
- **"±X jam"** di Transaksi kosong: jadwal sinkronisasi (Phase 3).
- **OBD-31**: retur dinilai dengan harga neto asli DO.
- Accurate tidak memberi alasan pembatalan DO, jadi M-13 dibatalkan hanya menyebut "dibatalkan oleh Egafood". Tanggal pembatalan di layar adalah contoh.

---

## 7. Persetujuan (23 Nov 2026: butir 1–3 disetujui)

1. Dua belas layar hi-fi kelompok beranda dan transaksi.
2. Koreksi data contoh di M-10b dan M-09 (RB-2).
3. Usulan RB-1, RB-3, RB-4.

## 8. Langkah berikutnya (setelah disetujui)

Kelompok **reward dan penukaran**: M-16 Detail Reward (state poin kurang, stok habis, tidak sesuai kategori), M-17 error (PRICE_CHANGED, OUT_OF_STOCK, POINTS_INSUFFICIENT), M-18 Penukaran berhasil, M-19 Penukaran saya (daftar), M-20 Ditolak/Dibatalkan.
