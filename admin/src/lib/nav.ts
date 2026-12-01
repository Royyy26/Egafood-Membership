// Struktur menu dari fondasi admin yang disetujui (design/admin-foundation.html, wireframe A-00).
// Setiap item punya izin (dokumen 19 §5.1): menu disembunyikan bila izin tidak ada, tetapi backend tetap
// memeriksa setiap permintaan (dokumen 17 §6.1).
// `stage` = tahap implementasi yang membangun layarnya (dokumen 17 §12); dipakai halaman sementara.

export type NavItem = {
  label: string;
  href: string;
  anyOf: string[]; // cukup salah satu izin
  stage: string;
  // Jumlah dari backend dalam data scope admin: error sinkron terbuka (dokumen 23 §3 butir 17) dan kasus
  // Perlu ditinjau yang terbuka (A-15, dokumen 27).
  badge?: "sync_errors" | "review_open" | "approvals_to_decide" | "mappings_pending" | "redemptions_requested"; // A-29: Menunggu saya (AP-4); A-03: antrean verifikasi; A-05: Diajukan
};

export type NavGroup = {
  label: string;
  icon: string;
  href?: string; // grup tanpa sub-menu
  anyOf?: string[];
  stage?: string;
  items?: NavItem[];
};

export const NAV: NavGroup[] = [
  { label: "Overview", icon: "i-grid", href: "/", anyOf: ["dashboard:view"], stage: "I-6" },
  {
    label: "Member", icon: "i-user", items: [
      { label: "Daftar member", href: "/member", anyOf: ["members:view"], stage: "I-4" },
      { label: "Verifikasi member", href: "/member/verifikasi", anyOf: ["members:approve"], stage: "I-4" },
    ],
  },
  {
    label: "Customer mapping", icon: "i-link", items: [
      { label: "Verifikasi mapping", href: "/mapping/verifikasi", anyOf: ["mappings:view"], stage: "I-4", badge: "mappings_pending" },
      { label: "Konflik & duplikat", href: "/mapping/konflik", anyOf: ["mappings:view"], stage: "I-4" },
      { label: "Customer Accurate", href: "/mapping/customer-accurate", anyOf: ["mappings:view"], stage: "I-4" },
      { label: "Riwayat mapping", href: "/mapping/riwayat", anyOf: ["mappings:view"], stage: "I-4" },
    ],
  },
  {
    label: "Transaksi", icon: "i-receipt", items: [
      { label: "Monitoring DO", href: "/transaksi/do", anyOf: ["delivery_orders:view"], stage: "I-3" },
      { label: "Belum diklaim", href: "/transaksi/belum-diklaim", anyOf: ["unclaimed:view"], stage: "I-3" },
      { label: "Perlu ditinjau", href: "/transaksi/perlu-ditinjau", anyOf: ["delivery_orders:view"], stage: "I-3", badge: "review_open" },
      { label: "Validasi poin", href: "/transaksi/validasi-poin", anyOf: ["points.activation:approve"], stage: "I-3" },
    ],
  },
  {
    label: "Poin", icon: "i-wallet", items: [
      { label: "Leaderboard tahunan", href: "/leaderboard", anyOf: ["leaderboard:view"], stage: "I-9" },
      { label: "Ledger poin", href: "/poin/ledger", anyOf: ["point_ledger:view"], stage: "I-3" },
      {
        label: "Adjustment & bonus", href: "/poin/adjustment", stage: "I-3",
        anyOf: ["points.adjustment:create", "points.adjustment:approve", "points.bonus:create", "points.bonus:approve"],
      },
      { label: "Aturan poin", href: "/poin/aturan", anyOf: ["point_rules:view"], stage: "I-3" },
      { label: "Produk program", href: "/poin/produk-program", anyOf: ["eligible_products:view"], stage: "I-3" },
      { label: "Pengaturan poin", href: "/poin/pengaturan", anyOf: ["point_rules:view"], stage: "I-3" },
    ],
  },
  {
    label: "Reward", icon: "i-gift", items: [
      { label: "Katalog reward", href: "/reward/katalog", anyOf: ["rewards:view"], stage: "I-5" },
      { label: "Redemption", href: "/reward/redemption", anyOf: ["redemptions:view"], stage: "I-5", badge: "redemptions_requested" },
    ],
  },
  // "Campaign & banner" ada di fondasi, tetapi di luar MVP (Phase 2) dan belum punya izin di katalog,
  // jadi tidak ditampilkan (dokumen 21 §5).
  { label: "Laporan", icon: "i-chart", href: "/laporan", anyOf: ["reports:view"], stage: "I-7" },
  {
    label: "Integrasi Accurate", icon: "i-server", items: [
      { label: "Koneksi akun", href: "/accurate/koneksi", anyOf: ["accurate.account:view"], stage: "I-2" },
      { label: "Database", href: "/accurate/database", anyOf: ["accurate.databases:view"], stage: "I-2" },
      { label: "Log & error sinkron", href: "/accurate/log-sinkron", anyOf: ["sync_logs:view"], stage: "I-2", badge: "sync_errors" },
    ],
  },
  {
    label: "Sistem", icon: "i-shield", items: [
      { label: "Approval", href: "/sistem/approval", anyOf: ["approvals:view"], stage: "I-3", badge: "approvals_to_decide" },
      { label: "Pengguna & role", href: "/sistem/pengguna", anyOf: ["admin_users:view"], stage: "I-8" },
      { label: "Audit log", href: "/sistem/audit-log", anyOf: ["audit_logs:view"], stage: "I-8" },
      { label: "Konfigurasi sistem", href: "/sistem/konfigurasi", anyOf: ["settings:view"], stage: "I-8" },
    ],
  },
];

export const allowed = (perms: ReadonlySet<string>, anyOf: string[] = []) => anyOf.some((p) => perms.has(p));

/** Menu yang boleh dilihat: grup tanpa item yang diizinkan disembunyikan. */
export function visibleNav(perms: ReadonlySet<string>): NavGroup[] {
  const out: NavGroup[] = [];
  for (const g of NAV) {
    if (g.items) {
      const items = g.items.filter((i) => allowed(perms, i.anyOf));
      if (items.length) out.push({ ...g, items });
    } else if (allowed(perms, g.anyOf)) {
      out.push(g);
    }
  }
  return out;
}

export type Located = { group: NavGroup; item?: NavItem };

export function locate(pathname: string): Located | undefined {
  for (const g of NAV) {
    if (g.href === pathname) return { group: g };
    const item = g.items?.find((i) => i.href === pathname);
    if (item) return { group: g, item };
  }
  return undefined;
}

/** Seperti locate, tetapi juga mengenali halaman turunan (mis. /accurate/database/{id}) untuk menu dan breadcrumb. */
export function locateNav(pathname: string): Located | undefined {
  const exact = locate(pathname);
  if (exact) return exact;
  let best: Located | undefined;
  let len = 0;
  for (const g of NAV) {
    for (const i of g.items ?? []) {
      if (pathname.startsWith(i.href + "/") && i.href.length > len) {
        best = { group: g, item: i };
        len = i.href.length;
      }
    }
  }
  return best;
}

/** Halaman pertama yang boleh dibuka (untuk admin tanpa izin Overview). */
export function firstAllowed(perms: ReadonlySet<string>): string | undefined {
  for (const g of visibleNav(perms)) {
    if (g.href) return g.href;
    if (g.items?.length) return g.items[0].href;
  }
  return undefined;
}
