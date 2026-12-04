# 48 — Rencana Revisi V (8 poin, 2 Des 2026)

Status: **rencana disetujui 2 Des 2026**; V-1 **disetujui** 2 Des 2026 ("Approve V-1"); V-3 **disetujui** 2 Des 2026 ("Approve V-3"); V-4 dikerjakan sebelum V-2 (keputusan pengguna).

## 1. Kondisi sekarang vs revisi

| # | Revisi | Kondisi sekarang (kode) | Perubahan yang diusulkan |
|---|---|---|---|
| 1 | Rp5.000.000 = 1 poin | Poin = `floor(nilai × persen / 100)` per DO (`points/calc.go`, `point_rule_versions.percentage`). Persen terkecil 0,0001% sehingga 1 poin per 5 juta tidak bisa disimpan. | Aturan diganti menjadi **Rp per poin** (`rupiah_per_point`). Tetap berversi dengan tanggal berlaku dan lewat approval. Nilai 5.000.000 diisi admin, tidak di-hardcode. |
| 2 | Dua role: Super Admin dan Admin | Ada 6 template role (`api/permissions.yaml`): Super Admin, Admin Membership, Finance, Marketing, Admin Reward, Manajemen. RBAC per izin sudah ada. | Template dipangkas jadi **SUPER_ADMIN** (semua izin, termasuk aturan Rp/poin, pengguna, dan konfigurasi) dan **ADMIN** (operasional: member, transaksi, reward, laporan; tanpa ubah aturan poin dan pengguna). Lihat pertanyaan Q2. |
| 3 | Tanpa pilihan distributor/agen; hubungkan lewat nomor HP saja | Mobile: pilih kategori → profil → hubungkan akun lewat HP, No. Pelanggan, atau ajukan manual. | Layar kategori dihapus. Penghubungan **hanya lewat nomor HP** yang cocok dengan `mobilePhone`/`whatsappNo` customer di Accurate. Jalur No. Pelanggan dan ajukan manual dihapus. Bila tidak ditemukan, member diarahkan ke CS (poin 5). |
| 4 | Info dan promosi di Beranda mobile | Belum ada (banner hi-fi sengaja tidak dibangun). | Tabel baru `promotions` (judul, isi, gambar, periode tayang, urutan, aktif). Admin bisa tambah, ubah, dan nonaktifkan. Beranda menampilkan karusel promo aktif dan daftar info. Acuan pola dari pengguna (2 Des 2026, tangkapan layar aplikasi lain): judul bagian "Info & Promosi", banner gambar lebar yang bisa digeser dengan titik penanda halaman, lalu deretan kartu info bergambar yang bisa digeser ke samping dengan tautan "Lihat semua". Yang dipakai hanya polanya; warna dan gaya tetap mengikuti design system Egafood (v2 + soft depth R-7). |
| 5 | Nomor customer service | Tidak ada. | Setting baru `support.cs_phone` (dan opsional `support.cs_hours`) di Konfigurasi. Mobile: tombol "Hubungi CS" (WhatsApp) di Beranda, Profil, dan layar "akun belum ditemukan". |
| 6 | Hapus 2FA | Admin web: TOTP wajib (`admin/auth.go`). Mobile: tidak ada 2FA, hanya OTP saat daftar/masuk. | Usulan: **hapus TOTP admin**; login admin cukup email dan kata sandi, dengan kunci akun setelah salah berulang tetap aktif. OTP mobile **tetap** karena itu satu-satunya bukti kepemilikan nomor HP. Lihat Q3. |
| 7 | Basis invoice, bukan DO | Accrual per DO (`point_accruals.delivery_order_id`). Faktur sudah disinkron dan dipakai untuk aktivasi. | Accrual **per Faktur Penjualan**: nilai dari baris faktur (produk eligible), tanggal acuan `transDate` faktur, retur mengurangi faktur terkait. Layar admin "DO" berubah menjadi "Faktur". Basis aktivasi (faktur terbit atau lunas) tetap dari pengaturan program. |
| 8 | Tabel khusus member terhubung, dengan filter kategori | Ada daftar Member umum. Kategori diisi sendiri oleh member (`category_source = SELF_DECLARED`). | Layar admin baru **"Member terhubung"**: hanya member dengan minimal satu akun Accurate terhubung. Kolom: nama, HP, customer Accurate, database, kategori, saldo, tanggal terhubung. Filter Distributor/Agen/Customer. **Kategori ditetapkan admin** (default Customer), dan setiap ubahan masuk audit. |

## 2. Dampak yang perlu diketahui

- **Logika bisnis berubah** pada poin 1, 3, 6, 7, dan 8. Alasannya karena permintaan revisi di atas.
- **Poin 7:** data DO dan accrual lama di lingkungan uji akan di-reset. Belum ada data produksi.
- **Poin 1:** dengan pola tabungan (Q1), poin tidak lagi melekat pada satu faktur. Mesin poin berubah dari "accrual per dokumen" menjadi "tabungan Rupiah per member + konversi". Ini bagian terbesar V-1.
- **Poin 6:** tanpa TOTP, keamanan admin hanya bergantung pada kata sandi. Mitigasi: kata sandi minimal 12 karakter, kunci akun setelah gagal berulang, sesi 8 jam, dan audit login.

## 3. Pertanyaan (butuh keputusan)

- **Q1 — diputuskan 2 Des 2026** ("sistem nya kaya nabung gituu, jadi setiap 5 juta convert 1 poin"): pola **tabungan**. Nilai faktur eligible tiap member dijumlahkan ke saldo Rupiah. Setiap saldo mencapai kelipatan Rp5 juta, saldo itu jadi 1 poin dan sisanya tetap tersimpan. Contoh: faktur 3 juta + 4 juta = 7 juta → 1 poin, sisa 2 juta. Retur mengurangi tabungan; bila poin sudah terbentuk, poinnya ditarik kembali. Member melihat progres "Rp2 jt / Rp5 jt menuju poin berikutnya" di Beranda.
- **Q2 — diputuskan 2 Des 2026: (b)** Rp/poin per kategori Distributor/Agen/Customer, diatur Super Admin. Ini sudah didukung aturan poin V-1. Pilihan awal:
  - (a) Super Admin bisa mengatur Rp/poin khusus untuk member tertentu (override);
  - (b) Rp/poin berbeda per kategori Distributor/Agen/Customer;
  - (c) Super Admin melihat nominal transaksi (Rupiah) per member, sedangkan Admin hanya melihat poin.
- **Q3 — diputuskan 2 Des 2026:** TOTP admin **dan** OTP mobile dihapus. Akibatnya nomor HP member tidak lagi terbukti miliknya, dan cara masuk member tanpa OTP (mis. nomor HP + PIN/kata sandi) dirancang di V-2 sebelum dibangun. **Diperbarui 2 Des 2026 (V-2 §12):** member masuk dengan HP dan kata sandi; OTP tetap dipakai saat daftar dan lupa kata sandi, dikirim lewat WhatsApp/SMS setelah pengirim tersedia.
- **Q4 — diputuskan 2 Des 2026:** kategori member ditetapkan admin, tidak diambil dari Accurate.

## 4. Tahapan (satu per satu, masing-masing butuh persetujuan)

| Tahap | Isi | Poin |
|---|---|---|
| V-1 | Basis faktur dan aturan Rp/poin (backend, admin, laporan, mobile Transaksi) | 1, 7 |
| V-2 | Dua role dan hapus TOTP admin | 2, 6 |
| V-3 | Hubungkan hanya lewat HP, kategori oleh admin, layar Member terhubung | 3, 8 |
| V-4 | Info dan promosi plus nomor CS (admin dan mobile) | 4, 5 |

Usul urutan: V-1 dulu karena paling besar dan mengubah inti poin, lalu V-3, V-2, V-4.

## 5. Persetujuan

- **Rencana revisi V disetujui** 2 Des 2026 ("Approve, mulai V-1"). Q1 diputuskan: pola tabungan. Q2–Q4 masih terbuka; V-1 tidak bergantung padanya kecuali aturan Rp/poin per kategori atau per member (lihat §6).

## 6. Desain V-1 (faktur dan tabungan poin)

- **V1-1 Dokumen poin = Faktur Penjualan.** Jalur dokumen yang ada (revisi, baris, Perlu ditinjau, Belum diklaim, retur, sinkron ulang) dipakai apa adanya, hanya sumbernya diganti dari DO ke faktur (`sales-invoice/list.do` dan `detail.do`; kolom harga baris tetap bertanda [P-01] sampai POC). Nama internal tabel dan API (`delivery_orders`, `do_number`, `/admin/delivery-orders`) sementara tidak diganti, untuk menghindari perubahan kontrak yang besar; artinya kini "dokumen poin (faktur)". Label di layar berubah menjadi "Faktur". Penggantian nama internal jadi tugas terpisah.
- **V1-2** Sinkron DO dihentikan. Tabel faktur ringan (`sales_invoices`, `sales_invoice_lines`) dihapus. Status bayar (`prime_owing`, `is_paid`, `last_payment_date`) pindah ke dokumen poin.
- **V1-3 Aktivasi.** `INVOICE_ISSUED` berarti faktur ada dan tidak dihapus. `INVOICE_PAID` berarti faktur lunas. `MANUAL` tetap seperti sekarang.
- **V1-4** Retur ditautkan ke faktur lewat nomor faktur.
- **V1-5 Aturan.** `rupiah_per_point` menggantikan persen. Migrasi aturan lama: R = 100 / persen (rumus lama `floor(nilai × p / 100)` sama dengan `floor(nilai / R)`). Aturan per kategori tetap boleh, tetapi opsional.
- **V1-6 Tabungan.** Kontribusi faktur = nilai eligible / R (bilangan rasional eksak). Untuk setiap member dan program, faktur diurutkan menurut tanggal faktur lalu id. Poin faktur ke-i = `floor(C_i) − floor(C_{i−1})`, dengan C = jumlah kontribusi berjalan. Faktur di bawah Rp5 juta tetap tercatat dengan 0 poin dan menambah tabungan. Bila satu faktur berubah (retur atau dihapus), faktur sesudahnya milik member yang sama dihitung ulang. Evaluasi dikunci per member.
- **V1-7 Belum diklaim.** Poin ditampilkan sebagai perkiraan `floor(nilai / R)` faktur itu sendiri. Setelah diklaim, faktur masuk ke tabungan member.
- **V1-8 Tampilan.** Endpoint saldo mobile menambah `savings` (sisa Rupiah menuju poin berikutnya dan R yang berlaku), dan Beranda menampilkan progresnya. Semua label DO di admin dan mobile menjadi Faktur.

## 7. Hasil V-1 (disetujui 2 Des 2026)

- **Backend:** migrasi 0020 (faktur jadi dokumen poin, `rupiah_per_point`, status bayar di dokumen; bisa dibalik). Sinkron dan rekonsiliasi memakai Faktur Penjualan. Mesin poin memakai pola tabungan (`points/savings.go`), dan `/membership/points` mengirim `savings`. Program dengan sumber nilai DELIVERY_ORDER ditolak.
- **Admin:** Aturan poin diisi "Rupiah per 1 poin" (format 5.000.000) dengan contoh dampak pola tabungan. Rincian perhitungan di detail faktur, Approval, dan semua label DO menjadi Faktur.
- **Mobile:** Beranda punya kartu Tabungan poin (Rp terkumpul / Rp per poin). Rincian transaksi menampilkan "setiap Rp… = 1 poin". Langkah "DO tercatat" dihapus, dan semua label menjadi Faktur.
- **Uji:** `go test ./...` lulus, termasuk uji baru untuk akumulasi, retur yang menggeser poin faktur sesudahnya, dan faktur belum diklaim. `tsc` dan `flutter analyze`/`test` lulus. Dicek di browser: aturan Rp5.000.000 tampil, dan contoh total Rp12 jt berubah dari 2 menjadi 3 poin saat Distributor diisi Rp4.000.000.
- **Catatan:** akun demo admin lokal tidak punya izin membuat program, jadi program uji diisi lewat `dev-local/seed-v1-program-tabungan.sql`; peran diatur di V-2. Nama internal tabel dan API `delivery_orders` belum diganti (V1-1).

## 8. Desain V-3 (hubungkan lewat HP, kategori oleh admin, Member terhubung)

Mulai 2 Des 2026 ("Mulai V-3"). Poin revisi 3 dan 8, dengan Q4 = kategori ditetapkan admin.

- **V3-1 Daftar tanpa kategori.** Layar pilih kategori dihapus. Formulir daftar jadi satu: Nama lengkap (wajib), Nama usaha/toko (opsional), Alamat (wajib). Field `category`, `pic_name`, `distribution_area`, `distributor_name_text` dihapus dari `POST /auth/register`. Member baru otomatis berkategori CUSTOMER dengan sumber `DEFAULT`.
- **V3-2 Migrasi 0021.** `memberships.category_source` menerima `DEFAULT` selain `SELF_DECLARED` dan `ADMIN`. Data lama tidak diubah. Migrasi bisa dibalik.
- **V3-3 Hubungkan hanya lewat HP.** Di aplikasi, jalur No. Pelanggan, pilih perusahaan, dan ajukan manual dihapus. Bila nomor tidak ditemukan, member diarahkan ke Bantuan/CS. Di backend, `POST /membership/link-customer`, `POST /membership/customer-mapping/manual-request`, dan `GET /membership/companies` dihapus dari router dan kontrak. Pengajuan lama yang masih menunggu tetap diproses di A-03. Kirim dokumen tambahan (M-09b) tetap ada karena hasil HP ganda masih bisa menunggu verifikasi (RG-7).
- **V3-4 Kategori oleh admin.** Endpoint baru `POST /admin/members/{member_id}/category` (`category`, `reason` wajib) dengan izin `members:edit`. Sumber jadi `ADMIN`, dan perubahan tercatat di audit log. Kategori baru berlaku untuk faktur yang dihitung sesudahnya; faktur yang sudah punya aturan tetap memakai aturan lamanya (snapshot §3.4).
- **V3-5 Member terhubung.** `GET /admin/members` mendapat filter `linked=true` (minimal satu akun Accurate berstatus LINKED, dalam data scope) dan kolom `linked_accounts` (nama customer dan perusahaan) serta `first_linked_at`. Layar admin baru **Member terhubung** (`/member/terhubung`) menampilkan nama, HP tersamar, customer Accurate, perusahaan, kategori, saldo, dan tanggal terhubung, dengan filter Distributor/Agen/Customer dan tombol Ubah kategori.

## 9. Hasil V-3 (disetujui 2 Des 2026)

- **Backend.** Migrasi 0021. `/auth/register` tanpa kategori (CUSTOMER, sumber DEFAULT). Rute No. Pelanggan, ajukan manual, dan daftar perusahaan dihapus. `POST /admin/members/{member_id}/category` (izin `members:edit`, alasan 3–500 karakter, audit `member.category_change`, data scope → 404, kirim ulang dengan kategori sama tidak menulis apa pun). `GET /admin/members?linked=true` dengan `category_source`, `linked_accounts`, `first_linked_at`. OpenAPI diperbarui.
- **Admin.** Menu Member kini punya dua sub-menu: Daftar member dan **Member terhubung** (`/member/terhubung`). Tabel berisi member, customer Accurate dan perusahaan, kategori beserta sumbernya bila belum ditetapkan admin, poin tersedia, dan tanggal terhubung. Ada filter kategori dan dialog Ubah kategori yang mewajibkan alasan.
- **Mobile.** Layar pilih kategori dihapus. Form daftar sekarang satu layar (Nama lengkap, Nama usaha/toko opsional, Alamat). Akun pelanggan dihubungkan hanya lewat nomor HP. Bila tidak ditemukan, member diarahkan ke Bantuan. Layar No. Pelanggan, pilih perusahaan, dan manual dihapus. Klien API dibuat ulang.
- **Uji.** `go test ./...` lulus, termasuk tes baru untuk ubah kategori dan filter terhubung. `tsc` admin bersih. `flutter analyze` bersih dan `flutter test` lulus (14). Di browser: ubah kategori dari layar Member terhubung tercatat di audit, dan Beranda member ikut menampilkan "Member Agen".
- **Catatan.** Pengajuan lama lewat No. Pelanggan atau manual tetap tampil dan diproses di A-03. Nomor HP yang dipakai banyak customer tetap menunggu verifikasi admin (RG-7). Nomor CS di Bantuan menyusul di V-4.

## 10. Desain V-4 (Info & Promosi, nomor CS)

Acuan pola dari pengguna: banner promo yang bisa digeser dengan titik penanda, lalu kartu info yang bisa digeser ke samping dengan "Lihat semua". Gaya tetap Egafood v2 dan soft depth.

- **V4-1 Migrasi 0022 `promotions`.** Kolom: `kind` (BANNER | INFO), judul (1–120), isi (opsional, ≤2000), gambar, `starts_at`/`ends_at` (opsional), `sort_order`, dan `status` (DRAFT | ACTIVE | INACTIVE). BANNER hanya bisa diaktifkan bila sudah bergambar. Izin baru `promotions:view` dan `promotions:edit` diberikan ke Super Admin dan Marketing (template role ikut berubah saat V-2).
- **V4-2 Admin API.** `GET/POST /admin/promotions`, `GET/PATCH /admin/promotions/{id}`, serta `GET/PUT/DELETE /admin/promotions/{id}/image`. Aturan gambar sama dengan gambar reward (JPEG/PNG/WebP, maks 5 MB, jenis dibaca dari isi berkas). Setiap perubahan tercatat di audit log.
- **V4-3 Member API.** `GET /membership/promotions` hanya mengembalikan item ACTIVE dalam periode tayang, urut `sort_order`. Gambar publik ada di `/promotion-images/{name}` dan hanya untuk item yang aktif.
- **V4-4 Nomor CS.** Setting baru di Konfigurasi sistem: `support.cs_phone` (nomor HP, dinormalkan ke +62) dan `support.cs_hours` (teks). Keduanya opsional. `GET /membership/support` mengirim nilainya ke aplikasi; bila kosong, aplikasi memakai kontak bawaan build.
- **V4-5 Admin.** Menu baru **Info & Promosi** (`/promosi`, kelompok Program) dengan tab Banner dan Info. Tabel memuat gambar kecil, judul, periode, status, dan urutan. Dari formulir admin bisa membuat atau mengubah item, mengunggah gambar, serta mengaktifkan atau menonaktifkannya.
- **V4-6 Mobile.** Beranda mendapat bagian **Info & Promosi**: karusel banner dengan titik halaman (geser otomatis yang berhenti saat kurangi gerakan aktif), lalu kartu info geser samping dengan "Lihat semua" ke daftar info dan layar detail. Bagian ini disembunyikan bila tidak ada item. Bantuan dan layar "akun belum ditemukan" menampilkan nomor CS dengan tombol salin. Membuka WhatsApp langsung butuh paket `url_launcher` sehingga **menunggu izin**.

## 11. Hasil V-4 (disetujui 2 Des 2026)

- **Backend.** Migrasi 0022 (`promotions`, izin `promotions:view`/`promotions:edit` untuk Super Admin dan Marketing). Admin API dan member API sesuai §10. Banner aktif wajib bergambar (`IMAGE_REQUIRED`). Gambar banner aktif tidak bisa dihapus (409). Gambar publik hanya untuk item aktif. Setting `support.cs_phone` (dinormalkan ke +62) dan `support.cs_hours`, dibaca lewat `GET /membership/support`.
- **Admin.** Menu **Info & Promosi** (`/promosi`) dengan tab Banner dan Info, unggah, ganti, dan hapus gambar, serta status Tayang, Terjadwal, Berakhir, Draf, dan Nonaktif. Proksi gambar reward dan promosi kini memakai satu helper (`imageProxy.ts`). Konfigurasi sistem mendapat kelompok "Layanan member".
- **Mobile.** Beranda menampilkan bagian Info & Promosi (karusel banner bertitik yang bergeser otomatis tiap 5 detik dan berhenti saat kurangi gerakan aktif, lalu kartu info geser), daftar `/info`, dan detail `/info/:id`. Bagian ini disembunyikan bila kosong. Bantuan dan layar "Akun belum ditemukan" menampilkan nomor layanan member beserta tombol salin.
- **Uji.** `TestPromotions` lulus, `tsc` bersih, `flutter analyze` bersih, dan `flutter test` lulus (19, termasuk 5 tes Info & Promosi). Di browser, admin membuat 2 banner dan 2 info bergambar, lalu Beranda member menampilkan karusel, titik halaman, kartu info, daftar, dan detail.
- **Belum.** Tombol buka WhatsApp menunggu izin paket `url_launcher`. Sekarang tersedia tombol salin nomor.
- **Tambahan demo lokal (atas permintaan pengguna).** Kode OTP tetap untuk satu nomor demo lewat `MEMBER_DEMO_PHONE`/`MEMBER_DEMO_OTP`. Config menolaknya di luar development dengan HTTP loopback, nomor lain tetap acak, dan ada `TestDemoOTP`. Akun dummy (Super Admin, Admin, member Distributor dengan faktur, poin hasil mesin poin, dan penukaran) ada di `dev-local/akun-dummy.txt`, tidak di-commit.

## 12. Desain V-2 (dua role, masuk tanpa TOTP dan tanpa OTP)

**Role (poin 2)**
- **V2-1 Dua role tetap.** `SUPER_ADMIN` memegang semua izin. `ADMIN` memegang semua izin **kecuali** izin berikut:
  - ubah aturan poin, program, produk program, dan customer dikecualikan (`point_rules:edit/approve`, `eligible_products:edit/approve`, `excluded_customers:edit`);
  - pengguna dan konfigurasi (`admin_users:*`, `settings:edit`);
  - koneksi dan aktivasi Accurate (`accurate.account:configure`, `accurate.databases:configure/approve`);
  - semua izin checker (`*:approve` untuk adjustment, bonus, unmapping, klaim di atas ambang) serta `leaderboard:review`.
- **V2-2 Migrasi 0023.** Membuat role `ADMIN` dan memindahkan admin dari 5 role lama (Admin Membership, Finance, Marketing, Admin Reward, Manajemen) ke `ADMIN`, lalu menghapus role lama. Template di `permissions.yaml` tinggal dua. `POST /admin/roles` (role kustom) dan ubah izin role ditutup. Layar Role & izin menjadi baca saja.
- **V2-3 Maker-checker tetap.** Admin mengajukan dan Super Admin menyetujui. Bila Super Admin sendiri yang mengajukan, yang menyetujui harus Super Admin lain, karena menyetujui pengajuan sendiri tetap ditolak.

**Admin masuk tanpa TOTP (poin 6)**
- **V2-4** Admin masuk dengan email dan kata sandi (minimal 12 karakter). Kunci akun setelah gagal berulang, sesi 8 jam, dan audit login tetap berlaku.
- Langkah TOTP_SETUP/TOTP_VERIFY, halaman `/masuk/2fa`, dan kolom `totp_*` dihapus.
- Mode `ADMIN_LOCAL_DEMO_AUTH` tidak diperlukan lagi dan ikut dihapus.

**Member: kata sandi, OTP hanya untuk bukti nomor (keputusan pengguna 2 Des 2026)**
- **V2-5 Daftar.** Nomor HP → OTP (sekali, membuktikan nomor milik pendaftar) → data diri dan kata sandi (minimal 8 karakter, diketik dua kali). Pengiriman OTP lewat WhatsApp/SMS disiapkan pengguna nanti (OBD-20). Sampai saat itu OTP ditulis ke log (hanya development).
- **V2-6 Masuk.** Nomor HP dan kata sandi, tanpa OTP. Sesi tersimpan di perangkat sampai member keluar: refresh token diperpanjang 30 hari setiap aplikasi dibuka. Kata sandi dikunci 15 menit setelah 5 kali salah (bisa diatur di Konfigurasi).
- **V2-7 Lupa kata sandi (member).** Nomor HP → OTP → kata sandi baru. Semua sesi di perangkat lain dicabut. Member lama yang belum punya kata sandi memakai alur ini.
- **V2-8 Hubungkan lewat HP** tetap seperti V-3 (otomatis bila cocok), karena nomor sudah terbukti lewat OTP saat daftar.

**Admin: lupa kata sandi**
- **V2-9** Sistem belum punya layanan email. Di halaman masuk, "Lupa kata sandi?" meminta admin menghubungi Super Admin. Super Admin menekan "Buat tautan reset" di Pengguna (tautan sekali pakai berlaku 24 jam, tampil sekali, dan tercatat di audit). Admin membuka tautan itu untuk mengatur kata sandi baru, dan semua sesinya dicabut. Kirim lewat email bisa ditambah setelah layanan email ada.

**Uji:** tes role/izin, login admin tanpa TOTP, tautan reset admin, daftar dengan OTP dan kata sandi, masuk dengan kata sandi, kunci, dan lupa kata sandi. Akun dummy di `dev-local` diperbarui.

**Keputusan (2 Des 2026):** login member dengan HP dan kata sandi, sesi tersimpan sampai keluar; admin masuk dan keluar biasa; lupa kata sandi untuk member dan admin; cukup dua role. OTP tetap dipakai saat daftar dan lupa kata sandi (tafsiran dari "OTP nanti lewat WhatsApp/SMS"). Desain V-2 **disetujui** ("Setujui, mulai bangun").

## 13. Hasil V-2 (disetujui 2 Des 2026)

- **Backend.** Migrasi 0023 (role `ADMIN` 50 izin, `SUPER_ADMIN` 66; role lama dilebur) dan 0024 (kolom `totp_*` dihapus; `admin_invitations.purpose` INVITE/PASSWORD_RESET; `member_users.password_hash`, `password_set_at`, `failed_login_count`, `locked_until`). Endpoint dihapus: `/admin/auth/2fa/verify`, `/admin/auth/local-password-reset`, `POST /admin/roles`, `PUT /admin/roles/{id}`. Endpoint baru: `POST /admin/users/{id}/password-reset` (Super Admin, tautan sekali pakai 24 jam), `POST /admin/auth/password-reset`, `POST /auth/reset-password` (member, OTP → kata sandi baru, sesi lain dicabut). `POST /auth/login` member kini `phone_e164` + `password`; `POST /auth/register` wajib `password`. Paket `platform/totp` dihapus.
- **Admin.** Masuk langsung ke dashboard tanpa 2FA. "Lupa kata sandi?" di halaman masuk mengarahkan ke Super Admin. Di Pengguna & role ada tombol **Reset kata sandi** (tautan tampil sekali), halaman `/reset-kata-sandi`, kolom 2FA dihapus, dan tab Role kini hanya baca.
- **Mobile.** `/masuk` = nomor HP + kata sandi (tampilkan/sembunyikan, isi otomatis). `/daftar` = HP → OTP → data diri + kata sandi dua kali. `/lupa-sandi` = HP → OTP → kata sandi baru → langsung masuk. Bila daftar memakai nomor yang sudah punya akun, setelah OTP member bisa memilih Masuk atau Buat kata sandi baru. Sesi tetap tersimpan setelah aplikasi dibuka ulang.
- **Beda dari §12.** Batas kunci member (5 kali, 15 menit) diatur lewat konfigurasi server `MEMBER_LOGIN_MAX_FAILURES`/`MEMBER_LOCK_DURATION`, bukan layar Konfigurasi.
- **Uji.** `go test ./...` lulus (tes baru: `TestAdminPasswordReset`, `TestPasswordLoginLockoutReset`; `TestNotifications` sekali gagal "push: []" seperti sebelumnya, lulus saat diulang). `tsc` bersih, `flutter analyze` bersih, `flutter test` 23 lulus (4 tes masuk baru). Di browser: Super Admin masuk tanpa 2FA, tautan reset untuk Admin Demo dipakai, member masuk dengan HP + kata sandi, dan setelah dimuat ulang tetap di Beranda. Uji SQL `scripts/run_sql_tests.sh` (test_0012 disesuaikan) belum dijalankan karena butuh database baru.
- **Akun dummy.** Admin Demo kini role Admin. Member demo punya kata sandi (dibuat lewat alur lupa kata sandi). Semua ada di `dev-local/akun-dummy.txt`.
