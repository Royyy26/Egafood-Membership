// Proksi gambar bukti mapping (A-03). CSP admin hanya mengizinkan img-src 'self', jadi browser tidak pernah
// memuat URL bertanda tangan secara langsung: BFF meminta URL lihat berumur pendek ke backend (setiap akses
// tercatat di audit log), lalu mengambil berkasnya di server dan meneruskan byte-nya.
import { cookies } from "next/headers";
import { callBackend, clientMeta, needsRefresh, refreshSession } from "@/lib/server/backend";
import { bffConfig } from "@/lib/server/config";
import { errorJson } from "@/lib/server/guard";
import { clearAll, readSession, writeSession } from "@/lib/server/session";

const IMAGE_TYPES = new Set(["image/jpeg", "image/png", "image/webp"]);
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export async function GET(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!UUID.test(id)) return errorJson(404, "NOT_FOUND", "tidak ditemukan");
  const jar = await cookies();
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
  const r = await callBackend(`/admin/mapping-evidence/${id}/url`, { access: s.access, ...meta }).catch(() => null);
  if (!r) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
  if (r.status !== 200) {
    if (r.status === 401) clearAll(jar);
    const code = r.status === 403 ? "FORBIDDEN" : r.status === 401 ? "AUTH_INVALID" : "NOT_FOUND";
    return errorJson(r.status === 403 || r.status === 401 ? r.status : 404, code, "bukti tidak tersedia");
  }
  const raw = (r.body as { data?: { url?: unknown } })?.data?.url;
  // Hanya URL penyimpanan milik backend sendiri yang diambil (bukan alamat sembarang dari respons).
  let target: URL;
  try {
    target = new URL(String(raw));
  } catch {
    return errorJson(502, "INTERNAL_ERROR", "URL bukti tidak sah");
  }
  if (target.origin !== new URL(bffConfig().apiBaseUrl).origin) return errorJson(502, "INTERNAL_ERROR", "URL bukti tidak sah");
  const f = await fetch(target, { cache: "no-store", redirect: "manual" }).catch(() => null);
  const ct = f?.headers.get("content-type")?.split(";")[0].trim().toLowerCase() ?? "";
  if (!f || f.status !== 200 || !IMAGE_TYPES.has(ct)) return errorJson(404, "NOT_FOUND", "bukti tidak tersedia");
  return new Response(f.body, {
    status: 200,
    headers: {
      "content-type": ct,
      "cache-control": "private, no-store",
      "x-content-type-options": "nosniff",
      "content-disposition": "inline",
    },
  });
}
