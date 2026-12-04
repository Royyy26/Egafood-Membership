"use client";

// Ringkasan member (dokumen 51 KM-2, Q-1). Data: GET /admin/member-summary — per member kategori, revenue (nilai neto
// semua faktur dari customer yang terhubung, dalam periode), nilai produk program, dan poin; kartu per kategori.
// Data scope admin berlaku di backend. Ekspor Excel memakai laporan MEMBER_SUMMARY (Laporan → Ekspor saya).
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { SkeletonRows } from "@/components/ui";
import { request } from "@/lib/client/api";
import { errText, fdate, FilterSelect, type Option, today, useAuthFail, useToast } from "../../accurate/common";
import { fmoney } from "../../transaksi/common";
import { useCategoryNames, useCategoryOptions } from "../category";
import { ErrorCard, Empty, type PageMeta, pts, SearchBox, TableFoot, useDebounced, useFetch } from "../../_lengkap/shared";

type Row = {
  id: string; membership_number: string; name: string; company_name: string | null; category: string;
  revenue: string; counted_amount: string; invoice_count: number; points_earned: number; points_available: number;
};
type CatCard = { code: string; name: string; is_active: boolean; member_count: number; revenue: string; points_earned: number };
type Meta = PageMeta & {
  period: { from: string; to: string };
  totals: { members: number; revenue: string; counted_amount: string; points_earned: number };
  categories: CatCard[];
};
type Res = { data: Row[]; meta: Meta };

type Period = "month" | "3m" | "year" | "custom";
const PERIODS: Option<Period>[] = [["year", "Tahun ini"], ["month", "Bulan ini"], ["3m", "3 bulan terakhir"], ["custom", "Rentang tanggal"]];
const SORTS: Option<string>[] = [["revenue_desc", "Revenue terbesar"], ["points_desc", "Poin terbanyak"], ["name", "Nama A–Z"], ["category", "Kategori"]];
const PAGE_SIZE = 25;

const pad = (n: number) => String(n).padStart(2, "0");
const iso = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

/** Rentang periode (tanggal lokal browser, inklusif). */
function rangeOf(p: Period, t: string): [string, string] {
  const d = new Date(t + "T00:00:00");
  if (p === "month") return [iso(new Date(d.getFullYear(), d.getMonth(), 1)), t];
  if (p === "3m") return [iso(new Date(d.getFullYear(), d.getMonth() - 2, 1)), t];
  return [iso(new Date(d.getFullYear(), 0, 1)), t];
}

/** Rupiah tanpa desimal untuk kartu dan tabel ringkas. */
const rp = (s: string) => "Rp" + pts.format(Math.round(Number(s)));

export function SummaryScreen({ canExport }: { canExport: boolean }) {
  const router = useRouter();
  const fail = useAuthFail();
  const [toastEl, setToast] = useToast();
  const names = useCategoryNames();
  const catOpts = useCategoryOptions();
  const [cat, setCat] = useState("");
  const [period, setPeriod] = useState<Period>("year");
  const t = today();
  const [custom, setCustom] = useState<[string, string]>(() => rangeOf("month", t));
  const [from, to] = period === "custom" ? custom : rangeOf(period, t);
  const badRange = period === "custom" && (!from || !to || to < from);
  const [sort, setSort] = useState("revenue_desc");
  const [typed, setTyped] = useState("");
  const q = useDebounced(typed);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [exporting, setExporting] = useState(false);
  const exportKey = useRef<Record<string, string>>({});
  useEffect(() => setPage(1), [cat, q, sort, from, to]);

  const url = useMemo(() => {
    if (badRange) return null;
    const u = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE), from, to });
    if (cat) u.set("category", cat);
    if (q) u.set("q", q);
    if (sort !== "revenue_desc") u.set("sort", sort);
    return `/api/bff/member-summary?${u}`;
  }, [cat, q, sort, from, to, page, badRange]);
  const { data, error, busy } = useFetch<Res>(url, reload);
  const rows = data?.data ?? [];
  const meta = data?.meta;
  const open = (r: Row) => router.push(`/member/${r.id}`);

  async function exportExcel() {
    const filters: Record<string, string> = { from, to };
    if (cat) filters.category = cat;
    const sig = JSON.stringify(filters);
    exportKey.current[sig] ??= crypto.randomUUID();
    setExporting(true);
    try {
      await request("POST", "/api/bff/reports/MEMBER_SUMMARY/export", { format: "XLSX", filters }, { "idempotency-key": exportKey.current[sig] });
      delete exportKey.current[sig];
      setToast({ text: "Ekspor Excel sedang dibuat. Unduh dari Laporan → Ekspor saya." });
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
    } finally {
      setExporting(false);
    }
  }

  return (
    <div className="lk km">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Ringkasan member</h1>
          <p className="a-sm">Revenue, poin yang terkumpul, dan kategori setiap member. Revenue = nilai faktur dari customer Accurate yang terhubung ke member, menurut tanggal faktur.</p>
        </div>
        <div className="a-acts">
          <button type="button" className="a-btn gho ico" aria-label="Muat ulang" title="Muat ulang" disabled={busy}
            onClick={() => setReload((n) => n + 1)}><Icon id="i-refresh" /></button>
          {canExport && (
            <button type="button" className="a-btn sec" onClick={exportExcel} disabled={exporting || badRange}>
              <Icon id="i-download" />{exporting ? "Membuat…" : "Ekspor Excel"}
            </button>
          )}
        </div>
      </div>

      <div className="a-filters lk-bar">
        <SearchBox value={typed} onChange={setTyped} placeholder="Cari nama, No. Member, nama usaha, atau 4 digit HP" />
        <FilterSelect label="Kategori" value={cat} options={catOpts} onChange={setCat} />
        <FilterSelect label="Periode" value={period} options={PERIODS} onChange={setPeriod} />
        {period === "custom" && (
          <span className="km-range">
            <label className="a-in"><span className="sr-only">Dari tanggal</span>
              <input type="date" value={custom[0]} max={t} onChange={(e) => setCustom([e.target.value, custom[1]])} /></label>
            <span aria-hidden>–</span>
            <label className="a-in"><span className="sr-only">Sampai tanggal</span>
              <input type="date" value={custom[1]} max={t} onChange={(e) => setCustom([custom[0], e.target.value])} /></label>
          </span>
        )}
        <FilterSelect label="Urutkan" value={sort} options={SORTS} onChange={setSort} />
      </div>
      {badRange && <div className="a-note err mb12" role="alert"><Icon id="i-alert" /><span>Tanggal akhir harus sama atau setelah tanggal awal.</span></div>}

      {meta && (
        <>
          <p className="a-sm km-per">Periode {fdate(meta.period.from)} – {fdate(meta.period.to)}{q ? ` · pencarian "${q}"` : ""}</p>
          <div className="a-card o-kpi km-cats" style={{ gridTemplateColumns: `repeat(${meta.categories.length + 1}, minmax(0, 1fr))` }}>
            <section>
              <h2>Semua kategori</h2>
              <span className="o-big">{rp(meta.categories.reduce((a, c) => a + Number(c.revenue), 0).toFixed(2))}</span>
              <span className="o-sub">{pts.format(meta.categories.reduce((a, c) => a + c.member_count, 0))} member · {pts.format(meta.categories.reduce((a, c) => a + c.points_earned, 0))} poin</span>
            </section>
            {meta.categories.map((c) => (
              <section key={c.code} className={cat === c.code ? "on" : undefined}>
                <button type="button" className="km-cat" aria-pressed={cat === c.code} onClick={() => setCat(cat === c.code ? "" : c.code)}>
                  <h2>{c.name}{!c.is_active && <small className="mu"> · nonaktif</small>}</h2>
                  <span className={"o-big" + (Number(c.revenue) ? "" : " c-zero")}>{rp(c.revenue)}</span>
                  <span className="o-sub">{pts.format(c.member_count)} member · {pts.format(c.points_earned)} poin</span>
                </button>
              </section>
            ))}
          </div>
        </>
      )}

      {error ? <ErrorCard title="Ringkasan member tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
        <div className="a-card lk-card">
          <div className="a-tbl-wrap">
            <table className="a-tbl lk-tbl">
              <thead>
                <tr>
                  <th>Member</th><th style={{ width: 150 }}>Kategori</th>
                  <th className="n" style={{ width: 190 }}>Revenue</th><th className="n" style={{ width: 90 }}>Faktur</th>
                  <th className="n" style={{ width: 140 }}>Poin terkumpul</th><th className="n" style={{ width: 130 }}>Poin tersedia</th>
                </tr>
              </thead>
              <tbody>
                {!data && !badRange && <SkeletonRows cols={6} label="Memuat ringkasan member…" />}
                {rows.map((r) => (
                  <tr key={r.id} tabIndex={0} className="lk-row" onClick={() => open(r)}
                    onKeyDown={(e) => { if (e.key === "Enter") open(r); }}>
                    <td>
                      <Link href={`/member/${r.id}`} className="fw6" onClick={(e) => e.stopPropagation()}>{r.name}</Link>
                      <span className="sub"><span className="a-mono">{r.membership_number}</span>{r.company_name ? ` · ${r.company_name}` : ""}</span>
                    </td>
                    <td>{names[r.category] ?? r.category}</td>
                    <td className="n">
                      <b title={fmoney(r.revenue)}>{rp(r.revenue)}</b>
                      <small className="lk-subst">produk program {rp(r.counted_amount)}</small>
                    </td>
                    <td className="n">{pts.format(r.invoice_count)}</td>
                    <td className="n"><b>{pts.format(r.points_earned)}</b></td>
                    <td className="n">{pts.format(r.points_available)}</td>
                  </tr>
                ))}
              </tbody>
              {meta && rows.length > 0 && (
                <tfoot>
                  <tr>
                    <td colSpan={2}><b>Total {pts.format(meta.totals.members)} member</b></td>
                    <td className="n"><b>{rp(meta.totals.revenue)}</b><small className="lk-subst">produk program {rp(meta.totals.counted_amount)}</small></td>
                    <td />
                    <td className="n"><b>{pts.format(meta.totals.points_earned)}</b></td>
                    <td />
                  </tr>
                </tfoot>
              )}
            </table>
            {data && rows.length === 0 && (
              <Empty icon="i-user" title={q ? `Tidak ada member untuk "${q}"` : "Belum ada member dengan filter ini"}
                text="Revenue dihitung dari faktur customer yang sudah terhubung ke member." />
            )}
          </div>
          <TableFoot meta={meta ?? null} shown={rows.length} busy={busy} onPage={setPage} unit="member" />
        </div>
      )}
      {toastEl}
    </div>
  );
}
