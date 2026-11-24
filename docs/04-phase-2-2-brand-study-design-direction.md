# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 1)
## Studi Brand dan Arah Visual

**Tanggal:** 23 November 2026 · **Status:** Arah visual **C. Cokelat Kemasan dipilih** oleh Product Owner (23 Nov 2026), dengan catatan: UI harus lebih detail dan matang (ikon, elemen), tidak terlihat generik. Lanjutan: [05-phase-2-2-hifi-cokelat-kemasan.md](05-phase-2-2-hifi-cokelat-kemasan.md)
**Dasar:** Phase 2.1 dan 2.1b (disetujui), lihat [03-phase-2-1-ux-foundation.md](03-phase-2-1-ux-foundation.md)
**Perbandingan visual:** [design/direction-compare.html](../design/direction-compare.html)

---

## 0. Ruang lingkup dan batasan

Phase 2.2 dibagi dua:
1. **Bagian 1 (dokumen ini):** studi brand dari sumber yang tersedia, 3 alternatif arah visual, rekomendasi. Berhenti untuk dipilih.
2. **Bagian 2 (setelah arah dipilih):** palet final, skala tipografi, design tokens (warna, ruang, radius, elevasi), dan component library.

**Sumber yang dipakai:**
| Sumber | Status |
|---|---|
| Poster Maizenaku (dikirim Product Owner, 399×501 px) | Gambar promosi terkompresi. Warna hasil sampling adalah **perkiraan** |
| Situs resmi egafood.co.id (beranda dan halaman produk Maizenaku), dibaca 23 Nov 2026 | Warna CSS, font, dan warna logo SVG terbaca langsung dari situs |
| Logo Egafood (dikirim di Phase 1, 128×128 px) | Resolusi rendah, hanya untuk mockup |

> **Bukan brand guideline resmi.** Semua warna di dokumen ini berlabel **PERLU VERIFIKASI** sampai dicocokkan dengan file desain atau guideline dari tim brand Egafood. Kode warna kemasan bisa berbeda dari hasil sampling poster karena kompresi dan efek cahaya.

---

## 1. Temuan Brand

### 1.1 Egafood (masterbrand)
- **Logo** (dari SVG resmi di situs): wordmark "egafood" merah dengan aksen daun hijau dan oranye. Tagline situs: *Taste. Energy. Nutrition.*
- **Warna di logo SVG:** merah `#BF292E`, merah tua `#971D20`, merah terang `#EB2227`, hijau tua `#1A733B` dan `#126F3A`, gradasi hijau muda sampai `#C9DA2D`, oranye `#F16525`.
- **Warna di situs (CSS):** teks `#2B2B2B`, oranye `#FF9600` (latar tombol dan gelombang), teal `#0E7C7B` (teks/aksen), merah `#B11F29`, hijau `#3A8332`.
- **Font situs:** **Montserrat** dominan, ditambah Roboto, Nunito, dan Poppins di beberapa elemen.
- **Gaya situs:** foto makanan, gelombang oranye dengan garis hijau, banyak gambar produk. Cocok untuk situs pemasaran, tetapi terlalu ramai untuk aplikasi transaksi poin.
- **Portofolio produk:** Maizenaku, Spagetiku, Makaroniku, Kalduku, Pastaku. Artinya program loyalitas mungkin suatu hari mencakup produk lain. Ini mendukung keputusan Phase 1 bahwa produk program adalah konfigurasi, bukan hardcode.

### 1.2 Maizenaku (produk program)
- **Kemasan** (dari poster): kotak oranye, wordmark "maizenaku" merah-oranye dengan garis putih, pita cokelat tua bertuliskan CORN STARCH, ilustrasi jagung kuning, badge Halal, Top Brand, SNI, dan teks "since 1988".
- **Warna kemasan (perkiraan sampling):**

| Peran | Perkiraan | Catatan |
|---|---|---|
| Oranye kemasan | `#E77C16` | Warna paling dikenali pelanggan |
| Merah-oranye wordmark | `#D9461A` | Terbaca dari tulisan "maizenaku" |
| Cokelat pita | `#6A2E19` | Pita "CORN STARCH" dan dasar kemasan |
| Kuning jagung | `#FEB453` | Ilustrasi jagung dan latar poster |
| Krem | `#F6EED7` | Latar terang dan hasil masakan |

- **Klaim produk di situs:** tepung jagung asli, non-GMO, bebas gluten, "kualitas nomor satu". Kemasan kotak 100/150/300/750 gr; kemasan plastik 100/250/500 gr, 1 kg, dan 10 kg. Varian ini dipakai sebagai contoh data produk dan reward di mockup.

### 1.3 Implikasi untuk aplikasi
1. **Oranye Maizenaku tidak bisa menjadi warna tombol dengan teks putih.** Kontras putih di atas `#E77C16` hanya **2,88:1**, dan di atas `#FF9600` hanya **2,18:1**. Standar WCAG AA mensyaratkan 4,5:1 untuk teks normal. Oranye tetap dipakai untuk bidang besar dan aksen, dengan teks cokelat tua di atasnya (5,44:1).
2. **Untuk aksi utama dibutuhkan versi oranye yang lebih tua.** `#B54A0A` memberi 5,32:1 dengan teks putih dan masih terbaca sebagai oranye. Alternatifnya cokelat `#6A2E19` (10,41:1).
3. **Gradasi dan foto padat di poster tidak dibawa ke aplikasi.** Sesuai instruksi proyek (hindari gradasi berlebih dan tampilan template), aplikasi memakai warna datar. Foto produk hanya di banner promo dan katalog reward.
4. **Hijau logo Egafood cocok sebagai warna "berhasil"** (poin masuk, status siap ditukar). **Merah logo** dipakai hanya untuk error dan aksi berbahaya, agar merah tidak bermakna ganda.

### 1.4 Hasil uji kontras (WCAG 2.1)
| Pasangan | Rasio | AA teks normal (4,5) |
|---|---|---|
| Putih di oranye kemasan `#E77C16` | 2,88 | Gagal |
| Putih di oranye situs `#FF9600` | 2,18 | Gagal |
| Cokelat tua `#3B1A0E` di `#E77C16` | 5,44 | Lulus |
| Putih di oranye tua `#B54A0A` | 5,32 | Lulus |
| Putih di cokelat `#6A2E19` | 10,41 | Lulus |
| Putih di merah logo `#BF292E` | 5,88 | Lulus |
| Putih di hijau logo `#1A733B` | 5,90 | Lulus |
| Cokelat `#6A2E19` di krem `#FFF6E8` | 9,71 | Lulus |
| Oranye tua `#B54A0A` di krem `#FFF6E8` (teks/link) | 4,96 | Lulus |
| Putih di kuning jagung `#FEB453` | 1,77 | Gagal (kuning hanya untuk aksen) |

---

## 2. Tiga Alternatif Arah Visual

Ketiganya memakai tema terang (sesuai rekomendasi OBD-44), struktur dari wireframe 2.1 yang sudah disetujui, dan logo Egafood sebagai masterbrand di aplikasi. Perbedaannya pada warna mana yang memimpin.

### A. "Dapur Hangat" (Maizenaku memimpin) — **direkomendasikan**
- **Latar** krem sangat muda, **kartu saldo** oranye kemasan dengan angka cokelat tua, **tombol utama** oranye tua `#B54A0A`, **judul** cokelat.
- **Kesan:** hangat, akrab, langsung terhubung dengan kemasan yang dilihat pelanggan setiap hari.
- **Kelebihan:** paling mudah dikenali oleh agen dan toko. Program memang tentang pembelian Maizenaku.
- **Risiko:** jika program diperluas ke produk Egafood lain, nuansa oranye terasa "milik Maizenaku". Mitigasinya: warna disimpan sebagai token, sehingga bisa diganti tanpa mengubah komponen.

### B. "Egafood Korporat" (masterbrand memimpin)
- **Latar** putih, **aksi utama** merah logo `#BF292E`, **status positif** hijau logo, oranye hanya sebagai aksen kecil.
- **Kesan:** resmi, netral, siap untuk banyak produk.
- **Kelebihan:** paling tahan jika program diperluas ke Spagetiku, Kalduku, dan lainnya.
- **Risiko:** merah sebagai warna utama mudah tertukar dengan makna error atau poin berkurang. Ini bertentangan dengan prinsip P1 (transparansi poin). Jika dipilih, warna error harus dibedakan lewat ikon dan teks.

### C. "Cokelat Kemasan" (pita cokelat memimpin)
- **Latar** krem, **kartu saldo dan header** cokelat tua `#5A2410` dengan angka putih, aksen oranye dan kuning jagung.
- **Kesan:** premium dan kokoh, mirip pita "CORN STARCH" pada kemasan.
- **Kelebihan:** kontras tertinggi, angka poin sangat jelas.
- **Risiko:** bidang cokelat besar terasa berat dan mendekati tema gelap benchmark (yang sengaja tidak diikuti). Cokelat juga kurang "segar" untuk produk pangan.

### Ringkasan perbandingan
| Kriteria | A. Dapur Hangat | B. Egafood Korporat | C. Cokelat Kemasan |
|---|---|---|---|
| Keterkaitan dengan Maizenaku | Tinggi | Rendah | Sedang |
| Siap untuk produk Egafood lain | Sedang (lewat token) | Tinggi | Sedang |
| Kejelasan status poin (P1) | Tinggi | Sedang (merah ganda) | Tinggi |
| Risiko terlihat seperti template | Rendah | Sedang | Rendah |
| Aksesibilitas | Lulus AA dengan aturan di §1.3 | Lulus AA | Lulus AA |

---

## 3. Tipografi (usulan, diputuskan bersama arah visual)

| Peran | Usulan | Alasan |
|---|---|---|
| Judul dan angka poin besar | **Montserrat** (SemiBold/Bold) | Font utama situs Egafood, menjaga konsistensi brand |
| Teks isi, label, tabel | **Inter** (Regular/Medium) | Lebih ringkas dan mudah dibaca di ukuran kecil dibanding Montserrat; punya angka tabular untuk kolom poin |

- Keduanya berlisensi SIL Open Font License, bisa dibundel di aplikasi Flutter dan web admin tanpa biaya.
- **Alternatif:** Montserrat untuk semua teks (paling konsisten dengan situs, tetapi lebih lebar sehingga label panjang lebih cepat terpotong pada layar 360 dp).
- Dukungan angka tabular (`tnum`) pada Montserrat **PERLU VERIFIKASI** saat implementasi; Inter sudah mendukungnya.
- Jika tim brand punya font resmi berlisensi lain, usulan ini diganti.

---

## 4. Aturan Pemakaian Logo (usulan)

1. Aplikasi memakai **logo Egafood** sebagai identitas utama (splash, login, header admin).
2. **Wordmark Maizenaku** dipakai hanya dari file resmi, tidak digambar ulang. Wordmark muncul di konteks program, misalnya banner, katalog produk program, dan halaman "Cara mendapat poin".
3. Logo tidak diberi efek (bayangan, gradasi, outline tambahan) dan tidak diletakkan di atas foto ramai.
4. Logo yang tersedia saat ini hanya 128×128 px. Untuk hi-fi dan rilis dibutuhkan **file vektor resmi** Egafood dan Maizenaku.

---

## 5. Keputusan yang Dibutuhkan

| ID | Pertanyaan | Rekomendasi |
|---|---|---|
| OBD-45 | Arah visual: A, B, atau C | ~~A~~ → **Diputuskan: C. Cokelat Kemasan** (23 Nov 2026) |
| OBD-46 | Tipografi: Montserrat + Inter, atau Montserrat saja | Montserrat + Inter |
| OBD-47 | Apakah program poin direncanakan meluas ke produk Egafood selain Maizenaku? | Memengaruhi kekuatan identitas Maizenaku (A vs B) |
| — | File resmi: logo vektor Egafood dan Maizenaku, kode warna resmi (jika ada) | Wajib sebelum hi-fi final |

Keputusan terbuka dari Phase 2.1 tetap berlaku: OBD-41 (Android minimum), OBD-42 (bahasa), OBD-43 (Figma atau HTML), OBD-44 (tema; ketiga arah di sini sudah mengasumsikan tema terang).

---

## 6. Sumber

- Poster Maizenaku dari Product Owner (23 Nov 2026).
- https://egafood.co.id/ (beranda): warna CSS, font, dan logo `Logo-Egafood-full.svg`. Dibaca 23 Nov 2026.
- https://egafood.co.id/product/maizenaku/ (varian kemasan, klaim produk). Dibaca 23 Nov 2026.
- Rasio kontras dihitung dengan rumus relative luminance WCAG 2.1.
