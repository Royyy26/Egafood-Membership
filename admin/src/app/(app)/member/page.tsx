import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { MembersScreen } from "./MembersScreen";

export const metadata: Metadata = { title: "Daftar member" };

// A-07 Daftar member (dokumen 46). Data dibatasi data scope admin oleh backend. `?status=` membuka tab tertentu
// (dipakai rute lama Verifikasi member, F-5 dokumen 47).
export default async function MembersPage({ searchParams }: { searchParams: Promise<{ status?: string; category?: string }> }) {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("members:view")) return <Placeholder title="Daftar member" group="Kelola Member" denied />;
  const { status, category } = await searchParams;
  return <MembersScreen initialStatus={status ?? ""} initialCategory={category ?? ""} canMappings={p.has("mappings:view")} />;
}
