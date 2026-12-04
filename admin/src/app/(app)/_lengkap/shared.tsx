"use client";

// Bagian bersama layar pelengkap menu (dokumen 46): member, ledger poin, adjustment, validasi poin, dan mapping
// lanjutan. Semua layar ini membaca data dari backend; aksi yang mengubah data menunggu keputusan bisnis.
import Link from "next/link";
import { useEffect, useState } from "react";
import { Icon } from "@/components/Icon";
import { request } from "@/lib/client/api";
import { type CompanyRef, errText, useAuthFail } from "../accurate/common";
import { SkeletonRows } from "@/components/ui";

export type MemberRef = { id: string; name: string; membership_number: string | null };
export type PageMeta = { page: number; page_size: number; total: number };

export const pts = new Intl.NumberFormat("id-ID");
export const fsigned = (n: number) => (n > 0 ? "+" : n < 0 ? "−" : "") + pts.format(Math.abs(n));

export const ACCOUNT_ST: Record<string, [cls: string, label: string]> = {
  INVITED: ["neu", "Diundang"],
  REGISTERED: ["neu", "Terdaftar"],
  PENDING_VERIFICATION: ["wait", "Menunggu verifikasi"],
  VERIFIED: ["ok", "Terverifikasi"],
  REJECTED: ["err", "Ditolak"],
  SUSPENDED: ["err", "Ditangguhkan"],
  INACTIVE: ["neu", "Nonaktif"],
};

export const ENTRY: Record<string, string> = {
  EARNING: "Poin masuk (pending)", ACTIVATION: "Aktivasi", DEACTIVATION: "Aktivasi dibatalkan",
  REDEMPTION: "Penukaran", REDEMPTION_REVERSAL: "Penukaran dikembalikan", BONUS: "Bonus", ADJUSTMENT: "Adjustment",
  REVERSAL: "Pembatalan", EXPIRATION: "Kedaluwarsa", DEBT_RECORDED: "Utang poin dicatat", DEBT_OFFSET: "Utang poin dilunasi",
  FORFEITURE: "Hangus (akun dihapus)",
};
export const BUCKET: Record<string, string> = { PENDING: "Pending", AVAILABLE: "Tersedia", DEBT: "Utang" };
export const SOURCE: Record<string, string> = {
  ACCRUAL: "Transaksi faktur", REDEMPTION: "Penukaran", MANUAL_ADJUSTMENT: "Adjustment manual", EXPIRY: "Kedaluwarsa", BONUS: "Bonus",
  ACCOUNT_DELETION: "Akun dihapus",
};
export const ACTOR: Record<string, string> = { ADMIN: "Admin", MEMBER: "Member", SYSTEM: "Sistem" };

export function AccountChip({ status }: { status: string }) {
  const [cls, label] = ACCOUNT_ST[status] ?? ["neu", status];
  return <span className={`a-st ${cls}`}>{label}</span>;
}

export function Company({ c }: { c: CompanyRef | null }) {
  if (!c) return <span className="mu">Tanpa perusahaan</span>;
  return <span className="a-co"><Icon id="i-building" /><span>{c.name}</span></span>;
}

/** Nomor halaman: pertama, terakhir, dan sekitar halaman aktif; celah jadi "…". */
function pageList(cur: number, last: number): (number | "gap")[] {
  const keep = new Set([1, last, cur - 1, cur, cur + 1].filter((n) => n >= 1 && n <= last));
  if (cur <= 3) [2, 3, 4].forEach((n) => n <= last && keep.add(n));
  if (cur >= last - 2) [last - 3, last - 2, last - 1].forEach((n) => n >= 1 && keep.add(n));
  const out: (number | "gap")[] = [];
  [...keep].sort((a, b) => a - b).forEach((n, i, a) => {
    if (i > 0 && n - a[i - 1] > 1) out.push("gap");
    out.push(n);
  });
  return out;
}

/** Kaki tabel: "Menampilkan a–b dari n" dan pager bernomor. */
export function TableFoot({ meta, shown, busy, onPage, unit }: {
  meta: PageMeta | null; shown: number; busy: boolean; onPage: (n: number) => void; unit: string;
}) {
  if (!meta || meta.total === 0) return null;
  const last = Math.max(1, Math.ceil(meta.total / meta.page_size));
  const first = (meta.page - 1) * meta.page_size + 1;
  return (
    <div className="a-tbl-ft lk-ft">
      <span>Menampilkan {pts.format(first)}–{pts.format(first + shown - 1)} dari {pts.format(meta.total)} {unit}</span>
      {last > 1 && (
        <nav className="a-pg" aria-label="Halaman">
          <button type="button" disabled={busy || meta.page <= 1} aria-label="Halaman sebelumnya" onClick={() => onPage(meta.page - 1)}><Icon id="i-chev-l" /></button>
          {pageList(meta.page, last).map((n, i) => n === "gap" ? <span key={"g" + i} className="gap">…</span> : (
            <button key={n} type="button" aria-current={n === meta.page ? "page" : undefined} aria-label={`Halaman ${n}`}
              disabled={busy && n !== meta.page} onClick={() => n !== meta.page && onPage(n)}>{n}</button>
          ))}
          <button type="button" disabled={busy || meta.page >= last} aria-label="Halaman berikutnya" onClick={() => onPage(meta.page + 1)}><Icon id="i-chev-r" /></button>
        </nav>
      )}
    </div>
  );
}

/** Ambil data GET dari BFF; url null = jangan ambil. Mengembalikan data terakhir selama memuat ulang. */
export function useFetch<T>(url: string | null, reload = 0) {
  const fail = useAuthFail();
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (!url) return;
    let live = true;
    setBusy(true);
    setError(null);
    request<T>("GET", url)
      .then((r) => { if (live) setData(r); })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); })
      .finally(() => { if (live) setBusy(false); });
    return () => { live = false; };
  }, [url, reload, fail]);
  return { data, error, busy };
}

/** Teks pencarian dengan jeda 300 ms. */
export function useDebounced(v: string, ms = 300) {
  const [out, setOut] = useState(v);
  useEffect(() => {
    const t = setTimeout(() => setOut(v.trim()), ms);
    return () => clearTimeout(t);
  }, [v, ms]);
  return out;
}

export function SearchBox({ value, onChange, placeholder, width = 320 }: {
  value: string; onChange: (v: string) => void; placeholder: string; width?: number;
}) {
  return (
    <label className="a-in" style={{ width }}>
      <Icon id="i-search" />
      <span className="sr-only">{placeholder}</span>
      <input type="search" value={value} maxLength={100} placeholder={placeholder} className="f1"
        onChange={(e) => onChange(e.target.value)} onKeyDown={(e) => e.key === "Escape" && onChange("")} />
      {value && <button type="button" className="a-btn gho ico sm" aria-label="Hapus pencarian" onClick={() => onChange("")}><Icon id="i-x" /></button>}
    </label>
  );
}

export function ErrorCard({ title, text, onRetry }: { title: string; text: string; onRetry: () => void }) {
  return (
    <div className="a-card"><div className="a-empty">
      <Icon id="i-alert" /><h3>{title}</h3><p>{text}</p>
      <div className="a-acts"><button type="button" className="a-btn sec" onClick={onRetry}><Icon id="i-refresh" />Coba lagi</button></div>
    </div></div>
  );
}

export function Empty({ icon = "i-check-circle", title, text }: { icon?: string; title: string; text?: string }) {
  return <div className="a-empty lk-empty"><Icon id={icon} /><h3>{title}</h3>{text && <p>{text}</p>}</div>;
}

/** Catatan untuk aksi yang belum bisa dipakai karena aturan bisnisnya belum diputuskan. */
export function PendingAction({ children }: { children: React.ReactNode }) {
  return <div className="a-note lk-pend"><Icon id="i-info" /><span className="tx">{children}</span></div>;
}

// ---------- ledger poin (A-07 detail, A-17, A-18) ----------

export type LedgerRow = {
  id: string; created_at: string; member: MemberRef; entry_type: string; bucket: string; points: number;
  bucket_balance_after: number; source_type: string; company: CompanyRef | null;
  delivery_order: { id: string; number: string } | null; related_document_no: string | null; reason: string | null;
  created_by_type: string; created_by_admin: { id: string; name: string } | null;
};

const dt = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });
export const fwhen = (s: string) => dt.format(new Date(s));

export function LedgerTable({ rows, showMember = true, canDOs, loading }: {
  rows: LedgerRow[]; showMember?: boolean; canDOs: boolean; loading?: boolean;
}) {
  const cols = showMember ? 7 : 6;
  return (
    <table className="a-tbl lk-tbl lk-ledger">
      <thead>
        <tr>
          <th style={{ width: 150 }}>Waktu</th>{showMember && <th>Member</th>}<th>Jenis</th>
          <th className="n" style={{ width: 110 }}>Poin</th><th className="n" style={{ width: 130 }}>Saldo setelah</th>
          <th>Sumber</th><th style={{ width: 140 }}>Oleh</th>
        </tr>
      </thead>
      <tbody>
        {loading && rows.length === 0 && <SkeletonRows cols={cols} label="Memuat ledger…" />}
        {rows.map((r) => (
          <tr key={r.id}>
            <td className="nw">{fwhen(r.created_at)}</td>
            {showMember && (
              <td><Link href={`/member/${r.member.id}`}><b>{r.member.name}</b></Link><span className="sub a-mono" style={{ whiteSpace: "nowrap" }}>{r.member.membership_number}</span></td>
            )}
            <td>{ENTRY[r.entry_type] ?? r.entry_type}<span className="sub">{BUCKET[r.bucket] ?? r.bucket}</span></td>
            <td className={"n lk-pts " + (r.points < 0 ? "neg" : "pos")}>{fsigned(r.points)}</td>
            <td className="n">{pts.format(r.bucket_balance_after)}</td>
            <td>
              {SOURCE[r.source_type] ?? r.source_type}
              <span className="sub">
                {r.delivery_order ? (canDOs ? <Link href={`/transaksi/do/${r.delivery_order.id}`} className="a-mono">{r.delivery_order.number}</Link> : <span className="a-mono">{r.delivery_order.number}</span>) : null}
                {r.related_document_no && <span className="a-mono"> · {r.related_document_no}</span>}
                {r.company && <> · {r.company.name}</>}
                {r.reason && <> · {r.reason}</>}
              </span>
            </td>
            <td>{r.created_by_admin?.name ?? ACTOR[r.created_by_type] ?? r.created_by_type}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
