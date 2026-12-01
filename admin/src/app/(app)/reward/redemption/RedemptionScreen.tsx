"use client";

// A-05 Redemption: antrean penukaran per tab status (hi-fi dokumen 12). Poin sudah dipotong saat member mengajukan;
// menolak mengembalikan poin lewat REDEMPTION_REVERSAL. Diajukan diurutkan terlama dulu (RX-1). Setujui massal tidak
// mengikutkan baris berpenanda risiko (RX-2, RX-6); setelah setujui atau tolak, panel membuka item berikutnya (RX-3).
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { isApiError, request } from "@/lib/client/api";
import { EmptyCard, fdt, fdty, FilterSelect, ftm, type Option, type Toast, useAuthFail, useToast } from "../../accurate/common";
import { CATEGORY, fpts, fsigned } from "../../transaksi/common";
import {
  fphone, HISTORY, type ListPage, notifyRedemptions, RDM_BASE, rdmErr, type Redemption, type RedemptionDetail,
  type RedemptionStatus, RISK, STATUS,
} from "./common";
import { RejectDialog, ShipDialog } from "./dialogs";

const PAGE_SIZE = 50;
type Tab = "REQUESTED" | "APPROVED" | "PROCESSING" | "SHIPPED" | "COMPLETED" | "FINAL";
const TABS: [Tab, string, boolean][] = [
  ["REQUESTED", "Diajukan", true], ["APPROVED", "Disetujui", true], ["PROCESSING", "Diproses", true],
  ["SHIPPED", "Dikirim", true], ["COMPLETED", "Selesai", false], ["FINAL", "Ditolak / Dibatalkan", false],
];
const FINAL: Option<"REJECTED" | "CANCELLED">[] = [["REJECTED", "Ditolak"], ["CANCELLED", "Dibatalkan"]];
const FOOT: Record<RedemptionStatus, string> = {
  REQUESTED: "diajukan", APPROVED: "disetujui", PROCESSING: "diproses", SHIPPED: "dikirim", COMPLETED: "selesai",
  REJECTED: "ditolak", CANCELLED: "dibatalkan",
};

export function RedemptionScreen({ canApprove, canFulfil }: { canApprove: boolean; canFulfil: boolean }) {
  const fail = useAuthFail();
  const [toastEl, setToast] = useToast();
  const [tab, setTab] = useState<Tab>("REQUESTED");
  const [final, setFinal] = useState<"REJECTED" | "CANCELLED">("REJECTED");
  const [typed, setTyped] = useState("");
  const [q, setQ] = useState("");
  const [risky, setRisky] = useState(false);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [data, setData] = useState<ListPage | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [sel, setSel] = useState<string | null>(null);
  const [checked, setChecked] = useState<string[]>([]);
  const [after, setAfter] = useState<number | null>(null); // posisi baris yang baru diputuskan (RX-3)
  const [bulkBusy, setBulkBusy] = useState(false);

  const status: RedemptionStatus = tab === "FINAL" ? final : tab;
  useEffect(() => {
    const t = setTimeout(() => setQ(typed.trim()), 300);
    return () => clearTimeout(t);
  }, [typed]);
  useEffect(() => { setPage(1); setChecked([]); }, [status, q, risky]);

  useEffect(() => {
    let live = true;
    const u = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE), status });
    if (q) u.set("q", q);
    if (risky && status === "REQUESTED") u.set("has_risk", "true");
    setError(null);
    request<ListPage>("GET", `${RDM_BASE}?${u}`)
      .then((r) => { if (live) setData(r); })
      .catch((e) => { if (live && !fail(e)) setError(rdmErr(e)); });
    return () => { live = false; };
  }, [status, q, risky, page, reload, fail]);

  const rows = useMemo(() => (data?.data ?? []), [data]);
  // Pilihan bertahan bila barisnya masih ada; setelah keputusan pindah ke baris pada posisi yang sama (RX-3).
  useEffect(() => {
    if (!rows.length) { setSel(null); return; }
    setSel((s) => {
      if (after != null) return rows[Math.min(after, rows.length - 1)].id;
      return s && rows.some((r) => r.id === s) ? s : s === "" ? "" : rows[0].id;
    });
    setAfter(null);
    setChecked((c) => c.filter((id) => rows.some((r) => r.id === id)));
    // after dibaca sekali setelah muat ulang
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [rows]);

  const refresh = useCallback((decidedId?: string) => {
    if (decidedId) {
      const i = rows.findIndex((r) => r.id === decidedId);
      if (i >= 0) setAfter(i);
    }
    notifyRedemptions();
    setReload((n) => n + 1);
  }, [rows]);

  const counts = data?.meta.counts_by_status;
  const cur = checked.length ? null : rows.find((r) => r.id === sel) ?? null;
  const bulk = tab === "REQUESTED" && canApprove;
  const checkedRows = rows.filter((r) => checked.includes(r.id));
  const safe = checkedRows.filter((r) => r.risk_flags.length === 0);
  const riskyChecked = checkedRows.filter((r) => r.risk_flags.length > 0);
  const lastCol = tab === "REQUESTED" ? "Catatan" : tab === "FINAL" ? "Status" : null;
  const allOn = bulk && rows.length > 0 && rows.every((r) => checked.includes(r.id));

  async function approveBatch() {
    setBulkBusy(true);
    try {
      const r = await request<{ data: { approved: string[]; skipped: { redemption_id: string; reason: string }[] } }>(
        "POST", `${RDM_BASE}/approve-batch`, { redemption_ids: safe.map((x) => x.id) });
      const changed = r.data.skipped.filter((s) => s.reason !== "HAS_RISK").length;
      setToast({
        text: `${fpts(r.data.approved.length)} redemption disetujui. Member mendapat notifikasi.` +
          (changed ? ` ${fpts(changed)} sudah diproses admin lain.` : ""),
      });
      setChecked(riskyChecked.map((x) => x.id));
      refresh();
    } catch (e) {
      if (!fail(e)) setToast({ text: rdmErr(e), err: true });
    } finally {
      setBulkBusy(false);
    }
  }

  const riskyNote = riskyChecked.length === 0 ? null
    : safe.length === 0 && riskyChecked.length === 1 ? `${riskyChecked[0].redemption_number} punya catatan risiko dan perlu diperiksa sendiri`
      : `${riskyChecked.length} baris dengan catatan risiko (${riskyChecked.map((x) => x.redemption_number).join(", ")}) tidak ikut disetujui`;

  const filtered = !!q || risky;
  const left = (
    <>
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Redemption</h1>
          <p className="a-sm">Penukaran reward dari member. Poin sudah dipotong saat diajukan.</p>
        </div>
      </div>
      <div className="a-tabs" role="tablist" aria-label="Status redemption">
        {TABS.map(([v, t, showCount]) => {
          const n = showCount && counts ? counts[v] : null;
          return (
            <button key={v} type="button" role="tab" aria-selected={tab === v} onClick={() => { setTab(v); setSel(null); }}>
              {t}{n != null && <span className="n">{fpts(n)}</span>}
            </button>
          );
        })}
      </div>
      <div className="a-filters" style={{ marginBottom: 12 }}>
        <label className="a-in m-q" style={{ width: 260 }}>
          <Icon id="i-search" />
          <span className="sr-only">Cari no. penukaran, member, atau reward</span>
          <input type="search" value={typed} maxLength={100} placeholder="Cari no., member, atau reward"
            onChange={(e) => setTyped(e.target.value)} onKeyDown={(e) => e.key === "Escape" && setTyped("")} />
          {typed && <button type="button" className="a-btn gho ico sm" aria-label="Hapus pencarian" onClick={() => setTyped("")}><Icon id="i-x" /></button>}
        </label>
        {tab === "REQUESTED" && (
          <button type="button" className={"a-fchip" + (risky ? " on" : "")} aria-pressed={risky} onClick={() => setRisky(!risky)}>
            <Icon id="i-flame" />Ada catatan risiko
          </button>
        )}
        {tab === "FINAL" && <FilterSelect label="Status" value={final} options={FINAL} onChange={(v) => { setFinal(v); setSel(null); }} />}
      </div>
      {error ? (
        <EmptyCard icon="i-alert" title="Antrean tidak bisa dimuat" text={error}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => setReload((n) => n + 1)}>Coba lagi</button></div>
        </EmptyCard>
      ) : data && rows.length === 0 ? (
        <div className="a-card m-tblcard" style={{ display: "grid", placeItems: "center" }}>
          <div className="a-empty">
            <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-gift" /></svg>
            {filtered ? (
              <><h3>Tidak ada redemption dengan filter ini</h3><p>Ubah pencarian atau filter untuk melihat redemption lain.</p></>
            ) : tab === "REQUESTED" ? (
              <>
                <h3>Tidak ada redemption yang menunggu</h3>
                <p>Penukaran baru dari member akan muncul di sini dan di badge menu Redemption.</p>
                {!!counts?.APPROVED && (
                  <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => setTab("APPROVED")}>Lihat yang disetujui ({fpts(counts.APPROVED)})</button></div>
                )}
              </>
            ) : (
              <><h3>Belum ada redemption {FOOT[status]}</h3><p>Redemption pindah ke tab ini setelah statusnya berubah.</p></>
            )}
          </div>
        </div>
      ) : (
        <div className="a-card m-tblcard">
          {checked.length > 0 && (
            <div className="a-bulk">
              <span className="nw">{fpts(checked.length)} dipilih</span>
              {riskyNote && <span className="note">{riskyNote}</span>}
              <span className="a-sp" />
              <button type="button" className="a-btn sec sm" onClick={() => setChecked([])}>Batal pilih</button>
              {safe.length === 0 && riskyChecked.length > 0 ? (
                <button type="button" className="a-btn pri sm" onClick={() => { setSel(riskyChecked[0].id); setChecked([]); }}>
                  Buka {riskyChecked[0].redemption_number}
                </button>
              ) : (
                <button type="button" className="a-btn pri sm" disabled={bulkBusy || safe.length === 0} onClick={approveBatch}>
                  {bulkBusy ? "Menyetujui…" : `Setujui ${fpts(safe.length)} redemption`}
                </button>
              )}
            </div>
          )}
          <div className="a-tbl-wrap" style={checked.length ? { borderRadius: 0 } : undefined}>
            <table className="a-tbl c-tbl m-tbl">
              <thead>
                <tr>
                  {bulk && (
                    <th className="cb">
                      <input type="checkbox" className="p-cbx" aria-label="Pilih semua yang tampil" checked={allOn}
                        ref={(el) => { if (el) el.indeterminate = checked.length > 0 && !allOn; }}
                        onChange={() => setChecked(allOn ? [] : rows.map((r) => r.id))} />
                    </th>
                  )}
                  <th>No. penukaran</th><th>Member</th><th>Reward</th><th className="n">Poin</th>{lastCol && <th>{lastCol}</th>}
                </tr>
              </thead>
              <tbody>
                {!data && <tr className="m-loading"><td colSpan={6}>Memuat antrean…</td></tr>}
                {rows.map((r) => {
                  const on = r.id === cur?.id;
                  const ck = checked.includes(r.id);
                  return (
                    <tr key={r.id} className={on ? "sel" : undefined} aria-selected={on} tabIndex={0}
                      onClick={() => { setChecked([]); setSel(r.id); }} onKeyDown={(e) => e.key === "Enter" && (setChecked([]), setSel(r.id))}>
                      {bulk && (
                        <td className="cb">
                          <input type="checkbox" className="p-cbx" checked={ck} aria-label={`Pilih ${r.redemption_number}`}
                            onClick={(e) => e.stopPropagation()}
                            onChange={() => setChecked(ck ? checked.filter((x) => x !== r.id) : [...checked, r.id])} />
                        </td>
                      )}
                      <td><span className="a-mono">{r.redemption_number}</span><span className="sub">{fdt(r.requested_at)}</span></td>
                      <td><b>{r.member.name}</b><span className="sub">{CATEGORY[r.member.category] ?? r.member.category}</span></td>
                      <td>{r.reward_name}</td>
                      <td className="n"><b>{fpts(r.points_used)}</b></td>
                      {lastCol === "Catatan" && (
                        <td>{r.risk_flags.map((f) => <span key={f} className="a-risk" style={{ marginRight: 4 }}><Icon id={RISK[f][0]} />{RISK[f][1]}</span>)}</td>
                      )}
                      {lastCol === "Status" && <td><span className={`a-st ${STATUS[r.status][0]}`}><Icon id={STATUS[r.status][1]} />{STATUS[r.status][2]}</span></td>}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <div className="a-tbl-ft">
            <span>{data ? `${fpts(data.meta.total)} redemption ${FOOT[status]}${checked.length ? ` · ${fpts(checked.length)} dipilih` : ""}` : "Memuat…"}</span>
            <span className="a-sp" />
            <span>{status === "REQUESTED" ? "Urut: terlama dulu" : "Urut: terbaru diajukan dulu"}</span>
            {data && data.meta.total > data.meta.page_size && (
              <div className="a-pg">
                <button type="button" disabled={page <= 1} aria-label="Halaman sebelumnya" onClick={() => setPage(page - 1)}><Icon id="i-chev-l" /></button>
                <button type="button" disabled={page * data.meta.page_size >= data.meta.total} aria-label="Halaman berikutnya" onClick={() => setPage(page + 1)}><Icon id="i-chev-r" /></button>
              </div>
            )}
          </div>
        </div>
      )}
      {toastEl}
    </>
  );

  if (!cur) return <div className="m-page">{left}</div>;
  return (
    <div className="m-split">
      <div className="m-left">{left}</div>
      <DetailPanel key={cur.id} item={cur} canApprove={canApprove} canFulfil={canFulfil} onAuth={fail} setToast={setToast}
        onDecided={(id) => refresh(id)} onChanged={() => refresh()} onClose={() => setSel("")} />
    </div>
  );
}

// ---------- panel detail ----------

type Conflict = { status: RedemptionStatus; by: string | null; at: string | null };

function DetailPanel({ item, canApprove, canFulfil, onAuth, setToast, onDecided, onChanged, onClose }: {
  item: Redemption; canApprove: boolean; canFulfil: boolean; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void;
  onDecided: (id: string) => void; onChanged: () => void; onClose: () => void;
}) {
  const [d, setD] = useState<RedemptionDetail | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [dialog, setDialog] = useState<"reject" | "ship" | null>(null);
  const [conflict, setConflict] = useState<Conflict | null>(null);

  useEffect(() => {
    let live = true;
    request<{ data: RedemptionDetail }>("GET", `${RDM_BASE}/${item.id}`)
      .then((r) => { if (live) setD(r.data); })
      .catch((e) => { if (live && !onAuth(e)) setErr(rdmErr(e)); });
    return () => { live = false; };
  }, [item.id, onAuth]);

  const caught = (e: unknown) => {
    if (onAuth(e)) return;
    if (isApiError(e) && e.code === "STATE_CONFLICT" && e.details?.status) {
      setConflict({ status: e.details.status as RedemptionStatus, by: (e.details.changed_by as string) ?? null, at: (e.details.changed_at as string) ?? null });
      return;
    }
    setToast({ text: rdmErr(e), err: true });
  };

  async function act(path: "approve" | "process" | "complete") {
    if (!d) return;
    setBusy(true);
    try {
      const r = await request<{ data: RedemptionDetail }>("POST", `${RDM_BASE}/${d.id}/${path}`);
      setD(r.data);
      if (path === "approve") {
        setToast({ text: `${d.redemption_number} disetujui. Member mendapat notifikasi.` });
        onDecided(d.id);
      } else {
        setToast({ text: path === "process" ? `${d.redemption_number} mulai diproses. Member mendapat notifikasi.` : `${d.redemption_number} selesai.` });
        onChanged();
      }
    } catch (e) {
      caught(e);
    } finally {
      setBusy(false);
    }
  }

  const head = (chip: RedemptionStatus) => (
    <div className="hd">
      <h2 className="a-h3 a-mono" style={{ fontSize: 15, fontWeight: 600 }}>{item.redemption_number}</h2>
      <span className={`a-st ${STATUS[chip][0]}`}><Icon id={STATUS[chip][1]} />{STATUS[chip][2]}</span>
      <button type="button" className="a-btn gho ico sm" aria-label="Tutup panel" onClick={onClose}><Icon id="i-x" /></button>
    </div>
  );
  if (!d) {
    return (
      <aside className="a-panel" aria-label={`Detail ${item.redemption_number}`}>
        {head(item.status)}
        <div className="bd">{err ? <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{err}</span></div> : <p className="a-sm">Memuat…</p>}</div>
      </aside>
    );
  }

  const st = conflict?.status ?? d.status;
  const open = !conflict;
  const refunded = d.status === "REJECTED" || d.status === "CANCELLED";
  const ended = d.history.find((h) => h.to_status === d.status);
  const lowStock = d.risk_flags.includes("LOW_STOCK");
  const canReject = open && canApprove && (d.status === "REQUESTED" || d.status === "APPROVED");
  let foot: React.ReactNode = null;
  if (conflict) {
    foot = <button type="button" className="a-btn pri" style={{ flex: 1 }} onClick={onChanged}><Icon id="i-refresh" />Muat ulang antrean</button>;
  } else if (d.status === "REQUESTED" && canApprove) {
    foot = <>
      <button type="button" className="a-btn dan-o" disabled={busy} onClick={() => setDialog("reject")}>Tolak…</button>
      <button type="button" className="a-btn pri" disabled={busy} onClick={() => act("approve")}>{busy ? "Menyimpan…" : "Setujui"}</button>
    </>;
  } else if (d.status === "APPROVED" && (canApprove || canFulfil)) {
    foot = <>
      {canReject && <button type="button" className="a-btn dan-o" disabled={busy} onClick={() => setDialog("reject")}>Tolak…</button>}
      {canFulfil && <button type="button" className="a-btn pri" disabled={busy} onClick={() => act("process")}>{busy ? "Menyimpan…" : "Mulai proses"}</button>}
    </>;
  } else if (d.status === "PROCESSING" && canFulfil) {
    foot = <button type="button" className="a-btn pri" style={{ flex: 1 }} onClick={() => setDialog("ship")}><Icon id="i-truck" />Tandai dikirim…</button>;
  } else if (d.status === "SHIPPED" && canFulfil) {
    foot = <button type="button" className="a-btn pri" style={{ flex: 1 }} disabled={busy} onClick={() => act("complete")}><Icon id="i-check" />{busy ? "Menyimpan…" : "Tandai selesai"}</button>;
  }

  return (
    <aside className="a-panel" aria-label={`Detail ${d.redemption_number}`}>
      {head(st)}
      <div className="bd">
        {conflict && (
          <div className="a-note err" role="alert"><Icon id="i-alert" /><span>
            <b>Sudah {HISTORY[conflict.status].toLowerCase()}{conflict.by ? ` oleh ${conflict.by}` : ""}</b>{conflict.at ? ` pukul ${ftm(conflict.at)}` : ""}.
            {" "}Data di layar Anda belum terbaru, jadi tindakan Anda tidak disimpan.
          </span></div>
        )}
        {open && d.status === "REJECTED" && d.rejected_reason_label && (
          <div className="a-reason"><b>Alasan penolakan (terlihat oleh member)</b>{d.rejected_reason_label}</div>
        )}
        {open && <RiskNotes d={d} />}
        <div style={{ display: "flex", gap: 12, alignItems: "center", marginTop: conflict || d.risk_flags.length || d.rejected_reason_label ? 16 : 0 }}>
          <span className="a-thumb"><Icon id="i-gift" /></span>
          <span style={{ flex: 1, minWidth: 0 }}>
            <b style={{ display: "block", font: "600 14px/20px Inter" }}>{d.reward_name}</b>
            <span className="a-sm">
              {d.status === "REJECTED" && d.rejected_restock === false ? "stok tidak dikembalikan" : `stok ${fpts(d.reward_stock)}`}
              {lowStock && " · menipis"}
            </span>
          </span>
          <span style={{ textAlign: "right" }}><b className="a-pnum" style={{ display: "block" }}>{fpts(d.points_used)}</b><span className="a-xs">poin</span></span>
        </div>
        <Sec t="Member">
          <dl className="a-kv">
            <dt>Member</dt><dd><b>{d.member.name}</b></dd>
            <dt>Kategori</dt><dd>{CATEGORY[d.member.category] ?? d.member.category}</dd>
            <dt>Saldo member</dt><dd><b>{fpts(d.member_available_points)}</b> siap ditukar
              <span className="a-xs" style={{ display: "block", fontWeight: 400 }}>{refunded ? "setelah poin dikembalikan" : "sudah dikurangi penukaran ini"}</span></dd>
            <dt>Koreksi tertunda</dt><dd>{d.member_point_debt > 0 ? <b style={{ color: "var(--wait)" }}>{fsigned(-d.member_point_debt)}</b> : "Tidak ada"}</dd>
          </dl>
        </Sec>
        <Shipping d={d} />
        {d.status === "REQUESTED" && open && (
          <Sec>
            <div className="a-note info"><Icon id="i-info" /><span>Poin sudah dipotong (<span className="a-mono" style={{ fontSize: 12 }}>REDEMPTION</span> {fsigned(-d.points_used)}). Menolak mengembalikan poin; stok bisa dikembalikan ke katalog.</span></div>
          </Sec>
        )}
        {refunded && (
          <Sec t="Ledger">
            <dl className="a-kv">
              <dt>Dipotong</dt><dd><span className="a-mono" style={{ fontSize: 12 }}>REDEMPTION</span> {fsigned(-d.points_used)}
                <span className="a-xs" style={{ display: "block", fontWeight: 400 }}>{fdty(d.requested_at)}</span></dd>
              <dt>Dikembalikan</dt><dd><span className="a-mono" style={{ fontSize: 12 }}>REDEMPTION_REVERSAL</span> {fsigned(d.points_used)}
                <span className="a-xs" style={{ display: "block", fontWeight: 400 }}>{ended ? fdty(ended.at) : "—"}</span></dd>
            </dl>
          </Sec>
        )}
        <Sec t="Riwayat">
          <ol className="a-tl">
            {d.history.map((h, i) => {
              const last = i === d.history.length - 1;
              const cls = h.to_status === "REJECTED" ? "err" : last && !["COMPLETED", "CANCELLED"].includes(h.to_status) ? "now" : "ok";
              const by = h.to_status === "REQUESTED" ? <> oleh member</> : h.to_status === "CANCELLED" ? <> oleh member</> : h.actor_name ? <> oleh <b>{h.actor_name}</b></> : null;
              return (
                <li key={i} className={cls}>
                  {HISTORY[h.to_status]}{h.to_status === "SHIPPED" && d.courier ? ` · ${d.courier}` : ""}{by}
                  {h.note && h.to_status === "REJECTED" && <span className="a-sm" style={{ display: "block" }}>{h.note}</span>}
                  <small>{fdty(h.at)}</small>
                </li>
              );
            })}
            {refunded && ended && <li className="ok">Poin dikembalikan {fsigned(d.points_used)}<small>{fdty(ended.at)}</small></li>}
          </ol>
        </Sec>
        {open && (d.status === "REQUESTED" || d.status === "APPROVED") && (
          <Sec t="Langkah berikutnya">
            <p className="a-sm" style={{ margin: 0 }}>
              {d.status === "REQUESTED"
                ? "Disetujui → Diproses → Dikirim (kurir dan no. resi wajib) → Selesai"
                : "Tandai “Mulai proses” saat gudang menyiapkan barang. Member mendapat notifikasi “Sedang diproses”. Masih bisa ditolak di tahap ini."}
            </p>
          </Sec>
        )}
      </div>
      {foot && <div className="ft">{foot}</div>}
      {dialog === "reject" && (
        <RejectDialog d={d} onAuth={onAuth} onClose={() => setDialog(null)}
          onDone={(r) => {
            setDialog(null);
            setD(r);
            setToast({ text: `${d.redemption_number} ditolak. ${fpts(d.points_used)} poin dikembalikan.` });
            onDecided(d.id);
          }} />
      )}
      {dialog === "ship" && (
        <ShipDialog d={d} onAuth={onAuth} onClose={() => setDialog(null)}
          onDone={(r) => { setDialog(null); setD(r); setToast({ text: `${d.redemption_number} ditandai dikirim. Member mendapat notifikasi.` }); onChanged(); }} />
      )}
    </aside>
  );
}

function Sec({ t, children }: { t?: string; children: React.ReactNode }) {
  return <div className="a-sec">{t && <span className="a-xs">{t}</span>}{children}</div>;
}

// Penjelasan penanda risiko di bagian atas panel (hi-fi A-05.2, A-05.6).
function RiskNotes({ d }: { d: RedemptionDetail }) {
  return (
    <>
      {d.risk_flags.includes("PENDING_CORRECTION") && (
        <div className="a-note warn"><Icon id="i-alert" /><span>
          <b>Ada koreksi tertunda {fsigned(-d.member_point_debt)}.</b> Poin koreksi diambil dari poin yang masuk berikutnya (OBD-13).
          {" "}Penukaran ini tidak ikut setujui massal; periksa sebelum menyetujui.
        </span></div>
      )}
      {d.risk_flags.includes("HIGH_VALUE") && (
        <div className="a-note warn"><Icon id="i-flame" /><span><b>Nilai tinggi.</b> Di atas ambang di Konfigurasi sistem. Periksa riwayat pembelian member sebelum menyetujui.</span></div>
      )}
      {d.risk_flags.includes("LOW_STOCK") && (
        <div className="a-note warn"><Icon id="i-box" /><span><b>Stok sisa {fpts(d.reward_stock)}.</b> Pastikan barang ada di gudang sebelum menyetujui.</span></div>
      )}
    </>
  );
}

function Shipping({ d }: { d: RedemptionDetail }) {
  const a = d.shipping_address;
  const [copied, setCopied] = useState(false);
  if (!a && !d.courier) return null;
  return (
    <Sec t="Pengiriman">
      <dl className="a-kv">
        {d.courier && <><dt>Kurir</dt><dd>{d.courier}</dd></>}
        {d.tracking_number && (
          <><dt>No. resi</dt><dd>
            <span className="a-copy"><span className="a-mono">{d.tracking_number}</span>
              <button type="button" className="a-btn gho ico sm" aria-label={copied ? "Nomor resi tersalin" : "Salin nomor resi"}
                onClick={() => { void navigator.clipboard?.writeText(d.tracking_number!); setCopied(true); }}>
                <Icon id={copied ? "i-check" : "i-copy"} />
              </button>
            </span>
          </dd></>
        )}
        {a && <>
          <dt>Penerima</dt><dd>{a.recipient_name}<span className="a-sm nw" style={{ display: "block" }}>{fphone(a.phone_e164)}</span></dd>
          <dt>Alamat</dt><dd>{a.address_line}{a.notes && <span className="a-sm" style={{ display: "block" }}>Catatan: {a.notes}</span>}</dd>
        </>}
      </dl>
    </Sec>
  );
}
