# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-4
## Rencana Tahap I-4: Member, Pendaftaran, Mapping, dan Klaim

**Tanggal:** 25 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 25 November 2026, termasuk I4-1 sampai I4-10

**Dasar:**
- Roadmap [17 §12](17-phase-3-1-arsitektur-teknis.md): I-4 Member berisi OTP (log-saja), pendaftaran, mapping dan verifikasi admin (A-03), serta aplikasi member kelompok pendaftaran. Butuh OBD-20 sebelum go-live.
- Hi-fi yang disetujui:
  - pendaftaran M-02–M-10a dan state wajibnya ([07](07-phase-2-2-hifi-pendaftaran.md));
  - A-03 Verifikasi mapping ([13](13-phase-2-2-hifi-admin-mapping.md), RM-1–RM-7).
- Tugas yang ditunda ke I-4 oleh tahap sebelumnya:
  - klaim UNCLAIMED dan job `mapping.reassign` ([26](26-implementasi-i3a-mesin-poin.md) I3a-7);
  - A-14 Belum diklaim ([29](29-rencana-i3b-layar-transaksi-program.md) §4, [32](32-implementasi-i3b2-program-aktivasi.md) §7);
  - tautan nama member ([30](30-implementasi-i3b1-transaksi.md) I3b1-16).
- Kondisi saat ini (dicek 25 Nov 2026):
  - **Kontrak sudah ada di `openapi.yaml`, kode belum.** Ada 21 path member (auth, perangkat, profil, mapping, unggah) dan 7 path admin mapping.
  - **Skema sudah ada:** `member_users`, `memberships`, `member_sessions`, `member_devices`, `otp_requests`, `membership_customer_mappings`, `mapping_evidence`, `mapping_history` (0005), `upload_tickets` (0010).
  - **Izin sudah ada:** `mappings:*`, `mappings.claim:approve`, `mappings.unlink:*`.
  - **Kunci konfigurasi sudah ada:** `otp.*`, `mapping.*`, `uploads.ticket_ttl_minutes`.
  - **Mesin poin:** evaluasi sudah membaca mapping `LINKED`, tetapi fungsi klaim belum ada (hanya `ClaimDeadline` dan `Claimable`).
  - **Belum ada folder `mobile/`.** **Flutter SDK belum terpasang** di komputer ini.

---

## 1. Ringkasan

I-4 terlalu besar untuk satu demo, jadi dibagi dua. Masing-masing diakhiri demo dan persetujuan.

| Bagian | Isi | Hasil yang bisa didemokan |
|---|---|---|
| **I-4a Backend member dan A-03** | API member (OTP, daftar, masuk, sesi, profil, mapping, unggah bukti); klaim poin saat mapping terhubung; `mapping.reassign`; API dan layar admin A-03 | Member didaftarkan lewat skrip API; mapping otomatis dan manual; admin memverifikasi di A-03; poin UNCLAIMED pindah ke member |
| **I-4b Aplikasi member kelompok pendaftaran** | Proyek Flutter `mobile/`, tema dari token desain, layar M-02–M-10a beserta state wajib | Alur daftar sampai status mapping di aplikasi |

Di antara keduanya ada **hi-fi kecil** (I4-7) untuk layar yang belum digambar: M-09b dan A-14.

---

## 2. I-4a Backend member dan A-03

### 2.1 Backend member (kontrak dokumen 19 §3.1)

| Kelompok | Endpoint | Catatan |
|---|---|---|
| OTP dan masuk | `POST /auth/send-otp`, `/verify-otp`, `/register`, `/login`, `/refresh`, `/logout`; `GET /auth/devices`, `DELETE /auth/devices/{id}` | Pengirim OTP lewat antarmuka `OtpSender`. Implementasi log-saja (I4-2). Batas masa berlaku, percobaan, dan jeda dibaca dari `otp.*`. Respons `send-otp` sama untuk nomor terdaftar maupun belum (RG-6). Refresh token berotasi dan terikat perangkat |
| Profil | `GET /membership/profile` | `PATCH` tetap terblokir RN-6 |
| Mapping member | `GET /membership/customer-mapping`, `/{link_id}`; `POST /membership/link-customer/phone-candidates`, `/link-customer/phone`, `/link-customer`, `/customer-mapping/manual-request`, `/customer-mapping/{link_id}/documents`; `POST /uploads/mapping-evidence` | Aturan TD-24, TD-26, TD-27, RG-7, RG-9, RM-3, RM-4. Hubungkan otomatis hanya bila `mapping.auto_link_enabled`. Batas customer per HP dari `mapping.shared_phone_max_customers` |
| Perangkat | `POST /devices/push-token` | Disimpan saja. Pengiriman notifikasi di I-6 |

### 2.2 Klaim dan pemindahan poin

| Hal | Isi |
|---|---|
| **Klaim saat mapping `LINKED`** | Accrual `UNCLAIMED` customer itu yang masih dalam tenggat klaim (`Claimable`) dipindahkan ke member, dengan jejak ledger dan audit (I3a-7). Yang lewat tenggat tidak diklaim |
| **Ambang klaim (RM-2)** | Bila total poin yang diklaim melebihi `mapping.claim_approval_threshold_points`, persetujuan admin pertama menjadi pengajuan `MAPPING_CLAIM_ABOVE_THRESHOLD`. Executor menjalankan klaim setelah checker setuju. Bila kunci belum diisi: 409 `SETTING_REQUIRED` |
| **Unmapping** | Pengajuan `UNMAPPING` (`POST /admin/customer-mappings/{id}/unlink`). Executor mencabut mapping lalu menjalankan job `mapping.reassign` untuk DO customer itu |

### 2.3 Admin A-03 (hi-fi 13, kontrak dokumen 19 §3.2)

- Endpoint:
  - `GET /admin/customer-mappings`, `/{id}`;
  - `POST /{id}/approve`, `/reject`, `/request-documents`, `/unlink`;
  - `GET /admin/mapping-evidence/{id}/url`.
- Layar `/mapping/verifikasi` (menu Customer mapping › Verifikasi mapping): tab antrean dan "Menunggu dokumen member", detail dengan perbandingan dan bukti, serta dialog Setujui, Tolak, dan Minta dokumen. Ada juga state ambang, HP bersama, dan data Accurate tidak terbaru (A-03.1–A-03.10).
- Batas balasan dokumen dibaca dari `mapping.document_due_days`. Pengajuan yang lewat batas kembali ke antrean dengan penanda "Tidak ada balasan" (RM-3).
- Tautan "Buka kasus konflik" (A-03.7) **tidak** dibangun karena layar konflik (A-10–A-12) belum ada hi-fi-nya. Konflik hanya ditandai di detail.

### 2.4 Uji I-4a

- Uji Go per endpoint dengan PostgreSQL nyata:
  - batas OTP dan penguncian;
  - anti-enumerasi;
  - rotasi refresh token dan penggunaan ulang token lama;
  - data scope admin;
  - maker ≠ checker untuk ambang klaim dan unmapping;
  - klaim di dalam dan di luar tenggat;
  - reassign setelah unmapping.
- Uji SQL bila ada migrasi baru.
- Uji mutasi pada penjaga keamanan: OTP, sesi, data scope, dan ambang.
- Demo: skrip API di `dev-local/` mendaftarkan member contoh. Admin memverifikasi di A-03 lewat browser 1280×800.

---

## 3. I-4b Aplikasi member kelompok pendaftaran

- Proyek Flutter di `mobile/` sesuai [17 §3–§4](17-phase-3-1-arsitektur-teknis.md): Riverpod, go_router, dio, dan flutter_secure_storage.
- Token warna dan tipografi diterjemahkan dari `egafood-ui.css` ke `ThemeData`.
- Layar:
  - M-02 (3 slide), M-03, M-04 (termasuk kedaluwarsa dan terkunci), M-05, M-06 (tiga kategori);
  - M-07, M-07b, M-07c, M-08 (termasuk tidak ditemukan dan konflik);
  - M-09 (menunggu, ditolak, terhubung), M-09b, M-10a (dua keadaan).
  - Beranda lengkap (saldo, reward, promo) dibangun di I-6. M-10a hanya menampilkan kartu status mapping.
- Client API Dart di-generate dari `openapi.yaml` (17 §4). Tidak ditulis tangan.
- Pemeriksaan visual: build web Flutter dibuka di browser pane dengan ukuran ponsel (I4-5).

---

## 4. Yang tidak termasuk I-4

| Hal | Alasan dan tahap |
|---|---|
| A-07–A-09 Member admin (daftar, detail, suspend, ganti kategori) | Belum ada hi-fi. Usulan hi-fi setelah I-4a |
| A-10–A-12 Konflik dan duplikat mapping, riwayat mapping | Belum ada hi-fi |
| Pengiriman OTP nyata (WhatsApp/SMS) | OBD-20 belum diputuskan. Hanya antarmuka dan log |
| Notifikasi push dan pesan ke member | I-6 (outbox + FCM) |
| `PATCH /membership/profile`, pemulihan akun, PIN | RN-6, alur pemulihan, OBD-21 belum diputuskan |
| `/content/terms`, `/privacy` | Sumber konten belum diputuskan. Teks S&K di M-06 memakai penanda |
| Build Android, rilis Play Store | I-7/I-8 |

---

## 5. Hal yang perlu keputusan

| No | Butir | Usulan |
|---|---|---|
| I4-1 | **Pembagian:** I-4a (backend member + A-03), hi-fi kecil (I4-7), lalu I-4b (aplikasi Flutter), masing-masing dengan demo dan persetujuan | Ya. Backend dan A-03 bisa diuji penuh tanpa aplikasi |
| I4-2 | **OTP log-saja:** kode OTP ditulis ke log server dan hanya diizinkan bila `APP_ENV` bukan produksi; server produksi menolak berjalan dengan pengirim log | Ya, sesuai 17 §1 (OBD-20: implementasi log-saja untuk dev/staging). Pengirim nyata dipasang setelah OBD-20 |
| I4-3 | **RG-3 (masih terbuka sejak dokumen 07):** "Kirim lewat SMS" ikut menunggu jeda kirim ulang (dihitung sebagai kirim ulang) | Ya. Lebih aman dari penyalahgunaan dan biaya SMS. Bila tidak disetujui, tombol SMS aktif sejak awal tetapi tetap dibatasi laju |
| I4-4 | **Penyimpanan bukti foto:** antarmuka `BlobStore`. Untuk dev/staging: folder privat di disk server (di luar folder yang disajikan), diakses lewat URL bertanda tangan HMAC berumur pendek dari backend. Penyimpanan objek (S3-compatible) dipasang setelah OBD-40 | Ya. Sesuai 17 §8 (bukti privat, URL bertanda tangan) tanpa memilih penyedia lebih dulu |
| I4-5 | **Pemasangan Flutter SDK untuk I-4b.** Unduhan resmi dari flutter.dev sekitar 1–2 GB, dipasang di folder pengguna. Pemeriksaan visual memakai build web; Android SDK dan emulator belum dipasang | Minta izin Anda sebelum mengunduh, saat I-4b dimulai. Tidak dibutuhkan untuk I-4a |
| I4-6 | **Klaim di atas ambang** memakai `MAPPING_CLAIM_ABOVE_THRESHOLD` yang sudah ada. Mapping tetap PENDING sampai checker memutuskan. Bila ditolak checker, mapping kembali ke antrean A-03 dengan catatan penolakan | Ya. Mapping tanpa klaim akan membingungkan member (RM-2) |
| I4-7 | **Hi-fi kecil sebelum I-4b:** M-09b (pesan admin + unggah dokumen, RM-4) dan A-14 Transaksi belum diklaim. A-14 dibangun di I-4b bersama aplikasi | Ya. Keduanya belum pernah digambar, dan layar tanpa hi-fi tidak dibangun |
| I4-8 | **Nama member di A-13, A-04, A-15 tetap bukan tautan** sampai A-08 Detail member ada | Ya (melanjutkan I3b1-16) |
| I4-9 | **Data contoh member** dibuat lewat API (skrip di `dev-local/`, tidak di-commit), bukan seed SQL | Ya. Alur daftar ikut teruji |
| I4-10 | **Uji mutasi I-3b2 yang tertunda** (32 §6) dikerjakan di awal I-4a, sebelum kode baru | Ya. Celah uji yang tertinggal lebih murah ditutup sekarang |

---

## 6. Risiko

| Risiko | Dampak | Penanganan |
|---|---|---|
| OBD-20 belum diputuskan | Tidak ada OTP nyata, sehingga pendaftaran tidak bisa dipakai di produksi | Antarmuka `OtpSender` dan uji kontrak. Go-live tetap menunggu OBD-20 |
| Aturan pencocokan HP (TD-24, TD-26) diuji dengan data fixture | Format HP di Accurate asli bisa berbeda | Normalisasi HP diuji dengan banyak format. Diperiksa lagi di I-7 |
| Klaim memindahkan poin yang sudah ada | Salah pindah berdampak ke saldo member | Ambang + checker, jejak ledger, uji rekonsiliasi saldo setelah klaim dan reassign |
| Flutter belum terpasang | I-4b tertunda bila pemasangan gagal | Tidak memblokir I-4a. Pemasangan dicoba di awal I-4b |
| Penyimpanan di disk server | Tidak cocok untuk banyak server | Hanya untuk dev/staging (I4-4). Produksi menunggu OBD-40 |

---

## 7. Persetujuan

**Disetujui** Product Owner pada 25 November 2026 ("Setujui semua"): rencana I-4 dan keputusan I4-1 sampai I4-10 sesuai usulan. I4-2, I4-3 (jawaban RG-3), dan I4-6 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:
1. Rencana I-4: pembagian I-4a, hi-fi kecil, dan I-4b (§1–§3), serta batas cakupan (§4).
2. Keputusan I4-1 sampai I4-10 (§5). Yang perlu perhatian khusus:
   - **I4-3** menjawab RG-3 yang masih terbuka;
   - **I4-4** menentukan penyimpanan bukti sementara;
   - **I4-5** butuh izin unduhan nanti.

## 8. Langkah berikutnya (setelah disetujui)

1. Uji mutasi I-3b2 (I4-10).
2. Membangun I-4a, lalu demo dan laporan untuk persetujuan.
3. Hi-fi M-09b dan A-14 (I4-7). Tidak dimulai sebelum I-4a disetujui.
