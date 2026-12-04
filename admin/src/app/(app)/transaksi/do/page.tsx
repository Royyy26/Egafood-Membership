import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { DoListScreen } from "./DoListScreen";

export const metadata: Metadata = { title: "Monitoring faktur" };

// A-13 Monitoring DO (design/hifi-admin-do-monitoring.html, disetujui 24 Nov 2026). Daftar dibatasi data scope
// admin oleh backend.
export default async function MonitoringDOPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("delivery_orders:view")) return <Placeholder title="Monitoring faktur" group="Transaksi" denied />;
  return <DoListScreen />;
}
