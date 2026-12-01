import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { ReportsScreen } from "./ReportsScreen";

export const metadata: Metadata = { title: "Laporan" };

// A-25 Laporan (I-7, dokumen 44, disetujui 30 Nov 2026; dibangun dari low-fi tanpa hi-fi terpisah, I7-2). Lihat dengan
// reports:view; ekspor Excel/PDF dan "Ekspor saya" dengan reports:export. Data dibatasi cakupan data admin oleh backend.
export default async function ReportsPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("reports:view")) return <Placeholder title="Laporan" denied />;
  return <ReportsScreen canExport={p.has("reports:export")} allDatabases={me.data_scope.all_databases} />;
}
