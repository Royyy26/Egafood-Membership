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

---

## 2. App Access (Instruksi Reviewer Google Play — Wajib!)

Di Play Console → **App content → App access**:
- Pilih: **All or some functionality is restricted**
- Klik **Add instructions**:
  - **Name**: `Akun Demo Member`
  - **Username / Phone**: *(isi nomor HP akun member demo produksi tanpa `+62`, mis. `812xxxxxxxx`)*
  - **Password**: *(isi kata sandi akun member demo produksi)*
  - **Other instructions**:
    ```
    1. Open the Ega Vaganza app and tap "Lewati" (Skip) on the onboarding screen.
    2. Enter the demo phone number (prefix +62 is pre-filled) and password above, then tap "Masuk".
    3. On the Home screen, you can follow or tap "Lewati" on the interactive feature tour.
    4. Explore all 5 tabs: Beranda (Home & Member Card), Transaksi (Transactions & Point History), Reward (Reward Catalog & My Redemptions), Notifikasi, and Profil (Profile, Security, Help, Terms & Privacy).
    ```

---

## 3. Data Safety Form (Jawaban Siap Isi)

| Pertanyaan Play Console | Jawaban |
|---|---|
| Does your app collect or share any of the required user data types? | **Yes** |
| Is all of the user data collected by your app encrypted in transit? | **Yes** (HTTPS/TLS) |
| Do you provide a way for users to request that their data is deleted? | **Yes** |
| Delete account URL | `https://admin.egafood.tech/hapus-akun` |
| Privacy policy URL | `https://admin.egafood.tech/privasi` |

**Data Types Collected (Shared = No, Collected = Yes):**
- **Personal info → Name**: Required · Purpose: App functionality, Account management
- **Personal info → Phone number**: Required · Purpose: App functionality, Account management, Fraud prevention & security
- **Personal info → Address**: Required · Purpose: App functionality (delivery/verification)
- **Personal info → Email address**: Optional · Purpose: Account management
- **Photos and videos → Photos**: Optional (user-initiated upload for customer account verification documents) · Purpose: Account management, Fraud prevention & verification
- **Device or other IDs**: Required · Purpose: App functionality, Fraud prevention & security (active device session list)

---

## 4. Content Rating (IARC) & Target Audience

- **Category**: Business / Shopping (atau Lifestyle — pilih **Business** atau **Shopping** sesuai segmen mitra B2B/B2C)
- **Violence / Sexual / Profanity / Gambling / Drugs**: **No** untuk semua
- **User interaction / Sharing info**: **No** (tidak ada chat antar pengguna; leaderboard hanya menampilkan nama & poin)
- **Target Age Group**: **18 and over** (bukan aplikasi anak-anak; hindari memilih <13 agar tidak terkena Families Policy)
- **Ads**: **No, my app does not contain ads**

---

## 5. Aset Visual yang Sudah Tersedia di Repo

- **App Icon `512 × 512` PNG**: `design/assets/egavaganza-playstore-512.png`
- **Feature Graphic `1024 × 500` PNG**: `design/assets/egavaganza-feature-1024x500.png`
- **Phone Screenshots `1080 × 1920` PNG**: `design/assets/playstore-screenshots/` (5 gambar dari aplikasi Android asli dengan data contoh)
