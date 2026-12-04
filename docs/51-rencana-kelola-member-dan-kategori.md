# 51. Rencana: menu Kelola Member, kategori yang bisa diatur, dan ikon

Status: **disetujui** Product Owner 4 Des 2026 ("Setujui semua"): KM-1–KM-6, Q-1–Q-3 sesuai usulan.

## Permintaan

1. Menu baru di sidebar untuk mengelola member. Isinya: revenue per member, poin yang berhasil dikumpulkan, dan kategori member.
2. Kategori bisa ditambah, diubah, dan dihapus (CRUD), sekaligus dipakai untuk memfilter data.
3. Tombol teks "Tampilkan" diganti ikon mata, dan "Muat ulang" diganti ikon refresh.
4. Tetap sederhana, dan semuanya harus benar-benar berfungsi.

## Kondisi sekarang

- Kategori member **terkunci di kode dan database**: hanya DISTRIBUTOR, AGENT, dan CUSTOMER.
  - Di database, daftarnya dikunci di tiga tempat: data member, aturan poin, dan target reward.
  - Di backend, daftar yang sama tertulis di delapan file: aturan poin, reward, laporan, Overview, dan lainnya.
  - Aplikasi member juga hanya mengenal tiga kategori itu.
  - Admin hanya bisa **memindahkan** member antar-kategori. Menu: Member → detail → Kategori → Ubah.
- Belum ada layar "revenue". Data yang sudah tersimpan per faktur:
  - **nilai neto** untuk semua produk;
  - **nilai dihitung** untuk produk program saja, yaitu dasar perhitungan poin.
- Ikon mata belum ada di set ikon `design/egafood-icons.js`. Ikon refresh sudah ada.

## Rencana

| Kode | Isi |
|---|---|
| KM-1 | **Sidebar:** grup "Member" diganti nama menjadi **"Kelola Member"**, berisi empat menu: **Ringkasan member** (baru), Daftar member, Member terhubung, dan **Kategori member** (baru). |
| KM-2 | **Ringkasan member:** tabel berisi Member, Kategori, **Revenue**, **Poin terkumpul** (total yang pernah diperoleh), dan Poin tersedia. <br>- Di atas tabel ada kartu ringkas per kategori: jumlah member, total revenue, dan total poin. <br>- Filter: kategori, periode (bulan ini / 3 bulan / tahun ini / rentang tanggal), dan pencarian nama. <br>- Tabel bisa diurutkan berdasarkan revenue atau poin. Klik baris untuk membuka detail member. <br>- Ada ekspor Excel, memakai mekanisme Laporan yang sudah ada. |
| KM-3 | **Kategori member (CRUD):** tabel kategori baru. Tiga kategori yang ada menjadi data awal. <br>- **Tambah** dan **ubah** nama, deskripsi, dan urutan. Kode kategori tidak bisa diubah setelah dibuat. <br>- **Hapus** hanya jika tidak dipakai member, aturan poin, atau reward. Jika masih dipakai, kategori bisa **dinonaktifkan**, sehingga tidak bisa dipilih lagi tetapi data lama tetap utuh. <br>- Satu kategori ditandai sebagai **bawaan** untuk member baru. Sekarang yang menjadi bawaan adalah CUSTOMER. <br>- Semua perubahan tercatat di Audit log. |
| KM-4 | **Dampak KM-3 (perubahan aturan bisnis):** kategori baru otomatis memakai aturan poin umum (Rp per poin) sampai admin membuat aturan khusus untuknya di Program poin. Begitu juga untuk reward. <br>- Laporan "Pertumbuhan member" dan ringkasan Overview menampilkan kolom per kategori secara dinamis. <br>- Aplikasi member menampilkan nama kategori dari server. |
| KM-5 | **Ikon:** ikon `i-eye` dan `i-eye-off` ditambahkan ke set ikon. <br>- Tombol "Tampilkan/Sembunyikan" kata sandi di web admin dan aplikasi member menjadi tombol ikon mata, dengan label untuk pembaca layar. <br>- Tombol "Muat ulang" menjadi tombol ikon refresh dengan tooltip. <br>- Tombol "Coba lagi" di layar error mendapat ikon refresh, dan teksnya tetap ada. |
| KM-6 | **Uji:** test backend (migrasi, CRUD kategori, aturan hapus, filter, angka revenue/poin), typecheck admin, dan uji layar di lokal. Setelah itu deploy ke VPS dengan `deploy.sh`. |

## Keputusan yang dibutuhkan

| No | Pertanyaan | Usulan |
|---|---|---|
| Q-1 | Revenue dihitung dari apa? | **Nilai neto faktur semua produk** dari customer yang terhubung ke member, dalam periode yang dipilih. Nilai produk program tetap tampil kecil di bawahnya. |
| Q-2 | Siapa yang boleh tambah, ubah, atau hapus kategori? | **Super Admin saja.** Admin bisa melihat kategori dan memindahkan member antar-kategori seperti sekarang. |
| Q-3 | Kategori yang masih dipakai: boleh dihapus? | **Tidak.** Kategori itu hanya bisa dinonaktifkan, supaya riwayat poin dan laporan lama tetap benar. |

Urutan pengerjaan: KM-3/KM-4 dulu (fondasi), lalu KM-1/KM-2, lalu KM-5, terakhir KM-6.

## Catatan implementasi (4 Des 2026)

| Kode | Hasil |
|---|---|
| KM-1 | Sidebar "Kelola Member": Ringkasan member, Daftar member, Member terhubung, Kategori member. |
| KM-2 | `GET /admin/member-summary` (periode bawaan awal tahun–hari ini, data scope berlaku) dan layar `/member/ringkasan`: kartu per kategori (klik = saring), tabel revenue/faktur/poin, total, urut revenue/poin/nama/kategori. Ekspor Excel = laporan baru **MEMBER_SUMMARY** (juga ada di Laporan); butuh `reports:export`. Pencarian tidak ikut ke ekspor. |
| KM-3 | Migrasi 0027: tabel `member_categories` (data awal tiga kategori, CUSTOMER bawaan), CHECK lama diganti FK, izin `member_categories:manage` untuk Super Admin. `GET/POST /admin/member-categories`, `PATCH/DELETE /admin/member-categories/{code}`; layar `/member/kategori` (tambah, ubah, jadikan bawaan, nonaktifkan/aktifkan, hapus). Daftar kategori bisa dibaca admin dengan izin lihat member, mapping, aturan poin, reward, laporan, atau Overview. |
| KM-4 | Backend, admin, dan aplikasi membaca kategori dari tabel; kategori nonaktif tidak bisa dipilih untuk member, aturan, atau reward baru. Profil member membawa `category_name`; detail reward membawa `target_category_names`. OpenAPI: `MembershipCategory` menjadi kode string. |
| KM-5 | Ikon `i-eye`/`i-eye-off`; tombol mata di login admin dan aplikasi; "Muat ulang" menjadi ikon refresh; semua "Coba lagi" diberi ikon refresh. |
| KM-6 | Tes Go semua paket lulus (tes baru kategori + ringkasan + laporan), `flutter analyze`/`flutter test` lulus, typecheck dan build admin lulus, CRUD diuji di browser lokal. |

Tambahan kecil: proxy admin menerbitkan ulang cookie CSRF bila sesi sah tetapi cookie CSRF hilang (sebelumnya aksi ubah dan Keluar terkunci sampai browser ditutup). Aplikasi menampilkan jenis ledger FORFEITURE ("Poin hangus") yang sudah ada di kontrak.
