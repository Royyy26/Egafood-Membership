"use client";

import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { isApiError, request, waitText } from "@/lib/client/api";

const MIN = 12;

// Undangan admin (/undangan) dan reset kata sandi (/reset-kata-sandi, V-2) memakai form yang sama.
export function AcceptInvitation({ reset = false }: { reset?: boolean }) {
  const [token, setToken] = useState<string | null | undefined>(undefined);
  const [pw, setPw] = useState("");
  const [pw2, setPw2] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [done, setDone] = useState(false);

  const read = useRef<string | null | undefined>(undefined);
  useEffect(() => {
    // Token ada di fragmen URL (#token=...) sehingga tidak terkirim ke server web. Setelah dibaca, fragmen
    // dihapus dari address bar dan riwayat browser. Dibaca sekali saja: efek bisa berjalan dua kali (StrictMode)
    // dan pada pembacaan kedua fragmen sudah hilang.
    if (read.current === undefined) {
      const t = new URLSearchParams(window.location.hash.slice(1)).get("token");
      read.current = t && t.length >= 20 ? t : null;
      if (window.location.hash) history.replaceState(null, "", window.location.pathname);
    }
    setToken(read.current);
  }, []);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if ([...pw].length < MIN) return setError(`Kata sandi minimal ${MIN} karakter.`);
    if (pw !== pw2) return setError("Kedua kata sandi tidak sama.");
    setBusy(true);
    setError(null);
    try {
      await request("POST", reset ? "/api/auth/password-reset" : "/api/auth/accept-invitation", { token, password: pw });
      setDone(true);
    } catch (err) {
      setBusy(false);
      if (!isApiError(err)) return setError("Terjadi kesalahan. Coba lagi.");
      if (err.code === "AUTH_INVALID") return setToken(null);
      if (err.code === "RATE_LIMITED") return setError(`Terlalu banyak percobaan. Coba lagi dalam ${waitText(err.retryAfter)}.`);
      if (err.code === "VALIDATION_FAILED") return setError(`Kata sandi minimal ${MIN} karakter.`);
      if (err.code === "NETWORK") return setError("Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi.");
      setError("Layanan sedang bermasalah. Coba lagi beberapa saat lagi.");
    }
  }

  if (token === undefined) return <p className="a-sm" aria-busy="true">Memeriksa tautan…</p>;

  if (done) {
    return (
      <div className="a-empty" style={{ padding: "8px 0 4px" }}>
        <Icon id="i-check-circle" />
        <h3>Kata sandi tersimpan</h3>
        <p>{reset
          ? "Semua sesi lama sudah keluar. Masuk dengan email dan kata sandi baru Anda."
          : "Masuk dengan email dan kata sandi baru Anda."}</p>
        <div className="a-acts">
          <Link className="a-btn pri" href="/masuk">Masuk sekarang</Link>
        </div>
      </div>
    );
  }

  if (token === null) {
    return (
      <div className="a-empty" style={{ padding: "8px 0 4px" }}>
        <Icon id="i-alert" />
        <h3>{reset ? "Tautan reset tidak berlaku" : "Tautan undangan tidak berlaku"}</h3>
        <p>Tautan sudah dipakai, sudah kedaluwarsa, atau tidak lengkap. {reset
          ? "Minta Super Admin membuat tautan reset baru."
          : "Minta admin yang mengundang Anda untuk membuat tautan baru."}</p>
      </div>
    );
  }

  return (
    <>
      <h1 className="a-h2">{reset ? "Buat kata sandi baru" : "Atur kata sandi"}</h1>
      <p className="a-sm" style={{ margin: "4px 0 0" }}>{reset
        ? "Kata sandi lama tidak berlaku lagi setelah Anda menyimpan kata sandi baru."
        : "Anda diundang sebagai admin. Buat kata sandi untuk akun Anda."}</p>
      <form onSubmit={submit} noValidate>
        {error && (
          <div className="a-note err" role="alert">
            <Icon id="i-alert" />
            <span>{error}</span>
          </div>
        )}
        <div className="a-field">
          <label htmlFor="pw">Kata sandi baru</label>
          <div className="a-in">
            <input id="pw" type="password" autoComplete="new-password" value={pw} onChange={(e) => setPw(e.target.value)} autoFocus />
          </div>
          <span className="hint">Minimal {MIN} karakter. Kalimat pendek yang mudah Anda ingat lebih aman daripada kata acak yang pendek.</span>
        </div>
        <div className="a-field">
          <label htmlFor="pw2">Ulangi kata sandi</label>
          <div className="a-in">
            <input id="pw2" type="password" autoComplete="new-password" value={pw2} onChange={(e) => setPw2(e.target.value)} />
          </div>
        </div>
        <button type="submit" className="a-btn pri block" disabled={busy} aria-busy={busy}>
          {busy ? "Menyimpan…" : "Simpan kata sandi"}
        </button>
      </form>
    </>
  );
}
