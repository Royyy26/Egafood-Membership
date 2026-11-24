// Panggilan BFF → backend Go. Hanya dipakai di server (route handler, proxy, server component).
import { randomUUID } from "node:crypto";
import { bffConfig } from "./config";
import type { Session } from "./session";

export type BackendResult = { status: number; body: unknown; headers: Headers };

type CallOpts = {
  method?: string;
  body?: unknown;
  rawBody?: BodyInit | null;
  access?: string;
  clientIp?: string | null;
  userAgent?: string | null;
  requestId?: string;
  headers?: Record<string, string>; // header tambahan yang sudah disaring pemanggil (mis. Idempotency-Key)
};

/** Memanggil backend di /api/v1{path}. Tidak pernah melempar karena status HTTP; hanya karena jaringan. */
export async function callBackend(path: string, o: CallOpts = {}): Promise<BackendResult> {
  const h = new Headers({ accept: "application/json", "x-request-id": o.requestId ?? randomUUID() });
  if (o.body !== undefined || o.rawBody) h.set("content-type", "application/json");
  if (o.access) h.set("authorization", `Bearer ${o.access}`);
  // IP klien asli untuk audit log; backend hanya mempercayainya bila TRUST_PROXY=true.
  if (o.clientIp) h.set("x-forwarded-for", o.clientIp);
  if (o.userAgent) h.set("user-agent", o.userAgent);
  for (const [k, v] of Object.entries(o.headers ?? {})) h.set(k, v);
  const res = await fetch(bffConfig().apiBaseUrl + "/api/v1" + path, {
    method: o.method ?? "GET",
    headers: h,
    body: o.rawBody ?? (o.body !== undefined ? JSON.stringify(o.body) : undefined),
    cache: "no-store",
    redirect: "manual",
  });
  const text = await res.text();
  let body: unknown = null;
  if (text) {
    try {
      body = JSON.parse(text);
    } catch {
      body = { error: { code: "INTERNAL_ERROR", message: "respons backend bukan JSON" } };
    }
  }
  return { status: res.status, body, headers: res.headers };
}

type TokenPair = { access_token: string; access_token_expires_at: string; refresh_token: string };

export function sessionFrom(pair: TokenPair): Session {
  return { access: pair.access_token, accessExp: Date.parse(pair.access_token_expires_at), refresh: pair.refresh_token };
}

// Refresh token berotasi dan pemakaian ulang mencabut semua sesi (dokumen 17 §8.1). Permintaan paralel dengan
// cookie yang sama harus berbagi SATU panggilan refresh, jadi hasilnya disimpan sebentar per refresh token.
const inflight = new Map<string, Promise<Session | null>>();

export function refreshSession(s: Session, meta: Pick<CallOpts, "clientIp" | "userAgent"> = {}): Promise<Session | null> {
  const hit = inflight.get(s.refresh);
  if (hit) return hit;
  const p = (async () => {
    try {
      const r = await callBackend("/admin/auth/refresh", { method: "POST", body: { refresh_token: s.refresh }, ...meta });
      if (r.status !== 200) return null;
      return sessionFrom((r.body as { data: TokenPair }).data);
    } catch {
      return null;
    }
  })();
  inflight.set(s.refresh, p);
  // Hasil tetap tersedia 30 detik untuk permintaan lain yang masih membawa cookie lama.
  p.finally(() => setTimeout(() => inflight.delete(s.refresh), 30_000));
  return p;
}

/** Access token dianggap perlu diperbarui bila sisa umurnya kurang dari 60 detik. */
export const needsRefresh = (s: Session) => s.accessExp - Date.now() < 60_000;

export function clientMeta(req: Request) {
  const fwd = req.headers.get("x-forwarded-for");
  return { clientIp: fwd ? fwd.split(",")[0].trim() : null, userAgent: req.headers.get("user-agent") };
}
