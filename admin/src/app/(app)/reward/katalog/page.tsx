import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { KatalogScreen } from "./KatalogScreen";

export const metadata: Metadata = { title: "Katalog reward" };

// A-22 Katalog reward (dokumen 39; dibangun langsung tanpa hi-fi terpisah). Backend tetap memeriksa izin di setiap permintaan.
export default async function KatalogPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("rewards:view")) return <Placeholder title="Katalog reward" group="Reward" denied />;
  return <KatalogScreen canEdit={p.has("rewards:edit")} />;
}
