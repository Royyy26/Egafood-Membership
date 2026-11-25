import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { ApprovalScreen } from "./ApprovalScreen";

export const metadata: Metadata = { title: "Approval" };

// A-29 Approval (design/hifi-admin-approval.html, disetujui 25 Nov 2026). Siapa yang boleh melihat dan memutuskan
// dihitung backend (can_decide, data scope, izin checker per jenis). ?id=<uuid> membuka pengajuan langsung (AP-7).
export default async function ApprovalPage({ searchParams }: { searchParams: Promise<Record<string, string | undefined>> }) {
  const q = await searchParams;
  const me = await getMe();
  if (!me.permissions.includes("approvals:view")) return <Placeholder title="Approval" group="Sistem" denied />;
  const id = q.id && /^[0-9a-f-]{36}$/i.test(q.id) ? q.id : null;
  return <ApprovalScreen meId={me.id} linkId={id} />;
}
