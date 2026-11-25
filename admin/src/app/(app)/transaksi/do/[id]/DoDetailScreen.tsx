"use client";

// A-04 Detail DO: halaman penuh untuk satu DO (keputusan fondasi #8). Identitas DO = perusahaan + DO; nomor hanya
// label. Semua angka dari backend: perhitungan mesin, pemeriksaan V1–V10, accrual, ledger, dokumen terkait, dan
// payload revisi. Simulasi tidak memposting (RD-6); adjustment selalu lewat approver kedua (RD-2) dan terpisah
// dari posting mesin (RD-3).
import Link from "next/link";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { useCrumb } from "@/components/Shell";
import { isApiError, request } from "@/lib/client/api";
import { fdate, fdty, Frame, Hint, PopMenu, type Toast, useAuthFail, useSubmit, useToast } from "../../../accurate/common";
import {
  ADJUST_BLOCKED, BASIS_WAIT, type Calculation, type Check, DO_BASE, type DODetail, fmoney, fmoneyShort, fpts, fqty,
  fsigned, issueText, type LedgerRow, notifyReview, REVIEW_REASON, type Simulation, StatusChip, trxErr,
} from "../../common";
import { IgnoreDODialog } from "../../dialogs";

export type DetailCan = { sync: boolean; adjust: boolean; audit: boolean; logs: boolean };
type Tab = "sum" | "rev" | "led" | "docs" | "raw" | "audit";

const CHECK_LABEL: Record<string, string> = {
  V1: "Database aktif", V2: "Ada di Accurate", V3: "DO disetujui", V4: "Dalam periode program", V5: "Customer tidak dikecualikan",
  V6: "Mata uang IDR", V7: "Ada produk program", V8: "Data nilai lengkap", V9: "Customer terhubung ke member", V10: "Mapping aktif",
};
const CHANGE: Record<string, string> = { CREATED: "DO dibuat", UPDATED: "Isi DO berubah", STATUS: "Status DO berubah", DELETED: "Terhapus di Accurate" };
const BUCKET: Record<string, string> = { PENDING: "Tertunda", AVAILABLE: "Siap ditukar", DEBT: "Utang poin" };
const BY: Record<string, string> = { SYSTEM: "Sistem", ADMIN: "Admin", MEMBER: "Member" };
const ACTIVE_ON: Record<string, string> = { INVOICE_ISSUED: "Aktif saat faktur terbit", INVOICE_PAID: "Aktif saat faktur lunas", MANUAL: "Aktif setelah validasi" };
const AUDIT_ACTION: Record<string, string> = {
  "delivery_order.simulate": "Hitung ulang (simulasi)", "delivery_order.reprocess": "Proses ulang", "delivery_order.sync": "Sinkron ulang",
  "delivery_order.ignore": "Diabaikan", "delivery_order.restore": "Dikembalikan", "delivery_order.payload_view": "Data mentah dibuka",
};
const short = (h: string) => (h.length > 10 ? `${h.slice(0, 4)}…${h.slice(-4)}` : h);
const sub = (a: string, b: string) => (Number(a) - Number(b)).toFixed(2);

function Mark({ t }: { t: "ok" | "wait" | "err" }) {
  const icon = { ok: "i-check", wait: "i-alert", err: "i-x" }[t];
  const label = { ok: "Lolos", wait: "Tidak diperiksa", err: "Gagal" }[t];
  return <span className={"v-mk " + t} role="img" aria-label={label}><Icon id={icon} /></span>;
}

export function DoDetailScreen({ id, can }: { id: string; can: DetailCan }) {
  const fail = useAuthFail();
  const [toastEl, setToast] = useToast();
  const [d, setD] = useState<DODetail | null>(null);
  const [state, setState] = useState<"load" | "ok" | "missing" | "error">("load");
  const [tab, setTab] = useState<Tab>("sum");
  const [dlg, setDlg] = useState<"sim" | "adj" | "ignore" | null>(null);
  const [menu, setMenu] = useState<DOMRect | null>(null);
  const [busy, setBusy] = useState(false);
  const [fromReview, setFromReview] = useState(false);

  useEffect(() => setFromReview(new URLSearchParams(window.location.search).get("dari") === "tinjau"), []);

  const load = useCallback(async () => {
    try {
      const r = await request<{ data: DODetail }>("GET", `${DO_BASE}/${id}`);
      setD(r.data);
      setState("ok");
    } catch (e) {
      if (fail(e)) return;
      setState(isApiError(e) && e.status === 404 ? "missing" : "error");
    }
  }, [id, fail]);
  useEffect(() => { void load(); }, [load]);
  useCrumb(d?.do_number ?? null);

  async function act(path: string, ok: (data: Record<string, unknown>) => string) {
    setBusy(true);
    try {
      const r = await request<{ data: Record<string, unknown> }>("POST", `${DO_BASE}/${id}/${path}`);
      setToast({ text: ok(r.data ?? {}) });
      notifyReview();
      await load();
    } catch (e) {
      if (!fail(e)) setToast({ text: trxErr(e), err: true });
    } finally {
      setBusy(false);
    }
  }

  const back = fromReview ? { href: "/transaksi/perlu-ditinjau", label: "Perlu ditinjau" } : { href: "/transaksi/do", label: "Monitoring DO" };

  if (state === "missing") {
    return (
      <div className="d-out">
        <div className="a-empty">
          <span className="d-lock"><Icon id="i-lock" /></span>
          <h3>DO ini di luar cakupan data Anda</h3>
          <p>Akun Anda hanya bisa melihat data dari perusahaan yang ditugaskan. Hubungi Super Admin jika Anda membutuhkan akses.</p>
          <div className="a-acts"><Link className="a-btn sec" href={back.href}><Icon id="i-chev-l" />Kembali ke {back.label}</Link></div>
          <p className="ref">Kode: OUT_OF_SCOPE</p>
        </div>
      </div>
    );
  }
  if (state === "error") {
    return (
      <div className="a-card"><div className="a-empty">
        <Icon id="i-alert" /><h3>Detail DO tidak bisa dimuat</h3><p>Coba lagi; bila berulang, hubungi tim teknis.</p>
        <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => { setState("load"); void load(); }}>Coba lagi</button></div>
      </div></div>
    );
  }
  if (!d) return <p className="a-sm">Memuat DO…</p>;

  const review = d.processing_status === "NEEDS_REVIEW";
  const ignored = d.processing_status === "IGNORED";
  const blocked = d.sync.blocked_reason;
  const effective = d.accrual ? d.accrual.engine_posted_points + d.accrual.manual_adjustment_points : 0;
  const tabs: [Tab, string, number | null][] = [
    ["sum", "Ringkasan", null], ["rev", "Revisi", d.revisions.length], ["led", "Ledger", d.ledger.length],
    ["docs", "Dokumen terkait", d.related_documents.length], ["raw", "Data mentah", null],
  ];
  if (can.audit) tabs.push(["audit", "Audit", null]);

  return (
    <>
      <Link href={back.href} className="d-back"><Icon id="i-chev-l" />{back.label}</Link>
      <div style={{ marginBottom: 12 }}>
        <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
          <h1 className="a-h1" style={{ font: "600 22px/30px 'JetBrains Mono', monospace" }}>{d.do_number}</h1>
          <StatusChip status={d.point_status} />
          {d.accrual_state === "ADJUSTED" && <span className="a-st neu"><Icon id="i-refresh" />Dikoreksi</span>}
          <span style={{ flex: 1 }} />
          <div className="d-acts">
            {can.sync && ignored && (
              <button type="button" className="a-btn sec" disabled={busy}
                onClick={() => act("restore", () => "DO dikembalikan. Mesin poin menghitungnya lagi.")}>
                <Icon id="i-refresh" />Kembalikan ke perhitungan
              </button>
            )}
            {can.sync && !ignored && (
              <button type="button" className={"a-btn " + (review ? "pri" : "gho")} disabled={busy || !!blocked}
                title={blocked ? "Sinkron ulang tidak tersedia sampai koneksi perusahaan pulih" : undefined}
                onClick={() => act("sync", (r) => r.already_queued ? "Sinkron ulang DO ini sudah antre." : "Sinkron ulang dimulai. DO, faktur, dan retur yang terhubung diambil ulang dari Accurate.")}>
                <Icon id="i-refresh" />{d.deleted_in_source ? "Periksa ulang di Accurate" : "Sinkron ulang"}
              </button>
            )}
            <button type="button" className="a-btn sec" disabled={ignored} title={ignored ? "DO ini diabaikan" : undefined} onClick={() => setDlg("sim")}>
              <Icon id="i-sliders" />Hitung ulang (simulasi)
            </button>
            {can.adjust && (
              <button type="button" className="a-btn sec" disabled={!d.adjustment_allowed}
                title={d.adjustment_blocked_reason ? ADJUST_BLOCKED[d.adjustment_blocked_reason] : undefined} onClick={() => setDlg("adj")}>
                Ajukan adjustment…
              </button>
            )}
            {can.sync && !ignored && (
              <button type="button" className="a-btn gho ico" aria-label={`Menu lain ${d.do_number}`} aria-haspopup="menu" aria-expanded={!!menu}
                onClick={(e) => setMenu(menu ? null : (e.currentTarget as HTMLElement).getBoundingClientRect())}>
                <Icon id="i-more" />
              </button>
            )}
          </div>
        </div>
        <div className="d-meta">
          <span className="a-co"><Icon id="i-building" /><span>{d.company.name}</span></span>
          {(d.customer_name || d.customer_no) && <><span className="dot" /><span>{d.customer_name}{d.customer_no && <> · <span className="a-mono">{d.customer_no}</span></>}</span></>}
          <span className="dot" /><span>Tanggal DO {fdate(d.trans_date)}</span>
          <span className="dot" /><span>Revisi {d.revision_no}</span>
        </div>
      </div>

      {menu && (
        <PopMenu at={menu} label={`Menu lain ${d.do_number}`} width={300} onClose={() => setMenu(null)}>
          <button type="button" className="mi" role="menuitem" onClick={() => { setMenu(null); void act("reprocess", () => "Proses ulang dijadwalkan. Status poin diperbarui setelah mesin selesai."); }}>
            <Icon id="i-refresh" /><span className="tx">Proses ulang<small>Hitung lagi dengan data yang tersimpan</small></span>
          </button>
          {review && (
            <>
              <hr />
              <button type="button" className="mi" role="menuitem" onClick={() => { setMenu(null); setDlg("ignore"); }}>
                <Icon id="i-x" /><span className="tx">Abaikan DO…<small>{d.ledger.length ? `Ada ${fpts(effective)} poin · perlu persetujuan kedua` : "Wajib alasan · DO tidak dihitung lagi"}</small></span>
              </button>
            </>
          )}
        </PopMenu>
      )}

      <Banners d={d} can={can} />

      <div className="a-tabs d-tabs" role="tablist">
        {tabs.map(([k, t, n]) => (
          <button key={k} type="button" role="tab" aria-selected={tab === k} onClick={() => setTab(k)}>
            {t}{n != null && <span className="n">{n}</span>}
          </button>
        ))}
      </div>
      <div role="tabpanel">
        {tab === "sum" && <Summary d={d} />}
        {tab === "rev" && <Revisions d={d} onAuth={fail} onRaw={() => setTab("raw")} />}
        {tab === "led" && <Ledger d={d} />}
        {tab === "docs" && <Docs d={d} />}
        {tab === "raw" && <Raw d={d} onAuth={fail} setToast={setToast} />}
        {tab === "audit" && <Audit id={d.id} onAuth={fail} />}
      </div>

      {dlg === "sim" && <SimulateDialog d={d} onAuth={fail} onClose={() => setDlg(null)} />}
      {dlg === "adj" && (
        <AdjustDialog d={d} onAuth={fail} onClose={() => setDlg(null)}
          onDone={() => { setDlg(null); setToast({ text: "Adjustment diajukan. Poin berubah setelah disetujui approver kedua." }); void load(); }} />
      )}
      {dlg === "ignore" && (
        <IgnoreDODialog id={d.id} number={d.do_number} company={`${d.company.name}${d.customer_name ? ` · ${d.customer_name}` : ""}`}
          frozen={d.ledger.length ? effective : null} onAuth={fail} onClose={() => setDlg(null)}
          onDone={(r) => {
            setDlg(null);
            setToast({ text: r.approval ? "Pengajuan abaikan DO dikirim ke approver kedua." : "DO diabaikan dan keluar dari antrean Perlu ditinjau." });
            notifyReview();
            void load();
          }} />
      )}
      {toastEl}
    </>
  );
}

// ---------- pesan di atas tab ----------

function Banners({ d, can }: { d: DODetail; can: DetailCan }) {
  const out: React.ReactNode[] = [];
  const b = d.sync.blocked_reason;
  if (b) {
    const last = d.sync.last_success_sync_at ? ` Data ini dari sinkron terakhir yang berhasil (${fdty(d.sync.last_success_sync_at)}); perubahan di Accurate setelahnya belum terlihat.` : "";
    const text = b === "SYNC_FAILING"
      ? <><b>Sinkron {d.company.name} sedang gagal.</b>{last} Sinkron ulang tidak tersedia sampai koneksi pulih.</>
      : b === "ACCURATE_DISCONNECTED"
        ? <><b>Akun Accurate tidak terhubung.</b>{last} Sinkron ulang tersedia lagi setelah akun dihubungkan ulang.</>
        : <><b>Database {d.company.name} tidak aktif.</b> DO tidak bisa disinkron ulang.</>;
    out.push(
      <div key="sync" className="a-note err"><Icon id="i-wifi-off" /><span>{text}{can.logs && <> <Link href={`/accurate/log-sinkron?database_id=${d.company.database_id}&tab=error`} style={{ color: "inherit", fontWeight: 700, textDecoration: "underline" }}>Lihat log sinkron</Link></>}</span></div>,
    );
  }
  if (d.deleted_in_source) {
    out.push(<div key="del" className="a-note info"><Icon id="i-info" /><span><b>DO ini tidak ada lagi di Accurate.</b> Poin yang masih tertunda dibatalkan; saldo siap ditukar member tidak berubah. Jika DO muncul lagi, sistem membuat revisi baru dan menghitung ulang.</span></div>);
  }
  if (d.ignored) {
    out.push(<div key="ign" className="a-note info"><Icon id="i-x" /><span><b>DO ini diabaikan {fdty(d.ignored.at)}{d.ignored.by ? ` oleh ${d.ignored.by.name}` : ""}.</b> Alasan: {d.ignored.reason.replace(/[.\s]+$/, "")}. DO tidak dihitung lagi sampai dikembalikan.</span></div>);
  }
  for (const a of d.pending_approvals) {
    out.push(<div key={a.id} className="a-note info"><Icon id="i-shield" /><span><b>Menunggu persetujuan:</b> {a.summary ?? a.action_type} · diajukan {a.maker.name}, {fdty(a.created_at)}.</span></div>);
  }
  return out.length ? <div style={{ display: "flex", flexDirection: "column", gap: 8, marginBottom: 12 }}>{out}</div> : null;
}

// ---------- Ringkasan (A-04.1, A-04.9) ----------

function failedCheck(c: Check) {
  return issueText(c.code, c.detail) || REVIEW_REASON[c.code] || c.code;
}

function Summary({ d }: { d: DODetail }) {
  const [open, setOpen] = useState(false);
  const ev = d.evaluation;
  const passed = d.checks.filter((c) => c.passed === true).length;
  const failed = d.checks.filter((c) => c.passed === false);
  const issue = ev?.issues.find((i) => i.code === d.review_reason) ?? ev?.issues[0];
  const showChecks = open || failed.length > 0;
  const calc = d.calculation;
  const pct = calc?.percentage ? `${Number(calc.percentage).toLocaleString("id-ID")}%` : null;
  const program = d.accrual?.program.name ?? ev?.program;
  return (
    <div className="d-grid">
      <div className="d-col">
        {d.processing_status === "NEEDS_REVIEW" && (
          <div className="a-note warn"><Icon id="i-alert" /><span>
            <b>{REVIEW_REASON[d.review_reason ?? ""] ?? "DO ini perlu ditinjau"}{issue ? `: ${issueText(issue.code, issue.detail, issue.line)}` : ""}.</b>{" "}
            Sistem tidak menebak data yang tidak ada, jadi poin belum dihitung ulang dan poin yang sudah ada dibekukan. Perbaiki DO di Accurate, lalu klik Sinkron ulang.
          </span></div>
        )}
        <div className="a-card">
          <div className="d-hd">
            <h2 className="a-h3">Perhitungan poin</h2>
            <span className="a-xs">{[ev ? `Revisi ${ev.revision_no}` : null, program, pct].filter(Boolean).join(" · ")}</span>
          </div>
          <table className="a-tbl d-tbl">
            <thead><tr><th>Barang</th><th className="n">Qty</th><th className="n">Harga</th><th className="n">Diskon baris</th><th className="n">Diskon faktur</th><th className="n">Nilai dihitung</th></tr></thead>
            <tbody>
              {d.lines.map((l) => {
                const lineDisc = l.gross_amount && l.net_amount ? Number(l.net_amount) - Number(l.gross_amount) : 0;
                const hdr = l.header_disc_alloc ? -Number(l.header_disc_alloc) : 0;
                // Kelayakan baris diisi mesin saat perhitungan berhasil; tanpa perhitungan, layar tidak menebak.
                const missing = (l.is_eligible || !calc) && l.unit_price == null;
                const label = !calc ? null : l.is_eligible ? "Produk program" : "Bukan produk program";
                return (
                  <tr key={l.line_no} style={{ cursor: "default" }}>
                    <td>{l.is_eligible ? <b>{l.item_name}</b> : l.item_name}{label && <span className="sub">{label}</span>}</td>
                    <td className="n">{fqty(l.quantity)}{l.unit_name ? ` ${l.unit_name}` : ""}</td>
                    <td className={"n" + (missing ? " bad" : "")}>{l.unit_price == null ? "Kosong" : fmoneyShort(l.unit_price)}</td>
                    <td className={"n" + (lineDisc ? "" : " zero")}>{lineDisc ? fmoneyShort(lineDisc) : "—"}</td>
                    <td className={"n" + (hdr ? "" : " zero")}>{hdr ? fmoneyShort(hdr) : "—"}</td>
                    <td className={"n" + (l.is_eligible && calc ? "" : " zero")}>
                      {!calc ? "Belum dihitung" : l.is_eligible ? <b>{fmoneyShort(l.eligible_amount)}</b> : "0"}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
          {calc && <CalcList c={calc} pct={pct} />}
          <div className="d-foot"><Icon id="i-info" /><span>{calc?.tax_excluded_amount
            ? "PPN tidak masuk basis. Harga DO ini termasuk pajak; nilai pajak diambil dari dokumen, bukan dari tarif (TD-28)."
            : "PPN tidak masuk basis. DO ini tanpa pajak termasuk; jika ada, nilai pajak diambil dari dokumen, bukan dari tarif (TD-28)."}</span></div>
        </div>
        {d.checks.length > 0 && (showChecks ? (
          <div className="a-card">
            <div className="d-hd">
              <Mark t={failed.length ? "err" : "ok"} />
              <h2 className="a-h3">{passed} dari {d.checks.length} pemeriksaan lolos</h2>
              {ev && <span className="a-xs">Dievaluasi {fdty(ev.evaluated_at)}</span>}
              {!failed.length && <button type="button" className="a-btn gho sm" onClick={() => setOpen(false)}>Tutup rincian<Icon id="i-chev-u" /></button>}
            </div>
            <ul className="d-ck">
              {d.checks.map((c) => (
                <li key={c.id} className={c.passed === false ? "fail" : ""}>
                  <span className="c">{c.id}</span>
                  <Mark t={c.passed === true ? "ok" : c.passed === false ? "err" : "wait"} />
                  <span>{c.passed === false ? <b>{CHECK_LABEL[c.id] ?? c.id}</b> : CHECK_LABEL[c.id] ?? c.id}
                    {c.passed === false && <small>{failedCheck(c)}</small>}
                    {c.passed == null && <small>Tidak diperiksa karena pemeriksaan sebelumnya gagal</small>}
                  </span>
                </li>
              ))}
            </ul>
          </div>
        ) : (
          <div className="a-card d-sum">
            <Mark t="ok" />
            <span className="t">{passed} dari {d.checks.length} pemeriksaan lolos{ev && <small>Dievaluasi pada revisi {ev.revision_no} · {fdty(ev.evaluated_at)}</small>}</span>
            <button type="button" className="a-btn gho sm" onClick={() => setOpen(true)}>Lihat rincian<Icon id="i-chev-d" /></button>
          </div>
        ))}
        {!ev && d.processing_status !== "IGNORED" && (
          <div className="a-note info"><Icon id="i-hourglass" /><span><b>DO ini belum dihitung mesin poin.</b> Pemeriksaan dan perhitungan muncul setelah evaluasi berikutnya.</span></div>
        )}
      </div>
      <div className="d-col">
        <PointStatusCard d={d} />
        <div className="a-card">
          <div className="d-hd"><h2 className="a-h3">Identitas</h2><span className="a-xs">dari Accurate</span></div>
          <dl className="a-kv d-kv">
            <dt>Member</dt>
            <dd>{d.member ? <>{d.member.name} · <span className="a-mono">{d.member.membership_number}</span></> : <span className="c-zero">Belum terhubung</span>}</dd>
            <dt>Status DO</dt>
            <dd>{d.accurate_status ?? "—"}{d.revisions[0]?.approval_status ? ` · ${d.revisions[0].approval_status}` : ""}</dd>
            <dt>Revisi aktif</dt>
            <dd>{d.revision_no}{d.revisions[0] ? ` · ${fdty(d.revisions[0].detected_at)}` : ""}</dd>
            <dt>Dievaluasi</dt>
            <dd>{fdty(d.last_evaluated_at)}</dd>
            <dt>Disinkron</dt>
            <dd>{fdty(d.sync.last_success_sync_at)}</dd>
          </dl>
        </div>
      </div>
    </div>
  );
}

function CalcList({ c, pct }: { c: Calculation; pct: string | null }) {
  const base = sub(c.gross_amount, c.line_discount_amount);
  const hdr = Number(c.header_discount_alloc);
  return (
    <dl className="d-calc">
      <div><dt>Nilai baris produk program</dt><dd>{fmoney(base)}</dd></div>
      {hdr !== 0 && <div><dt>Porsi diskon faktur<small>Dibagi menurut nilai baris</small></dt><dd>−{fmoney(c.header_discount_alloc)}</dd></div>}
      {c.tax_excluded_amount && Number(c.tax_excluded_amount) !== 0 && <div><dt>Pajak dikeluarkan<small>Harga termasuk pajak</small></dt><dd>−{fmoney(c.tax_excluded_amount)}</dd></div>}
      <div><dt>Nilai dihitung</dt><dd>{fmoney(c.eligible_before_returns)}</dd></div>
      {c.returned_amount && Number(c.returned_amount) !== 0 && (
        <>
          <div><dt>Nilai retur<small>Dinilai dengan harga neto asli DO (OBD-31)</small></dt><dd>−{fmoney(c.returned_amount)}</dd></div>
          <div><dt>Nilai dihitung setelah retur</dt><dd>{fmoney(c.eligible_amount)}</dd></div>
        </>
      )}
      <div className="tot"><dt>× {pct ?? "—"}, dibulatkan ke bawah sekali per DO</dt><dd>{fpts(c.target_points)} poin</dd></div>
    </dl>
  );
}

function PointStatusCard({ d }: { d: DODetail }) {
  const a = d.accrual;
  const first = d.revisions[d.revisions.length - 1];
  const inv = d.related_documents.find((x) => x.type === "SALES_INVOICE" && !x.deleted_in_source);
  const allOk = d.checks.length > 0 && d.checks.every((c) => c.passed === true);
  const failed = d.checks.find((c) => c.passed === false);
  const steps: [string, string, string | null][] = []; // [kelas, judul, keterangan]
  steps.push(["ok", "DO tercatat", first ? `${fdty(first.detected_at)}${allOk ? " · V1–V10 lolos" : ""}` : null]);
  if (d.processing_status === "NEEDS_REVIEW") {
    steps.push(["err", "Pemeriksaan data", failed ? `${failedCheck(failed)} (${failed.id})` : REVIEW_REASON[d.review_reason ?? ""] ?? null]);
    steps.push(["off", "Poin tertunda", "Setelah data lengkap"]);
    steps.push(["off", "Poin siap ditukar", null]);
  } else if (a && (a.state === "PENDING" || a.state === "AVAILABLE" || a.state === "ADJUSTED")) {
    const ready = a.state !== "PENDING";
    if (a.activation_basis !== "MANUAL") {
      steps.push(inv ? ["ok", "Faktur terbit", `${inv.trans_date ? fdate(inv.trans_date) : ""}${inv.trans_date ? " · " : ""}${inv.number}`]
        : [ready ? "ok" : "now", ready ? "Faktur terbit" : "Menunggu faktur", null]);
    }
    if (a.activation_basis === "INVOICE_PAID") {
      steps.push(ready || inv?.is_paid ? ["ok", "Faktur lunas", null] : ["now", "Menunggu pelunasan", null]);
    }
    if (a.activation_basis === "MANUAL") steps.push(ready ? ["ok", "Divalidasi", null] : ["now", "Menunggu validasi", null]);
    steps.push(ready ? ["ok", "Poin siap ditukar", a.activated_at ? fdty(a.activated_at) : null] : ["off", "Poin siap ditukar", `Otomatis setelah ${BASIS_WAIT[a.activation_basis]?.replace("menunggu ", "") ?? "syarat terpenuhi"}`]);
  } else if (a?.state === "UNCLAIMED") {
    steps.push(["now", "Menunggu klaim member", a.claim_deadline ? `Batas klaim ${fdate(a.claim_deadline)}` : null]);
    steps.push(["off", "Poin siap ditukar", null]);
  }
  // Setelah ada posting, angka utama = poin efektif (mesin + adjustment manual); sebelumnya target mesin.
  const posted = d.ledger.length > 0;
  const big = !a || d.processing_status === "NEEDS_REVIEW" ? "—"
    : fpts(posted ? a.engine_posted_points + a.manual_adjustment_points : a.target_points);
  return (
    <div className="a-card">
      <div className="d-hd"><h2 className="a-h3">Status poin</h2>{a && <span className="a-xs">{ACTIVE_ON[a.activation_basis]}</span>}</div>
      <div className="d-pts"><span className="a-pnum">{big}</span><StatusChip status={d.point_status} /></div>
      {a && a.manual_adjustment_points !== 0 && (
        <p className="d-mode">Termasuk adjustment manual {fsigned(a.manual_adjustment_points)}. Target mesin tetap {fpts(a.target_points)} (RD-3).</p>
      )}
      <ul className="a-tl d-tl" style={{ marginTop: 4 }}>
        {steps.map(([c, t, s]) => (
          <li key={t} className={c}>{c === "off" ? t : <b>{t}</b>}{s && <small>{s}</small>}</li>
        ))}
      </ul>
    </div>
  );
}

// ---------- Revisi (A-04.2, A-04.8) ----------

/** Payload diratakan menjadi jalur field ("document.lines[0].quantity") agar perubahan terlihat per nilai. */
function flatten(v: unknown, path = "", out: Record<string, unknown> = {}): Record<string, unknown> {
  if (Array.isArray(v)) {
    if (!v.length) out[path] = [];
    v.forEach((x, i) => flatten(x, `${path}[${i}]`, out));
  } else if (v && typeof v === "object") {
    const e = Object.entries(v as Record<string, unknown>);
    if (!e.length) out[path] = {};
    for (const [k, x] of e) flatten(x, path ? `${path}.${k}` : k, out);
  } else {
    out[path] = v;
  }
  return out;
}

type Payload = { revision_no: number; source: string; payload_hash: string; fetched_at: string; payload: unknown };

function usePayload(doID: string, rev: number | null, onAuth: (e: unknown) => boolean) {
  const [p, setP] = useState<Payload | null>(null);
  const [err, setErr] = useState(false);
  useEffect(() => {
    if (rev == null) return;
    let live = true;
    setP(null);
    setErr(false);
    request<{ data: Payload }>("GET", `${DO_BASE}/${doID}/revisions/${rev}/payload`)
      .then((r) => { if (live) setP(r.data); })
      .catch((e) => { if (live && !onAuth(e)) setErr(true); });
    return () => { live = false; };
  }, [doID, rev, onAuth]);
  return { p, err };
}

function Revisions({ d, onAuth, onRaw }: { d: DODetail; onAuth: (e: unknown) => boolean; onRaw: () => void }) {
  const cur = d.revisions[0];
  const prev = d.revisions[1];
  const both = cur?.has_payload && prev?.has_payload;
  const a = usePayload(d.id, both ? cur.revision_no : null, onAuth);
  const b = usePayload(d.id, both ? prev.revision_no : null, onAuth);
  const diff = useMemo(() => {
    if (!a.p || !b.p) return null;
    const x = flatten(a.p.payload), y = flatten(b.p.payload);
    const keys = [...new Set([...Object.keys(y), ...Object.keys(x)])];
    return keys.filter((k) => JSON.stringify(x[k]) !== JSON.stringify(y[k])).map((k) => [k, y[k], x[k]] as const);
  }, [a.p, b.p]);
  const show = (v: unknown) => {
    if (v === undefined) return "—";
    const s = typeof v === "string" ? v : JSON.stringify(v);
    return s.length > 120 ? s.slice(0, 117) + "…" : s;
  };
  return (
    <>
      <div className="a-card" style={{ marginBottom: 16 }}>
        <div className="a-tbl-wrap">
          <table className="a-tbl d-tbl">
            <thead><tr><th>Rev</th><th>Terdeteksi</th><th>Perubahan</th><th>Status Accurate</th><th>payload_hash</th></tr></thead>
            <tbody>
              {d.revisions.map((r, i) => (
                <tr key={r.revision_no} className={i === 0 ? "sel" : undefined} style={{ cursor: "default" }}>
                  <td><b>{r.revision_no}</b>{i === 0 && <span className="sub">aktif</span>}</td>
                  <td className="nw">{fdty(r.detected_at)}</td>
                  <td>{CHANGE[r.change_type] ?? r.change_type}</td>
                  <td><span className="m-mono">{r.accurate_status ?? "—"}</span>{r.approval_status && <span className="sub">{r.approval_status}</span>}</td>
                  <td>{r.has_payload ? <span className="d-hash">{short(r.payload_hash)}</span> : <span className="a-sm">tidak ada payload</span>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div className="d-foot"><Icon id="i-info" /><span>Setiap revisi menghitung ulang target dari revisi aktif; ledger hanya memposting selisihnya (TD-07). Target per revisi tidak disimpan, jadi entri poin ada di tab Ledger.</span></div>
      </div>
      {both && (
        <div className="a-card">
          <div className="d-hd">
            <h2 className="a-h3">Revisi {cur.revision_no} dibanding revisi {prev.revision_no}</h2>
            <button type="button" className="a-btn gho sm" onClick={onRaw}><Icon id="i-doc" />Buka data mentah</button>
          </div>
          {a.err || b.err ? (
            <div className="d-bd"><p className="a-sm" style={{ margin: 0 }}>Data mentah tidak bisa dimuat.</p></div>
          ) : !diff ? (
            <div className="d-bd"><p className="a-sm" style={{ margin: 0 }}>Memuat…</p></div>
          ) : diff.length === 0 ? (
            <div className="d-bd"><p className="a-sm" style={{ margin: 0 }}>Isi kedua revisi sama.</p></div>
          ) : (
            <table className="a-tbl compact d-diff">
              <thead><tr><th style={{ width: 200 }}>Field</th><th>Revisi {prev.revision_no}</th><th>Revisi {cur.revision_no}</th></tr></thead>
              <tbody>
                {diff.map(([k, o, n]) => (
                  <tr key={k} style={{ cursor: "default" }}><td><span className="a-mono">{k}</span></td><td className="old">{show(o)}</td><td className="new">{show(n)}</td></tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      )}
    </>
  );
}

// ---------- Ledger (A-04.6) ----------

function source(r: LedgerRow): React.ReactNode {
  if (r.source_type === "MANUAL_ADJUSTMENT") return <>Adjustment manual{r.reason && <span className="sub">{r.reason}</span>}</>;
  return <>Mesin poin{r.related_document_no && <span className="sub"><span className="a-mono">{r.related_document_no}</span></span>}</>;
}

function Ledger({ d }: { d: DODetail }) {
  const a = d.accrual;
  return (
    <>
      <div className="a-card d-strip">
        <div><span className="a-xs">Target poin</span><b>{a ? fpts(a.target_points) : "—"}</b></div>
        <div><span className="a-xs">Tertunda</span><b>{a ? fpts(a.posted_pending) : "—"}</b></div>
        <div><span className="a-xs">Siap ditukar</span><b>{a ? fpts(a.posted_available) : "—"}</b></div>
        <div><span className="a-xs">Selisih target − ledger</span>
          <b className={a && a.delta_points === 0 ? "ok" : undefined}>{!a ? "—" : a.delta_points === 0 ? "0 · sesuai" : fsigned(a.delta_points)}</b>
        </div>
      </div>
      <div className="a-card">
        {d.ledger.length === 0 ? (
          <div className="a-empty"><Icon id="i-wallet" /><h3>Belum ada entri poin</h3><p>Entri muncul setelah mesin poin memposting poin untuk DO ini.</p></div>
        ) : (
          <div className="a-tbl-wrap">
            <table className="a-tbl compact d-tbl">
              <thead><tr><th>Waktu</th><th>Jenis entri</th><th>Bucket</th><th className="n">Poin</th><th>Sumber</th><th>Oleh</th></tr></thead>
              <tbody>
                {d.ledger.map((r) => (
                  <tr key={r.id} style={{ cursor: "default" }}>
                    <td className="nw">{fdty(r.created_at)}</td>
                    <td><span className="d-et">{r.entry_type}</span></td>
                    <td>{BUCKET[r.bucket] ?? r.bucket}</td>
                    <td className="n"><span className={r.points > 0 ? "d-pos" : r.points < 0 ? "d-neg" : undefined}>{fsigned(r.points)}</span></td>
                    <td>{source(r)}</td>
                    <td>{BY[r.created_by_type] ?? r.created_by_type}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        <div className="d-foot"><Icon id="i-lock" /><span>Entri ledger tidak pernah diubah atau dihapus. Koreksi selalu berupa entri baru. Urutan: terlama dulu, agar terbaca sebagai cerita DO ini.{a && a.manual_adjustment_points !== 0 ? ` Adjustment manual ${fsigned(a.manual_adjustment_points)} tidak dihitung sebagai posting mesin (RD-3).` : ""}</span></div>
      </div>
    </>
  );
}

// ---------- Dokumen terkait (A-04.7) ----------

function Docs({ d }: { d: DODetail }) {
  const c = d.calculation;
  const counted = new Set(d.evaluation?.returns ?? []);
  if (d.related_documents.length === 0) {
    return <div className="a-card"><div className="a-empty"><Icon id="i-doc" /><h3>Belum ada faktur atau retur</h3><p>Faktur dan retur yang menunjuk DO ini muncul di sini setelah disinkron dari Accurate.</p></div></div>;
  }
  return (
    <>
      <div className="a-card" style={{ marginBottom: 16 }}>
        <div className="a-tbl-wrap">
          <table className="a-tbl d-tbl">
            <thead><tr><th>Jenis</th><th>Nomor</th><th>Tanggal</th><th>Status</th><th>Pengaruh ke poin</th></tr></thead>
            <tbody>
              {d.related_documents.map((x) => (
                <tr key={x.type + x.number} style={{ cursor: "default" }}>
                  <td>{x.type === "SALES_INVOICE" ? "Faktur penjualan" : "Retur penjualan"}</td>
                  <td><span className="a-mono">{x.number}</span></td>
                  <td className="nw">{fdate(x.trans_date)}</td>
                  <td>{x.deleted_in_source ? <span className="a-st neu"><Icon id="i-x" />Dihapus di Accurate</span>
                    : x.type === "SALES_INVOICE" ? (x.is_paid ? <span className="a-st ok"><Icon id="i-check" />Lunas</span> : <span className="a-st wait"><Icon id="i-hourglass" />Belum lunas</span>)
                    : x.linked_by_admin ? "Ditautkan admin" : "Tercatat · referensi DO ini"}</td>
                  <td className="a-sm">{x.type === "SALES_INVOICE"
                    ? (x.total_amount ? `Total Rp${fmoney(x.total_amount)}` : "—")
                    : x.deleted_in_source ? "Tidak dihitung" : counted.has(x.number) ? "Dihitung pada evaluasi terakhir" : "Dihitung pada evaluasi berikutnya"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
      {c?.returned_amount && Number(c.returned_amount) !== 0 && (
        <div className="a-card" style={{ maxWidth: 640 }}>
          <div className="d-hd"><h2 className="a-h3">Perhitungan retur</h2><span className="a-xs">Dinilai dengan harga neto asli DO (OBD-31)</span></div>
          <dl className="d-calc">
            <div><dt>Nilai dihitung DO sebelum retur</dt><dd>{fmoney(c.eligible_before_returns)}</dd></div>
            <div><dt>Nilai retur</dt><dd>−{fmoney(c.returned_amount)}</dd></div>
            <div><dt>Nilai dihitung baru</dt><dd>{fmoney(c.eligible_amount)}</dd></div>
            <div className="tot"><dt>Target baru (× {Number(c.percentage).toLocaleString("id-ID")}%, dibulatkan ke bawah)</dt><dd>{fpts(c.target_points)} poin</dd></div>
          </dl>
        </div>
      )}
    </>
  );
}

// ---------- Data mentah (A-04.5) ----------

const TOKEN = /("(?:\\.|[^"\\])*")(\s*:)?|(-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)|\b(true|false|null)\b/g;
function JsonLine({ text }: { text: string }) {
  const out: React.ReactNode[] = [];
  let last = 0;
  for (const m of text.matchAll(TOKEN)) {
    if (m.index! > last) out.push(text.slice(last, m.index));
    if (m[1]) out.push(<span key={m.index} className={m[2] ? "k" : "s"}>{m[1]}</span>, m[2] ?? "");
    else out.push(<span key={m.index} className="n">{m[0]}</span>);
    last = m.index! + m[0].length;
  }
  out.push(text.slice(last));
  return <span className="l">{out}</span>;
}

function Raw({ d, onAuth, setToast }: { d: DODetail; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void }) {
  const revs = d.revisions.filter((r) => r.has_payload);
  const [sel, setSel] = useState<number | null>(revs[0]?.revision_no ?? null);
  const { p, err } = usePayload(d.id, sel, onAuth);
  const text = useMemo(() => (p ? JSON.stringify(p.payload, null, 2) : ""), [p]);
  if (!revs.length) {
    return <div className="a-card"><div className="a-empty"><Icon id="i-doc" /><h3>Tidak ada data mentah</h3><p>Revisi DO ini tidak menyimpan payload, misalnya karena DO terhapus di Accurate.</p></div></div>;
  }
  return (
    <>
      <div className="d-raw">
        <div className="a-card">
          <div className="d-hd"><h2 className="a-h3">Revisi</h2></div>
          <ul className="d-revs">
            {revs.map((r) => (
              <li key={r.revision_no} className={sel === r.revision_no ? "on" : undefined}>
                <button type="button" aria-pressed={sel === r.revision_no} onClick={() => setSel(r.revision_no)}>
                  Revisi {r.revision_no}<small>{fdty(r.detected_at)}</small>
                </button>
              </li>
            ))}
          </ul>
        </div>
        <div className="a-card">
          <div className="d-hd">
            <span className="a-xs" style={{ flex: 1 }}>{p ? <>Sumber {p.source === "FIXTURE" ? "data contoh" : "Accurate"} · diambil {fdty(p.fetched_at)} · hash <span className="d-hash">{short(p.payload_hash)}</span></> : "Memuat…"}</span>
            <button type="button" className="a-btn gho sm" disabled={!p}
              onClick={() => navigator.clipboard.writeText(text).then(() => setToast({ text: "JSON disalin." }), () => setToast({ text: "JSON tidak bisa disalin.", err: true }))}>
              <Icon id="i-copy" />Salin JSON
            </button>
          </div>
          {err ? <div className="d-bd"><p className="a-sm" style={{ margin: 0 }}>Data mentah tidak bisa dimuat.</p></div>
            : p && <pre className="d-code" aria-label={`Payload JSON revisi ${p.revision_no}`}>{text.split("\n").map((l, i) => <JsonLine key={i} text={l} />)}</pre>}
        </div>
      </div>
      <p className="a-xs" style={{ marginTop: 10 }}>Payload disimpan apa adanya untuk setiap revisi sebagai jejak audit. Hanya baca; setiap pembukaan tercatat di audit log.</p>
    </>
  );
}

// ---------- Audit ----------

type AuditRow = { id: string; occurred_at: string; actor_type: string; actor: { name: string } | null; action: string };

function Audit({ id, onAuth }: { id: string; onAuth: (e: unknown) => boolean }) {
  const [rows, setRows] = useState<AuditRow[] | null>(null);
  const [err, setErr] = useState(false);
  useEffect(() => {
    let live = true;
    request<{ data: AuditRow[] }>("GET", `/api/bff/audit-logs?entity_type=delivery_order&entity_id=${id}&limit=50`)
      .then((r) => { if (live) setRows(r.data); })
      .catch((e) => { if (live && !onAuth(e)) setErr(true); });
    return () => { live = false; };
  }, [id, onAuth]);
  if (err) return <div className="a-card"><div className="a-empty"><Icon id="i-alert" /><h3>Audit log tidak bisa dimuat</h3></div></div>;
  if (!rows) return <p className="a-sm">Memuat…</p>;
  if (!rows.length) return <div className="a-card"><div className="a-empty"><Icon id="i-shield" /><h3>Belum ada aksi admin</h3><p>Simulasi, sinkron ulang, proses ulang, abaikan, dan pembukaan data mentah DO ini tercatat di sini.</p></div></div>;
  return (
    <div className="a-card">
      <div className="a-tbl-wrap">
        <table className="a-tbl compact d-tbl">
          <thead><tr><th>Waktu</th><th>Aksi</th><th>Oleh</th></tr></thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.id} style={{ cursor: "default" }}>
                <td className="nw">{fdty(r.occurred_at)}</td>
                <td>{AUDIT_ACTION[r.action] ?? <span className="a-mono">{r.action}</span>}</td>
                <td>{r.actor?.name ?? BY[r.actor_type] ?? r.actor_type}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="d-foot"><Icon id="i-info" /><span>50 aksi terbaru. Riwayat lengkap ada di Audit log.</span></div>
    </div>
  );
}

// ---------- Simulasi (A-04.3) ----------

function SimulateDialog({ d, onAuth, onClose }: { d: DODetail; onAuth: (e: unknown) => boolean; onClose: () => void }) {
  const [s, setS] = useState<Simulation | null>(null);
  const [err, setErr] = useState<string | null>(null);
  // Satu simulasi per dialog: setiap POST tercatat di audit log, jadi efek ganda (StrictMode) tidak boleh mengirim dua kali.
  const sent = useRef(false);
  useEffect(() => {
    if (sent.current) return;
    sent.current = true;
    request<{ data: Simulation }>("POST", `${DO_BASE}/${d.id}/simulate`)
      .then((r) => setS(r.data))
      .catch((e) => { if (!onAuth(e)) setErr(trxErr(e)); });
  }, [d.id, onAuth]);
  const rev = d.revisions[0];
  const issue = s?.issues[0];
  return (
    <Frame title={`Hasil simulasi ${d.do_number}`} width={520} onClose={onClose}
      foot={<button type="button" className="a-btn sec" onClick={onClose}>Tutup</button>}>
      {err ? <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{err}</span></div> : !s ? <p>Menghitung…</p> : (
        <>
          <p>Dihitung ulang dari revisi {d.revision_no}{rev ? ` (${fdty(rev.detected_at)})` : ""} dengan aturan poin yang tercatat saat DO pertama diproses (TD-10).</p>
          <dl className="d-calc" style={{ padding: 0, margin: 0 }}>
            <div><dt>Target poin hasil simulasi</dt><dd>{fpts(s.target_points)}</dd></div>
            <div><dt>Sudah diposting mesin di ledger</dt><dd>{fpts(s.engine_posted_points)}</dd></div>
            <div className="tot"><dt>Selisih</dt><dd>{fsigned(s.delta_points)}</dd></div>
          </dl>
          {s.outcome === "NEEDS_REVIEW" ? (
            <div className="a-note warn"><Icon id="i-alert" /><span><b>DO masih Perlu ditinjau{issue ? `: ${issueText(issue.code, issue.detail, issue.line)}` : ""}.</b> Poin dibekukan sampai kasusnya selesai.</span></div>
          ) : s.delta_points === 0 ? (
            <div className="a-note ok"><Icon id="i-check-circle" /><span><b>Ledger sudah sesuai.</b> Tidak ada yang perlu diposting.</span></div>
          ) : (
            <div className="a-note info"><Icon id="i-info" /><span><b>Ada selisih {fsigned(s.delta_points)} poin{s.bucket ? ` di bucket ${BUCKET[s.bucket]}` : ""}.</b> Mesin memposting selisih ini pada evaluasi berikutnya (Proses ulang). Penyebab umum: data DO, faktur, atau retur berubah sejak evaluasi terakhir.</span></div>
          )}
          <p style={{ fontSize: 13, lineHeight: "18px" }}>Simulasi tidak mengubah poin dan tidak membuat entri ledger. Yang tercatat hanya di audit log: siapa menjalankan dan kapan.</p>
        </>
      )}
    </Frame>
  );
}

// ---------- Adjustment (A-04.4) ----------

type Reason = { code: string; label: string; requires_note: boolean };

function AdjustDialog({ d, onAuth, onClose, onDone }: { d: DODetail; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void }) {
  const [sign, setSign] = useState<1 | -1>(1);
  const [amount, setAmount] = useState("");
  const [reasons, setReasons] = useState<Reason[] | null>(null);
  const [code, setCode] = useState("");
  const [note, setNote] = useState("");
  const [touched, setTouched] = useState(false);
  const { send, sending, error, fields } = useSubmit(`${DO_BASE}/${d.id}/adjustments`, onAuth, "POST", trxErr);
  useEffect(() => {
    request<{ data: Reason[] }>("GET", "/api/bff/reason-codes?context=MANUAL_ADJUSTMENT")
      .then((r) => setReasons(r.data))
      .catch((e) => { if (!onAuth(e)) setReasons([]); });
  }, [onAuth]);
  const reason = reasons?.find((r) => r.code === code);
  const n = /^\d+$/.test(amount) ? Number(amount) : NaN;
  const pts = Number.isFinite(n) ? sign * n : 0;
  const a = d.accrual!;
  const now = a.engine_posted_points + a.manual_adjustment_points;
  const bal = d.member_available_points ?? 0;
  const amountErr = fields.points ?? (touched && !(n > 0) ? "REQUIRED" : undefined);
  const codeErr = fields.reason_code ?? (touched && !code ? "REQUIRED" : undefined);
  const noteLen = note.trim().length;
  const noteErr = fields.note ?? (touched && reason?.requires_note ? (noteLen === 0 ? "REQUIRED" : noteLen < 5 ? "TOO_SHORT" : undefined) : undefined);
  const over = sign < 0 && n > bal;

  async function submit() {
    setTouched(true);
    if (!(n > 0) || !code || (reason?.requires_note && noteLen < 5) || over) return;
    const r = await send({ points: pts, bucket: d.adjustment_bucket ?? "AVAILABLE", reason_code: code, note: note.trim() || null });
    if (r.ok) onDone();
  }

  return (
    <Frame title={`Ajukan adjustment untuk ${d.do_number}`} width={600} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" onClick={submit} disabled={sending}>{sending ? "Mengirim…" : "Ajukan adjustment"}</button>
      </>}>
      <div className="a-note warn"><Icon id="i-alert" /><span>Jika penyebabnya bisa dicatat di Accurate (edit DO atau buat retur), lakukan di Accurate. Sistem menghitung ulang otomatis dan jejaknya lebih lengkap.</span></div>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
      <div className="d-row2">
        <div className="a-field">
          <label id="adj-k">Jenis</label>
          <div className="d-seg" role="radiogroup" aria-labelledby="adj-k">
            <button type="button" role="radio" aria-checked={sign === 1} onClick={() => setSign(1)}>Tambah</button>
            <button type="button" role="radio" aria-checked={sign === -1} onClick={() => setSign(-1)}>Kurangi</button>
          </div>
        </div>
        <div className="a-field">
          <label htmlFor="adj-n">Jumlah poin <span className="req">*</span></label>
          <div className={"a-in d-in-n" + (amountErr || over ? " err" : "")}>
            <input id="adj-n" inputMode="numeric" value={amount} onChange={(e) => setAmount(e.target.value.replace(/\D/g, "").slice(0, 12))} />
            <span className="a-xs" style={{ marginLeft: 8 }}>poin</span>
          </div>
          {over ? <span className="hint err"><Icon id="i-alert" />Melebihi saldo siap ditukar member ({fpts(bal)}).</span> : <Hint code={amountErr} />}
        </div>
      </div>
      <div className="a-field">
        <label htmlFor="adj-r">Alasan <span className="req">*</span></label>
        <div className={"a-in" + (codeErr ? " err" : "")}>
          <select id="adj-r" value={code} onChange={(e) => setCode(e.target.value)} disabled={!reasons}>
            <option value="">{!reasons ? "Memuat…" : reasons.length ? "Pilih alasan" : "Belum ada kode alasan di Konfigurasi sistem"}</option>
            {reasons?.map((r) => <option key={r.code} value={r.code}>{r.label}</option>)}
          </select>
          <Icon id="i-chev-d" />
        </div>
        <Hint code={codeErr} />
      </div>
      <div className="a-field">
        <label htmlFor="adj-t">Penjelasan {reason?.requires_note && <span className="req">*</span>}</label>
        <div className={"a-in area" + (noteErr ? " err" : "")} style={{ minHeight: 56 }}>
          <textarea id="adj-t" value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} />
        </div>
        <Hint code={noteErr} text="Tercatat di audit log. Member hanya melihat &quot;Dikoreksi&quot; dengan alasan umum." />
      </div>
      <div className="d-prev">
        <Icon id="i-receipt" /><span style={{ flex: 1 }}>Poin DO ini</span>
        <span className="from">{fpts(now)}</span><Icon id="i-chev-r" /><b>{fpts(now + pts)}</b>
        <span className="a-st ok">Siap ditukar</span>
      </div>
      <p className="a-sm" style={{ margin: 0 }}>Saldo siap ditukar {d.member?.name ?? "member"}: {fpts(bal)} → {fpts(bal + pts)}.</p>
      <div className="a-note info"><Icon id="i-shield" /><span>Diteruskan ke <b>approver kedua</b>. Anda tidak bisa menyetujui pengajuan sendiri.</span></div>
    </Frame>
  );
}
