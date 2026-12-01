# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI A-22/A-23
## Katalog reward dan form reward di web admin (bagian admin I-5b)

**Tanggal:** 26 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 26 November 2026, termasuk A22-1 sampai A22-8

**Dasar:** rencana I-5 ([37](37-rencana-i5-reward.md) §3–§4, I5-3), I-5a ([38](38-implementasi-i5a-reward-redemption.md)), low-fi A-22/A-23 (`wireframes/admin-lowfi-3.html`). Atas arahan Product Owner (26 Nov 2026), layar dibangun langsung mengikuti pola admin yang sudah ada, tanpa tahap hi-fi terpisah.

## 1. Yang dibangun

**Kontrak** (`backend/api/openapi.yaml`, tag `admin-rewards`): 11 operasi admin dan 1 operasi publik.
- Kategori: `GET/POST /admin/reward-categories`, `PATCH /admin/reward-categories/{id}`, `POST …/reorder`.
- Reward: `GET/POST /admin/rewards`, `GET/PATCH/DELETE /admin/rewards/{id}`, `POST …/stock-adjustments`.
- Gambar: `GET/PUT/DELETE /admin/rewards/{id}/image`, dan publik `GET /reward-images/{name}` untuk aplikasi.

**Backend** (`backend/internal/rewards/catalog.go`): validasi per field, audit log setiap perubahan, pergerakan stok `INITIAL` dan `MANUAL_ADJUST`, gambar di `BlobStore` disk.

**Admin:**
- `/reward/katalog` (A-22): tab Aktif/Draf/Nonaktif dengan jumlah, cari nama, filter kategori, chip stok rendah, laci Kategori (tambah, ganti nama, aktif/nonaktif, urutan).
- `/reward/katalog/baru` dan `/reward/katalog/{id}` (A-23): informasi, poin, stok awal, periode, target kategori member, status; panel gambar, stok (dialog "Ubah stok" dan 20 pergerakan terakhir), dan hapus.
- Route `/api/reward-image/{id}` untuk melihat dan mengunggah gambar (CSP admin hanya `img-src 'self'`, proksi BFF hanya JSON).

## 2. Keputusan yang perlu persetujuan

| # | Keputusan |
|---|---|
| A22-1 | A-22/A-23 dibangun tanpa hi-fi terpisah, mengikuti pola layar admin yang ada |
| A22-2 | `rewards:edit_content` (Marketing) hanya boleh mengubah nama, deskripsi, syarat, dan gambar. Field lain terkunci di form dan ditolak backend (403) |
| A22-3 | Reward hanya bisa dihapus bila belum pernah ditukar (PRD 11.6). Selain itu dinonaktifkan. Hapus bersifat lunak, riwayat stok tetap |
| A22-4 | Stok hanya berubah lewat penyesuaian dengan catatan 5–200 karakter. Stok tidak boleh negatif, batas 1.000.000 |
| A22-5 | Reward di kategori nonaktif tidak tampil di aplikasi. Reward lama boleh tetap di kategori itu, tetapi kategori nonaktif tidak bisa dipilih untuk reward lain. Nama kategori unik tanpa membedakan huruf besar |
| A22-6 | Perubahan memakai `updated_at`. Bila admin lain sudah mengubah, simpan ditolak (409) dan admin diminta memuat ulang |
| A22-7 | Gambar: satu per reward, JPG/PNG/WebP sampai 5 MB, jenis diperiksa dari isi berkas. Nama berkas baru setiap ganti, berkas lama dihapus. Gambar ditambahkan setelah reward dibuat |
| A22-8 | Periode diisi tanggal dan jam di zona waktu browser admin. Kosong = tanpa batas |

## 3. Pemeriksaan

- `go test ./...` lulus. Tes baru: `TestRewardCategories`, `TestRewardCrud`, `TestRewardImage`. `TestOTPLock` (members) sempat gagal saat semua paket berjalan paralel di DB uji yang sama, lalu lulus saat dijalankan sendiri. Tidak terkait tahap ini.
- `npx tsc --noEmit` (admin) lulus. `dart run tool/gen_api.dart --check` lulus.
- Demo di browser (DB `egafood_ui`): daftar dan chip stok rendah, ubah urutan kategori, unggah gambar, stok +5 dengan catatan, buat reward dengan validasi, ubah poin, hapus reward yang belum ditukar. URL gambar publik menjawab 200 dengan cache panjang.
- Belum dicek di layar: login sebagai Marketing (izin edit_content). Aturannya sudah diuji di `TestRewardCrud` dan `TestRewardImage`.

## 4. Persetujuan

**Disetujui** Product Owner pada 26 November 2026 ("Setujui semua"): hasil A-22/A-23 dan keputusan A22-1 sampai A22-8 sesuai usulan. A22-2, A22-3, A22-4, dan A22-5 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan: hasil A-22/A-23 (§1) dan keputusan A22-1 sampai A22-8 (§2).

## 5. Langkah berikutnya (setelah disetujui)

Aplikasi member kelompok reward (M-15–M-20) dan navigasi bawah, sisa I-5b menurut rencana [37](37-rencana-i5-reward.md).
