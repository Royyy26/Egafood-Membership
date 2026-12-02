import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { ProgramTabs } from "../ProgramTabs";
import { RulesScreen } from "./RulesScreen";

export const metadata: Metadata = { title: "Aturan poin" };

// A-19 Aturan poin (design/hifi-admin-program-poin.html grup A, disetujui 24 Nov 2026). Versi baru pada program
// berlaku diajukan lewat POINT_RULE_CHANGE; keputusan Setujui atau Tolak ada di A-29.
export default async function RulesPage({ searchParams }: { searchParams: Promise<Record<string, string | undefined>> }) {
  const q = await searchParams;
  const programId = q.program_id && /^[0-9a-f-]{36}$/i.test(q.program_id) ? q.program_id : null;
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("point_rules:view")) return <Placeholder title="Aturan poin" group="Poin" denied />;
  return (
    <>
      <RulesScreen tabs={<ProgramTabs current="/poin/aturan" perms={p} programId={programId} />} canEdit={p.has("point_rules:edit")} meId={me.id} initialProgram={programId} />
    </>
  );
}
