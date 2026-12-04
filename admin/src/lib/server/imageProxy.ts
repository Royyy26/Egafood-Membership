// Proksi gambar admin (reward A-22/A-23 dokumen 39, Info & Promosi V-4 dokumen 48). CSP admin hanya mengizinkan
// img-src 'self' dan proksi /api/bff hanya meneruskan JSON, jadi gambar (termasuk milik draf) dibaca dan diunggah
// lewat route khusus. GET meneruskan byte gambar dari backend; PUT meneruskan berkas mentah (jenis dan ukuran
// diperiksa backend). Hapus gambar memakai /api/bff biasa.
import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { clientMeta, needsRefresh, refreshSession } from "@/lib/server/backend";
import { bffConfig } from "@/lib/server/config";
import { errorJson, sameOrigin } from "@/lib/server/guard";
import { clearAll, CSRF_COOKIE, CSRF_HEADER, csrfMatches, readSession, writeSession } from "@/lib/server/session";

const IMAGE_TYPES = new Set(["image/jpeg", "image/png", "image/webp"]);
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const MAX_BYTES = 5 << 20; // backend tetap membatasi; ini hanya mencegah BFF membaca berkas raksasa

type Ctx = { params: Promise<{ id: string }> };

async function session(req: Request) {
  const jar = await cookies();
  let s = readSession(jar);
  if (!s) return { jar, err: errorJson(401, "AUTH_REQUIRED", "belum masuk") };
  if (needsRefresh(s)) {
    const fresh = await refreshSession(s, clientMeta(req));
    if (!fresh) {
      clearAll(jar);
      return { jar, err: errorJson(401, "AUTH_INVALID", "sesi berakhir") };
    }
    s = fresh;
    writeSession(jar, s);
  }
  return { jar, s };
}

function headers(req: Request, access: string) {
  const meta = clientMeta(req);
  const h = new Headers({ authorization: `Bearer ${access}`, "x-request-id": crypto.randomUUID() });
  if (meta.clientIp) h.set("x-forwarded-for", meta.clientIp);
  if (meta.userAgent) h.set("user-agent", meta.userAgent);
  return h;
}

const tooLarge = () =>
  NextResponse.json({ error: { code: "VALIDATION_FAILED", message: "berkas terlalu besar", details: { fields: { body: "TOO_LARGE" } } } }, { status: 422 });

/** Route GET/PUT gambar untuk satu jenis entitas; `path(id)` = path admin backend, mis. `rewards/{id}/image`. */
export function imageRoutes(path: (id: string) => string) {
  async function GET(req: Request, { params }: Ctx) {
    const { id } = await params;
    if (!UUID.test(id)) return errorJson(404, "NOT_FOUND", "tidak ditemukan");
    const { jar, s, err } = await session(req);
    if (!s) return err;
    const f = await fetch(`${bffConfig().apiBaseUrl}/api/v1/admin/${path(id)}`, {
      headers: headers(req, s.access), cache: "no-store", redirect: "manual",
    }).catch(() => null);
    if (!f) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
    if (f.status === 401) clearAll(jar);
    const ct = f.headers.get("content-type")?.split(";")[0].trim().toLowerCase() ?? "";
    if (f.status !== 200 || !IMAGE_TYPES.has(ct)) {
      const st = f.status === 401 || f.status === 403 ? f.status : 404;
      return errorJson(st, st === 401 ? "AUTH_INVALID" : st === 403 ? "FORBIDDEN" : "NOT_FOUND", "gambar tidak tersedia");
    }
    return new Response(f.body, {
      status: 200,
      headers: { "content-type": ct, "cache-control": "private, no-store", "x-content-type-options": "nosniff", "content-disposition": "inline" },
    });
  }

  async function PUT(req: Request, { params }: Ctx) {
    const { id } = await params;
    if (!UUID.test(id)) return errorJson(404, "NOT_FOUND", "tidak ditemukan");
    const jar0 = await cookies();
    if (!sameOrigin(req) || !csrfMatches(jar0.get(CSRF_COOKIE)?.value, req.headers.get(CSRF_HEADER))) {
      return errorJson(403, "FORBIDDEN", "token CSRF tidak sah");
    }
    if (Number(req.headers.get("content-length") ?? "0") > MAX_BYTES + 1) return tooLarge();
    const { jar, s, err } = await session(req);
    if (!s) return err;
    const body = await req.arrayBuffer();
    if (body.byteLength > MAX_BYTES + 1) return tooLarge();
    const h = headers(req, s.access);
    h.set("accept", "application/json");
    h.set("content-type", "application/octet-stream");
    const f = await fetch(`${bffConfig().apiBaseUrl}/api/v1/admin/${path(id)}`, {
      method: "PUT", headers: h, body, cache: "no-store", redirect: "manual",
    }).catch(() => null);
    if (!f) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
    if (f.status === 401) clearAll(jar);
    const text = await f.text();
    let json: unknown = null;
    try {
      json = text ? JSON.parse(text) : null;
    } catch {
      return errorJson(502, "INTERNAL_ERROR", "respons backend bukan JSON");
    }
    return NextResponse.json(json, { status: f.status, headers: { "cache-control": "no-store" } });
  }

  return { GET, PUT };
}
