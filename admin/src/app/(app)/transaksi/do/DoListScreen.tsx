"use client";

// A-13 Monitoring DO: satu baris per DO dari semua database dalam cakupan data admin. Nomor DO hanya label, jadi
// perusahaan selalu tampil (A-13.1). Kata kunci mencari di semua tanggal (RV-1). Tab mengikuti status poin dari
// mesin, dengan angka dari backend (meta.counts).
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { request } from "@/lib/client/api";
import { EmptyCard, errText, FilterSelect, type Option, PopMenu, useAuthFail } from "../../accurate/common";
import { CATEGORY, DO_BASE, type DOSummary, fday, fmoney, fpts, type PointStatus, PointStatusCell } from "../common";

type Meta = { page: number; page_size: number; total: number; counts: Record<string, number>; all: number; search_all_dates: boolean };
type Page = { data: DOSummary[]; meta: Meta };

const PAGE_SIZE = 50;
const TABS: [PointStatus | "", string][] = [
  ["", "Semua"], ["PENDING", "Tertunda"], ["AVAILABLE", "Siap ditukar"], ["UNCLAIMED", "Belum diklaim"],
  ["NEEDS_REVIEW", "Perlu ditinjau"], ["NO_POINTS", "Tanpa poin"], ["NOT_EVALUATED", "Belum dihitung"],
];
const OTHER: Option<string>[] = [["", "Semua"], ["ON_HOLD", "Ditahan"], ["REVERSED", "Dibatalkan"],
  ["EXPIRED_UNCLAIMED", "Lewat batas klaim"], ["IGNORED", "Diabaikan"]];
const CATEGORY_OPTS: Option<string>[] = [["", "Semua"], ...Object.entries(CATEGORY) as Option<string>[]];
type Range = "7" | "30" | "90" | "all";
const RANGE: Option<Range>[] = [["30", "30 hari terakhir"], ["7", "7 hari terakhir"], ["90", "90 hari terakhir"], ["all", "Semua tanggal"]];

const ymd = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
const fromOf = (r: Range) => {
  if (r === "all") return null;
  const d = new Date();
  d.setDate(d.getDate() - Number(r) + 1);
  return ymd(d);
};

export function DoListScreen() {
  const router = useRouter();
  const fail = useAuthFail();
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [status, setStatus] = useState<string>("");
  const [db, setDb] = useState<string>("");
  const [category, setCategory] = useState("");
  const [range, setRange] = useState<Range>("30");
  const [typed, setTyped] = useState("");
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [data, setData] = useState<Page | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [rangeAt, setRangeAt] = useState<DOMRect | null>(null);
  // Satu customer Accurate dari A-14 (database + ID customer); nama hanya label chip.
  const [customer, setCustomer] = useState<{ id: string; name: string | null } | null>(null);
  const search = useRef<HTMLInputElement>(null);

  // Tautan dari A-28 dan A-15: ?q=…&database_id=…; dari A-14: ?database_id=…&accurate_customer_id=…&point_status=….
  // Cakupan top bar menjadi filter perusahaan awal.
  useEffect(() => {
    const u = new URLSearchParams(window.location.search);
    const uq = u.get("q");
    if (uq) { setTyped(uq); setQ(uq); }
    setDb(u.get("database_id") ?? scope ?? "");
    const cid = u.get("accurate_customer_id");
    if (cid && /^\d+$/.test(cid) && u.get("database_id")) {
      setCustomer({ id: cid, name: u.get("nama") });
      setRange("all");
    }
    const ps = u.get("point_status");
    if (ps && [...TABS, ...OTHER].some(([v]) => v && v === ps)) setStatus(ps);
    if (u.toString()) router.replace("/transaksi/do");
  }, [router, scope]);

  // Kata kunci dikirim setelah berhenti mengetik.
  useEffect(() => {
    const t = setTimeout(() => setQ(typed.trim()), 300);
    return () => clearTimeout(t);
  }, [typed]);
  useEffect(() => setPage(1), [status, db, category, range, q, customer]);

  // "/" memfokuskan pencarian (hi-fi A-13.1).
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const t = e.target as HTMLElement;
      if (e.key === "/" && !/^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName)) {
        e.preventDefault();
        search.current?.focus();
      }
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, []);

  useEffect(() => {
    let live = true;
    const u = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE) });
    if (status) u.set("point_status", status);
    if (db) u.set("database_id", db);
    if (customer && db) u.set("accurate_customer_id", customer.id);
    if (category) u.set("member_category", category);
    if (q) u.set("q", q);
    else {
      const f = fromOf(range);
      if (f) u.set("from", f);
    }
    setError(null);
    request<Page>("GET", `${DO_BASE}?${u}`)
      .then((r) => { if (live) setData(r); })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); });
    return () => { live = false; };
  }, [status, db, category, range, q, customer, page, reload, fail]);

  const dbOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...dbs.map((d) => [d.database_id, d.name] as Option<string>)], [dbs]);
  const rows = data?.data ?? [];
  const meta = data?.meta;
  // Nomor yang sama di lebih dari satu perusahaan pada hasil pencarian (A-13.2).
  const shared = useMemo(() => {
    const m = new Map<string, Set<string>>();
    for (const r of rows) m.set(r.do_number, (m.get(r.do_number) ?? new Set()).add(r.company.database_id));
    return [...m.values()].reduce((a, s) => Math.max(a, s.size), 0);
  }, [rows]);
  const paused = useMemo(() => {
    const p = rows.filter((r) => r.point_status_note?.code === "POINTS_PAUSED");
    const cos = new Map(p.map((r) => [r.company.database_id, r.company.name]));
    return { any: p.length > 0, only: cos.size === 1 && p.length === rows.length ? [...cos.entries()][0] : null };
  }, [rows]);
  const isOther = OTHER.some(([v]) => v && v === status);
  const first = meta ? (meta.page - 1) * meta.page_size + 1 : 0;
  const last = meta ? first + rows.length - 1 : 0;
  const rangeLabel = RANGE.find((r) => r[0] === range)![1];

  function clear() {
    setTyped("");
    setQ("");
  }

  return (
    <div className="m-page">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Monitoring DO</h1>
          <p className="a-sm">Delivery order dari semua database aktif dan status poinnya. Hanya baca; perubahan transaksi dilakukan di Accurate.</p>
        </div>
        <div className="a-acts">
          <button type="button" className="a-btn sec" disabled title="Ekspor dibangun bersama laporan (I-6)"><Icon id="i-download" />Ekspor</button>
        </div>
      </div>

      <div className="a-tabs" role="tablist" aria-label="Status poin">
        {TABS.map(([v, t]) => {
          const n = !meta ? null : v ? meta.counts[v] : meta.all;
          return (
            <button key={t} type="button" role="tab" aria-selected={status === v}
              onClick={() => setStatus(v)}>
              {t}{n != null && (n > 0 || v === "") && <span className="n">{fpts(n)}</span>}
            </button>
          );
        })}
      </div>

      <div className="a-filters" style={{ marginBottom: 12 }}>
        <label className="a-in m-q">
          <Icon id="i-search" />
          <span className="sr-only">Cari no. DO atau customer</span>
          <input ref={search} type="search" value={typed} maxLength={100} placeholder="Cari no. DO atau customer"
            onChange={(e) => setTyped(e.target.value)} onKeyDown={(e) => e.key === "Escape" && clear()} />
          {typed ? (
            <button type="button" className="a-btn gho ico sm" aria-label="Hapus pencarian" onClick={clear}><Icon id="i-x" /></button>
          ) : <kbd>/</kbd>}
        </label>
        <FilterSelect label="Perusahaan" value={db} options={dbOpts} onChange={(v) => { setDb(v); setCustomer(null); }} />
        {customer && (
          <span className="a-fchip on">
            Customer: <b style={{ fontWeight: 600, marginLeft: 2 }}>{customer.name ?? customer.id}</b>
            <button type="button" className="a-btn gho ico sm" aria-label="Hapus filter customer" onClick={() => setCustomer(null)}><Icon id="i-x" /></button>
          </span>
        )}
        <button type="button" className={"a-fchip" + (q ? "" : " on")} aria-haspopup="menu" aria-expanded={!!rangeAt} disabled={!!q}
          title={q ? "Kata kunci mencari di semua tanggal" : undefined}
          onClick={(e) => setRangeAt(rangeAt ? null : (e.currentTarget as HTMLElement).getBoundingClientRect())}>
          <Icon id="i-calendar" />{q ? "Tanggal: semua" : `Tanggal DO: ${rangeLabel}`}<Icon id="i-chev-d" />
        </button>
        {rangeAt && (
          <PopMenu at={rangeAt} label="Tanggal DO" align="left" width={240} onClose={() => setRangeAt(null)}>
            {RANGE.map(([v, t]) => (
              <button key={v} type="button" className="mi" role="menuitemradio" aria-checked={v === range}
                onClick={() => { setRangeAt(null); setRange(v); }}>
                <span className="tx">{t}</span>
                {v === range && <Icon id="i-check" className="ck" />}
              </button>
            ))}
          </PopMenu>
        )}
        <FilterSelect label="Kategori member" value={category} options={CATEGORY_OPTS} onChange={setCategory} />
        <FilterSelect label="Status lain" value={isOther ? status : ""} options={OTHER} onChange={(v) => setStatus(v)} />
      </div>

      {q && shared > 1 && (
        <div className="a-note info" style={{ marginBottom: 12 }}>
          <Icon id="i-info" />
          <span><b>Nomor ini ada di {shared} perusahaan.</b> {shared === 2 ? "Keduanya" : "Semuanya"} DO berbeda dengan customer dan poin masing-masing. Pastikan perusahaannya sebelum membuka detail.</span>
        </div>
      )}
      {status === "NOT_EVALUATED" && paused.any && (
        <div className="a-note warn" style={{ marginBottom: 12 }}>
          <Icon id="i-hourglass" />
          {paused.only ? (
            <>
              <span style={{ flex: 1 }}><b>{fpts(meta?.total ?? 0)} DO dari {paused.only[1]} belum dihitung.</b> Perhitungan poin database ini dijeda sampai produk program dan tanggal mulai diisi. Saat dijalankan, semua DO ini dihitung bertahap.</span>
              <Link href={`/accurate/database/${paused.only[0]}`} style={{ color: "inherit", fontWeight: 700, textDecoration: "underline", whiteSpace: "nowrap", marginLeft: 12 }}>Buka database</Link>
            </>
          ) : (
            <span><b>Sebagian DO belum dihitung karena perhitungan poin databasenya dijeda.</b> DO itu dihitung bertahap setelah produk program dan tanggal mulai diisi.</span>
          )}
        </div>
      )}

      {error ? (
        <EmptyCard icon="i-alert" title="Daftar DO tidak bisa dimuat" text={error}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => setReload((n) => n + 1)}>Coba lagi</button></div>
        </EmptyCard>
      ) : data && rows.length === 0 ? (
        <div className="a-card m-tblcard" style={{ display: "grid", placeItems: "center" }}>
          <div className="a-empty">
            <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-receipt" /></svg>
            {q ? (
              <>
                <h3>Tidak ada DO yang cocok</h3>
                <p>Tidak ada DO dengan nomor atau customer &quot;{q}&quot; di perusahaan yang bisa Anda lihat. Periksa nomornya, atau hapus kata kunci untuk melihat semua DO.</p>
                <div className="a-acts"><button type="button" className="a-btn sec" onClick={clear}>Hapus pencarian</button></div>
              </>
            ) : (
              <>
                <h3>Belum ada DO</h3>
                <p>Tidak ada DO dengan filter ini. Ubah rentang tanggal atau filter lain.</p>
              </>
            )}
          </div>
        </div>
      ) : (
        <div className="a-card m-tblcard">
          <div className="a-tbl-wrap">
            <table className="a-tbl c-tbl m-tbl">
              <thead>
                <tr>
                  <th>Tanggal</th><th>No. DO · perusahaan</th><th>Customer · member</th><th>Status Accurate</th>
                  <th className="n">Nilai dihitung (Rp)</th><th className="n">Poin</th><th>Status poin</th>
                </tr>
              </thead>
              <tbody>
                {!data && <tr className="m-loading"><td colSpan={7}>Memuat DO…</td></tr>}
                {rows.map((r) => (
                  <tr key={r.id} onClick={() => router.push(`/transaksi/do/${r.id}`)}>
                    <td className="nw">{fday(r.trans_date)}</td>
                    <td>
                      <b><Link className="no" href={`/transaksi/do/${r.id}`} onClick={(e) => e.stopPropagation()}><span className="a-mono">{r.do_number}</span></Link></b>
                      {r.number_shared && <> <span className="m-dup" title="Nomor yang sama ada di perusahaan lain"><Icon id="i-copy" />nomor sama</span></>}
                      <span className="sub">{r.company.name}</span>
                    </td>
                    <td>
                      <b className="clip" style={{ "--clip": "190px" } as React.CSSProperties} title={r.customer_name ?? undefined}>{r.customer_name ?? "—"}</b>
                      <span className="sub">
                        {r.customer_no && <><span className="m-mono">{r.customer_no}</span> · </>}
                        {r.member ? r.member.name : <span className="c-zero">Belum terhubung</span>}
                      </span>
                    </td>
                    <td><span className="m-mono">{r.accurate_status ?? "—"}</span></td>
                    <td className="n">{r.eligible_amount != null && r.point_status !== "NEEDS_REVIEW" ? fmoney(r.eligible_amount) : <span className="c-zero">—</span>}</td>
                    <td className="n">{r.target_points != null && r.point_status !== "NO_POINTS" ? <b>{fpts(r.target_points)}</b> : <span className="c-zero">—</span>}</td>
                    <td><PointStatusCell status={r.point_status} note={r.point_status_note} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="a-tbl-ft">
            <span>{!meta ? "" : q
              ? `${fpts(meta.total)} DO cocok dengan "${q}"`
              : `Menampilkan ${fpts(first)}–${fpts(last)} dari ${fpts(meta.total)} DO · urut tanggal DO terbaru`}</span>
            <span className="a-sp" />
            {meta && meta.total > meta.page_size && (
              <div className="a-pg">
                <button type="button" disabled={page <= 1} aria-label="Halaman sebelumnya" onClick={() => setPage(page - 1)}><Icon id="i-chev-l" /></button>
                <button type="button" disabled={last >= meta.total} aria-label="Halaman berikutnya" onClick={() => setPage(page + 1)}><Icon id="i-chev-r" /></button>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
