import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { ReviewScreen } from "./ReviewScreen";

export const metadata: Metadata = { title: "Perlu ditinjau" };

// A-15 Perlu ditinjau (design/hifi-admin-do-monitoring.html grup B, disetujui 24 Nov 2026). Antrean dibatasi data
// scope admin oleh backend; aksi butuh delivery_orders:sync.
export default async function ReviewPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("delivery_orders:view")) return <Placeholder title="Perlu ditinjau" group="Transaksi" denied />;
  return <ReviewScreen canAct={p.has("delivery_orders:sync")} />;
}
