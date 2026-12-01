import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { ValidationScreen } from "./ValidationScreen";

export const metadata: Metadata = { title: "Validasi poin" };

// A-16 Validasi poin (dokumen 46): DO dari program dengan basis aktivasi Manual yang menunggu validasi admin.
export default async function ValidationPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("points.activation:approve")) return <Placeholder title="Validasi poin" group="Transaksi" denied />;
  return <ValidationScreen canPrograms={p.has("point_rules:view")} />;
}
