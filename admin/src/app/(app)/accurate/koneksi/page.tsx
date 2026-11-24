import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { KoneksiScreen, type KoneksiCan } from "./KoneksiScreen";

export const metadata: Metadata = { title: "Koneksi akun" };

// A-26 Koneksi akun Accurate (design/hifi-admin-accurate-log.html, disetujui 24 Nov 2026). Izin hanya mengatur
// tombol yang tampil; backend tetap memeriksa izin di setiap permintaan.
export default async function KoneksiPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("accurate.account:view")) return <Placeholder title="Koneksi akun" group="Integrasi Accurate" denied />;
  const can: KoneksiCan = {
    configure: p.has("accurate.account:configure"),
    databases: p.has("accurate.databases:view"),
    audit: p.has("audit_logs:view"),
  };
  return <KoneksiScreen can={can} />;
}
