import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { ConflictScreen } from "./ConflictScreen";

export const metadata: Metadata = { title: "Konflik & duplikat" };

// A-10 Konflik dan duplikat mapping (dokumen 46): kasus dihitung dari data mapping, hanya lihat. Data dibatasi data scope admin oleh backend.
export default async function Page() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("mappings:view")) return <Placeholder title="Konflik & duplikat" group="Customer mapping" denied />;
  return <ConflictScreen canMembers={p.has("members:view")} />;
}
