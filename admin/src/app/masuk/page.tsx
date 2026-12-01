import type { Metadata } from "next";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { AuthFrame } from "@/components/AuthFrame";
import { readSession } from "@/lib/server/session";
import { LoginForm } from "./LoginForm";

export const metadata: Metadata = { title: "Masuk" };

export default async function MasukPage({ searchParams }: { searchParams: Promise<Record<string, string | undefined>> }) {
  if (readSession(await cookies())) redirect("/");
  const q = await searchParams;
  const notice = q.berakhir ? "Sesi Anda berakhir. Silakan masuk lagi." : q.habis ? "Waktu verifikasi habis. Silakan masuk lagi." : null;
  return (
    <AuthFrame>
      <h1 className="a-h2">Masuk ke web admin</h1>
      <p className="a-sm" style={{ margin: "4px 0 0" }}>Gunakan email dan kata sandi akun admin Anda.</p>
      <LoginForm notice={notice} localDemoAuth={
        process.env.NODE_ENV !== "production" && process.env.ADMIN_LOCAL_DEMO_AUTH === "true"
      } />
    </AuthFrame>
  );
}
