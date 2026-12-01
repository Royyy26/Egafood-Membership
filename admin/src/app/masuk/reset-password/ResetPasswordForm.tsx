"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Icon } from "@/components/Icon";
import { isApiError, request } from "@/lib/client/api";

function VisibilityIcon({ visible }: { visible: boolean }) {
  return (
    <svg aria-hidden="true" viewBox="0 0 24 24" width="18" height="18" fill="none"
      stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      {visible ? (
        <>
          <path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12Z" />
          <circle cx="12" cy="12" r="3" />
        </>
      ) : (
        <>
          <path d="M3 3 21 21" />
          <path d="M10.6 5.2A10.8 10.8 0 0 1 12 5c6.4 0 10 7 10 7a14.8 14.8 0 0 1-3.1 3.8M6.2 6.3C3.5 8.1 2 12 2 12s3.6 7 10 7a10.7 10.7 0 0 0 4-.8" />
          <path d="M9.9 9.9a3 3 0 0 0 4.2 4.2" />
        </>
      )}
    </svg>
  );
}

export function ResetPasswordForm() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmation, setConfirmation] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirmation, setShowConfirmation] = useState(false);
  const [busy, setBusy] = useState(false);
  const [complete, setComplete] = useState(false);
  const [completeMessage, setCompleteMessage] = useState("");
  const [error, setError] = useState<string | null>(null);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (password !== confirmation) {
      setError("Konfirmasi kata sandi tidak sama.");
      return;
    }
    setBusy(true);
    setError(null);
    let resetComplete = false;
    try {
      await request("POST", "/api/auth/local-password-reset", { email: email.trim(), password });
      resetComplete = true;
      const login = await request<{ data: { next_step: string } }>("POST", "/api/auth/login", {
        email: email.trim(),
        password,
      });
      if (login.data.next_step !== "PASSWORD_ONLY") {
        setCompleteMessage("Kata sandi lokal sudah diperbarui, tetapi login otomatis tidak tersedia. Silakan masuk kembali.");
        setComplete(true);
        return;
      }
      router.replace("/");
      router.refresh();
    } catch (err) {
      if (resetComplete) {
        setCompleteMessage("Jika akun admin lokal tersedia, kata sandinya sudah diperbarui. Login otomatis gagal; silakan kembali ke halaman masuk.");
        setComplete(true);
      } else if (!isApiError(err)) {
        setError("Terjadi kesalahan. Coba lagi.");
      } else if (err.code === "NETWORK") {
        setError("Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi.");
      } else if (err.code === "VALIDATION_FAILED") {
        setError("Periksa email dan kata sandi. Kata sandi demo harus 8 karakter atau lebih.");
      } else {
        setError("Reset kata sandi lokal tidak tersedia. Pastikan mode demo lokal aktif.");
      }
    } finally {
      setBusy(false);
    }
  }

  if (complete) {
    return (
      <>
        <div className="a-note info" role="status"><Icon id="i-check" /><span>{completeMessage}</span></div>
        <p className="a-sm" style={{ textAlign: "center", margin: "14px 0 0" }}>
          <a href="/masuk">Kembali ke halaman masuk</a>
        </p>
      </>
    );
  }

  return (
    <form onSubmit={submit} noValidate>
      <div className="a-note info" role="note">
        <Icon id="i-info" />
        <span>Hanya untuk demo lokal di mesin development. Reset ini tidak mengirim email dan bukan untuk production.</span>
      </div>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
      <div className="a-field">
        <label htmlFor="reset-email">Email admin</label>
        <div className="a-in">
          <input id="reset-email" type="email" autoComplete="username" value={email}
            onChange={(e) => setEmail(e.target.value)} required />
        </div>
      </div>
      <div className="a-field">
        <label htmlFor="new-password">Kata sandi baru</label>
        <div className="a-in">
          <input id="new-password" type={showPassword ? "text" : "password"} autoComplete="new-password" minLength={8} maxLength={200}
            value={password} onChange={(e) => setPassword(e.target.value)} required />
          <button type="button" className="a-btn gho sm" onClick={() => setShowPassword((v) => !v)}
            aria-pressed={showPassword} aria-label={showPassword ? "Sembunyikan kata sandi baru" : "Tampilkan kata sandi baru"}>
            <VisibilityIcon visible={showPassword} />
          </button>
        </div>
        <span className="hint">Minimal 8 karakter untuk demo lokal.</span>
      </div>
      <div className="a-field">
        <label htmlFor="confirm-password">Ulangi kata sandi baru</label>
        <div className="a-in">
          <input id="confirm-password" type={showConfirmation ? "text" : "password"} autoComplete="new-password" minLength={8} maxLength={200}
            value={confirmation} onChange={(e) => setConfirmation(e.target.value)} required />
          <button type="button" className="a-btn gho sm" onClick={() => setShowConfirmation((v) => !v)}
            aria-pressed={showConfirmation} aria-label={showConfirmation ? "Sembunyikan konfirmasi kata sandi" : "Tampilkan konfirmasi kata sandi"}>
            <VisibilityIcon visible={showConfirmation} />
          </button>
        </div>
      </div>
      <button type="submit" className="a-btn pri block" disabled={busy} aria-busy={busy}>
        {busy ? "Memperbarui…" : "Reset kata sandi"}
      </button>
      <p className="a-sm" style={{ textAlign: "center", margin: "14px 0 0" }}>
        <a href="/masuk">Kembali ke halaman masuk</a>
      </p>
    </form>
  );
}
