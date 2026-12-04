// Lupa kata sandi admin (V-2): token dari tautan reset yang dibuat Super Admin.
import { callBackend, clientMeta } from "@/lib/server/backend";
import { errorJson, relay, sameOrigin } from "@/lib/server/guard";

export async function POST(req: Request) {
  if (!sameOrigin(req)) return errorJson(403, "FORBIDDEN", "origin tidak sah");
  const body = await req.json().catch(() => null);
  const r = await callBackend("/admin/auth/password-reset", { method: "POST", body, ...clientMeta(req) }).catch(() => null);
  if (!r) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
  return relay(r);
}
