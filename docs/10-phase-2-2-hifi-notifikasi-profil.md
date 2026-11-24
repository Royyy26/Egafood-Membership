# EGAFOOD MEMBERSHIP & REWARDS — PHASE 2.2 (Bagian 7)
## Hi-Fi Kelompok 4: Notifikasi, Profil, dan Lainnya

**Tanggal:** 23 November 2026 · **Status:** DISETUJUI oleh Product Owner (23 Nov 2026), termasuk RN-1 sampai RN-7 (RN-4 tetap perlu tinjauan legal)
**Dasar:** Gaya hi-fi revisi 2 ([05](05-phase-2-2-hifi-cokelat-kemasan.md)), component library ([06](06-phase-2-2-component-library.md)), dan kelompok 1–3 ([07](07-phase-2-2-hifi-pendaftaran.md), [08](08-phase-2-2-hifi-beranda-transaksi.md), [09](09-phase-2-2-hifi-reward-penukaran.md)), semuanya sudah disetujui. Isi mengikuti wireframe Phase 2.1 (M-21, M-23), IA Phase 1 §9.1, dan aturan G-25, G-26, G-34, EC-A2, OBD-21, OBD-38.
**File:** [design/hifi-profil.html](../design/hifi-profil.html)

---

## 1. Layar (10)

| Kode | Layar / state | Isi utama | Wireframe low-fi |
|---|---|---|---|
| M-21 | Notifikasi · daftar | Dikelompokkan "7 hari terakhir" / "Lebih lama", 3 belum dibaca, "Tandai semua dibaca" | Ada |
| M-21 | Izin pemberitahuan dimatikan | Banner di atas daftar + "Aktifkan pemberitahuan" | — (baru) |
| M-21 | Kosong | Ilustrasi, jenis kabar yang akan datang, "Atur notifikasi" | — (state E di inventaris) |
| M-22 | Detail Promo | Banner, judul, periode, isi, "Cara kerjanya" 4 langkah, S&K, "Lihat reward" | — |
| M-23 | Profil · status akun pelanggan | Terhubung, Menunggu verifikasi, Ditangguhkan (dengan penjelasan) | Ada (status di catatan) |
| M-25 | Pengaturan | Pemberitahuan per jenis, keamanan (PIN, perangkat), nomor HP, hapus akun | — |
| M-26 | Bantuan & FAQ | 5 pertanyaan (satu terbuka), kartu "Masih butuh bantuan?", S&K | — |
| M-27 | Hapus akun · ada penukaran berjalan | Ditahan sampai penukaran selesai | — |
| M-27 | Hapus akun · peringatan | Akibat (poin hangus dengan angka nyata, akun pelanggan dilepas, riwayat dianonimkan) + centang | — |
| M-27 | Hapus akun · konfirmasi akhir | Dialog bahaya + kode verifikasi | — |

Sudah disetujui dan tidak digambar ulang: M-23 Profil utama (dokumen 05), dialog Keluar, M-28 offline dan error server, M-29 skeleton (library).

Tidak digambar: **Data profil** (menu di M-23). Belum ada aturan kolom mana yang boleh diubah member (lihat RN-6). **Distributor saya** (daftar jaringan, read-only) mengikuti pola daftar biasa.

Dengan kelompok ini, seluruh layar mobile M-01 sampai M-29 sudah punya hi-fi atau pola library, kecuali M-01 Splash (trivial) dan Data profil.

---

## 2. Keputusan desain

| # | Keputusan | Alasan |
|---|---|---|
| 1 | Notifikasi dikelompokkan "7 hari terakhir" / "Lebih lama"; setiap baris memuat tanggal dan jam | Wireframe memakai judul per tanggal, yang menghasilkan satu judul per notifikasi jika kabarnya jarang. Tanggal dikoreksi sesuai data contoh (dikirim 21 Nov, tertunda 12 Nov) |
| 2 | Notifikasi poin selalu menyebut perusahaan dan nomor dokumen; nomor dokumen tidak dipotong di tengah | Aturan proyek (sumber database) dan catatan wireframe (koreksi tidak boleh terasa sewenang-wenang) |
| 3 | Banner izin pemberitahuan muncul di daftar notifikasi, bukan sebagai pop-up | Member melihatnya tepat saat peduli dengan kabar; tidak memaksa |
| 4 | M-22 memakai ulang gambar banner Beranda | Member mengenali asal halaman. Semua isi dari admin, persentase dari aturan poin |
| 5 | Di Profil, status yang memengaruhi poin (Ditangguhkan) diberi kalimat penjelasan | Member tahu akibatnya tanpa membuka detail |
| 6 | Pengaturan memisahkan pemberitahuan HP dari kotak Notifikasi | Mematikan pemberitahuan tidak menghilangkan kabar; dijelaskan di bawah daftar |
| 7 | Bantuan: FAQ dulu, kontak di bawah, dengan saran menyertakan nomor DO atau nomor penukaran | Sebagian besar pertanyaan (poin tertunda) terjawab tanpa menghubungi tim |
| 8 | Hapus akun: dua konfirmasi + kode verifikasi; menyebut angka poin member, bukan kalimat umum | G-34 (konfirmasi ganda), OBD-38 (poin hangus jelas), keamanan (HP tidak terkunci di tangan orang lain) |
| 9 | Hapus akun ditahan jika ada penukaran berjalan | EC-A2 |

CSS: bagian 13 baru di `egafood-ui.css` (judul bagian pengaturan, langkah bernomor, FAQ terbuka-tutup, daftar akibat, banner promo besar, nomor dokumen tanpa patah). Tidak ada token, ikon, atau ilustrasi baru.

---

## 3. Pemeriksaan

| Butir | Hasil |
|---|---|
| Teks terpotong / keluar layar 360 dp | Tidak ada di 10 layar (dicek otomatis). Diperbaiki saat cek: nomor DO dan retur di notifikasi terpecah di tanda hubung; judul banner promo terlalu besar (4 baris → 3) |
| Kontras teks baru | Judul bagian 6,01 · catatan pengaturan 6,01 · periode promo 6,01 · langkah 6,57 · jawaban FAQ 6,57 · nilai baris 6,57 · "Tandai semua dibaca" 4,87 |
| Pembaca layar | FAQ memakai `aria-expanded`/`aria-controls`; switch `role="switch"` berlabel; banner promo dibaca sebagai satu gambar berlabel; dialog `role="alertdialog"`; titik belum dibaca berlabel |

Belum diuji: mode gelap, ukuran huruf sistem terbesar, lanskap.

---

## 4. Hal yang perlu keputusan

| # | Butir | Usulan (semua disetujui 23 Nov 2026) |
|---|---|---|
| RN-1 | Jenis pemberitahuan yang bisa dimatikan member | Tiga jenis: Poin dan transaksi, Penukaran, Promo dan info program. Kotak Notifikasi di aplikasi selalu menyimpan semua kabar |
| RN-2 | Pemberitahuan promo menyala atau mati saat pertama kali | **Mati** sampai member menyalakan (persetujuan pemasaran terpisah, sejalan UU PDP). Perlu konfirmasi legal/marketing |
| RN-3 | Hapus akun meminta kode verifikasi di langkah akhir | Ya. Biaya satu OTP per penghapusan kecil dibanding risiko poin hilang karena HP dipakai orang lain |
| RN-4 | Teks akibat hapus akun | "… hangus dan tidak bisa dikembalikan" (OBD-38), "2 akun pelanggan dilepas. Pembelian berikutnya tidak lagi menjadi poin.", "Riwayat transaksi tetap disimpan Egafood tanpa nama dan nomor HP Anda, untuk keperluan pembukuan." (G-25/TD-15). **Perlu tinjauan legal** |
| RN-5 | Pengelompokan notifikasi "7 hari terakhir" / "Lebih lama" | Ya |
| RN-6 | Layar **Data profil** | Ditambahkan ke inventaris sebagai M-23b setelah ada aturan kolom yang boleh diubah (usulan awal: nama toko, nama pemilik, dan alamat bisa diubah; kategori dan nomor HP hanya lewat admin) |
| RN-7 | Teks baru lainnya | "Pemberitahuan di HP dimatikan" + penjelasannya · "Belum ada notifikasi" + penjelasannya · "Atur notifikasi" · "Info program" · "Cara kerjanya" + 4 langkah · "Poin baru dari akun ini ditahan sementara. Hubungi tim Egafood." · teks Pengaturan · 5 pertanyaan FAQ dan jawaban pertama · "Masih butuh bantuan?" · "Selesaikan penukaran dulu" · "Sebelum menghapus akun" · "Hapus akun sekarang?" |

Bergantung keputusan lain:
- **OBD-21** (PIN untuk login harian) dan definisi **device management**: baris "Masuk dengan PIN" dan "Perangkat yang masuk" di Pengaturan. Tanpa keputusan, keduanya tidak masuk MVP.
- **Kanal kontak** "Hubungi tim Egafood" (WhatsApp, telepon, atau formulir) belum ditentukan. Ini juga tujuan semua tombol "Hubungi bantuan" sebelumnya.
- **Alur ganti nomor HP** belum dirancang; Pengaturan hanya menampilkan nomor.
- **OBD-04**: jawaban FAQ "setelah faktur terkait lunas" dan langkah 3 di M-22.
- **OBD-22**: kapan mapping menjadi Ditangguhkan (otomatis dari Accurate atau oleh admin).
- **CL-6**: isi S&K dan Kebijakan Privasi.
- Isi FAQ dan promo dikelola admin; teks di layar adalah contoh awal.

---

## 5. Persetujuan (23 Nov 2026: butir 1–2 disetujui)

1. Sepuluh layar hi-fi kelompok notifikasi, profil, dan lainnya.
2. Usulan RN-1 sampai RN-7.

## 6. Langkah berikutnya (setelah disetujui)

Seluruh hi-fi mobile selesai. Langkah berikutnya: **hi-fi web admin** (Next.js), mulai dari lima layar kunci yang sudah punya wireframe detail: A-01 Overview Dashboard, A-02 Database Management, A-03 Verifikasi Mapping, A-04 Detail DO, A-05 Antrean Redemption. Sebelum itu saya akan mengusulkan adaptasi design system untuk layar desktop (grid, tabel, filter, kepadatan) agar disetujui terpisah.
