import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { CustomerScreen } from "./CustomerScreen";

export const metadata: Metadata = { title: "Customer Accurate" };

// A-11 Customer Accurate per perusahaan beserta status mapping-nya (dokumen 46). Data dibatasi data scope admin oleh backend.
export default async function Page() {
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("mappings:view")) return <Placeholder title="Customer Accurate" group="Customer mapping" denied />;
  return <CustomerScreen canMembers={p.has("members:view")} />;
}
