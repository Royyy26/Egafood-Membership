// Konfigurasi BFF dari variabel lingkungan (dokumen 17 §7). Dibaca saat dipakai agar `next build` tidak butuh rahasia.

export type BffConfig = {
  apiBaseUrl: string; // alamat backend Go, mis. http://localhost:8080 (jaringan privat, tidak dari browser)
  sessionKey: Buffer; // AES-256-GCM untuk cookie sesi, 32 byte base64
  origin: string; // origin web admin untuk pemeriksaan Origin/CSRF, mis. https://admin.contoh.id
  secureCookies: boolean;
};

let cached: BffConfig | undefined;

export function bffConfig(): BffConfig {
  if (cached) return cached;
  const errs: string[] = [];
  const apiBaseUrl = (process.env.API_BASE_URL ?? "").replace(/\/+$/, "");
  if (!/^https?:\/\//.test(apiBaseUrl)) errs.push("API_BASE_URL wajib diisi (mis. http://localhost:8080)");
  const key = Buffer.from(process.env.BFF_SESSION_KEY ?? "", "base64");
  if (key.length !== 32) errs.push("BFF_SESSION_KEY wajib base64 32 byte");
  const origin = (process.env.ADMIN_ORIGIN ?? "").replace(/\/+$/, "");
  if (!/^https?:\/\/[^/]+$/.test(origin)) errs.push("ADMIN_ORIGIN wajib diisi (mis. http://localhost:3000)");
  const production = process.env.NODE_ENV === "production";
  if (production && origin.startsWith("http://") && process.env.ALLOW_INSECURE_COOKIES !== "true") {
    errs.push("ADMIN_ORIGIN wajib https di produksi");
  }
  if (errs.length) throw new Error("Konfigurasi BFF tidak valid:\n- " + errs.join("\n- "));
  cached = { apiBaseUrl, sessionKey: key, origin, secureCookies: origin.startsWith("https://") };
  return cached;
}
