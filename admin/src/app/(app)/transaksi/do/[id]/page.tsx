import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { type DetailCan, DoDetailScreen } from "./DoDetailScreen";

export const metadata: Metadata = { title: "Detail faktur" };

// A-04 Detail DO (design/hifi-admin-do.html, disetujui 23 Nov 2026). DO di luar data scope dan DO yang tidak ada
// sama-sama dijawab 404 oleh backend (RD-5).
export default async function DoDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("delivery_orders:view")) return <Placeholder title="Detail faktur" group="Transaksi" denied />;
  const can: DetailCan = {
    sync: p.has("delivery_orders:sync"),
    adjust: p.has("points.adjustment:create"),
    audit: p.has("audit_logs:view"),
    logs: p.has("sync_logs:view"),
  };
  return <DoDetailScreen id={id} can={can} />;
}
