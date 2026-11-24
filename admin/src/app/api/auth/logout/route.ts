import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { callBackend, clientMeta } from "@/lib/server/backend";
import { errorJson, sameOrigin } from "@/lib/server/guard";
import { clearAll, CSRF_COOKIE, CSRF_HEADER, csrfMatches, readSession } from "@/lib/server/session";

export async function POST(req: Request) {
  const jar = await cookies();
  if (!sameOrigin(req) || !csrfMatches(jar.get(CSRF_COOKIE)?.value, req.headers.get(CSRF_HEADER))) {
    return errorJson(403, "FORBIDDEN", "token CSRF tidak sah");
  }
  const s = readSession(jar);
  if (s) {
    // Sesi dicabut di backend; bila gagal (mis. token sudah kedaluwarsa), cookie tetap dihapus.
    await callBackend("/admin/auth/logout", { method: "POST", access: s.access, ...clientMeta(req) }).catch(() => null);
  }
  clearAll(jar);
  return new NextResponse(null, { status: 204 });
}
