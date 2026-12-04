"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Icon } from "@/components/Icon";
import { isApiError, request, waitText } from "@/lib/client/api";

export function LoginForm({ notice }: { notice: string | null }) {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [show, setShow] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [forgot, setForgot] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!email.trim() || !password) {
      setError("Isi email dan kata sandi.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await request("POST", "/api/auth/login", { email: email.trim(), password });
      router.push("/");
      router.refresh();
    } catch (err) {
      setBusy(false);
      if (!isApiError(err)) return setError("Terjadi kesalahan. Coba lagi.");
      if (err.code === "RATE_LIMITED") return setError(`Terlalu banyak percobaan. Coba lagi dalam ${waitText(err.retryAfter)}.`);
      if (err.code === "AUTH_INVALID" || err.code === "VALIDATION_FAILED") return setError("Email atau kata sandi salah.");
      if (err.code === "NETWORK") return setError("Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi.");
      setError("Layanan sedang bermasalah. Coba lagi beberapa saat lagi.");
    }
  }

  return (
    <form onSubmit={submit} noValidate>
      {notice && !error && (
        <div className="a-note info" role="status"><Icon id="i-info" /><span>{notice}</span></div>
      )}
      {error && (
        <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>
      )}
      <div className="a-field">
        <label htmlFor="email">Email</label>
        <div className="a-in">
          <input id="email" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)}
            placeholder="nama@perusahaan.co.id" autoFocus required />
        </div>
      </div>
      <div className="a-field">
        <label htmlFor="password">Kata sandi</label>
        <div className="a-in">
          <input id="password" type={show ? "text" : "password"} autoComplete="current-password" value={password}
            onChange={(e) => setPassword(e.target.value)} required />
          {/* Ikon mata (dokumen 51 KM-5); aria-label dan tooltip menyebut aksinya. */}
          <button type="button" className="a-btn gho ico sm" onClick={() => setShow((v) => !v)} aria-pressed={show}
            aria-label={show ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"} title={show ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"}>
            <Icon id={show ? "i-eye-off" : "i-eye"} />
          </button>
        </div>
      </div>
      <button type="submit" className="a-btn pri block" disabled={busy} aria-busy={busy}>
        {busy ? "Memeriksa…" : "Masuk"}
      </button>
      <p className="a-sm ctr mt16">
        <button type="button" className="a-btn gho sm" aria-expanded={forgot} onClick={() => setForgot((v) => !v)}>Lupa kata sandi?</button>
      </p>
      {forgot && (
        <div className="a-note info" role="status">
          <Icon id="i-info" />
          <span>Hubungi Super Admin. Super Admin membuat tautan reset kata sandi dari menu Pengguna &amp; role, lalu mengirimkannya
            kepada Anda. Tautan hanya bisa dipakai sekali.</span>
        </div>
      )}
    </form>
  );
}
