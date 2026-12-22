# Checklist & Panduan Rilis Google Play Store — Ega Vaganza

Dokumen panduan operasional rilis aplikasi Android **Ega Vaganza** (`com.egafood.egavaganza`) ke Google Play Console.

---

## 1. Status Teknis di Kode (Sudah Siap)

- **Application ID**: `com.egafood.egavaganza` (`mobile/android/app/build.gradle.kts`)
- **Nama Aplikasi**: `Ega Vaganza` (`mobile/android/app/src/main/AndroidManifest.xml`)
- **SDK**: `compileSdk >= 36`, `targetSdk >= 36` (wajib untuk aplikasi baru dan pembaruan sejak 31 Agustus 2026), `minSdk` 24
- **Izin & Keamanan Manifest**: `android.permission.INTERNET` aktif, `allowBackup="false"`, `usesCleartextTraffic="false"` (wajib HTTPS)
- **Optimasi & Shrink**: R8 aktif (`isMinifyEnabled = true`, `isShrinkResources = true`, `proguard-rules.pro`)
- **Halaman Web Publik Play Console**:
  - Privacy Policy URL: `https://admin.egafood.tech/privasi`
  - Account Deletion URL: `https://admin.egafood.tech/hapus-akun`
- **In-App Legal & Hapus Akun**: tersedia lengkap di menu `Profil → Syarat & Ketentuan` dan `Profil → Keamanan & akun → Hapus akun`

---

## 2. Langkah Persiapan Sebelum Build `.aab`

### A. Buat Upload Keystore (`.jks`) — Sekali Saja
Jalankan di terminal (simpan file `.jks` dan passwordnya di password manager perusahaan — **jangan pernah di-commit**):

```powershell
keytool -genkey -v -keystore d:\Egafood-Membership\mobile\android\egavaganza-upload-keystore.jks -storetype JKS -keyalg RSA -keysize 2048 -validity 10000 -alias upload
```

### B. Isi `mobile/android/key.properties`
Salin `mobile/android/key.properties.example` → `mobile/android/key.properties`, lalu isi `storePassword`, `keyPassword`, `keyAlias`, dan `storeFile` (file ini otomatis diabaikan `.gitignore`).

### C. Isi `mobile/config/prod.json`
Salin `mobile/config/prod.example.json` → `mobile/config/prod.json`, lalu isi:
- `API_BASE_URL`: alamat backend **HTTPS** produksi (tanpa `/api/v1`)
- `TNC_VERSION` & `PRIVACY_VERSION`: versi resmi (bukan `draf-*`)
- `APP_VERSION`: samakan dengan `version` di `mobile/pubspec.yaml` (mis. `1.0.0`)
- `SUPPORT_CONTACT` & `SUPPORT_HOURS`: kontak CS resmi

### D. Naikkan Versi Sebelum Tiap Upload Baru
Di `mobile/pubspec.yaml`, setiap upload baru ke Play Console wajib menaikkan angka setelah `+` (`versionCode`), contoh: `version: 1.0.0+1` → `1.0.1+2`.

### E. Build Android App Bundle (`.aab`)
Google Play **mewajibkan format `.aab`**, bukan `.apk`:

```powershell
Set-Location d:\Egafood-Membership\mobile
flutter analyze
flutter build appbundle --release --dart-define-from-file=config/prod.json
```

Hasil build: `mobile/build/app/outputs/bundle/release/app-release.aab`.
Bila muncul "failed to strip debug symbols" padahal file jadi: alat `apkanalyzer` (Android SDK Command-line Tools) belum terpasang di komputer build; AAB tetap sah selama berisi `BUNDLE-METADATA/com.android.tools.build.debugsymbols`.
Uji dulu di HP Android nyata (bisa test dengan `flutter build apk --release --dart-define-from-file=config/prod.json` lalu install ke HP).

---

## 3. Checklist Pengisian Google Play Console

### A. Aset Store Listing (Wajib)
- [ ] **App icon**: `512 × 512 px` PNG 32-bit (maks 1 MB) — dari logo V-Leaf Ega Vaganza
- [ ] **Feature graphic**: `1024 × 500 px` PNG/JPG (maks 15 MB)
- [ ] **Phone screenshots**: minimal 2 (disarankan 5–6): sudah ada di `design/assets/playstore-screenshots/`, diambil dari aplikasi Android asli dengan data contoh
- [ ] **Short description** (maks 80 karakter), contoh:
  `Kumpulkan poin dari setiap transaksi Egafood dan tukarkan hadiah menarik.`
- [ ] **Full description** (maks 4000 karakter) menjelaskan fitur Ega Vaganza secara jelas

### B. App Content (Wajib Diisi di Play Console)
- [ ] **Privacy Policy**: `https://admin.egafood.tech/privasi`
- [ ] **App Access** (wajib karena butuh login):
  - Pilih *All or some functionality is restricted*
  - Berikan **1 akun member demo aktif** (Nomor HP + Kata Sandi) agar tim Google Play bisa login & meninjau seluruh layar
- [ ] **Ads**: *No, my app does not contain ads*
- [ ] **Content Rating (IARC)**: isi kuesioner (target *Semua Umur / 3+*)
- [ ] **Target Audience**: 18+ (pelanggan/mitra bisnis, bukan aplikasi anak-anak)
- [ ] **Data Safety Form**:
  - Data dikumpulkan: *Personal info* (Nama, Alamat, No HP, Email opsional), *Photos* (dokumen verifikasi akun pelanggan — opsional oleh user), *App activity / Device IDs*
  - Enkripsi transit: **Ya (HTTPS/TLS)**
  - Hapus akun tersedia: **Ya** — masukkan Delete Account URL: `https://admin.egafood.tech/hapus-akun`
  - Tidak dibagikan ke pihak ketiga untuk iklan
- [ ] **Financial / Loyalty / Government**: pilih tidak terkait layanan pemerintah/keuangan perbankan

### C. Jalur Rilis & Pengujian
- **Akun Google Play Organization (D-U-N-S)**: bisa langsung rilis ke **Internal Testing → Production** setelah review Google (~1–7 hari).
- **Akun Google Play Personal (baru)**: wajib **Closed Testing** minimal **12 tester opt-in selama 14 hari berturut-turut** sebelum tombol Production terbuka.
- Aktifkan **Play App Signing** (otomatis direkomendasikan Google Play saat upload `.aab` pertama).
