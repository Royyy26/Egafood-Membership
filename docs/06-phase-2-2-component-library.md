# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 3)
## Component Library Mobile

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026)
**Dasar:** Hi-fi revisi 2 "Cokelat Kemasan" dan fondasi design system disetujui 23 Nov 2026 ([05](05-phase-2-2-hifi-cokelat-kemasan.md)).
**File:** [design/components.html](../design/components.html)

---

## 1. Struktur file desain

Sebelumnya token, CSS, dan ikon ditulis langsung di halaman hi-fi. Sekarang dipisah menjadi satu sumber yang dipakai bersama:

| File | Isi |
|---|---|
| `design/egafood-ui.css` | Token primitif + semantik, spasi, radius, elevasi, tipografi, dan CSS semua komponen |
| `design/egafood-icons.js` | Set ikon (46 ikon) dan 10 ilustrasi (5 reward, 5 empty/error state) sebagai SVG sprite |
| `design/hifi-cokelat.html` | Lima layar hi-fi yang disetujui (tampilan tidak berubah, hanya memakai file bersama) |
| `design/components.html` | Component library + lima layar state |

Alasannya: perubahan token atau ikon cukup dilakukan sekali dan langsung berlaku di semua halaman. Struktur ini juga meniru cara kerja di Flutter (ThemeData + satu set ikon) dan Next.js (satu file token), sehingga mudah diterjemahkan di Phase 5–6.

---

## 2. Layar state baru

| Kode | Layar | Isi |
|---|---|---|
| M-29 | Skeleton Beranda | Kerangka sesuai bentuk layout asli, tanpa spinner layar penuh |
| M-19 | Penukaran saya, kosong | Ilustrasi, konteks saldo ("885.000 poin, 4 reward bisa ditukar"), tombol "Lihat reward" |
| M-28 | Offline dan error | Banner offline dengan waktu data terakhir + error penuh dengan "Coba lagi" |
| M-20 | Detail penukaran (Dikirim) | Timeline 5 tahap, nomor resi bisa disalin, snackbar "Nomor resi disalin" |
| — | Dialog batalkan penukaran | Status Diajukan (OBD-19): "Batalkan penukaran?" dengan akibatnya dan tombol "Ya, batalkan" |

Semua teks dan data contoh diambil dari wireframe Phase 2.1 yang disetujui.

---

## 3. Daftar komponen

| Komponen | Varian | State | Spesifikasi utama |
|---|---|---|---|
| Tombol | Primer, sekunder, tonal, bahaya, teks | Default, ditekan, fokus, nonaktif, memuat | Besar 52 dp (CTA layar, lebar penuh), sedang 40 dp. Nonaktif menyebut alasan. Memuat mengunci tombol |
| Tombol ikon | Standar, tonal | Default, ditekan, fokus, nonaktif | 48×48 dp, ikon 24, wajib label pembaca layar |
| Kolom teks | Kosong, fokus, terisi, prefiks, error, nonaktif | — | Tinggi 52, radius 16, label di atas, bantuan/error di bawah dengan ikon. Placeholder `#7A6A5E` (5,18:1), diperbarui 23 Nov 2026 lewat [07](07-phase-2-2-hifi-pendaftaran.md) |
| Kode verifikasi | 6 kotak | Mengisi, error | 44×52 per kotak. Satu kolom tersembunyi agar tempel dan isi otomatis bekerja |
| Checkbox, radio | — | Aktif, tidak aktif, nonaktif | Seluruh baris 48 dp bisa ditekan |
| Kartu pilihan *(dari [07](07-phase-2-2-hifi-pendaftaran.md), disetujui 23 Nov 2026)* | Radio, checkbox | Terpilih, tidak terpilih, ditekan | Seluruh kartu bisa ditekan. Terpilih: garis tepi 2 px primary, ikon terisi, radio/checkbox aktif. Untuk pilihan dengan deskripsi 1–2 baris |
| Switch | — | On, off, nonaktif | 52×32. Off memakai garis tepi gelap. Berlaku langsung tanpa tombol simpan |
| Chip filter | — | Default, terpilih (ikon centang), ditekan, nonaktif | Tinggi 40 |
| Segmented | 2–3 pilihan | Terpilih | Tinggi 48, bisa memuat angka |
| Chip status | Poin, penukaran, akun pelanggan | — | Ikon + teks + warna semantik |
| Badge | Titik, angka, 99+ | — | Merah, cincin putih 2 px |
| Flag kartu | Produk program, sisa sedikit, habis | — | Maksimal satu per kartu |
| Kartu aksi | Belum terhubung, menunggu verifikasi, ditolak | — | Di atas saldo dan promo sampai akun terhubung (P2, M-10a) |
| Banner inline | Info, peringatan, error, berhasil | — | Untuk kondisi yang berlangsung (offline, harga berubah) |
| Baris daftar | Transaksi, notifikasi, menu | Default, ditekan, belum dibaca | 72 dp (2 baris), 56 dp (1 baris), garis menjorok |
| Kartu reward | Tersedia, belum cukup, stok menipis, habis | Ditekan | Lebar ±156 dp di layar 360 |
| Timeline | Poin, penukaran | Selesai, berjalan, belum, gagal | Daftar berurutan dengan label tersembunyi |
| Progres | Linear (determinate, indeterminate), spinner, tarik untuk segarkan | — | Tanpa spinner layar penuh |
| Skeleton | Baris, kartu, Beranda | — | Shimmer berhenti saat "kurangi gerakan" aktif |
| Snackbar | Info, dengan aksi, error | — | Latar cokelat gelap, aksi corn-300, ±4 detik (±10 detik jika ada aksi) |
| Dialog | Bahaya, dengan ikon | — | Lebar 312, radius 28, aksi aman di kiri |
| Bottom sheet | Pilihan (urutkan), konfirmasi (M-17) | — | Radius 28, handle 32×4, scrim 56%, tombol tutup berlabel |
| Empty/error | Transaksi, notifikasi, penukaran, offline, gangguan server | — | Ilustrasi + judul + penjelasan + aksi. Error server menampilkan ID referensi |
| Navigasi | Top app bar (turunan, tab utama), navigation bar | Aktif, badge | 64 dp dan 80 dp |

---

## 4. Aturan penggunaan

1. **Snackbar, banner, atau dialog.** Snackbar untuk konfirmasi sesaat ("ID member disalin"). Banner untuk kondisi yang berlangsung (offline). Dialog hanya untuk keputusan berisiko atau hasil yang menghentikan alur.
2. **Sheet, dialog, atau layar penuh.** Sheet untuk memilih atau meninjau sebelum aksi. Dialog untuk memastikan keputusan. Layar penuh untuk formulir lebih dari 3 kolom.
3. **Teks tombol** berupa kata kerja dan tidak pernah hanya "OK" atau "Ya".
4. **Status** selalu memakai kata, ikon, dan warna yang sama di aplikasi dan web admin.
5. **Error penukaran** mengikuti kode server (PRICE_CHANGED, OUT_OF_STOCK, POINTS_INSUFFICIENT) dengan bahasa awam. Kode teknis tidak ditampilkan.
6. **Tombol kembali Android** menutup sheet atau dialog dulu. Dari tab selain Beranda, kembali ke Beranda. Saat penukaran diproses, tombol kembali tidak membatalkan proses.

---

## 5. Hal yang perlu keputusan

| # | Butir | Usulan (CL-1–CL-5 disetujui 23 Nov 2026) |
|---|---|---|
| CL-1 | Waktu "Diperbarui 10.42" juga ditampilkan di bawah kartu member saat aplikasi memakai data tersimpan | Ya, agar member tahu angka yang dilihat mungkin belum terbaru |
| CL-2 | Reward yang stoknya habis tetap tampil di urutan bawah katalog | Ya, kecuali admin menyembunyikannya (A-23) |
| CL-3 | Pilihan urutan katalog: Terdekat dengan poin saya, Poin terendah, Poin tertinggi, Terbaru | Disetujui sebagai daftar awal |
| CL-4 | Nama status poin dalam bahasa Indonesia, terutama "Reversed" (sementara: "Dibalik") | Dicocokkan dengan glosarium Phase 1 |
| CL-5 | Status penukaran "Dibatalkan" (oleh member) berwarna netral, "Ditolak" (oleh admin) berwarna merah | Ya |
| CL-6 | Isi kalimat persetujuan Syarat & Ketentuan saat pendaftaran | Menunggu teks dari tim legal / Product Owner |

Butir yang belum diputuskan di tempat lain dan dipakai sebagai penanda di library:
- "Poin muncul ±X jam setelah DO dibuat": angka menunggu jadwal sinkronisasi (Phase 3).
- Status "Gagal kirim": menunggu OBD-33.
- Alasan penolakan akun pelanggan di kartu aksi adalah contoh teks.

---

## 6. Batasan

- Mode gelap, ukuran huruf sistem terbesar, dan lanskap belum diuji (sama dengan dokumen 05).
- Animasi (transisi layar, buka-tutup sheet) baru dijelaskan sebagai aturan; contoh gerak dibuat di tahap prototipe (2.3).
- Library ini untuk aplikasi mobile. Komponen web admin (tabel padat, filter, sidebar) disusun di langkah berikutnya dengan token yang sama.

## 7. Persetujuan (23 Nov 2026: butir 1–3 disetujui, termasuk CL-1 sampai CL-5; CL-6 masih menunggu teks)

1. Component library mobile dan lima layar state.
2. Struktur file desain bersama (`egafood-ui.css`, `egafood-icons.js`).
3. Usulan CL-1 sampai CL-5 (CL-6 menunggu teks).

## 8. Langkah berikutnya (setelah disetujui)

Menerapkan gaya dan komponen ke seluruh layar mobile M-01–M-29, dikerjakan per kelompok alur (pendaftaran dan verifikasi, beranda dan transaksi, reward dan penukaran, notifikasi dan profil) supaya bisa direview bertahap.
