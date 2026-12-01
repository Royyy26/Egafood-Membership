import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { Placeholder } from "@/components/Placeholder";
import { OverviewScreen } from "./_overview/OverviewScreen";
import { allowed, firstAllowed, NAV } from "@/lib/nav";
import { getMe } from "@/lib/server/me";

export const metadata: Metadata = { title: "Overview" };

export default async function OverviewPage() {
  const me = await getMe();
  const perms = new Set(me.permissions);
  const overview = NAV.find((g) => g.href === "/")!;
  if (!allowed(perms, overview.anyOf)) {
    // Admin tanpa izin dashboard langsung dibawa ke menu pertama yang boleh ia buka.
    const next = firstAllowed(perms);
    if (next && next !== "/") redirect(next);
    return <Placeholder title="Web admin" denied />;
  }
  return <OverviewScreen perms={me.permissions} allDatabases={me.data_scope.all_databases} />;
}
