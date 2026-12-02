import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { ProgramTabs } from "../ProgramTabs";
import { SettingsScreen } from "./SettingsScreen";

export const metadata: Metadata = { title: "Pengaturan poin" };

// A-21 Pengaturan poin (design/hifi-admin-program-poin.html grup C, disetujui 24 Nov 2026). Draf diubah langsung;
// program yang berlaku diubah lewat pengajuan PROGRAM_CHANGE (PP-9). Backend tetap memeriksa izin di setiap permintaan.
export default async function SettingsPage({ searchParams }: { searchParams: Promise<Record<string, string | undefined>> }) {
  const q = await searchParams;
  const programId = q.program_id && /^[0-9a-f-]{36}$/i.test(q.program_id) ? q.program_id : null;
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("point_rules:view")) return <Placeholder title="Pengaturan poin" group="Poin" denied />;
  return (
    <>
      <SettingsScreen tabs={<ProgramTabs current="/poin/pengaturan" perms={p} programId={programId} />} canEdit={p.has("point_rules:edit")} initialProgram={programId} />
    </>
  );
}
