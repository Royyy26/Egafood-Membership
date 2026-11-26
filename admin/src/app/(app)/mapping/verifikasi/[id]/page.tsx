import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { type DetailCan, VerifyDetailScreen } from "./VerifyDetailScreen";

export const metadata: Metadata = { title: "Pengajuan mapping" };

// A-03.2–A-03.9 Detail pengajuan mapping. Pengajuan di luar data scope dan yang tidak ada sama-sama dijawab 404
// oleh backend (RD-5).
export default async function MappingDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("mappings:view")) return <Placeholder title="Pengajuan mapping" group="Customer mapping" denied />;
  const can: DetailCan = {
    decide: p.has("mappings:approve"),
    unlink: p.has("mappings.unlink:create"),
    dos: p.has("delivery_orders:view"),
    approvals: p.has("approvals:view"),
  };
  return <VerifyDetailScreen id={id} can={can} />;
}
