"use client";

// A-27 Detail database: Ringkasan, Jadwal & cursor, Log, Error. Angka berasal dari /databases/{id}; nilai
// tumpang tindih dan rekonsiliasi dibaca dari Konfigurasi sistem (tidak ada nilai di kode). Cursor tidak bisa
// diubah manual (RAL-4); mengambil ulang periode lewat Sinkron ulang rentang tanggal.
import Link from "next/link";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useCrumb } from "@/components/Shell";
import { request } from "@/lib/client/api";
import {
  type Account, ACTION, BASE, Card, type Db, type Detail, EmptyCard, ENTITY, ERR_TITLE, errText, fdt, fdty, frange, fsince, ftm, num,
  PopMenu, type Run, RunResult, SUGGEST, type SyncRunItem, TRIGGER_T, useAuthFail, useToast,
} from "../../common";
import { ActivateDialog, DeactivateDialog, ResyncDialog, ScheduleDialog } from "../../dialogs";
import { useOpenErrorCount } from "../../log-sinkron/LogScreen";
import { ErrorsView, RunsView } from "../../log-sinkron/LogViews";
import { SkeletonPage } from "@/components/ui";

export type DetailCan = { connect: boolean; configure: boolean; sync: boolean; logs: boolean; logsSync: boolean; settings: boolean };

type Tab = "ringkasan" | "jadwal" | "log" | "error";
type Dlg = "activate" | "resync" | "deactivate" | "schedule";
type Settings = Record<string, unknown>;

const CURSOR_ENTITIES = ["CUSTOMER", "ITEM", "DELIVERY_ORDER", "SALES_INVOICE", "SALES_RETURN"];
const PAUSE: Record<string, string> = {
  NOT_ACTIVATED: "perhitungan poin belum diaktifkan", NO_ELIGIBLE_PRODUCTS: "produk program belum dipilih",
  DEACTIVATED: "integrasi dinonaktifkan", MANUAL: "dijeda admin",
};

const RUN_WORD: Record<string, string> = { SUCCEEDED: "berhasil", PARTIAL: "sebagian", FAILED: "gagal", CANCELLED: "dibatalkan", RUNNING: "berjalan" };

const isActive = (d: Db) => d.integration_status === "ACTIVE";

function chip(d: Detail): [string, string, string] {
  if (isActive(d) && d.last_error) {
    return d.last_error.code === "SESSION_ERROR" ? ["err", "i-x", "Sesi gagal"] : ["err", "i-x", "Bermasalah"];
  }
  if (d.integration_status === "DEACTIVATED") return ["neu", "i-x", "Dinonaktifkan"];
  if (d.integration_status === "INACTIVE") return ["neu", "i-info", "Belum aktif"];
  return d.point_processing_status === "RUNNING" ? ["ok", "i-check", "Poin berjalan"] : ["wait", "i-hourglass", "Poin dijeda"];
}

function connText(d: Detail, accountOk: boolean): [string, string] {
  if (d.discovery_status === "DISCOVERY_MISSING") return ["err", "Tidak ada di akun"];
  if (!isActive(d)) return d.connection_status === "CONNECTED" ? ["", "Terhubung"] : ["neu", "Belum dibuka"];
  if (!accountOk) return ["wait", "Menunggu koneksi akun"];
  switch (d.connection_status) {
    case "CONNECTED": return ["", "Terhubung"];
    case "SESSION_ERROR": return ["err", "Sesi gagal dibuka"];
    case "LICENSE_EXPIRED": return ["err", "Lisensi habis"];
    default: return ["neu", "Belum dibuka"];
  }
}

function RunsTable({ runs }: { runs: Run[] }) {
  if (!runs.length) return <p className="a-sm m0">Belum ada run untuk database ini.</p>;
  return (
    <div className="a-tbl-wrap">
      <table className="a-tbl c-tbl">
        <thead><tr><th>Mulai</th><th>Jenis data</th><th>Pemicu</th><th className="n">Diambil</th><th className="n">Gagal</th><th>Hasil</th></tr></thead>
        <tbody>
          {runs.map((r) => (
            <tr key={r.id}>
              <td className="nw">{r.started_at ? fsince(r.started_at) : "—"}</td>
              <td>{ENTITY[r.entity] ?? r.entity}</td>
              <td>{TRIGGER_T[r.trigger_type] ?? r.trigger_type}</td>
              <td className="n">{num.format(r.fetched_count)}</td>
              <td className={"n " + (r.failed_count ? "c-errn" : "c-zero")}>{num.format(r.failed_count)}</td>
              <td><RunResult status={r.status} /></td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

const days = (from: string, to: string) => Math.round((Date.parse(to) - Date.parse(from)) / 864e5) + 1;
const intSetting = (s: Settings | null, k: string) => (typeof s?.[k] === "number" ? (s[k] as number) : null);

export function DatabaseDetailScreen({ id, can }: { id: string; can: DetailCan }) {
  const fail = useAuthFail();
  const [toastEl, setToast] = useToast();
  const [d, setD] = useState<Detail | null>(null);
  const [accountOk, setAccountOk] = useState(true);
  const [settings, setSettings] = useState<Settings | null>(null);
  const [runs, setRuns] = useState<SyncRunItem[] | null>(null);
  const [loadErr, setLoadErr] = useState<string | null>(null);
  const [tab, setTab] = useState<Tab>("ringkasan");
  const [dlg, setDlg] = useState<Dlg | null>(null);
  const [menu, setMenu] = useState<DOMRect | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const errCount = useOpenErrorCount(can.logs ? id : undefined);
  useCrumb(d?.name ?? null);

  useEffect(() => {
    const t = new URLSearchParams(window.location.search).get("tab");
    if (t === "jadwal" || t === "log" || t === "error") setTab(t);
  }, []);

  const load = useCallback(async () => {
    try {
      const [r, a] = await Promise.all([
        request<{ data: Detail }>("GET", `${BASE}/databases/${id}`),
        request<{ data: Account[] }>("GET", `${BASE}/status`),
      ]);
      setD(r.data);
      setAccountOk(a.data.some((x) => x.connection_status === "CONNECTED"));
      setLoadErr(null);
    } catch (e) {
      if (!fail(e)) setLoadErr(errText(e));
    }
    if (can.logs) {
      request<{ data: SyncRunItem[] }>("GET", `${BASE}/sync-runs?database_id=${id}&limit=100`)
        .then((x) => setRuns(x.data)).catch((e) => { if (!fail(e)) setRuns([]); });
    }
  }, [id, can.logs, fail]);
  useEffect(() => { void load(); }, [load]);

  useEffect(() => {
    if (!can.settings) return;
    request<{ data: { key: string; value: unknown; is_set: boolean }[] }>("GET", "/api/bff/settings")
      .then((x) => setSettings(Object.fromEntries(x.data.filter((s) => s.is_set).map((s) => [s.key, s.value]))))
      .catch(() => setSettings(null));
  }, [can.settings]);

  async function act(kind: "sync" | "session") {
    if (!d) return;
    setBusy(kind);
    try {
      if (kind === "sync") {
        const r = await request<{ data: { queued_entities: string[] } }>("POST", `${BASE}/databases/${d.id}/sync`);
        setToast({ text: r.data.queued_entities.length ? `Sinkron ${d.name} dimulai. Run baru muncul di tab Log.` : `Sinkron ${d.name} sedang berjalan.` });
      } else {
        const r = await request<{ data: Db }>("POST", `${BASE}/databases/${d.id}/session/reload`);
        setToast(r.data.connection_status === "CONNECTED"
          ? { text: `Sesi ${d.name} berhasil dibuka.` }
          : { text: `Accurate masih menolak membuka sesi ${d.name}. Lihat tab Log untuk pesan lengkap.`, err: true });
      }
      await load();
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
    } finally {
      setBusy(null);
    }
  }

  async function connect() {
    setBusy("connect");
    try {
      const r = await request<{ data: { authorize_url: string } }>("POST", `${BASE}/connect`);
      window.location.assign(r.data.authorize_url);
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
      setBusy(null);
    }
  }

  const done = (text: string) => {
    setDlg(null);
    setToast({ text });
    void load();
  };

  // Run terakhir per jenis data (Jadwal & cursor). Tanpa izin log, dari 10 run terbaru di detail.
  const lastRun = useMemo(() => {
    const out: Record<string, Run | SyncRunItem> = {};
    for (const r of (runs ?? d?.recent_runs ?? []) as (Run | SyncRunItem)[]) if (!out[r.entity]) out[r.entity] = r;
    return out;
  }, [runs, d]);

  if (loadErr && !d) {
    return (
      <EmptyCard icon="i-wifi-off" title="Detail database tidak bisa dimuat" text={loadErr}>
        <div className="a-acts">
          <Link className="a-btn gho" href="/accurate/database">Kembali ke daftar</Link>
          <button type="button" className="a-btn sec" onClick={() => void load()}><Icon id="i-refresh" />Coba lagi</button>
        </div>
      </EmptyCard>
    );
  }
  if (!d) return <SkeletonPage label="Memuat detail database…" />;

  const [cc, ci, ct] = chip(d);
  const le = isActive(d) ? d.last_error : null;
  const live = isActive(d) && accountOk;
  const sessionBad = le?.suggested_action === "RELOAD_SESSION" || le?.suggested_action === "RENEW_LICENSE";
  const isNew = d.integration_status === "INACTIVE" && d.discovery_status === "DISCOVERED";
  const overlap = intSetting(settings, "sync.last_update_overlap_minutes");
  const winDaily = intSetting(settings, "sync.reconcile_window_days");
  const winFull = intSetting(settings, "sync.full_reconcile_window_days");
  const everyFull = intSetting(settings, "sync.full_reconcile_interval_days");

  // ---------- kepala ----------
  let actions: React.ReactNode = null;
  if (isActive(d) && !accountOk) {
    if (can.connect) actions = <button type="button" className="a-btn pri" onClick={connect} disabled={!!busy}><Icon id="i-link" />Hubungkan ulang akun</button>;
  } else if (isActive(d) && can.sync) {
    actions = sessionBad ? (
      <button type="button" className="a-btn pri" onClick={() => act("session")} disabled={!!busy}><Icon id="i-link" />{busy === "session" ? "Membuka sesi…" : "Muat ulang sesi"}</button>
    ) : (
      <>
        <button type="button" className="a-btn sec" onClick={() => act("session")} disabled={!!busy}><Icon id="i-link" />{busy === "session" ? "Membuka sesi…" : "Muat ulang sesi"}</button>
        <button type="button" className="a-btn pri" onClick={() => act("sync")} disabled={!!busy}><Icon id="i-refresh" />{busy === "sync" ? "Memulai…" : "Sinkron sekarang"}</button>
      </>
    );
  } else if (isNew && can.configure && !d.pending_approval) {
    actions = <button type="button" className="a-btn pri" disabled={!accountOk} title={accountOk ? undefined : "Akun Accurate terputus. Hubungkan ulang di Integrasi Accurate › Koneksi akun."} onClick={() => setDlg("activate")}>Aktifkan…</button>;
  }
  const hasMenu = isActive(d) && (can.sync || can.configure);

  const sub = [
    d.integration_status === "ACTIVE" ? "aktif" : d.integration_status === "DEACTIVATED" ? "dinonaktifkan" : "belum aktif",
    d.license_end && `lisensi sampai ${fdty(d.license_end).replace(/ \d\d\.\d\d$/, "")}`,
  ].filter(Boolean).join(" · ");

  const tabs: [Tab, string, number | null][] = [["ringkasan", "Ringkasan", null], ["jadwal", "Jadwal & cursor", null]];
  if (can.logs) tabs.push(["log", "Log", null], ["error", "Error", errCount]);

  // ---------- isi tab ----------
  const [kc, kt] = connText(d, accountOk);
  const statusCard = (
    <Card title="Status">
      <dl className="a-kv">
        <dt>Koneksi</dt><dd><span className={"b-conn " + kc}>{kt}</span></dd>
        {le && <><dt>Kode status</dt><dd><span className="a-mono">{le.code}</span></dd></>}
        <dt>Integrasi</dt><dd>{d.integration_status === "ACTIVE" ? "Aktif" : d.integration_status === "DEACTIVATED" ? "Dinonaktifkan" : "Belum aktif"}</dd>
        {isActive(d) && (
          <><dt>Perhitungan poin</dt><dd>{d.point_processing_status === "RUNNING" ? "Berjalan"
            : `Dijeda${d.point_processing_pause_reason && PAUSE[d.point_processing_pause_reason] ? ` · ${PAUSE[d.point_processing_pause_reason]}` : ""}`}</dd></>
        )}
        <dt>Berhasil terakhir</dt><dd>{d.last_success_sync_at ? fdty(d.last_success_sync_at) : "Belum pernah"}</dd>
        {d.license_end && <><dt>Lisensi</dt><dd>berlaku sampai {fdty(d.license_end).replace(/ \d\d\.\d\d$/, "")}</dd></>}
        {d.sync_interval_minutes && <><dt>Jadwal</dt><dd>setiap {d.sync_interval_minutes} menit</dd></>}
        {d.pending_points > 0 && <><dt>Poin tertunda</dt><dd>{num.format(d.pending_points)}</dd></>}
      </dl>
    </Card>
  );

  const summary = (
    <div className="c-grid">
      <div className="c-col">
        <div className="c-stats">
          <div className="a-card c-stat"><small>Customer tersimpan</small><b>{num.format(d.customer_count)}</b><Link href="/mapping/customer-accurate">Customer Accurate</Link></div>
          <div className="a-card c-stat"><small>DO tersimpan</small><b>{num.format(d.delivery_order_count)}</b><Link href="/transaksi/do">Monitoring DO</Link></div>
          <div className="a-card c-stat"><small>Produk program</small><b>{num.format(d.eligible_products_count)}</b><Link href="/poin/produk-program">{d.eligible_products_count ? "Produk program" : "Pilih produk program"}</Link></div>
        </div>
        <Card title="Sinkron terakhir" extra={can.logs && (
          <button type="button" className="a-xs lnk" onClick={() => setTab("log")}>Semua log</button>
        )}>
          <RunsTable runs={d.recent_runs.slice(0, 5)} />
        </Card>
      </div>
      <div className="c-col">
        {statusCard}
        {d.pending_approval && (
          <div className="a-note info"><Icon id="i-shield" />
            <span>{ACTION[d.pending_approval.action_type] ?? "Pengajuan"} diajukan {d.pending_approval.maker.name}, {fdt(d.pending_approval.created_at)}. Menunggu persetujuan Super Admin lain.</span>
          </div>
        )}
        {isActive(d) && !le && d.point_processing_status === "PAUSED" && (
          <div className="a-note warn"><Icon id="i-hourglass" />
            <span><b>DO tersimpan, poin belum dihitung.</b> Poin dihitung setelah produk program dan tanggal mulai diisi, lalu perhitungan poin diaktifkan. Langkah ini dibangun pada tahap I-3.</span>
          </div>
        )}
        {le && SUGGEST[le.suggested_action] && (
          <Card title="Yang bisa dicoba">
            <ol className="b-dlg-list">{SUGGEST[le.suggested_action].map((s) => <li key={s}>{s}</li>)}</ol>
          </Card>
        )}
      </div>
    </div>
  );

  // Rekonsiliasi terakhir: jenis tidak disimpan per run, jadi dibedakan dari panjang rentangnya terhadap pengaturan.
  const recon = (runs ?? []).filter((r) => r.entity === "RECONCILE_DELIVERY_ORDER");
  const isFull = (r: SyncRunItem) => !!(winFull && winDaily && r.range_from && r.range_to && days(r.range_from, r.range_to) > winDaily);
  const lastDaily = recon.find((r) => !isFull(r));
  const lastFull = recon.find(isFull);
  const reconText = (r: SyncRunItem | undefined) => r
    ? `terakhir ${fdt(r.started_at)}${r.range_from ? `, ${frange(r.range_from, r.range_to)}` : ""}, ${RUN_WORD[r.status] ?? r.status}`
    : "belum pernah berjalan";

  const lastScheduled = (runs ?? []).find((r) => r.trigger_type === "SCHEDULED" && r.entity !== "RECONCILE_DELIVERY_ORDER");
  const nextAt = isActive(d) && d.sync_interval_minutes && lastScheduled
    ? new Date(Date.parse(lastScheduled.started_at) + d.sync_interval_minutes * 60_000).toISOString() : null;

  const schedule = (
    <div className="c-grid">
      <div className="c-col">
        <Card title="Cursor per jenis data">
          <div className="a-tbl-wrap">
            <table className="a-tbl c-tbl">
              <thead><tr><th>Jenis data</th><th>Diambil sampai (lastUpdate)</th><th>Run terakhir</th><th>Hasil</th></tr></thead>
              <tbody>
                {CURSOR_ENTITIES.map((e) => {
                  const w = d.cursors.find((c) => c.entity === e)?.watermark ?? null;
                  const r = lastRun[e];
                  return (
                    <tr key={e}>
                      <td><b>{ENTITY[e]}</b></td>
                      <td>{e === "ITEM" ? "diambil penuh setiap run" : w ? fdt(w) : "Belum pernah"}</td>
                      <td className="nw">{r?.started_at ? fsince(r.started_at) : "—"}</td>
                      <td>{r ? <RunResult status={r.status} /> : "—"}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <p className="a-sm" style={{ margin: "12px 0 0" }}>
            Setiap run mengambil dokumen yang berubah sejak cursor, dikurangi {overlap != null ? <b>{overlap} menit</b> : "waktu"} tumpang tindih (Konfigurasi sistem).
            {" "}Cursor hanya maju setelah run selesai. Cursor tidak bisa diubah manual.
            {can.sync && live && !d.pending_approval
              ? <> Untuk mengambil ulang periode tertentu, pakai <button type="button" className="lnk" onClick={() => setDlg("resync")}>Sinkron ulang rentang tanggal</button>.</>
              : " Untuk mengambil ulang periode tertentu, pakai Sinkron ulang rentang tanggal."}
          </p>
        </Card>
        <Card title="Rekonsiliasi DO">
          <dl className="a-kv">
            <dt>Harian</dt><dd>{winDaily != null ? `${winDaily} hari terakhir` : "rentang dari Konfigurasi sistem"}{can.logs && ` · ${reconText(lastDaily)}`}</dd>
            <dt>Penuh</dt><dd>{everyFull != null && winFull != null ? `setiap ${everyFull} hari, ${winFull} hari ke belakang` : "jarak dan rentang dari Konfigurasi sistem"}{can.logs && winFull && ` · ${reconText(lastFull)}`}</dd>
          </dl>
          <p className="a-sm" style={{ margin: "10px 0 0" }}>Mencari DO yang dihapus di Accurate. Rentang dan jarak diatur di Konfigurasi sistem.</p>
        </Card>
      </div>
      <div className="c-col">
        <Card title="Jadwal sinkron">
          <dl className="a-kv">
            <dt>Interval</dt><dd>{d.sync_interval_minutes ? <b>Setiap {d.sync_interval_minutes} menit</b> : "Belum diatur"}</dd>
            {nextAt && <><dt>Berikutnya</dt><dd>sekitar {Date.parse(nextAt) > Date.now() ? ftm(nextAt) : "sekarang"}</dd></>}
            <dt>Terakhir berhasil</dt><dd>{d.last_success_sync_at ? fdty(d.last_success_sync_at) : "Belum pernah"}</dd>
          </dl>
          {can.configure && isActive(d) && (
            <div className="c-acts"><button type="button" className="a-btn sec" onClick={() => setDlg("schedule")}><Icon id="i-clock" />Ubah jadwal…</button></div>
          )}
        </Card>
        <Card title="Webhook">
          <p className="c-tip"><span className="a-st neu"><Icon id="i-info" />Belum tersedia</span></p>
          <p className="a-sm" style={{ margin: "8px 0 0" }}>Menunggu verifikasi apakah Accurate mengirim notifikasi perubahan. Sampai ada, sinkron hanya lewat jadwal dan tombol Sinkron.</p>
        </Card>
      </div>
    </div>
  );

  return (
    <>
      <div className="c-dhd">
        <div className="t">
          <h1 className="a-h1">{d.name} <span className={"a-st " + cc}><Icon id={ci} />{ct}</span></h1>
          <p className="a-sm">Database ID <span className="a-mono">{d.accurate_db_id}</span> · {sub}</p>
        </div>
        <div className="a-acts">
          {actions}
          {hasMenu && (
            <button type="button" className="a-btn gho ico" aria-label={`Menu lain ${d.name}`} aria-haspopup="menu"
              onClick={(e) => setMenu(menu ? null : (e.currentTarget as HTMLElement).getBoundingClientRect())}>
              <Icon id="i-more" />
            </button>
          )}
        </div>
      </div>

      <div className="a-tabs" role="tablist" style={{ margin: "12px 0 16px" }}>
        {tabs.map(([k, label, n]) => (
          <button key={k} type="button" role="tab" aria-selected={tab === k} onClick={() => setTab(k)}>
            {label}{n != null && <span className="n">{n}</span>}
          </button>
        ))}
      </div>

      {le && tab === "ringkasan" && (
        <div className="a-note err mb16">
          <Icon id="i-wifi-off" />
          <span><b>{ERR_TITLE[le.code] ?? "Sinkron terakhir gagal."}</b> Tercatat sejak {fsince(d.failing_since ?? le.at)}. DO baru belum masuk, dan tidak ada yang hilang: sinkron melanjutkan dari titik terakhir saat pulih. Database lain tetap berjalan.</span>
        </div>
      )}

      <div role="tabpanel">
        {tab === "ringkasan" && summary}
        {tab === "jadwal" && schedule}
        {tab === "log" && <RunsView fixedDb={d.id} onAuth={fail} setToast={setToast} onShowErrors={() => setTab("error")} />}
        {tab === "error" && <ErrorsView fixedDb={d.id} canSync={can.logsSync} onAuth={fail} setToast={setToast} />}
      </div>

      {menu && (
        <PopMenu at={menu} label={`Aksi ${d.name}`} onClose={() => setMenu(null)}>
          {can.sync && (
            <button type="button" className="mi" role="menuitem" disabled={!live || !!d.pending_approval} onClick={() => { setMenu(null); setDlg("resync"); }}>
              <Icon id="i-calendar" /><span className="tx">Sinkron ulang rentang tanggal…<small>Perlu persetujuan Super Admin lain</small></span>
            </button>
          )}
          {can.configure && (
            <button type="button" className="mi" role="menuitem" disabled={!isActive(d)} title={isActive(d) ? undefined : "Jadwal hanya bisa diatur untuk database aktif."} onClick={() => { setMenu(null); setDlg("schedule"); }}>
              <Icon id="i-clock" /><span className="tx">Ubah jadwal…</span>
            </button>
          )}
          {can.configure && (
            <>
              <hr />
              <button type="button" className="mi err-t" role="menuitem" disabled={!!d.pending_approval} onClick={() => { setMenu(null); setDlg("deactivate"); }}>
                <Icon id="i-x" /><span className="tx">Nonaktifkan integrasi…<small>Perlu persetujuan Super Admin lain</small></span>
              </button>
            </>
          )}
        </PopMenu>
      )}

      {dlg === "activate" && <ActivateDialog d={d} onClose={() => setDlg(null)} onAuth={fail} onDone={done} />}
      {dlg === "resync" && <ResyncDialog d={d} onClose={() => setDlg(null)} onAuth={fail} onDone={done} />}
      {dlg === "deactivate" && <DeactivateDialog d={d} onClose={() => setDlg(null)} onAuth={fail} onDone={done} />}
      {dlg === "schedule" && <ScheduleDialog d={d} current={d.sync_interval_minutes} onClose={() => setDlg(null)} onAuth={fail} onDone={done} />}
      {toastEl}
    </>
  );
}
