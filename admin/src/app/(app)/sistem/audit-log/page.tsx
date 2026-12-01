import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { AuditScreen } from "./AuditScreen";

export const metadata: Metadata = { title: "Audit log" };

// A-31 Audit log (audit_logs:view), hanya baca. Dibangun tanpa hi-fi terpisah.
export default async function AuditPage() {
  const me = await getMe();
  if (!me.permissions.includes("audit_logs:view")) return <Placeholder title="Audit log" group="Sistem" denied />;
  return <AuditScreen />;
}
