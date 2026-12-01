# Web admin

Next.js (App Router) dengan BFF. Browser hanya berbicara ke origin web admin; token backend disimpan di cookie
HttpOnly yang disegel AES-256-GCM dan tidak pernah terbaca JavaScript.

```
npm ci
cp .env.example .env.local   # isi BFF_SESSION_KEY dan alamat backend
npm run dev                  # http://localhost:3000
npm run build                # memeriksa sinkron design system, lalu build produksi
npm run typecheck
```

`npm run dev` menyalin CSS, ikon, dan logo dari `../design` (`scripts/sync-design.mjs`). File hasil salinan
jangan diubah langsung; ubah sumbernya di `design/`. `npm run build` gagal bila salinan tidak sama dengan sumber.

## Alur keamanan

- `/api/auth/*`: masuk, verifikasi 2FA, keluar, terima undangan. Memeriksa header `Origin`.
- `ADMIN_LOCAL_DEMO_AUTH=true` menampilkan reset kata sandi lokal dan membuat login demo langsung masuk setelah email/kata sandi.
  Aktifkan hanya bersama backend development yang hanya bind ke loopback; backend tetap menolak mode ini di lingkungan lain.
  Reset lokal tidak mengirim email dan menerima kata sandi minimum 8 karakter; alur admin normal tetap minimum 12 karakter.
- `/api/bff/*`: diteruskan ke `/api/v1/admin/*` di backend. Permintaan selain GET wajib membawa header
  `x-csrf-token` yang sama dengan cookie `eg_csrf`. Token akses diperbarui otomatis sebelum kedaluwarsa. Header
  `Idempotency-Key` ikut diteruskan (pengajuan maker-checker); header lain tidak.
- `/api/accurate/callback`: tujuan redirect OAuth Accurate. Query diteruskan ke backend, yang menukar kode
  dengan token (token tidak pernah sampai ke browser) lalu mengarahkan kembali ke `/accurate/koneksi?akun=…`
  (A-26).
  Pengalihan hanya diizinkan ke origin web admin sendiri.
- `src/proxy.ts`: halaman tanpa sesi sah dialihkan ke `/masuk`.
- Lebar layar di bawah 1024 px menampilkan pesan, bukan tata letak rusak (RA-6).

Menu disembunyikan sesuai izin (`src/lib/nav.ts`), tetapi keputusan akses tetap di backend.

Layar Integrasi Accurate ada di `src/app/(app)/accurate/`: `database` (A-02), `database/[id]` (A-27),
`koneksi` (A-26), `log-sinkron` (A-28). Komponen dan teks bersama di `common.tsx`, dialog di `dialogs.tsx`.
