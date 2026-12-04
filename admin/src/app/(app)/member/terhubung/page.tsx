import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { LinkedMembersScreen } from "./LinkedMembersScreen";

export const metadata: Metadata = { title: "Member terhubung" };

// V3-5 Member terhubung (dokumen 48 §8): member dengan minimal satu akun Accurate LINKED dalam data scope admin.
// Ubah kategori butuh members:edit (V3-4); backend tetap memeriksa izin dan cakupan.
export default async function LinkedMembersPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("members:view")) return <Placeholder title="Member terhubung" group="Kelola Member" denied />;
  return <LinkedMembersScreen canEdit={p.has("members:edit")} />;
}
