// Proxy Next.js 16 (dulu "middleware"): halaman admin butuh sesi; access token yang hampir habis diperbarui
// di sini karena server component tidak bisa menulis cookie.
import { NextResponse, type NextRequest } from "next/server";
import { clientMeta, needsRefresh, refreshSession } from "@/lib/server/backend";
import { CHALLENGE_COOKIE, CSRF_COOKIE, readSession, SESSION_COOKIE, writeSession } from "@/lib/server/session";

function toLogin(req: NextRequest) {
  const res = NextResponse.redirect(new URL("/masuk", req.url));
  for (const n of [SESSION_COOKIE, CHALLENGE_COOKIE, CSRF_COOKIE]) res.cookies.delete(n);
  return res;
}

export async function proxy(req: NextRequest) {
  const s = readSession(req.cookies);
  if (!s) return toLogin(req);
  if (!needsRefresh(s)) return NextResponse.next();
  const fresh = await refreshSession(s, clientMeta(req));
  if (!fresh) return toLogin(req);
  // Cookie baru dipakai juga oleh render halaman ini (request) dan dikirim ke browser (response).
  writeSession(req.cookies as never, fresh);
  const headers = new Headers(req.headers);
  headers.set("cookie", req.cookies.toString());
  const res = NextResponse.next({ request: { headers } });
  writeSession(res.cookies as never, fresh);
  return res;
}

export const config = {
  // Semua halaman kecuali API (punya pemeriksaan sendiri), aset Next, halaman masuk/undangan, dan file statis.
  matcher: ["/((?!api/|_next/|masuk|undangan|favicon\.ico|.*\.(?:webp|png|svg|ico|woff2?)$).*)"],
};
