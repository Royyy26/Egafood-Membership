# 53 — Draf Teks Legal, Akun Demo, dan Kebutuhan Accurate Asli

**Dasar:** permintaan 22 Des 2026. Status teks legal: **draf, menunggu tinjauan Egafood**.

## 1. Teks legal

Kebijakan Privasi (11 pasal) dan Syarat & Ketentuan (14 pasal) ada di dua tempat dengan naskah yang sama: aplikasi (`mobile/lib/features/profile/account_screens.dart`) dan web `/privasi` (`admin/src/lib/legal.ts`). Bila satu diubah, ubah keduanya dan naikkan `TNC_VERSION`/`PRIVACY_VERSION`.

Yang harus diputuskan atau dilengkapi Egafood:

| Kode | Hal |
|---|---|
| LG-1 | Nama badan hukum dan alamat resmi pengendali data. Belum ditulis karena belum diketahui |
| LG-2 | Batas usia 18 tahun (mengikuti target usia di Play Store) |
| LG-3 | Lama simpan tiap jenis data, terutama dokumen pendukung dan catatan audit |
| LG-4 | Lokasi server dan daftar penyedia layanan (server, OTP, pengiriman reward). Bila server di luar Indonesia, perlu pasal transfer data |
| LG-5 | Pajak atas reward, bila ada |
| LG-6 | Tenggat menjawab permintaan data pribadi dan kontak khusus privasi, bila berbeda dari layanan member |
| LG-7 | Janji "pendaftaran tidak dipungut biaya" dan "perubahan penting diinformasikan melalui aplikasi" |

## 2. Akun demo Google Play

Satu member contoh di staging disiapkan untuk peninjau. Login memakai **nomor HP dan kata sandi**; email hanya tampil di profil karena aplikasi tidak punya login email. Rincian di `dev-local/akun-demo-playstore.txt` (tidak di-commit). Setelah data asli masuk, akun ini tidak boleh dihubungkan ke pelanggan nyata.

## 3. Kebutuhan sambungan Accurate asli

Saat ini hanya adapter data contoh yang ada; `ACCURATE_MODE=http` ditolak karena client nyata baru boleh ditulis dari respons nyata (dokumen 17 §5.2, tahap I-7). Alamat API di aplikasi tidak perlu berubah saat server beralih ke data asli.

Dari Egafood:

1. Aplikasi di Accurate Developer: Client ID dan Client Secret, dengan redirect URI server ini.
2. Akun Accurate yang berhak membaca pelanggan, barang, faktur, dan retur di database yang diikutkan.
3. Satu database trial/sandbox untuk POC (P-01–P-15, dokumen 01 §4.12).

Urutan: POC → client dan mapper → uji di staging → database produksi baru yang kosong (data contoh tidak dicampur) → alihkan server. Produksi juga menunggu pengirim OTP (dokumen 52 OT-1) dan penyimpanan foto (OBD-40), karena konfigurasi produksi menolak versi sementara keduanya.
