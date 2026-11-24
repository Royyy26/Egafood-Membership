// Langkah 2 masuk: kode TOTP. Berhasil → cookie sesi tersegel + token CSRF baru.
import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { callBackend, clientMeta, sessionFrom } from "@/lib/server/backend";
import { errorJson, relay, sameOrigin } from "@/lib/server/guard";
import { CHALLENGE_COOKIE, readChallenge, writeCsrf, writeSession } from "@/lib/server/session";

export async function POST(req: Request) {
  if (!sameOrigin(req)) return errorJson(403, "FORBIDDEN", "origin tidak sah");
  const jar = await cookies();
  const ch = readChallenge(jar);
  if (!ch) return errorJson(401, "CHALLENGE_EXPIRED", "sesi masuk kedaluwarsa");
  const body = (await req.json().catch(() => null)) as { code?: unknown } | null;
  const r = await callBackend("/admin/auth/2fa/verify", {
    method: "POST", body: { challenge_token: ch.token, code: body?.code }, ...clientMeta(req),
  }).catch(() => null);
  if (!r) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
  if (r.status !== 200) return relay(r);
  writeSession(jar, sessionFrom((r.body as { data: Parameters<typeof sessionFrom>[0] }).data));
  writeCsrf(jar);
  jar.delete(CHALLENGE_COOKIE);
  return new NextResponse(null, { status: 204 });
}
