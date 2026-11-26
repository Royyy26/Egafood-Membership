# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-4a
## Backend member, mapping, klaim poin, dan layar admin A-03 Verifikasi mapping

**Tanggal:** 25 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 25 November 2026, termasuk I4a-1 sampai I4a-15

**Dasar:**
- Rencana I-4 ([33](33-rencana-i4-member-mapping.md)) §2, disetujui 25 Nov 2026 termasuk I4-1–I4-10.
- Hi-fi A-03 ([13](13-phase-2-2-hifi-admin-mapping.md), [design](../design/hifi-admin-mapping.html)), disetujui 23 Nov 2026 termasuk RM-1–RM-7.
- Alur pendaftaran dan mapping Phase 1 §B3–§B4, kontrak [19](19-phase-3-3-kontrak-api.md) §3.1–§3.2 (`backend/api/openapi.yaml`).

**Lokasi kode:** `D:\Egafood-Membership`, cabang `i-1/fondasi`. Perubahan sejak commit 87014ac (uji mutasi I-3b2 dan seluruh I-4a) belum di-commit.

---

## 1. Ringkasan

I-4a membangun sisi server untuk member dan layar admin A-03. Aplikasi Flutter belum ada (I-4b), jadi member didaftarkan lewat skrip API.

| Bagian | Hasil |
|---|---|
| Member | OTP (log-saja, I4-2), daftar, masuk, refresh token berotasi dan terikat perangkat, keluar, daftar dan cabut perangkat, profil, simpan push token |
| Mapping member | Kandidat lewat HP terverifikasi (data customer disamarkan), hubungkan lewat HP, hubungkan lewat No. Pelanggan, pengajuan manual dengan foto bukti, kirim dokumen tambahan, daftar dan detail mapping milik member |
| Bukti foto | Tiket unggah dengan URL bertanda tangan ke folder privat di disk (I4-4), pembersihan tiket kedaluwarsa tiap jam |
| Klaim poin | Accrual `UNCLAIMED` dalam masa klaim pindah ke member saat mapping `LINKED` (job `mapping.reassign` CLAIM). Unmapping melepas accrual yang belum tersedia (RELEASE) |
| Admin A-03 | Antrean (2 tab), detail dengan perbandingan data, foto bukti, DO belum diklaim, pemeriksaan otomatis, dampak, riwayat; dialog Setujui, Tolak, Minta dokumen, Cabut mapping |
| Maker-checker | Klaim di atas ambang (`MAPPING_CLAIM_ABOVE_THRESHOLD`) dan unmapping (`UNMAPPING`) lewat Approval A-29 |

---

## 2. Yang dibangun

### 2.1 Backend

| Berkas | Isi |
|---|---|
| `migrations/0017_member_auth.sql` | Kolom OTP: `channel`, `locked_until`, `token_used_at` (I4a-2) |
| `internal/members/` | OTP (`OtpSender`, logSender), pendaftaran, masuk, sesi dan perangkat, profil, penanda akses member |
| `internal/mapping/` | Endpoint mapping member, unggah bukti, endpoint admin A-03, executor maker-checker, job `mapping.document_due` dan `uploads.cleanup` |
| `internal/points/claim.go` | `ClaimPreview`, klaim dan pelepasan accrual untuk `mapping.reassign` |
| `internal/platform/blob/` | Penyimpanan disk + URL bertanda tangan HMAC (`/api/v1/blob/...`) |
| `internal/admin/` | Kunci konfigurasi baru (I4a-1), antarmuka `Rejecter` agar penolakan checker bisa dicatat di riwayat mapping |
| `internal/platform/config/` | `OTP_SENDER`, TTL sesi member, `BLOB_DIR`, `BLOB_BASE_URL`, `BLOB_URL_TTL`; pengirim log dan penyimpanan disk ditolak di produksi |

### 2.2 Admin (Next.js)

| Berkas | Isi |
|---|---|
| `app/(app)/mapping/verifikasi/` | A-03.1 antrean (`VerifyListScreen`), A-03.2–A-03.9 detail (`[id]/VerifyDetailScreen`), dialog (`[id]/dialogs.tsx`) |
| `app/api/evidence/[id]/route.ts` | Proksi gambar bukti (I4a-13) |
| `components/Shell.tsx`, `lib/nav.ts` | Badge menu Verifikasi mapping = jumlah Menunggu verifikasi; hilang saat nol (A-03.10) |
| `styles/app.css` | Gaya `v-` dari hi-fi A-03 |

### 2.3 Kontrak (`openapi.yaml`)

- `AdminMappingDetail` mendapat `pending_approvals` dan `document_request_message` (I4a-12).
- Keterangan `GET /admin/mapping-evidence/{id}/url` menjelaskan rute disk dan proksi admin.

### 2.4 Data demo lokal (`dev-local/`, tidak di-commit)

- `seed-i4a-mapping-demo.sql`: kunci konfigurasi member/mapping dan 4 kode alasan penolakan mapping. Nilai nyata diisi Super Admin di A-32 setelah layarnya ada.
- Skrip demo di scratchpad sesi: mendaftarkan 4 member lewat API (kode OTP dibaca dari log server), mengunggah foto, dan mengajukan mapping.

---

## 3. Cara kerja singkat

1. Member meminta OTP. Respons selalu sama untuk nomor terdaftar maupun belum (RG-6). Kode benar menghasilkan `otp_token` sekali pakai untuk daftar atau masuk.
2. Setelah masuk, member melihat kandidat customer dengan HP yang sama. Bila HP cocok, customer tidak disuspend, HP tidak dipakai lebih dari `mapping.shared_phone_max_customers` customer, dan klaim tidak melewati ambang, mapping langsung `LINKED`. Selain itu `PENDING_VERIFICATION`.
3. Jalur No. Pelanggan dan pengajuan manual selalu masuk antrean A-03.
4. Admin membuka A-03, membandingkan data, melihat foto (setiap akses tercatat di audit), lalu memutuskan:
   - **Setujui**: di bawah ambang langsung `LINKED` dan klaim berjalan; di atas ambang menjadi pengajuan checker.
   - **Tolak**: alasan dari daftar `MAPPING_REJECTION`; DO tetap belum diklaim.
   - **Minta dokumen**: pindah ke tab Menunggu dokumen member sampai batas `mapping.document_due_days`; lewat batas kembali ke antrean dengan penanda "Tidak ada balasan" (RM-3).
   - **Cabut mapping** (yang sudah terhubung): pengajuan checker; poin yang sudah tersedia tetap milik member (02 §B4.4).
5. Setelah keputusan, layar membuka pengajuan berikutnya dengan toast hasilnya (A-03.7).

---

## 4. Keputusan yang perlu persetujuan

| No | Keputusan | Alasan |
|---|---|---|
| I4a-1 | **Tiga kunci konfigurasi baru:** `otp.lock_seconds` (lama kunci setelah salah kode melewati batas), `otp.max_sends_per_hour` (batas kirim per nomor per jam), `mapping.lookup_max_per_hour` (batas pencarian akun pelanggan per member per jam). Katalog konfigurasi kini 23 kunci | Phase 1 §B3.2/§B4.3 meminta batas ini tetapi angkanya belum ada di konfigurasi. Angka tidak ditulis di kode |
| I4a-2 | **Migrasi 0017:** `otp_requests` mendapat `channel` (PRIMARY/SMS, wajib diisi aplikasi), `locked_until`, dan `token_used_at` dengan aturan token hanya bisa terpakai setelah kode benar | Dibutuhkan RG-8 (kunci), I4-3 (SMS dihitung kirim ulang), dan token sekali pakai |
| I4a-3 | **Nomor membership dari `membership.number_format`** (templat dengan bagian acak). Selama OBD-37 belum diputuskan dan kunci belum diisi, pendaftaran dijawab 409 `SETTING_REQUIRED`. Validasi templat belum dipasang di layar Konfigurasi (A-32 belum ada) | Format nomor belum diputuskan, jadi tidak boleh dikarang di kode |
| I4a-4 | **Pengajuan manual wajib No. Pelanggan** | Skema mewajibkan customer di setiap mapping. Pengajuan tanpa customer butuh desain admin memilih customer, belum ada |
| I4a-5 | **Akun menjadi VERIFIED saat mapping pertama terhubung**, dan tetap VERIFIED setelah unmapping | Phase 1 §B3.3. Mencabut status akun karena unmapping tidak diatur di dokumen mana pun |
| I4a-6 | **Customer yang sudah dipegang member lain:** pengajuan kedua dijawab 409 `STATE_CONFLICT` (`CUSTOMER_UNAVAILABLE`) dan percobaannya tercatat di audit. Belum ada kasus konflik | Indeks SK-6 hanya mengizinkan satu mapping aktif per customer. Kasus konflik menunggu hi-fi A-10–A-12 |
| I4a-7 | **Persetujuan admin tidak mengubah `match_method`**. Admin pemeriksa dicatat di `verified_by_admin_id` | `match_method` menjawab "lewat jalur apa member mengajukan", berguna untuk laporan. Siapa yang memverifikasi sudah punya kolom sendiri |
| I4a-8 | **Satu jawaban `NOT_FOUND`** untuk No. Pelanggan yang tidak ada, ada di perusahaan lain, atau customer yang dikecualikan | Mencegah member menebak data customer (anti-enumerasi) |
| I4a-9 | **Aturan OTP:** kunci per nomor setelah salah kode sebanyak `otp.max_attempts`, selama `otp.lock_seconds`; jeda kirim ulang; batas per jam; kode baru membatalkan kode lama; SMS dihitung kirim ulang (I4-3); `otp_token` sekali pakai | Phase 1 §B3.2, RG-8, I4-3 |
| I4a-10 | **Refresh token berotasi dan terikat perangkat.** Token lama yang dipakai ulang mencabut semua sesi perangkat itu dan tercatat di audit (`member_session.reuse_detected`) | Pola yang sama dengan admin (dokumen 17 §8.1) |
| I4a-11 | **Unggah bukti:** JPEG/PNG/WebP, maksimal 20 tiket aktif per member, URL bertanda tangan ke rute disk backend (setara presigned URL). Tiket kedaluwarsa yang tidak terpakai dihapus tiap jam (berkas dulu, lalu baris) | I4-4. Batas tiket mencegah pengisian disk |
| I4a-12 | **Dua field ditambahkan ke kontrak `AdminMappingDetail`:** `pending_approvals` (pengajuan checker yang menunggu) dan `document_request_message` (pesan yang dikirim ke member) | Layar butuh keduanya (A-03.4 dan A-03.6). Tanpa itu admin tidak tahu kenapa tombol nonaktif atau apa yang sedang diminta |
| I4a-13 | **Gambar bukti di admin lewat proksi BFF `/api/evidence/{id}`.** BFF meminta URL bertanda tangan ke backend (tercatat di audit), memeriksa origin URL sama dengan `API_BASE_URL`, lalu meneruskan byte gambar. CSP admin tidak diubah | CSP admin hanya mengizinkan gambar dari origin sendiri. Melonggarkan CSP lebih berisiko daripada proksi |
| I4a-14 | **Perbedaan layar A-03 dengan hi-fi** (§5) | Tidak ada field atau keputusan yang mendukung bagian itu |
| I4a-15 | **Batasan: database dengan perhitungan poin dijeda.** DO-nya belum punya accrual, jadi "Dampak jika disetujui" menunjukkan 0 poin. Setelah perhitungan dijalankan, DO dihitung langsung untuk member yang terhubung | Sesuai mesin poin I-3a. Dicatat agar admin tidak salah membaca angka 0 |

---

## 5. Perbedaan A-03 dengan hi-fi (I4a-14)

| Hi-fi | Yang dibangun | Alasan |
|---|---|---|
| Nomor pengajuan `MAP-2611-0087` | Judul memakai nama member; kolom pertama daftar memakai waktu diajukan | Kontrak tidak punya nomor pengajuan. Nomor tidak dikarang |
| Kolom "Hasil pemeriksaan" dan filter Jalur/Hasil pemeriksaan di daftar | Kolom "Penanda" (Tidak ada balasan, Konflik); filter hanya perusahaan dan kata kunci | Ringkasan daftar di kontrak tidak membawa hasil pemeriksaan |
| Target 1×24 jam berwarna merah | Hanya lama menunggu | OBD-36 belum diputuskan |
| Daftar customer lain dengan HP yang sama (A-03.8) | Peringatan HP bersama tanpa daftar | Belum ada endpoint. Menampilkan data customer lain juga butuh keputusan privasi |
| Kotak centang jenis dokumen (A-03.6) | Pesan bebas 5–500 karakter | Pilihan dokumen akan menjadi teks bisnis yang ditulis di kode |
| Pratinjau penolakan berisi alasan + penjelasan | Member hanya melihat label alasan; catatan admin internal | Endpoint member hanya mengirim label alasan |
| Batas waktu dokumen bisa dipilih di dialog | Mengikuti `mapping.document_due_days` | RM-3 menetapkan batas dari konfigurasi |
| "Buka kasus konflik" (A-03.7) | Tidak dibangun | Sesuai rencana 33 §2.3 |
| "Member menerima notifikasi" | Tidak disebut | Notifikasi baru di I-6 |

---

## 6. Pemeriksaan

### 6.1 Uji otomatis

| Uji | Hasil |
|---|---|
| `go test ./...` dengan PostgreSQL nyata | Lulus. Uji baru: `members` (7), `mapping` (8), `points` klaim (2) |
| `go vet` | Bersih |
| Uji SQL (`scripts/run_sql_tests.sh`, termasuk `test_0017.sql`) | 116 pemeriksaan lulus. Migrasi 0017 turun-naik berhasil |
| Uji mutasi penjaga I-4a (OTP, sesi, data scope, ambang, HP bersama, klaim, audit) | 22 dari 22 mutan mati. Satu mutan ekuivalen dikeluarkan (label alasan hanya ada pada mapping REJECTED) |
| Admin `tsc --noEmit`, `check:design` | Lulus |

### 6.2 Demo lokal (API 18080 + worker, DB `egafood_ui`, browser 1280×800)

1. Skrip mendaftarkan 4 member dan mengajukan 4 mapping (3 jalur No. Pelanggan dengan foto, 1 jalur HP yang dipakai 4 customer). Badge menu menunjukkan 4.
2. "Mulai dari yang terlama" membuka pengajuan pertama. Perbandingan data, foto (diperbesar lewat proksi), DO belum diklaim, dan pemeriksaan tampil.
3. Setujui C-01004 (+142.500 poin, di bawah ambang 200.000): halaman pindah ke pengajuan berikutnya dengan toast; badge 3.
4. C-06002 (+377.930 poin): tombol "Setujui dan ajukan", lalu detail menampilkan "Menunggu approver kedua" dengan tombol nonaktif. Admin kedua menyetujui lewat API: mapping `LINKED`, accrual pindah ke member.
5. Jalur HP bersama: tombol utama "Minta dokumen tambahan". Pesan kosong ditolak di layar; setelah diisi, pengajuan pindah ke tab Menunggu dokumen member.
6. Tolak dengan alasan "Lainnya" tanpa catatan ditolak di layar; setelah diisi, pengajuan `REJECTED`.
7. Cabut mapping C-06002: diajukan ke checker, lalu disetujui. Poin yang sudah tersedia tetap milik member.
8. Antrean kosong menampilkan A-03.10 dan badge menu hilang.
9. Proksi bukti tanpa sesi dijawab 401; ID tidak sah 404. Audit mencatat `customer_mapping.*` dan 6 akses `mapping_evidence.view`.

### 6.3 Masalah yang ditemukan dan sudah diperbaiki

- Kunci advisory mapping memakai teks gabungan yang tidak bisa diisi angka oleh pgx. Diganti `format('%s:%s', …)`.
- Pengajuan manual untuk customer yang dipegang member lain membatalkan transaksi, sehingga catatan audit percobaan ikut hilang. Kini transaksi di-commit, lalu 409 dikirim.
- Dua celah uji yang ditemukan uji mutasi ditutup: kode OTP lama diuji tepat setelah kirim kedua, dan pemeriksaan ulang status saat executor unmapping berjalan.
- Detail yang menunggu dokumen sempat menampilkan "tidak lagi menunggu verifikasi" sebagai alasan blokir. Kini menampilkan dampak.

---

## 7. Risiko dan batasan

| Hal | Dampak | Penanganan |
|---|---|---|
| OTP log-saja | Tidak bisa go-live | Menunggu OBD-20. Server produksi menolak berjalan dengan pengirim log |
| Penyimpanan bukti di disk | Tidak cocok untuk banyak server | Menunggu OBD-40. Produksi menolak `BLOB_DIR` |
| `membership.number_format` belum diputuskan | Pendaftaran gagal sampai kunci diisi | OBD-37 |
| Konflik customer belum punya alur | Pengajuan kedua hanya ditolak dan dicatat | Hi-fi A-10–A-12 |
| Aplikasi member belum ada | Alur member baru teruji lewat API | I-4b |

---

## 8. Persetujuan

**Disetujui** Product Owner pada 25 November 2026 ("Setujui semua"): hasil I-4a dan keputusan I4a-1 sampai I4a-15 sesuai usulan, termasuk perbedaan A-03 dengan hi-fi (§5). I4a-4, I4a-5, I4a-6, I4a-8, dan I4a-14 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:
1. Hasil I-4a (§1–§3) dan pemeriksaannya (§6).
2. Keputusan I4a-1 sampai I4a-15 (§4), termasuk perbedaan A-03 dengan hi-fi (§5). Yang perlu perhatian khusus:
   - **I4a-3:** pendaftaran menunggu format nomor membership (OBD-37);
   - **I4a-12:** dua field baru di kontrak;
   - **I4a-13:** gambar bukti lewat proksi BFF.

## 9. Langkah berikutnya (setelah disetujui)

1. Hi-fi M-09b dan A-14 (I4-7). Tidak dimulai sebelum Anda minta.
2. I-4b aplikasi Flutter. Izin unduhan Flutter SDK diminta di awal (I4-5).
