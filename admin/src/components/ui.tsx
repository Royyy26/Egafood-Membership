// Komponen bersama design system v2 (RD-5, dokumen 47). Layar baru dan layar yang dimigrasi (R-3) memakai
// komponen ini, bukan gaya inline atau warna hex. Gaya ada di styles/egafood-v2.css (kelas a-*).
import type { ReactNode } from "react";
import { Icon } from "./Icon";

export type Tone = "ok" | "wait" | "err" | "info" | "neu";

/** Judul halaman: judul, keterangan satu kalimat, dan aksi di kanan (satu aksi utama). */
export function PageHeader({ title, desc, actions, badge }: {
  title: ReactNode; desc?: ReactNode; actions?: ReactNode; badge?: ReactNode;
}) {
  return (
    <div className="a-pagehd">
      <div className="t">
        <h1 className="a-h1 a-ttl">{title}{badge}</h1>
        {desc && <p className="a-sm">{desc}</p>}
      </div>
      {actions && <div className="a-acts">{actions}</div>}
    </div>
  );
}

/** Status selalu ikon + label (RD-1). */
export function StatusChip({ tone, icon, children }: { tone: Tone; icon: string; children: ReactNode }) {
  return <span className={`a-st ${tone}`}><Icon id={icon} />{children}</span>;
}

/** Baris angka kunci di atas halaman rekaman. `point` memakai warna poin. */
export function Facts({ items }: { items: { label: string; value: ReactNode; sub?: ReactNode; point?: boolean; muted?: boolean }[] }) {
  return (
    <div className="a-facts">
      {items.map((f) => (
        <section key={f.label}>
          <h2>{f.label}</h2>
          <b className={f.point ? "pt" : f.muted ? "mu" : undefined}>{f.value}</b>
          {f.sub && <span>{f.sub}</span>}
        </section>
      ))}
    </div>
  );
}

/** Catatan di dalam halaman; nada info (biru) bawaan. */
export function Callout({ tone = "info", icon, children, action }: {
  tone?: "info" | "warn" | "err" | "ok"; icon?: string; children: ReactNode; action?: ReactNode;
}) {
  const ic = icon ?? (tone === "ok" ? "i-check-circle" : tone === "info" ? "i-info" : "i-alert");
  return (
    <div className={`a-note ${tone} a-callout`}>
      <Icon id={ic} />
      <span className="tx">{children}</span>
      {action}
    </div>
  );
}

/** Bagian berjudul di dalam halaman (tanpa kartu pembungkus). */
export function Section({ title, action, children }: { title: ReactNode; action?: ReactNode; children: ReactNode }) {
  return (
    <section className="a-section">
      <div className="hd"><h2 className="a-h3">{title}</h2>{action}</div>
      {children}
    </section>
  );
}

/** Keadaan kosong di dalam tabel/daftar. */
export function EmptyState({ icon = "i-search", title, text, action }: { icon?: string; title: string; text?: ReactNode; action?: ReactNode }) {
  return (
    <div className="a-empty">
      <Icon id={icon} />
      <h3>{title}</h3>
      {text && <p>{text}</p>}
      {action && <div className="a-acts">{action}</div>}
    </div>
  );
}
