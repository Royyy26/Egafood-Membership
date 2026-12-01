import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { HistoryScreen } from "./HistoryScreen";

export const metadata: Metadata = { title: "Riwayat mapping" };

// A-12 Riwayat mapping (dokumen 46): setiap perubahan status mapping, append-only. Data dibatasi data scope admin oleh backend.
export default async function Page() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("mappings:view")) return <Placeholder title="Riwayat mapping" group="Customer mapping" denied />;
  return <HistoryScreen canMembers={p.has("members:view")} />;
}
