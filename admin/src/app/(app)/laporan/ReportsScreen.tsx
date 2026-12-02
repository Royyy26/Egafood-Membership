"use client";

// A-25 Laporan (I-7, dokumen 44; low-fi wireframes/admin-lowfi-3.html, tanpa hi-fi terpisah, I7-2). Sepuluh laporan
// dari GET /admin/reports; tabel generik dari GET /admin/reports/{type} (50 baris per halaman, total atas semua baris).
// Cakupan dari top bar. Ekspor Excel/PDF berjalan di latar belakang dan diunduh dari "Ekspor saya" (I7-4).
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { download, isApiError, request } from "@/lib/client/api";
import { errText, fdt, FilterSelect, today, useAuthFail, useToast, type CompanyRef } from "../accurate/common";
import { fmoneyShort, fpts, fqty } from "../transaksi/common";
import {
  Bars, type ChartData, type ChartDef, dateOf, dm, HBars, monthLong, presetRange, PRESETS, type Preset, SERIES,
} from "../_overview/OverviewScreen";
import { SkeletonCard } from "@/components/ui";

type Kind = "TEXT" | "INT" | "NUMBER" | "MONEY" | "DATE" | "MONTH" | "STATUS";
type Column = { key: string; label: string; kind: Kind; total: boolean; options?: Record<string, string> };
type ReportDef = {
  type: string; group: "MEMBER" | "TRANSACTION" | "POINT_REWARD"; label: string; description: string; period: boolean;
  cross_company: boolean; filters: { key: string; label: string; options: { value: string; label: string }[] }[];
  chart: { x: string; series: string[]; horizontal: boolean } | null; columns: Column[];
};
type Value = string | number | null;
type Table = {
  type: string; scope: { consolidated: boolean; company: CompanyRef | null }; period: { from: string; to: string } | null;
  generated_at: string; cross_company: boolean; columns: Column[]; rows: Record<string, Value>[]; totals: Record<string, Value>;
  row_count: number; page: number; page_size: number; next_cursor: string | null;
};
type ExportStatus = "QUEUED" | "RUNNING" | "DONE" | "FAILED" | "EXPIRED";
type Export = {
  id: string; report_type: string; label: string; format: "XLSX" | "PDF"; status: ExportStatus; filters: Record<string, string>;
  company: CompanyRef | null; row_count: number | null; file_name: string | null; file_size: number | null;
  error_code: string | null; created_at: string; finished_at: string | null; expires_at: string | null;
};

const BASE = "/api/bff/reports";
const EXPORTS = "/api/bff/exports";
const FILE = "/api/export/laporan";
const TYPE_KEY = "eg_rp_type";
const GROUPS: [ReportDef["group"], string][] = [["MEMBER", "Member"], ["TRANSACTION", "Transaksi"], ["POINT_REWARD", "Poin & reward"]];

const EXPORT_ST: Record<ExportStatus, [string, string, string]> = {
  QUEUED: ["wait", "i-hourglass", "Menunggu"], RUNNING: ["wait", "i-refresh", "Dibuat"], DONE: ["ok", "i-check", "Siap diunduh"],
  FAILED: ["err", "i-alert", "Gagal"], EXPIRED: ["neu", "i-clock", "Kedaluwarsa"],
};
const EXPORT_ERR: Record<string, string> = {
  TOO_LARGE: "Baris melebihi batas ekspor. Persempit periode atau filter.",
  SETTING_REQUIRED: "Pengaturan ekspor laporan belum diisi di Konfigurasi sistem.",
  INVALID: "Filter ekspor tidak lagi berlaku. Buat ekspor baru.",
  INTERNAL: "Terjadi kesalahan saat membuat file. Coba buat ekspor baru.",
};

const dmy = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" });
const fday = (s: string) => dmy.format(dateOf(s));
const fmonth = (s: string) => monthLong.format(dateOf(s + "-01"));
const fsize = (n: number) => (n < 1024 ? `${n} B` : n < 1024 * 1024 ? `${Math.round(n / 1024)} KB` : `${(n / 1024 / 1024).toFixed(1).replace(".", ",")} MB`);
const numeric = (k: Kind) => k === "INT" || k === "MONEY" || k === "NUMBER";

function cell(c: Column, v: Value): React.ReactNode {
  if (v == null || v === "") return <span className="mu">—</span>;
  switch (c.kind) {
    case "INT": return fpts(Number(v));
    case "MONEY": return "Rp" + fmoneyShort(v);
    case "NUMBER": return fqty(String(v));
    case "DATE": return fday(String(v));
    case "MONTH": return fmonth(String(v));
    case "STATUS": return c.options?.[String(v)] ?? String(v);
    default: return String(v);
  }
}

function exportError(e: unknown): string {
  if (isApiError(e)) {
    if (e.code === "EXPORT_TOO_LARGE") {
      const max = Number(e.details?.max_rows), rows = Number(e.details?.rows);
      return `Terlalu banyak baris untuk satu file (${fpts(rows)} dari batas ${fpts(max)}). Persempit periode atau filter.`;
    }
    if (e.code === "SETTING_REQUIRED") return "Pengaturan ekspor laporan (batas baris dan lama simpan) belum diisi di Konfigurasi sistem.";
    if (e.code === "EXPORT_UNAVAILABLE") return "Penyimpanan file ekspor belum disiapkan. Hubungi tim teknis.";
    if (e.code === "EXPORT_NOT_READY") return "File ekspor belum siap atau sudah kedaluwarsa.";
  }
  return errText(e);
}

// ---------- periode ----------

function PeriodPicker({ preset, from, to, onPreset, onRange }: {
  preset: Preset; from: string; to: string; onPreset: (p: Preset) => void; onRange: (r: [string, string]) => void;
}) {
  const [open, setOpen] = useState<"" | "list" | "range">("");
  const [draft, setDraft] = useState<[string, string]>([from, to]);
  const t = today();
  useEffect(() => {
    if (!open) return;
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !(e.target as HTMLElement).closest("[data-rp-per]")) setOpen("");
    };
    document.addEventListener("keydown", close);
    document.addEventListener("mousedown", close);
    return () => { document.removeEventListener("keydown", close); document.removeEventListener("mousedown", close); };
  }, [open]);
  const label = preset === "CUSTOM" ? "Rentang tanggal" : PRESETS.find(([p]) => p === preset)![1];
  return (
    <div className="o-pop" data-rp-per>
      <button type="button" className="o-per" aria-haspopup="menu" aria-expanded={!!open} onClick={() => setOpen(open ? "" : "list")}>
        <Icon id="i-calendar" />{label} <small>{from === to ? fday(from) : `${dm.format(dateOf(from))} – ${fday(to)}`}</small><Icon id="i-chev-d" />
      </button>
      {open === "list" && (
        <div className="a-menu" role="menu" aria-label="Periode" style={{ left: 0, top: 42, width: 260 }}>
          {PRESETS.map(([p, l]) => (
            <button key={p} type="button" className="mi" role="menuitemradio" aria-checked={preset === p} onClick={() => { onPreset(p); setOpen(""); }}>
              {preset === p ? <Icon id="i-check" className="ck" /> : <span style={{ width: 16 }} />}
              <span className="tx">{l}{p === "PREV" && <small>{monthLong.format(dateOf(presetRange(p, t)[0]))}</small>}</span>
            </button>
          ))}
          <hr />
          <button type="button" className="mi" role="menuitem" onClick={() => { setDraft([from, to]); setOpen("range"); }}>
            <Icon id="i-calendar" /><span className="tx">Rentang tanggal…<small>Paling panjang 366 hari</small></span>
          </button>
        </div>
      )}
      {open === "range" && (
        <form className="a-menu o-range" aria-label="Rentang tanggal" style={{ left: 0, top: 42, width: 280 }}
          onSubmit={(e) => { e.preventDefault(); onRange(draft); setOpen(""); }}>
          <div className="a-field"><label htmlFor="rp-from">Dari</label>
            <div className="a-in"><input id="rp-from" type="date" required max={draft[1] || t} value={draft[0]} autoFocus onChange={(e) => setDraft([e.target.value, draft[1]])} /></div></div>
          <div className="a-field"><label htmlFor="rp-to">Sampai</label>
            <div className="a-in"><input id="rp-to" type="date" required min={draft[0] || undefined} max={t} value={draft[1]} onChange={(e) => setDraft([draft[0], e.target.value])} /></div></div>
          <div className="o-range-act">
            <button type="button" className="a-btn gho" onClick={() => setOpen("list")}>Batal</button>
            <button type="submit" className="a-btn pri" disabled={!draft[0] || !draft[1] || draft[0] > draft[1]}>Terapkan</button>
          </div>
        </form>
      )}
    </div>
  );
}

// ---------- grafik ----------

function ReportChart({ def, table }: { def: ReportDef; table: Table }) {
  const spec = def.chart!;
  const cols = spec.series.map((k) => table.columns.find((c) => c.key === k)!).filter(Boolean);
  const c: ChartDef = { title: def.label, sub: "", menu: "", icon: "i-chart", money: cols[0]?.kind === "MONEY", horizontal: spec.horizontal };
  const num = (v: Value) => (v == null ? 0 : Number(v));
  if (spec.horizontal) {
    const rows = [...table.rows].sort((a, b) => num(b[cols[0].key]) - num(a[cols[0].key]));
    const d: ChartData = { chart: "COMPANY_PERFORMANCE", months: [{ month: "", partial: false, through_date: null }],
      series: rows.map((r, i) => ({ key: String(i), label: String(r[spec.x] ?? "—"), values: [num(r[cols[0].key])] })) };
    if (d.series.every((s) => s.values[0] === 0)) return null;
    return <div className="r-chart o-viz"><p className="a-xs r-chart-t">{cols[0].label} per perusahaan</p><HBars c={c} d={d} /></div>;
  }
  const d: ChartData = {
    chart: "MONTHLY_TRANSACTIONS",
    months: table.rows.map((r) => ({ month: String(r[spec.x]), partial: false, through_date: null })),
    series: cols.map((col) => ({ key: col.key, label: col.label, values: table.rows.map((r) => (col.kind === "MONEY" ? String(r[col.key] ?? "0") : num(r[col.key]))) })),
  };
  if (d.months.length < 2 || d.series.every((s) => s.values.every((v) => Number(v) === 0))) return null;
  return (
    <div className="r-chart o-viz">
      <ul className="o-leg" aria-label="Keterangan">{d.series.map((s, j) => <li key={s.key}><i style={{ background: SERIES[j % 3] }} />{s.label}</li>)}</ul>
      <Bars c={c} d={d} />
    </div>
  );
}

// ---------- halaman ----------

/** Nomor halaman yang ditampilkan: pertama, terakhir, dan sekitar halaman aktif; celah jadi "…". */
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

function Pager({ page, last, busy, onPage }: { page: number; last: number; busy: boolean; onPage: (n: number) => void }) {
  return (
    <nav className="a-pg" aria-label="Halaman laporan">
      <button type="button" disabled={busy || page <= 1} aria-label="Halaman sebelumnya" onClick={() => onPage(page - 1)}><Icon id="i-chev-l" /></button>
      {pageList(page, last).map((n, i) => n === "gap" ? <span key={"g" + i} className="gap">…</span> : (
        <button key={n} type="button" aria-current={n === page ? "page" : undefined} aria-label={`Halaman ${n}`}
          disabled={busy && n !== page} onClick={() => n !== page && onPage(n)}>{n}</button>
      ))}
      <button type="button" disabled={busy || page >= last} aria-label="Halaman berikutnya" onClick={() => onPage(page + 1)}><Icon id="i-chev-r" /></button>
    </nav>
  );
}

// ---------- ekspor saya ----------

function ExportList({ items, onDownload, busy }: { items: Export[] | null; onDownload: (x: Export) => void; busy: string | null }) {
  if (!items) return <SkeletonCard card={false} className="r-exp-empty" lines={2} label="Memuat daftar ekspor…" />;
  if (items.length === 0) return <p className="a-sm r-exp-empty">Belum ada ekspor. File yang Anda buat muncul di sini dan bisa diunduh sampai masa simpannya habis.</p>;
  return (
    <ul className="r-exp-list">
      {items.map((x) => {
        const [cls, icon, label] = EXPORT_ST[x.status];
        const per = x.filters.from && x.filters.to ? (x.filters.from === x.filters.to ? fday(x.filters.from) : `${dm.format(dateOf(x.filters.from))} – ${fday(x.filters.to)}`) : "posisi saat dibuat";
        return (
          <li key={x.id}>
            <span className={"r-fmt " + x.format.toLowerCase()} aria-hidden="true">{x.format === "XLSX" ? "XLS" : "PDF"}</span>
            <span className="tx">
              <b>{x.label}</b>
              <small>{x.company?.name ?? "Konsolidasi"} · {per} · dibuat {fdt(x.created_at)}</small>
              {x.status === "FAILED" && <small className="err">{EXPORT_ERR[x.error_code ?? ""] ?? EXPORT_ERR.INTERNAL}</small>}
              {x.status === "DONE" && x.expires_at && <small>{fpts(x.row_count ?? 0)} baris · {fsize(x.file_size ?? 0)} · tersedia sampai {fdt(x.expires_at)}</small>}
            </span>
            <span className={"a-st " + cls}><Icon id={icon} />{label}</span>
            {x.status === "DONE" && (
              <button type="button" className="a-btn sec sm" disabled={busy === x.id} onClick={() => onDownload(x)}>
                <Icon id="i-download" />{busy === x.id ? "Mengunduh…" : "Unduh"}
              </button>
            )}
          </li>
        );
      })}
    </ul>
  );
}

// ---------- halaman ----------

export function ReportsScreen({ canExport, allDatabases }: { canExport: boolean; allDatabases: boolean }) {
  const fail = useAuthFail();
  const [toastEl, toast] = useToast();
  const scope = useScope();
  const dbs = useScopeDatabases();
  const locked = !allDatabases && dbs.length === 1 ? dbs[0] : null;
  const dbID = scope ?? locked?.database_id ?? null;
  const company = dbID ? dbs.find((d) => d.database_id === dbID)?.name ?? null : null;

  const [defs, setDefs] = useState<ReportDef[] | null>(null);
  const [defsErr, setDefsErr] = useState<string | null>(null);
  const [type, setType] = useState<string | null>(null);
  const [preset, setPreset] = useState<Preset>("30");
  const [custom, setCustom] = useState<[string, string] | null>(null);
  const [filters, setFilters] = useState<Record<string, string>>({});
  const t = today();
  const [from, to] = preset === "CUSTOM" && custom ? custom : presetRange(preset, t);

  const [table, setTable] = useState<Table | null>(null);
  const [loading, setLoading] = useState(false);
  // Halaman disimpan bersama filter yang berlaku; filter, periode, atau cakupan berganti → kembali ke halaman 1.
  const [pageAt, setPageAt] = useState<{ q: string; n: number }>({ q: "", n: 1 });
  const tblRef = useRef<HTMLDivElement>(null);
  const [error, setError] = useState<string | null>(null);
  const [reload, setReload] = useState(0);

  const [exports, setExports] = useState<Export[] | null>(null);
  const [creating, setCreating] = useState<"" | "XLSX" | "PDF">("");
  const [downloading, setDownloading] = useState<string | null>(null);
  const keys = useRef<Record<string, string>>({});

  useEffect(() => {
    let live = true;
    request<{ data: ReportDef[] }>("GET", BASE)
      .then((r) => {
        if (!live) return;
        setDefs(r.data);
        const saved = localStorage.getItem(TYPE_KEY);
        setType(r.data.some((d) => d.type === saved) ? saved : r.data[0]?.type ?? null);
      })
      .catch((e) => { if (live && !fail(e)) setDefsErr(errText(e)); });
    return () => { live = false; };
  }, [fail]);

  const def = useMemo(() => defs?.find((d) => d.type === type) ?? null, [defs, type]);
  const query = useMemo(() => {
    const u = new URLSearchParams();
    if (def?.period) { u.set("from", from); u.set("to", to); }
    if (dbID) u.set("database_id", dbID);
    for (const [k, v] of Object.entries(filters)) if (v) u.set(k, v);
    return u;
  }, [def, from, to, dbID, filters]);

  const qs = def ? `${def.type}?${query}` : "";
  const page = pageAt.q === qs ? pageAt.n : 1;
  useEffect(() => {
    if (!def) return;
    let live = true;
    setLoading(true);
    setError(null);
    const u = new URLSearchParams(query);
    if (page > 1) u.set("page", String(page));
    request<{ data: Table }>("GET", `${BASE}/${def.type}?${u}`)
      .then((r) => { if (live) setTable(r.data); })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); })
      .finally(() => { if (live) setLoading(false); });
    return () => { live = false; };
  }, [def, query, page, reload, fail]);

  const loadExports = useCallback(() => {
    if (!canExport) return Promise.resolve();
    return request<{ data: Export[] }>("GET", EXPORTS).then((r) => setExports(r.data)).catch((e) => { if (!fail(e)) setExports((x) => x ?? []); });
  }, [canExport, fail]);
  useEffect(() => { void loadExports(); }, [loadExports]);
  // Ekspor yang sedang dibuat dipantau sampai selesai.
  const pending = exports?.some((x) => x.status === "QUEUED" || x.status === "RUNNING");
  useEffect(() => {
    if (!pending) return;
    const id = setInterval(() => { void loadExports(); }, 2500);
    return () => clearInterval(id);
  }, [pending, loadExports]);

  const pick = (d: ReportDef) => {
    setType(d.type);
    localStorage.setItem(TYPE_KEY, d.type);
    setFilters({});
    setTable(null);
  };

  const goPage = (n: number) => {
    setPageAt({ q: qs, n });
    tblRef.current?.scrollTo({ top: 0 });
  };

  async function createExport(format: "XLSX" | "PDF") {
    if (!def) return;
    // Satu kunci idempotensi per kombinasi laporan + filter + format: klik ganda tidak membuat dua file.
    const sig = `${def.type}|${format}|${query}`;
    keys.current[sig] ??= crypto.randomUUID();
    setCreating(format);
    try {
      const body = { format, filters: Object.fromEntries(query.entries()) };
      await request("POST", `${BASE}/${def.type}/export`, body, { "idempotency-key": keys.current[sig] });
      delete keys.current[sig];
      toast({ text: `Ekspor ${format === "XLSX" ? "Excel" : "PDF"} sedang dibuat. File muncul di Ekspor saya.` });
      await loadExports();
    } catch (e) {
      if (!fail(e)) toast({ text: exportError(e), err: true });
    } finally {
      setCreating("");
    }
  }

  async function downloadExport(x: Export) {
    setDownloading(x.id);
    try {
      await download(`${FILE}/${x.id}`, x.file_name ?? "laporan");
    } catch (e) {
      if (!fail(e)) toast({ text: exportError(e), err: true });
      void loadExports();
    } finally {
      setDownloading(null);
    }
  }

  if (!defs || !def) {
    return (
      <div className="rp">
        <div className="o-hd"><div className="t"><h1 className="a-h1">Laporan</h1></div></div>
        {defsErr ? <div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{defsErr}</span></div>
          : <SkeletonCard label="Memuat daftar laporan…" />}
      </div>
    );
  }

  const cur = table?.type === def.type ? table : null;
  const hasTotals = def.columns.some((c) => c.total);
  const scopeText = dbID ? company ?? "Satu perusahaan" : allDatabases ? "Semua perusahaan" : "Semua perusahaan dalam cakupan Anda";

  return (
    <div className="rp" aria-busy={loading}>
      {toastEl}
      <div className="o-hd">
        <div className="t">
          <h1 className="a-h1">Laporan</h1>
          <p className="a-sm" style={{ margin: "4px 0 0" }}>{scopeText} · angka sama dengan definisi Overview</p>
        </div>
        {canExport && (
          <div className="a-acts">
            <button type="button" className="a-btn sec" disabled={!!creating || !cur || cur.row_count === 0} title={cur?.row_count === 0 ? "Tidak ada data untuk diekspor pada periode ini." : undefined} onClick={() => createExport("XLSX")}>
              <Icon id="i-download" />{creating === "XLSX" ? "Membuat…" : "Ekspor Excel"}
            </button>
            <button type="button" className="a-btn sec" disabled={!!creating || !cur || cur.row_count === 0} title={cur?.row_count === 0 ? "Tidak ada data untuk diekspor pada periode ini." : undefined} onClick={() => createExport("PDF")}>
              <Icon id="i-download" />{creating === "PDF" ? "Membuat…" : "Ekspor PDF"}
            </button>
          </div>
        )}
      </div>

      <div className="r-grid">
        <nav className="a-card r-nav" aria-label="Jenis laporan">
          {GROUPS.map(([g, label]) => (
            <div key={g} className="r-grp">
              <h2>{label}</h2>
              {defs.filter((d) => d.group === g).map((d) => (
                <button key={d.type} type="button" aria-current={d.type === def.type ? "page" : undefined} onClick={() => pick(d)}>{d.label}</button>
              ))}
            </div>
          ))}
        </nav>

        <div className="r-main">
          <section className="a-card r-card" aria-labelledby="rp-h">
            <div className="r-chd">
              <div className="t"><h2 id="rp-h">{def.label}</h2><p className="a-xs">{def.description}</p></div>
            </div>
            <div className="a-filters r-fbar">
              {def.period ? <PeriodPicker preset={preset} from={from} to={to} onPreset={(p) => setPreset(p)}
                onRange={(r) => { setCustom(r); setPreset("CUSTOM"); }} /> : <span className="a-fchip"><Icon id="i-clock" />Posisi saat ini</span>}
              {def.filters.map((f) => (
                <FilterSelect key={f.key} label={f.label} value={filters[f.key] ?? ""}
                  options={[["", "Semua"], ...f.options.map((o) => [o.value, o.label] as [string, string])]}
                  onChange={(v) => setFilters((x) => ({ ...x, [f.key]: v }))} />
              ))}
              {Object.values(filters).some(Boolean) && <button type="button" className="a-clear" onClick={() => setFilters({})}>Hapus filter</button>}
            </div>
            {def.cross_company && dbID && (
              <div className="a-note info r-note"><Icon id="i-info" /><span className="tx">Laporan ini lintas perusahaan: reward dan penukaran tidak terikat satu perusahaan, jadi cakupan top bar tidak membatasinya.</span></div>
            )}
            {error && (
              <div className="a-note err r-note" role="alert"><Icon id="i-alert" /><span className="tx">{error}</span>
                <button type="button" className="o-link" onClick={() => setReload((n) => n + 1)}>Coba lagi</button></div>
            )}
            {!cur ? (
              !error && <SkeletonCard card={false} lines={6} label="Memuat laporan…" />
            ) : cur.row_count === 0 ? (
              <div className="r-empty"><Icon id="i-chart" className="lg" /><p className="a-sm">Tidak ada data untuk {def.period ? "periode dan filter ini" : "cakupan ini"}.</p></div>
            ) : (
              <>
                {def.chart && cur.row_count <= cur.page_size && <ReportChart def={def} table={cur} />}
                <div className="a-tbl-wrap r-tbl-wrap" ref={tblRef}><table className="a-tbl compact r-tbl">
                  <thead><tr>{cur.columns.map((c) => <th key={c.key} className={numeric(c.kind) ? "n" : undefined}>{c.label}</th>)}</tr></thead>
                  <tbody>{cur.rows.map((r, i) => (
                    <tr key={i}>{cur.columns.map((c) => <td key={c.key} className={numeric(c.kind) ? "n" : c.kind === "TEXT" ? "tx" : undefined}>{cell(c, r[c.key])}</td>)}</tr>
                  ))}</tbody>
                  {hasTotals && (
                    <tfoot><tr>{cur.columns.map((c, i) => (
                      <td key={c.key} className={numeric(c.kind) ? "n" : undefined}>{i === 0 ? `Total ${fpts(cur.row_count)} baris` : c.total ? cell(c, cur.totals[c.key]) : ""}</td>
                    ))}</tr></tfoot>
                  )}
                </table></div>
                <div className="a-tbl-ft">
                  <span>{cur.row_count > cur.rows.length
                    ? `Menampilkan ${fpts((cur.page - 1) * cur.page_size + 1)}–${fpts((cur.page - 1) * cur.page_size + cur.rows.length)} dari ${fpts(cur.row_count)} baris`
                    : `${fpts(cur.row_count)} baris`}{hasTotals && cur.row_count > cur.rows.length ? "; total dihitung dari semua baris" : ""}. Dihitung {fdt(cur.generated_at)}.</span>
                  <span className="a-sp" />
                  {cur.row_count > cur.page_size && (
                    <Pager page={cur.page} last={Math.ceil(cur.row_count / cur.page_size)} busy={loading} onPage={goPage} />
                  )}
                </div>
              </>
            )}
          </section>

          {canExport && (
            <section className="a-card r-exp" aria-labelledby="rp-exp-h">
              <div className="hd"><h2 id="rp-exp-h">Ekspor saya</h2>
                <span className="a-xs">Excel dan PDF tanpa nomor HP dan email. Setiap ekspor dan unduhan tercatat di audit log.</span></div>
              <ExportList items={exports} onDownload={downloadExport} busy={downloading} />
            </section>
          )}
        </div>
      </div>
    </div>
  );
}
