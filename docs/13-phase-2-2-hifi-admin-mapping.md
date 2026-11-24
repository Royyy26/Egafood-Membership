# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 10)
## Hi-Fi Admin A-03: Verifikasi Mapping

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RM-1 sampai RM-7
**Dasar:** Fondasi desktop ([11](11-phase-2-2-admin-design-system.md)) dan pola A-05 ([12](12-phase-2-2-hifi-admin-redemption.md)), keduanya sudah disetujui. Isi mengikuti wireframe A-03 (Phase 2.1), alur mapping Phase 1 §B4 (TD-24, TD-26, TD-27), edge case EC-C1–EC-C13, dan hi-fi pendaftaran di aplikasi member ([07](07-phase-2-2-hifi-pendaftaran.md), koreksi RB-2 di [08](08-phase-2-2-hifi-beranda-transaksi.md)).
**File:** [design/hifi-admin-mapping.html](../design/hifi-admin-mapping.html)

---

## 1. Frame (10, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-03.1 | Daftar antrean | 7 pengajuan urut terlama dulu; perusahaan asal; satu hasil pemeriksaan terpenting; waktu tunggu dengan penanda lewat target |
| A-03.2 | Detail pengajuan | MAP-2611-0087 Toko Makmur: tabel perbandingan member vs Accurate, bukti foto dicocokkan dengan DO customer, pemeriksaan otomatis, dampak dengan angka |
| A-03.3 | Setujui | Dialog konfirmasi dengan poin dan nomor DO yang diklaim, catatan opsional |
| A-03.4 | Klaim di atas ambang | MAP-2611-0086: 4 DO, 1.450.000 poin; "Setujui dan ajukan" ke approver kedua |
| A-03.5 | Tolak | Alasan dari daftar + penjelasan + pratinjau yang dilihat member |
| A-03.6 | Minta dokumen tambahan | Jenis dokumen, pesan, batas waktu; pindah ke tab "Menunggu dokumen member" |
| A-03.7 | Setelah disetujui → konflik | Toast hasil; pengajuan berikutnya MAP-2611-0089 sudah terhubung ke member lain → "Buka kasus konflik" |
| A-03.8 | HP dipakai banyak customer | MAP-2611-0084: 14 customer memakai HP yang sama (TD-26); "Minta dokumen" jadi tombol utama |
| A-03.9 | Data Accurate tidak terbaru | MAP-2611-0081: sinkron CV EGAFOOD gagal; tanggal data yang dipakai disebut |
| A-03.10 | Kosong | Penjelasan bahwa sebagian besar member terhubung otomatis |

Tidak digambar: memuat (pola sama dengan A-05.11), penampil foto layar penuh, tab "Menunggu dokumen member" (pola daftar yang sama), konflik antar-admin (pola A-05.13), layar kasus konflik (menu Konflik & duplikat, dirancang terpisah).

---

## 2. Koreksi terhadap wireframe A-03

| Butir | Wireframe | Hi-fi | Alasan |
|---|---|---|---|
| Dampak jika disetujui | 2 DO (DO-2026-00098, DO-2026-00125), 1.135.000 poin | **1 DO, DO-2026-00198, +120.000 tertunda** | Harus sama dengan M-09 terhubung yang sudah disetujui (koreksi RB-2, Contoh 5 Phase 1). DO-00098 dan DO-00125 milik skenario Beranda, bukan pendaftaran |
| Kenapa pengajuan ada di antrean | Semua pemeriksaan lolos, HP member sama dengan HP customer | **HP customer di Accurate kosong; bukti berupa foto** (jalur verifikasi manual M-07c) | Jika HP cocok dan tidak dipakai banyak customer, sistem menghubungkan otomatis (TD-24) dan pengajuan tidak pernah masuk antrean |
| Peran pengguna di top bar | "Admin CS" | "Admin Membership" | Nama role di matriks akses Phase 1 |
| Posisi di antrean | "2 dari 7" | "6 dari 7" | Antrean diurutkan terlama dulu (RX-1 yang sudah disetujui) |

Tata letak, aturan, dan aksi dari wireframe tidak berubah.

---

## 3. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Perbandingan dalam **satu tabel baris demi baris** (bukan dua kartu terpisah), dengan tanda cocok / perlu dicek / gagal / informasi di kolom kanan | Mata tidak perlu melompat antar kartu; setiap baris bisa dinilai sendiri. Tanda punya ikon dan label pembaca layar, tidak hanya warna |
| 2 | Kolom Accurate berlatar berbeda dan berlabel "hanya baca"; nama perusahaan dan waktu sinkron di kepala kolom | Admin tahu sumber dan umur data; aturan proyek: setiap data membawa database asalnya |
| 3 | Kecocokan nama selalu berstatus "informasi" dengan kalimat "nama tidak dipakai untuk keputusan" | PRD 8.1 dan EC-C1. Mencegah admin menolak hanya karena ejaan nama berbeda |
| 4 | Bukti foto ditampilkan di samping daftar DO customer dari Accurate, dengan penanda "Ada di foto 1" | Admin mencocokkan nomor DO di foto dengan data, bukan menebak dari nama |
| 5 | Kolom keputusan (pemeriksaan, dampak, tombol) tetap terlihat saat halaman digulir | Akibat selalu terlihat sebelum klik (wireframe) |
| 6 | Setujui memakai dialog konfirmasi (berbeda dengan Setujui redemption) | Menyetujui mapping langsung memindahkan poin dari DO yang belum diklaim ke member |
| 7 | Di atas ambang klaim, tombol menjadi "Setujui dan ajukan" dan keputusan akhir di approver kedua | Wireframe A-03 (maker-checker). Ambang dari Konfigurasi sistem |
| 8 | Konflik: Setujui diganti "Buka kasus konflik"; pemilik sekarang dan poin yang sudah ia terima ditampilkan | Wireframe A-03 dan EC-C8. Satu customer = satu mapping aktif |
| 9 | HP dipakai banyak customer: daftar customer lain dengan nomor itu, lintas perusahaan; "Minta dokumen" menjadi tombol utama | TD-26. HP cocok bukan bukti kepemilikan |
| 10 | Tolak: alasan dari daftar + penjelasan bebas + pratinjau kalimat yang dilihat member | Wireframe A-03 dan M-09 ditolak. Mencegah catatan internal terkirim ke member |
| 11 | Setelah keputusan, halaman membuka pengajuan berikutnya; tombol "Mulai dari yang terlama" di daftar | Sama dengan RX-3 di A-05 |
| 12 | Waktu tunggu lewat target diberi warna merah **dan** teks "lewat 1×24 jam" | OBD-36 (angka contoh). Status tidak hanya dibedakan dengan warna |

CSS: komponen verifikasi (tabel perbandingan, tanda cocok, daftar pemeriksaan, kolom keputusan, kartu bukti foto, pilihan alasan, pratinjau pesan) masih di halaman ini dengan awalan `v-`. Usulan: dipindah ke `egafood-admin.css` setelah disetujui, karena A-08 (verifikasi member) memakai pola yang sama. Tidak ada token atau ikon baru.

---

## 4. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar bingkai | Tidak ada di 10 frame (dicek otomatis). Diperbaiki saat cek: label "No. Pelanggan" terpecah dua baris; tanggal dan chip di daftar DO terpecah; placeholder pencarian terpotong; tanda "informasi" tergeser karena bentrok nama kelas dengan komponen mobile |
| Tinggi halaman detail | Isi detail 9 px lebih tinggi dari layar 800 px (gulir kecil); tombol keputusan tetap terlihat |
| Kontras teks | Terendah 4,87 (tautan "Antrean verifikasi" di latar krem, sama dengan tautan di mobile). "Ada di foto 1" 5,06 · placeholder 5,18 · "Konflik" 5,55 · waktu tunggu merah 5,98. Semua ≥ 4,5 |
| Ukuran huruf | Tidak ada teks kalimat di bawah 12 px (keterangan kepala tabel dinaikkan dari 11 ke 12 px). 11 px hanya angka badge |
| Pembaca layar | Tanda perbandingan berlabel (Cocok / Perlu dicek / Gagal / Informasi); pilihan alasan `role="radiogroup"`; dialog tolak dan setujui `role="alertdialog"`; tombol navigasi antrean berlabel |

Belum diuji: navigasi keyboard nyata, mode gelap, zoom 200%. Foto bukti adalah gambar contoh buatan, bukan foto asli.

---

## 5. Hal yang perlu keputusan

| # | Butir | Usulan (semua disetujui 23 Nov 2026) |
|---|---|---|
| RM-1 | Menyetujui mapping memakai dialog konfirmasi | Ya, karena langsung mengklaim poin |
| RM-2 | Ambang maker-checker untuk klaim poin saat mapping | Dari Konfigurasi sistem; contoh 1.000.000 poin. Terkait OBD-23 (ambang adjustment) |
| RM-3 | Batas waktu "Minta dokumen tambahan" dan akibatnya | Bawaan 7 hari. Setelah lewat: pengajuan kembali ke antrean dengan penanda "Tidak ada balasan" (tidak ditolak otomatis). Disetujui; perubahan aturan dicatat di [03 §12](03-phase-2-1-ux-foundation.md) |
| RM-4 | Aplikasi member untuk status "dokumen diminta" | Perlu varian baru M-09 (pesan admin + unggah foto). Belum ada di inventaris; akan ditambahkan sebagai M-09b jika RM-3 disetujui |
| RM-5 | Menyetujui saat data Accurate tidak terbaru | Tombol tetap aktif dengan peringatan dan tanggal data. Alternatif: blokir sampai sinkron pulih |
| RM-6 | Daftar alasan penolakan | 4 alasan awal: bukti tidak cukup, data tidak sama dengan Accurate, foto tidak terbaca, lainnya. Dikelola di Konfigurasi sistem |
| RM-7 | Teks baru | "Mulai dari yang terlama" · "Menunggu dokumen member" · "Perbandingan data" · "Data Accurate hanya baca" · "Bukti dari member" · "Ada di foto 1" · "di luar masa klaim" · "Pemeriksaan otomatis" · "Dampak jika disetujui" · "Hubungkan CUST-… ke …?" · "Setujui dan hubungkan" · "Setujui dan ajukan" · "Buka kasus konflik" · "Kenapa tidak bisa disetujui" · "Yang dilihat member" · "Kirim permintaan" · "Semua pengajuan sudah diperiksa" |

Bergantung keputusan lain:
- **OBD-25** (auto-link bila HP cocok): seluruh desain antrean mengasumsikan rekomendasi Phase 1. Jika semua mapping harus manual, antrean jauh lebih panjang dan perlu aksi massal.
- **OBD-06** (masa klaim): 90 hari adalah contoh.
- **OBD-36** (target waktu verifikasi): 1×24 jam adalah contoh.
- **OBD-22** (customer disuspend di Accurate): layar hanya menampilkan statusnya.
- **Batas foto** (jumlah, ukuran) dari RG-9 masih terbuka.

---

## 6. Persetujuan (23 Nov 2026: butir 1–3 disetujui)

1. Sepuluh frame hi-fi A-03.
2. Koreksi terhadap wireframe (§2).
3. Usulan RM-1 sampai RM-7 (RM-3 adalah keputusan bisnis).

## 7. Langkah berikutnya (setelah disetujui)

Hi-fi **A-04 Detail DO** (perhitungan poin per baris barang, revisi, retur, dan status sinkron per database).
