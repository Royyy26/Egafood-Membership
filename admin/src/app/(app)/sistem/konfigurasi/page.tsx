import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { KonfigurasiScreen } from "./KonfigurasiScreen";

export const metadata: Metadata = { title: "Konfigurasi sistem" };

// A-32 Konfigurasi sistem: lihat dengan settings:view, ubah dengan settings:edit (dibangun tanpa hi-fi terpisah).
export default async function KonfigurasiPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("settings:view")) return <Placeholder title="Konfigurasi sistem" group="Sistem" denied />;
  return <KonfigurasiScreen canEdit={p.has("settings:edit")} />;
}
