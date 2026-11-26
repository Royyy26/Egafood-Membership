# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 17)
## Hi-Fi M-09b Dokumen Tambahan dan A-14 Transaksi Belum Diklaim

**Tanggal:** 26 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 26 November 2026, termasuk HD-1 sampai HD-13 sesuai usulan
**Dasar:**
- Rencana I-4 ([33](33-rencana-i4-member-mapping.md)), butir I4-7: hi-fi kecil untuk M-09b dan A-14 dibuat sebelum I-4b. A-14 dibangun di I-4b bersama aplikasi. Layar tanpa hi-fi tidak dibangun.
- I-4a ([34](34-implementasi-i4a-member-mapping.md)), disetujui 25 Nov 2026. Backend member, mapping, unggah bukti, klaim `mapping.reassign`, job `mapping.document_due`, dan layar A-03 sudah berjalan. Perilaku yang digambar dicek ke kode: `backend/internal/mapping/member.go` (`handleSubmitDocuments`, penyamaran No. Pelanggan), `executors.go` (job tiap jam, penanda "Tidak ada balasan"), `link.go` (auto-link lewat HP atau WhatsApp Accurate).
- RM-3 dan RM-4 ([13](13-phase-2-2-hifi-admin-mapping.md)): status "Menunggu dokumen member" dan kebutuhan layar M-09b.
- Wireframe A-14 (Phase 2.1, `wireframes/admin-lowfi-2.html`): per customer, tiga angka ringkasan, kolom "Mobile di Accurate", "Batas klaim", tombol "Ekspor untuk tim sales", catatan bahwa sistem tidak mengirim pesan ke customer yang belum menjadi member.
- Hi-fi yang sudah disetujui: Pendaftaran M-07c/M-09/M-10a ([07](07-phase-2-2-hifi-pendaftaran.md)), pola daftar + panel A-15 ([27](27-phase-2-2-hifi-admin-monitoring-do-tinjau.md)) dan A-29 ([31](31-phase-2-2-hifi-admin-approval.md)), status poin A-13 (dokumen 27 keputusan 3).
- Kontrak yang sudah ada: `GET /membership/customer-mapping/{link_id}`, `POST /uploads/mapping-evidence`, `POST /membership/customer-mapping/{link_id}/documents`, `GET /admin/delivery-orders` (`backend/api/openapi.yaml`). Izin `unclaimed:view`, `unclaimed:approve`, dan `unclaimed:export` di `backend/api/permissions.yaml`.

**File:**
- [design/hifi-dokumen-tambahan.html](../design/hifi-dokumen-tambahan.html) (M-09b, aplikasi member)
- [design/hifi-admin-belum-diklaim.html](../design/hifi-admin-belum-diklaim.html) (A-14, web admin)

Belum ada kode yang diubah. M-09b hanya memakai kontrak yang sudah ada. Endpoint A-14 (§4) dan perubahan HD-13 disetujui sebagai rancangan; OpenAPI dan kode diubah saat layarnya dibangun di I-4b.

---

## 1. Frame M-09b (6, aplikasi member)

| Kode | Frame | Isi utama |
|---|---|---|
| M-09b.1 | Beranda · dokumen diminta | Varian kartu aksi M-10a: "Tim Egafood meminta dokumen tambahan", No. Pelanggan disamarkan, perusahaan, batas kirim, tombol "Lihat permintaan" |
| M-09b.2 | Status pengajuan · dokumen diminta | Pesan admin apa adanya, "Kirim sebelum …", timeline dengan langkah "Kirim dokumen tambahan", tombol "Kirim dokumen" |
| M-09b.3 | Kirim dokumen · sedang mengunggah | Ringkasan permintaan (bisa dibuka penuh), 1–3 foto dengan progres per foto, catatan opsional 0/500, tombol nonaktif selama unggahan berjalan |
| M-09b.4 | Kirim dokumen · error | Foto ditolak (lebih dari 5 MB atau jenis salah) sebagai ubin merah + petunjuk; snackbar gagal kirim karena jaringan dengan "Coba lagi" |
| M-09b.5 | Dokumen terkirim | Konfirmasi sekali tampil, timeline: dokumen dikirim, verifikasi berjalan |
| M-09b.6 | Tidak bisa dikirim | Dialog saat backend menjawab 409 karena pengajuan sudah kembali ke antrean (lewat batas) atau sudah diputuskan |

Setelah dokumen terkirim, atau bila batas lewat tanpa balasan, member melihat M-09 "menunggu verifikasi" yang sudah disetujui (dokumen 07). Tidak ada layar baru untuk itu.

## 2. Frame A-14 (5, semua 1280 × 800)

| Kode | Frame | Isi utama |
|---|---|---|
| A-14.1 | Daftar per customer | Empat angka ringkasan, cari, filter perusahaan, HP di Accurate, batas klaim; tabel per customer urut batas klaim terdekat; kolom pengajuan mapping |
| A-14.2 | Customer dipilih · HP kosong | Panel: peringatan DO yang berakhir hari ini, total potensi, data Accurate, catatan akibat HP kosong bagi auto-link, 5 DO dengan batas terdekat, buka di Monitoring DO |
| A-14.3 | Customer dipilih · sedang diajukan | Panel dengan pengajuan mapping yang sedang berjalan dan tautan ke A-03 |
| A-14.4 | Ekspor untuk tim sales | Dialog: jumlah baris sesuai filter, daftar kolom, tanpa data kontak, tercatat di audit log |
| A-14.5 | Kosong · Management | Pencarian tanpa hasil; tanpa tombol Ekspor karena Management hanya punya `unclaimed:view` |

## 3. Koreksi terhadap wireframe dan hi-fi sebelumnya

| Wireframe atau hi-fi | Hi-fi ini | Alasan |
|---|---|---|
| M-09 menampilkan No. Pelanggan utuh (`CUST-00125`) | No. Pelanggan disamarkan (`C-0•••02`) sampai terhubung | Mengikuti perilaku API member sejak I-4a (`maskNo`). Mencegah enumerasi nomor pelanggan |
| A-03.6 (dokumen 13) menulis "Toko Makmur menerima notifikasi" | Jalan masuk M-09b adalah kartu Beranda dan Profil (M-23) | Notifikasi baru ada di I-6. Teks A-03 yang sudah dibangun juga tidak menjanjikan notifikasi (I-4a) |
| A-14 kolom "Mobile di Accurate" | "HP di Accurate", berisi Ada atau Kosong | Auto-link memakai HP **atau** WhatsApp Accurate (`link.go`). Nomornya sendiri tidak perlu tampil (HD-9) |
| A-14 kolom "Batas klaim" | "Batas klaim terdekat" + sisa hari | Satu customer punya beberapa DO dengan batas berbeda. Yang menentukan prioritas adalah batas yang paling cepat habis |
| A-14 tiga angka ringkasan | Empat: tambah "Batas klaim ≤ 14 hari" | Angka yang membuat daftar bisa ditindaklanjuti hari ini (HD-7) |
| A-14 tombol "Lihat" per baris | Klik baris membuka panel (pola A-15/A-29) | Konsisten dengan layar daftar lain |
| Izin `unclaimed:approve` ("Assign atau tolak") | Tidak dipakai di A-14 | Klaim hanya lewat mapping (HD-6) |

## 4. Usulan endpoint A-14 (dibuat di I-4b)

### 4.1 `GET /admin/unclaimed` (baru)

`x-permission: unclaimed:view`, `x-data-scope: true`. Satu baris per customer Accurate (`accurate_database_id` + `accurate_customer_id`) yang punya accrual `UNCLAIMED`. DO yang sudah `EXPIRED_UNCLAIMED` tidak dihitung.

| Parameter | Isi |
|---|---|
| `page`, `page_size`, `database_id` | Sama dengan daftar admin lain |
| `q` | Nama customer atau No. Pelanggan, 2–100 karakter |
| `phone` | `PRESENT` atau `MISSING` (HP atau WhatsApp E.164 di Accurate) |
| `deadline_within_days` | 1–365; hanya customer dengan batas klaim terdekat dalam rentang ini |

Urutan tetap: `nearest_claim_deadline` naik, lalu `potential_points` turun.

| Field baris | Sumber |
|---|---|
| `company` (`CompanyRef`), `accurate_customer_id`, `customer_no`, `customer_name`, `customer_category`, `customer_synced_at` | `accurate_customers` |
| `has_phone` (boolean) | `mobile_phone_e164` atau `whatsapp_no_e164` terisi. Nomor tidak dikirim |
| `delivery_orders`, `potential_points`, `oldest_trans_date`, `nearest_claim_deadline` | Agregat `point_accruals` (`state = 'UNCLAIMED'`, `target_points`, `claim_deadline`) + `delivery_orders.trans_date` |
| `open_mappings` (array `{id, status}`) | Mapping `PENDING_VERIFICATION` atau `WAITING_MEMBER_DOCUMENT` untuk customer ini. Lebih dari satu berarti konflik |

`meta` = `PageMeta` + `summary {customers, delivery_orders, potential_points, near_deadline_customers, near_deadline_delivery_orders}`. Ringkasan mengikuti cakupan dan filter `database_id`, tanpa `q` (sama dengan angka tab A-03). "Dekat batas" memakai `unclaimed.deadline_warning_days` (HD-7).

### 4.2 Filter `accurate_customer_id` di `GET /admin/delivery-orders` (perluasan)

Wajib bersama `database_id`. Dipakai panel A-14 (5 DO terdekat: `point_status=UNCLAIMED`, urut tanggal DO) dan tombol "Buka di Monitoring DO". A-03 juga bisa memakainya untuk mengganti pencarian lewat `q` = No. Pelanggan, yang bisa ikut mencocokkan nomor DO.

### 4.3 `GET /admin/unclaimed/export` (baru)

`x-permission: unclaimed:export`. Parameter sama dengan §4.1. CSV UTF-8, satu baris per customer, kolom sesuai dialog A-14.4, **tanpa** nomor HP, WhatsApp, email, dan alamat. Ditulis ke audit log (`unclaimed.export`: admin, filter, jumlah baris) sebelum file dikirim.

### 4.4 Pengaturan baru

| Key | Isi | Nilai demo |
|---|---|---|
| `unclaimed.deadline_warning_days` | Batas hari untuk warna kuning dan angka ringkasan "Batas klaim ≤ N hari" | 14 (hanya di seed `dev-local/`) |

Diisi Super Admin di Konfigurasi sistem (A-32). Bila belum diisi, angka ringkasan keempat dan warna kuning tidak tampil. Warna merah (berakhir hari ini atau besok) tidak memakai pengaturan.

## 5. Keputusan desain

| Kode | Keputusan | Alasan |
|---|---|---|
| HD-1 | **Kartu Beranda varian "dokumen diminta"** berwarna kuning seperti "menunggu", tetapi dengan tombol "Lihat permintaan" | Member harus berbuat sesuatu (prinsip P2). Sampai I-6, ini satu-satunya pemberitahuan |
| HD-2 | **Langkah "Kirim dokumen tambahan" di timeline tanpa tanggal.** API member tidak diperluas | Waktu permintaan tidak ada di kontrak member. Yang penting bagi member adalah batasnya, dan batas itu sudah ada (`due_at`) |
| HD-3 | **Foto diunggah begitu dipilih.** Tombol Kirim hanya mengirim `upload_ids`, nonaktif selama ada unggahan berjalan atau gagal. Label tombol menyebut jumlah foto | Kirim menjadi cepat. Member tidak salah mengira foto yang gagal ikut terkirim |
| HD-4 | **Aplikasi tidak mengunci tombol dan tidak menghitung mundur saat `due_at` lewat.** Status dari backend yang menentukan; 409 ditangani dialog M-09b.6 | Backend menerima kiriman sampai job tiap jam memindahkan status. Kunci di aplikasi akan bertentangan dengan backend dan jam ponsel bisa salah |
| HD-5 | **"Dokumen terkirim" tampil sekali**, lalu layar status kembali ke M-09 biasa | API member tidak menyimpan riwayat langkah. Layar tidak menampilkan langkah yang tidak bisa dimuat ulang |
| HD-6 | **A-14 hanya untuk melihat.** Tidak ada "assign ke member" atau "tolak". `unclaimed:approve` tidak dipakai | Klaim punya aturan sendiri (masa klaim, ambang, approver kedua, MP-6) dan semuanya lewat mapping A-03. Jalur kedua akan melewati pemeriksaan kepemilikan |
| HD-7 | **Per customer, urut batas klaim terdekat.** Merah: berakhir hari ini atau besok. Kuning: dalam `unclaimed.deadline_warning_days` (§4.4) | Pertanyaan yang dijawab layar ini: "siapa yang poinnya akan hangus duluan". Angka 14 hari adalah data bisnis, jadi masuk konfigurasi |
| HD-8 | **Endpoint baru dan filter baru** sesuai §4 | `/admin/unclaimed` sudah ada di outline dokumen 19 tetapi belum punya isi |
| HD-9 | **HP di Accurate hanya Ada atau Kosong.** Nomornya tidak dikirim ke layar | Admin cukup tahu apakah customer bisa terhubung otomatis. Data kontak orang yang belum menjadi member tidak perlu disebar |
| HD-10 | **Ekspor CSV tanpa data kontak, tercatat di audit log** | Wireframe menyebut tidak ada dasar persetujuan komunikasi. Tim sales memakai kontak dari Accurate, tempat data itu memang dikelola |
| HD-11 | **"Potensi poin" diberi label "dengan aturan umum (MP-5)"** | Poin akhir dihitung ulang dengan kategori member saat diklaim. Angka admin bisa berbeda dari yang diterima member |
| HD-12 | **Izin mengikuti `permissions.yaml`:** lihat untuk Super Admin, Membership Admin, Finance, Management; ekspor untuk Super Admin, Membership Admin, Finance | Sudah sesuai RBAC Phase 1. Tombol Ekspor disembunyikan tanpa `unclaimed:export` |
| HD-13 | **Kirim ulang dokumen dengan `upload_ids` yang sama dijawab 200, bukan 409** (perubahan backend kecil, dibuat di I-4b): bila semua `upload_ids` di permintaan sudah terpakai untuk mapping ini oleh member yang sama, backend mengembalikan status mapping saat ini tanpa menulis apa pun | `POST …/documents` belum mendukung Idempotency-Key. Bila jawaban kiriman pertama hilang di jaringan dan member menekan "Coba lagi", backend menjawab 409 dan aplikasi akan salah menampilkan dialog "lewat batas" (M-09b.6). Tiket unggah sekali pakai sudah menjadi kunci yang aman |

## 6. Pemeriksaan

- Semua teks member dan admin dalam bahasa Indonesia, tanpa nama perusahaan di kode. Nama, perusahaan, nomor, tanggal, dan angka di frame hanya contoh.
- Semua field M-09b ada di kontrak (`MemberCustomerLink.document_request`, `UploadTicket`, batas 1–3 foto, 5 MB, JPG/PNG/WebP, catatan maksimal 500).
- Field A-14 ditandai sebagai usulan (§4). Semua sumbernya sudah ada di skema (`point_accruals`, `accurate_customers`, `membership_customer_mappings`); tidak perlu migrasi tabel.
- Aksesibilitas: ubin foto punya label hapus/batal, error memakai `role="alert"`, status unggah memakai `role="status"`, dialog 409 memakai `alertdialog`. Status tidak hanya dibedakan warna (ikon + teks: "Kosong", "Berakhir hari ini").
- Diperiksa di browser (server desain lokal): 6 frame ponsel dan 5 frame 1280 × 800, tanpa teks terpotong.

## 7. Hal yang perlu keputusan

| Kode | Pertanyaan | Usulan |
|---|---|---|
| HD-1–HD-5 | Alur M-09b | Setujui |
| HD-6 | A-14 hanya lihat, `unclaimed:approve` tidak dipakai | Setujui. Izinnya dibiarkan di katalog sampai ada kebutuhan lain |
| HD-7 | Pengaturan `unclaimed.deadline_warning_days` | Setujui. Nilai sebenarnya diisi Super Admin |
| HD-8 | Endpoint dan filter §4 | Setujui sebagai rancangan, dibuat di I-4b |
| HD-9, HD-10 | Tanpa nomor HP di layar dan di ekspor | Setujui. Bila tim sales memang butuh nomor di file, perlu keputusan terpisah tentang dasar pemrosesan data |
| HD-11, HD-12 | Label MP-5 dan izin | Setujui |
| HD-13 | Perubahan perilaku `POST /membership/customer-mapping/{link_id}/documents` untuk kiriman ulang | Setujui. Ini mengubah perilaku backend I-4a, jadi butuh persetujuan; tanpa itu aplikasi tidak bisa membedakan "sudah terkirim" dari "lewat batas" setelah jaringan putus |

## 8. Persetujuan

**Disetujui** Product Owner pada 26 November 2026 ("Setujui semua"): hi-fi M-09b (6 frame) dan A-14 (5 frame), usulan endpoint §4, dan keputusan HD-1 sampai HD-13 sesuai usulan. HD-6, HD-9, HD-10, dan HD-13 dicatat sebagai aturan di [03 §12](03-phase-2-1-ux-foundation.md).

## 9. Langkah berikutnya

1. I-4b: pemasangan Flutter SDK (minta izin unduh dulu, I4-5), aplikasi kelompok pendaftaran M-02–M-10a termasuk M-09b, endpoint §4, perubahan HD-13, dan layar A-14. Satu demo dan satu persetujuan. Tidak dimulai sebelum Anda minta.
