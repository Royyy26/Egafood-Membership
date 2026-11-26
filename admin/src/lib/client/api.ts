"use client";

/** reason: details.reason untuk STATE_CONFLICT (dokumen 19 §4); details: isi lain, mis. available_points. */
export type ApiError = {
  status: number; code: string; fields?: Record<string, string>; retryAfter?: number;
  reason?: string; details?: Record<string, unknown>;
};

function csrf(): string {
  const m = document.cookie.match(/(?:^|;\s*)eg_csrf=([^;]+)/);
  return m ? decodeURIComponent(m[1]) : "";
}

/** Memanggil route BFF. Melempar ApiError untuk status bukan 2xx; status 0 = jaringan. */
export async function request<T = unknown>(method: string, url: string, body?: unknown, extra?: Record<string, string>): Promise<T> {
  let res: Response;
  try {
    res = await fetch(url, {
      method,
      headers: { "content-type": "application/json", "x-csrf-token": csrf(), ...extra },
      body: body === undefined ? undefined : JSON.stringify(body),
      credentials: "same-origin",
    });
  } catch {
    throw { status: 0, code: "NETWORK" } satisfies ApiError;
  }
  if (res.status === 204) return undefined as T;
  const json = await res.json().catch(() => null);
  if (!res.ok) {
    const e = json?.error ?? {};
    throw {
      status: res.status,
      code: e.code ?? "INTERNAL_ERROR",
      fields: e.details?.fields,
      reason: typeof e.details?.reason === "string" ? e.details.reason : undefined,
      details: e.details,
      retryAfter: Number(res.headers.get("retry-after")) || undefined,
    } satisfies ApiError;
  }
  return json as T;
}

export const isApiError = (e: unknown): e is ApiError => typeof e === "object" && e !== null && "code" in e;

/** Mengunduh berkas dari route BFF khusus (mis. ekspor CSV) dengan token CSRF, lalu menyimpannya lewat browser.
 *  Galat backend tetap berupa JSON standar dan dilempar sebagai ApiError. */
export async function download(url: string, fallbackName: string): Promise<void> {
  let res: Response;
  try {
    res = await fetch(url, { headers: { "x-csrf-token": csrf() }, credentials: "same-origin" });
  } catch {
    throw { status: 0, code: "NETWORK" } satisfies ApiError;
  }
  if (!res.ok) {
    const e = (await res.json().catch(() => null))?.error ?? {};
    throw { status: res.status, code: e.code ?? "INTERNAL_ERROR", fields: e.details?.fields, details: e.details,
      retryAfter: Number(res.headers.get("retry-after")) || undefined } satisfies ApiError;
  }
  const name = /filename="?([^";]+)"?/.exec(res.headers.get("content-disposition") ?? "")?.[1] ?? fallbackName;
  const href = URL.createObjectURL(await res.blob());
  const a = document.createElement("a");
  a.href = href;
  a.download = name;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(href), 10_000);
}

/** Lama tunggu yang mudah dibaca: "1 menit", "15 menit", "30 detik". */
export function waitText(seconds?: number): string {
  if (!seconds || seconds < 60) return `${seconds ?? 60} detik`;
  return `${Math.ceil(seconds / 60)} menit`;
}
