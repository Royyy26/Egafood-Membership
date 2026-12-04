// Struktur menu dari fondasi admin yang disetujui (design/admin-foundation.html, wireframe A-00).
// Setiap item punya izin (dokumen 19 §5.1): menu disembunyikan bila izin tidak ada, tetapi backend tetap
// memeriksa setiap permintaan (dokumen 17 §6.1).
// `stage` = tahap implementasi yang membangun layarnya (dokumen 17 §12); dipakai halaman sementara.

export type NavItem = {
  label: string;
  href: string;
  anyOf: string[]; // cukup salah satu izin
  stage: string;
  match?: string[]; // halaman lain yang termasuk menu ini (mis. tab Program poin, F-6 dokumen 47)
  // Jumlah dari backend dalam data scope admin: error sinkron terbuka (dokumen 23 §3 butir 17) dan kasus
  // Perlu ditinjau yang terbuka (A-15, dokumen 27).
  badge?: "sync_errors" | "review_open" | "approvals_to_decide" | "mappings_pending" | "redemptions_requested"; // A-29: Menunggu saya (AP-4); A-03: antrean verifikasi; A-05: Diajukan
};

export type NavGroup = {
  label: string;
  section?: string; // kelompok di sidebar (RD-4, dokumen 47); judul tampil saat kelompok berganti
  icon: string;
  href?: string; // grup tanpa sub-menu
  anyOf?: string[];
  stage?: string;
  items?: NavItem[];
};

export const NAV: NavGroup[] = [
  { label: "Overview", icon: "i-grid", href: "/", anyOf: ["dashboard:view"], stage: "I-6" },
  // Verifikasi member digabung ke tab Daftar member (F-5, dokumen 47). Member terhubung + kategori oleh admin (V3-5, dokumen 48).
  // Kelola Member (dokumen 51 KM-1): ringkasan revenue dan poin per member, serta kategori member (CRUD Super Admin).
  {
    label: "Kelola Member", section: "Operasional", icon: "i-user", items: [
      { label: "Ringkasan member", href: "/member/ringkasan", anyOf: ["members:view"], stage: "KM" },
      { label: "Daftar member", href: "/member", anyOf: ["members:view"], stage: "I-4", match: ["/member/verifikasi"] },
      { label: "Member terhubung", href: "/member/terhubung", anyOf: ["members:view"], stage: "V-3" },
      { label: "Kategori member", href: "/member/kategori", anyOf: ["members:view", "member_categories:manage"], stage: "KM" },
    ],
  },
  {
    label: "Customer mapping", section: "Operasional", icon: "i-link", items: [
      { label: "Verifikasi mapping", href: "/mapping/verifikasi", anyOf: ["mappings:view"], stage: "I-4", badge: "mappings_pending" },
      { label: "Konflik & duplikat", href: "/mapping/konflik", anyOf: ["mappings:view"], stage: "I-4" },
      { label: "Customer Accurate", href: "/mapping/customer-accurate", anyOf: ["mappings:view"], stage: "I-4" },
      { label: "Riwayat mapping", href: "/mapping/riwayat", anyOf: ["mappings:view"], stage: "I-4" },
    ],
  },
  {
    label: "Transaksi", section: "Operasional", icon: "i-receipt", items: [
      { label: "Monitoring faktur", href: "/transaksi/do", anyOf: ["delivery_orders:view"], stage: "I-3" },
      { label: "Belum diklaim", href: "/transaksi/belum-diklaim", anyOf: ["unclaimed:view"], stage: "I-3" },
      { label: "Perlu ditinjau", href: "/transaksi/perlu-ditinjau", anyOf: ["delivery_orders:view"], stage: "I-3", badge: "review_open" },
      { label: "Validasi poin", href: "/transaksi/validasi-poin", anyOf: ["points.activation:approve"], stage: "I-3" },
    ],
  },
  {
    label: "Reward", section: "Operasional", icon: "i-gift", items: [
      { label: "Katalog reward", href: "/reward/katalog", anyOf: ["rewards:view"], stage: "I-5" },
      { label: "Redemption", href: "/reward/redemption", anyOf: ["redemptions:view"], stage: "I-5", badge: "redemptions_requested" },
    ],
  },
  {
    label: "Poin", section: "Program", icon: "i-wallet", items: [
      { label: "Leaderboard tahunan", href: "/leaderboard", anyOf: ["leaderboard:view"], stage: "I-9" },
      { label: "Ledger poin", href: "/poin/ledger", anyOf: ["point_ledger:view"], stage: "I-3" },
      {
        label: "Adjustment & bonus", href: "/poin/adjustment", stage: "I-3",
        anyOf: ["points.adjustment:create", "points.adjustment:approve", "points.bonus:create", "points.bonus:approve"],
      },
      // Aturan, Produk program, dan Pengaturan poin menjadi tab satu menu (F-6, dokumen 47).
      {
        label: "Program poin", href: "/poin/program", stage: "I-3",
        anyOf: ["point_rules:view", "eligible_products:view", "excluded_customers:view"],
        match: ["/poin/aturan", "/poin/produk-program", "/poin/pengaturan"],
      },
    ],
  },
  // Info & Promosi: banner karusel dan kartu info Beranda aplikasi member (V-4, dokumen 48 §10).
  { label: "Info & Promosi", section: "Program", icon: "i-megaphone", href: "/promosi", anyOf: ["promotions:view"], stage: "V-4" },
  { label: "Laporan", section: "Program", icon: "i-chart", href: "/laporan", anyOf: ["reports:view"], stage: "I-7" },
  {
    label: "Integrasi Accurate", section: "Pengaturan", icon: "i-server", items: [
      { label: "Koneksi akun", href: "/accurate/koneksi", anyOf: ["accurate.account:view"], stage: "I-2" },
      { label: "Database", href: "/accurate/database", anyOf: ["accurate.databases:view"], stage: "I-2" },
      { label: "Log & error sinkron", href: "/accurate/log-sinkron", anyOf: ["sync_logs:view"], stage: "I-2", badge: "sync_errors" },
    ],
  },
  {
    label: "Sistem", section: "Pengaturan", icon: "i-shield", items: [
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
    const item = g.items?.find((i) => i.href === pathname || i.match?.includes(pathname));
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
    if (g.href && g.href !== "/" && pathname.startsWith(g.href + "/") && g.href.length > len) {
      best = { group: g };
      len = g.href.length;
    }
    for (const i of g.items ?? []) {
      for (const h of [i.href, ...(i.match ?? [])]) {
        if (pathname.startsWith(h + "/") && h.length > len) {
          best = { group: g, item: i };
          len = h.length;
        }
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
