"use client";

// Tabel job dan error sinkron (A-28), dipakai juga di tab Log dan Error A-27 dengan filter satu database.
// Daftar dibatasi data scope admin oleh backend. Payload dokumen hanya untuk pemegang sync_logs:sync dan setiap
// pembukaan tercatat di audit log (RAL-5).
import Link from "next/link";
import { Fragment, useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScopeDatabases } from "@/components/Shell";
import { isApiError, request } from "@/lib/client/api";
import {
  BASE, docLabel, docText, Drawer, EmptyCard, ENTITY, ERROR_STATUS, errText, fdate, fdty, fdur, FilterSelect, Frame, frange,
  fsince, ftms, Hint, notifySyncErrors, num, type Option, PopMenu, reasonErr, RunResult, type SyncError, type SyncRunItem,
  type Toast, TRIGGER_T, useSubmit,
} from "../common";

type Common = {
  /** Database tetap (tab A-27): filter dan kolom database disembunyikan. */
  fixedDb?: string;
  onAuth: (e: unknown) => boolean;
  setToast: (t: Toast) => void;
};

type Page<T> = { data: T[]; meta: { next_cursor: string | null; total?: number } };

const ENTITY_OPTS: Option<string>[] = [["", "Semua"], ["CUSTOMER", "Customer"], ["ITEM", "Item"], ["DELIVERY_ORDER", "DO"],
  ["SALES_INVOICE", "Faktur"], ["SALES_RETURN", "Retur"]];
const RUN_ENTITY_OPTS: Option<string>[] = [...ENTITY_OPTS, ["RECONCILE_DELIVERY_ORDER", "Rekonsiliasi DO"]];
const TRIGGER_OPTS: Option<string>[] = [["", "Semua"], ...Object.entries(TRIGGER_T) as Option<string>[]];
const RESULT_OPTS: Option<string>[] = [["", "Semua"], ["RUNNING", "Berjalan"], ["SUCCEEDED", "Berhasil"], ["PARTIAL", "Sebagian"],
  ["FAILED", "Gagal"], ["CANCELLED", "Dibatalkan"]];
type Window = "24h" | "7d" | "30d" | "all";
const WINDOW_OPTS: Option<Window>[] = [["24h", "24 jam terakhir"], ["7d", "7 hari terakhir"], ["30d", "30 hari terakhir"], ["all", "Semua waktu"]];
const WINDOW_MS: Record<Window, number> = { "24h": 864e5, "7d": 7 * 864e5, "30d": 30 * 864e5, all: 0 };
const STATUS_OPTS: Option<SyncError["status"]>[] = (Object.entries(ERROR_STATUS) as Option<SyncError["status"]>[]);

const qs = (o: Record<string, string | null | undefined>) => {
  const u = new URLSearchParams();
  for (const [k, v] of Object.entries(o)) if (v) u.set(k, v);
  return u.toString();
};

/** Waktu mulai: jam saja bila hari ini. */
const when = (s: string) => fsince(s);

function triggerText(r: SyncRunItem) {
  const extra = r.range_from ? frange(r.range_from, r.range_to) : r.triggered_by?.name;
  return `${TRIGGER_T[r.trigger_type] ?? r.trigger_type}${extra ? ` · ${extra}` : ""}`;
}

function useDbOptions(): Option<string>[] {
  const dbs = useScopeDatabases();
  return useMemo(() => [["", "Semua"], ...dbs.map((d) => [d.database_id, d.name] as Option<string>)], [dbs]);
}

/** Pagination kursor: tumpukan kursor halaman sebelumnya. */
function usePager(deps: unknown[]) {
  const [stack, setStack] = useState<(string | null)[]>([null]);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(() => setStack([null]), deps);
  const cursor = stack[stack.length - 1];
  return {
    cursor,
    first: stack.length === 1,
    next: (c: string) => setStack((s) => [...s, c]),
    prev: () => setStack((s) => (s.length > 1 ? s.slice(0, -1) : s)),
  };
}

function Pager({ pager, next }: { pager: ReturnType<typeof usePager>; next: string | null }) {
  return (
    <div className="a-pg">
      <button type="button" disabled={pager.first} aria-label="Halaman sebelumnya" onClick={pager.prev}><Icon id="i-chev-l" /></button>
      <button type="button" disabled={!next} aria-label="Halaman berikutnya" onClick={() => next && pager.next(next)}><Icon id="i-chev-r" /></button>
    </div>
  );
}

// =====================================================================
// Job
// =====================================================================

export function RunsView({ fixedDb, initialDb, onAuth, setToast, onShowErrors }: Common & {
  initialDb?: string;
  onShowErrors?: (f: { db: string; entity: string }) => void;
}) {
  const dbOpts = useDbOptions();
  const [db, setDb] = useState(initialDb ?? "");
  const [entity, setEntity] = useState("");
  const [trigger, setTrigger] = useState("");
  const [status, setStatus] = useState("");
  const [win, setWin] = useState<Window>(fixedDb ? "7d" : "24h");
  const pager = usePager([db, entity, trigger, status, win, fixedDb]);
  const [page, setPage] = useState<Page<SyncRunItem> | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [open, setOpen] = useState<string | null>(null);
  useEffect(() => setDb(initialDb ?? ""), [initialDb]);

  const load = useCallback(async () => {
    const from = WINDOW_MS[win] ? new Date(Date.now() - WINDOW_MS[win]).toISOString() : null;
    try {
      const r = await request<Page<SyncRunItem>>("GET", `${BASE}/sync-runs?` + qs({
        database_id: fixedDb ?? db, entity, trigger_type: trigger, status, from, cursor: pager.cursor, limit: "50",
      }));
      setPage(r);
      setErr(null);
    } catch (e) {
      if (!onAuth(e)) setErr(errText(e));
    }
  }, [fixedDb, db, entity, trigger, status, win, pager.cursor, onAuth]);

  useEffect(() => { void load(); }, [load]);
  // Run yang masih berjalan: muat ulang tiap 10 detik sampai selesai.
  const running = page?.data.some((r) => r.status === "RUNNING");
  useEffect(() => {
    if (!running) return;
    const t = setTimeout(() => void load(), 10_000);
    return () => clearTimeout(t);
  }, [running, load, page]);

  const filters = (
    <div className="a-filters" style={{ marginBottom: 12 }}>
      {!fixedDb && <FilterSelect label="Database" value={db} options={dbOpts} onChange={setDb} />}
      <FilterSelect label="Jenis data" value={entity} options={RUN_ENTITY_OPTS} onChange={setEntity} />
      <FilterSelect label="Pemicu" value={trigger} options={TRIGGER_OPTS} onChange={setTrigger} />
      <FilterSelect label="Hasil" value={status} options={RESULT_OPTS} onChange={setStatus} />
      <FilterSelect label="Waktu" value={win} options={WINDOW_OPTS} onChange={setWin} />
    </div>
  );

  const cols = fixedDb ? 7 : 8;
  return (
    <>
      {filters}
      <div className="a-card">
        <div className="a-tbl-wrap">
          <table className="a-tbl c-tbl">
            <thead>
              <tr>
                <th>Mulai</th>{!fixedDb && <th>Database</th>}<th>Jenis data · pemicu</th>
                <th className="n">Diambil</th><th className="n">Baru</th><th className="n">Berubah</th><th className="n">Gagal</th><th>Hasil</th>
              </tr>
            </thead>
            <tbody>
              {err && <tr><td colSpan={cols} style={{ textAlign: "center", color: "var(--err)", padding: 24 }}>{err}</td></tr>}
              {!err && !page && <tr><td colSpan={cols} style={{ textAlign: "center", color: "var(--text-2)", padding: 24 }}>Memuat log…</td></tr>}
              {!err && page?.data.length === 0 && (
                <tr><td colSpan={cols} style={{ textAlign: "center", color: "var(--text-2)", padding: 24 }}>Tidak ada run yang cocok dengan filter.</td></tr>
              )}
              {page?.data.map((r) => (
                <tr key={r.id} className={open === r.id ? "sel" : undefined} style={{ cursor: "pointer" }} onClick={() => setOpen(r.id)}
                  tabIndex={0} onKeyDown={(e) => e.key === "Enter" && setOpen(r.id)} aria-label={`Detail run ${ENTITY[r.entity] ?? r.entity} ${r.company.name}`}>
                  <td>
                    <b>{when(r.started_at)}</b>
                    <span className="sub">{r.status === "RUNNING" ? `berjalan ${fdur(r.started_at, null)}` : fdur(r.started_at, r.finished_at)}</span>
                  </td>
                  {!fixedDb && <td><b>{r.company.name}</b></td>}
                  <td>{ENTITY[r.entity] ?? r.entity}<span className="sub">{triggerText(r)}</span></td>
                  <td className="n">{num.format(r.fetched_count)}</td>
                  <td className="n">{num.format(r.created_count)}</td>
                  <td className="n">{num.format(r.updated_count)}</td>
                  <td className={"n " + (r.failed_count ? "c-errn" : "c-zero")}>{num.format(r.failed_count)}</td>
                  <td><RunResult status={r.status} code={r.error_code} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div className="a-tbl-ft">
          <span>{page ? `Menampilkan ${page.data.length} run · ${WINDOW_OPTS.find((w) => w[0] === win)![1].toLowerCase()}` : ""}</span>
          <span className="a-sp" />
          <Pager pager={pager} next={page?.meta.next_cursor ?? null} />
        </div>
      </div>
      {open && (
        <RunDrawer id={open} fixedDb={fixedDb} onClose={() => setOpen(null)} onAuth={onAuth}
          onShowErrors={onShowErrors && ((f) => { setOpen(null); onShowErrors(f); })} setToast={setToast} />
      )}
    </>
  );
}

export function RunDrawer({ id, fixedDb, onClose, onAuth, onShowErrors }: Common & {
  id: string; onClose: () => void; onShowErrors?: (f: { db: string; entity: string }) => void;
}) {
  const [r, setR] = useState<SyncRunItem | null>(null);
  const [err, setErr] = useState<string | null>(null);
  useEffect(() => {
    let live = true;
    setR(null);
    setErr(null);
    request<{ data: SyncRunItem }>("GET", `${BASE}/sync-runs/${id}`)
      .then((x) => { if (live) setR(x.data); })
      .catch((e) => { if (live && !onAuth(e)) setErr(errText(e)); });
    return () => { live = false; };
  }, [id, onAuth]);

  const errs = r?.errors ?? [];
  const foot = r && (
    <>
      {!fixedDb && <Link className="a-btn sec" href={`/accurate/database/${r.company.database_id}`}>Buka database</Link>}
      {r.failed_count > 0 && onShowErrors && (
        <button type="button" className="a-btn pri" onClick={() => onShowErrors({ db: r.company.database_id, entity: r.entity === "RECONCILE_DELIVERY_ORDER" ? "DELIVERY_ORDER" : r.entity })}>
          Lihat {num.format(r.failed_count)} error
        </button>
      )}
    </>
  );
  return (
    <Drawer label="Detail run" title={r ? `${ENTITY[r.entity] ?? r.entity} · ${r.company.name}` : "Memuat…"}
      chip={r && <RunResult status={r.status} />} onClose={onClose} foot={foot}>
      {err && <div className="a-note err"><Icon id="i-alert" /><span>{err}</span></div>}
      {!r && !err && <p className="a-sm">Memuat detail run…</p>}
      {r && (
        <>
          <div className="a-sec">
            <dl className="a-kv">
              <dt>Pemicu</dt><dd>{triggerText(r)}</dd>
              {r.range_from && <><dt>Rentang</dt><dd>{fdate(r.range_from)}{r.range_to ? ` – ${fdate(r.range_to)}` : " – sekarang"}</dd></>}
              <dt>Mulai</dt><dd>{fdty(r.started_at)}.{ftms(r.started_at).slice(-2)}</dd>
              <dt>Selesai</dt><dd>{r.finished_at ? `${ftms(r.finished_at)} · ${fdur(r.started_at, r.finished_at)}` : `masih berjalan · ${fdur(r.started_at, null)}`}</dd>
              {r.error_code && <><dt>Kode</dt><dd><span className="a-mono">{r.error_code}</span></dd></>}
            </dl>
          </div>
          <div className="a-sec">
            <span className="a-xs">Jumlah dokumen</span>
            <div className="c-cnt">
              <div><small>Diambil</small><b>{num.format(r.fetched_count)}</b></div>
              <div><small>Baru</small><b>{num.format(r.created_count)}</b></div>
              <div><small>Berubah</small><b>{num.format(r.updated_count)}</b></div>
              <div><small>Sama</small><b>{num.format(r.unchanged_count)}</b></div>
              <div className={r.failed_count ? "bad" : undefined}><small>Gagal</small><b>{num.format(r.failed_count)}</b></div>
            </div>
          </div>
          {errs.length > 0 && (
            <div className="a-sec">
              <span className="a-xs">Dokumen gagal{r.failed_count > errs.length ? ` (${errs.length} dari ${num.format(r.failed_count)})` : ""}</span>
              <ul className="b-imp">
                {errs.map((e) => (
                  <li key={e.id}>
                    <Icon id="i-alert" />
                    <span>{docLabel(e)} · <span className="a-mono">{e.error_code}</span>
                      {e.status !== "OPEN" && <> · {ERROR_STATUS[e.status].toLowerCase()}</>}
                      <br /><span className="a-sm" style={{ margin: 0 }}>{e.message}</span></span>
                  </li>
                ))}
              </ul>
            </div>
          )}
          {r.status === "PARTIAL" && (
            <div className="a-note warn">
              <Icon id="i-info" />
              {/* IL-10 (dokumen 24): rekonsiliasi DO membaca ulang DO dalam rentangnya; faktur dan retur tidak. */}
              <span>Cursor tetap maju setelah run sebagian. Dokumen yang gagal tidak diambil lagi otomatis kecuali diubah di Accurate
                {r.entity === "DELIVERY_ORDER" || r.entity === "RECONCILE_DELIVERY_ORDER" ? " atau terbaca lagi oleh rekonsiliasi DO" : ""}.
                {" "}Perbaiki di Accurate, lalu pakai <b>Coba ulang</b> di tab Error.</span>
            </div>
          )}
          {r.status === "FAILED" && (
            <div className="a-note err">
              <Icon id="i-wifi-off" />
              <span>Run gagal{r.error_summary ? `: ${r.error_summary}` : ""}. Cursor tidak bergeser, jadi run berikutnya mengambil ulang dari titik yang sama.</span>
            </div>
          )}
          {r.status === "CANCELLED" && (
            <div className="a-note info">
              <Icon id="i-clock" />
              <span>{r.error_code === "RATE_LIMITED"
                ? "Dihentikan karena batas laju Accurate, bukan karena data. Sistem mencoba lagi otomatis; cursor tidak bergeser."
                : "Run dibatalkan sebelum selesai. Cursor tidak bergeser."}</span>
            </div>
          )}
        </>
      )}
    </Drawer>
  );
}

// =====================================================================
// Error
// =====================================================================

export type ErrorPreset = { db?: string; entity?: string; key: number };

export function ErrorsView({ fixedDb, preset, canSync, canViewDO = false, onAuth, setToast }: Common & { preset?: ErrorPreset; canSync: boolean; canViewDO?: boolean }) {
  const dbOpts = useDbOptions();
  const [status, setStatus] = useState<SyncError["status"]>("OPEN");
  const [db, setDb] = useState(preset?.db ?? "");
  const [entity, setEntity] = useState(preset?.entity ?? "");
  const [code, setCode] = useState("");
  const [codes, setCodes] = useState<string[]>([]);
  const pager = usePager([status, db, entity, code, fixedDb]);
  const [page, setPage] = useState<Page<SyncError> | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [menu, setMenu] = useState<{ e: SyncError; at: DOMRect } | null>(null);
  const [run, setRun] = useState<string | null>(null);
  const [payload, setPayload] = useState<SyncError | null>(null);
  const [ignore, setIgnore] = useState<SyncError | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  useEffect(() => {
    if (!preset) return;
    setStatus("OPEN");
    setDb(preset.db ?? "");
    setEntity(preset.entity ?? "");
    setCode("");
  }, [preset]);

  const load = useCallback(async () => {
    try {
      const r = await request<Page<SyncError>>("GET", `${BASE}/sync-errors?` + qs({
        status, database_id: fixedDb ?? db, entity, error_code: code, cursor: pager.cursor, limit: "50",
      }));
      setPage(r);
      setErr(null);
      // Jumlah di badge sidebar dan tab ikut daftar ini (run terjadwal bisa menambah error di antara dua muatan).
      if (status === "OPEN") notifySyncErrors();
      setCodes((c) => Array.from(new Set([...c, ...r.data.map((x) => x.error_code)])).sort());
    } catch (e) {
      if (!onAuth(e)) setErr(errText(e));
    }
  }, [status, fixedDb, db, entity, code, pager.cursor, onAuth]);
  useEffect(() => { void load(); }, [load]);

  const changed = () => {
    void load();
    notifySyncErrors();
  };

  async function retry(e: SyncError) {
    setBusy(e.id);
    try {
      // Kunci baru per klik; klik ganda ditahan oleh tombol yang dinonaktifkan dan job unik di backend.
      await request("POST", `${BASE}/sync-errors/${e.id}/retry`, undefined, { "idempotency-key": crypto.randomUUID() });
      setToast({ text: `Coba ulang ${docText(e)} diantrekan. Hasilnya muncul di sini setelah dokumen diambil ulang dari Accurate.` });
      setTimeout(changed, 4000);
      setTimeout(changed, 12000);
    } catch (x) {
      if (!onAuth(x)) setToast({ text: errText(x), err: true });
      // 409: error ini sudah diganti run lain (A-28.3) atau database/akun berubah; tampilkan keadaan terbaru.
      if (isApiError(x) && x.status === 409) changed();
    } finally {
      setBusy(null);
    }
  }

  const codeOpts: Option<string>[] = [["", "Semua"], ...codes.map((c) => [c, c] as Option<string>)];
  const filtered = db || entity || code || status !== "OPEN";
  const statusText = ERROR_STATUS[status].toLowerCase();
  const total = page?.meta.total ?? 0;
  const dbCount = page && !page.meta.next_cursor && pager.first ? new Set(page.data.map((x) => x.company.database_id)).size : 0;

  const filters = (
    <div className="a-filters" style={{ marginBottom: 12 }}>
      <FilterSelect label="Status" value={status} options={STATUS_OPTS} onChange={setStatus} />
      {!fixedDb && <FilterSelect label="Database" value={db} options={dbOpts} onChange={setDb} />}
      <FilterSelect label="Jenis data" value={entity} options={ENTITY_OPTS} onChange={setEntity} />
      <FilterSelect label="Kode" value={code} options={codeOpts} onChange={setCode} />
    </div>
  );

  let body: React.ReactNode;
  if (err) {
    body = <EmptyCard icon="i-wifi-off" title="Error sinkron tidak bisa dimuat" text={err}>
      <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => void load()}><Icon id="i-refresh" />Coba lagi</button></div>
    </EmptyCard>;
  } else if (!page) {
    body = <EmptyCard icon="i-hourglass" title="Memuat error…" />;
  } else if (page.data.length === 0) {
    body = filtered
      ? <EmptyCard icon="i-search" title="Tidak ada error yang cocok" text="Ubah filter untuk melihat error lain." />
      : <EmptyCard title="Tidak ada error terbuka" height={fixedDb ? 320 : 460}
          text="Semua dokumen dari run terakhir terbaca. Error yang sudah dicoba ulang atau diabaikan bisa dilihat dengan filter Status." />;
  } else {
    body = (
      <div className="a-card">
        <div className="a-tbl-wrap">
          <table className="a-tbl c-tbl">
            <thead><tr><th>Waktu</th><th>Dokumen</th><th>Kode</th><th>Pesan</th><th><span className="sr-only">Aksi</span></th></tr></thead>
            <tbody>
              {page.data.map((e) => {
                const open = e.status === "OPEN";
                const sub = [!fixedDb && e.company.name, e.document_number && "tersimpan"].filter(Boolean).join(" · ");
                return (
                  <tr key={e.id} className={menu?.e.id === e.id || payload?.id === e.id || ignore?.id === e.id ? "sel" : undefined}>
                    <td className="nw">{when(e.created_at)}</td>
                    <td>
                      {/* DO yang sudah tersimpan: buka di Monitoring DO (I-3b1). Error sinkron hanya membawa nomor dan
                          database, jadi tautannya pencarian nomor dalam perusahaan itu, bukan id DO. */}
                      <b>{canViewDO && e.entity === "DELIVERY_ORDER" && e.document_number
                        ? <Link href={`/transaksi/do?q=${encodeURIComponent(e.document_number)}&database_id=${e.company.database_id}`} style={{ color: "inherit" }}>{docLabel(e)}</Link>
                        : docLabel(e)}</b>
                      {sub && <span className="sub">{sub}</span>}
                    </td>
                    <td>
                      <span className="a-mono">{e.error_code}</span>
                      {!open && <span className="sub">{ERROR_STATUS[e.status]}{e.resolved_by && ` · ${e.resolved_by.name}`}</span>}
                    </td>
                    <td className="msg"><span title={e.resolution_note ? `${e.message}\nAlasan: ${e.resolution_note}` : e.message}>{e.message}</span></td>
                    <td className="act">
                      {open && canSync && e.can_retry && (
                        <button type="button" className="a-btn sec sm" disabled={busy === e.id} onClick={() => retry(e)}>
                          <Icon id="i-refresh" />{busy === e.id ? "Mengantre…" : "Coba ulang"}
                        </button>
                      )}
                      <button type="button" className="a-btn gho ico sm" aria-label={`Menu lain error ${docText(e)}`} aria-haspopup="menu"
                        onClick={(x) => setMenu(menu?.e.id === e.id ? null : { e, at: (x.currentTarget as HTMLElement).getBoundingClientRect() })}>
                        <Icon id="i-more" />
                      </button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
        <div className="a-tbl-ft">
          <span>{num.format(total)} error {statusText}{dbCount > 1 && !fixedDb ? ` dari ${dbCount} database` : ""}</span>
          <span className="a-sp" />
          <span>Urut: terbaru</span>
          <Pager pager={pager} next={page.meta.next_cursor} />
        </div>
      </div>
    );
  }

  return (
    <>
      {filters}
      {body}
      {menu && (
        <PopMenu at={menu.at} label={`Aksi error ${docText(menu.e)}`} onClose={() => setMenu(null)}>
          {canSync && (
            <button type="button" className="mi" role="menuitem" disabled={!menu.e.has_payload}
              onClick={() => { setPayload(menu.e); setMenu(null); }}>
              <Icon id="i-doc" />
              <span className="tx">Lihat payload<small>{menu.e.has_payload ? "Berisi data pribadi · tercatat di audit log" : "Payload dokumen ini tidak tersimpan"}</small></span>
            </button>
          )}
          <button type="button" className="mi" role="menuitem" onClick={() => { setRun(menu.e.run_id); setMenu(null); }}>
            <Icon id="i-history" /><span className="tx">Lihat run</span>
          </button>
          {canSync && menu.e.status === "OPEN" && (
            <>
              <hr />
              <button type="button" className="mi" role="menuitem" onClick={() => { setIgnore(menu.e); setMenu(null); }}>
                <Icon id="i-x" /><span className="tx">Abaikan…<small>Wajib alasan</small></span>
              </button>
            </>
          )}
        </PopMenu>
      )}
      {run && <RunDrawer id={run} fixedDb={fixedDb} onClose={() => setRun(null)} onAuth={onAuth} setToast={setToast} />}
      {payload && <PayloadDrawer e={payload} onClose={() => setPayload(null)} onAuth={onAuth} setToast={setToast} />}
      {ignore && (
        <IgnoreDialog e={ignore} onClose={() => { setIgnore(null); void load(); }} onAuth={onAuth}
          onDone={(text) => { setIgnore(null); setToast({ text }); changed(); }} />
      )}
    </>
  );
}

function IgnoreDialog({ e, onClose, onAuth, onDone }: {
  e: SyncError; onClose: () => void; onAuth: (x: unknown) => boolean; onDone: (text: string) => void;
}) {
  const s = useSubmit(`${BASE}/sync-errors/${e.id}/ignore`, onAuth);
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const r = reason.trim();
  async function submit(x: React.FormEvent) {
    x.preventDefault();
    setTouched(true);
    if (r.length < 5) return;
    if ((await s.send({ reason: r })).ok) onDone(`Error ${docText(e)} diabaikan.`);
  }
  const fe = s.fields.reason ?? reasonErr(r, touched);
  const ent = ENTITY[e.entity] ?? e.entity;
  return (
    <form onSubmit={submit}>
      <Frame title={`Abaikan error ${docText(e)}?`} width={540} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn pri" disabled={s.sending}>{s.sending ? "Menyimpan…" : "Abaikan error"}</button>
      </>}>
        <p><span className="a-mono">{e.error_code}</span> · {e.company.name}</p>
        <ul className="b-imp">
          <li><Icon id="i-info" /><span>Error hilang dari hitungan dan sidebar, tetap bisa dilihat dengan filter Status: Diabaikan.</span></li>
          <li><Icon id="i-receipt" /><span>{e.document_number
            ? `${ent} sudah tersimpan. Mengabaikan tidak mengubah DO atau poin.`
            : `${ent} ini belum tersimpan dan tidak akan diambil karena diabaikan. DO dan poin tidak berubah.`}</span></li>
        </ul>
        <div className="a-field">
          <label htmlFor="f-ig">Alasan <span className="req">*</span></label>
          <div className={"a-in area" + (fe ? " err" : "")}><textarea id="f-ig" maxLength={500} value={reason} autoFocus onChange={(x) => setReason(x.target.value)} /></div>
          <Hint code={fe} text="5–500 karakter · tercatat di audit log" />
        </div>
        {s.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{s.error}</span></div>}
      </Frame>
    </form>
  );
}

/** JSON dengan kunci diwarnai. Dirender sebagai teks React (tidak ada HTML dari payload). */
function JsonView({ value }: { value: unknown }) {
  const text = JSON.stringify(value, null, 2) ?? "";
  const out: React.ReactNode[] = [];
  const re = /"(?:[^"\\]|\\.)*"(?=\s*:)/g;
  let last = 0;
  for (let m = re.exec(text); m; m = re.exec(text)) {
    out.push(text.slice(last, m.index), <span key={m.index} className="k">{m[0]}</span>);
    last = m.index + m[0].length;
  }
  out.push(text.slice(last));
  return <pre className="c-json">{out.map((x, i) => <Fragment key={i}>{x}</Fragment>)}</pre>;
}

const SOURCE: Record<string, string> = { ACCURATE: "dari Accurate", FIXTURE: "dari data contoh (uji)" };

function PayloadDrawer({ e, onClose, onAuth }: Common & { e: SyncError; onClose: () => void }) {
  const [p, setP] = useState<{ payload: unknown; fetched_at: string; source: string } | null>(null);
  const [err, setErr] = useState<string | null>(null);
  useEffect(() => {
    let live = true;
    request<{ data: { payload: unknown; fetched_at: string; source: string } }>("GET", `${BASE}/sync-errors/${e.id}/payload`)
      .then((r) => { if (live) setP(r.data); })
      .catch((x) => { if (live && !onAuth(x)) setErr(errText(x)); });
    return () => { live = false; };
  }, [e.id, onAuth]);
  return (
    <Drawer label="Payload dokumen" title={`Payload ${docText(e)}`} onClose={onClose}
      foot={<button type="button" className="a-btn sec" onClick={onClose}>Tutup</button>}>
      <div className="a-note warn">
        <Icon id="i-lock" />
        <span><b>Berisi data pribadi customer.</b> Membuka payload ini tercatat di audit log atas nama Anda. Jangan menyalin ke luar sistem.</span>
      </div>
      {err && <div className="a-note err"><Icon id="i-alert" /><span>{err}</span></div>}
      {!p && !err && <p className="a-sm">Memuat payload…</p>}
      {p && (
        <>
          <div className="a-sec">
            <dl className="a-kv">
              <dt>Database</dt><dd>{e.company.name}</dd>
              <dt>Diambil</dt><dd>{fdty(p.fetched_at)} · {SOURCE[p.source] ?? p.source}</dd>
            </dl>
          </div>
          <JsonView value={p.payload} />
          <p className="a-xs" style={{ margin: 0 }}>Payload asli disimpan tanpa diubah, seperti diterima dari Accurate.</p>
        </>
      )}
    </Drawer>
  );
}
