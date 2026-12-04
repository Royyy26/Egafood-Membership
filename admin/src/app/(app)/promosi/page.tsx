import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { PromosiScreen } from "./PromosiScreen";

export const metadata: Metadata = { title: "Info & Promosi" };

// V4-5 Info & Promosi (dokumen 48 §10): banner karusel dan kartu info di Beranda aplikasi member.
export default async function PromosiPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("promotions:view")) return <Placeholder title="Info & Promosi" group="Info & Promosi" denied />;
  return <PromosiScreen canEdit={p.has("promotions:edit")} />;
}
