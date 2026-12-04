// Masuk admin (A-06, V-2): email + kata sandi, tanpa 2FA. Token backend disegel di cookie HttpOnly;
// browser hanya menerima 204.
import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { callBackend, clientMeta, sessionFrom } from "@/lib/server/backend";
import { errorJson, relay, sameOrigin } from "@/lib/server/guard";
import { writeCsrf, writeSession } from "@/lib/server/session";

export async function POST(req: Request) {
  if (!sameOrigin(req)) return errorJson(403, "FORBIDDEN", "origin tidak sah");
  const body = await req.json().catch(() => null);
  const r = await callBackend("/admin/auth/login", { method: "POST", body, ...clientMeta(req) }).catch(() => null);
  if (!r) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
  if (r.status !== 200) return relay(r);
  const jar = await cookies();
  writeSession(jar, sessionFrom((r.body as { data: Parameters<typeof sessionFrom>[0] }).data));
  writeCsrf(jar);
  return new NextResponse(null, { status: 204 });
}
