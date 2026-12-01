import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { PenggunaScreen } from "./PenggunaScreen";

export const metadata: Metadata = { title: "Pengguna & role" };

// A-30 Pengguna & role: lihat dengan admin_users:view, undang/ubah dengan admin_users:edit. Dibangun tanpa hi-fi terpisah.
export default async function PenggunaPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("admin_users:view")) return <Placeholder title="Pengguna & role" group="Sistem" denied />;
  return <PenggunaScreen meId={me.id} canEdit={p.has("admin_users:edit")} allDatabases={me.data_scope.all_databases} permissions={me.permissions} />;
}
