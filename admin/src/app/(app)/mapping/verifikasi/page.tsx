import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { VerifyListScreen } from "./VerifyListScreen";

export const metadata: Metadata = { title: "Verifikasi mapping" };

// A-03 Verifikasi mapping (design/hifi-admin-mapping.html, disetujui 23 Nov 2026). Antrean dibatasi data scope
// admin oleh backend.
export default async function VerifikasiMappingPage() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("mappings:view")) return <Placeholder title="Verifikasi mapping" group="Customer mapping" denied />;
  return <VerifyListScreen />;
}
