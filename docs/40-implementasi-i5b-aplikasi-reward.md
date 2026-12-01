# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-5b (APLIKASI)
## Katalog, tukar, dan penukaran saya di aplikasi member (M-15–M-20) dan navigasi bawah

**Tanggal:** 26 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 26 November 2026, termasuk I5b-1 sampai I5b-6

**Dasar:** rencana I-5 ([37](37-rencana-i5-reward.md) §4, I5-7, I5-8, I5-9), hi-fi `design/hifi-reward.html` dan `design/hifi-cokelat.html`, backend I-5a ([38](38-implementasi-i5a-reward-redemption.md)), katalog admin ([39](39-implementasi-a22-a23-katalog-reward.md)).

## 1. Yang dibangun

**Aplikasi** (`mobile/lib/features/reward/`, `features/shell/`):
- Navigasi bawah Beranda dan Reward (I5-9). Layar detail dibuka di atas navigasi.
- M-15 Katalog: pil saldo, tab Katalog/Penukaran saya dengan angka penukaran berjalan, chip kategori, filter "Poin saya cukup", grid dengan flag Habis/Stok terbatas dan "Kurang X" + progres, skeleton, kosong per filter, catatan bila penukaran terkunci.
- M-16 Detail: state tersedia, poin kurang, stok habis, khusus kategori, koreksi tertunda, belum terverifikasi.
- M-17 Konfirmasi (bottom sheet): hitungan poin, alamat profil atau alamat khusus penukaran ini (form "Ubah"/"Isi", I5-7), PRICE_CHANGED dan POINTS_INSUFFICIENT di dalam sheet, OUT_OF_STOCK sebagai dialog.
- M-18 Penukaran diajukan (salin nomor), M-19 Sedang berjalan/Selesai, M-20 langkah status, alasan tolak, poin dikembalikan, resi, batalkan dengan dialog.

**Generator dan backend:**
- `tool/gen_api.dart` mendukung parameter header wajib (I5-8): `redeem(body, idempotencyKey: …)`.
- `GET /membership/points` (`backend/internal/rewards/points.go`, tes `TestPointSummary`). Endpoint ini sudah ada di kontrak tetapi belum dibuat. Aplikasi butuh untuk saldo.

## 2. Keputusan yang perlu persetujuan

| # | Keputusan |
|---|---|
| I5b-1 | `GET /membership/points` dibuat sekarang sesuai kontrak (bukan menunggu I-6), karena katalog dan konfirmasi butuh saldo |
| I5b-2 | Idempotency-Key dibuat sekali per konfirmasi dan dipakai ulang saat mencoba lagi. Kunci baru hanya bila isi permintaan berubah (harga baru atau alamat diubah) |
| I5b-3 | Bila alamat profil kosong, tombol Tukar membuka form alamat lalu kembali ke sheet. Member menekan Tukar lagi setelah melihat alamatnya (tidak terkirim otomatis) |
| I5b-4 | Urutan "Terdekat" dari hi-fi tidak dibangun karena API tidak punya parameter urutan. Urutan mengikuti admin |
| I5b-5 | "Lihat riwayat poin" dan "Cara mendapat poin" belum ada karena layarnya (M-12) masuk I-6 |
| I5b-6 | Gambar reward di web dev lewat proksi yang sama dengan URL unggah (`AppConfig.mediaUrl`). Di produksi URL tidak diubah |

## 3. Pemeriksaan

- `go test ./...` lulus, `flutter analyze` bersih, `flutter test` lulus, `dart run tool/gen_api.dart --check` lulus.
- Demo di browser (web 412 px, DB `egafood_ui`): katalog member belum terverifikasi (catatan terkunci) dan member Distributor (saldo, flag Habis, kartu Kurang), detail, sheet, validasi form alamat, tukar → M-18 → M-20, batalkan → poin kembali, daftar Selesai, detail Ditolak dengan alasan.
- Diperbaiki saat demo: kartu "Kurang" terpotong, daftar Selesai tidak diperbarui setelah batal, tukar terkirim otomatis setelah isi alamat (I5b-3).
- Belum dicek di layar: PRICE_CHANGED, OUT_OF_STOCK, dan POINTS_INSUFFICIENT dari server (butuh perubahan data saat sheet terbuka). Build Android belum diuji.

## 4. Persetujuan

**Disetujui** Product Owner pada 26 November 2026 ("Setujui semua"): hasil I-5b aplikasi dan keputusan I5b-1 sampai I5b-6 sesuai usulan. I5b-2 dan I5b-3 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan: hasil I-5b aplikasi (§1) dan keputusan I5b-1 sampai I5b-6 (§2).

## 5. Langkah berikutnya (setelah disetujui)

I-5 selesai. Tahap berikutnya menurut roadmap dokumen 17 §12 (I-6), menunggu "Mulai".
