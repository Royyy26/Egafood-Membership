import { Shell } from "@/components/Shell";
import { getMe } from "@/lib/server/me";

// Semua halaman di grup ini butuh sesi admin. proxy.ts sudah mengalihkan tamu ke /masuk; getMe memeriksa
// ulang ke backend (sesi bisa dicabut kapan saja) dan memuat izin serta data scope terbaru.
export const dynamic = "force-dynamic";

export default async function AppLayout({ children }: { children: React.ReactNode }) {
  const me = await getMe();
  return <Shell me={me}>{children}</Shell>;
}
