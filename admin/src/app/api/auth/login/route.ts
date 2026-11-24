// Langkah 1 masuk (A-06). Token tantangan disimpan di cookie tersegel; browser hanya tahu langkah berikutnya.
import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { callBackend, clientMeta } from "@/lib/server/backend";
import { errorJson, relay, sameOrigin } from "@/lib/server/guard";
import { writeChallenge, type Challenge } from "@/lib/server/session";

export async function POST(req: Request) {
  if (!sameOrigin(req)) return errorJson(403, "FORBIDDEN", "origin tidak sah");
  const body = await req.json().catch(() => null);
  const r = await callBackend("/admin/auth/login", { method: "POST", body, ...clientMeta(req) }).catch(() => null);
  if (!r) return errorJson(502, "INTERNAL_ERROR", "backend tidak bisa dihubungi");
  if (r.status !== 200) return relay(r);
  const d = (r.body as { data: { challenge_token: string; next_step: Challenge["step"]; totp_setup_uri: string | null } }).data;
  // Umur cookie mengikuti token tantangan di backend (bawaan 5 menit); backend tetap memeriksa kedaluwarsanya.
  writeChallenge(await cookies(), { token: d.challenge_token, step: d.next_step, uri: d.totp_setup_uri, exp: Date.now() + 5 * 60_000 });
  return NextResponse.json({ data: { next_step: d.next_step } });
}
