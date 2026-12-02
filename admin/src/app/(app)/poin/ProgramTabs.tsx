import Link from "next/link";

// Tab menu Program poin (F-6, dokumen 47): Aturan poin, Produk program, dan Pengaturan poin dalam satu menu.
// Tab hanya tampil bila izinnya ada; program yang sedang dibuka ikut dibawa antar-tab.
export const PROGRAM_TABS: { href: string; label: string; anyOf: string[] }[] = [
  { href: "/poin/aturan", label: "Aturan poin", anyOf: ["point_rules:view"] },
  { href: "/poin/produk-program", label: "Produk program", anyOf: ["eligible_products:view", "excluded_customers:view"] },
  { href: "/poin/pengaturan", label: "Pengaturan poin", anyOf: ["point_rules:view"] },
];

export function ProgramTabs({ current, perms, programId }: { current: string; perms: ReadonlySet<string>; programId: string | null }) {
  const tabs = PROGRAM_TABS.filter((t) => t.anyOf.some((p) => perms.has(p)));
  if (tabs.length < 2) return null;
  const q = programId ? `?program_id=${programId}` : "";
  return (
    <nav className="a-tabs pg-tabs" aria-label="Program poin">
      {tabs.map((t) => (
        <Link key={t.href} href={t.href + q} aria-current={t.href === current ? "page" : undefined}>{t.label}</Link>
      ))}
    </nav>
  );
}
