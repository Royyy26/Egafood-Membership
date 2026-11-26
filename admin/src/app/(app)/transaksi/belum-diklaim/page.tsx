import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { UnclaimedScreen } from "./UnclaimedScreen";

export const metadata: Metadata = { title: "Belum diklaim" };

// A-14 Transaksi belum diklaim (design/hifi-admin-belum-diklaim.html, dokumen 35, disetujui 26 Nov 2026). Hanya
// lihat; ekspor butuh unclaimed:export (HD-10, HD-12). Data dibatasi cakupan data admin oleh backend.
export default async function UnclaimedPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("unclaimed:view")) return <Placeholder title="Belum diklaim" group="Transaksi" denied />;
  return (
    <UnclaimedScreen canExport={p.has("unclaimed:export")} canMappings={p.has("mappings:view")}
      canDOs={p.has("delivery_orders:view")} />
  );
}
