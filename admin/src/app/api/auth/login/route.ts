// Langkah 1 masuk (A-06). Token tantangan disimpan di cookie tersegel; browser hanya tahu langkah berikutnya.
import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { callBackend, clientMeta, sessionFrom } from "@/lib/server/backend";
import { errorJson, relay, sameOrigin } from "@/lib/server/guard";
import { CHALLENGE_COOKIE, writeChallenge, writeCsrf, writeSession, type Challenge } from "@/lib/server/session";

export async function POST(req: Request) {
  if (!sameOrigin(req)) return errorJson(403, "FORBIDDEN", "origin tidak sah");
  const body = await req.json().catch(() => null);
  const r = await callBackend("/admin/auth/login", { method: "POST", body, ...clientMeta(req) }).catch(() => null);
  if (!r) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
  if (r.status !== 200) return relay(r);
  const d = (r.body as { data: {
    challenge_token?: string;
    next_step: Challenge["step"] | "PASSWORD_ONLY";
    totp_setup_uri?: string | null;
    access_token?: string;
    access_token_expires_at?: string;
    refresh_token?: string;
  } }).data;
  if (d.next_step === "PASSWORD_ONLY") {
    if (!d.access_token || !d.access_token_expires_at || !d.refresh_token) {
      return errorJson(502, "INTERNAL_ERROR", "backend mengembalikan sesi demo yang tidak lengkap");
    }
    const jar = await cookies();
    writeSession(jar, sessionFrom({
      access_token: d.access_token,
      access_token_expires_at: d.access_token_expires_at,
      refresh_token: d.refresh_token,
    }));
    writeCsrf(jar);
    jar.delete(CHALLENGE_COOKIE);
    return NextResponse.json({ data: { next_step: "PASSWORD_ONLY" } });
  }
  if (!d.challenge_token || (d.next_step !== "TOTP_VERIFY" && d.next_step !== "TOTP_SETUP")) {
    return errorJson(502, "INTERNAL_ERROR", "backend mengembalikan langkah autentikasi yang tidak valid");
  }
  // Umur cookie mengikuti token tantangan di backend (bawaan 5 menit); backend tetap memeriksa kedaluwarsanya.
  writeChallenge(await cookies(), { token: d.challenge_token, step: d.next_step, uri: d.totp_setup_uri ?? null, exp: Date.now() + 5 * 60_000 });
  return NextResponse.json({ data: { next_step: d.next_step } });
}
