import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { DatabaseDetailScreen, type DetailCan } from "./DatabaseDetailScreen";

export const metadata: Metadata = { title: "Detail database" };

// A-27 Detail database (design/hifi-admin-accurate-log.html, disetujui 24 Nov 2026). Database di luar data scope
// dijawab 404 oleh backend.
export default async function DatabaseDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("accurate.databases:view")) return <Placeholder title="Database" group="Integrasi Accurate" denied />;
  const can: DetailCan = {
    connect: p.has("accurate.account:configure"),
    configure: p.has("accurate.databases:configure"),
    sync: p.has("accurate.databases:sync"),
    logs: p.has("sync_logs:view"),
    logsSync: p.has("sync_logs:sync"),
    settings: p.has("settings:view"),
  };
  return <DatabaseDetailScreen id={id} can={can} />;
}
