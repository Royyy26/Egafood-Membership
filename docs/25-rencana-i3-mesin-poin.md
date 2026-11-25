# EGAFOOD MEMBERSHIP & REWARDS — IMPLEMENTASI I-3
## Rencana Tahap I-3 Mesin Poin

**Tanggal:** 24 November 2026 · **Status:** **DISETUJUI** oleh Product Owner pada 24 November 2026, termasuk I3-1 sampai I3-8

**Dasar:**
- Dokumen 17 §12 baris I-3: accrual target-state, ledger, saldo, lot, aktivasi, retur, ON_HOLD, unclaimed; layar A-04 dan Perlu ditinjau. Boleh dikerjakan sebelum POC dengan strategi nilai dan basis aktivasi yang bisa diganti. OBD-04/05 diputuskan sebelum go-live.
- Dokumen 20 (disetujui 23 Nov 2026, MP-1–MP-10): rancangan mesin, katalog job, `model_acuan.py`, dan 21 skenario `skenario.yaml`.
- Dokumen 14 (disetujui 23 Nov 2026, RD-1–RD-7): hi-fi A-04 Detail DO.
- Dokumen 15 A-02.7: daftar persiapan tahap 2 (produk program, tanggal mulai).
- Dokumen 19 §6: endpoint program, produk, poin, dan Perlu ditinjau belum dirinci karena layarnya belum punya hi-fi.
- Dokumen 22: DO dari I-2 tersimpan dengan `last_evaluated_at` kosong, dan semua database masih berstatus poin `PAUSED`.

---

## 1. Ringkasan

Isi I-3 terbagi dua. Sebagian sudah punya rancangan yang disetujui, sebagian belum.

- **Sudah disetujui dan bisa langsung dibangun:** mesin poin di backend (dokumen 20 §3–§4), job yang terkait, uji emas 21 skenario, dan layar A-04 Detail DO beserta empat endpoint-nya (dokumen 14, kontrak dokumen 19).
- **Belum punya hi-fi atau rancangan endpoint:**
  - A-13 Monitoring DO, satu-satunya jalan masuk ke A-04.
  - A-15 Perlu ditinjau.
  - Layar yang dibutuhkan untuk tahap 2 aktivasi: A-19 Aturan poin, A-20 Produk program, A-21 Pengaturan poin.
- **Usulan saya:** I-3 dikerjakan dalam tiga bagian berurutan, masing-masing dengan persetujuan sendiri (§2). Bagian pertama tidak membutuhkan keputusan baru selain butir di §5.

Sampai tahap 2 aktivasi selesai, semua database tetap berstatus poin `PAUSED`. Akibatnya mesin hanya berjalan di uji dan di lingkungan lokal dengan data contoh (I3-2). Kondisi ini sesuai TD-25: poin tidak dihitung sebelum produk program diisi.

---

## 2. Pembagian tahap

| Bagian | Isi | Prasyarat | Hasil yang bisa didemokan |
|---|---|---|---|
| **I-3a Mesin poin** | §3. Backend saja | Dokumen 20 (sudah disetujui), butir §5 | Uji emas 21 skenario di Go dan PostgreSQL; sinkron fixture → evaluasi → ledger di lingkungan lokal |
| **I-3b A-04 Detail DO** | §4. Endpoint detail, simulasi, proses ulang, adjustment; layar A-04 | I-3a; hi-fi A-04 (sudah disetujui); I3-6, I3-7 | Membuka DO lewat tautan dari Log sinkron dan dari hasil cari nomor DO (I3-5) |
| **I-3c Hi-fi lanjutan** | Hi-fi A-13, A-15, A-19, A-20, A-21 dan usulan endpoint-nya. Kode dibangun setelah hi-fi disetujui | Persetujuan hi-fi masing-masing (dokumen 17 §12) | Dokumen hi-fi, sama seperti dokumen 23 |

Bagian I-3c bisa dikerjakan sebelum I-3b. Pilihan urutannya ada di I3-1.

---

## 3. I-3a Mesin poin

### 3.1 Yang dibangun

| Komponen | Isi | Rujukan |
|---|---|---|
| Paket `points` | Satu fungsi `Evaluate(do)`: validasi V1–V10, nilai, target, pemilik, state, posting. Satu evaluasi = satu transaksi | 20 §3, §4.2 |
| Strategi nilai | Antarmuka per `value_source`. `DELIVERY_ORDER` dibangun penuh. `SALES_INVOICE` menghasilkan `NEEDS_REVIEW` sampai P-11 (I3-3) | 20 §2, §3.3 |
| Strategi aktivasi | Antarmuka per `activation_basis`: `INVOICE_ISSUED`, `INVOICE_PAID`, `MANUAL`. Ketiganya dibangun; yang dipakai ditentukan program | 20 §3.6 |
| Posting ledger | Counter P/A/D/W, pengurangan (lot sendiri → kedaluwarsa → utang), penambahan (hapus utang sendiri → kembalikan W → lot baru), pelunasan utang FIFO | 20 §4.1–4.4 |
| Lot dan kedaluwarsa | Lot dibuat saat poin siap ditukar bertambah; `expires_at` dari kebijakan program | 20 §4.5 |
| Idempotensi dan kunci | Kunci ledger MP-1; urutan kunci advisory DO → saldo member → accrual | 20 §4.6 |
| Pemicu dari sinkron | Revisi DO baru, perubahan faktur/retur yang terkait, dan DO terhapus mengantrekan `points.evaluate_do` dalam transaksi sinkron yang sama | 20 §3.1, §5.2 langkah 5 |
| Pemicu dari database | Penonaktifan → `points.evaluate_batch` (PENDING menjadi ON_HOLD). Aktif kembali → ON_HOLD kembali dievaluasi | 20 §3.1, RDB-5 |

### 3.2 Job yang dibangun di I-3a

| Job | Dibangun | Catatan |
|---|---|---|
| `points.evaluate_do` | Ya | Retry 5 kali, lalu DO ditandai untuk ditinjau |
| `points.evaluate_batch` | Ya | Bertahap per halaman DO |
| `points.activation_sweep` | Ya | Masa tunggu selesai |
| `points.expire_lots` | Ya | Tidak melakukan apa pun bila semua program `NONE` |
| `unclaimed.expire` | Ya | UNCLAIMED lewat tenggat → `EXPIRED_UNCLAIMED` |
| `balance.reconcile` | Ya | Empat pemeriksaan, hanya peringatan (20 §4.7) |
| `mapping.reassign` | **Tidak**, I-4 | Butuh mapping dan verifikasi member. Fungsi klaim disiapkan dan diuji di I-3a |
| `points.expiry_reminder` | **Tidak**, I-6 | Butuh outbox notifikasi |

### 3.3 Uji

| Lapis | Isi |
|---|---|
| Uji emas | Go membaca `docs/20-mesin-poin/skenario.yaml` dan menjalankan 21 skenario terhadap PostgreSQL nyata. Hasilnya harus sama dengan `model_acuan.py` |
| Invarian | Setiap langkah: saldo = Σ ledger, tidak ada saldo negatif, Σ sisa lot = siap ditukar, P + A − D − W = target, kunci ledger unik |
| Idempotensi | Sinkron fixture yang sama 3 kali: saldo dan ledger tidak berubah (EC-P1, EC-P4, EC-P5) |
| Konkurensi | Dua worker mengevaluasi DO yang sama bersamaan; worker dihentikan di tengah transaksi (EC-P2, EC-P6) |
| Pemeriksa | Kesalahan sengaja dari dokumen 20 §10 diulang di Go untuk memastikan uji emas benar-benar menangkapnya |

Member dan mapping baru dibuat di I-4. Uji I-3 mengisinya langsung ke tabel.

---

## 4. I-3b A-04 Detail DO

| Bagian | Isi | Status rancangan |
|---|---|---|
| `GET /admin/delivery-orders/{id}` | Baris, revisi, perhitungan, pemeriksaan, accrual, ledger, dokumen terkait | Kontrak ada (dokumen 19) |
| `POST …/simulate` | Hitung ulang tanpa posting; dicatat di audit (RD-6) | Kontrak ada |
| `POST …/reprocess` | Antrekan `points.evaluate_do` | Kontrak ada |
| `POST …/adjustments` | Pengajuan `DO_POINT_ADJUSTMENT`, selalu maker-checker (RD-2). Eksekusi setelah disetujui memposting ledger `MANUAL_ADJUSTMENT`, terpisah dari counter mesin (RD-3) | Kontrak ada; aturan bila saldo tidak cukup belum ada (I3-7) |
| Sinkron ulang per DO (A-04.9, A-04.10) | Tombol di hi-fi, tetapi belum ada endpoint-nya | Usulan I3-6 |
| Layar A-04 | Frame A-04.1–A-04.11, termasuk di luar cakupan (RD-5) | Hi-fi disetujui |
| Jalan masuk ke A-04 | A-13 belum punya hi-fi | Usulan I3-5 |

---

## 5. Hal yang perlu keputusan

| No | Usulan | Rekomendasi |
|---|---|---|
| I3-1 | **Urutan.** I-3a dikerjakan lebih dulu sampai demo dan persetujuan. Lalu hi-fi I-3c, kemudian I-3b dan layar I-3c | Ya. I-3a tidak butuh layar baru. Hi-fi A-13 dan A-15 sebaiknya disetujui sebelum A-04 dibangun, agar jalan masuk ke A-04 tidak sementara |
| I3-2 | **Data program untuk lingkungan lokal.** Sebelum A-19/A-21 ada, program, versi aturan, dan produk program diisi oleh skrip data contoh di `dev-local/` (tidak di-commit, tidak di migrasi). Angkanya diambil dari `skenario.yaml` dan ditandai contoh | Ya. Tanpa ini mesin hanya bisa dilihat lewat uji. Tidak ada angka bisnis di kode atau migrasi |
| I3-3 | **`value_source = SALES_INVOICE`** menghasilkan `NEEDS_REVIEW` dengan alasan "Sumber nilai belum didukung" sampai P-11 terverifikasi dan rumusnya dirinci | Ya. Rumus tidak ditebak (dokumen 20 §2) |
| I3-4 | **Satu `delivery_orders.last_evaluation` per DO untuk semua program.** Skema mengizinkan satu accrual per (DO, program), tetapi saat ini hanya ada satu program. Bila ada lebih dari satu program aktif pada tanggal yang sama, evaluasi ditolak dengan `NEEDS_REVIEW` | Ya untuk MVP. Kebutuhan multi-program dibahas bila muncul |
| I3-5 | **Jalan masuk ke A-04 sebelum A-13 ada:** tautan dari baris error DO di Log sinkron (A-28) | Ya, bila I3-1 tidak dipilih. Bila I3-1 dipilih, butir ini tidak diperlukan |
| I3-6 | **Endpoint baru `POST /admin/delivery-orders/{id}/sync`** (izin `delivery_orders:sync`) untuk tombol Sinkron ulang A-04.9. Memakai `GetDeliveryOrder` (VERIFIED), lalu langkah sinkron 4–5 dan evaluasi. Ditolak 409 bila sinkron database sedang gagal (A-04.10) | Ya. Tombol ada di hi-fi yang disetujui, tetapi endpoint-nya belum ada di kontrak |
| I3-7 | **Adjustment manual negatif melebihi saldo bucket.** Dokumen 20 hanya mengatur pelunasan untuk adjustment positif. Usulan: pengajuan ditolak 422 `INSUFFICIENT_BALANCE` bila hasilnya membuat bucket negatif. Adjustment manual tidak membuat utang | Ya. Utang dari adjustment manual tidak ada di Phase 1 dan tidak terlihat oleh maker saat mengajukan |
| I3-8 | **Error sinkron yang selesai sendiri (IL-1 b).** Error dokumen yang terbuka ditandai `RESOLVED` (tanpa admin) bila dokumen yang sama berhasil disimpan di run berikutnya | Ya. Bila mesin poin mulai berjalan, error lama yang sudah diperbaiki di Accurate akan membingungkan antrean Perlu ditinjau |

---

## 6. Yang tidak termasuk I-3

| Hal | Tahap |
|---|---|
| Klaim saat mapping LINKED, unmapping, A-14 Transaksi belum diklaim | I-4 (butuh member dan mapping) |
| A-16 Validasi poin | Setelah OBD-04, dan hanya bila `MANUAL` dipilih |
| A-17 Ledger poin, A-18 Adjustment dan bonus umum | Dijadwalkan setelah I-3c; butuh hi-fi |
| Pengingat kedaluwarsa | I-6 (outbox) |
| Rumus `SALES_INVOICE` | Setelah P-11 |

---

## 7. Risiko

| Risiko | Dampak | Penanganan |
|---|---|---|
| Field respons DO nyata berbeda dari fixture (P-01) | Perhitungan berbeda di I-7 | Data yang tidak ada → `NEEDS_REVIEW`. Uji emas memakai model, bukan respons Accurate |
| OBD-04/05/09/13 diputuskan berbeda dari skenario | Hasil uji emas berubah | Basis aktivasi dan sumber nilai dipilih lewat konfigurasi. Urutan utang terisolasi di satu modul (dokumen 20 §12) |
| DO lama dari I-2 dievaluasi sekaligus saat jeda dibuka | Lonjakan job | `points.evaluate_batch` bertahap per halaman |
| Jalan masuk ke A-04 sementara (bila I3-1 tidak dipilih) | Navigasi berubah lagi saat A-13 dibangun | I3-1 |

---

## 8. Persetujuan

**Disetujui** Product Owner pada 24 November 2026: pembagian I-3a, I-3b, I-3c dengan urutan I3-1; cakupan I-3a; serta I3-1 sampai I3-8 sesuai rekomendasi. I3-6 (endpoint sinkron per DO) ditambahkan ke kontrak saat I-3b. I3-7 dicatat sebagai aturan baru di [03 §12](03-phase-2-1-ux-foundation.md).

Yang diajukan:

1. Pembagian I-3 menjadi I-3a, I-3b, dan I-3c (§2), dengan urutan I3-1.
2. Cakupan I-3a (§3), termasuk job yang dibangun dan yang ditunda.
3. Butir I3-1 sampai I3-8. I3-6 menambah endpoint ke kontrak dokumen 19. I3-7 adalah aturan baru dan akan dicatat di [03 §12](03-phase-2-1-ux-foundation.md) bila disetujui.

## 9. Langkah berikutnya (setelah disetujui)

1. Mengerjakan I-3a, lalu menyerahkan dokumen implementasi, demo, dan laporan.
2. Tidak memulai I-3b atau hi-fi I-3c sebelum I-3a disetujui, kecuali Anda meminta urutan lain.
