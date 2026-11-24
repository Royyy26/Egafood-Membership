"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Icon } from "@/components/Icon";
import { isApiError, request, waitText } from "@/lib/client/api";

export function TwoFactorForm({ setup }: { setup: boolean }) {
  const router = useRouter();
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!/^\d{6}$/.test(code)) {
      setError("Kode terdiri dari 6 angka.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await request("POST", "/api/auth/2fa", { code });
      router.replace("/");
      router.refresh();
    } catch (err) {
      setBusy(false);
      setCode("");
      if (!isApiError(err)) return setError("Terjadi kesalahan. Coba lagi.");
      if (err.code === "CHALLENGE_EXPIRED") return router.replace("/masuk?habis=1");
      if (err.code === "RATE_LIMITED") return setError(`Terlalu banyak percobaan. Coba lagi dalam ${waitText(err.retryAfter)}.`);
      if (err.code === "AUTH_INVALID") return setError("Kode salah atau sudah dipakai. Tunggu kode berikutnya, lalu coba lagi.");
      if (err.code === "NETWORK") return setError("Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi.");
      setError("Layanan sedang bermasalah. Coba lagi beberapa saat lagi.");
    }
  }

  return (
    <form onSubmit={submit} noValidate>
      {error && (
        <div className="a-note err" role="alert">
          <Icon id="i-alert" />
          <span>{error}</span>
        </div>
      )}
      <div className="a-field">
        <label htmlFor="code">Kode 6 digit</label>
        <div className={"a-in code" + (error ? " err" : "")}>
          <input id="code" inputMode="numeric" autoComplete="one-time-code" maxLength={6} autoFocus value={code}
            onChange={(e) => setCode(e.target.value.replace(/\D/g, "").slice(0, 6))} aria-invalid={!!error} />
        </div>
      </div>
      <button type="submit" className="a-btn pri block" disabled={busy || code.length !== 6} aria-busy={busy}>
        {busy ? "Memverifikasi…" : setup ? "Aktifkan dan masuk" : "Masuk"}
      </button>
      <p className="a-sm" style={{ margin: 0, textAlign: "center" }}>
        <Link className="auth-link" href="/masuk">Kembali ke halaman masuk</Link>
      </p>
    </form>
  );
}
