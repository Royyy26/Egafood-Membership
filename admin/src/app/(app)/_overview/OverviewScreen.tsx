"use client";

// A-01 Overview (design/hifi-admin-overview.html, dokumen 16, disetujui RO-1–RO-7). Satu layar untuk konsolidasi dan
// satu perusahaan; cakupan dari top bar. Angka mengikuti definisi RO-2 di backend (GET /admin/dashboard/overview),
// grafik per bulan 6 bulan terakhir (GET /admin/dashboard/charts/{chart}). Nama perusahaan dari data, bukan kode.
import Link from "next/link";
import { useCategories } from "@/lib/client/categories";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases, useSetScope } from "@/components/Shell";
import { request } from "@/lib/client/api";
import { type CompanyRef, errText, fdate, fdt, fdty, fsince, today, useAuthFail } from "../accurate/common";
import { fmoneyShort, fpts } from "../transaksi/common";
import { SkeletonBlock, SkeletonPage } from "@/components/ui";

type SyncState = "POINTS_RUNNING" | "POINTS_PAUSED" | "NOT_ACTIVE" | "DEACTIVATED" | "PROBLEM";
type TodoKind = "MAPPING_QUEUE" | "MEMBER_VERIFICATION" | "REDEMPTION_QUEUE" | "NEEDS_REVIEW" | "APPROVALS" | "SYNC_ERRORS";
type Overview = {
  scope: { consolidated: boolean; company: CompanyRef | null };
  period: { from: string; to: string };
  data_as_of: string;
  members: { total: number; by_category: Record<string, number>; active_30d: number; pending_verification: number };
  transactions: { delivery_orders: number; counted_amount: string; unclaimed_delivery_orders: number };
  points: { issued: number; redeemed: number | null; outstanding: number | null; pending?: number };
  redemptions: { count: number };
  databases: { active: number; total: number; problem: number };
  per_company?: {
    company: CompanyRef; delivery_orders: number; counted_amount: string; points_issued: number; points_pending: number;
    sync_state: SyncState; data_as_of: string | null;
  }[];
  todo: { kind: TodoKind; count: number; oldest_at: string | null; actionable: boolean }[];
};
type ChartKey = "MEMBER_GROWTH" | "MONTHLY_TRANSACTIONS" | "COUNTED_SALES" | "POINT_DISTRIBUTION" | "REDEMPTION_TREND" | "COMPANY_PERFORMANCE";
export type ChartData = {
  chart: ChartKey;
  months: { month: string; partial: boolean; through_date: string | null }[];
  series: { key: string; label: string | null; values: (number | string)[] }[];
};

const BASE = "/api/bff/dashboard";
const CHART_KEY = "eg_ov_chart";
const VIEW_KEY = "eg_ov_table";
export const SERIES = ["var(--series-1)", "var(--series-2)", "var(--series-3)"];

// ---------- periode ----------

export type Preset = "7" | "30" | "MONTH" | "PREV" | "90" | "CUSTOM";
const iso = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
export const dateOf = (s: string) => new Date(s + "T00:00:00");
const plusDays = (s: string, n: number) => { const d = dateOf(s); d.setDate(d.getDate() + n); return iso(d); };
export const dm = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short" });
export const monthLong = new Intl.DateTimeFormat("id-ID", { month: "long", year: "numeric" });
const monthShort = new Intl.DateTimeFormat("id-ID", { month: "short" });
const compact = new Intl.NumberFormat("id-ID", { notation: "compact", maximumFractionDigits: 1 });

export function presetRange(p: Preset, t: string): [string, string] {
  const d = dateOf(t);
  switch (p) {
    case "7": return [plusDays(t, -6), t];
    case "90": return [plusDays(t, -89), t];
    case "MONTH": return [iso(new Date(d.getFullYear(), d.getMonth(), 1)), t];
    case "PREV": return [iso(new Date(d.getFullYear(), d.getMonth() - 1, 1)), iso(new Date(d.getFullYear(), d.getMonth(), 0))];
    default: return [plusDays(t, -29), t];
  }
}
export const PRESETS: [Preset, string][] = [["7", "7 hari terakhir"], ["30", "30 hari terakhir"], ["MONTH", "Bulan ini"], ["PREV", "Bulan lalu"], ["90", "90 hari terakhir"]];
/** Label pendek untuk kepala blok angka ("Transaksi · 30 hari"). */
function periodTag(p: Preset, from: string, to: string): string {
  switch (p) {
    case "7": return "7 hari";
    case "30": return "30 hari";
    case "90": return "90 hari";
    case "MONTH": return "bulan ini";
    case "PREV": return monthShort.format(dateOf(from));
    default: return from === to ? dm.format(dateOf(from)) : `${dm.format(dateOf(from))} – ${dm.format(dateOf(to))}`;
  }
}

// ---------- label ----------

const CONN: Record<SyncState, [string, string]> = {
  POINTS_RUNNING: ["", "Terhubung"], POINTS_PAUSED: ["", "Terhubung"], PROBLEM: ["err", "Bermasalah"],
  NOT_ACTIVE: ["neu", "Belum aktif"], DEACTIVATED: ["neu", "Dinonaktifkan"],
};
const TODO: Record<TodoKind, { icon: string; label: string; href: string; perm: string }> = {
  MAPPING_QUEUE: { icon: "i-link", label: "Verifikasi mapping", href: "/mapping/verifikasi", perm: "mappings:view" },
  MEMBER_VERIFICATION: { icon: "i-idcard", label: "Member menunggu verifikasi", href: "/member?status=PENDING_VERIFICATION", perm: "members:view" },
  REDEMPTION_QUEUE: { icon: "i-redeem", label: "Redemption diajukan", href: "/reward/redemption", perm: "redemptions:view" },
  APPROVALS: { icon: "i-shield", label: "Approval menunggu", href: "/sistem/approval", perm: "approvals:view" },
  NEEDS_REVIEW: { icon: "i-receipt", label: "Faktur perlu ditinjau", href: "/transaksi/perlu-ditinjau", perm: "delivery_orders:view" },
  SYNC_ERRORS: { icon: "i-server", label: "Error sinkron terbuka", href: "/accurate/log-sinkron", perm: "sync_logs:view" },
};

/** "2 hari 6 jam", "3 jam", "kurang dari 1 jam". */
function age(s: string): string {
  const h = Math.floor((Date.now() - Date.parse(s)) / 3_600_000);
  if (h < 1) return "kurang dari 1 jam";
  if (h < 24) return `${h} jam`;
  const d = Math.floor(h / 24), r = h % 24;
  return r ? `${d} hari ${r} jam` : `${d} hari`;
}

export type ChartDef = {
  title: string; sub: string; menu: string; icon: string; money?: boolean; stacked?: boolean; horizontal?: boolean;
  names?: Record<string, string>;
};
const CHARTS: Record<ChartKey, ChartDef> = {
  MEMBER_GROWTH: { title: "Pertumbuhan member", sub: "Member baru per bulan, per kategori", menu: "Member baru per bulan, per kategori",
    icon: "i-user", stacked: true }, // nama seri = nama kategori dari backend (dokumen 51)
  MONTHLY_TRANSACTIONS: { title: "Transaksi bulanan", sub: "Jumlah faktur dari member terhubung, 6 bulan terakhir",
    menu: "Jumlah faktur dari member terhubung", icon: "i-receipt", names: { DELIVERY_ORDERS: "Faktur" } },
  COUNTED_SALES: { title: "Penjualan dihitung", sub: "Nilai pembelian produk program, 6 bulan terakhir · Rupiah",
    menu: "Nilai pembelian produk program", icon: "i-wallet", money: true, names: { COUNTED_AMOUNT: "Nilai dihitung" } },
  POINT_DISTRIBUTION: { title: "Distribusi poin", sub: "Per bulan, 6 bulan terakhir · poin", menu: "Diterbitkan, ditukar, dibatalkan",
    icon: "i-chart", names: { ISSUED: "Diterbitkan", REDEEMED: "Ditukar", CANCELLED: "Dibatalkan" } },
  REDEMPTION_TREND: { title: "Tren redemption", sub: "Pengajuan per bulan, per status", menu: "Pengajuan per bulan, per status",
    icon: "i-redeem", stacked: true, names: { IN_PROGRESS: "Berjalan", COMPLETED: "Selesai", REJECTED_CANCELLED: "Ditolak atau batal" } },
  COMPANY_PERFORMANCE: { title: "Performa perusahaan", sub: "Poin terbit per perusahaan, total 6 bulan terakhir",
    menu: "Poin terbit per perusahaan", icon: "i-building", horizontal: true },
};
const CHART_ORDER: ChartKey[] = ["MEMBER_GROWTH", "MONTHLY_TRANSACTIONS", "COUNTED_SALES", "POINT_DISTRIBUTION", "REDEMPTION_TREND", "COMPANY_PERFORMANCE"];

const val = (v: number | string) => (typeof v === "number" ? v : Number(v));
const seriesName = (c: ChartDef, s: ChartData["series"][number]) => s.label ?? c.names?.[s.key] ?? s.key;
const fval = (c: ChartDef, v: number | string) => (c.money ? "Rp" + fmoneyShort(v) : fpts(val(v)));

/** Batas atas sumbu yang rapi (1, 2, 2,5, 5 × 10^n) dan garis bantu. */
function niceTicks(max: number): number[] {
  if (max <= 0) return [0, 1];
  const raw = max / 4;
  const p = 10 ** Math.floor(Math.log10(raw));
  const step = [1, 2, 2.5, 5, 10].map((m) => m * p).find((s) => s >= raw) ?? 10 * p;
  const out = [];
  for (let t = 0; t < max + step * 0.999; t += step) out.push(Math.round(t * 1e6) / 1e6);
  return out;
}

function useWidth<T extends HTMLElement>(): [React.RefObject<T | null>, number] {
  const ref = useRef<T>(null);
  const [w, setW] = useState(620);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const ro = new ResizeObserver(([e]) => setW(Math.max(320, Math.floor(e.contentRect.width))));
    ro.observe(el);
    return () => ro.disconnect();
  }, []);
  return [ref, w];
}

// ---------- grafik ----------

export function Bars({ c, d }: { c: ChartDef; d: ChartData }) {
  const [ref, W] = useWidth<HTMLDivElement>();
  const [hi, setHi] = useState<number | null>(null);
  const H = 212, L = 56, T = 8, B = 40, R = 8;
  const pw = W - L - R, ph = H - T - B, n = d.months.length, gw = pw / n;
  const k = d.series.length;
  const totals = d.months.map((_, i) => (c.stacked ? d.series.reduce((a, s) => a + val(s.values[i]), 0) : Math.max(0, ...d.series.map((s) => val(s.values[i])))));
  const ticks = niceTicks(Math.max(...totals));
  const max = ticks[ticks.length - 1];
  const bw = c.stacked || k === 1 ? 24 : 18;
  const tot = c.stacked ? bw : k * bw + (k - 1) * 2;
  const y = (v: number) => T + ph - (v / max) * ph;
  const bar = (x: number, top: number, bottom: number, round: boolean, fill: string, key: string) => {
    const h = Math.max(bottom - top, 0);
    if (h <= 0) return null;
    const r = round ? Math.min(4, h) : 0;
    return <path key={key} fill={fill} d={`M${x},${bottom}V${top + r}Q${x},${top} ${x + r},${top}H${x + bw - r}Q${x + bw},${top} ${x + bw},${top + r}V${bottom}Z`} />;
  };
  const label = `${c.title}, ${monthLong.format(dateOf(d.months[0].month + "-01"))} sampai ${monthLong.format(dateOf(d.months[n - 1].month + "-01"))}`;
  return (
    <div className="o-plot" ref={ref}>
      <svg width={W} height={H} role="img" aria-label={label}>
        {hi != null && <rect x={L + hi * gw + 4} y={T} width={gw - 8} height={ph} rx={6} fill="var(--cr-100)" />}
        {ticks.map((t) => (
          <g key={t}>
            <line x1={L} x2={W - R} y1={y(t)} y2={y(t)} stroke="var(--grid)" strokeWidth={1} />
            <text x={L - 8} y={y(t) + 4} textAnchor="end">{t === 0 ? "0" : compact.format(t)}</text>
          </g>
        ))}
        {d.months.map((m, i) => {
          const x0 = L + i * gw + (gw - tot) / 2;
          const dim = hi != null && hi !== i ? 0.55 : 1;
          let acc = 0;
          const top = c.stacked ? d.series.map((s, j) => (val(s.values[i]) > 0 ? j : -1)).reduce((a, b) => Math.max(a, b), -1) : -1;
          return (
            <g key={m.month} opacity={dim}>
              {d.series.map((s, j) => {
                const v = val(s.values[i]);
                if (c.stacked) {
                  const b0 = y(acc), b1 = y(acc + v);
                  acc += v;
                  // Celah 2 px antarsegmen bertumpuk.
                  return bar(x0, b1, j === 0 ? b0 : b0 - 2, j === top, SERIES[j % 3], s.key);
                }
                return bar(x0 + j * (bw + 2), y(v), T + ph, true, SERIES[j % 3], s.key);
              })}
              <text x={L + i * gw + gw / 2} y={T + ph + 18} textAnchor="middle">{monthShort.format(dateOf(m.month + "-01"))}</text>
              {m.partial && m.through_date && (
                <text x={L + i * gw + gw / 2} y={T + ph + 34} textAnchor="middle">s.d. {dateOf(m.through_date).getDate()}</text>
              )}
              <rect x={L + i * gw} y={T} width={gw} height={ph} fill="transparent" tabIndex={0}
                aria-label={`${monthLong.format(dateOf(m.month + "-01"))}: ${d.series.map((s) => `${seriesName(c, s)} ${fval(c, s.values[i])}`).join(", ")}`}
                onMouseEnter={() => setHi(i)} onMouseLeave={() => setHi(null)} onFocus={() => setHi(i)} onBlur={() => setHi(null)} />
            </g>
          );
        })}
        <line x1={L} x2={W - R} y1={T + ph} y2={T + ph} stroke="var(--line-strong)" strokeWidth={1} />
      </svg>
      {hi != null && (() => {
        const m = d.months[hi];
        const left = L + hi * gw + gw / 2;
        const flip = left > W - 200;
        const prev = hi > 0 && k === 1 ? val(d.series[0].values[hi - 1]) : null;
        const cur = k === 1 ? val(d.series[0].values[hi]) : null;
        const delta = prev && cur != null && !m.partial ? Math.round(((cur - prev) / prev) * 100) : null;
        return (
          <div className="o-tip" style={flip ? { right: W - left + gw / 2, top: 0 } : { left: left + gw / 2, top: 0 }} aria-hidden="true">
            {k === 1 ? (
              <>
                <b>{fval(c, d.series[0].values[hi])}{c.money ? "" : c.names?.DELIVERY_ORDERS ? " faktur" : ""}</b>
                <span>{monthLong.format(dateOf(m.month + "-01"))}{m.partial && m.through_date ? ` · s.d. ${fdate(m.through_date)}` : ""}
                  {delta != null && delta !== 0 ? ` · ${delta > 0 ? "naik" : "turun"} ${Math.abs(delta)}% dari bulan sebelumnya` : ""}</span>
              </>
            ) : (
              <>
                <span>{monthLong.format(dateOf(m.month + "-01"))}{m.partial && m.through_date ? ` · s.d. ${fdate(m.through_date)}` : ""}</span>
                {d.series.map((s, j) => (
                  <span className="k" key={s.key}><i style={{ background: SERIES[j % 3] }} />{seriesName(c, s)}<em>{fval(c, s.values[hi])}</em></span>
                ))}
              </>
            )}
          </div>
        );
      })()}
    </div>
  );
}

/** Performa perusahaan: batang horizontal, total 6 bulan, urut terbesar (urutan dari backend). */
export function HBars({ c, d }: { c: ChartDef; d: ChartData }) {
  const rows = d.series.map((s) => ({ s, total: s.values.reduce<number>((a, v) => a + val(v), 0) }));
  const max = niceTicks(Math.max(0, ...rows.map((r) => r.total))).at(-1)!;
  return (
    <ul className="o-hbar" aria-label={c.title}>
      {rows.map(({ s, total }) => (
        <li key={s.key}>
          <span className="nm" title={seriesName(c, s)}>{seriesName(c, s)}</span>
          <span className="tr"><i style={{ width: `${max ? (total / max) * 100 : 0}%` }} /></span>
          <span className="v">{fpts(total)}</span>
        </li>
      ))}
    </ul>
  );
}

function ChartTable({ c, d }: { c: ChartDef; d: ChartData }) {
  if (c.horizontal) {
    return (
      <div className="a-tbl-wrap"><table className="a-tbl compact o-ctbl">
        <thead><tr><th>Perusahaan</th>{d.months.map((m) => <th key={m.month} className="n">{monthShort.format(dateOf(m.month + "-01"))}</th>)}</tr></thead>
        <tbody>{d.series.map((s) => (
          <tr key={s.key}><td>{seriesName(c, s)}</td>{s.values.map((v, i) => <td key={i} className="n">{fpts(val(v))}</td>)}</tr>
        ))}</tbody>
      </table></div>
    );
  }
  return (
    <div className="a-tbl-wrap"><table className="a-tbl compact o-ctbl">
      <thead><tr><th>Bulan</th>{d.series.map((s) => <th key={s.key} className="n">{seriesName(c, s)}</th>)}</tr></thead>
      <tbody>{d.months.map((m, i) => (
        <tr key={m.month}>
          <td>{monthLong.format(dateOf(m.month + "-01"))}{m.partial && m.through_date && <span className="a-xs"> (s.d. {dateOf(m.through_date).getDate()})</span>}</td>
          {d.series.map((s) => <td key={s.key} className="n">{c.money ? fmoneyShort(s.values[i]) : fpts(val(s.values[i]))}</td>)}
        </tr>
      ))}</tbody>
    </table></div>
  );
}

function ChartCard({ dbID, company, reload, onFail }: {
  dbID: string | null; company: string | null; reload: number; onFail: (e: unknown) => boolean;
}) {
  const [key, setKey] = useState<ChartKey>("POINT_DISTRIBUTION");
  const [table, setTable] = useState(false);
  const [menu, setMenu] = useState(false);
  const [data, setData] = useState<ChartData | null>(null);
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    const k = localStorage.getItem(CHART_KEY) as ChartKey | null;
    if (k && CHARTS[k]) setKey(k);
    setTable(localStorage.getItem(VIEW_KEY) === "1");
  }, []);
  useEffect(() => {
    let live = true;
    setError(null);
    const u = dbID ? `?database_id=${encodeURIComponent(dbID)}` : "";
    request<{ data: ChartData }>("GET", `${BASE}/charts/${key}${u}`)
      .then((r) => { if (live) setData(r.data); })
      .catch((e) => { if (live && !onFail(e)) setError(errText(e)); });
    return () => { live = false; };
  }, [key, dbID, reload, onFail]);
  useEffect(() => {
    if (!menu) return;
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !(e.target as HTMLElement).closest("[data-chart-pop]")) setMenu(false);
    };
    document.addEventListener("keydown", close);
    document.addEventListener("mousedown", close);
    return () => { document.removeEventListener("keydown", close); document.removeEventListener("mousedown", close); };
  }, [menu]);

  const c = CHARTS[key];
  const cur = data?.chart === key ? data : null;
  const empty = cur && (cur.series.length === 0 || cur.series.every((s) => s.values.every((v) => val(v) === 0)));
  const last = cur?.months.at(-1);
  const note = key === "REDEMPTION_TREND" && company ? "Lintas perusahaan; penukaran tidak dibagi per perusahaan"
    : company && key === "POINT_DISTRIBUTION" ? `Hanya poin dari faktur ${company}`
    : last?.partial && last.through_date ? `${monthShort.format(dateOf(last.month + "-01"))} dihitung sampai ${fdate(last.through_date)}` : "";
  const pick = (k: ChartKey) => { setKey(k); localStorage.setItem(CHART_KEY, k); setMenu(false); };
  const flip = () => { setTable((t) => { localStorage.setItem(VIEW_KEY, t ? "0" : "1"); return !t; }); };

  return (
    <section className="a-card o-chart o-viz" aria-labelledby="ch-h">
      <div className="chd">
        <div className="t"><h2 id="ch-h">{c.title}</h2><span className="a-xs">{c.sub}</span></div>
        <div className="o-pop" data-chart-pop>
          <button type="button" className="o-pick" aria-haspopup="menu" aria-expanded={menu} onClick={() => setMenu(!menu)}>
            <Icon id="i-chart" />Ganti grafik<Icon id="i-chev-d" />
          </button>
          {menu && (
            <div className="a-menu" role="menu" aria-label="Pilih grafik" style={{ right: 0, top: 38, width: 300 }}>
              {CHART_ORDER.map((k) => (
                <button key={k} type="button" className="mi" role="menuitemradio" aria-checked={k === key} onClick={() => pick(k)}>
                  <Icon id={k === key ? "i-check" : CHARTS[k].icon} className={k === key ? "ck" : undefined} />
                  <span className="tx">{CHARTS[k].title}<small>{CHARTS[k].menu}</small></span>
                </button>
              ))}
            </div>
          )}
        </div>
      </div>
      {error ? (
        <div className="o-cempty"><div><p className="a-sm">{error}</p></div></div>
      ) : !cur ? (
        <SkeletonBlock label="Memuat grafik…" />
      ) : empty ? (
        <div className="o-cempty"><div><Icon id="i-chart" className="lg" />
          <p className="a-sm">{key === "COMPANY_PERFORMANCE" || key === "POINT_DISTRIBUTION"
            ? "Belum ada data bulanan. Grafik muncul setelah ada poin yang diterbitkan."
            : "Belum ada data bulanan untuk grafik ini."}</p></div></div>
      ) : table ? (
        <ChartTable c={c} d={cur} />
      ) : (
        <>
          {cur.series.length > 1 && !c.horizontal && (
            <ul className="o-leg" aria-label="Keterangan">
              {cur.series.map((s, j) => <li key={s.key}><i style={{ background: SERIES[j % 3] }} />{seriesName(c, s)}</li>)}
            </ul>
          )}
          {c.horizontal ? <HBars c={c} d={cur} /> : <Bars c={c} d={cur} />}
        </>
      )}
      <div className="o-cft">
        {cur && !empty && <button type="button" className="o-link" onClick={flip}>{table ? "Lihat sebagai grafik" : "Lihat sebagai tabel"}</button>}
        <span className="a-sp" />
        <span>{note}</span>
      </div>
    </section>
  );
}

// ---------- halaman ----------

function Rows({ items }: { items: [string, React.ReactNode, boolean?][] }) {
  return (
    <dl className="o-rows">
      {items.map(([k, v, mu]) => <div key={k}><dt>{k}</dt><dd className={mu ? "mu" : undefined}>{v}</dd></div>)}
    </dl>
  );
}

export function OverviewScreen({ perms, allDatabases }: { perms: string[]; allDatabases: boolean }) {
  const memberCats = useCategories();
  const fail = useAuthFail();
  const scope = useScope();
  const setScope = useSetScope();
  const dbs = useScopeDatabases();
  const can = useMemo(() => new Set(perms), [perms]);
  // Admin yang dibatasi ke satu perusahaan selalu melihat perusahaan itu (A-01.8).
  const locked = !allDatabases && dbs.length === 1 ? dbs[0] : null;
  const dbID = scope ?? locked?.database_id ?? null;

  const [preset, setPreset] = useState<Preset>("30");
  const [custom, setCustom] = useState<[string, string] | null>(null);
  const [draft, setDraft] = useState<[string, string]>(["", ""]);
  const [perMenu, setPerMenu] = useState<"" | "list" | "range">("");
  const t = today();
  const [from, to] = preset === "CUSTOM" && custom ? custom : presetRange(preset, t);

  const [data, setData] = useState<Overview | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [reload, setReload] = useState(0);

  useEffect(() => {
    let live = true;
    const u = new URLSearchParams({ from, to });
    if (dbID) u.set("database_id", dbID);
    setLoading(true);
    setError(null);
    request<{ data: Overview }>("GET", `${BASE}/overview?${u}`)
      .then((r) => { if (live) setData(r.data); })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); })
      .finally(() => { if (live) setLoading(false); });
    return () => { live = false; };
  }, [from, to, dbID, reload, fail]);

  useEffect(() => {
    if (!perMenu) return;
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !(e.target as HTMLElement).closest("[data-per-pop]")) setPerMenu("");
    };
    document.addEventListener("keydown", close);
    document.addEventListener("mousedown", close);
    return () => { document.removeEventListener("keydown", close); document.removeEventListener("mousedown", close); };
  }, [perMenu]);

  const refresh = useCallback(() => setReload((n) => n + 1), []);
  // Data lama tetap tampil saat memuat cakupan atau periode lain; angka diganti setelah jawaban datang.
  const o = data;
  const one = o ? !o.scope.consolidated : !!dbID;
  const company = o?.scope.company?.name ?? null;
  const tag = periodTag(preset, from, to);
  const presetLabel = preset === "CUSTOM" ? "Rentang tanggal" : PRESETS.find(([p]) => p === preset)![1];

  if (!o) {
    return (
      <div className="ov">
        <div className="o-hd"><div className="t"><h1 className="a-h1">Overview</h1></div></div>
        {error ? (
          <div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{error}</span>
            <button type="button" className="o-link" onClick={refresh}><Icon id="i-refresh" />Coba lagi</button></div>
        ) : <SkeletonPage title={false} label="Memuat Overview…" />}
      </div>
    );
  }

  const m = o.members, tr = o.transactions, pt = o.points;
  const pcs = o.per_company ?? [];
  const problems = pcs.filter((c) => c.sync_state === "PROBLEM");
  const inactive = pcs.filter((c) => c.sync_state === "NOT_ACTIVE");
  const errLink = can.has("sync_logs:view") ? ["/accurate/log-sinkron", "Lihat error"] : can.has("accurate.databases:view") ? ["/accurate/database", "Buka Database"] : null;
  const alerts: { tone: "err" | "info"; icon: string; body: React.ReactNode; link?: [string, string] | null }[] = [];
  for (const c of problems) {
    alerts.push({ tone: "err", icon: "i-wifi-off", link: errLink as [string, string] | null, body: <><b>Koneksi {c.company.name} bermasalah.</b>{c.data_as_of
      ? <> Angka {c.company.name} di halaman ini memakai data sampai {fsince(c.data_as_of)}.</> : <> Belum ada sinkron yang berhasil.</>}</> });
  }
  if (one && o.databases.problem > 0) {
    alerts.push({ tone: "err", icon: "i-wifi-off", link: errLink as [string, string] | null,
      body: <><b>Koneksi {company} bermasalah.</b> Angka di halaman ini memakai data sampai {fsince(o.data_as_of)}.</> });
  }
  if (inactive.length) {
    alerts.push({ tone: "info", icon: "i-server", link: can.has("accurate.databases:view") ? ["/accurate/database", "Buka Database"] : null,
      body: <><b>{inactive.length} database belum aktif:</b> {inactive.map((c) => c.company.name).join(", ")}. Belum diproses sampai diaktifkan.</> });
  }
  if (m.total === 0 && tr.unclaimed_delivery_orders > 0) {
    alerts.push({ tone: "info", icon: "i-info", link: can.has("unclaimed:view") ? ["/transaksi/belum-diklaim", "Lihat faktur belum diklaim"] : null,
      body: <><b>{fpts(tr.unclaimed_delivery_orders)} faktur menunggu member.</b> Poin dari faktur ini masuk ke member setelah customer-nya mendaftar dan terhubung, selama masih dalam masa klaim.</> });
  }

  // Urutan dan nama kategori dari backend; kategori kosong yang nonaktif tidak ditampilkan (dokumen 51 KM-4).
  const cats = (memberCats.length ? memberCats : Object.keys(m.by_category).map((code) => ({ code, name: code, is_active: true })))
    .map((c) => [c.name, m.by_category[c.code] ?? 0, c.is_active] as const).filter(([, v, on]) => on || v > 0);
  const team = o.todo.length > 0 && o.todo.every((x) => !x.actionable);

  return (
    <div className="ov" aria-busy={loading}>
      <div className="o-hd">
        <div className="t">
          <h1 className="a-h1">Overview</h1>
          <p className="a-sm" style={{ margin: "4px 0 0" }}>
            {one ? company : allDatabases ? "Semua perusahaan" : "Semua perusahaan dalam cakupan Anda"} · poin dan transaksi dihitung dari faktur penjualan Accurate
          </p>
        </div>
        <span className="o-fresh">Data sampai {fdty(o.data_as_of)} · <button type="button" className="a-btn gho ico sm o-reload" onClick={refresh} disabled={loading} aria-label={loading ? "Memuat…" : "Muat ulang"} title="Muat ulang"><Icon id="i-refresh" /></button></span>
        <div className="o-pop" data-per-pop>
          <button type="button" className="o-per" aria-haspopup="menu" aria-expanded={!!perMenu} onClick={() => setPerMenu(perMenu ? "" : "list")}>
            <Icon id="i-calendar" />{presetLabel} <small>{fdate(from) === fdate(to) ? fdate(from) : `${dm.format(dateOf(from))} – ${dm.format(dateOf(to))}`}</small><Icon id="i-chev-d" />
          </button>
          {perMenu === "list" && (
            <div className="a-menu" role="menu" aria-label="Periode" style={{ right: 0, top: 42, width: 260 }}>
              {PRESETS.map(([p, label]) => {
                const [f, tt] = presetRange(p, t);
                const sub = p === "MONTH" ? `${dateOf(f).getDate()} – ${fdate(tt)}` : p === "PREV" ? monthLong.format(dateOf(f)) : "";
                return (
                  <button key={p} type="button" className="mi" role="menuitemradio" aria-checked={preset === p}
                    onClick={() => { setPreset(p); setPerMenu(""); }}>
                    {preset === p ? <Icon id="i-check" className="ck" /> : <span style={{ width: 16 }} />}
                    <span className="tx">{label}{sub && <small>{sub}</small>}</span>
                  </button>
                );
              })}
              <hr />
              <button type="button" className="mi" role="menuitem" onClick={() => { setDraft([from, to]); setPerMenu("range"); }}>
                <Icon id="i-calendar" /><span className="tx">Rentang tanggal…</span>
              </button>
            </div>
          )}
          {perMenu === "range" && (
            <form className="a-menu o-range" aria-label="Rentang tanggal" style={{ right: 0, top: 42, width: 280 }}
              onSubmit={(e) => { e.preventDefault(); setCustom(draft); setPreset("CUSTOM"); setPerMenu(""); }}>
              <div className="a-field"><label htmlFor="ov-from">Dari</label>
                <div className="a-in"><input id="ov-from" type="date" required max={draft[1] || t} value={draft[0]} autoFocus onChange={(e) => setDraft([e.target.value, draft[1]])} /></div></div>
              <div className="a-field"><label htmlFor="ov-to">Sampai</label>
                <div className="a-in"><input id="ov-to" type="date" required min={draft[0] || undefined} max={t} value={draft[1]} onChange={(e) => setDraft([draft[0], e.target.value])} /></div></div>
              <div className="o-range-act">
                <button type="button" className="a-btn gho" onClick={() => setPerMenu("list")}>Batal</button>
                <button type="submit" className="a-btn pri" disabled={!draft[0] || !draft[1] || draft[0] > draft[1]}>Terapkan</button>
              </div>
            </form>
          )}
        </div>
      </div>

      {error && (
        <div className="o-alerts"><div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{error} Angka di bawah dari pemuatan sebelumnya.</span>
          <button type="button" className="o-link" onClick={refresh}><Icon id="i-refresh" />Coba lagi</button></div></div>
      )}
      {alerts.length > 0 && (
        <div className="o-alerts">
          {alerts.map((a, i) => (
            <div key={i} className={"a-note " + a.tone} role={a.tone === "err" ? "alert" : "status"}>
              <Icon id={a.icon} /><span className="tx">{a.body}</span>
              {a.link && <Link href={a.link[0]}>{a.link[1]}</Link>}
            </div>
          ))}
        </div>
      )}

      <div className="a-card o-kpi">
        <section aria-label="Member">
          <h2>Member</h2>
          <span className="o-lbl">Total member</span>
          <span className="o-big">{fpts(m.total)}</span>
          <span className="o-sub">{m.total ? cats.map(([k, v]) => `${k} ${fpts(v)}`).join(" · ") : "belum ada member terdaftar"}</span>
          <Rows items={[["Member aktif", fpts(m.active_30d)], ["Menunggu verifikasi", fpts(m.pending_verification)]]} />
        </section>
        <section aria-label={`Transaksi, ${tag}`}>
          <h2>Transaksi · {tag}</h2>
          <span className="o-lbl">Faktur</span>
          <span className="o-big">{fpts(tr.delivery_orders)}</span>
          <span className="o-sub">Faktur dari member terhubung</span>
          <Rows items={[["Nilai dihitung", "Rp" + fmoneyShort(tr.counted_amount)], ["Faktur belum diklaim", fpts(tr.unclaimed_delivery_orders)]]} />
        </section>
        <section aria-label={`Poin, ${tag}`}>
          <h2>Poin · {tag}</h2>
          <span className="o-lbl">Poin diterbitkan</span>
          <span className="o-big">{fpts(pt.issued)}</span>
          <span className="o-sub">termasuk yang masih tertunda</span>
          <Rows items={[
            [one ? "Ditukar, asal poin" : "Ditukar", pt.redeemed == null ? "—" : fpts(pt.redeemed)],
            [one ? "Beredar, asal poin" : "Beredar saat ini", pt.outstanding == null ? "—" : fpts(pt.outstanding)],
          ]} />
        </section>
        {one ? (
          <section aria-label="Database">
            <h2>Database</h2>
            <span className="o-lbl">Data sampai</span>
            <span className="o-big sm">{fdt(o.data_as_of)}</span>
            <span className="o-sub">{o.databases.active ? "sinkron terakhir yang berhasil" : "database belum aktif"}</span>
            <Rows items={[["Poin tertunda", fpts(pt.pending ?? 0)],
              ["Koneksi", o.databases.problem ? <span className="o-conn err">Bermasalah</span> : o.databases.active ? <span className="o-conn">Terhubung</span> : <span className="o-conn neu">Belum aktif</span>, true]]} />
          </section>
        ) : (
          <section aria-label={`Redemption, ${tag}`}>
            <h2>Redemption · {tag}</h2>
            <span className="o-lbl">Redemption</span>
            <span className="o-big">{fpts(o.redemptions.count)}</span>
            <span className="o-sub">pengajuan{allDatabases ? "" : ", lintas perusahaan"}</span>
          </section>
        )}
      </div>

      <div className="o-row">
        <ChartCard dbID={dbID} company={one ? company : null} reload={reload} onFail={fail} />
        <section className="a-card o-todo" aria-labelledby="todo-h">
          <div className="hd"><h2 id="todo-h">{team ? "Antrean tim" : "Perlu tindakan"}</h2>{team && <span className="a-xs">hanya lihat</span>}</div>
          {o.todo.length === 0 ? (
            <div className="none"><Icon id="i-check-circle" /><span>Tidak ada tugas yang menunggu.{m.total === 0 ? " Tugas muncul saat member mulai mendaftar." : ""}</span></div>
          ) : (
            <ul>
              {o.todo.map((x) => {
                const d = TODO[x.kind];
                const sub = x.kind === "REDEMPTION_QUEUE" && one ? "lintas perusahaan" : x.oldest_at ? `terlama ${age(x.oldest_at)}` : "";
                const inner = <><Icon id={d.icon} /><span className="tx">{d.label}{sub && <small>{sub}</small>}</span><span className="num">{fpts(x.count)}</span></>;
                return (
                  <li key={x.kind}>
                    {x.actionable && can.has(d.perm) ? <Link href={d.href}>{inner}<Icon id="i-chev-r" className="chev" /></Link> : <span className="ro">{inner}</span>}
                  </li>
                );
              })}
            </ul>
          )}
          {team ? <div className="ft">Hanya lihat. Antrean dikerjakan oleh tim yang berwenang.</div>
            : !allDatabases && o.todo.length > 0 ? <div className="ft">Hanya tugas yang boleh Anda kerjakan dalam cakupan data Anda.</div> : null}
        </section>
      </div>

      {!one && pcs.length > 0 && (
        <section className="a-card o-comp" aria-labelledby="comp-h">
          <div className="o-comp-hd"><h2 id="comp-h">Per perusahaan</h2><span className="a-xs">Faktur, nilai, dan poin terbit: {tag}. Pilih baris untuk melihat Overview satu perusahaan</span></div>
          <div className="a-tbl-wrap"><table className="a-tbl o-tbl">
            <thead><tr>
              <th>Perusahaan</th><th>Koneksi</th><th>Data sampai</th>
              <th className="n">Faktur</th><th className="n">Nilai dihitung</th><th className="n">Poin terbit</th><th className="n">Poin tertunda</th>
            </tr></thead>
            <tbody>
              {pcs.map((c) => {
                const [cls, text] = CONN[c.sync_state];
                const off = c.sync_state === "NOT_ACTIVE" || c.sync_state === "DEACTIVATED";
                const go = () => setScope(c.company.database_id);
                return (
                  <tr key={c.company.database_id} className={off ? "off" : undefined} tabIndex={0} aria-label={`Lihat Overview ${c.company.name}`}
                    onClick={go} onKeyDown={(e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); go(); } }}>
                    <td><b>{c.company.name}</b></td>
                    <td><span className={"o-conn " + cls}>{text}</span></td>
                    <td><span className={"nw" + (c.sync_state === "PROBLEM" ? " o-late" : "")}>{c.data_as_of ? fdt(c.data_as_of) : "—"}</span></td>
                    <td className="n">{off && !c.delivery_orders ? "—" : fpts(c.delivery_orders)}</td>
                    <td className="n">{off && !c.delivery_orders ? "—" : "Rp" + fmoneyShort(c.counted_amount)}</td>
                    <td className="n">{off && !c.points_issued ? "—" : fpts(c.points_issued)}</td>
                    <td className="n">{off && !c.points_pending ? "—" : fpts(c.points_pending)}</td>
                  </tr>
                );
              })}
            </tbody>
          </table></div>
          <div className="a-tbl-ft"><span>{fpts(pcs.length)} perusahaan dari akun Accurate{allDatabases ? "" : " dalam cakupan Anda"}: database aktif {fpts(o.databases.active)} dari {fpts(o.databases.total)}, bermasalah {fpts(o.databases.problem)}. Nilai dihitung: nilai produk program setelah diskon, tanpa pajak.</span></div>
        </section>
      )}
    </div>
  );
}
