import type { Metadata } from "next";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import QRCode from "qrcode";
import { AuthFrame } from "@/components/AuthFrame";
import { readChallenge } from "@/lib/server/session";
import { TwoFactorForm } from "./TwoFactorForm";

export const metadata: Metadata = { title: "Verifikasi dua langkah" };

export default async function TwoFactorPage() {
  const ch = readChallenge(await cookies());
  if (!ch) redirect("/masuk?habis=1");

  if (ch.step === "TOTP_SETUP" && ch.uri) {
    // QR dibuat di server dari URI otpauth; tidak ada layanan pihak ketiga yang melihat rahasia.
    const qr = await QRCode.toDataURL(ch.uri, { errorCorrectionLevel: "M", margin: 1, width: 296 });
    const secret = new URL(ch.uri).searchParams.get("secret") ?? "";
    return (
      <AuthFrame wide>
        <p className="auth-step">Langkah 2 dari 2</p>
        <h1 className="a-h2">Aktifkan verifikasi dua langkah</h1>
        <p className="a-sm" style={{ margin: "4px 0 0" }}>Wajib untuk semua admin. Cukup sekali untuk akun ini.</p>
        <div className="qr-row">
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src={qr} alt="Kode QR untuk aplikasi authenticator" />
          <ol>
            <li>Buka aplikasi authenticator di ponsel Anda, misalnya Google Authenticator atau Microsoft Authenticator.</li>
            <li>Tambah akun, lalu pindai kode QR ini.</li>
            <li>Masukkan 6 digit kode yang muncul di aplikasi.</li>
          </ol>
        </div>
        <div className="secret">
          <span className="a-xs">Kunci manual</span>
          <code aria-label="Kunci untuk dimasukkan manual">{secret.replace(/(.{4})/g, "$1 ").trim()}</code>
        </div>
        <TwoFactorForm setup />
      </AuthFrame>
    );
  }

  return (
    <AuthFrame>
      <p className="auth-step">Langkah 2 dari 2</p>
      <h1 className="a-h2">Masukkan kode verifikasi</h1>
      <p className="a-sm" style={{ margin: "4px 0 0" }}>Buka aplikasi authenticator dan masukkan 6 digit kode untuk akun ini.</p>
      <TwoFactorForm setup={false} />
    </AuthFrame>
  );
}
