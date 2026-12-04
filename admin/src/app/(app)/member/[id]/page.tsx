import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { MemberDetailScreen } from "./MemberDetailScreen";

export const metadata: Metadata = { title: "Detail member" };

// A-07 Detail member (dokumen 46). Member di luar data scope dan yang tidak ada sama-sama dijawab 404 oleh backend.
export default async function MemberDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("members:view")) return <Placeholder title="Detail member" group="Kelola Member" denied />;
  return <MemberDetailScreen id={id} canMappings={p.has("mappings:view")} canLedger={p.has("point_ledger:view")} canDOs={p.has("delivery_orders:view")} canEdit={p.has("members:edit")} />;
}
