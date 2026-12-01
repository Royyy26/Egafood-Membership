import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { AdjustmentScreen } from "./AdjustmentScreen";

export const metadata: Metadata = { title: "Adjustment & bonus" };

// A-18 Adjustment & bonus (dokumen 46): riwayat adjustment manual dan bonus dari ledger, serta pengajuannya.
export default async function AdjustmentPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  const any = ["points.adjustment:create", "points.adjustment:approve", "points.bonus:create", "points.bonus:approve"].some((x) => p.has(x));
  if (!any) return <Placeholder title="Adjustment & bonus" group="Poin" denied />;
  return <AdjustmentScreen canLedger={p.has("point_ledger:view")} canApprovals={p.has("approvals:view")} canDOs={p.has("delivery_orders:view")} />;
}
