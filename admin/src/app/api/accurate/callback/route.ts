// Redirect OAuth Accurate kembali ke web admin (dokumen 22 §2.1): browser → /api/accurate/callback?code&state →
// backend /admin/integrations/accurate/oauth/callback. Backend menukar code dengan token (token tidak pernah
// sampai ke browser) dan menjawab 302 ke Koneksi akun (A-26) dengan
// ?akun=terhubung|gagal|kedaluwarsa|ditolak|akun-berbeda.
// Route ini publik: identitas admin berasal dari state bertanda tangan yang diperiksa backend.
import { NextResponse } from "next/server";
import { callBackend, clientMeta } from "@/lib/server/backend";
import { bffConfig } from "@/lib/server/config";

const FALLBACK = "/accurate/koneksi?akun=gagal";

export async function GET(req: Request) {
  const origin = bffConfig().origin;
  const url = new URL(req.url);
  const r = await callBackend("/admin/integrations/accurate/oauth/callback" + url.search, clientMeta(req)).catch(() => null);
  let to = new URL(FALLBACK, origin);
  const loc = r && r.status >= 300 && r.status < 400 ? r.headers.get("location") : null;
  if (loc) {
    try {
      const u = new URL(loc, origin);
      // Hanya mengalihkan ke halaman web admin ini sendiri (mencegah open redirect bila konfigurasi salah).
      if (u.origin === origin) to = u;
    } catch {
      /* Location tidak sah → FALLBACK */
    }
  }
  const res = NextResponse.redirect(to, 303);
  res.headers.set("cache-control", "no-store");
  res.headers.set("referrer-policy", "no-referrer"); // code dan state tidak ikut ke halaman berikutnya
  return res;
}
