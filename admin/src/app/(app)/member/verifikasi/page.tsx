import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { MembersScreen } from "../MembersScreen";

export const metadata: Metadata = { title: "Verifikasi member" };

// A-09 Verifikasi member (dokumen 46): member yang menunggu verifikasi. Keputusannya lewat Verifikasi mapping (A-03).
export default async function MemberVerifyPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("members:approve") || !p.has("members:view")) return <Placeholder title="Verifikasi member" group="Member" denied />;
  return <MembersScreen verify canMappings={p.has("mappings:view")} />;
}
