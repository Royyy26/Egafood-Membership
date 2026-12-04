"use client";

// A-14 Transaksi belum diklaim (design/hifi-admin-belum-diklaim.html, dokumen 35). Satu baris per customer Accurate
// yang punya DO berproduk program tanpa member. Hanya lihat: DO diklaim lewat mapping yang disetujui di A-03 (HD-6).
// DO yang dilepas dari mapping yang dicabut tidak ikut potensi dan tidak diklaim otomatis (MP-6); layar hanya
// menandainya, penetapannya oleh admin dibangun terpisah (I4b-1). Batas hari "dekat" dari Konfigurasi sistem (HD-7).
import Link from "next/link";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { download, isApiError, request } from "@/lib/client/api";
import { type CompanyRef, EmptyCard, errText, fdate, fdty, FilterSelect, type Option, type Toast, useAuthFail, useToast } from "../../accurate/common";
import { DO_BASE, type DOSummary, fpts } from "../common";
import { SkeletonRows, SkeletonCard } from "@/components/ui";

type MappingStatus = "PENDING_VERIFICATION" | "WAITING_MEMBER_DOCUMENT";
type Customer = {
  company: CompanyRef;
  accurate_customer_id: number;
  customer_no: string | null;
  customer_name: string | null;
  customer_category: string | null;
  customer_synced_at: string | null;
  has_phone: boolean;
  delivery_orders: number;
  potential_points: number;
  released_delivery_orders: number;
  released_points: number;
  oldest_trans_date: string;
  nearest_claim_deadline: string;
  open_mappings: { id: string; status: MappingStatus }[];
};
type Summary = {
  customers: number; delivery_orders: number; potential_points: number; released_delivery_orders: number;
  near_deadline_days: number | null; near_deadline_customers: number | null; near_deadline_delivery_orders: number | null;
};
type Meta = { page: number; page_size: number; total: number; summary: Summary; today: string };
type Page = { data: Customer[]; meta: Meta };

const BASE = "/api/bff/unclaimed";
const EXPORT = "/api/export/belum-diklaim";
const PAGE_SIZE = 50;
const PANEL_DOS = 5;
const MAP_LABEL: Record<MappingStatus, string> = { PENDING_VERIFICATION: "Menunggu verifikasi", WAITING_MEMBER_DOCUMENT: "Menunggu dokumen" };
const PHONE: Option<string>[] = [["", "Semua"], ["PRESENT", "Ada"], ["MISSING", "Kosong"]];
const keyOf = (c: Customer) => `${c.company.database_id}:${c.accurate_customer_id}`;

// Selisih hari antar tanggal bisnis (YYYY-MM-DD). Tanggal acuan dari backend (meta.today), bukan jam browser.
const days = (from: string, to: string) => Math.round((Date.parse(to + "T00:00:00Z") - Date.parse(from + "T00:00:00Z")) / 86_400_000);

function restOf(deadline: string, today: string, warn: number | null): [string, "err" | "wait" | "mu"] {
  const n = days(today, deadline);
  if (n < 0) return ["Lewat batas klaim", "err"];
  if (n === 0) return ["Berakhir hari ini", "err"];
  if (n === 1) return ["Berakhir besok", "err"];
  return [`${fpts(n)} hari lagi`, warn != null && n <= warn ? "wait" : "mu"];
}

function Phone({ has }: { has: boolean }) {
  return has
    ? <span className="u-ph yes"><Icon id="i-check" />Ada</span>
    : <span className="u-ph no"><Icon id="i-alert" />Kosong</span>;
}

/** Tautan Monitoring DO dengan filter customer ini dan status Belum diklaim. */
function doHref(c: Customer) {
  const u = new URLSearchParams({
    database_id: c.company.database_id, accurate_customer_id: String(c.accurate_customer_id), point_status: "UNCLAIMED",
  });
  if (c.customer_name) u.set("nama", c.customer_name);
  return `/transaksi/do?${u}`;
}

export function UnclaimedScreen({ canExport, canMappings, canDOs }: { canExport: boolean; canMappings: boolean; canDOs: boolean }) {
  const fail = useAuthFail();
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [toastEl, setToast] = useToast();
  const [db, setDb] = useState("");
  const [phone, setPhone] = useState("");
  const [within, setWithin] = useState("");
  const [typed, setTyped] = useState("");
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [data, setData] = useState<Page | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [sel, setSel] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);

  // Cakupan top bar menjadi filter perusahaan awal.
  useEffect(() => setDb(scope ?? ""), [scope]);
  useEffect(() => {
    const t = setTimeout(() => setQ(typed.trim()), 300);
    return () => clearTimeout(t);
  }, [typed]);
  useEffect(() => setPage(1), [db, phone, within, q]);

  const filters = useMemo(() => {
    const u = new URLSearchParams();
    if (db) u.set("database_id", db);
    if (phone) u.set("phone", phone);
    if (within) u.set("deadline_within_days", within);
    if (q.length >= 2) u.set("q", q);
    return u;
  }, [db, phone, within, q]);

  useEffect(() => {
    let live = true;
    const u = new URLSearchParams(filters);
    u.set("page", String(page));
    u.set("page_size", String(PAGE_SIZE));
    setError(null);
    request<Page>("GET", `${BASE}?${u}`)
      .then((r) => { if (live) setData(r); })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); });
    return () => { live = false; };
  }, [filters, page, reload, fail]);

  const meta = data?.meta;
  const sum = meta?.summary;
  const rows = useMemo(() => data?.data ?? [], [data]);
  const cur = rows.find((r) => keyOf(r) === sel) ?? null;
  const dbOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...dbs.map((d) => [d.database_id, d.name] as Option<string>)], [dbs]);
  const warn = sum?.near_deadline_days ?? null;
  const withinOpts = useMemo<Option<string>[]>(() => {
    const o: Option<string>[] = [["", "Semua"], ["1", "Hari ini atau besok"]];
    if (warn != null && warn > 1) o.push([String(warn), `≤ ${fpts(warn)} hari`]);
    return o;
  }, [warn]);
  const first = meta ? (meta.page - 1) * meta.page_size + 1 : 0;
  const last = meta ? first + rows.length - 1 : 0;
  const filtered = !!(phone || within || q);
  const clear = () => { setTyped(""); setQ(""); };

  const left = (
    <>
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Belum diklaim</h1>
          <p className="a-sm">Faktur berproduk program dari customer yang belum terhubung ke member, per customer. Poinnya masuk ke member saat mapping disetujui, selama faktur masih dalam masa klaim.</p>
        </div>
        {canExport && (
          <div className="a-acts">
            <button type="button" className="a-btn sec" disabled={!meta || meta.total === 0} onClick={() => setExporting(true)}>
              <Icon id="i-download" />Ekspor untuk tim sales
            </button>
          </div>
        )}
      </div>

      {sum && (
        <div className="a-card o-kpi">
          <section><h2>Customer belum terhubung</h2><span className="o-big">{fpts(sum.customers)}</span><span className="o-sub">punya faktur yang masih bisa diklaim</span></section>
          <section><h2>Faktur belum diklaim</h2><span className="o-big">{fpts(sum.delivery_orders)}</span><span className="o-sub">dalam masa klaim</span></section>
          <section><h2>Potensi poin</h2><span className="o-big">{fpts(sum.potential_points)}</span><span className="o-sub">dengan aturan umum</span></section>
          {sum.near_deadline_days != null ? (
            <section>
              <h2>Batas klaim ≤ {fpts(sum.near_deadline_days)} hari</h2>
              <span className="o-big">{fpts(sum.near_deadline_customers ?? 0)}</span>
              <span className="o-sub">customer · {fpts(sum.near_deadline_delivery_orders ?? 0)} faktur</span>
            </section>
          ) : (
            <section>
              <h2>Batas klaim dekat</h2>
              <span className="o-big c-zero">—</span>
              <span className="o-sub">batas hari belum diatur di Konfigurasi sistem</span>
            </section>
          )}
        </div>
      )}

      {sum && sum.released_delivery_orders > 0 && (
        <div className="a-note warn mb12">
          <Icon id="i-alert" />
          <span><b>{fpts(sum.released_delivery_orders)} faktur dilepas dari mapping yang dicabut, perlu ditetapkan admin.</b> Faktur ini tidak diklaim otomatis saat customernya terhubung lagi, dan tidak dihitung di potensi poin. Penetapannya ke member dibangun di tahap terpisah.</span>
        </div>
      )}

      <div className="a-filters mb12">
        <label className="a-in" style={{ width: cur ? 260 : 320 }}>
          <Icon id="i-search" />
          <span className="sr-only">Cari nama customer atau No. Pelanggan</span>
          <input type="search" value={typed} maxLength={100} placeholder="Cari nama customer atau No. Pelanggan" className="f1"
            onChange={(e) => setTyped(e.target.value)} onKeyDown={(e) => e.key === "Escape" && clear()} />
          {typed && <button type="button" className="a-btn gho ico sm" aria-label="Hapus pencarian" onClick={clear}><Icon id="i-x" /></button>}
        </label>
        <FilterSelect label="Perusahaan" value={db} options={dbOpts} onChange={setDb} />
        <FilterSelect label="HP di Accurate" value={phone} options={PHONE} onChange={setPhone} />
        <FilterSelect label="Batas klaim" value={within} options={withinOpts} onChange={setWithin} />
      </div>

      {error ? (
        <EmptyCard icon="i-alert" title="Daftar belum diklaim tidak bisa dimuat" text={error}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => setReload((n) => n + 1)}><Icon id="i-refresh" />Coba lagi</button></div>
        </EmptyCard>
      ) : data && rows.length === 0 ? (
        <div className="a-card m-tblcard" style={{ display: "grid", placeItems: "center" }}>
          <div className="a-empty">
            <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-bell" /></svg>
            {q ? (
              <>
                <h3>Tidak ada faktur belum diklaim untuk &quot;{q}&quot;</h3>
                <p>Customer ini mungkin sudah terhubung ke member, semua fakturnya sudah lewat batas klaim, atau belum punya faktur berproduk program. Cari nomor faktur di Monitoring faktur untuk melihat statusnya.</p>
                <div className="a-acts">
                  <button type="button" className="a-btn sec" onClick={clear}>Hapus pencarian</button>
                  {canDOs && <Link className="a-btn gho" href="/transaksi/do">Buka Monitoring faktur</Link>}
                </div>
              </>
            ) : filtered ? (
              <>
                <h3>Tidak ada customer dengan filter ini</h3>
                <p>Ubah filter HP di Accurate atau Batas klaim untuk melihat customer lain.</p>
              </>
            ) : (
              <>
                <h3>Semua faktur sudah punya pemilik</h3>
                <p>Faktur dari customer yang belum terhubung ke member akan muncul di sini setelah sinkron.</p>
              </>
            )}
          </div>
        </div>
      ) : (
        <div className="a-card m-tblcard">
          <div className="a-tbl-wrap">
            <table className="a-tbl c-tbl m-tbl">
              <thead>
                {cur ? (
                  <tr><th>Customer</th><th style={{ width: 96 }}>HP</th><th className="n" style={{ width: 46 }}>Faktur</th><th className="n" style={{ width: 104 }}>Potensi</th><th style={{ width: 132 }}>Batas terdekat</th></tr>
                ) : (
                  <tr>
                    <th>Customer</th><th style={{ width: 130 }}>HP di Accurate</th><th className="n" style={{ width: 56 }}>Faktur</th>
                    <th className="n" style={{ width: 120 }}>Potensi poin</th><th style={{ width: 110 }}>Faktur tertua</th>
                    <th style={{ width: 150 }}>Batas klaim terdekat</th><th style={{ width: 170 }}>Pengajuan mapping</th>
                  </tr>
                )}
              </thead>
              <tbody>
                {!data && <SkeletonRows cols={cur ? 5 : 7} label="Memuat customer…" />}
                {rows.map((r) => {
                  const k = keyOf(r);
                  const [rest, tone] = restOf(r.nearest_claim_deadline, meta!.today, warn);
                  return (
                    <tr key={k} tabIndex={0} className={k === sel ? "sel" : undefined} aria-selected={k === sel}
                      onClick={() => setSel(k === sel ? null : k)}
                      onKeyDown={(e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); setSel(k === sel ? null : k); } }}>
                      <td>
                        <b className="clip" style={{ "--clip": cur ? "200px" : "320px" } as React.CSSProperties} title={r.customer_name ?? undefined}>{r.customer_name ?? "—"}</b>
                        <span className="sub" style={{ display: "flex", gap: 8 }}>
                          {r.customer_no && <span className="a-mono">{r.customer_no}</span>}
                          <span className="a-co"><Icon id="i-building" /><span>{r.company.name}</span></span>
                        </span>
                      </td>
                      <td><Phone has={r.has_phone} /></td>
                      <td className="n">
                        {fpts(r.delivery_orders)}
                        {r.released_delivery_orders > 0 && <small className="u-rel" title="Faktur dilepas dari mapping yang dicabut, perlu ditetapkan admin">+{fpts(r.released_delivery_orders)} dilepas</small>}
                      </td>
                      <td className="n">{fpts(r.potential_points)}</td>
                      {!cur && <td className="nw">{fdate(r.oldest_trans_date)}</td>}
                      <td><span className="u-dl">{fdate(r.nearest_claim_deadline)}</span><small className={tone}>{rest}</small></td>
                      {!cur && <td><MappingCell c={r} canMappings={canMappings} /></td>}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <div className="a-tbl-ft">
            <span>{meta ? `Menampilkan ${fpts(first)}–${fpts(last)} dari ${fpts(meta.total)} customer` : ""}</span>
            <span className="a-sp" />
            <span>Urut: batas klaim terdekat</span>
            {meta && meta.total > meta.page_size && (
              <div className="a-pg ml12">
                <button type="button" disabled={page <= 1} aria-label="Halaman sebelumnya" onClick={() => setPage(page - 1)}><Icon id="i-chev-l" /></button>
                <button type="button" disabled={last >= meta.total} aria-label="Halaman berikutnya" onClick={() => setPage(page + 1)}><Icon id="i-chev-r" /></button>
              </div>
            )}
          </div>
        </div>
      )}
      {exporting && meta && (
        <ExportDialog total={meta.total} filters={filters} companyName={dbs.find((d) => d.database_id === db)?.name ?? null}
          onAuth={fail} setToast={setToast} onClose={() => setExporting(false)} />
      )}
      {toastEl}
    </>
  );

  if (!cur || !meta) return <div className="m-page">{left}</div>;
  return (
    <div className="m-split u-split">
      <div className="m-left">{left}</div>
      <CustomerPanel key={keyOf(cur)} c={cur} today={meta.today} canMappings={canMappings} canDOs={canDOs}
        onAuth={fail} onClose={() => setSel(null)} />
    </div>
  );
}

function MappingCell({ c, canMappings }: { c: Customer; canMappings: boolean }) {
  const m = c.open_mappings;
  if (m.length === 0) return <span className="c-zero">—</span>;
  const text = m.length > 1 ? `${fpts(m.length)} pengajuan` : MAP_LABEL[m[0].status];
  if (!canMappings) return <span className="u-map plain"><Icon id="i-link" />{text}</span>;
  return (
    <Link className="u-map" href={`/mapping/verifikasi/${m[0].id}`} onClick={(e) => e.stopPropagation()}>
      <Icon id="i-link" />{text}
    </Link>
  );
}

type DOPage = { data: DOSummary[]; meta: { total: number } };

function CustomerPanel({ c, today, canMappings, canDOs, onAuth, onClose }: {
  c: Customer; today: string; canMappings: boolean; canDOs: boolean;
  onAuth: (e: unknown) => boolean; onClose: () => void;
}) {
  const [dos, setDos] = useState<DOPage | null>(null);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    if (!canDOs) return;
    let live = true;
    const u = new URLSearchParams({
      database_id: c.company.database_id, accurate_customer_id: String(c.accurate_customer_id), point_status: "UNCLAIMED",
      sort: "OLDEST", page_size: String(PANEL_DOS),
    });
    request<DOPage>("GET", `${DO_BASE}?${u}`)
      .then((r) => { if (live) setDos(r); })
      .catch((e) => { if (live && !onAuth(e)) setErr(errText(e)); });
    return () => { live = false; };
  }, [c, canDOs, onAuth]);

  const deadlineOf = (d: DOSummary) => (d.point_status_note?.code === "CLAIM_DEADLINE" ? d.point_status_note.value ?? null : null);
  const urgent = (dos?.data ?? []).filter((d) => { const x = deadlineOf(d); return x != null && days(today, x) <= 1; });
  const urgentPts = urgent.reduce((a, d) => a + (d.target_points ?? 0), 0);
  const endsToday = urgent.every((d) => days(today, deadlineOf(d)!) <= 0);
  const m = c.open_mappings;

  return (
    <aside className="a-panel" aria-label={`Customer ${c.customer_name ?? c.customer_no ?? ""}`}>
      <div className="hd">
        <h2 className="a-h3">Detail customer</h2>
        <button type="button" className="a-btn gho ico sm" aria-label="Tutup panel" onClick={onClose}><Icon id="i-x" /></button>
      </div>
      <div className="bd">
        <div>
          <p className="q-sum">{c.customer_name ?? "—"}</p>
          <div className="q-co"><Icon id="i-building" />{c.company.name}</div>
        </div>

        {urgent.length > 0 && (
          <div className="a-note err">
            <Icon id="i-clock" />
            <span><b>{fpts(urgent.length)} faktur berakhir {endsToday ? "hari ini" : "hari ini atau besok"}</b> ({fpts(urgentPts)} poin). Setelah lewat batas, faktur ini tidak bisa diklaim lagi dan statusnya menjadi Lewat batas klaim di Monitoring faktur.</span>
          </div>
        )}

        <div className="a-sec">
          <span className="a-xs">Ringkasan</span>
          <div className="u-tot"><span>Potensi poin<small>{fpts(c.delivery_orders)} faktur dalam masa klaim</small></span><b>{fpts(c.potential_points)}</b></div>
        </div>

        {c.released_delivery_orders > 0 && (
          <div className="a-note warn">
            <Icon id="i-alert" />
            <span><b>{fpts(c.released_delivery_orders)} faktur dilepas dari mapping yang dicabut ({fpts(c.released_points)} poin), perlu ditetapkan admin.</b> Faktur ini tidak ikut diklaim otomatis walaupun customer ini terhubung lagi.</span>
          </div>
        )}

        {m.length > 0 && (
          <div className="a-sec">
            <span className="a-xs">Pengajuan mapping</span>
            <div className="q-ent">
              <Icon id="i-link" />
              <span>
                <b>{m.length > 1 ? `${fpts(m.length)} pengajuan untuk customer ini` : MAP_LABEL[m[0].status]}</b>
                <small>{m.length > 1 ? "Lebih dari satu member mengajukan customer ini (konflik)" : "Pengajuan sedang berjalan di Verifikasi mapping"}</small>
              </span>
              {canMappings && <Link className="go" href={`/mapping/verifikasi/${m[0].id}`}>Buka</Link>}
            </div>
          </div>
        )}
        {m.length > 0 && (
          <div className="a-note info">
            <Icon id="i-info" />
            <span>Bila pengajuan disetujui sebelum {fdate(c.nearest_claim_deadline)}, semua faktur dalam masa klaim ikut diklaim. Klaim di atas ambang di Konfigurasi sistem perlu approver kedua.</span>
          </div>
        )}

        <div className="a-sec">
          <span className="a-xs">Data Accurate</span>
          <dl className="a-kv">
            <dt>No. Pelanggan</dt><dd>{c.customer_no ? <span className="a-mono">{c.customer_no}</span> : "—"}</dd>
            <dt>Kategori Accurate</dt><dd>{c.customer_category ?? "—"}</dd>
            <dt>HP di Accurate</dt><dd><Phone has={c.has_phone} /></dd>
            <dt>Disinkron</dt><dd>{c.customer_synced_at ? fdty(c.customer_synced_at) : "—"}</dd>
          </dl>
        </div>

        {!c.has_phone && (
          <div className="a-note warn">
            <Icon id="i-alert" />
            <span>Customer ini <b>tidak bisa terhubung otomatis</b> karena tidak ada nomor HP atau WhatsApp di Accurate. Bila mendaftar, pengajuannya masuk antrean Verifikasi mapping. Tim bisa melengkapi nomornya di Accurate; sistem membaca perubahan di sinkron berikutnya.</span>
          </div>
        )}

        {canDOs && (
          <div className="a-sec">
            <span className="a-xs">Faktur dalam masa klaim</span>
            {err ? (
              <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{err}</span></div>
            ) : !dos ? (
              <SkeletonCard card={false} lines={3} label="Memuat faktur…" />
            ) : (
              <>
                <table className="u-dos">
                  <thead><tr><th>No. Faktur</th><th>Tanggal faktur</th><th className="n">Potensi</th><th className="n">Batas klaim</th></tr></thead>
                  <tbody>
                    {dos.data.map((d) => {
                      const dl = deadlineOf(d);
                      return (
                        <tr key={d.id}>
                          <td><Link href={`/transaksi/do/${d.id}`}><span className="a-mono">{d.do_number}</span></Link></td>
                          <td>{fdate(d.trans_date)}</td>
                          <td className="n">{d.target_points != null ? fpts(d.target_points) : "—"}</td>
                          <td className={"n" + (dl && days(today, dl) <= 1 ? " err" : "")}>{dl ? fdate(dl) : "—"}</td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
                {dos.meta.total > dos.data.length && (
                  <Link className="u-more" href={doHref(c)}>Lihat {fpts(dos.meta.total)} faktur di Monitoring faktur</Link>
                )}
              </>
            )}
          </div>
        )}
      </div>
      <div className="ft">
        {m.length > 0 && canMappings ? (
          <>
            <Link className="a-btn pri f1" href={`/mapping/verifikasi/${m[0].id}`}><Icon id="i-link" />Buka pengajuan</Link>
            {canDOs && <Link className="a-btn sec" href={doHref(c)}>Monitoring faktur</Link>}
          </>
        ) : canDOs ? (
          <Link className="a-btn sec f1" href={doHref(c)}><Icon id="i-receipt" />Buka di Monitoring faktur</Link>
        ) : null}
      </div>
    </aside>
  );
}

function ExportDialog({ total, filters, companyName, onAuth, setToast, onClose }: {
  total: number; filters: URLSearchParams; companyName: string | null;
  onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void; onClose: () => void;
}) {
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const close = useCallback(() => { if (!busy) onClose(); }, [busy, onClose]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && close();
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [close]);

  async function go() {
    setBusy(true);
    setErr(null);
    try {
      await download(`${EXPORT}?${filters}`, "belum-diklaim.csv");
      setToast({ text: "File CSV diunduh. Ekspor ini tercatat di audit log." });
      onClose();
    } catch (e) {
      if (onAuth(e)) return;
      setErr(isApiError(e) && e.code === "EXPORT_TOO_LARGE"
        ? `Terlalu banyak baris untuk satu file (maksimal ${fpts(Number(e.details?.max_rows) || 0)}). Persempit filter dulu.`
        : errText(e));
      setBusy(false);
    }
  }

  return (
    <div className="a-overlay fixed" onMouseDown={(e) => e.target === e.currentTarget && close()}>
      <div className="a-dlg" role="dialog" aria-modal="true" aria-labelledby="dlg-exp" style={{ width: 540 }}>
        <div className="hd"><h2 className="a-h2" id="dlg-exp">Ekspor daftar belum diklaim</h2></div>
        <div className="bd">
          <p>{fpts(total)} customer sesuai filter saat ini ({companyName ?? "semua perusahaan dalam cakupan Anda"}). File CSV, satu baris per customer.</p>
          <div className="a-field">
            <label>Kolom</label>
            <ul className="u-cols">
              <li>Perusahaan, No. Pelanggan, nama customer</li>
              <li>HP di Accurate (Ada atau Kosong)</li>
              <li>Jumlah faktur, potensi poin, faktur tertua, batas klaim terdekat</li>
              <li>Faktur dan poin yang dilepas dari mapping, bila ada</li>
              <li>Status pengajuan mapping, bila ada</li>
            </ul>
          </div>
          <div className="a-note info">
            <Icon id="i-shield" />
            <span>Nomor HP, WhatsApp, email, dan alamat customer <b>tidak ikut diekspor</b>. Tim sales memakai data kontak dari Accurate. Setiap ekspor tercatat di audit log: siapa, kapan, filter, dan jumlah baris.</span>
          </div>
          {err && <div className="a-note err mt12" role="alert"><Icon id="i-alert" /><span>{err}</span></div>}
        </div>
        <div className="ft">
          <button type="button" className="a-btn gho" disabled={busy} onClick={close}>Batal</button>
          <button type="button" className="a-btn pri" disabled={busy} onClick={go}><Icon id="i-download" />{busy ? "Menyiapkan…" : "Unduh CSV"}</button>
        </div>
      </div>
    </div>
  );
}
