import { NextResponse } from "next/server";
import { bffConfig } from "./config";

export function errorJson(status: number, code: string, message: string) {
  return NextResponse.json({ error: { code, message }, request_id: null }, { status });
}

/**
 * Permintaan yang mengubah data harus datang dari origin web admin sendiri (lapis pertama CSRF, selain
 * SameSite=Strict dan token double-submit).
 */
export function sameOrigin(req: Request): boolean {
  const origin = req.headers.get("origin");
  return origin !== null && origin === bffConfig().origin;
}

/** Meneruskan respons backend ke browser apa adanya (status, body, Retry-After, X-Request-ID). */
export function relay(r: { status: number; body: unknown; headers: Headers }) {
  const headers = new Headers({ "cache-control": "no-store" });
  for (const h of ["retry-after", "x-request-id"]) {
    const v = r.headers.get(h);
    if (v) headers.set(h, v);
  }
  if (r.status === 204 || r.body === null) return new NextResponse(null, { status: r.status, headers });
  return NextResponse.json(r.body, { status: r.status, headers });
}
