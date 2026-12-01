# Backend

Satu binary Go dengan beberapa mode:

```
membership api                          # HTTP API (/api/v1, /healthz, /readyz)
membership worker                       # pemroses job River + job berkala (sinkron, rekonsiliasi, refresh token)
membership scheduler                    # alias worker (I2-2); dipertahankan agar konfigurasi lama tetap jalan
membership migrate up|down|status|up-to N
membership provision --email E --name N # role template + Super Admin pertama (sekali per lingkungan)
```

API menolak berjalan bila versi skema database lebih lama dari migrasi terakhir di binary. Katalog izin
(`api/permissions.yaml`) disinkronkan ke database setiap API mulai.

## Variabel lingkungan

| Nama | Wajib | Keterangan |
|---|---|---|
| `DATABASE_URL` | ya | Koneksi sebagai role aplikasi (`membership_app`), bukan pemilik skema. |
| `MIGRATE_DATABASE_URL` | untuk `migrate` | Koneksi sebagai pemilik skema. |
| `JWT_SIGNING_KEY` | ya | Base64, minimal 32 byte. Kunci token akses dan challenge 2FA diturunkan darinya. |
| `DATA_ENCRYPTION_KEY` | ya | Base64, tepat 32 byte. Menyegel rahasia TOTP. Ganti kunci = semua admin mengatur ulang 2FA. |
| `ADMIN_WEB_BASE_URL` | ya | Origin web admin untuk tautan undangan (`…/undangan#token=…`). Wajib https di produksi. |
| `TOTP_ISSUER` | ya | Nama yang tampil di aplikasi authenticator. |
| `APP_ENV` | tidak | `development` (bawaan), `test`, `staging`, `production`. |
| `HTTP_ADDR` | tidak | Bawaan `:8080`. |
| `ACCURATE_MODE` | tidak | `fixture` (bawaan). `http` baru tersedia di I-7. `fixture` ditolak di produksi. |
| `ACCURATE_FIXTURE_FILE` | di mode `fixture` | Berkas data contoh Accurate, mis. `testdata/fixtures/demo.json`. Nama dan jumlah database berasal dari berkas ini, bukan dari kode. |
| `WORKER_MAX_WORKERS` | tidak | Jumlah job yang diproses bersamaan per instance worker. Bawaan 10. |
| `TRUST_PROXY` | tidak | `true` hanya bila di belakang reverse proxy tepercaya (IP klien dari `X-Forwarded-For`). |
| `ADMIN_ACCESS_TOKEN_TTL`, `ADMIN_REFRESH_TOKEN_TTL`, `ADMIN_CHALLENGE_TTL`, `ADMIN_INVITATION_TTL`, `ADMIN_LOCK_DURATION` | tidak | Durasi Go (`10m`, `12h`, …). Bawaan 10m, 12h, 5m, 72h, 15m. |
| `ADMIN_LOGIN_MAX_FAILURES`, `AUTH_RATE_LIMIT_PER_MINUTE` | tidak | Bawaan 5 dan 20. |
| `ADMIN_LOCAL_DEMO_AUTH` | tidak | `true` hanya untuk demo lokal. Hanya diterima saat `APP_ENV=development` dan `HTTP_ADDR` bind ke loopback (mis. `127.0.0.1:18080`); login admin menjadi password-only dan endpoint reset kata sandi tanpa email tersedia untuk akun lokal. Jangan aktifkan di jaringan bersama. |
| `LOG_LEVEL` | tidak | `debug`, `info` (bawaan), `warn`, `error`. |

Buat kunci acak: `openssl rand -base64 32`.

Mode demo password-only tidak mematikan kebijakan 2FA di lingkungan normal. Untuk demo lokal, atur
`ADMIN_LOCAL_DEMO_AUTH=true` pada backend dan web admin, serta gunakan `HTTP_ADDR=127.0.0.1:18080`.
Reset kata sandi lokal hanya dapat dipakai dari loopback dan menerima kata sandi minimum 8 karakter; alur undangan admin tetap minimum 12 karakter.

## Integrasi Accurate (I-2)

- `migrate up` juga menerapkan tabel antrean River.
- Jalankan `membership api` dan `membership worker` bersamaan. Worker memilih satu pemimpin untuk job berkala,
  jadi worker boleh lebih dari satu instance.
- Callback OAuth Accurate diarahkan ke web admin: `ADMIN_WEB_BASE_URL + /api/accurate/callback`. Alamat itu yang
  didaftarkan sebagai redirect URI aplikasi Accurate (I-7).
- Pengaturan sinkron wajib diisi lewat Konfigurasi sistem sebelum sinkron berjalan:
  `sync.last_update_overlap_minutes`, `sync.reconcile_window_days`, `sync.full_reconcile_window_days`,
  `sync.full_reconcile_interval_days`. Selama kosong, run gagal dengan kode `SETTING_REQUIRED` dan tampil di A-02.
- Ubah jadwal per database (A-27) butuh `sync.min_interval_minutes`. Selama kosong, perubahan jadwal ditolak
  `SETTING_REQUIRED`; tidak ada nilai bawaan di kode.
- Log dan error sinkron (A-28, dokumen 24): `GET /sync-runs`, `GET /sync-runs/{id}`, `GET /sync-errors`,
  `GET /sync-errors/{id}/payload` (diaudit), `POST /sync-errors/{id}/retry`, `POST /sync-errors/{id}/ignore`.
  Satu dokumen hanya punya satu error terbuka; error lama ditandai `RETRIED` saat dokumen gagal lagi.
- Satu akun integrasi (RAL-1): login dengan akun Accurate lain ditolak selama akun lama belum diputuskan.
  Pemutusan akun lewat maker-checker `ACCURATE_ACCOUNT_DISCONNECT`.
- Uji integrasi butuh `TEST_DATABASE_URL` ke database yang sudah `migrate up` (lihat bawah).
  Error dokumen yang terbuka ditutup sendiri (`RESOLVED`, tanpa admin) saat dokumen itu berhasil disimpan (I3-8).

## Mesin poin (I-3a)

- Paket `internal/points`, dokumen 20 dan 26. Sinkron DO, faktur, retur, dan penghapusan DO mengantrekan
  `points.evaluate_do` bila status poin database `RUNNING`. Selama `PAUSED`, DO hanya ditandai belum dievaluasi.
- Job berkala di worker: `points.activation_sweep` (15 menit), `points.expire_lots`, `unclaimed.expire`,
  `balance.reconcile` (harian). Rekonsiliasi hanya mencatat peringatan di log.
- Persentase, basis aktivasi, masa tunggu, kedaluwarsa, dan jendela klaim dibaca dari tabel program; tidak ada
  nilai bawaan di kode. Lingkungan lokal memakai skrip data contoh di `dev-local/` (I3-2, tidak di-commit).
- Skenario emas `docs/20-mesin-poin/skenario.yaml` dijalankan oleh `TestGoldenScenarios`.

## Menyiapkan lingkungan baru

1. Buat role aplikasi (nama bebas, contoh `membership_app`) dan database. Role dibuat saat provisioning,
   bukan oleh migrasi.
2. `membership migrate up` dengan `MIGRATE_DATABASE_URL` pemilik skema.
3. `membership provision --email … --name …`. Perintah mencetak tautan undangan Super Admin sekali saja.
   Buka tautan itu, buat kata sandi, lalu masuk dan aktifkan 2FA.

## PostgreSQL lokal untuk pengembangan

Pakai cluster terpisah agar tidak menyentuh layanan PostgreSQL yang sudah ada di mesin:

```
initdb -D ./.pgdev -U owner -A trust
pg_ctl -D ./.pgdev -l ./.pgdev.log -o "-p 55432 -c listen_addresses=localhost" start
psql -h localhost -p 55432 -U owner -d postgres -c "CREATE ROLE membership_app LOGIN"
createdb -h localhost -p 55432 -U owner egafood_dev
```

Hentikan dengan `pg_ctl -D ./.pgdev stop`. Mode `trust` hanya untuk cluster lokal yang mendengar di localhost.

## Uji

```
go test ./...                                         # unit; uji integrasi dilewati
scripts/run_sql_tests.sh "<URL role aplikasi>"        # uji skema, DB baru yang sudah dimigrasi
TEST_DATABASE_URL="<URL role aplikasi>" go test ./... # integrasi, DB baru lain yang sudah dimigrasi
python api/validate_openapi.py                        # kontrak API vs skema dan katalog izin
```

Uji SQL dan uji Go memakai database yang berbeda: uji SQL mengisi tabel role, sedangkan uji Go menjalankan
provisioning pada database kosong.
