import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { ProgramTabs } from "../ProgramTabs";
import { ProductsScreen } from "./ProductsScreen";

export const metadata: Metadata = { title: "Produk program" };

// A-20 Produk program (design/hifi-admin-program-poin.html grup B, disetujui 24 Nov 2026). Produk program diatur per
// database karena kode item berbeda di setiap database; perubahannya lewat ELIGIBLE_PRODUCTS_CHANGE (PP-5).
// Customer dikecualikan langsung berlaku dengan alasan dan audit (PP-7).
export default async function ProductsPage({ searchParams }: { searchParams: Promise<Record<string, string | undefined>> }) {
  const q = await searchParams;
  const programId = q.program_id && /^[0-9a-f-]{36}$/i.test(q.program_id) ? q.program_id : null;
  const me = await getMe();
  const p = new Set(me.permissions);
  if (!p.has("eligible_products:view") && !p.has("excluded_customers:view")) {
    return <Placeholder title="Produk program" group="Poin" denied />;
  }
  return (
    <>
      <ProductsScreen
      pageTabs={<ProgramTabs current="/poin/produk-program" perms={p} programId={programId} />}
      initialDb={q.database_id ?? null}
      initialProgram={programId}
      initialTab={q.tab === "customer" ? "EXCLUDED" : q.tab === "riwayat" ? "HISTORY" : "PRODUCTS"}
      can={{
        products: p.has("eligible_products:view"), editProducts: p.has("eligible_products:edit"),
        excluded: p.has("excluded_customers:view"), editExcluded: p.has("excluded_customers:edit"),
        approvals: p.has("approvals:view"), programs: p.has("point_rules:view"),
      }} />
    </>
  );
}
