import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { SummaryScreen } from "./SummaryScreen";

export const metadata: Metadata = { title: "Ringkasan member" };

// Ringkasan member (dokumen 51 KM-2): revenue, poin terkumpul, dan kategori per member. Data dibatasi data scope admin
// oleh backend. Ekspor Excel butuh reports:export.
export default async function MemberSummaryPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("members:view")) return <Placeholder title="Ringkasan member" group="Kelola Member" denied />;
  return <SummaryScreen canExport={p.has("reports:export")} />;
}
