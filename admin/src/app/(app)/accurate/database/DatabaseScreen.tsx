"use client";

// A-02 Database Accurate. Semua nama dan jumlah database berasal dari backend (db-list Accurate); tidak ada
// nama perusahaan di kode. Aksi yang mengubah status database diajukan ke maker-checker (dokumen 19 §3).
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope } from "@/components/Shell";
import { isApiError, request } from "@/lib/client/api";
import {
  type Account, ACTION, BASE, type Db, type Detail, ENTITY, errText, fdate, fdt, fsince, ftm, num, PopMenu, RUN_STATUS, tm,
  ERR_TITLE, SUGGEST, type Toast, TRIGGER,
} from "../common";
import { ActivateDialog, DeactivateDialog, ResyncDialog } from "../dialogs";
import { SkeletonCard } from "@/components/ui";

export type Can = { connect: boolean; configure: boolean; sync: boolean; logs: boolean };

type Filter = "all" | "active" | "problem" | "new" | "off";
type Dialog = { kind: "activate" | "resync" | "deactivate"; db: Db };

// ---------- sel tabel ----------

function connCell(d: Db, accountOk: boolean): [string, string, string?] {
  if (d.discovery_status === "DISCOVERY_MISSING") return ["err", "Tidak ada di akun", "hilang dari daftar Accurate"];
  if (d.integration_status !== "ACTIVE") return d.connection_status === "CONNECTED" ? ["", "Terhubung"] : ["neu", "Belum dibuka"];
  if (!accountOk) return ["wait", "Menunggu koneksi akun"];
  switch (d.connection_status) {
    case "CONNECTED": return ["", "Terhubung"];
    case "SESSION_ERROR": return ["err", "Sesi gagal dibuka", d.failing_since ? `sejak ${fsince(d.failing_since)}` : undefined];
    case "LICENSE_EXPIRED": return ["err", "Lisensi habis"];
    default: return ["neu", "Belum dibuka"];
  }
}

function statusCell(d: Db): [string, string, string] {
  if (d.integration_status === "DEACTIVATED") return ["neu", "i-x", "Dinonaktifkan"];
  if (d.integration_status === "INACTIVE") return ["neu", "i-info", "Belum aktif"];
  return d.point_processing_status === "RUNNING" ? ["ok", "i-check", "Poin berjalan"] : ["wait", "i-hourglass", "Poin dijeda"];
}

const isActive = (d: Db) => d.integration_status === "ACTIVE";
const isNew = (d: Db) => d.integration_status === "INACTIVE" && d.discovery_status === "DISCOVERED";
const failing = (d: Db) => isActive(d) && (d.connection_status === "SESSION_ERROR" || d.connection_status === "LICENSE_EXPIRED" || !!d.failing_since);

const FILTERS: [Filter, string, (d: Db) => boolean][] = [
  ["all", "Semua", () => true],
  ["active", "Aktif", isActive],
  ["problem", "Bermasalah", (d) => d.display_status === "PROBLEM" || failing(d)],
  ["new", "Baru ditemukan", isNew],
  ["off", "Dinonaktifkan", (d) => d.integration_status === "DEACTIVATED"],
];

// ---------- layar ----------

export function DatabaseScreen({ can }: { can: Can }) {
  const router = useRouter();
  const scope = useScope();
  const [accounts, setAccounts] = useState<Account[] | null>(null);
  const [dbs, setDbs] = useState<Db[] | null>(null);
  const [loadErr, setLoadErr] = useState<string | null>(null);
  const [loadedAt, setLoadedAt] = useState<Date | null>(null);
  const [q, setQ] = useState("");
  const [filter, setFilter] = useState<Filter>("all");
  const [busy, setBusy] = useState<string | null>(null); // aksi halaman yang sedang berjalan
  const [queued, setQueued] = useState<Record<string, number>>({}); // database → waktu sinkron diminta
  const [menu, setMenu] = useState<{ db: Db; at: DOMRect } | null>(null);
  const [panel, setPanel] = useState<string | null>(null);
  const [dialog, setDialog] = useState<Dialog | null>(null);
  const [toast, setToast] = useState<Toast | null>(null);

  const fail = useCallback((e: unknown) => {
    if (isApiError(e) && e.status === 401) {
      router.replace("/masuk?berakhir=1");
      return true;
    }
    return false;
  }, [router]);

  const load = useCallback(async () => {
    try {
      const [a, d] = await Promise.all([
        request<{ data: Account[] }>("GET", `${BASE}/status`),
        request<{ data: Db[] }>("GET", `${BASE}/databases`),
      ]);
      setAccounts(a.data);
      setDbs(d.data);
      setLoadErr(null);
      setLoadedAt(new Date());
      return d.data;
    } catch (e) {
      if (!fail(e)) setLoadErr(errText(e));
      return null;
    }
  }, [fail]);

  // Hasil callback OAuth (?akun=...) ditampilkan di Koneksi akun (A-26), bukan di sini.
  useEffect(() => {
    void load();
  }, [load]);

  // Sinkron yang diminta: muat ulang tiap 5 detik sampai waktu sinkron database berubah (maks. 2 menit).
  useEffect(() => {
    const ids = Object.keys(queued);
    if (!ids.length) return;
    const t = setTimeout(async () => {
      const d = await load();
      setQueued((cur) => {
        const next: Record<string, number> = {};
        for (const [id, at] of Object.entries(cur)) {
          const row = d?.find((x) => x.id === id);
          const last = Math.max(Date.parse(row?.last_success_sync_at ?? "") || 0, Date.parse(row?.last_failed_sync_at ?? "") || 0);
          if (row && last < at && Date.now() - at < 120_000) next[id] = at;
        }
        return next;
      });
    }, 5000);
    return () => clearTimeout(t);
  }, [queued, load]);

  useEffect(() => {
    if (!toast) return;
    const t = setTimeout(() => setToast(null), 6000);
    return () => clearTimeout(t);
  }, [toast]);

  const account = accounts?.find((a) => a.connection_status === "CONNECTED") ?? accounts?.[0];
  const accountOk = account?.connection_status === "CONNECTED";
  const scoped = useMemo(() => (dbs ?? []).filter((d) => !scope || d.id === scope), [dbs, scope]);
  const rows = useMemo(() => {
    const f = FILTERS.find((x) => x[0] === filter)![2];
    const s = q.trim().toLowerCase();
    return scoped
      .filter((d) => f(d) && (!s || d.name.toLowerCase().includes(s) || String(d.accurate_db_id).includes(s)))
      .sort((a, b) => a.name.localeCompare(b.name, "id"));
  }, [scoped, filter, q]);
  const activeCount = scoped.filter(isActive).length;

  async function connect() {
    setBusy("connect");
    try {
      const r = await request<{ data: { authorize_url: string } }>("POST", `${BASE}/connect`);
      // Login dan izin dilakukan admin sendiri di halaman Accurate; aplikasi tidak pernah melihat kata sandinya.
      window.location.assign(r.data.authorize_url);
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
      setBusy(null);
    }
  }

  async function refreshList() {
    setBusy("refresh");
    try {
      const r = await request<{ data: { discovered: number; missing: number; unchanged: number } }>("POST", `${BASE}/databases/refresh`);
      const parts = [`${r.data.discovered} baru`, `${r.data.unchanged} tetap`];
      if (r.data.missing) parts.push(`${r.data.missing} tidak ada lagi di Accurate`);
      setToast({ text: `Daftar database dimuat ulang: ${parts.join(", ")}.` });
      await load();
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
    } finally {
      setBusy(null);
    }
  }

  async function syncAll() {
    setBusy("syncAll");
    try {
      const r = await request<{ data: { queued_databases: number; skipped: { company: { database_id: string }; reason: string }[] } }>(
        "POST", `${BASE}/databases/sync-all`);
      const now = Date.now();
      const skippedIds = new Set(r.data.skipped.map((s) => s.company.database_id));
      setQueued((cur) => {
        const next = { ...cur };
        for (const d of dbs ?? []) if (isActive(d) && !skippedIds.has(d.id)) next[d.id] = now;
        return next;
      });
      const running = r.data.skipped.filter((s) => s.reason === "ALREADY_RUNNING").length;
      const blocked = r.data.skipped.length - running;
      let text = r.data.queued_databases
        ? `Sinkron dimulai untuk ${r.data.queued_databases} database aktif. Setiap database berjalan sendiri.`
        : "Tidak ada database yang perlu dimulai.";
      if (running) text += ` ${running} sudah sedang berjalan.`;
      if (blocked) text += ` ${blocked} dilewati karena akun atau lisensinya bermasalah.`;
      setToast({ text });
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
    } finally {
      setBusy(null);
    }
  }

  // Tahap 2 aktivasi (A-02.7, I3b-3): menyalakan perhitungan poin setelah program dan produk program disetujui.
  async function startPoints(d: Db) {
    setBusy("points:" + d.id);
    try {
      await request("POST", `${BASE}/databases/${d.id}/points/start`, undefined, { "idempotency-key": crypto.randomUUID() });
      setToast({ text: `Perhitungan poin ${d.name} dinyalakan. Faktur yang menunggu dihitung di latar belakang.` });
      await load();
    } catch (e) {
      if (!fail(e)) setToast({ text: pointsErr(e), err: true });
    } finally {
      setBusy(null);
    }
  }

  async function syncOne(d: Db) {
    setBusy("sync:" + d.id);
    try {
      const r = await request<{ data: { queued_entities: string[] } }>("POST", `${BASE}/databases/${d.id}/sync`);
      if (r.data.queued_entities.length) {
        setQueued((cur) => ({ ...cur, [d.id]: Date.now() }));
        setToast({ text: `Sinkron ${d.name} dimulai.` });
      } else {
        setToast({ text: `Sinkron ${d.name} sedang berjalan.` });
      }
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
    } finally {
      setBusy(null);
    }
  }

  async function reloadSession(d: Db) {
    setBusy("session:" + d.id);
    try {
      const r = await request<{ data: Db }>("POST", `${BASE}/databases/${d.id}/session/reload`);
      setToast(r.data.connection_status === "CONNECTED"
        ? { text: `Sesi ${d.name} berhasil dibuka.` }
        : { text: `Accurate masih menolak membuka sesi ${d.name}. Lihat log untuk pesan lengkap.`, err: true });
      await load();
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
    } finally {
      setBusy(null);
    }
  }

  const submitted = (text: string) => {
    setDialog(null);
    setToast({ text });
    void load();
  };

  const pageActions = (
    <div className="a-acts">
      {can.configure && (
        <button type="button" className="a-btn sec" onClick={refreshList} disabled={!!busy || !accountOk}>
          <Icon id="i-refresh" />{busy === "refresh" ? "Memuat…" : "Muat ulang daftar"}
        </button>
      )}
      {can.sync && (
        <button type="button" className="a-btn pri" onClick={syncAll} disabled={!!busy || !accountOk || activeCount === 0}>
          <Icon id="i-refresh" />{busy === "syncAll" ? "Memulai…" : "Sinkron semua database aktif"}
        </button>
      )}
    </div>
  );

  const header = (withActions: boolean) => (
    <div className="a-pagehd mb16">
      <div className="t">
        <h1 className="a-h1">Database Accurate</h1>
        <p className="a-sm">Daftar diambil dari akun Accurate yang terhubung. Database baru muncul di sini dan tidak diproses sampai diaktifkan.</p>
      </div>
      {withActions && pageActions}
    </div>
  );

  const toastEl = toast && (
    <div className="a-toast-at">
      <div className="a-toast" role={toast.err ? "alert" : "status"}>
        <Icon id={toast.err ? "i-alert" : "i-check-circle"} />
        <span className="tx">{toast.text}</span>
        <button type="button" className="act" onClick={() => setToast(null)}>Tutup</button>
      </div>
    </div>
  );

  if (loadErr && !dbs) {
    return (
      <>
        {header(false)}
        <div className="a-card a-ph">
          <div className="a-empty">
            <Icon id="i-wifi-off" />
            <h3>Daftar database tidak bisa dimuat</h3>
            <p>{loadErr}</p>
            <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => void load()}><Icon id="i-refresh" />Coba lagi</button></div>
          </div>
        </div>
      </>
    );
  }

  if (!dbs || !accounts) {
    return (
      <>
        {header(false)}
        <SkeletonCard className="a-ph" lines={4} label="Memuat daftar database…" />
      </>
    );
  }

  // A-02.10: belum ada akun dan belum ada database.
  if (!account && dbs.length === 0) {
    return (
      <>
        {header(false)}
        <div className="a-card" style={{ display: "grid", placeItems: "center", minHeight: 420 }}>
          <div className="a-empty">
            <svg width="120" height="104" aria-hidden="true"><use href="#ill-server" /></svg>
            <h3>Belum ada database Accurate</h3>
            <p>Hubungkan akun Accurate dulu. Daftar database diambil otomatis dari akun tersebut, jadi nama dan jumlah perusahaan tidak perlu diisi di sini.</p>
            {can.connect ? (
              <div className="a-acts">
                <button type="button" className="a-btn pri" onClick={connect} disabled={!!busy}>
                  <Icon id="i-link" />{busy === "connect" ? "Membuka Accurate…" : "Hubungkan akun Accurate"}
                </button>
              </div>
            ) : (
              <p className="a-xs">Akun Accurate dihubungkan oleh Super Admin.</p>
            )}
          </div>
        </div>
        {toastEl}
      </>
    );
  }

  const sel = panel ?? dialog?.db.id ?? menu?.db.id;

  return (
    <>
      {header(true)}

      {accountOk ? (
        <div className="a-card b-acc">
          <span className="ico"><Icon id="i-link" /></span>
          <span className="t">
            Akun Accurate terhubung
            <small>
              {account!.user_email ?? "Akun integrasi"}
              {account!.last_connected_at && ` · terhubung sejak ${fdate(account!.last_connected_at)}`}
            </small>
            {account!.scopes.length > 0 && (
              <span className="b-scope" aria-label="Izin akses yang diberikan">
                {account!.scopes.map((s) => <span key={s}>{s}</span>)}
              </span>
            )}
          </span>
        </div>
      ) : (
        <div className="a-note err" style={{ marginBottom: 14, alignItems: "center" }}>
          <Icon id="i-wifi-off" />
          <span className="f1">
            <b>{account ? "Koneksi akun Accurate terputus." : "Belum ada akun Accurate yang terhubung."}</b>{" "}
            {account
              ? "Token tidak bisa diperbarui, jadi semua database berhenti sinkron. Super Admin perlu menghubungkan ulang akun; Anda akan masuk ke halaman login Accurate."
              : "Database di bawah tidak bisa disinkronkan sampai akun dihubungkan."}
          </span>
          {can.connect && (
            <button type="button" className="a-btn pri sm ml12" onClick={connect} disabled={!!busy}>
              <Icon id="i-link" />{busy === "connect" ? "Membuka Accurate…" : account ? "Hubungkan ulang akun" : "Hubungkan akun"}
            </button>
          )}
        </div>
      )}

      <div className="a-filters mb12">
        <label className="a-in" style={{ width: 260 }}>
          <Icon id="i-search" />
          <input type="search" placeholder="Cari nama atau Database ID" value={q} onChange={(e) => setQ(e.target.value)} aria-label="Cari database" />
        </label>
        {FILTERS.map(([k, label, f]) => (
          <button key={k} type="button" className={"a-fchip" + (filter === k ? " on" : "")} aria-pressed={filter === k} onClick={() => setFilter(k)}>
            {label} <span className="v">{scoped.filter(f).length}</span>
          </button>
        ))}
      </div>

      <div className="a-card">
        <div className="a-tbl-wrap">
          <table className="a-tbl b-tbl">
            <thead>
              <tr>
                <th>Database</th><th>Koneksi</th><th>Status</th><th>Sinkron terakhir</th>
                <th className="n">Customer</th><th className="n">Faktur</th><th><span className="sr-only">Aksi</span></th>
              </tr>
            </thead>
            <tbody>
              {rows.length === 0 && (
                <tr><td colSpan={7} className="ctr mu p24">Tidak ada database yang cocok.</td></tr>
              )}
              {rows.map((d) => {
                const [cc, ct, cs] = connCell(d, accountOk);
                const [sc, si, st] = statusCell(d);
                const run = queued[d.id];
                const off = !isActive(d);
                return (
                  <tr key={d.id} className={(off ? "off" : "") + (sel === d.id ? " sel" : "")} onClick={() => setPanel(d.id)}>
                    <td>
                      <b>{d.name}</b>
                      <span className="sub"><span className="a-mono">{d.accurate_db_id}</span></span>
                    </td>
                    <td>
                      <span className={"b-conn " + cc}>{ct}</span>
                      {cs && <span className="sub">{cs}</span>}
                    </td>
                    <td>
                      <span className={"a-st " + sc}><Icon id={si} />{st}</span>
                      {d.pending_approval && <span className="sub">{ACTION[d.pending_approval.action_type] ?? "Pengajuan"} menunggu persetujuan</span>}
                    </td>
                    <td>
                      {run ? (
                        <span className="b-run"><span className="sp" aria-hidden="true" />Mengantre</span>
                      ) : failing(d) && d.failing_since ? (
                        <>
                          <span className="nw err-t fw6">Gagal sejak {fsince(d.failing_since)}</span>
                          <span className="sub">{d.last_success_sync_at ? `berhasil terakhir ${fsince(d.last_success_sync_at)}` : "belum pernah berhasil"}</span>
                        </>
                      ) : (
                        <span className="nw">{fdt(d.last_success_sync_at)}</span>
                      )}
                    </td>
                    <td className="n">{d.integration_status === "INACTIVE" && !d.customer_count ? "—" : num.format(d.customer_count)}</td>
                    <td className="n">{d.integration_status === "INACTIVE" && !d.delivery_order_count ? "—" : num.format(d.delivery_order_count)}</td>
                    <td className="act" onClick={(e) => e.stopPropagation()}>
                      <RowActions d={d} can={can} accountOk={accountOk} busy={busy} running={!!run}
                        onSync={() => syncOne(d)} onError={() => setPanel(d.id)}
                        onActivate={() => setDialog({ kind: "activate", db: d })}
                        onMenu={(at) => setMenu(menu?.db.id === d.id ? null : { db: d, at })} />
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
        <div className="a-tbl-ft">
          <span>{scoped.length} database · daftar dari akun Accurate{loadedAt && `, dimuat ${tm.format(loadedAt)}`}</span>
          <span className="a-sp" />
          <span>Urut: nama</span>
        </div>
      </div>

      {menu && (
        <RowMenu d={menu.db} at={menu.at} can={can} accountOk={accountOk} onClose={() => setMenu(null)}
          onDetail={() => setPanel(menu.db.id)} onSync={() => syncOne(menu.db)} onSession={() => reloadSession(menu.db)}
          onResync={() => setDialog({ kind: "resync", db: menu.db })} onDeactivate={() => setDialog({ kind: "deactivate", db: menu.db })} />
      )}

      {panel && (
        <DetailPanel id={panel} version={loadedAt?.getTime() ?? 0} can={can} accountOk={accountOk} busy={busy} onClose={() => setPanel(null)} onAuth={fail}
          onSync={(d) => syncOne(d)} onSession={(d) => reloadSession(d)} onConnect={connect} onStart={(d) => startPoints(d)} />
      )}

      {dialog?.kind === "activate" && <ActivateDialog d={dialog.db} onClose={() => setDialog(null)} onAuth={fail} onDone={submitted} />}
      {dialog?.kind === "resync" && <ResyncDialog d={dialog.db} onClose={() => setDialog(null)} onAuth={fail} onDone={submitted} />}
      {dialog?.kind === "deactivate" && <DeactivateDialog d={dialog.db} onClose={() => setDialog(null)} onAuth={fail} onDone={submitted} />}

      {toastEl}
    </>
  );
}

// ---------- aksi baris ----------

function RowActions({ d, can, accountOk, busy, running, onSync, onError, onActivate, onMenu }: {
  d: Db; can: Can; accountOk: boolean; busy: string | null; running: boolean;
  onSync: () => void; onError: () => void; onActivate: () => void; onMenu: (at: DOMRect) => void;
}) {
  const more = (
    <button type="button" className="a-btn gho ico sm" aria-label={`Menu lain ${d.name}`} aria-haspopup="menu"
      onClick={(e) => onMenu((e.currentTarget as HTMLElement).getBoundingClientRect())}>
      <Icon id="i-more" />
    </button>
  );
  if (isNew(d)) {
    if (!can.configure) return null;
    if (d.pending_approval) return more; // keterangan "menunggu persetujuan" sudah ada di kolom Status
    return <button type="button" className="a-btn pri sm" disabled={!accountOk} title={accountOk ? undefined : "Akun Accurate terputus. Hubungkan ulang di Integrasi Accurate › Koneksi akun."} onClick={onActivate}>Aktifkan…</button>;
  }
  if (!isActive(d)) return more;
  if (!accountOk) {
    // A-02.5: akun terputus → semua sinkron pasti gagal, tombol dinonaktifkan.
    return <>{can.sync && <button type="button" className="a-btn sec sm" disabled title={"Akun Accurate terputus. Hubungkan ulang di Integrasi Accurate › Koneksi akun."}>Sinkron</button>}{more}</>;
  }
  if (failing(d)) {
    return <><button type="button" className="a-btn dan-o sm" onClick={onError}>Lihat error</button>{more}</>;
  }
  return (
    <>
      {can.sync && (
        <button type="button" className="a-btn sec sm" disabled={!accountOk || running || !!busy} onClick={onSync}>
          {busy === "sync:" + d.id ? "Memulai…" : "Sinkron"}
        </button>
      )}
      {more}
    </>
  );
}

function RowMenu({ d, at, can, accountOk, onClose, onDetail, onSync, onSession, onResync, onDeactivate }: {
  d: Db; at: DOMRect; can: Can; accountOk: boolean; onClose: () => void; onDetail: () => void; onSync: () => void;
  onSession: () => void; onResync: () => void; onDeactivate: () => void;
}) {
  const act = (fn: () => void) => () => {
    onClose();
    fn();
  };
  const active = isActive(d);
  const live = active && accountOk;
  // F-9 (dokumen 47): alasan aksi nonaktif.
  const why = live ? undefined : !accountOk ? "Akun Accurate terputus. Hubungkan ulang di Integrasi Accurate › Koneksi akun." : "Database belum aktif.";
  return (
    <PopMenu at={at} label={`Aksi ${d.name}`} onClose={onClose}>
      <button type="button" className="mi" role="menuitem" onClick={act(onDetail)}><Icon id="i-doc" /><span className="tx">Lihat ringkasan</span></button>
      <Link className="mi" role="menuitem" href={`/accurate/database/${d.id}`} onClick={onClose}><Icon id="i-server" /><span className="tx">Buka halaman detail<small>Jadwal, cursor, log, dan error</small></span></Link>
      {can.sync && active && (
        <>
          <button type="button" className="mi" role="menuitem" disabled={!live} title={why} onClick={act(onSync)}><Icon id="i-refresh" /><span className="tx">Sinkron sekarang</span></button>
          <button type="button" className="mi" role="menuitem" disabled={!live} title={why} onClick={act(onSession)}>
            <Icon id="i-link" /><span className="tx">Muat ulang sesi<small>Membuka ulang sesi database di Accurate</small></span>
          </button>
        </>
      )}
      {can.logs && (
        <Link className="mi" role="menuitem" href={`/accurate/log-sinkron?database_id=${d.id}`} onClick={onClose}><Icon id="i-history" /><span className="tx">Lihat log sinkron</span></Link>
      )}
      {active && (can.sync || can.configure) && <hr />}
      {can.sync && active && (
        <button type="button" className="mi" role="menuitem" disabled={!live || !!d.pending_approval} onClick={act(onResync)}>
          <Icon id="i-calendar" /><span className="tx">Sinkron ulang rentang tanggal…<small>Perlu persetujuan Super Admin lain</small></span>
        </button>
      )}
      {can.configure && active && (
        <button type="button" className="mi err-t" role="menuitem" disabled={!!d.pending_approval} onClick={act(onDeactivate)}>
          <Icon id="i-x" /><span className="tx">Nonaktifkan integrasi…<small>Perlu persetujuan Super Admin lain</small></span>
        </button>
      )}
    </PopMenu>
  );
}

// ---------- panel detail ----------

function DetailPanel({ id, version, can, accountOk, busy, onClose, onAuth, onSync, onSession, onConnect, onStart }: {
  id: string; version: number; can: Can; accountOk: boolean; busy: string | null; onClose: () => void; onAuth: (e: unknown) => boolean;
  onSync: (d: Db) => void; onSession: (d: Db) => void; onConnect: () => void; onStart: (d: Db) => void;
}) {
  const [d, setD] = useState<Detail | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  useEffect(() => setD(null), [id]);

  useEffect(() => {
    let live = true;
    setErr(null);
    request<{ data: Detail }>("GET", `${BASE}/databases/${id}`)
      .then((r) => live && setD(r.data))
      .catch((e) => live && !onAuth(e) && setErr(errText(e)));
    return () => { live = false; };
  }, [id, version, busy, onAuth]); // dimuat ulang bersama daftar dan setelah aksi selesai

  useEffect(() => {
    closeRef.current?.focus();
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [onClose]);

  const st = d ? statusCell(d) : null;
  const le = d?.last_error;
  const paused = d && isActive(d) && d.point_processing_status === "PAUSED";
  const rd = d?.points_readiness ?? null;
  // Panel persiapan hanya untuk jeda karena belum diaktifkan; jeda lain (mis. dijeda admin) tidak dinyalakan dari sini.
  const preparing = !!(paused && rd?.startable);
  const synced = (e: string) => !!d?.cursors.find((c) => c.entity === e)?.watermark;

  let primary: React.ReactNode = null;
  if (d && isActive(d)) {
    if (le?.suggested_action === "RECONNECT_ACCOUNT" || !accountOk) {
      if (can.connect) primary = <button type="button" className="a-btn pri" onClick={onConnect}><Icon id="i-link" />Hubungkan ulang akun</button>;
    } else if (le?.suggested_action === "RELOAD_SESSION" || le?.suggested_action === "RENEW_LICENSE") {
      if (can.sync) primary = <button type="button" className="a-btn pri" disabled={!!busy} onClick={() => onSession(d)}><Icon id="i-refresh" />{busy === "session:" + d.id ? "Membuka sesi…" : "Muat ulang sesi"}</button>;
    } else if (can.sync) {
      primary = <button type="button" className="a-btn pri" disabled={!!busy} onClick={() => onSync(d)}><Icon id="i-refresh" />Sinkron sekarang</button>;
    }
  }

  return (
    <>
      <div className="a-dim" onClick={onClose} aria-hidden="true" />
      <aside className="a-panel a-drawer" role="dialog" aria-modal="false" aria-label={d ? `Detail ${d.name}` : "Detail database"}>
        <div className="hd">
          <h2 className="a-h3">{d?.name ?? "Memuat…"}</h2>
          {st && <span className={"a-st " + (le ? "err" : st[0])}><Icon id={le ? "i-x" : st[1]} />{le ? "Bermasalah" : st[2]}</span>}
          <button ref={closeRef} type="button" className="a-btn gho ico sm" aria-label="Tutup panel" onClick={onClose}><Icon id="i-x" /></button>
        </div>
        <div className="bd">
          {err && <div className="a-note err"><Icon id="i-alert" /><span>{err}</span></div>}
          {!d && !err && <SkeletonCard card={false} lines={4} label="Memuat detail…" />}
          {d && (
            <>
              {le && (
                <div className="a-note err">
                  <Icon id="i-wifi-off" />
                  <span><b>{ERR_TITLE[le.code] ?? "Sinkron terakhir gagal."}</b> Tercatat {fdt(le.at)}.{le.code !== "SETTING_REQUIRED" && " Pesan lengkap dari Accurate ada di log sinkron."}</span>
                </div>
              )}

              {preparing && !le && rd && (
                <div className="a-sec">
                  <span className="a-xs">Persiapan perhitungan poin</span>
                  <ul className="b-steps">
                    {rd.steps.map((st) => {
                      const t = READY_STEP[st.code];
                      return (
                        <li key={st.code}><Mk ok={st.done} />
                          <span><b>{t?.[0] ?? st.code}</b><small>{st.done ? t?.[1] : t?.[2]}</small>
                            {!st.done && st.code === "ELIGIBLE_PRODUCTS" && <Link className="a-btn sec sm" href={`/poin/produk-program?database_id=${d.id}`}>Pilih produk program</Link>}
                            {!st.done && st.code === "PROGRAM_ACTIVE" && <Link className="a-btn sec sm" href="/poin/pengaturan">Pengaturan poin</Link>}
                          </span></li>
                      );
                    })}
                  </ul>
                  {rd.unevaluated_delivery_orders > 0 && (
                    <p className="a-sm mt8 fs13">
                      {num.format(rd.unevaluated_delivery_orders)} faktur yang sudah masuk menunggu dihitung. Semuanya dihitung sekali saat perhitungan poin dinyalakan.
                    </p>
                  )}
                </div>
              )}

              <div className="a-sec">
                <dl className="a-kv">
                  <dt>Database ID</dt><dd><span className="a-mono">{d.accurate_db_id}</span></dd>
                  {le && <><dt>Kode status</dt><dd><span className="a-mono">{le.code}</span></dd></>}
                  <dt>Berhasil terakhir</dt><dd>{d.last_success_sync_at ? fdt(d.last_success_sync_at) : "Belum pernah"}</dd>
                  {d.sync_interval_minutes && <><dt>Jadwal sinkron</dt><dd>Setiap {d.sync_interval_minutes} menit</dd></>}
                  {d.backfill_from_date && <><dt>Dokumen sejak</dt><dd>{fdate(d.backfill_from_date)}</dd></>}
                  {d.license_end && <><dt>Lisensi sampai</dt><dd>{fdate(d.license_end)}</dd></>}
                  <dt>Customer</dt><dd>{num.format(d.customer_count)}</dd>
                  <dt>Faktur</dt><dd>{num.format(d.delivery_order_count)}</dd>
                  {d.pending_points > 0 && <><dt>Poin tertunda</dt><dd>{num.format(d.pending_points)}</dd></>}
                </dl>
              </div>

              {d.pending_approval && (
                <div className="a-note info">
                  <Icon id="i-shield" />
                  <span>{ACTION[d.pending_approval.action_type] ?? "Pengajuan"} diajukan {d.pending_approval.maker.name}, {fdt(d.pending_approval.created_at)}. Menunggu persetujuan Super Admin lain.</span>
                </div>
              )}

              {le && isActive(d) && (
                <div className="a-sec">
                  <span className="a-xs">Dampak</span>
                  <ul className="b-imp">
                    <li><Icon id="i-receipt" /><span>Dokumen baru dari database ini belum masuk. Tidak ada yang hilang: sinkron melanjutkan dari titik terakhir saat pulih.</span></li>
                    <li><Icon id="i-server" /><span>Database lain tetap berjalan normal.</span></li>
                  </ul>
                </div>
              )}

              {d.cursors.some((c) => c.watermark) && (
                <div className="a-sec">
                  <span className="a-xs">Data terakhir per jenis</span>
                  <dl className="a-kv">
                    {d.cursors.map((c) => <Fragment2 key={c.entity} k={ENTITY[c.entity] ?? c.entity} v={fdt(c.watermark)} />)}
                  </dl>
                </div>
              )}

              {d.recent_runs.length > 0 && (
                <div className="a-sec">
                  <span className="a-xs">Riwayat sinkron</span>
                  <ul className="a-tl">
                    {d.recent_runs.map((r) => (
                      <li key={r.id} className={RUN_STATUS[r.status][0]}>
                        {ENTITY[r.entity] ?? r.entity} · {RUN_STATUS[r.status][1]}
                        <small>
                          {r.started_at ? ftm(r.started_at) : "—"} · {TRIGGER[r.trigger_type] ?? r.trigger_type} · {num.format(r.fetched_count)} diambil
                          {r.failed_count > 0 && `, ${num.format(r.failed_count)} gagal`}
                        </small>
                      </li>
                    ))}
                  </ul>
                </div>
              )}

              {le && SUGGEST[le.suggested_action] && (
                <div className="a-sec">
                  <span className="a-xs">Yang bisa dicoba</span>
                  <ol className="b-dlg-list">{SUGGEST[le.suggested_action].map((s) => <li key={s}>{s}</li>)}</ol>
                </div>
              )}
            </>
          )}
        </div>
        {d && (
          <div className={preparing && !le && can.configure ? "ft q-ft" : "ft"} style={preparing && !le && can.configure ? { gap: 6 } : undefined}>
            {preparing && !le && can.configure && rd ? (
              <>
                <button type="button" className="a-btn pri b-block" disabled={!rd.ready || !!busy} onClick={() => onStart(d)}>
                  {busy === "points:" + d.id ? "Menyalakan…" : "Aktifkan perhitungan poin"}
                </button>
                <span className="a-xs ctr">
                  {rd.ready ? "Tanpa persetujuan kedua: program dan produk program sudah disetujui" : `Lengkapi ${rd.steps.filter((x) => !x.done).length} langkah lagi`}
                </span>
              </>
            ) : (
              <>
                <Link className="a-btn sec" href={`/accurate/database/${d.id}`}>Buka detail</Link>
                {primary}
              </>
            )}
          </div>
        )}
      </aside>
    </>
  );
}

// Langkah kesiapan dari backend (points_readiness, dokumen 32): [judul, teks selesai, teks belum].
const READY_STEP: Record<string, [string, string, string]> = {
  SYNC_ACTIVE: ["Sinkron aktif", "Database ini sudah disinkronkan dari Accurate", "Integrasi database ini belum aktif"],
  MASTER_DATA: ["Item tersinkron", "Item Accurate database ini sudah masuk", "Menunggu sinkron item pertama selesai"],
  PROGRAM_ACTIVE: ["Program berlaku", "Ada program poin yang sudah disetujui berlaku", "Belum ada program yang berlaku"],
  ELIGIBLE_PRODUCTS: ["Produk program disetujui", "Produk program database ini sudah disetujui", "Belum ada produk program yang disetujui untuk database ini"],
};

function pointsErr(e: unknown): string {
  if (isApiError(e)) {
    if (e.code === "NOT_READY") return "Database ini belum siap menghitung poin. Lengkapi langkah persiapan dulu.";
    if (e.code === "STATE_CONFLICT") return "Perhitungan poin database ini sudah tidak menunggu aktivasi. Muat ulang untuk melihat statusnya.";
  }
  return errText(e);
}

function Fragment2({ k, v }: { k: string; v: string }) {
  return <><dt>{k}</dt><dd>{v}</dd></>;
}

function Mk({ ok }: { ok?: boolean }) {
  return (
    <span className={"v-mk " + (ok ? "ok" : "err")} role="img" aria-label={ok ? "Selesai" : "Belum"}>
      <Icon id={ok ? "i-check" : "i-x"} />
    </span>
  );
}
