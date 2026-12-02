import { redirect } from "next/navigation";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { PROGRAM_TABS } from "../ProgramTabs";

// Menu Program poin (F-6, dokumen 47): membuka tab pertama yang boleh dilihat admin.
export default async function ProgramPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  const first = PROGRAM_TABS.find((t) => t.anyOf.some((x) => p.has(x)));
  if (!first) return <Placeholder title="Program poin" group="Poin" denied />;
  redirect(first.href);
}
