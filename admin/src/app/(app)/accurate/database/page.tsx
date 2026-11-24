import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { DatabaseScreen, type Can } from "./DatabaseScreen";

export const metadata: Metadata = { title: "Database" };

// A-02 Database Accurate (design/hifi-admin-database.html, disetujui 23 Nov 2026). Izin hanya mengatur tombol
// yang tampil; backend tetap memeriksa izin dan data scope di setiap permintaan.
export default async function DatabasePage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("accurate.databases:view")) return <Placeholder title="Database" group="Integrasi Accurate" denied />;
  const can: Can = {
    connect: p.has("accurate.account:configure"),
    configure: p.has("accurate.databases:configure"),
    sync: p.has("accurate.databases:sync"),
    logs: p.has("sync_logs:view"),
  };
  return <DatabaseScreen can={can} />;
}
