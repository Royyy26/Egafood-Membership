# Store Listing & Form Google Play Console — Ega Vaganza (Siap Salin)

Seluruh teks di bawah sudah disesuaikan dengan kebijakan Google Play Store (bahasa Indonesia, bebas klaim berlebihan, dan bebas angka bisnis tetap).

---

## 1. Main Store Listing (`id-ID`)

### App Name (maks 30 karakter)
```
Ega Vaganza
```

### Short Description (maks 80 karakter — 73 karakter)
```
Kumpulkan poin otomatis dari belanja Egafood dan tukarkan reward menarik.
```

### Full Description (maks 4000 karakter)
```
Ega Vaganza adalah aplikasi program loyalitas resmi Egafood untuk pelanggan dan mitra usaha. Kelola poin belanja, pantau transaksi secara transparan, dan tukarkan poin Anda dengan beragam reward menarik langsung dari genggaman.

FITUR UTAMA EGA VAGANZA:

• Kartu Member Digital & Saldo Poin
Pantau poin siap ditukar, poin tertunda, serta informasi poin yang akan kedaluwarsa secara real-time dalam tampilan kartu member digital.

• Tabungan Poin Otomatis
Setiap nilai faktur pembelian yang tercatat dari akun pelanggan terhubung akan diakumulasikan otomatis ke dalam Tabungan Poin hingga menjadi poin baru sesuai ketentuan program yang berlaku.

• Transaksi & Riwayat Poin Transparan
Lihat daftar faktur pembelian beserta rincian perolehan poin dan riwayat keluar-masuk poin secara lengkap dan terstruktur.

• Katalog Reward & Penukaran Mudah
Jelajahi katalog reward berdasarkan kategori, filter hadiah yang poinnya sudah mencukupi, ajukan penukaran dalam beberapa ketukan, dan pantau status pemrosesan hingga hadiah diterima.

• Leaderboard Tahunan & Info Promosi
Pantau peringkat perolehan poin tahunan antar anggota dan dapatkan informasi promo serta program terbaru langsung di Beranda.

• Keamanan Akun & Kendali Penuh
Masuk cepat dengan nomor HP dan kata sandi, pantau perangkat yang sedang aktif, dan kelola akun Anda dengan aman.

CARA MULAI:
1. Daftar akun Ega Vaganza menggunakan nomor HP aktif Anda.
2. Hubungkan akun pelanggan Egafood Anda melalui menu Akun Pelanggan.
3. Setelah terverifikasi, setiap faktur pembelian Anda otomatis tercatat menjadi poin yang siap ditukar reward!
```

### Release Notes `v1.0.0` (`id-ID`)
```
Peluncuran perdana Ega Vaganza!
• Kartu member digital dengan saldo poin siap ditukar, tertunda, dan tabungan poin otomatis.
• Pemantauan transaksi faktur dan riwayat poin yang transparan.
• Katalog reward lengkap dengan filter poin cukup dan pelacakan status penukaran.
• Leaderboard tahunan, info & promosi terbaru, notifikasi status, serta panduan interaktif bagi pengguna baru.
```

### Release Notes `v1.0.1` (`id-ID`)
```
• Sorotan panduan fitur kini pas di setiap tab, di semua ukuran layar.
• Tampilan tombol, pilihan filter, dan kartu lebih rapi.
```

### Release Notes `v1.0.2` (`id-ID`)
```
• Halaman Transaksi lebih sederhana: cukup pilih status dan periode.
• Sorotan panduan fitur kini pas di setiap tab, di semua ukuran layar.
• Tampilan tombol, pilihan filter, dan kartu lebih rapi.
```

---

## 2. App Access (Instruksi Reviewer Google Play — Wajib!)

Di Play Console → **App content → App access** (bisa juga bernama *Sign-in details*):
- Pilih: **All or some functionality is restricted**
- Klik **Add instructions**:
  - **Name**: `Demo Member Account`
  - **Username / Phone** dan **Password**: ambil dari `dev-local/akun-demo-playstore.txt` (tidak di-commit). Nomor ditulis tanpa `+62`.
  - **Other instructions**:
    ```
    1. Open the Ega Vaganza app and tap "Lewati" (Skip) on the onboarding screen.
    2. Enter the demo phone number (prefix +62 is pre-filled) and password above, then tap "Masuk" (Sign in). No OTP is needed to sign in.
    3. On the Home screen, you can follow or tap "Lewati" on the interactive feature tour.
    4. Explore all 5 tabs: Beranda (Home & Member Card), Transaksi (Transactions & Point History), Reward (Reward Catalog & My Redemptions), Notifikasi, and Profil (Profile, Security, Help, Terms & Privacy).
    5. Account deletion is available at Profil > Keamanan & akun > Hapus akun. Please do not complete the deletion on this demo account.
    ```

---

## 3. Data Safety Form (Jawaban Siap Isi)

| Pertanyaan Play Console | Jawaban |
|---|---|
| Does your app collect or share any of the required user data types? | **Yes** |
| Is all of the user data collected by your app encrypted in transit? | **Yes** (HTTPS/TLS) |
| Which methods of account creation does your app support? | **Username, password and other authentication** (nomor HP + kata sandi + kode OTP) |
| Delete account URL | `https://admin.egafood.tech/hapus-akun` |
| Privacy policy URL | `https://admin.egafood.tech/privasi` |

**Jenis data (semua: Collected = Yes, Shared = No, Processed ephemerally = No):**

| Jenis data | Wajib/opsional | Tujuan |
|---|---|---|
| Personal info → Name | Required | App functionality, Account management |
| Personal info → Phone number | Required | App functionality, Account management, Fraud prevention & security |
| Personal info → Address | Required (wajib saat daftar dan untuk pengiriman reward) | App functionality |
| Personal info → User IDs | Required (nomor member) | App functionality, Account management |
| Financial info → Purchase history | Required (penukaran reward dan faktur yang tercatat di akun) | App functionality |
| Photos and videos → Photos | Optional (dokumen verifikasi yang dipilih pengguna) | Account management, Fraud prevention & security |
| App activity → Other user-generated content | Optional (catatan pengiriman reward dan catatan dokumen verifikasi) | App functionality |
| Device or other IDs | Required (ID acak per pemasangan, untuk daftar perangkat aktif) | App functionality, Fraud prevention & security |

Email tidak dicentang: aplikasi hanya menampilkannya di profil, tidak ada kolom untuk mengisinya. Bila nanti ditambah kolom email, perbarui formulir ini.

---

## 4. Deklarasi Lain di App Content

- **Ads**: **No, my app does not contain ads**
- **Advertising ID**: **No** (tidak ada izin `AD_ID` di AAB)
- **Target audience**: hanya **18 and over**
- **Content rating (IARC)**: kategori **All other app types**; kekerasan, seksual, kata kasar, narkoba, judi: **No**; interaksi/obrolan antar pengguna: **No**; berbagi lokasi: **No**; pembelian digital: **No**. Bila ditanya hadiah bernilai uang (mis. gift card), jawab **Yes** selama katalog reward memuat voucher belanja.
- **Government apps**: **No**
- **Financial features**: **My app doesn't provide any financial features** (poin bukan uang)
- **Health apps**: **My app does not have any health features**
- **News app** (bila muncul): **No**

**Store settings**: App · Free · kategori **Shopping** · email kontak wajib diisi (tampil publik) · website dan telepon opsional.

---

## 5. Aset Visual yang Sudah Tersedia di Repo

- **App Icon `512 × 512` PNG**: `design/assets/egavaganza-playstore-512.png`
- **Feature Graphic `1024 × 500` PNG**: `design/assets/egavaganza-feature-1024x500.png`
- **Phone Screenshots `1080 × 1920` PNG**: `design/assets/playstore-screenshots/` (5 gambar dari aplikasi Android asli dengan data contoh)
- **Video YouTube (opsional)**: unggah `playstore-kit/video/ega-vaganza-demo-landscape.mp4` ke YouTube (Publik atau Tidak Publik, iklan mati, tanpa batasan usia), lalu tempel link-nya di kolom **Video**

---

## 6. Urutan Upload (Pengujian Tertutup)

1. **Create app**: nama `Ega Vaganza`, bahasa Indonesia (`id`), App, Free, centang deklarasi.
2. **App content**: isi bagian 2, 3, dan 4 di atas.
3. **Main store listing** dan **Store settings**: teks bagian 1, gambar bagian 5.
4. **Testing → Closed testing**: pilih negara Indonesia, buat daftar email penguji.
5. **Create release**: setujui Play App Signing, unggah `mobile/build/app/outputs/bundle/release/app-release.aab` (1.0.2, versionCode 4), tempel release notes bagian 1.
6. **Review release → Send for review**. Setelah lolos, bagikan link opt-in ke penguji.

Akun developer pribadi yang dibuat setelah 13 Nov 2023 wajib punya minimal 12 penguji yang ikut 14 hari berturut-turut sebelum bisa mengajukan akses Production.
