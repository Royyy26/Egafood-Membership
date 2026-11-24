# EGAFOOD MEMBERSHIP & REWARDS — PHASE 1 (BAGIAN B)
## Benchmark, User Journey, Flow Detail, Edge Case, Dependency Map, dan Kesimpulan Phase 1

**Melengkapi:** [01-analisis-tahap-1-egafood-membership.md](01-analisis-tahap-1-egafood-membership.md) (Bagian A)
**Indeks deliverables:** [00-phase-1-index.md](00-phase-1-index.md)
**Tanggal:** 23 November 2026 · **Status:** DRAFT, menunggu persetujuan Product Owner

Label, ID (G-, TD-, OBD-, R-), dan konvensi mengikuti Bagian A §0.1. Penomoran dilanjutkan: temuan baru **G-33 dst.**, keputusan teknis **TD-23 dst.**, keputusan bisnis **OBD-27 dst.** Kasus tepi memakai prefix **EC-**.

---

## B1. BENCHMARK ANALYSIS — CAPTAIN BARBERSHOP

### B1.1 Ruang lingkup dan aturan analisis

- Sumber: 7 screenshot aplikasi Android Captain Barbershop (Home, Reward → Redeem → Merchandise, Reward → Redeem → Riwayat, Product, Reward → Riwayat Poin, Profile, Store).
- Hanya yang **terlihat di screenshot** yang dicatat sebagai fakta benchmark. Fitur yang tidak terlihat ditandai **"Tidak terlihat → dirancang dari PRD"**. Tidak ada asumsi bahwa benchmark memiliki fitur tersebut.
- Tujuannya mempelajari **pola pengalaman**, bukan identitas visual. Logo, nama, palet hitam-emas, ornamen art-deco, ilustrasi kartu, maskot, dan copy Captain **tidak diadopsi**.
- Analisis visual detail ini menjadi input Phase 2. Di Phase 1, fokusnya pada **implikasi kebutuhan produk**.

### B1.2 Analisis per layar

#### (1) Home

| Elemen terlihat | Pengamatan | Implikasi untuk Egafood |
|---|---|---|
| Header: sapaan nama + emoji, tagline "… since 21 December 2024", ikon profil kanan atas | Identitas personal dan "member sejak" memberi rasa status. Profil diakses dari header, bukan dari tab. | **Adapt:** sapaan + "Member sejak {tanggal}". Profil tetap di tab sesuai PRD 18.3 (OBD-27). |
| Kartu besar berbingkai berisi: label tier ("Reguler Member · Lifetime"), ilustrasi kartu fisik bernomor dan bernama | Kartu member jadi "hero" layar dan simbol status. | **Adapt:** kartu member Egafood/Maizenaku dengan Membership ID, kategori (Distributor/Agen/Customer), dan status verifikasi. Visual milik sendiri. |
| **Dua mata uang poin**: "Elite Point" (71.000 / 80.000 untuk naik tier, progress bar, pesan status tier) dan "Captain Poin" (13.300, bisa ditukar, tombol "Redeem Poin") | Benchmark memisahkan **poin status/tier** dan **poin yang bisa ditukar**. | PRD MVP hanya punya satu jenis poin. Tier ada di Phase 3. **Usulan TD-23:** dimensi `point_type` disiapkan di ledger sejak awal agar tier tidak perlu migrasi besar. MVP hanya memakai `REWARD`. |
| Progress bar menuju target | Memberi tujuan berikutnya yang konkret. | **Adopt pola:** PRD 5.1 butir 11 "Reward Progress": "butuh X poin lagi untuk {reward}". |
| Kartu "Review Pelayanan" (outlet, tanggal, nama kapster, tombol "Beri Ulasan") dalam carousel | Spesifik bisnis jasa. | **Tidak diadopsi** (tidak ada di PRD). |
| Grid "Feature & Utilities" (AI Hair Styling, Hair Profile, Voucher) | Fitur spesifik benchmark. | **Tidak diadopsi**, kecuali pola "pintasan fitur" yang sejalan dengan Quick Actions PRD 5.3. |
| Carousel "Info Berita & Promosi" dengan indikator titik | Banner promosi standar. | **Adopt:** PRD 5.1 butir 13 (MVP: banner statis, G-26). |
| Carousel layanan "Apa yang Bisa Kami Lakukan?" + "Lihat Semua" | Etalase layanan. | Analog "Produk Maizenaku" **tidak ada di PRD**, jadi dicatat sebagai ide Phase 2/3, bukan MVP. |
| Bottom nav 5 item: Home, Reward, **Scan** (tombol tengah menonjol), Product, Store. Item aktif diberi warna aksen dan indikator segitiga | Aksi utama benchmark adalah scan di outlet. | Egafood MVP **tidak punya aksi scan** (Scan-to-Earn ada di Phase 3). Tombol tengah tanpa fungsi adalah anti-pattern. Ikuti nav PRD: Home, Transaksi, Reward, Notifikasi, Profil (OBD-27). |

**Hierarki visual Home benchmark:** identitas → status tier → poin → aksi (redeem) → engagement (review) → utilitas → promosi → layanan. Untuk Egafood, urutan yang diusulkan (berbasis PRD 5.1 dan kebutuhan transparansi): identitas → **saldo poin (Available, Pending, Expiring)** → **kartu aksi wajib jika verifikasi/mapping belum selesai** → quick actions → reward progress → featured rewards → promosi → transaksi terbaru → notifikasi terbaru.

#### (2) Reward → Redeem → Merchandise

| Terlihat | Pengamatan | Implikasi |
|---|---|---|
| Segmented control atas: "Voucher · Redeem · Riwayat Poin" (pill, aktif diisi warna aksen) | Tiga konteks reward dalam satu tab. | **Adapt:** tab Reward berisi Katalog dan Riwayat Penukaran. Riwayat Poin menurut PRD ada di Transaksi atau Home (PRD 10.6). Penempatannya diputuskan di IA Phase 2. |
| Sub-tab bergaris bawah: "Merchandise · Riwayat" | Navigasi dua tingkat (pill + underline) di layar yang sama. | Dua tingkat tab menambah beban kognitif. **Adapt dengan penyederhanaan:** satu tingkat tab + filter kategori (chip) sesuai 7 kategori PRD 10.7. |
| Banner "Poin kurang? Kamu bisa beli disini" + tombol "Beli" | Mendorong pembelian (produk atau poin, konteks tidak jelas dari screenshot). | **Tidak diadopsi.** Menjual poin tidak ada di PRD dan punya implikasi finansial/regulasi. Ide yang lebih relevan: tautan "Cara mendapatkan poin" (edukasi bahwa poin berasal dari pembelian Maizenaku). |
| Grid 2 kolom: foto produk, nama, "XXX.XXX Points" warna aksen | Katalog visual dan mudah dipindai. | **Adopt pola** grid 2 kolom. Tambahan berdasarkan PRD 10.7 yang **tidak terlihat** di benchmark: indikator stok, status "poin cukup/kurang", label kategori, periode reward. |
| Tidak terlihat: filter "bisa ditukar", sort, pencarian, detail reward | — | Dirancang dari PRD 10.8. |

#### (3) Reward → Redeem → Riwayat (kosong)

| Terlihat | Pengamatan | Implikasi |
|---|---|---|
| Teks tunggal di tengah: "Tidak ada riwayat redeem merchandise." | Empty state minimal: tanpa ilustrasi, tanpa penjelasan, tanpa CTA. | **Perbaiki:** empty state berisi penjelasan singkat + CTA "Lihat katalog reward". PRD 18.6 mewajibkan Empty States. |

#### (4) Product

| Terlihat | Pengamatan | Implikasi |
|---|---|---|
| Kolom pencarian, chip kategori, grid 2 kolom berisi foto, nama, harga Rp | Katalog produk jualan. | Tidak ada di PRD MVP. Katalog informasi produk Maizenaku (tanpa transaksi) dicatat sebagai **ide Phase 2/3** dan memerlukan keputusan marketing. |

#### (5) Reward → Riwayat Poin

| Terlihat | Pengamatan | Implikasi untuk Egafood |
|---|---|---|
| Banner info: penjelasan jenis poin + tautan "Pelajari Lebih Lanjut" | Edukasi kontekstual di tempat yang tepat. | **Adopt:** banner "Bagaimana poin dihitung?" (10%, produk eligible, Pending → Available). |
| Kartu per transaksi: waktu & tanggal, **sumber** (nama outlet), "Total … Point" (**saldo setelah transaksi**), "ID: #…", baris "… diperoleh +X" (hijau), baris "Poin digunakan −Y" (merah) | Setiap kartu menggabungkan perolehan dan penggunaan. Saldo berjalan ditampilkan. | **Adopt:** saldo berjalan (= `bucket_balance_after` di ledger, TD-08), sumber transaksi (= nama perusahaan + No DO), warna semantik +/−. **Ubah:** satu entri ledger = satu baris. Perolehan dan penggunaan tidak digabung dalam satu kartu. |
| Entri "Birthday Point" dengan **"ID: #null"** | Nilai teknis `null` bocor ke UI. | **Pelajaran QA:** entri non-transaksi (bonus, adjustment) wajib punya label referensi yang manusiawi, misalnya "Bonus · Admin" atau "Koreksi · Alasan: …". |
| Entri "No Change 0" dengan "Poin digunakan −70.000" | Label membingungkan: ada pemakaian, tetapi tertulis "No Change". | **Pelajaran:** label jenis entri harus mengikuti `entry_type` ledger (Perolehan, Penukaran, Bonus, Koreksi, Pembatalan, Kedaluwarsa). |
| Tiga entri dengan **timestamp identik** (30 Dec 2025 19:01) tampil dengan urutan saldo 50.000 → 36.000 → 43.000 | Urutan tidak deterministik untuk waktu yang sama, sehingga saldo berjalan tampak melompat. | **Pelajaran:** urutkan berdasarkan `(created_at DESC, id DESC)` agar deterministik. |
| Dari entri yang terlihat: saldo 0 setelah 05 Sep 2026, lalu +7.000 pada 01 Nov 2026, tetapi saldo tertulis 13.300 | Pengguna **tidak dapat merekonsiliasi** saldo dari riwayat yang ditampilkan. (Penyebab di sistem benchmark tidak diketahui dan tidak diasumsikan.) | **Prinsip wajib Egafood:** setiap perubahan saldo muncul di riwayat. Σ riwayat = saldo (PRD 6.5, rekonsiliasi harian di Bagian A §6.3). |

#### (6) Profile

| Terlihat | Pengamatan | Implikasi |
|---|---|---|
| Header "Profile" dengan tombol kembali (layar push, bukan tab) | Konsisten dengan ikon profil di header Home. | Lihat OBD-27. |
| Avatar (placeholder kosong), nama, "since …", saldo poin, medali tier | Ringkasan identitas dan status. | **Adapt:** nama, Membership ID, kategori, status verifikasi, QR Membership (PRD 10.4). |
| Kartu poin + tombol biru "Tambah Member Lainnya" | Tombol biru **keluar dari palet** (hitam-emas). Fungsinya tidak jelas dari screenshot. | **Pelajaran:** semua warna aksi berasal dari token design system. Fitur "tambah member" tidak diasumsikan dan tidak ada di PRD. |
| Menu: Detail Profile, **Riwayat Transaksi (2×)**, **Syarat & Ketentuan (2×)**, Tentang, Ubah Kata Sandi, **Hapus Akun**, Customer Care, Logout, versi aplikasi | Ada **duplikasi item menu**. Fitur Hapus Akun dan nomor versi tersedia. | **Adopt:** Hapus/Nonaktifkan Akun (kebijakan Google Play mewajibkan penghapusan akun dari dalam aplikasi untuk aplikasi yang mengizinkan pembuatan akun; G-34), nomor versi (membantu support), Customer Care. **Pelajaran QA:** checklist anti-duplikasi menu. |

#### (7) Store

| Terlihat | Pengamatan | Implikasi |
|---|---|---|
| Peta + lokasi user, "Radius 3 km dari lokasimu", kartu outlet terdekat, pencarian, daftar per kota | Store locator berbasis lokasi. | Tidak ada di PRD. Analog Egafood ("cari distributor/agen terdekat") butuh data lokasi mitra, consent lokasi, dan keputusan bisnis. **Ide Phase 3**, tidak di MVP. |

### B1.3 Analisis visual (input Phase 2, tidak untuk disalin)

| Aspek | Benchmark | Penilaian | Arah untuk Egafood (dirinci di Phase 2) |
|---|---|---|---|
| Layout | Satu kolom, section bertumpuk, carousel horizontal untuk konten sekunder | Mudah dipindai, tetapi Home sangat panjang (8+ section) | Home lebih ringkas, prioritas pada poin dan status |
| Komposisi warna | Gelap (hampir hitam) + aksen emas untuk judul section, border, harga poin, CTA | Konsisten dan "premium", tetapi kontras teks abu di latar gelap rendah. Ada 1 tombol biru yang melanggar palet | Palet berbasis brand Egafood (lihat B1.5). Kontras minimal WCAG AA |
| Tipografi | Sans-serif geometris, judul section berwarna aksen, angka poin besar dan tebal | Angka sebagai hero efektif | Pertahankan prinsip "angka poin = hero". Font ditentukan di Phase 2 |
| Spacing | Padding kartu lega, jarak antar section konsisten | Baik | Grid 4/8 pt |
| Card design | Hampir **semua** elemen dibungkus kartu berborder emas 1px, sudut membulat | Bahasa visual konsisten, tetapi kartu berlebihan (yang PRD minta dihindari) | Kartu hanya untuk objek yang bisa ditindaklanjuti (reward, transaksi). Section pakai whitespace |
| Iconography | Outline icon di nav. Ilustrasi emas di grid fitur | Ilustrasi dekoratif menambah berat visual | Satu keluarga ikon, tanpa ilustrasi dekoratif yang tidak fungsional |
| Navigasi | Bottom nav 5 + tombol tengah, indikator aktif warna + segitiga | Jelas | Nav PRD (OBD-27), indikator aktif sederhana |
| Button | Primary: kapsul berisi warna aksen. Segmented pill | Hierarki tombol jelas | Primary/secondary/tertiary dari token |
| Visual hierarchy | Kartu member dan angka poin dominan | Kuat | Pertahankan prinsip |
| Background | Pola ornamen di seluruh latar | Menambah noise dan menurunkan keterbacaan | Latar polos |

### B1.4 Elemen yang TIDAK terlihat di benchmark (dirancang dari PRD)

Onboarding · Login/Register/OTP · Reward Detail · Konfirmasi penukaran · Status/pelacakan redemption · Notification Center · Detail transaksi · Riwayat transaksi (menu ada, isinya tidak terlihat) · Status Pending vs Available · Customer ID Mapping · Loading state/skeleton · Error state · Success feedback · Pengaturan · Voucher (tab ada, isinya tidak terlihat) · Scan (tombol ada, layarnya tidak terlihat).

### B1.5 Identitas Egafood (dari logo yang dilampirkan)

Logo: bentuk lencana bergelombang (seperti daun/bendera) dengan outline hijau bergradasi (hijau muda kekuningan ke hijau), isi krem/putih, wordmark **"egafood"** berwarna merah tua, dengan elemen daun hijau dan aksen merah di huruf awal.

Sampel warna dari file logo 128×128 px (**perkiraan, bukan nilai resmi**):

| Peran | Perkiraan HEX dari sampel | Catatan |
|---|---|---|
| Merah tua (wordmark) | ±#780A0A | Kandidat warna brand primer/aksen |
| Hijau tua | ±#0A5A1E | Kandidat teks/aksen gelap |
| Hijau daun | ±#64A032 – #78AA32 | Kandidat primer "segar" |
| Hijau muda kekuningan | ±#B4D232 | Kandidat aksen/sorotan |
| Krem | ±#F0FADC | Kandidat latar lembut |

> **Belum boleh dipakai sebagai token final.** Gambar beresolusi rendah dan terkompresi (webp), sehingga warna bergeser. Phase 2 membutuhkan brand guideline resmi (HEX/CMYK, font, logo vektor, aturan clear space) serta **aset dan warna kemasan Maizenaku**, yang belum diterima.

**Konsekuensi arah desain (hipotesis untuk Phase 2):** benchmark memakai tema gelap-mewah. Egafood adalah brand pangan dengan logo hijau-merah di atas latar terang, sehingga arah yang lebih sesuai adalah **tema terang, bersih, dan segar**, dengan "premium" dicapai lewat restraint (sedikit warna, tipografi kuat, whitespace), bukan lewat warna gelap dan ornamen. Keputusan final diambil di Phase 2.

### B1.6 Ringkasan Adopt / Adapt / Avoid

| Adopt (pola) | Adapt (diubah) | Avoid |
|---|---|---|
| Angka poin sebagai hero · Progress menuju reward · Grid reward 2 kolom · Banner edukasi poin · Saldo berjalan di riwayat · Warna semantik +/− · Hapus akun in-app · Nomor versi | Kartu member (identitas sendiri) · Sapaan + member sejak · Tab reward (satu tingkat + chip) · Profil (tetap tab) · Riwayat poin (1 entri = 1 baris) | Menjual poin · Tombol tengah tanpa fungsi · Kartu berlebihan · Latar ornamen · Warna di luar palet · Label teknis (`#null`) · Menu duplikat · Urutan tidak deterministik · Riwayat yang tidak bisa direkonsiliasi · Empty state tanpa arahan |

---

## B2. USER JOURNEY

### B2.1 Persona

| Persona | Profil | Tujuan | Kekhawatiran |
|---|---|---|---|
| **Distributor** (pemilik/PIC perusahaan distribusi) | Pembelian besar dan rutin, termin kredit, beberapa staf | Reward bernilai tinggi, laporan pembelian | Poin akurat sesuai DO; transparansi Pending |
| **Agen** (pemilik toko grosir) | Pembelian menengah, HP Android menengah | Reward praktis, mudah dipakai | Proses daftar rumit; tidak tahu Customer ID |
| **Customer** (toko/konsumen akhir yang membeli langsung) | Pembelian kecil–menengah | Reward kecil yang cepat tercapai | Tidak mendapat poin jika membeli via distributor (G-17) |
| **Membership Admin** | Internal Egafood | Verifikasi cepat dan aman | Antrean manual menumpuk (R-10) |
| **Finance** | Internal | Poin sesuai nilai yang sah, liabilitas terkontrol | Poin dari DO batal/retur |
| **Reward Admin** | Internal | Proses redemption tertib | Stok dan pengiriman |
| **Super Admin / IT** | Internal | Integrasi stabil | Token putus, sync gagal diam-diam |

### B2.2 Journey Member (Distributor/Agen/Customer)

| Tahap | Aksi member | Touchpoint | Respons sistem | Pain point potensial | Peluang desain |
|---|---|---|---|---|---|
| 1. Awareness | Diberi tahu sales/flyer/kemasan | Offline, Play Store | — | Tidak paham manfaat | Materi "Beli Maizenaku, dapat poin 10%*" + QR unduh |
| 2. Install & Onboarding | Membuka aplikasi | Splash, Onboarding | 3 slide manfaat | Onboarding panjang | Bisa di-skip, maksimal 3 slide |
| 3. Registrasi | Nomor HP → OTP → kategori → profil → T&C | Auth flow | Akun `REGISTERED` | OTP tidak masuk | Resend dengan cooldown, fallback channel (OBD-20) |
| 4. Hubungkan Customer ID | "Cari dengan nomor HP saya" atau input No. Pelanggan | Mapping flow | Auto-link bila HP cocok, atau masuk antrean verifikasi | **Tidak tahu Customer ID** | Opsi pencarian via HP (TD-24) + panduan letak No. Pelanggan di dokumen (perlu konfirmasi template, B9.2) |
| 5. Menunggu verifikasi | Melihat status | Home (kartu aksi), notifikasi | Admin approve/reject | Tidak tahu harus menunggu berapa lama | Tampilkan SLA verifikasi (OBD-36) |
| 6. Transaksi pertama | Membeli Maizenaku (offline, via sales Egafood) | Accurate (DO) | Sync, poin **Pending** + notifikasi "Transaksi tersinkron" | Poin tidak langsung muncul karena jeda sync | Ekspektasi jelas: "Poin muncul ±X menit/jam setelah DO dibuat" |
| 7. Pending → Available | Menunggu | Detail transaksi (timeline) | Validasi final (OBD-04) lalu notifikasi "Poin tersedia" | **"Kenapa masih pending?"** | Timeline per DO: DO ✓ → Faktur ✓ → Lunas ⏳ |
| 8. Eksplorasi reward | Melihat katalog | Tab Reward | Indikator "poin cukup" | Target terasa jauh | Reward progress + rentang reward kecil–besar |
| 9. Penukaran | Pilih → konfirmasi → alamat | Redemption flow | Poin terpotong, status `REQUESTED` | Takut poin hilang jika ditolak | Copy jelas: "Poin dikembalikan jika ditolak" |
| 10. Pemenuhan | Menunggu proses → kirim → terima | Riwayat penukaran, notifikasi | Status + resi | Tidak tahu posisi barang | Tracker status + nomor resi |
| 11. Retensi | Belanja lagi, cek promo | Home, notifikasi | Promo (banner MVP, campaign Phase 2), pengingat kedaluwarsa | Lupa aplikasi | Notifikasi bernilai (poin masuk, poin akan expired), tanpa spam |
| 12. Koreksi | DO berubah/batal/retur | Riwayat poin | Entri koreksi + alasan | Merasa dirugikan | Setiap koreksi menampilkan No DO/retur dan alasan |

### B2.3 Journey Internal (ringkas)

| Peran | Alur utama | Momen kritis |
|---|---|---|
| Super Admin | Hubungkan Accurate → Refresh DB → Aktifkan DB → Konfigurasi program & produk eligible → Pantau sync | DB aktif sebelum produk eligible dikonfigurasi (EC-X10, TD-25) |
| Membership Admin | Antrean verifikasi member & mapping → bandingkan data registrasi vs Accurate → approve/reject | Konflik klaim Customer ID (EC-C8) |
| Finance | Pantau DO, pending, needs review (retur tanpa referensi) → approve adjustment → laporan liabilitas | Reversal melebihi saldo (OBD-13) |
| Reward Admin | Antrean redemption → approve → proses → input resi → selesai | Stok habis / pengiriman gagal (EC-RD8) |
| Management | Dashboard consolidated/per perusahaan | Definisi metrik (G-29) |

---

## B3. MEMBERSHIP REGISTRATION FLOW (detail)

### B3.1 Alur

```mermaid
flowchart TD
    S[Splash] --> O{Pertama kali?}
    O -- Ya --> OB[Onboarding 3 slide / Skip]
    O -- Tidak --> L
    OB --> L[Masuk / Daftar: input No HP]
    L --> N[Normalisasi E.164 + validasi format]
    N --> E{HP sudah terdaftar?}
    E -- Ya --> LOGIN[Alur Login: OTP / PIN]
    E -- Tidak --> OTP1[Kirim OTP purpose=REGISTER]
    OTP1 --> V{OTP valid?}
    V -- Salah ≤ batas --> OTP1b[Ulangi input]
    V -- Melebihi batas --> LOCK[Kunci sementara + pesan]
    V -- Valid --> CAT[Pilih kategori: Distributor / Agen / Customer]
    CAT --> PRF[Form profil dinamis per kategori - PRD 4.2]
    PRF --> TNC[Setujui T&C + Privacy - simpan versi & waktu]
    TNC --> ACC[Buat user + membership<br/>Membership ID unik<br/>status REGISTERED]
    ACC --> MAP{Hubungkan Customer ID sekarang?}
    MAP -- Ya --> MF[Customer ID Mapping Flow - B4]
    MAP -- Lewati --> HOME[Home dengan kartu aksi<br/>'Hubungkan akun pelanggan Anda']
    MF --> HOME
```

### B3.2 Aturan & validasi

| Aspek | Aturan (usulan, nilai final dikonfirmasi) |
|---|---|
| Nomor HP | Wajib, dinormalisasi ke `+62…`, unik di antara akun yang tidak dianonimkan |
| OTP | 6 digit, berlaku 5 menit, maks 5 percobaan per kode, resend cooldown 60 detik, maks 5 OTP/jam/nomor, rate limit per IP & device (R-14) |
| Kategori | Wajib dipilih. Final ditentukan admin (G-18) |
| Field per kategori | Sesuai PRD 4.2. "Customer ID Accurate" **tidak wajib saat registrasi** (bisa dilewati, TD-24). "Distributor terkait" untuk Agen dipilih dari daftar member Distributor terverifikasi atau diisi teks bebas untuk direview admin |
| Consent | Versi T&C dan Privacy yang disetujui disimpan (audit, UU PDP) |
| Membership ID | Dibuat sistem, unik, tidak mengandung data pribadi. Format = OBD-37 (contoh: `EGF-` + 8 karakter acak tanpa huruf ambigu) |
| Status awal | `REGISTERED`. Menjadi `PENDING_VERIFICATION` saat mapping diajukan atau data diserahkan. `VERIFIED` oleh admin atau aturan otomatis (OBD-25) |
| Akun dibuat admin | Status `INVITED`, aktivasi via OTP ke nomor tersebut (G-27) |
| Login berikutnya | OTP untuk perangkat baru. PIN/biometrik untuk login harian (OBD-21) |
| Pemulihan | Ganti HP: verifikasi identitas oleh admin (karena HP adalah identitas utama), bukan self-service penuh |
| Hapus akun | Tersedia in-app (G-34), konfirmasi ganda, peringatan poin hangus (OBD-38) |

### B3.3 Kapan akun menjadi `VERIFIED`?

PRD 4.4 membedakan status akun dari status mapping (G-05). Usulan:
- **Auto-verified** jika minimal satu mapping `LINKED` lewat jalur otomatis (HP cocok) **dan** OBD-25 mengizinkan auto-verifikasi.
- **Manual** oleh Membership Admin untuk kasus lainnya.
- Poin **Available** mensyaratkan akun `VERIFIED` + mapping `LINKED` + validasi transaksi final (Bagian A, G-05).

---

## B4. CUSTOMER ID MAPPING FLOW (detail)

### B4.1 Dua jalur pencarian (TD-24)

| Jalur | Cara | Keamanan |
|---|---|---|
| **A. Cari dengan nomor HP saya** (direkomendasikan sebagai default) | Sistem mencari `accurate_customers` di semua DB aktif yang `mobile_phone_e164` atau `whatsapp_no_e164` sama dengan **HP yang sudah lolos OTP** | Kepemilikan terbukti oleh OTP. Hasil ditampilkan ter-mask, dan user memilih yang benar |
| **B. Masukkan No. Pelanggan** (sesuai PRD 8.2) | Input `customer_no` (+ pilih perusahaan jika ditemukan di >1 DB) | Kepemilikan **belum** terbukti. Auto-link hanya jika HP cocok, selain itu verifikasi manual |
| **C. Ajukan manual** | Upload foto DO/faktur + data toko | Selalu verifikasi manual |

### B4.2 Alur

```mermaid
flowchart TD
    A[Member VERIFIED-OTP membuka 'Hubungkan Akun Pelanggan'] --> B{Pilih jalur}
    B -- A: via HP --> C[Cari customer di semua DB aktif<br/>berdasarkan HP terverifikasi]
    B -- B: No Pelanggan --> D[Input No Pelanggan]
    D --> D1{Ditemukan di berapa DB aktif?}
    D1 -- 0 --> NF[Tidak ditemukan → tawarkan Jalur C]
    D1 -- >1 --> D2[Pilih perusahaan<br/>nama customer di-mask]
    D1 -- 1 --> G
    D2 --> G
    C --> C1{Hasil?}
    C1 -- 0 --> NF
    C1 -- ≥1 --> C2[Tampilkan daftar ter-mask<br/>perusahaan + nama ter-mask + No Pelanggan<br/>member mencentang yang miliknya]
    C2 --> G
    G[Kandidat: DB + customer internal id] --> H{Guard checks}
    H --> H1{DB aktif? customer tidak excluded?}
    H1 -- Tidak --> REJ1[Tolak dengan pesan umum]
    H1 -- Ya --> H2{Sudah ada mapping aktif<br/>milik akun lain?}
    H2 -- Ya --> CONF[Mapping PENDING flag CONFLICT<br/>→ antrean admin, pemilik lama tidak terganggu]
    H2 -- Tidak --> H3{HP terverifikasi == HP customer Accurate<br/>DAN HP tsb tidak dipakai banyak customer?}
    H3 -- Ya --> LINK[LINKED auto<br/>match_method=AUTO_PHONE]
    H3 -- Tidak --> PEND[PENDING_VERIFICATION<br/>→ antrean admin]
    PEND --> ADM{Admin review<br/>side-by-side data}
    ADM -- Approve --> LINK2[LINKED<br/>match_method=MANUAL]
    ADM -- Reject --> RJ[REJECTED + alasan]
    LINK --> CL[Claim Unclaimed accruals<br/>customer tsb dalam claim window]
    LINK2 --> CL
    CL --> NTF[Notifikasi + rekap poin yang diklaim]
    NF --> MAN[Jalur C: upload bukti → PENDING manual]
```

### B4.3 Aturan penting

1. **Tidak ada pencocokan berbasis nama**, baik untuk auto-link maupun untuk saran (PRD 8.1).
2. **Guard nomor HP bersama (TD-26):** jika satu nomor HP tercatat di lebih dari N customer Accurate (misalnya nomor salesman atau admin kantor yang diisikan ke banyak customer), nomor itu **tidak boleh** dipakai untuk auto-link. Mapping masuk antrean manual. N dikonfigurasi (default 3). Dasar: R-10 dan EC-C6.
3. **Masking:** sebelum LINKED, nama customer ditampilkan sebagian ("Toko M\*\*\*ur"), alamat tidak ditampilkan, dan No. Pelanggan hanya ditampilkan jika user sendiri yang mengetiknya.
4. **Anti-enumerasi:** endpoint pencarian dibatasi (misalnya 10 percobaan/jam/akun), dan respons "tidak ditemukan" dibuat seragam.
5. **Satu customer record = satu mapping aktif** (partial unique index, Bagian A §6.2). Override hanya oleh Super Admin dengan alasan dan audit.
6. **Multi-mapping lintas DB** diperbolehkan. Setiap mapping diverifikasi sendiri (PRD 8.3, Rule 28).
7. **Periode berlaku mapping (TD-27):** mapping menyimpan `linked_at` dan `unlinked_at`. Penerima poin sebuah DO ditentukan oleh mapping yang aktif pada **tanggal DO** (untuk DO baru) atau melalui klaim unclaimed (untuk DO sebelum link). Ini menangani perpindahan kepemilikan toko (EC-C11, OBD-28).
8. **Unmapping** (PRD 11.3): maker-checker, alasan wajib. Accrual yang **belum Available** dikembalikan ke status UNCLAIMED. Accrual yang sudah Available **tidak** dipindahkan otomatis (perlu keputusan admin, OBD-28).

### B4.4 Tampilan admin untuk verifikasi manual

Panel side-by-side: **data registrasi** (nama, HP, alamat, kategori, bukti upload) vs **data Accurate** (perusahaan/DB, No. Pelanggan, nama, HP, WA, email, kategori Accurate, alamat, status suspended, 5 DO terakhir, total DO), plus indikator: HP cocok/tidak, apakah HP dipakai banyak customer, apakah customer sudah diklaim akun lain, dan apakah customer termasuk excluded.

---

## B5. MULTI-DATABASE SYNCHRONIZATION FLOW (detail)

### B5.1 Onboarding database baru

```mermaid
flowchart LR
    A[Refresh DB list<br/>db-list.do] --> B[DB baru: DISCOVERED<br/>integration INACTIVE]
    B --> C[Super Admin: Activate]
    C --> D[open-db.do → host+session]
    D --> E[Initial sync: customers, items]
    E --> F{Program & produk eligible<br/>untuk DB ini sudah dikonfigurasi?}
    F -- Belum --> G[DO disinkronkan tetapi<br/>point processing = PAUSED<br/>banner peringatan di admin]
    F -- Sudah --> H[Backfill DO sejak backfill_from_date<br/>lalu point processing ON]
    G -->|konfigurasi selesai| H
```

**TD-25:** point processing per DB tidak berjalan sebelum produk eligible DB tersebut dikonfigurasi. Kalau dibiarkan, semua DO akan dihitung 0 poin lalu harus di-reprocess. Reprocess tetap aman karena target-state, tetapi akan memicu notifikasi membingungkan.

### B5.2 Siklus sync satu entitas di satu database

```mermaid
sequenceDiagram
    participant SCH as Scheduler
    participant Q as Job Queue (Postgres)
    participant W as Worker
    participant RL as Rate Limiter (per akun)
    participant AOL as Accurate (host DB)
    participant DB as Membership DB

    SCH->>Q: enqueue sync(db=X, entity=DO) [unique key: db+entity]
    Q->>W: ambil job
    W->>DB: baca cursor watermark(X, DO)
    W->>RL: acquire
    W->>AOL: db-check-session (refresh/open-db bila perlu)
    loop halaman p = 1..n
        W->>RL: acquire
        W->>AOL: delivery-order/list.do<br/>filter.lastUpdate ≥ watermark − overlap<br/>sp.sort lastUpdate asc, sp.page p
        AOL-->>W: daftar id + lastUpdate
        loop setiap id
            W->>RL: acquire
            W->>AOL: delivery-order/detail.do?id
            AOL-->>W: payload
            W->>DB: TX: raw doc (hash) → jika berubah: revisi + baris → enqueue points.process_accrual
        end
    end
    W->>DB: TX: maju watermark = max(lastUpdate terproses), tutup sync_run (statistik)
    Note over W,DB: Error per record → sync_record_errors, lanjut record berikutnya.<br/>Error fatal (auth/session/host) → job gagal, retry backoff, DB lain tidak terpengaruh.
```

### B5.3 Global sync & isolasi

- **Sync All Active Databases** = fan-out menjadi N job `(db, entity)` independen. Status per DB terlihat di admin. Tidak ada "satu job global" yang bisa gagal total.
- **Job uniqueness:** maksimal satu job aktif per `(db, entity)`. Klik manual saat job sedang berjalan menghasilkan pesan "sedang berjalan" (EC-P3).
- **Urutan antar entitas per DB:** customers → items → DO → invoices → returns. Ketergantungannya lunak: DO yang menunjuk customer yang belum tersinkron akan memicu fetch customer tersebut on-demand.
- **Rekonsiliasi harian** (deteksi hapus, Bagian A §4.9) dan **rekonsiliasi saldo** (Σ ledger = balance) berjalan terpisah.
- **Webhook (Phase 2)** hanya memicu job sync untuk ID tertentu, tidak menggantikan polling.

### B5.4 Status yang dipantau per database (PRD 7.9, 12.2)

`connection_status` (CONNECTED/AUTH_ERROR/SESSION_ERROR/LICENSE_EXPIRED/DISCOVERY_MISSING) · `integration_status` (ACTIVE/INACTIVE) · `processing_status` (ON/PAUSED) · last success/failed per entitas · lag watermark · jumlah customer/DO tersinkron · error terbuka.

---

## B6. DELIVERY ORDER PROCESSING FLOW (detail)

### B6.1 Urutan validasi (dieksekusi untuk setiap revisi DO)

| # | Pemeriksaan | Jika gagal | Kode hasil |
|---|---|---|---|
| V1 | DB sumber berstatus ACTIVE dan processing ON | Accrual ON_HOLD (tidak dihapus) | `DB_INACTIVE` |
| V2 | DO tidak terhapus di sumber | Target 0 | `DELETED_IN_SOURCE` |
| V3 | Status DO bukan `DRAFT`/`UNAPPROVED`/`REJECTED` dan approval bukan `REJECTED`/`DRAFT` (OBD-04) | Target 0 | `NOT_APPROVED` |
| V4 | `transDate` ≥ `program_effective_date` (G-06) dan program aktif pada tanggal tersebut | Target 0 | `OUT_OF_PROGRAM_PERIOD` |
| V5 | Customer tidak ada di Excluded Customers (G-16) | Target 0 | `EXCLUDED_CUSTOMER` |
| V6 | Mata uang IDR (G-32) | NEEDS_REVIEW | `NON_IDR` |
| V7 | Ada ≥1 baris dengan item eligible pada `(db, item_id)` di tanggal DO | Target 0 | `NO_ELIGIBLE_ITEM` |
| V8 | Field nilai lengkap (harga/qty terbaca) | NEEDS_REVIEW, tidak menebak | `INCOMPLETE_DATA` |
| V9 | Identifikasi customer: `(db, customer.id)` → mapping aktif pada `transDate` | Accrual UNCLAIMED | `UNCLAIMED` |
| V10 | Mapping berstatus `LINKED` (bukan SUSPENDED) | Accrual PENDING/ON_HOLD | `MAPPING_SUSPENDED` |

Hasil setiap pemeriksaan disimpan di accrual (`last_evaluation` JSONB) agar admin dan member (dalam bahasa manusia) tahu **mengapa** poin sebuah DO 0, pending, atau on hold.

### B6.2 Transisi aktivasi (Pending → Available)

Mengikuti OBD-04. Desain mendukung tiga mode per program (konfigurasi, bukan kode):

| Mode | Syarat Available | Sumber data |
|---|---|---|
| `INVOICE_ISSUED` | Semua baris eligible DO sudah tercakup faktur yang tidak dihapus/dibatalkan (status DO `INVOICED`, atau baris faktur mereferensikan DO) | `sales-invoice` (baris `deliveryOrderNumber`) |
| `INVOICE_PAID` | Seperti di atas **dan** semua faktur terkait lunas (`primeOwing` = 0 / `outstanding` = false, P-12) | `sales-invoice` |
| `MANUAL` | Approve batch oleh Finance | Admin |

Ditambah syarat member: akun `VERIFIED`, mapping `LINKED`, dan (opsional) masa tunggu X hari (OBD-13c).
DO dengan faktur **parsial** (`PARTIAL_INVOICED`) tetap Pending sampai lengkap di MVP (OBD-29).

### B6.3 Perubahan setelah aktivasi

Jika faktur terkait dihapus, dibatalkan, atau kembali belum lunas setelah poin Available, accrual dikembalikan ke PENDING lewat ledger `DEACTIVATION` (AVAILABLE −X, PENDING +X). Jika saldo Available tidak cukup, berlaku OBD-13 (point debt).

---

## B7. LOYALTY POINT CALCULATION FLOW (detail + contoh angka)

### B7.1 Algoritma (target-state, TD-07)

```
untuk accrual(DO d, program p):
  rule      = point_rule_version berlaku untuk (p, kategori member saat accrual dibuat*, d.transDate)
  eligible  = Σ eligible_line(d.revisi_terakhir)  − Σ nilai_retur_eligible(d)       (≥ 0)
  target    = (lolos V1..V8) ? floor(eligible × rule.pct) : 0
  posted    = Σ ledger(accrual) di bucket PENDING + AVAILABLE + (bagian yang sudah ditukar/expired)
  delta     = target − posted
  jika delta ≠ 0 → posting ledger (EARNING/ADJUSTMENT/REVERSAL) ke bucket sesuai state accrual
```
\*Kategori dan rule di-snapshot saat accrual pertama dibuat (TD-10). Jika `transDate` DO berubah, rule di-resolve ulang berdasarkan tanggal baru, dan perubahan itu tercatat sebagai alasan adjustment (EC-U5).

### B7.2 Contoh 1 — sesuai PRD 9.2

| Data | Nilai |
|---|---|
| DO-2026-00125, DB PT EGA MULTI CIPTA, customer CUST-00125 (Toko Makmur, LINKED) | |
| Maizenaku 100 gr × 1.000 pcs @ Rp10.000, tanpa diskon, tanpa pajak | |
| Eligible amount | Rp10.000.000 |
| Poin (10%) | **1.000.000** |

Siklus ledger (bucket per baris):

| # | Kejadian | entry_type | Bucket | Poin | Pending setelah | Available setelah |
|---|---|---|---|---|---|---|
| 1 | DO tersinkron | EARNING | PENDING | +1.000.000 | 1.000.000 | 0 |
| 2 | Syarat aktivasi terpenuhi | ACTIVATION | PENDING | −1.000.000 | 0 | 0 |
| 3 | (transaksi DB yang sama) | ACTIVATION | AVAILABLE | +1.000.000 | 0 | 1.000.000 |
| 4 | Tukar reward 850.000 | REDEMPTION | AVAILABLE | −850.000 | 0 | 150.000 |

### B7.3 Contoh 2 — DO campuran, diskon baris + diskon header

| Baris | Qty × Harga | Diskon baris | Neto baris | Eligible? |
|---|---|---|---|---|
| Maizenaku 100 gr | 500 × Rp10.000 = Rp5.000.000 | 5% = Rp250.000 | Rp4.750.000 | Ya |
| Produk X (non-eligible) | 100 × Rp20.000 = Rp2.000.000 | — | Rp2.000.000 | Tidak |
| **Diskon header** | | | **Rp300.000** | |

Alokasi diskon header ke baris eligible: 300.000 × 4.750.000 / 6.750.000 = **Rp211.111,11**
Eligible amount = 4.750.000 − 211.111,11 = **Rp4.538.888,89** → × 10% = 453.888,889 → floor = **453.888 poin**.

> **Pajak:** jika DO `inclusiveTax = true`, nilai pajak **tidak** dihitung dengan tarif hardcode. Sejak 2025 skema PPN memakai DPP nilai lain untuk barang non-mewah, sehingga tarif efektif tidak selalu sama dengan tarif nominal. Nilai pajak/DPP per baris diambil dari dokumen Accurate (P-01). Ini menjadi TD-28.

### B7.4 Contoh 3 — retur parsial (lanjutan contoh 2)

Retur 50 pcs Maizenaku dengan referensi DO tersebut.
Neto per unit setelah semua diskon = 4.538.888,89 / 500 = Rp9.077,78. Nilai retur eligible = 50 × 9.077,78 = **Rp453.888,89** (dinilai dengan harga neto asli DO, OBD-31).
Eligible baru = Rp4.085.000,00 → target = **408.500**. Delta = 408.500 − 453.888 = **−45.388 poin** (entri `ADJUSTMENT`, referensi No. Retur).

### B7.5 Contoh 4 — revisi DO setelah poin dipakai (konflik Rule 16, OBD-13 opsi a)

Lanjutan Contoh 1: Available = 150.000. DO direvisi menjadi 800 pcs, sehingga target = 800.000 dan delta = **−200.000**.

| # | entry_type | Bucket | Poin | Available setelah | Point debt setelah |
|---|---|---|---|---|---|
| 5 | ADJUSTMENT | AVAILABLE | −150.000 | 0 | 0 |
| 6 | DEBT_RECORDED | DEBT | +50.000 | 0 | 50.000 |
| 7 | (DO lain, +70.000 menjadi Available) ACTIVATION | AVAILABLE | +70.000 | 70.000 | 50.000 |
| 8 | DEBT_OFFSET | AVAILABLE | −50.000 | 20.000 | 0 |

Available tidak pernah negatif (Rule 16 terjaga). Kekurangan tercatat transparan dan tetap sesuai 9.6.
*Opsi ini hanya ilustrasi rekomendasi, belum keputusan.* Jenis entri `DEACTIVATION`, `DEBT_RECORDED`, dan `DEBT_OFFSET` adalah tambahan atas daftar ledger PRD 6.5. Semuanya sub-jenis Adjustment/Reversal yang dibuat eksplisit demi audit (TD-29).

### B7.6 Contoh 5 — Unclaimed lalu diklaim

DO 10 Okt 2026 untuk customer C (belum ter-mapping) menghasilkan accrual UNCLAIMED dengan potensi 120.000 poin (belum masuk ledger member mana pun, sehingga **tidak ada liabilitas atas nama member**). Member mendaftar dan LINKED pada 2 Des 2026, dengan claim window 90 hari (OBD-06). Karena 53 hari ≤ 90, accrual di-assign: `EARNING +120.000 PENDING`, lalu mengikuti aturan aktivasi normal.

### B7.7 Pembulatan & presisi

Perhitungan memakai `NUMERIC` (tanpa float). Floor dilakukan sekali di level DO (OBD-16). Delta selalu dihitung dari target floor, bukan dari selisih desimal, sehingga tidak ada drift.

---

## B8. REWARD REDEMPTION FLOW (detail)

```mermaid
sequenceDiagram
    actor M as Member
    participant API as Backend
    participant DB as Postgres
    actor RA as Reward Admin

    M->>API: GET /rewards/{id} (detail, stok, poin dibutuhkan)
    M->>API: POST /rewards/redeem + Idempotency-Key<br/>{reward_id, qty=1, alamat}
    API->>DB: BEGIN; lock point_balances(member) → lock reward
    API->>DB: validasi: akun VERIFIED, tidak SUSPENDED, reward aktif & periode & target kategori,<br/>harga poin = harga yang dikonfirmasi client, available ≥ poin, stok ≥ 1, point_debt = 0*
    alt gagal
        API-->>M: error spesifik (POINTS_INSUFFICIENT / OUT_OF_STOCK / PRICE_CHANGED / ...)
    else sukses
        API->>DB: redemptions(REQUESTED) + ledger REDEMPTION (−poin) + konsumsi lot FIFO<br/>+ stok −1 + outbox(notif); COMMIT
        API-->>M: Redemption ID + status REQUESTED
    end
    RA->>API: approve → process → ship(resi) → complete
    API->>DB: status history + outbox notif setiap transisi
    alt Ditolak (REQUESTED/APPROVED) atau dibatalkan member (REQUESTED)
        API->>DB: TX: status REJECTED/CANCELLED + ledger REDEMPTION_REVERSAL (+poin)<br/>+ pulihkan lot + stok +1 + alasan
    end
```

\*`point_debt = 0` sebagai syarat redeem merupakan bagian rekomendasi OBD-13.

| Status | Pemicu | Poin | Stok | Notifikasi |
|---|---|---|---|---|
| REQUESTED | Member konfirmasi | −poin | −1 | Reward Redeemed |
| APPROVED | Reward Admin | — | — | (opsional) |
| PROCESSING | Reward Admin | — | — | Reward Processing |
| SHIPPED | Input resi | — | — | Reward Shipped (+resi) |
| COMPLETED | Konfirmasi terima/admin | — | — | Reward Completed |
| REJECTED | Admin + alasan | +poin (refund) | +1 | Ditolak + alasan |
| CANCELLED | Member (hanya saat REQUESTED, OBD-19) | +poin | +1 | Dibatalkan |
| *DELIVERY_FAILED* (usulan, OBD-33) | Paket kembali | — | — | Kirim ulang / batal + refund |

Refund atas lot yang sudah lewat masa berlaku saat refund: OBD-32 (rekomendasi: lot baru dengan masa tenggang).

---

## B9. EDGE CASE ANALYSIS

Kolom **Mekanisme** merujuk desain di Bagian A/B. Setiap baris menjadi test case di Phase 7 (ID EC dipakai sebagai ID test).

### B9.1 Identifikasi customer

| ID | Skenario | Perilaku yang diharapkan | Mekanisme |
|---|---|---|---|
| EC-C1 | Dua customer Accurate di DB yang sama punya nama identik | Diperlakukan sebagai dua entitas berbeda | Kunci `(db, customer.id)`, nama tidak pernah dipakai (PRD 8.1) |
| EC-C2 | No. Pelanggan sama (mis. CUST-00125) ada di dua DB untuk entitas berbeda | Member wajib memilih perusahaan. Dua mapping terpisah | `NEEDS_DATABASE_CHOICE`, kunci menyertakan DB |
| EC-C3 | Entitas yang sama terdaftar di beberapa DB dengan nomor berbeda | Satu membership dengan beberapa mapping, masing-masing diverifikasi | Multi-mapping (PRD 8.3) |
| EC-C4 | No. Pelanggan diubah di Accurate setelah mapping | Mapping tetap valid. Tampilan memakai nomor baru | Mapping berdasarkan ID internal. `customer_no_snapshot` diperbarui saat sync |
| EC-C5 | **Customer pada DO diganti** (DO diedit ke customer lain) | Poin pindah: reversal di member lama, earning di member baru (atau UNCLAIMED), dalam satu transaksi DB | Owner accrual di-resolve per revisi. Ledger dua sisi (TD-30) |
| EC-C6 | HP di master customer ternyata milik salesman, dipakai di puluhan customer | Tidak boleh auto-link | Guard HP bersama (TD-26) |
| EC-C7 | Customer tanpa HP di Accurate | Verifikasi manual | Jalur B/C |
| EC-C8 | Pihak kedua mengklaim customer yang sudah LINKED ke akun lain | Pemilik lama tidak terganggu. Klaim baru masuk antrean konflik | Partial unique index + flag CONFLICT |
| EC-C9 | Kategori pilihan user berbeda dengan kategori Accurate | Admin menentukan. Persentase memakai kategori final saat accrual dibuat | G-18, TD-10 |
| EC-C10 | Customer `suspended` di Accurate | Alert dan review admin. Poin tidak otomatis dibatalkan | OBD-22 |
| EC-C11 | Toko berpindah tangan (pemilik baru, Customer ID sama) | DO sebelum pergantian milik pemilik lama, sesudahnya milik pemilik baru | Periode mapping (TD-27), OBD-28 |
| EC-C12 | Satu pemilik punya beberapa toko dengan Customer ID berbeda di DB sama | Satu membership, multi-mapping | Multi-mapping |
| EC-C13 | Customer dihapus atau digabung (merge) di Accurate | Mapping ditandai `deleted_in_source`. DO lama tetap milik mapping lama. Admin diberi tahu | Rekonsiliasi customer |

### B9.2 Transaksi lintas database

| ID | Skenario | Perilaku | Mekanisme |
|---|---|---|---|
| EC-X1 | Nomor DO sama di dua DB | Dua transaksi berbeda | `UNIQUE(db, do_id)` (Rule 26) |
| EC-X2 | DO antarperusahaan grup (intercompany) | 0 poin | Excluded Customers (G-16) |
| EC-X3 | Barang berpindah antar entitas grup lalu dijual ke customer | Hanya penjualan ke customer eksternal yang berpoin | EC-X2 + eligibility |
| EC-X4 | DB yang sama terhubung lewat dua akun Accurate | Satu record DB, satu jalur sync | `UNIQUE(accurate_db_id)` global (TD-19) |
| EC-X5 | DB dinonaktifkan lalu diaktifkan kembali | DO selama nonaktif diproses atau tidak sesuai pilihan admin saat reaktivasi | OBD-34, riwayat status integrasi |
| EC-X6 | **Database dibuat ulang/disalin di Accurate** (ID baru, isi sama) | Peringatan duplikasi sebelum aktivasi. DO dengan "sidik jari" sama tidak menghasilkan poin ganda tanpa review | Fingerprint `(do_number, transDate, customer_no, total)` lintas DB menghasilkan alert NEEDS_REVIEW (TD-31) |
| EC-X7 | Satu DB gagal sync berhari-hari | DB lain normal. Alert lag | Isolasi job (B5.3) |
| EC-X8 | Produk eligible dikonfigurasi di DB A tetapi tidak di DB B | DB B: processing PAUSED + peringatan | TD-25 |
| EC-X9 | Pengaturan pajak berbeda antar DB | Perhitungan per dokumen, bukan per DB | TD-28 |
| EC-X10 | DB baru muncul dari discovery | Tidak aktif otomatis | Aktivasi eksplisit (Bagian A §4.3) |
| EC-X11 | Akses akun layanan ke satu DB dicabut | DB itu `DISCOVERY_MISSING`/`AUTH_ERROR`, lainnya jalan | Status per DB |

### B9.3 Perubahan DO

| ID | Skenario | Perilaku | Mekanisme |
|---|---|---|---|
| EC-U1 | Qty naik saat poin masih Pending | Pending bertambah | Delta target-state |
| EC-U2 | Qty turun setelah Available | Available berkurang. Jika kurang, point debt | OBD-13 |
| EC-U3 | Item Maizenaku diganti item non-eligible | Target turun (bisa 0) | Eligibility per baris |
| EC-U4 | Customer diganti | Lihat EC-C5 | TD-30 |
| EC-U5 | `transDate` diubah (melewati batas program atau versi rule) | Rule di-resolve ulang berdasarkan tanggal baru, dengan alasan tercatat | B7.1 |
| EC-U6 | DO diedit berkali-kali di antara dua sync | Hanya kondisi akhir yang dihitung | Target-state + hash |
| EC-U7 | DO diedit setelah faktur lunas atau setelah poin ditukar | Adjustment, mungkin debt | OBD-13 |
| EC-U8 | DO `PARTIAL_INVOICED` | Tetap Pending sampai lengkap (MVP) | OBD-29 |
| EC-U9 | Satu faktur mencakup beberapa DO | Status lunas faktur berlaku untuk semua DO terkait | Relasi baris faktur → DO |
| EC-U10 | Faktur dibayar cicil | Belum "lunas" sampai `primeOwing = 0` | Mode `INVOICE_PAID` |
| EC-U11 | **Penjualan langsung via faktur tanpa DO** | Tidak berpoin (PRD berbasis DO). Perlu konfirmasi proses bisnis | G-35, OBD-30 |
| EC-U12 | Baris barang bonus/gratis (harga 0) | Kontribusi 0 | Rumus |
| EC-U13 | DO mata uang asing | NEEDS_REVIEW | V6 |
| EC-U14 | Harga DO kosong (tidak diisi tim) | NEEDS_REVIEW, tidak menebak | V8, R-01 |

### B9.4 Pembatalan & penghapusan

| ID | Skenario | Perilaku | Mekanisme |
|---|---|---|---|
| EC-D1 | DO dihapus sebelum pernah tersinkron | Tidak pernah ada poin | — |
| EC-D2 | DO dihapus saat poin Pending | Reversal Pending | Rekonsiliasi (G-19) |
| EC-D3 | DO dihapus setelah Available (belum dipakai) | Reversal Available | Idem |
| EC-D4 | DO dihapus setelah poin ditukar | Point debt | OBD-13 |
| EC-D5 | DO dihapus lalu diinput ulang (ID baru) | DO lama di-reverse, DO baru berpoin. Sementara bisa ada dua Pending, tetapi tidak berbahaya karena aktivasi menunggu faktur | Rekonsiliasi + fingerprint alert |
| EC-D6 | DO lama (di luar jendela rekonsiliasi N hari) dihapus | Terdeteksi oleh rekonsiliasi penuh mingguan | Rekonsiliasi berlapis (TD-32) |
| EC-D7 | Faktur dihapus/dibatalkan setelah aktivasi | Kembali ke Pending (DEACTIVATION). Debt jika sudah dipakai | B6.3 |
| EC-D8 | DO di-reject di approval Accurate | Target 0 | V3 |

### B9.5 Retur

| ID | Skenario | Perilaku | Mekanisme |
|---|---|---|---|
| EC-R1 | Retur penuh dengan referensi DO | Target 0 | Retur mengurangi eligible |
| EC-R2 | Retur parsial item eligible | Dikurangi nilai neto asli × qty retur | Contoh 3 (B7.4), OBD-31 |
| EC-R3 | Retur item non-eligible | Tidak ada perubahan poin | Eligibility |
| EC-R4 | Retur mereferensikan faktur yang mencakup beberapa DO dengan item sama | Alokasi otomatis tidak andal, masuk review Finance | NEEDS_REVIEW |
| EC-R5 | Retur `NO_INVOICE` tanpa referensi | Review Finance | G-31 |
| EC-R6 | Nilai retur berbeda dari harga asli | Pakai harga neto asli DO (anti-manipulasi) | OBD-31 |
| EC-R7 | Dokumen retur dihapus/dibatalkan | Poin dipulihkan | Target-state |
| EC-R8 | Retur setelah poin accrual expired | Reversal hanya mengurangi bagian yang belum expired. Bagian expired tidak memengaruhi Available | Lot-based (TD-09) |
| EC-R9 | Retur dicatat di DB berbeda dari DB DO | Tidak bisa dikaitkan otomatis, review manual | — |
| EC-R10 | Retur melebihi qty DO (data error) | Dibatasi ke qty DO + NEEDS_REVIEW | Validasi |

### B9.6 Duplicate points

| ID | Skenario | Perilaku | Mekanisme |
|---|---|---|---|
| EC-P1 | Data berubah saat paginasi (halaman bergeser) | Tidak ada duplikasi atau record terlewat permanen | Sort `lastUpdate` + overlap + hash idempotent |
| EC-P2 | Dua worker memproses DO yang sama bersamaan | Satu posting | Advisory lock per DO |
| EC-P3 | Sync manual saat sync terjadwal berjalan | Ditolak "sedang berjalan" | Unique job key |
| EC-P4 | Webhook dan polling memicu DO yang sama | Satu posting | Hash + target-state |
| EC-P5 | Admin menekan "Reprocess" berulang kali | Tidak ada perubahan jika data sama | Target-state |
| EC-P6 | Worker crash di tengah posting | Rollback, retry aman | Transaksi atomik + `idempotency_key` |
| EC-P7 | Klaim unclaimed terpicu dua kali | Satu assignment | `UPDATE … WHERE membership_id IS NULL` |
| EC-P8 | Penjualan yang sama tercatat di dua DB (kesalahan input) | Alert, tidak otomatis dibatalkan | Fingerprint (TD-31) |
| EC-P9 | Perubahan rule poin | Tidak menghitung ulang DO lama | Snapshot (TD-10) |
| EC-P10 | Double-tap tombol tukar | Satu redemption | `Idempotency-Key` |
| EC-P11 | Admin mengirim bonus manual dua kali | Satu posting | Idempotency + maker-checker |
| EC-P12 | Satu item eligible di dua program aktif sekaligus (masa depan) | Ditolak saat konfigurasi | Constraint: item hanya di 1 program aktif per periode |
| EC-P13 | DB terhubung ulang setelah disconnect | Data lama dikenali (ID DB sama), tidak diduplikasi | `UNIQUE(accurate_db_id)` |

### B9.7 Redemption

| ID | Skenario | Perilaku | Mekanisme |
|---|---|---|---|
| EC-RD1 | Stok 1, dua member menukar bersamaan | Satu sukses, satu `OUT_OF_STOCK` | Row lock reward |
| EC-RD2 | Reversal DO dan redemption terjadi bersamaan | Serial, saldo konsisten | Lock `point_balances` |
| EC-RD3 | Harga poin reward berubah saat user di layar konfirmasi | `PRICE_CHANGED`, tampilkan harga baru | Validasi harga yang dikonfirmasi |
| EC-RD4 | Reward dinonaktifkan setelah request | Admin memproses atau menolak dengan refund | Status reward tidak membatalkan otomatis |
| EC-RD5 | Ditolak setelah lot asal expired | OBD-32 | — |
| EC-RD6 | Akun di-suspend saat ada redemption berjalan | Redemption ditahan, keputusan admin | Status hold |
| EC-RD7 | Mencoba menukar poin Pending | Ditolak, hanya Available | Validasi bucket |
| EC-RD8 | Paket gagal kirim/kembali | Kirim ulang atau batal + refund | OBD-33 |
| EC-RD9 | Member punya point debt | Redeem diblokir sampai debt lunas (rekomendasi) | OBD-13 |
| EC-RD10 | Reward dengan target kategori Distributor ditukar oleh Agen | Ditolak | Validasi target |

### B9.8 Akun, konfigurasi, integrasi

| ID | Skenario | Perilaku | Mekanisme |
|---|---|---|---|
| EC-A1 | Member ganti nomor HP | Pemulihan dengan verifikasi admin. Mapping tetap | B3.2 |
| EC-A2 | Hapus akun dengan poin Available atau redemption berjalan | Peringatan, poin hangus sesuai T&C, redemption diselesaikan dulu | OBD-38 |
| EC-A3 | Akun dihapus, Customer ID kemudian diklaim orang lain | Mapping lama berakhir (`unlinked_at`). Pemilik baru melalui verifikasi biasa | TD-27 |
| EC-A4 | Daftar ulang dengan HP yang pernah dihapus | Akun baru. Data lama tetap teranonimkan | TD-15 |
| EC-A5 | Member di-suspend | Poin tetap terhitung (Pending/Available) tetapi tidak bisa ditukar | Status akun |
| EC-E1 | Poin expired saat ada redemption REQUESTED | Tidak terpengaruh (poin sudah dipotong saat request) | TD-13 |
| EC-E2 | Kebijakan expiry diubah | Berlaku untuk lot baru (rekomendasi) | OBD-35 |
| EC-CF1 | Persentase diubah | Hanya DO dengan `transDate` ≥ tanggal efektif | Rule versioning |
| EC-CF2 | Produk dikeluarkan dari eligible | DO sebelum `effective_to` tetap berpoin | Eligibility berperiode |
| EC-I1 | Token expired di tengah sync | Refresh, lalu lanjut | Bagian A §4.10 |
| EC-I2 | Host Accurate pindah (308) | Ikuti redirect + perbarui host | TD-20 |
| EC-I3 | Accurate down/maintenance | Retry, alert lag, aplikasi member tetap berjalan dengan data terakhir | Isolasi sync dari API |
| EC-I4 | Payload kehilangan field wajib | NEEDS_REVIEW, record lain lanjut | Bagian A §4.10 |
| EC-I5 | Zona waktu `lastUpdate` keliru | Overlap + rekonsiliasi menutup celah | P-05 |

---

## B10. SYSTEM ARCHITECTURE RECOMMENDATION — evaluasi tech stack

Arsitektur lengkap ada di Bagian A §3. Sesuai instruksi "lakukan evaluasi sebelum menentukan arsitektur final", berikut evaluasi rekomendasi stack PRD 14.2:

| Komponen | Rekomendasi PRD | Evaluasi | Kesimpulan (usulan) |
|---|---|---|---|
| Mobile | Flutter/Dart | Satu codebase Android sekarang dan iOS nanti (PRD 2.1). Performa baik di perangkat menengah. Ekosistem FCM dan OTP matang | **Setuju** |
| Backend | Go, REST, JWT, workers | Cocok untuk worker konkuren (sync multi-DB), binary tunggal mudah di-deploy, performa tinggi. **Risiko: ketersediaan developer Go di tim Egafood** belum diketahui | **Setuju, bersyarat** pada kesiapan tim (OBD-39). Alternatif setara: Node.js/NestJS atau Java/Kotlin Spring. Desain di dokumen ini tidak bergantung pada bahasa |
| Web admin | Next.js/React/TS | Sesuai untuk dashboard data-heavy. Bisa memakai BFF untuk cookie session admin | **Setuju** |
| Database | PostgreSQL | Partial unique index, JSONB, exclusion constraint, `SKIP LOCKED`: semua dipakai di desain | **Setuju (krusial)** |
| Job queue | Background workers | PostgreSQL-based queue (TD-03) | Setuju |
| Notifikasi | FCM | Standar Android | Setuju |
| Infra | Cloud VPS | VPS layak untuk API/worker. **PostgreSQL sebaiknya managed** (backup otomatis + point-in-time recovery) karena ledger adalah data finansial | **Rekomendasi:** managed PostgreSQL + VPS/container untuk aplikasi (OBD-40) |
| OTP | Belum ditentukan | — | OBD-20 |

Prinsip non-fungsional tambahan: lingkungan **dev / staging / production** terpisah. Staging memakai **DB Accurate trial/sandbox terpisah** (bukan DB produksi) untuk menguji DO fiktif, retur, dan penghapusan (P-04). Ini memenuhi aturan "mock hanya untuk dev/test, terpisah dari production".

---

## B11. DEVELOPMENT DEPENDENCY MAP

### B11.1 Ketergantungan keputusan → desain → build

| Komponen | Bergantung pada (teknis) | Diblokir oleh (keputusan/POC) | Membuka |
|---|---|---|---|
| Skema ledger & balance | — | OBD-13 (debt), OBD-16 (rounding), TD-23 (point_type) | Point engine, redemption |
| Point engine | Sync DO, eligibility, mapping | **OBD-04, OBD-05, OBD-05b, P-01, P-02**, OBD-15 | Aktivasi, laporan poin |
| Aktivasi | Sync faktur | OBD-04, OBD-29, P-11, P-12 | Poin Available, redemption |
| Koreksi retur | Sync retur | OBD-12, OBD-31 | — |
| Integrasi Accurate | Registrasi aplikasi developer, akun layanan | TD-04 disetujui IT, **akses Accurate dari Egafood** | Semua sync |
| Mapping | Sync customer | OBD-25, OBD-28, P-14 | Klaim unclaimed, poin member |
| Registrasi/OTP | Provider OTP | OBD-20, OBD-21 | Semua fitur member |
| Excluded customers | Sync customer | OBD-24 (daftar dari Finance) | Point engine produksi |
| Eligible products | Sync item | P-13 (inventaris Maizenaku per DB) | Point engine per DB |
| Rewards & redemption | Ledger | OBD-08, OBD-19, OBD-32, OBD-33, katalog reward awal | Fitur tukar |
| Expiry | Lots | OBD-09, OBD-35 | Pengingat expiry |
| UI/UX Phase 2 | Phase 1 disetujui | **Brand guideline resmi + aset Maizenaku**, OBD-27 | Design system, prototype |
| Copy UI status poin | — | OBD-04 (teks timeline bergantung basis aktivasi) | Layar transaksi |
| T&C dan Privacy | — | OBD-02, 06, 09, 13, 17, 41 + review legal | Rilis Play Store |

### B11.2 Urutan fase project

```mermaid
flowchart LR
    P1[Phase 1 Analysis ✅ draft] --> AP1{Approval PO}
    AP1 --> POC[Fase 0 POC Accurate<br/>butuh akses dari Egafood]
    AP1 --> P2[Phase 2 UI/UX<br/>butuh brand guideline]
    POC --> WS[Workshop OBD P1]
    WS --> P3[Phase 3 Architecture & DB final]
    P2 --> P3
    P3 --> AP3{Approval}
    AP3 --> P4[Phase 4 Backend]
    P4 --> P5[Phase 5 Web Admin]
    P4 --> P6[Phase 6 Android]
    P5 --> P7[Phase 7 Testing & Deploy]
    P6 --> P7
```

Phase 2 (UI/UX) dan POC Accurate **bisa berjalan paralel**. Phase 3 (finalisasi DB/arsitektur) membutuhkan **hasil POC dan keputusan OBD P1**. Detail sprint MVP ada di Bagian A §10.

---

## B12. TEMUAN, KEPUTUSAN TEKNIS, DAN KEPUTUSAN BISNIS TAMBAHAN

### B12.1 Temuan baru (melengkapi Bagian A §1.3)

| ID | Temuan | Rekomendasi |
|---|---|---|
| G-33 | Benchmark memisahkan poin tier dan poin reward. PRD menunda tier ke Phase 3 | TD-23: `point_type` di ledger sejak awal |
| G-34 | Google Play mewajibkan opsi penghapusan akun di dalam aplikasi untuk aplikasi yang mengizinkan pembuatan akun (dan tautan web untuk permintaan penghapusan) [PERLU VERIFIKASI terhadap teks kebijakan terbaru saat submit] | Fitur "Hapus Akun" in-app + halaman web, terhubung dengan anonimisasi (TD-15) |
| G-35 | Penjualan yang langsung difakturkan tanpa DO tidak akan berpoin | OBD-30 |
| G-36 | Member mungkin tidak tahu Customer ID-nya | TD-24 (cari via HP) + konfirmasi apakah No. Pelanggan tercetak di DO/faktur |
| G-37 | Pergantian pemilik toko | TD-27 + OBD-28 |
| G-38 | Status pengiriman gagal tidak ada di PRD 10.9 | OBD-33 |
| G-39 | DB aktif tanpa produk eligible menghasilkan nol poin massal | TD-25 |
| G-40 | Duplikasi data antar DB (DB disalin) bisa memicu poin ganda yang lolos constraint | TD-31 |

### B12.2 Keputusan teknis baru

| ID | Keputusan | Alasan |
|---|---|---|
| TD-23 | Kolom `point_type` (default `REWARD`) di ledger, balance, dan lot | Tier di Phase 3 tanpa migrasi berat (G-33) |
| TD-24 | Mapping via HP terverifikasi sebagai jalur default, No. Pelanggan sebagai jalur kedua | Kepemilikan terbukti oleh OTP, mengurangi verifikasi manual |
| TD-25 | Point processing per DB di-pause sampai eligibility dikonfigurasi | G-39 |
| TD-26 | Guard HP bersama (N customer, default 3) mematikan auto-link | EC-C6 |
| TD-27 | Mapping punya periode (`linked_at`/`unlinked_at`), dan owner DO di-resolve berdasarkan `transDate` | EC-C11 |
| TD-28 | Nilai pajak/DPP diambil dari dokumen, tidak dihitung dari tarif hardcode | Skema DPP nilai lain |
| TD-29 | Entri ledger eksplisit `ACTIVATION`, `DEACTIVATION`, `DEBT_RECORDED`, `DEBT_OFFSET`, `REDEMPTION_REVERSAL` (semuanya sub-jenis Adjustment/Reversal PRD 6.5) | Audit yang jelas |
| TD-30 | Perubahan customer pada DO memindahkan poin lewat ledger dua sisi dalam satu transaksi | EC-C5 |
| TD-31 | Fingerprint lintas DB untuk deteksi duplikasi (alert, bukan auto-cancel) | G-40 |
| TD-32 | Rekonsiliasi berlapis: harian (N hari) + mingguan (penuh/jendela panjang) | EC-D6 |

### B12.3 Keputusan bisnis baru (melanjutkan Bagian A §11)

| ID | Pertanyaan | Rekomendasi | Prio |
|---|---|---|---|
| OBD-27 | Navigasi: ikuti PRD (Home, Transaksi, Reward, Notifikasi, Profil) atau pola benchmark (profil di header, aksi tengah)? | Ikuti PRD. Tanpa tombol Scan sampai Phase 3 | P2 |
| OBD-28 | Pergantian pemilik toko: poin DO berdasarkan periode mapping? Poin Available pemilik lama? | Ya, berdasarkan periode. Poin pemilik lama tetap miliknya | P2 |
| OBD-29 | DO faktur parsial: aktivasi proporsional atau menunggu lengkap? | Menunggu lengkap (MVP), proporsional di Phase 2 | P2 |
| OBD-30 | Apakah ada penjualan Maizenaku tanpa DO (langsung faktur)? Jika ada, apakah berpoin? | Konfirmasi proses sales terlebih dahulu | **P1** |
| OBD-31 | Nilai retur: harga neto asli DO atau nilai dokumen retur? | Harga neto asli DO | P2 |
| OBD-32 | Refund redemption atas poin yang lot-nya sudah expired | Lot baru dengan masa tenggang 30 hari | P3 |
| OBD-33 | Penanganan pengiriman reward gagal | Status DELIVERY_FAILED → kirim ulang atau batal + refund | P2 |
| OBD-34 | DO saat DB nonaktif: diproses saat reaktivasi? | Admin memilih saat reaktivasi (default: tidak) | P3 |
| OBD-35 | Perubahan kebijakan expiry berlaku untuk lot lama? | Hanya lot baru | P2 |
| OBD-36 | SLA verifikasi member/mapping | Misal 1×24 jam kerja | P2 |
| OBD-37 | Format Membership ID | Prefix + acak, tanpa data pribadi | P3 |
| OBD-38 | Nasib poin saat akun dihapus | Hangus, dinyatakan jelas di T&C dan konfirmasi | P2 |
| OBD-39 | Bahasa backend final (Go) sesuai kemampuan tim? | Konfirmasi tim | **P1** |
| OBD-40 | Hosting: VPS + managed PostgreSQL? Lokasi data (dalam negeri?) | Managed Postgres, region Indonesia jika tersedia (pertimbangan PDP) | P2 |

### B12.4 Informasi dan akses yang dibutuhkan dari Egafood

1. Akses Accurate: persetujuan pembuatan **akun layanan** + registrasi aplikasi di Developer Area (untuk POC).
2. Contoh DO, faktur, dan retur nyata per database (atau akses read-only POC).
3. Template cetak DO/faktur: apakah **No. Pelanggan** tercantum?
4. Daftar item Maizenaku per database (kode/nama).
5. Daftar customer intercompany per database.
6. Penjelasan alur sales: SO → DO → Faktur → Pembayaran. Adakah faktur tanpa DO? Kapan DO dianggap terkirim?
7. Brand guideline Egafood (HEX/CMYK, font, logo vektor) + aset dan warna kemasan Maizenaku.
8. Daftar reward awal, nilai pengadaan, dan anggaran program.
9. Preferensi provider OTP dan kebijakan legal (T&C, Privacy) dari tim legal.

---

## B13. REVIEW PHASE 1 & KESIMPULAN KESIAPAN MASUK PHASE 2

### B13.1 Review mandiri atas hasil analisis

| Pemeriksaan | Hasil |
|---|---|
| Semua requirement PRD tetap ada (tidak ada yang dihapus) | ✅ Semua bagian PRD 1–25 dirujuk. Penamaan tabel diubah dengan pemetaan eksplisit (Bagian A §6.2) |
| Business rules PRD tidak diubah tanpa alasan | ✅ Tidak ada yang diubah. Konflik (Rule 16 vs 9.6, Option A vs API) diangkat sebagai OBD, bukan diputuskan sepihak |
| Tidak ada endpoint/field Accurate yang dikarang | ✅ Semua klaim berlabel. Yang belum terbukti masuk checklist POC P-01…P-14 |
| Tidak ada hardcode database | ✅ Discovery dinamis via OAuth + fallback manual |
| Setiap transaksi punya identitas DB sumber | ✅ `accurate_database_id NOT NULL` di semua tabel transaksi + ledger dari DO |
| Anti-double-points | ✅ 7 lapis + 13 edge case duplikasi |
| Pemisahan MVP vs future | ✅ Bagian A §10 + benchmark B1.6 |
| Benchmark tidak disalin | ✅ Hanya pola. Identitas visual tidak diadopsi |
| Fitur yang tidak terlihat di benchmark tidak diasumsikan | ✅ B1.4 |

**Keterbatasan analisis ini (jujur):**
- Belum ada call nyata ke Accurate Egafood. Struktur respons `detail.do` masih hipotesis berbasis skema `save.do`.
- Palet Egafood hanya perkiraan dari logo resolusi rendah.
- Proses bisnis internal Egafood (sales, gudang, finance) belum dikonfirmasi langsung dengan pemilik proses.
- Estimasi durasi sprint bersifat indikatif.

### B13.2 Kesimpulan

**Project SIAP BERSYARAT untuk masuk Phase 2 (UI/UX Research & Design).**

| Bagian Phase 2 | Bisa mulai? | Syarat |
|---|---|---|
| Benchmark lanjutan, IA, sitemap final, user flow, wireframe low-fi | **Ya, segera** setelah Phase 1 disetujui | OBD-27 (navigasi) |
| Design direction, color palette, typography, design system | **Ya, dengan input** | **Brand guideline resmi + aset Maizenaku** (B12.4 #7). Tanpa ini, palet hanya draf |
| High-fidelity layar poin/transaksi (copy status Pending) | Sebagian | OBD-04 menentukan teks timeline. Desain bisa memakai komponen timeline generik dulu |
| Layar mapping | Ya | OBD-25 dan TD-24 disetujui |
| Interactive prototype | Ya, setelah hi-fi | — |

**Yang TIDAK boleh dimulai sebelum syarat terpenuhi:**
- **Phase 3 (finalisasi skema DB & arsitektur)** menunggu hasil **POC Accurate** (P-01, P-02, P-11, P-12) dan keputusan **OBD P1**: 02, 03, 04, 05, 05b, 13, 15, 20, 24, 25, 30, 39.
- **Coding**: tidak ada, sesuai instruksi.

### B13.3 Yang membutuhkan persetujuan Anda

1. Persetujuan atas dokumen Phase 1 (Bagian A + B).
2. Persetujuan **TD-01 s.d. TD-32**, terutama TD-07 (target-state), TD-11/TD-24 (aturan mapping), TD-17/18 (OAuth read-only), dan TD-25/26/27.
3. Persetujuan menjalankan **Fase 0 POC Accurate** paralel dengan Phase 2, serta penyediaan akses (B12.4 #1–2).
4. Penjadwalan **workshop keputusan OBD P1** dengan manajemen dan Finance.
5. Pengiriman brand guideline + aset Maizenaku untuk Phase 2.

### B13.4 Rekomendasi tahap berikutnya

1. **Minggu ini:** review dokumen dan approval, kirim brand guideline, mulai proses akses Accurate.
2. **Phase 2 sprint 1:** design direction (2–3 alternatif moodboard berbasis brand Egafood), IA final, wireframe alur kritis (registrasi, mapping, saldo & timeline Pending, katalog & redemption).
3. **Paralel:** POC Accurate dan workshop OBD P1, sehingga Phase 3 bisa dimulai begitu Phase 2 selesai tanpa menunggu.
