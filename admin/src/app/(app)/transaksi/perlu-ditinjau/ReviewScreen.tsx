"use client";

// A-15 Perlu ditinjau: satu antrean untuk DO yang dievaluasi mesin sebagai NEEDS_REVIEW dan retur yang belum bisa
// dihubungkan ke DO. Tab mengikuti kelompok alasan dari backend (dokumen 27 §3), urut terlama dulu karena ini
// antrean kerja. Poin DO di antrean dibekukan sampai kasusnya selesai (dokumen 20 §3.2).
import Link from "next/link";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { request } from "@/lib/client/api";
import { EmptyCard, errText, fdate, fdty, FilterSelect, Hint, type Option, PopMenu, type Toast, useAuthFail, useSubmit, useToast } from "../../accurate/common";
import {
  type Candidate, DO_BASE, type DODetail, fday, fpts, fqty, fsigned, issueText, notifyReview, RETURN_BASE, REVIEW_BASE,
  REVIEW_REASON, type ReviewGroup, type ReviewItem, type SalesReturn, trxErr,
} from "../common";
import { IgnoreDODialog, IgnoreReturnDialog } from "../dialogs";
import { SkeletonRows, SkeletonCard } from "@/components/ui";

type Status = "OPEN" | "RESOLVED" | "IGNORED";
type Meta = { page: number; page_size: number; total: number; counts: Record<string, number> };
type Page = { data: ReviewItem[]; meta: Meta };

const PAGE_SIZE = 50;
const TABS: [ReviewGroup | "", string, string][] = [
  ["", "Semua", "ALL"], ["DO_DATA", "Data faktur", "DO_DATA"], ["RETURN", "Retur", "RETURN"],
  ["PROGRAM", "Program & aturan", "PROGRAM"], ["FAILED", "Gagal diproses", "FAILED"],
];
const STATUS: Option<Status>[] = [["OPEN", "Terbuka"], ["RESOLVED", "Selesai"], ["IGNORED", "Diabaikan"]];
const CHECK_LABEL: Record<string, string> = {
  V1: "Database aktif", V2: "Ada di Accurate", V3: "Faktur disetujui", V4: "Dalam periode program", V5: "Customer tidak dikecualikan",
  V6: "Mata uang IDR", V7: "Ada produk program", V8: "Data nilai lengkap", V9: "Customer terhubung ke member", V10: "Mapping aktif",
};
const key = (r: { kind: string; id: string }) => `${r.kind}:${r.id}`;

export function ReviewScreen({ canAct }: { canAct: boolean }) {
  const fail = useAuthFail();
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [toastEl, setToast] = useToast();
  const [group, setGroup] = useState<ReviewGroup | "">("");
  const [status, setStatus] = useState<Status>("OPEN");
  const [db, setDb] = useState("");
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [data, setData] = useState<Page | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [sel, setSel] = useState<string | null>(null);

  useEffect(() => setDb(scope ?? ""), [scope]);
  useEffect(() => setPage(1), [group, status, db]);

  useEffect(() => {
    let live = true;
    const u = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE), status });
    if (group) u.set("group", group);
    if (db) u.set("database_id", db);
    setError(null);
    request<Page>("GET", `${REVIEW_BASE}?${u}`)
      .then((r) => { if (live) setData(r); })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); });
    return () => { live = false; };
  }, [group, status, db, page, reload, fail]);

  // Antrean kerja: bila yang dipilih keluar dari daftar (selesai atau diabaikan), panel pindah ke kasus berikutnya.
  const rows = useMemo(() => data?.data ?? [], [data]);
  useEffect(() => {
    if (!rows.length) { setSel(null); return; }
    setSel((s) => (s && rows.some((r) => key(r) === s) ? s : key(rows[0])));
  }, [rows]);

  const refresh = useCallback(() => { notifyReview(); setReload((n) => n + 1); }, []);

  const dbOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...dbs.map((d) => [d.database_id, d.name] as Option<string>)], [dbs]);
  const meta = data?.meta;
  const cur = rows.find((r) => key(r) === sel) ?? null;
  const companies = new Set(rows.map((r) => r.company.database_id)).size;
  const open = status === "OPEN";
  const filtered = !!group || !!db || !open;

  const left = (
    <>
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Perlu ditinjau</h1>
          <p className="a-sm">Kasus yang tidak boleh diputuskan sistem sendiri. Poin faktur di sini dibekukan sampai kasusnya selesai.</p>
        </div>
      </div>
      <div className="a-tabs" role="tablist" aria-label="Kelompok masalah">
        {TABS.map(([v, t, c]) => {
          const n = meta?.counts[c];
          return (
            <button key={t} type="button" role="tab" aria-selected={group === v} onClick={() => setGroup(v)}>
              {t}{n != null && (n > 0 || v === "") && <span className="n">{fpts(n)}</span>}
            </button>
          );
        })}
      </div>
      <div className="a-filters mb12">
        <FilterSelect label="Status" value={status} options={STATUS} onChange={setStatus} />
        <FilterSelect label="Perusahaan" value={db} options={dbOpts} onChange={setDb} />
      </div>
      {error ? (
        <EmptyCard icon="i-alert" title="Antrean tidak bisa dimuat" text={error}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => setReload((n) => n + 1)}><Icon id="i-refresh" />Coba lagi</button></div>
        </EmptyCard>
      ) : data && rows.length === 0 ? (
        <div className="a-card m-tblcard" style={{ display: "grid", placeItems: "center" }}>
          <div className="a-empty">
            <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-receipt" /></svg>
            {filtered ? (
              <><h3>Tidak ada kasus dengan filter ini</h3><p>Ubah status, kelompok, atau perusahaan untuk melihat kasus lain.</p></>
            ) : (
              <><h3>Tidak ada yang perlu ditinjau</h3><p>Semua faktur dan retur terbaru bisa diproses otomatis. Kasus yang sudah selesai atau diabaikan bisa dilihat dengan filter Status.</p></>
            )}
          </div>
        </div>
      ) : (
        <div className="a-card m-tblcard">
          <div className="a-tbl-wrap">
            <table className="a-tbl c-tbl m-tbl">
              <thead><tr><th>{open ? "Masuk" : "Selesai"}</th><th>Masalah</th><th>Dokumen · perusahaan</th><th className="n">Poin dibekukan</th></tr></thead>
              <tbody>
                {!data && <SkeletonRows cols={4} label="Memuat antrean…" />}
                {rows.map((r) => {
                  const on = key(r) === sel;
                  const when = open ? r.review_since ?? r.trans_date : r.resolved_at ?? r.review_since ?? r.trans_date;
                  return (
                    <tr key={key(r)} className={on ? "sel" : undefined} aria-selected={on} tabIndex={0}
                      onClick={() => setSel(key(r))} onKeyDown={(e) => e.key === "Enter" && setSel(key(r))}>
                      <td className="nw">{fday(when)}</td>
                      <td><b>{REVIEW_REASON[r.reason_code] ?? r.reason_code}</b>
                        {(r.reason_detail || r.reason_code === "RETURN_WITHOUT_DO") && <span className="sub">{rowDetail(r)}</span>}</td>
                      <td><b>{r.kind === "SALES_RETURN" && "Retur "}<span className="a-mono">{r.document_number}</span></b><span className="sub">{r.company.name}</span></td>
                      <td className="n">{r.frozen_points ? <b>{fpts(r.frozen_points)}</b> : <span className="c-zero">—</span>}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <div className="a-tbl-ft">
            <span>{meta ? `${fpts(meta.total)} ${STATUS.find((s) => s[0] === status)![1].toLowerCase()}${companies > 1 ? ` dari ${companies} perusahaan` : ""}` : ""}</span>
            <span className="a-sp" />
            <span>{open ? "Urut: terlama dulu" : "Urut: terbaru diselesaikan dulu"}</span>
            {meta && meta.total > meta.page_size && (
              <div className="a-pg">
                <button type="button" disabled={page <= 1} aria-label="Halaman sebelumnya" onClick={() => setPage(page - 1)}><Icon id="i-chev-l" /></button>
                <button type="button" disabled={page * meta.page_size >= meta.total} aria-label="Halaman berikutnya" onClick={() => setPage(page + 1)}><Icon id="i-chev-r" /></button>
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
      {cur.kind === "DELIVERY_ORDER"
        ? <DOPanel key={key(cur)} item={cur} canAct={canAct && open} onAuth={fail} setToast={setToast} onChanged={refresh} onClose={() => setSel(null)} />
        : <ReturnPanel key={key(cur)} item={cur} canAct={canAct && open} onAuth={fail} setToast={setToast} onChanged={refresh} onClose={() => setSel(null)} />}
    </div>
  );
}

function rowDetail(r: ReviewItem) {
  if (r.reason_code === "RETURN_WITHOUT_DO") return "tidak menyebut faktur atau faktur";
  return issueText(r.reason_code, r.reason_detail, r.reason_line);
}

// ---------- kerangka panel ----------

type PanelProps = {
  item: ReviewItem; canAct: boolean; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void;
  onChanged: () => void; onClose: () => void;
};

function Panel({ id, chip, menu, onClose, children, foot }: {
  id: string; chip: React.ReactNode; menu?: (close: () => void) => React.ReactNode; onClose: () => void;
  children: React.ReactNode; foot?: React.ReactNode;
}) {
  const [at, setAt] = useState<DOMRect | null>(null);
  return (
    <aside className="a-panel" aria-label={`Detail ${id}`}>
      <div className="hd">
        <h2 className="a-h3 a-mono t-strong">{id}</h2>
        {chip}
        {menu && (
          <button type="button" className="a-btn gho ico sm" aria-label={`Menu lain ${id}`} aria-haspopup="menu" aria-expanded={!!at}
            onClick={(e) => setAt(at ? null : (e.currentTarget as HTMLElement).getBoundingClientRect())}>
            <Icon id="i-more" />
          </button>
        )}
        <button type="button" className="a-btn gho ico sm" aria-label="Tutup panel" onClick={onClose}><Icon id="i-x" /></button>
      </div>
      {at && menu && <PopMenu at={at} label={`Menu lain ${id}`} width={320} onClose={() => setAt(null)}>{menu(() => setAt(null))}</PopMenu>}
      <div className="bd">{children}</div>
      {foot && <div className="ft">{foot}</div>}
    </aside>
  );
}

function Sec({ t, children }: { t?: string; children: React.ReactNode }) {
  return <div className="a-sec">{t && <span className="a-xs">{t}</span>}{children}</div>;
}

function Chip({ item }: { item: ReviewItem }) {
  if (item.status === "RESOLVED") return <span className="a-st ok"><Icon id="i-check" />Selesai</span>;
  if (item.status === "IGNORED") return <span className="a-st neu"><Icon id="i-x" />Diabaikan</span>;
  return <span className="a-st wait"><Icon id="i-alert" />{item.kind === "SALES_RETURN" ? REVIEW_REASON[item.reason_code] ?? "Perlu ditinjau" : "Perlu ditinjau"}</span>;
}

function Closed({ item }: { item: ReviewItem }) {
  if (item.status === "OPEN") return null;
  const who = item.resolved_by ? ` oleh ${item.resolved_by.name}` : "";
  return (
    <div className="a-note info"><Icon id={item.status === "IGNORED" ? "i-x" : "i-check-circle"} /><span>
      <b>{item.status === "IGNORED" ? "Diabaikan" : "Selesai"} {fdty(item.resolved_at)}{who}.</b>
      {item.note && <> {item.note}</>}
      {item.linked_delivery_order && <> Ditautkan ke <Link href={`/transaksi/do/${item.linked_delivery_order.id}?dari=tinjau`} className="inh fw6"><span className="a-mono">{item.linked_delivery_order.do_number}</span></Link>.</>}
    </span></div>
  );
}

function Loading({ id, item, onClose, err }: { id: string; item: ReviewItem; onClose: () => void; err: string | null }) {
  return (
    <Panel id={id} chip={<Chip item={item} />} onClose={onClose}>
      {err ? <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{err}</span></div> : <SkeletonCard card={false} lines={4} label="Memuat detail…" />}
    </Panel>
  );
}

function useDetail<T>(url: string, onAuth: (e: unknown) => boolean, tick: number) {
  const [d, setD] = useState<T | null>(null);
  const [err, setErr] = useState<string | null>(null);
  useEffect(() => {
    let live = true;
    setErr(null);
    request<{ data: T }>("GET", url)
      .then((r) => { if (live) setD(r.data); })
      .catch((e) => { if (live && !onAuth(e)) setErr(trxErr(e)); });
    return () => { live = false; };
  }, [url, onAuth, tick]);
  return { d, err };
}

// ---------- panel DO (A-15.1, A-15.4) ----------

function steps(reason: string, detail: string): React.ReactNode[] {
  switch (reason) {
    case "INCOMPLETE_DATA": return [`Lengkapi ${detail.replace(/ kosong$/, "") || "data"} di faktur ini di Accurate.`, <>Klik <b>Sinkron ulang faktur</b>. Faktur dihitung ulang dan keluar dari antrean bila datanya lengkap.</>];
    case "CURRENCY_NOT_IDR": return ["Ubah mata uang faktur ini ke IDR di Accurate, atau abaikan faktur bila memang bukan penjualan program.", <>Klik <b>Sinkron ulang faktur</b>.</>];
    case "RETURN_EXCEEDS_DO": return ["Perbaiki atau hapus retur yang salah di Accurate.", <>Klik <b>Sinkron ulang faktur</b>. Faktur dan returnya diambil ulang, termasuk retur yang sudah dihapus.</>];
    case "EVALUATION_FAILED": return [<>Klik <b>Proses ulang</b> di menu lain.</>, "Bila gagal lagi, hubungi tim teknis dengan nomor faktur dan perusahaannya."];
    default: return ["Periksa program dan aturan poin perusahaan ini.", <>Setelah diperbaiki, klik <b>Proses ulang</b> di menu lain.</>];
  }
}

function DOPanel({ item, canAct, onAuth, setToast, onChanged, onClose }: PanelProps) {
  const [tick, setTick] = useState(0);
  const { d, err } = useDetail<DODetail>(`${DO_BASE}/${item.id}`, onAuth, tick);
  const [busy, setBusy] = useState(false);
  const [ignoring, setIgnoring] = useState(false);
  if (!d) return <Loading id={item.document_number} item={item} onClose={onClose} err={err} />;

  const a = d.accrual;
  const frozen = a ? a.engine_posted_points + a.manual_adjustment_points : 0;
  const failed = d.checks.find((c) => c.passed === false);
  const returns = d.related_documents.filter((x) => x.type === "SALES_RETURN" && !x.deleted_in_source);
  const blocked = d.sync.blocked_reason;
  const isOpen = item.status === "OPEN" && d.processing_status === "NEEDS_REVIEW";

  async function act(path: "sync" | "reprocess") {
    setBusy(true);
    try {
      const r = await request<{ data: { already_queued?: boolean } }>("POST", `${DO_BASE}/${item.id}/${path}`);
      setToast({
        text: path === "reprocess" ? "Proses ulang dijadwalkan. Faktur keluar dari antrean bila hasilnya tidak perlu ditinjau lagi."
          : r.data?.already_queued ? "Sinkron ulang faktur ini sudah antre."
            : "Sinkron ulang dimulai. Faktur dan retur yang terhubung diambil ulang dari Accurate.",
      });
      onChanged();
      setTick((n) => n + 1);
    } catch (e) {
      if (!onAuth(e)) setToast({ text: trxErr(e), err: true });
    } finally {
      setBusy(false);
    }
  }

  const menu = canAct && isOpen ? (close: () => void) => (
    <>
      <button type="button" className="mi" role="menuitem" disabled={busy} onClick={() => { close(); void act("reprocess"); }}>
        <Icon id="i-refresh" /><span className="tx">Proses ulang<small>Hitung lagi dengan data yang tersimpan</small></span>
      </button>
      <hr />
      <button type="button" className="mi" role="menuitem" onClick={() => { close(); setIgnoring(true); }}>
        <Icon id="i-x" /><span className="tx">Abaikan faktur…<small>{d.ledger.length ? `Ada ${fpts(frozen)} poin · perlu persetujuan kedua` : "Wajib alasan · Faktur tidak dihitung lagi"}</small></span>
      </button>
    </>
  ) : undefined;

  const issue = d.evaluation?.issues.find((i) => i.code === item.reason_code);
  const detail = issue ? issueText(issue.code, issue.detail, issue.line) : rowDetail(item);
  return (
    <Panel id={d.do_number} chip={<Chip item={item} />} menu={menu} onClose={onClose}
      foot={<>
        <Link className="a-btn sec" href={`/transaksi/do/${d.id}?dari=tinjau`}>Buka detail faktur</Link>
        {canAct && isOpen && (
          <button type="button" className="a-btn pri" disabled={busy || !!blocked} onClick={() => act("sync")}
            title={blocked ? "Sinkron ulang tidak tersedia sampai koneksi perusahaan pulih" : undefined}>
            <Icon id="i-refresh" />Sinkron ulang faktur
          </button>
        )}
      </>}>
      <Closed item={item} />
      {item.status === "OPEN" && (
        <div className="a-note warn"><Icon id="i-alert" /><span>
          <b>{REVIEW_REASON[item.reason_code] ?? "Perlu ditinjau"}{detail ? `: ${detail}` : ""}.</b>{" "}
          {item.reason_code === "INCOMPLETE_DATA" ? "Sistem tidak menebak data yang tidak ada, jadi poin faktur ini belum dihitung." : "Poin faktur ini tidak dihitung ulang selama kasusnya terbuka."}
        </span></div>
      )}
      {blocked && isOpen && (
        <div className="a-note err"><Icon id="i-wifi-off" /><span>Sinkron {d.company.name} sedang tidak tersedia. Sinkron ulang faktur bisa dijalankan lagi setelah koneksi pulih.</span></div>
      )}
      <Sec t="Dokumen">
        <dl className="a-kv">
          <dt>Perusahaan</dt><dd>{d.company.name}</dd>
          <dt>Tanggal faktur</dt><dd>{fdate(d.trans_date)}</dd>
          {(d.customer_name || d.customer_no) && <><dt>Customer</dt><dd>{d.customer_name}{d.customer_no && <> · <span className="a-mono">{d.customer_no}</span></>}</dd></>}
          <dt>Member</dt><dd>{d.member ? <>{d.member.name} · <span className="a-mono">{d.member.membership_number}</span></> : <span className="c-zero">Belum terhubung</span>}</dd>
          {failed && <><dt>Pemeriksaan</dt><dd>{failed.id} {CHECK_LABEL[failed.id] ?? ""}</dd></>}
          {item.review_since && <><dt>Masuk antrean</dt><dd>{fdty(item.review_since)}</dd></>}
        </dl>
      </Sec>
      {item.reason_code === "RETURN_EXCEEDS_DO" && returns.length > 0 && (
        <Sec t="Retur atas faktur ini">
          <table className="m-mini"><tbody>
            {returns.map((x) => <tr key={x.number}><td><span className="a-mono">{x.number}</span>{x.trans_date && ` · ${fday(x.trans_date)}`}</td><td className="n">{x.linked_by_admin ? "ditautkan admin" : ""}</td></tr>)}
          </tbody></table>
        </Sec>
      )}
      <Sec t="Poin">
        {d.ledger.length && a ? (
          <>
            <div className="m-pts">
              <span className="a-pnum">{fpts(frozen)}</span>
              {a.posted_available > 0 ? <span className="a-st ok"><Icon id="i-check" />Siap ditukar</span> : <span className="a-st wait"><Icon id="i-hourglass" />Tertunda</span>}
            </div>
            <p className="a-sm" style={{ margin: "6px 0 0" }}>Dibekukan: tidak dikurangi dan tidak ditambah selama faktur ditinjau.{d.member ? ` ${d.member.name} tetap melihat ${fpts(frozen)}.` : ""}</p>
          </>
        ) : <p className="a-sm m0">Belum ada poin untuk faktur ini. Tidak ada yang dibekukan.</p>}
      </Sec>
      {isOpen && (
        <Sec t="Cara menyelesaikan">
          <ol className="m-steps">{steps(item.reason_code, detail).map((s, i) => <li key={i}>{s}</li>)}</ol>
        </Sec>
      )}
      {ignoring && (
        <IgnoreDODialog id={d.id} number={d.do_number} company={`${d.company.name}${d.customer_name ? ` · ${d.customer_name}` : ""}`}
          frozen={d.ledger.length ? frozen : null} onAuth={onAuth} onClose={() => setIgnoring(false)}
          onDone={(r) => {
            setIgnoring(false);
            setToast({ text: r.approval ? "Pengajuan abaikan faktur dikirim ke approver kedua." : "Faktur diabaikan dan keluar dari antrean." });
            onChanged();
            setTick((n) => n + 1);
          }} />
      )}
    </Panel>
  );
}

// ---------- panel retur (A-15.2, A-15.3) ----------

const BUCKET: Record<string, string> = { PENDING: "tertunda", AVAILABLE: "siap ditukar" };

function ReturnPanel({ item, canAct, onAuth, setToast, onChanged, onClose }: PanelProps) {
  const [tick, setTick] = useState(0);
  const { d, err } = useDetail<SalesReturn>(`${RETURN_BASE}/${item.id}`, onAuth, tick);
  const pending = d?.review_status === "PENDING_REVIEW";
  const [cands, setCands] = useState<Candidate[] | null>(null);
  const [candErr, setCandErr] = useState<string | null>(null);
  const [pick, setPick] = useState<string>("");
  const [note, setNote] = useState("");
  const [touched, setTouched] = useState(false);
  const [ignoring, setIgnoring] = useState(false);
  const { send, sending, error, fields } = useSubmit(`${RETURN_BASE}/${item.id}/link`, onAuth, "POST", trxErr);

  useEffect(() => {
    if (!pending) return;
    let live = true;
    request<{ data: Candidate[] }>("GET", `${RETURN_BASE}/${item.id}/link-candidates`)
      .then((r) => { if (live) { setCands(r.data); setPick((p) => p || r.data[0]?.delivery_order.id || ""); } })
      .catch((e) => { if (live && !onAuth(e)) setCandErr(trxErr(e)); });
    return () => { live = false; };
  }, [pending, item.id, onAuth, tick]);

  if (!d) return <Loading id={item.document_number} item={item} onClose={onClose} err={err} />;

  const waiting = d.pending_approvals.length > 0;
  const act = canAct && pending && !waiting;
  const chosen = cands?.find((c) => c.delivery_order.id === pick) ?? null;
  const noteLen = note.trim().length;
  const noteErr = fields.note ?? (touched ? (noteLen === 0 ? "REQUIRED" : noteLen < 5 ? "TOO_SHORT" : undefined) : undefined);
  const customer = d.customer_name ?? d.customer_no;
  const goods = d.lines.map((l) => `${l.item_name ?? l.item_no ?? "Barang"} · ${fqty(l.quantity)}`).join(", ");

  async function submit() {
    setTouched(true);
    if (!chosen || noteLen < 5) return;
    const r = await send({ delivery_order_id: chosen.delivery_order.id, note: note.trim() });
    if (r.ok) {
      setToast({ text: "Penautan retur diajukan. Poin berubah setelah disetujui approver kedua." });
      onChanged();
      setTick((n) => n + 1);
    }
  }

  return (
    <Panel id={d.return_number} chip={<Chip item={item} />} onClose={onClose}
      foot={act ? <>
        <button type="button" className="a-btn sec" onClick={() => setIgnoring(true)}>Abaikan…</button>
        <button type="button" className="a-btn pri" disabled={sending || !cands?.length} onClick={submit}>{sending ? "Mengirim…" : "Ajukan penautan"}</button>
      </> : undefined}>
      <Closed item={item} />
      {pending && !waiting && (
        <div className="a-note warn"><Icon id="i-alert" /><span>Retur ini tidak menyebut faktur atau faktur, jadi sistem tidak tahu poin faktur mana yang dikoreksi.</span></div>
      )}
      {d.pending_approvals.map((p) => (
        <div key={p.id} className="a-note info"><Icon id="i-shield" /><span><b>Menunggu persetujuan:</b> {p.summary ?? "penautan retur"} · diajukan {p.maker.name}, {fdty(p.created_at)}.</span></div>
      ))}
      {d.deleted_in_source && <div className="a-note info"><Icon id="i-info" /><span>Retur ini tidak ada lagi di Accurate.</span></div>}
      <Sec t="Retur">
        <dl className="a-kv">
          <dt>Perusahaan</dt><dd>{d.company.name}</dd>
          <dt>Tanggal</dt><dd>{fdate(d.trans_date)}</dd>
          {customer && <><dt>Customer</dt><dd>{d.customer_name}{d.customer_no && <> · <span className="a-mono">{d.customer_no}</span></>}</dd></>}
          {d.member && <><dt>Member</dt><dd>{d.member.name} · <span className="a-mono">{d.member.membership_number}</span></dd></>}
          <dt>Barang</dt><dd>{goods || "—"}</dd>
        </dl>
      </Sec>
      {act && (
        <>
          <Sec t="Pilih faktur asal">
            {candErr ? <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{candErr}</span></div>
              : !cands ? <p className="a-sm m0">Mencari faktur…</p>
                : cands.length === 0 ? (
                  <p className="a-sm m0">Tidak ada faktur {customer ?? "customer ini"} di perusahaan ini yang memuat barang retur dengan sisa qty, sampai tanggal retur. Bila memang tidak ada faktur asalnya, abaikan retur ini.</p>
                ) : (
                  <>
                    <div className="v-rad" role="radiogroup" aria-label="Faktur asal">
                      {cands.map((c) => {
                        const on = c.delivery_order.id === pick;
                        const it = c.items[0];
                        return (
                          <label key={c.delivery_order.id} className={on ? "on" : undefined}>
                            <input type="radio" name="do-asal" checked={on} onChange={() => setPick(c.delivery_order.id)} />
                            <span className="r" />
                            <span className="m-cand">
                              <span className="l1">
                                <span className="a-mono">{c.delivery_order.do_number}</span>
                                <span className="a-sm m0">{fday(c.delivery_order.trans_date)}</span>
                                <span className="imp">{fsigned(c.impact.point_delta)}</span>
                              </span>
                              <small>
                                {it ? `${fqty(it.do_qty)} · sisa ${fqty(it.remaining_qty)}` : ""}
                                {c.items.length > 1 ? ` · ${c.items.length} barang` : ""}
                                {c.impact.bucket ? ` · ${BUCKET[c.impact.bucket]}` : ""}
                                {!c.covers_all ? " · tidak semua barang retur ada" : ""}
                              </small>
                            </span>
                          </label>
                        );
                      })}
                    </div>
                    <p className="a-sm mt8 fs13">Faktur {customer ?? "customer ini"} di perusahaan ini dengan barang yang sama, paling baru dulu.</p>
                  </>
                )}
          </Sec>
          {chosen && <Impact c={chosen} member={d.member?.name ?? null} />}
          {fields.delivery_order_id && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>Faktur itu bukan kandidat lagi. Pilih faktur lain.</span></div>}
          {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
          {!!cands?.length && (
            <Sec>
              <div className="a-field m0">
                <label htmlFor="ln-n">Catatan <span className="req">*</span></label>
                <div className={"a-in area" + (noteErr ? " err" : "")} style={{ minHeight: 52 }}>
                  <textarea id="ln-n" value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} onBlur={() => setTouched(true)} />
                </div>
                <Hint code={noteErr} text="Diteruskan ke approver kedua untuk disetujui. Poin berubah setelah disetujui." />
              </div>
            </Sec>
          )}
        </>
      )}
      {ignoring && (
        <IgnoreReturnDialog id={d.id} number={d.return_number} customer={customer}
          summary={[d.company.name, d.customer_name, goods].filter(Boolean).join(" · ")} noCandidate={cands?.length === 0}
          onAuth={onAuth} onClose={() => setIgnoring(false)}
          onDone={() => { setIgnoring(false); setToast({ text: "Retur diabaikan dan keluar dari antrean." }); onChanged(); setTick((n) => n + 1); }} />
      )}
    </Panel>
  );
}

function Impact({ c, member }: { c: Candidate; member: string | null }) {
  const i = c.impact;
  if (i.outcome === "NEEDS_REVIEW") {
    return <Sec><div className="a-note warn"><Icon id="i-alert" /><span>Setelah ditautkan, <span className="a-mono">{c.delivery_order.do_number}</span> akan masuk Perlu ditinjau (misalnya retur melebihi qty faktur), jadi poinnya dibekukan.</span></div></Sec>;
  }
  const before = c.delivery_order.target_points;
  const bal = i.member_available_before != null && i.member_available_after != null
    ? <> Saldo siap ditukar {member ?? "member"} {fpts(i.member_available_before)} → {fpts(i.member_available_after)}.</> : null;
  return (
    <Sec>
      <div className="a-note info"><Icon id="i-info" /><span>
        Target <span className="a-mono">{c.delivery_order.do_number}</span>{before != null && <> {fpts(before)}</>} → {fpts(i.target_points_after)} poin, dinilai dengan harga neto faktur itu.{" "}
        {i.point_delta !== 0
          ? <>Poin {i.bucket ? BUCKET[i.bucket] : ""} berubah <b>{fsigned(i.point_delta)}</b>.{bal}</>
          : <>Belum ada poin yang berubah karena poin faktur ini belum diposting ke member.</>}
      </span></div>
    </Sec>
  );
}

