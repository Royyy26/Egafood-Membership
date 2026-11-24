import { cache } from "react";
import { cookies, headers } from "next/headers";
import { redirect } from "next/navigation";
import { callBackend } from "./backend";
import { readSession } from "./session";

export type CompanyRef = { database_id: string; name: string };
export type Me = {
  id: string;
  name: string;
  email: string;
  roles: string[];
  permissions: string[];
  data_scope: { all_databases: boolean; databases: CompanyRef[] };
};

/** Admin yang masuk (sekali per render). Tanpa sesi sah → halaman masuk. */
export const getMe = cache(async (): Promise<Me> => {
  const s = readSession(await cookies());
  if (!s) redirect("/masuk");
  const h = await headers();
  const r = await callBackend("/admin/me", { access: s.access, userAgent: h.get("user-agent") }).catch(() => null);
  if (!r) throw new Error("Backend tidak bisa dihubungi");
  if (r.status === 401 || r.status === 403) redirect("/masuk?berakhir=1");
  if (r.status !== 200) throw new Error(`Backend menjawab ${r.status}`);
  return (r.body as { data: Me }).data;
});
