// Sesi admin di BFF (dokumen 17 §6.1, TA-4): token backend disegel AES-256-GCM di cookie HttpOnly;
// browser tidak pernah memegang access atau refresh token.
import { createCipheriv, createDecipheriv, randomBytes, timingSafeEqual } from "node:crypto";
import { bffConfig } from "./config";

export const SESSION_COOKIE = "eg_admin";
export const CHALLENGE_COOKIE = "eg_2fa";
export const CSRF_COOKIE = "eg_csrf";
export const CSRF_HEADER = "x-csrf-token";

export type Session = { access: string; accessExp: number; refresh: string };
export type Challenge = { token: string; step: "TOTP_VERIFY" | "TOTP_SETUP"; uri: string | null; exp: number };

function seal(name: string, value: unknown): string {
  const iv = randomBytes(12);
  const c = createCipheriv("aes-256-gcm", bffConfig().sessionKey, iv);
  c.setAAD(Buffer.from(name)); // cookie satu jenis tidak bisa dipakai sebagai jenis lain
  const ct = Buffer.concat([c.update(JSON.stringify(value), "utf8"), c.final()]);
  return Buffer.concat([iv, c.getAuthTag(), ct]).toString("base64url");
}

function open<T>(name: string, sealed: string | undefined): T | undefined {
  if (!sealed) return undefined;
  try {
    const raw = Buffer.from(sealed, "base64url");
    const d = createDecipheriv("aes-256-gcm", bffConfig().sessionKey, raw.subarray(0, 12));
    d.setAAD(Buffer.from(name));
    d.setAuthTag(raw.subarray(12, 28));
    return JSON.parse(Buffer.concat([d.update(raw.subarray(28)), d.final()]).toString("utf8")) as T;
  } catch {
    return undefined;
  }
}

type CookieStore = {
  get(name: string): { value: string } | undefined;
  set(name: string, value: string, opts: Record<string, unknown>): unknown;
  delete(name: string): unknown;
};

const base = () => ({ httpOnly: true, secure: bffConfig().secureCookies, sameSite: "strict" as const, path: "/" });

export const readSession = (c: Pick<CookieStore, "get">) => open<Session>(SESSION_COOKIE, c.get(SESSION_COOKIE)?.value);
export const readChallenge = (c: Pick<CookieStore, "get">) => {
  const ch = open<Challenge>(CHALLENGE_COOKIE, c.get(CHALLENGE_COOKIE)?.value);
  return ch && ch.exp > Date.now() ? ch : undefined;
};

// Cookie sesi tanpa maxAge: hilang saat browser ditutup. Umur absolut sesi tetap dijaga backend.
export function writeSession(c: CookieStore, s: Session) {
  c.set(SESSION_COOKIE, seal(SESSION_COOKIE, s), base());
}

export function writeChallenge(c: CookieStore, ch: Challenge) {
  c.set(CHALLENGE_COOKIE, seal(CHALLENGE_COOKIE, ch), { ...base(), maxAge: Math.max(1, Math.floor((ch.exp - Date.now()) / 1000)) });
}

// Token CSRF double-submit: cookie yang bisa dibaca JS halaman ini, dikirim ulang sebagai header.
export function writeCsrf(c: CookieStore) {
  c.set(CSRF_COOKIE, randomBytes(24).toString("base64url"), { ...base(), httpOnly: false });
}

export function clearAll(c: CookieStore) {
  for (const n of [SESSION_COOKIE, CHALLENGE_COOKIE, CSRF_COOKIE]) c.delete(n);
}

export function csrfMatches(cookieValue: string | undefined, header: string | null): boolean {
  if (!cookieValue || !header) return false;
  const a = Buffer.from(cookieValue);
  const b = Buffer.from(header);
  return a.length === b.length && timingSafeEqual(a, b);
}
