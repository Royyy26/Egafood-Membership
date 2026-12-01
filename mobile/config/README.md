# Konfigurasi build aplikasi member

Nilai lingkungan tidak ditulis di kode. Setiap build memakai satu file di folder ini:

```
flutter build web --dart-define-from-file=config/dev-web.json
flutter build apk --dart-define-from-file=config/<lingkungan>.json
```

| Kunci | Isi |
|---|---|
| `API_BASE_URL` | Alamat backend tanpa `/api/v1`. Kosong hanya untuk web: memakai origin halaman (server dev memproksi `/api`). |
| `DEV_REWRITE_ORIGIN` | Khusus pengembangan web: origin URL unggah dari backend lokal yang diarahkan lewat proksi yang sama. Kosongkan di build lain. |
| `TNC_VERSION`, `PRIVACY_VERSION` | Versi Syarat & Ketentuan dan Kebijakan Privasi yang disimpan saat mendaftar. Nilai `draf-*` hanya untuk uji lokal; versi resmi menunggu teks CL-6. |
| `APP_VERSION` | Dikirim sebagai `device.app_version`. |
| `SUPPORT_CONTACT`, `SUPPORT_HOURS` | Kontak dan jam layanan member di layar Bantuan. Kosong = layar menulis bahwa kontak menyusul (dokumen 46 L-9). |

`dev-web.json` dipakai bersama `tool/serve_web.py` (dokumen 36).
