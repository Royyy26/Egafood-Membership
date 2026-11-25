import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { LogScreen } from "./LogScreen";

export const metadata: Metadata = { title: "Log & error sinkron" };

// A-28 Log & error sinkron (design/hifi-admin-accurate-log.html, disetujui 24 Nov 2026).
export default async function LogPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("sync_logs:view")) return <Placeholder title="Log & error sinkron" group="Integrasi Accurate" denied />;
  return <LogScreen canSync={p.has("sync_logs:sync")} canSyncAll={p.has("accurate.databases:sync")} canViewDO={p.has("delivery_orders:view")} />;
}
