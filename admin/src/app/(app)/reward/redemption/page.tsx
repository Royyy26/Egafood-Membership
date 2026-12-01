import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { RedemptionScreen } from "./RedemptionScreen";

export const metadata: Metadata = { title: "Redemption" };

// A-05 Redemption (design/hifi-admin-redemption.html, dokumen 12, disetujui 23 Nov 2026; dibangun di I-5a, dokumen 38).
// Setujui dan tolak butuh redemptions:approve; proses, kirim, dan selesai butuh redemptions:fulfil. Backend tetap
// memeriksa setiap permintaan.
export default async function RedemptionPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("redemptions:view")) return <Placeholder title="Redemption" group="Reward" denied />;
  return <RedemptionScreen canApprove={p.has("redemptions:approve")} canFulfil={p.has("redemptions:fulfil")} />;
}
