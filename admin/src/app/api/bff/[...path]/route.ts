// Proksi BFF untuk endpoint admin: browser → /api/bff/<path> → backend /api/v1/admin/<path>.
// Cookie sesi tersegel diubah menjadi Bearer token; access token diperbarui otomatis bila hampir habis.
import { cookies } from "next/headers";
import { callBackend, clientMeta, needsRefresh, refreshSession } from "@/lib/server/backend";
import { errorJson, relay, sameOrigin } from "@/lib/server/guard";
import { clearAll, CSRF_COOKIE, CSRF_HEADER, csrfMatches, readSession, writeSession } from "@/lib/server/session";

type Ctx = { params: Promise<{ path: string[] }> };

const SAFE = new Set(["GET", "HEAD"]);

async function handle(req: Request, { params }: Ctx) {
  const { path } = await params;
  // Endpoint auth hanya lewat route /api/auth/* (yang mengelola cookie), tidak lewat proksi umum.
  if (!path.length || path[0] === "auth" || path.some((p) => p === ".." || p === "." || p.includes("\\"))) {
    return errorJson(404, "NOT_FOUND", "tidak ditemukan");
  }
  const jar = await cookies();
  if (!SAFE.has(req.method)) {
    if (!sameOrigin(req) || !csrfMatches(jar.get(CSRF_COOKIE)?.value, req.headers.get(CSRF_HEADER))) {
      return errorJson(403, "FORBIDDEN", "token CSRF tidak sah");
    }
  }
  let s = readSession(jar);
  if (!s) return errorJson(401, "AUTH_REQUIRED", "belum masuk");
  const meta = clientMeta(req);
  if (needsRefresh(s)) {
    const fresh = await refreshSession(s, meta);
    if (!fresh) {
      clearAll(jar);
      return errorJson(401, "AUTH_INVALID", "sesi berakhir");
    }
    s = fresh;
    writeSession(jar, s);
  }
  const url = new URL(req.url);
  const target = "/admin/" + path.map(encodeURIComponent).join("/") + url.search;
  const rawBody = SAFE.has(req.method) ? null : await req.text();
  // Idempotency-Key diteruskan apa adanya (pengajuan maker-checker, dokumen 19 §3); header lain tidak.
  const idem = req.headers.get("idempotency-key");
  const headers = idem && idem.length <= 100 ? { "idempotency-key": idem } : undefined;
  const r = await callBackend(target, { method: req.method, rawBody: rawBody || null, access: s.access, headers, ...meta }).catch(() => null);
  if (!r) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
  if (r.status === 401) clearAll(jar); // sesi dicabut di backend (keluar di tempat lain, ditangguhkan)
  return relay(r);
}

export { handle as GET, handle as POST, handle as PUT, handle as PATCH, handle as DELETE };
