import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { RewardForm } from "../RewardForm";

export const metadata: Metadata = { title: "Reward" };

// A-23 Form reward, mode ubah (dokumen 39). Tanpa izin ubah, form tampil hanya-baca.
export default async function RewardPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(id)) notFound();
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("rewards:view")) return <Placeholder title="Reward" group="Reward" denied />;
  return <RewardForm key={id} id={id} canEdit={p.has("rewards:edit")} canContent={p.has("rewards:edit_content")} canStock={p.has("reward_stock:edit")} />;
}
