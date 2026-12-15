# 52 — Rencana OTP nyata (WhatsApp + SMS)

Status: **O-1–O-5 disetujui ("Setujui semua", 15 Des 2026)**. OT-2–OT-4 dibangun lebih dulu karena tidak bergantung penyedia; OT-1 menunggu penyedia dan dokumentasi API-nya. Menutup OBD-20 / G-30.

## 1. Kondisi sekarang

- Alur OTP sudah lengkap: kirim, verifikasi, batas percobaan, jeda kirim ulang, batas per jam (pengaturan `otp.*`), tombol "Kirim lewat SMS".
  Saluran yang ada: `PRIMARY` (WhatsApp) dan `SMS`.
- Yang belum ada hanya **pengirimnya**. `OtpSender` saat ini hanya `logSender`, yang menulis kode ke log server dan ditolak di produksi.
  Akibatnya member sungguhan tidak bisa daftar atau memakai lupa kata sandi.
- Kalau pengiriman gagal, API mengembalikan error umum 500. Jeda kirim ulang dan kuota per jam tetap terpakai.

## 2. Keputusan yang dibutuhkan dari Egafood

| No | Pertanyaan | Usulan |
|----|------------|--------|
| O-1 | Penyedia | **Satu penyedia (agregator) untuk WhatsApp + SMS**: satu kontrak, satu integrasi. Pilihan lain: WhatsApp Business Platform Meta langsung, ditambah gateway SMS terpisah (dua kontrak, dua integrasi). |
| O-2 | Cadangan SMS | **Dipertahankan.** Tombol sudah ada; SMS dipakai bila WhatsApp tidak masuk. |
| O-3 | Pemilik akun | **Egafood**: akun penyedia, nomor pengirim WhatsApp, verifikasi bisnis, dan tagihan atas nama Egafood. |
| O-4 | Nomor tujuan | **Hanya nomor seluler Indonesia (+62).** Mencegah penyalahgunaan SMS ke nomor luar negeri yang mahal. Sekarang semua nomor E.164 diterima, jadi ini perubahan aturan. |
| O-5 | Kirim gagal | **Tidak memakai jeda kirim ulang, tetapi tetap dihitung dalam batas per jam.** Member bisa langsung mencoba SMS; penyalahgunaan tetap dibatasi. |

Biaya per pesan dan syarat penyedia belum diketahui. Angkanya mengikuti penawaran penyedia yang dipilih.

## 3. Yang perlu disiapkan Egafood (setelah O-1)

1. Akun penyedia dan dokumentasi API-nya. Integrasi ditulis mengikuti dokumentasi resmi; endpoint tidak dikarang.
2. Nomor WhatsApp pengirim yang terverifikasi, dan template pesan OTP (kategori autentikasi) yang sudah disetujui.
   Contoh isi: "Kode verifikasi Anda: {kode}. Berlaku {menit} menit. Jangan berikan kode ini kepada siapa pun."
3. Kredensial API diserahkan lewat berkas di VPS, bukan lewat chat, dan tidak masuk repo.

## 4. Tahap pembangunan (setelah O-1–O-5 disetujui dan dokumentasi tersedia)

| No | Pekerjaan |
|----|-----------|
| OT-1 | Pengirim HTTP untuk penyedia terpilih di balik `OtpSender`. `OTP_SENDER=<penyedia>` diizinkan di produksi; kredensial hanya dari env. Timeout 10 detik. Kode OTP tidak pernah ditulis ke log; nomor di log disamarkan. `logSender` tetap hanya untuk dev/staging. |
| OT-2 | Gagal kirim: respons `503 OTP_SEND_FAILED` dengan pesan jelas, `otp_requests.provider = FAILED`, dan aturan O-5. Kontrak OpenAPI diperbarui. |
| OT-3 | Validasi nomor +62 (O-4) untuk semua tujuan OTP. |
| OT-4 | Aplikasi: saat gagal, tampilkan "Kode belum terkirim" beserta tombol coba lagi dan "Kirim lewat SMS". Teks saluran mengikuti saluran yang benar-benar dipakai. |
| OT-5 | Uji otomatis memakai server penyedia tiruan (sukses, gagal, timeout). Lalu uji di staging dengan satu nomor milik pengguna. |
| OT-6 | Deploy ke VPS, isi env produksi, dan pantau log kirim OTP. |

Laporan pengiriman (webhook status terkirim/dibaca) **tidak** masuk tahap ini, supaya tetap sederhana. Bisa ditambah nanti.
