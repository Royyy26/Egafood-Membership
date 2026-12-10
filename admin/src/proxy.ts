// Proxy Next.js 16 (dulu "middleware"): halaman admin butuh sesi; access token yang hampir habis diperbarui
// di sini karena server component tidak bisa menulis cookie.
import { NextResponse, type NextRequest } from "next/server";
import { clientMeta, needsRefresh, refreshSession } from "@/lib/server/backend";
import { CSRF_COOKIE, readSession, SESSION_COOKIE, writeCsrf, writeSession } from "@/lib/server/session";

function toLogin(req: NextRequest) {
  const res = NextResponse.redirect(new URL("/masuk", req.url));
  for (const n of [SESSION_COOKIE, CSRF_COOKIE]) res.cookies.delete(n);
  return res;
}

export async function proxy(req: NextRequest) {
  const s = readSession(req.cookies);
  if (!s) return toLogin(req);
  // Sesi sah tetapi cookie CSRF hilang (mis. browser hanya memulihkan cookie httpOnly): terbitkan token baru agar
  // aksi ubah dan Keluar tidak terkunci. Token acak dan hanya bisa dibaca halaman asal yang sama.
  const noCsrf = !req.cookies.get(CSRF_COOKIE)?.value;
  if (!needsRefresh(s)) {
    const res = NextResponse.next();
    if (noCsrf) writeCsrf(res.cookies as never);
    return res;
  }
  const fresh = await refreshSession(s, clientMeta(req));
  if (!fresh) return toLogin(req);
  // Cookie baru dipakai juga oleh render halaman ini (request) dan dikirim ke browser (response).
  writeSession(req.cookies as never, fresh);
  const headers = new Headers(req.headers);
  headers.set("cookie", req.cookies.toString());
  const res = NextResponse.next({ request: { headers } });
  writeSession(res.cookies as never, fresh);
  if (noCsrf) writeCsrf(res.cookies as never);
  return res;
}

export const config = {
  // Semua halaman kecuali API (punya pemeriksaan sendiri), aset Next, halaman masuk/undangan/reset kata sandi, halaman
  // publik hapus akun (dokumen 49 HA-7) & kebijakan privasi Google Play, dan file statis.
  matcher: ["/((?!api/|_next/|masuk|undangan|reset-kata-sandi|hapus-akun|privasi|favicon\\.ico|.*\\.(?:webp|png|svg|ico|woff2?)$).*)"],
};
