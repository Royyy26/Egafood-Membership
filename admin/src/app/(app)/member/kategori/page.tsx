import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { CategoriesScreen } from "./CategoriesScreen";

export const metadata: Metadata = { title: "Kategori member" };

// Kategori member (dokumen 51 KM-3, Q-2): semua admin yang boleh melihat member bisa membaca; tambah, ubah,
// nonaktifkan, dan hapus hanya Super Admin (member_categories:manage). Backend tetap memeriksa izin.
export default async function MemberCategoriesPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("members:view") && !p.has("member_categories:manage")) {
    return <Placeholder title="Kategori member" group="Kelola Member" denied />;
  }
  return <CategoriesScreen canManage={p.has("member_categories:manage")} />;
}
