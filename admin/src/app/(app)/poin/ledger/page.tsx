import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { LedgerScreen } from "./LedgerScreen";

export const metadata: Metadata = { title: "Ledger poin" };

// A-17 Ledger poin (dokumen 46): semua mutasi poin, hanya lihat. Baris dibatasi data scope admin oleh backend.
export default async function LedgerPage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const sp = await searchParams;
  const one = (v: string | string[] | undefined) => (Array.isArray(v) ? v[0] : v);
  const id = one(sp.member_id);
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("point_ledger:view")) return <Placeholder title="Ledger poin" group="Poin" denied />;
  return <LedgerScreen canDOs={p.has("delivery_orders:view")} initialMember={id ? { id, name: one(sp.nama) ?? "member ini" } : null} />;
}
