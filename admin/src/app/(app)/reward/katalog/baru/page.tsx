import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { RewardForm } from "../RewardForm";

export const metadata: Metadata = { title: "Reward baru" };

// A-23 Form reward, mode buat (dokumen 39). Membuat reward butuh rewards:edit.
export default async function NewRewardPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("rewards:edit")) return <Placeholder title="Reward baru" group="Reward" denied />;
  return <RewardForm id={null} canEdit canContent={p.has("rewards:edit_content")} canStock={p.has("reward_stock:edit")} />;
}
