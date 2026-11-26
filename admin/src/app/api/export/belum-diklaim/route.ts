// Ekspor CSV Transaksi belum diklaim (A-14.4, HD-10). Proksi BFF umum hanya meneruskan JSON, jadi berkas CSV
// diteruskan lewat route ini. Ekspor tercatat di audit log backend, jadi diperlakukan seperti aksi: wajib asal
// yang sama dan token CSRF, meskipun metodenya GET. Hanya filter yang dikenal yang diteruskan.
import { cookies } from "next/headers";
import { randomUUID } from "node:crypto";
import { clientMeta, needsRefresh, refreshSession } from "@/lib/server/backend";
import { bffConfig } from "@/lib/server/config";
import { errorJson, sameOrigin } from "@/lib/server/guard";
import { clearAll, CSRF_COOKIE, CSRF_HEADER, csrfMatches, readSession, writeSession } from "@/lib/server/session";

const PARAMS = ["database_id", "q", "phone", "deadline_within_days"];
const FILENAME = /^belum-diklaim-\d{8}\.csv$/;

export async function GET(req: Request) {
  const jar = await cookies();
  // Browser tidak mengirim Origin pada GET same-origin; Sec-Fetch-Site menggantikannya. Token CSRF tetap wajib.
  const local = sameOrigin(req) || req.headers.get("sec-fetch-site") === "same-origin";
  if (!local || !csrfMatches(jar.get(CSRF_COOKIE)?.value, req.headers.get(CSRF_HEADER))) {
    return errorJson(403, "FORBIDDEN", "token CSRF tidak sah");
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
  const src = new URL(req.url).searchParams;
  const q = new URLSearchParams();
  for (const k of PARAMS) {
    const v = src.get(k);
    if (v) q.set(k, v);
  }
  const h = new Headers({ accept: "text/csv, application/json", authorization: `Bearer ${s.access}`, "x-request-id": randomUUID() });
  if (meta.clientIp) h.set("x-forwarded-for", meta.clientIp);
  if (meta.userAgent) h.set("user-agent", meta.userAgent);
  const r = await fetch(`${bffConfig().apiBaseUrl}/api/v1/admin/unclaimed/export${q.size ? "?" + q : ""}`, {
    headers: h, cache: "no-store", redirect: "manual",
  }).catch(() => null);
  if (!r) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
  const ct = r.headers.get("content-type")?.split(";")[0].trim().toLowerCase() ?? "";
  if (r.status !== 200 || ct !== "text/csv") {
    // Galat backend berupa JSON standar; diteruskan apa adanya agar layar bisa membaca kodenya.
    if (r.status === 401) clearAll(jar);
    const body = await r.text();
    return new Response(body, {
      status: r.status === 200 ? 502 : r.status,
      headers: { "content-type": "application/json", "cache-control": "no-store" },
    });
  }
  const name = /filename="?([^";]+)"?/.exec(r.headers.get("content-disposition") ?? "")?.[1] ?? "";
  return new Response(r.body, {
    status: 200,
    headers: {
      "content-type": "text/csv; charset=utf-8",
      "content-disposition": `attachment; filename="${FILENAME.test(name) ? name : "belum-diklaim.csv"}"`,
      "cache-control": "private, no-store",
      "x-content-type-options": "nosniff",
    },
  });
}
