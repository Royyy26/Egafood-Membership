# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 9)
## Hi-Fi Admin A-05: Antrean Redemption

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RX-1 sampai RX-6
**Dasar:** Fondasi desktop yang sudah disetujui ([11](11-phase-2-2-admin-design-system.md)), wireframe A-05 (Phase 2.1), status redemption PRD 10.9 dan Phase 1 §B8, TD-13, edge case EC-RD1–EC-RD10, dan hi-fi penukaran di aplikasi member ([09](09-phase-2-2-hifi-reward-penukaran.md)).
**File:** [design/hifi-admin-redemption.html](../design/hifi-admin-redemption.html)

---

## 1. Frame (13, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-05.1 | Diajukan · daftar dan detail | Tab dengan jumlah, filter, tabel, panel RDM-2611-0051 (reward, stok, saldo member, alamat, akibat ke ledger, riwayat) |
| A-05.2 | Item dengan koreksi tertunda | RDM-2611-0048: koreksi −60.000 dari retur, perusahaan asal, hitungan kekurangan 17.500 menjadi utang poin |
| A-05.3 | Pilih beberapa | Panel tertutup, sidebar terbuka, 3 dipilih, 1 berisiko tidak ikut ("Setujui 2 redemption") |
| A-05.4 | Setelah setujui massal | Toast, tab Diajukan 10 / Disetujui 7, baris berisiko tetap dipilih dengan "Buka RDM-2611-0050" |
| A-05.5 | Tolak | Dialog alasan wajib dengan akibat ke poin dan stok |
| A-05.6 | Setelah ditolak | Toast, item berikutnya (RDM-2611-0050, nilai tinggi) terbuka otomatis |
| A-05.7 | Disetujui | "Mulai proses" atau "Tolak…"; kolom terakhir = kapan dan oleh siapa disetujui |
| A-05.8 | Diproses | Dialog "Tandai dikirim": kurir, no. resi (wajib), tanggal kirim |
| A-05.9 | Dikirim | RDM-2611-0042, resi bisa disalin, "Tandai selesai"; riwayat sama dengan aplikasi member |
| A-05.10 | Ditolak / Dibatalkan | RDM-2611-0051 setelah ditolak: alasan, dua entri ledger, riwayat; hanya baca |
| A-05.11 | Memuat | Kerangka baris, jumlah tab belum tampil |
| A-05.12 | Kosong | "Tidak ada redemption yang menunggu" + "Lihat yang disetujui (5)" |
| A-05.13 | Konflik antar-admin | Item sudah disetujui admin lain; tindakan tidak disimpan; "Muat ulang antrean" |

Tidak digambar: tab **Selesai** (pola sama dengan Dikirim, hanya baca), filter kosong (pola di fondasi), drawer 1024 px (pola di fondasi, F-2), status **Gagal kirim** (menunggu OBD-33).

---

## 2. Alur angka contoh (menyambung dengan aplikasi member)

| Item | Admin | Aplikasi member |
|---|---|---|
| RDM-2611-0051 · Toko Makmur · Rice cooker 250.000 | Diajukan 23 Nov 09.12; saldo setelah dipotong 635.000 | M-18 dan M-19 (saldo 635.000) |
| Ditolak 23 Nov 13.40, alasan "Stok rice cooker di gudang sedang kosong." | Saldo kembali 885.000; `REDEMPTION` −250.000 dan `REDEMPTION_REVERSAL` +250.000 | M-20 ditolak (alasan, waktu, saldo sama) |
| RDM-2611-0042 · Toko Makmur · Rice cooker | Diajukan dan disetujui 18 Nov, diproses 19 Nov, dikirim 21 Nov 08.02, JNE0123456789 | M-20 dikirim dan notifikasi M-21 |

**Koreksi data contoh:** wireframe A-05 dan halaman fondasi memakai waktu pengajuan 0051 pukul 10.48. Aplikasi member (dokumen 09, sudah disetujui) memakai 09.12. Admin disamakan ke 09.12, dan RDM-2611-0050 digeser ke 08.47 agar nomor urut tetap sesuai waktu. Halaman fondasi ikut diperbarui, begitu juga label ledger "REDEEM" menjadi `REDEMPTION` (nama entri di TD-13).

---

## 3. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Setujui satu item tanpa dialog konfirmasi | Belum mengubah poin dan masih bisa ditolak sampai tahap Disetujui (PRD). Tolak selalu lewat dialog karena mengembalikan poin dan stok |
| 2 | Penanda risiko dijelaskan di bagian atas panel dengan dokumen sumber, perusahaan asal, dan angka akibat | Admin bisa memutuskan tanpa membuka halaman lain; setiap transaksi membawa database asalnya |
| 3 | Aksi massal hanya menyetujui baris aman; bar menyebut nomor yang dilewati | Wireframe A-05; tidak ada baris yang diam-diam tidak diproses |
| 4 | Setelah aksi massal, tombol utama berganti menjadi "Buka RDM-…" untuk baris berisiko yang tersisa | Langkah berikutnya jelas, tidak ada tombol "Setujui 0" yang mati |
| 5 | Tombol aksi di panel mengikuti status: Diajukan (Setujui / Tolak), Disetujui (Mulai proses / Tolak), Diproses (Tandai dikirim), Dikirim (Tandai selesai), final (hanya baca) | Mengikuti transisi PRD 10.9. Tolak tidak tersedia di Diproses dan sesudahnya |
| 6 | Kolom terakhir tabel berubah per tab: Catatan, Disetujui, Diproses sejak, Pengiriman, Status | Informasi yang paling berguna untuk tahap itu |
| 7 | Kurir dan no. resi wajib saat menandai dikirim; daftar kurir dari Konfigurasi sistem; "Kode digital" untuk voucher | Wireframe A-05; tidak ada nama kurir di kode |
| 8 | Riwayat di panel menyebut nama admin di setiap langkah | Audit (G-28); admin lain tahu siapa yang memproses |
| 9 | Item final menampilkan kedua entri ledger | Finance bisa menelusuri tanpa membuka ledger |
| 10 | Konflik antar-admin ditolak server lewat pengecekan versi; panel menyebut siapa dan kapan | Beberapa admin di satu antrean; mencegah pengembalian poin ganda |
| 11 | Jumlah tab tidak ditampilkan saat memuat | Mencegah angka lama terbaca sebagai angka terbaru |

CSS: tambahan kecil di `egafood-admin.css` (warna titik riwayat selesai/sedang/gagal, posisi toast, kotak alasan penolakan, angka poin di panel). Jarak antar bagian panel menjadi 16 px (sebelumnya 20) agar panel 1280 × 800 tidak perlu digulir. Tidak ada token atau ikon baru.

---

## 4. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar bingkai | Tidak ada di 13 frame, kecuali "…" yang disengaja pada nama reward panjang (dicek otomatis). Tidak ada gulir horizontal di tabel; isi panel muat tanpa gulir |
| Tinggi baris | Semua 48 px. Diperbaiki saat cek: sel status di tab Ditolak/Dibatalkan (51 px → satu baris); chip filter "Ada catatan risiko" disembunyikan saat panel terbuka karena membuat tabel terlalu lebar |
| Kontras teks | Terendah 5,18 (placeholder pencarian). Nama member di baris terpilih 5,32 · "Ditolak" 5,55 · "Diajukan" 5,63 · koreksi −60.000 6,33. Semua ≥ 4,5 |
| Pembaca layar | Checkbox berlabel nomor redemption; "pilih semua" memakai `aria-checked="mixed"`; tombol ikon berlabel (tutup panel, menu lain, salin resi); dialog tolak `role="alertdialog"`; toast `role="status"`; tabel memuat `aria-busy` |

Belum diuji: navigasi keyboard nyata (halaman statis), mode gelap, zoom 200%.

---

## 5. Hal yang perlu keputusan

| # | Butir | Usulan (semua disetujui 23 Nov 2026) |
|---|---|---|
| RX-1 | Urutan bawaan tab Diajukan | Layar mengikuti wireframe (terbaru dulu). Usulan: **terlama dulu**, agar penukaran lama tidak tertahan di halaman berikutnya. Tab Dikirim dan Ditolak tetap terbaru dulu. Frame A-05 tetap memperlihatkan urutan wireframe; urutan terlama dulu berlaku di implementasi |
| RX-2 | Setujui item dengan koreksi tertunda yang akan membuat utang poin | Saat ini hanya dilarang massal; admin tetap boleh menyetujui satu per satu. Alternatif: blokir sampai koreksi selesai. Disetujui tanpa perubahan aturan: tetap boleh disetujui satu per satu |
| RX-3 | Setelah setujui atau tolak, panel otomatis membuka item berikutnya | Ya |
| RX-4 | Menolak karena stok fisik kosong tetap menambah stok sistem +1 (PRD) | Tidak diubah di desain. Disetujui: dialog tolak memiliki pilihan "Kembalikan 1 stok ke katalog" (bawaan menyala). Perubahan aturan, dicatat di [03 §12](03-phase-2-1-ux-foundation.md); frame A-05.5 sudah diperbarui |
| RX-5 | Ambang "nilai tinggi" dan "stok rendah" | Diatur di Konfigurasi sistem. Angka contoh: 1.000.000 poin dan sisa stok ≤ 3 |
| RX-6 | Teks baru | "Ada catatan risiko" (filter) · "1 baris dengan catatan risiko (…) tidak ikut disetujui" · "… punya catatan risiko dan perlu diperiksa sendiri" · "2 redemption disetujui. Member mendapat notifikasi." · "RDM-… ditolak. 250.000 poin dikembalikan." · "Tolak dan kembalikan poin" · "Tandai dikirim" · "Simpan dan tandai dikirim" · "Mulai proses" · "Tandai selesai" · "Sudah disetujui oleh … Data di layar Anda belum terbaru, jadi tindakan Anda tidak disimpan." · "Muat ulang antrean" · "Alasan penolakan (terlihat oleh member)" |

Bergantung keputusan lain:
- **OBD-33** (pengiriman gagal): belum ada aksi "Gagal kirim" di tab Dikirim.
- **OBD-19**: pembatalan oleh member hanya saat Diajukan; admin melihatnya di tab Ditolak / Dibatalkan.
- **EC-RD6** (akun disuspend saat ada redemption berjalan): butuh status atau penanda "ditahan". Belum ada di PRD, belum digambar.
- **Selesai** oleh admin atau konfirmasi member: PRD menyebut keduanya. Layar memakai tombol admin; konfirmasi terima dari member belum dirancang.
- **Hak akses**: siapa boleh menyetujui (role Admin Reward) mengikuti matriks Phase 1; tidak ada maker-checker untuk redemption di Phase 1.

---

## 6. Persetujuan (23 Nov 2026: butir 1–2 disetujui)

1. Tiga belas frame hi-fi A-05.
2. Usulan RX-1 sampai RX-6 (RX-2 dan RX-4 adalah keputusan bisnis).

## 7. Langkah berikutnya (setelah disetujui)

Hi-fi **A-03 Verifikasi Mapping** (antrean dengan pola panel yang sama, ditambah pencocokan customer Accurate per database).
