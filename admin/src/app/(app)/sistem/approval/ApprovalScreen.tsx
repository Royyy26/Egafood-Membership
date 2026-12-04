"use client";

// A-29 Approval: kotak masuk maker-checker (dokumen 31). Tiga tab dari backend (AP-1): Menunggu saya (terlama dulu),
// Diajukan saya, Riwayat (terbaru diputuskan dulu, bawaan 30 hari terakhir). Perbandingan pengajuan yang menunggu
// dihitung dari data saat ini; pengajuan yang sudah selesai memakai salinan saat ditutup (AP-5).
import Link from "next/link";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { isApiError, request } from "@/lib/client/api";
import {
  type AdminRef, type CompanyRef, EmptyCard, errText, fdate, fdty, FilterSelect, Frame, Hint, num, type Option, reasonErr,
  type Toast, useAuthFail, useSubmit, useToast,
} from "../../accurate/common";
import { ACTIVATION_BASIS, addDays, approvalHref, EXPIRY, notifyApprovals, rpText, PROGRAM_FIELD, VALUE_SOURCE } from "../../poin/common";
import { fsigned, notifyReview, trxErr } from "../../transaksi/common";
import { useCategoryNames } from "@/lib/client/categories";
import { SkeletonRows, SkeletonCard } from "@/components/ui";

const BASE = "/api/bff/approvals";
const PAGE_SIZE = 50;

type Status = "PENDING" | "EXECUTED" | "REJECTED" | "CANCELLED";
type Tab = "TO_DECIDE" | "MINE" | "HISTORY";
type DiffItem = { field: string; before: unknown; after: unknown };
type Approval = {
  id: string; action_type: string; status: Status; summary: string; company: CompanyRef | null;
  entity: { type: string; id: string } | null; payload: Record<string, unknown> | null; diff: DiffItem[] | null;
  maker: AdminRef; maker_note: string | null; checker: AdminRef | null; checker_note: string | null;
  created_at: string; decided_at: string | null; can_decide: boolean; checker_permission: string;
  cancelled_by: "MAKER" | "SYSTEM" | null; cancel_reason: string | null;
};
type Meta = { page: number; page_size: number; total: number; counts: { TO_DECIDE: number; MINE_PENDING: number } };
type Page = { data: Approval[]; meta: Meta };

// Label jenis (AP-12). Jenis baru yang belum punya label tampil dengan kodenya.
export const TYPE: Record<string, string> = {
  POINT_ADJUSTMENT: "Adjustment poin", DO_POINT_ADJUSTMENT: "Adjustment poin faktur", UNMAPPING: "Lepas mapping",
  POINT_RULE_CHANGE: "Aturan poin", BULK_PENDING_REVERSAL: "Pembatalan poin tertunda massal",
  MAPPING_CLAIM_ABOVE_THRESHOLD: "Klaim mapping di atas ambang", DATABASE_ACTIVATION: "Aktivasi database",
  DATABASE_DEACTIVATION: "Nonaktifkan database", DATABASE_RESYNC_RANGE: "Sinkron ulang rentang",
  ACCURATE_ACCOUNT_DISCONNECT: "Putuskan akun Accurate", DO_REVIEW_IGNORE: "Abaikan faktur berpoin", RETURN_LINK: "Tautkan retur",
  PROGRAM_CHANGE: "Program", ELIGIBLE_PRODUCTS_CHANGE: "Produk program",
};
const typeLabel = (t: string) => TYPE[t] ?? t;

const TABS: [Tab, string][] = [["TO_DECIDE", "Menunggu saya"], ["MINE", "Diajukan saya"], ["HISTORY", "Riwayat"]];
const RESULT: Option<"" | Status>[] = [["", "Semua"], ["EXECUTED", "Disetujui"], ["REJECTED", "Ditolak"], ["CANCELLED", "Dibatalkan"]];
const RANGE: Option<string>[] = [["30", "30 hari terakhir"], ["7", "7 hari terakhir"], ["90", "90 hari terakhir"], ["", "Semua"]];

const STS: Record<Status, [string, string, string]> = {
  PENDING: ["wait", "i-hourglass", "Menunggu"], EXECUTED: ["ok", "i-check", "Disetujui"],
  REJECTED: ["err", "i-x", "Ditolak"], CANCELLED: ["neu", "i-x", "Dibatalkan"],
};
function StatusChip({ s }: { s: Status }) {
  const [c, i, t] = STS[s];
  return <span className={"a-st " + c}><Icon id={i} />{t}</span>;
}

const localDay = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
const daysAgo = (n: number) => { const d = new Date(); d.setDate(d.getDate() - n + 1); return localDay(d); };

/** Umur pengajuan: "15 menit", "2 jam", "3 hari". */
function fage(s: string): string {
  const m = Math.max(1, Math.round((Date.now() - Date.parse(s)) / 60000));
  if (m < 60) return `${m} menit`;
  const h = Math.round(m / 60);
  if (h < 24) return `${h} jam`;
  return `${Math.round(h / 24)} hari`;
}

function decidedBy(a: Approval): string {
  if (a.status === "CANCELLED") return a.cancelled_by === "SYSTEM" ? `Sistem · ${(a.cancel_reason ?? "otomatis").toLowerCase()}` : "Dibatalkan pengaju";
  return a.checker?.name ?? "";
}

// ---------- perbandingan (dokumen 31 §3 keputusan 7, AP-10) ----------

const FIELD: Record<string, string> = {
  member_available_points: "Poin siap ditukar member", do_manual_adjustment_points: "Adjustment manual faktur",
  integration_status: "Status integrasi", sync_interval_minutes: "Jadwal sinkron", backfill_from_date: "Ambil dokumen sejak",
  processing_status: "Status poin faktur", frozen_points: "Poin dibekukan", delivery_order: "Faktur asal", do_target_points: "Poin faktur",
  point_processing_status: "Perhitungan poin", range: "Rentang tanggal", connection_status: "Status koneksi",
  active_databases_stopped: "Database aktif yang berhenti", review_reason: "Alasan tinjauan",
  general_rupiah_per_point: "Rupiah per poin · umum", ...PROGRAM_FIELD,
};
const ENUM: Record<string, string> = {
  ACTIVE: "Aktif", INACTIVE: "Nonaktif", NEW: "Baru", PAUSED: "Dijeda", RUNNING: "Berjalan", CONNECTED: "Terhubung",
  DISCONNECTED: "Terputus", DRAFT: "Draf", ENDED: "Berakhir", NEEDS_REVIEW: "Perlu ditinjau", IGNORED: "Diabaikan",
  SELECTED: "Produk program", NOT_SELECTED: "Bukan produk program",
  ...Object.fromEntries(Object.entries(ACTIVATION_BASIS).map(([k, v]) => [k, v[0]])), ...VALUE_SOURCE, ...EXPIRY,
};

function fieldLabel(f: string, a: Approval, CATEGORY: Record<string, string>): React.ReactNode {
  if (f.startsWith("item:")) return f.slice(5);
  if (f.startsWith("categories.")) return CATEGORY[f.slice(11)] ?? <span className="a-mono">{f}</span>;
  if (a.action_type === "POINT_RULE_CHANGE" && f === "effective_from") return "Berlaku untuk faktur mulai";
  if (a.action_type === "PROGRAM_CHANGE" && f === "status") return "Status program";
  return FIELD[f] ?? <span className="a-mono">{f}</span>;
}

function fval(f: string, v: unknown): React.ReactNode {
  const pct = f === "general_rupiah_per_point" || f.startsWith("categories.");
  if (v == null || v === "") return pct ? "ikut umum" : "—";
  if (pct) return rpText(String(v));
  if (typeof v === "boolean") return v ? "Ya" : "Tidak";
  if (typeof v === "number") {
    if (f === "sync_interval_minutes") return `Setiap ${v} menit`;
    if (f.endsWith("_days")) return `${num.format(v)} hari`;
    if (f === "expiry_months") return `${v} bulan`;
    if (f.endsWith("_points")) return v < 0 ? fsigned(v) : num.format(v);
    return num.format(v);
  }
  if (typeof v === "string") {
    if (/^\d{4}-\d{2}-\d{2}$/.test(v)) return fdate(v);
    if (f === "status" && v === "ACTIVE") return "Berlaku";
    return ENUM[v] ?? v;
  }
  if (typeof v === "object" && v && "from" in v && "to" in v) {
    const r = v as { from: string; to: string };
    return `${fdate(r.from)} – ${fdate(r.to)}`;
  }
  return <span className="a-mono">{JSON.stringify(v)}</span>;
}

const same = (a: unknown, b: unknown) => JSON.stringify(a ?? null) === JSON.stringify(b ?? null);

function DiffTable({ a }: { a: Approval }) {
  const CATEGORY = useCategoryNames();
  const rows = a.diff ?? [];
  const pending = a.status === "PENDING";
  const vn = typeof a.payload?.version_no === "number" ? (a.payload.version_no as number) : null;
  const cols = a.action_type === "POINT_RULE_CHANGE" && vn && vn > 1
    ? [`Versi ${vn - 1}`, pending ? `Versi ${vn}` : "Diajukan"]
    : pending ? ["Sekarang", "Setelah disetujui"] : ["Sebelumnya", "Diajukan"];
  if (!rows.length) {
    return <p className="a-sm m0">{pending ? "Tidak ada perbandingan untuk pengajuan ini." : "Tidak ada salinan perbandingan untuk pengajuan ini."}</p>;
  }
  return (
    <>
      <table className="q-diff">
        <thead><tr><th>Data</th><th className="n">{cols[0]}</th><th className="n">{cols[1]}</th></tr></thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.field} className={same(r.before, r.after) ? "same" : undefined}>
              <td>{fieldLabel(r.field, a, CATEGORY)}</td>
              <td className="n old">{fval(r.field, r.before)}</td>
              <td className="n new">{fval(r.field, r.after)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="q-src">{pending ? "Dihitung dari data saat ini, bukan saat diajukan." : "Salinan saat pengajuan ditutup."}</p>
    </>
  );
}

// ---------- objek dan dampak ----------

function entityLink(a: Approval): { icon: string; title: string; href: string; go: string } | null {
  const e = a.entity;
  const co = a.company?.name ?? "Semua perusahaan";
  if (!e) return null;
  switch (e.type) {
    case "delivery_order": return { icon: "i-receipt", title: "Faktur", href: `/transaksi/do/${e.id}`, go: "Buka faktur" };
    case "accurate_database":
      return a.action_type === "ELIGIBLE_PRODUCTS_CHANGE"
        ? { icon: "i-wallet", title: `Produk program ${co}`, href: `/poin/produk-program?database_id=${e.id}`, go: "Buka produk program" }
        : { icon: "i-server", title: co, href: `/accurate/database/${e.id}`, go: "Buka database" };
    case "accurate_account": return { icon: "i-link", title: "Akun Accurate", href: "/accurate/koneksi", go: "Buka koneksi akun" };
    case "loyalty_program":
      return a.action_type === "POINT_RULE_CHANGE"
        ? { icon: "i-wallet", title: "Aturan poin", href: `/poin/aturan?program_id=${e.id}`, go: "Buka aturan poin" }
        : { icon: "i-wallet", title: "Pengaturan program", href: `/poin/pengaturan?program_id=${e.id}`, go: "Buka pengaturan poin" };
    case "sales_return": {
      // Retur belum punya halaman sendiri (dokumen 31 §3 keputusan 12): tautan ke DO asal di payload.
      const doId = typeof a.payload?.delivery_order_id === "string" ? a.payload.delivery_order_id : null;
      return doId ? { icon: "i-receipt", title: "Faktur asal retur", href: `/transaksi/do/${doId}`, go: "Buka faktur" }
        : { icon: "i-receipt", title: "Retur", href: "/transaksi/perlu-ditinjau", go: "Buka Perlu ditinjau" };
    }
  }
  return null;
}

function Impact({ a }: { a: Approval }) {
  const p = a.payload ?? {};
  const since = typeof p.backfill_from_date === "string" ? ` sejak ${fdate(p.backfill_from_date)}` : "";
  let items: [string, React.ReactNode][] = [];
  switch (a.action_type) {
    case "DATABASE_ACTIVATION":
      items = [
        ["i-server", `Sistem membuka sesi database ini di Accurate, lalu menyinkronkan customer, item, faktur, dan retur${since}.`],
        ["i-wallet", <><b>Belum ada poin.</b> Perhitungan poin tetap dijeda sampai produk program database ini disetujui dan perhitungan poin dinyalakan.</>],
      ];
      break;
    case "DATABASE_DEACTIVATION":
      items = [
        ["i-refresh", "Sinkron berhenti. Faktur baru tidak diproses sampai diaktifkan lagi."],
        ["i-wallet", "Poin siap ditukar member tidak berubah."],
        ["i-server", "Data yang sudah tersimpan tetap ada. Saat diaktifkan lagi, sinkron melanjutkan dari titik terakhir."],
      ];
      break;
    case "DATABASE_RESYNC_RANGE":
      items = [["i-refresh", "Dokumen pada rentang ini diambil ulang dari Accurate. Faktur yang berubah dihitung ulang."]];
      break;
    case "ACCURATE_ACCOUNT_DISCONNECT":
      items = [["i-wifi-off", "Sinkron semua database yang memakai akun ini berhenti sampai akun dihubungkan lagi."]];
      break;
    case "POINT_RULE_CHANGE":
      items = [
        ["i-receipt", <>Berlaku untuk faktur bertanggal mulai <b>{typeof p.effective_from === "string" ? fdate(p.effective_from) : "—"}</b>.</>],
        ["i-info", "Faktur yang sudah dihitung tidak berubah. Versi sebelumnya berakhir sehari sebelum versi ini berlaku."],
      ];
      break;
    case "ELIGIBLE_PRODUCTS_CHANGE":
      items = [["i-receipt", <>Berlaku untuk faktur bertanggal mulai <b>{typeof p.effective_from === "string" ? fdate(p.effective_from) : "—"}</b>. Faktur sebelumnya tetap dihitung dengan produk program pada tanggal fakturnya.</>]];
      break;
    case "PROGRAM_CHANGE":
      items = p.activate
        ? [["i-check-circle", "Program berstatus Berlaku. Kode, tanggal mulai, aktivasi poin, masa tunggu, klaim transaksi lama, dan sumber nilai terkunci."],
          ["i-receipt", "Faktur dalam periode program di database yang perhitungan poinnya berjalan dihitung ulang."]]
        : [["i-info", "Perubahan masa berlaku poin hanya berlaku untuk poin yang menjadi siap ditukar setelah disetujui."]];
      break;
  }
  if (!items.length) return null;
  return (
    <Sec t="Setelah disetujui">
      <ul className="b-imp">{items.map(([i, t], k) => <li key={k}><Icon id={i} /><span>{t}</span></li>)}</ul>
    </Sec>
  );
}

/** Batas waktu pengajuan aturan dan program (PP-2): batal otomatis setelah tanggal berlakunya lewat. */
function deadline(a: Approval): string | null {
  const p = a.payload ?? {};
  if (a.action_type === "POINT_RULE_CHANGE" && typeof p.effective_from === "string") return addDays(p.effective_from, -1);
  const ch = p.changes as Record<string, unknown> | undefined;
  if (a.action_type === "PROGRAM_CHANGE" && !p.activate && typeof ch?.effective_to === "string") return ch.effective_to;
  return null;
}

function Sec({ t, children }: { t?: string; children: React.ReactNode }) {
  return <div className="a-sec">{t && <span className="a-xs">{t}</span>}{children}</div>;
}

// ---------- layar ----------

export function ApprovalScreen({ meId, linkId }: { meId: string; linkId: string | null }) {
  const fail = useAuthFail();
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [toastEl, setToast] = useToast();
  const [tab, setTab] = useState<Tab>("TO_DECIDE");
  const [type, setType] = useState("");
  const [db, setDb] = useState("");
  const [result, setResult] = useState<"" | Status>("");
  const [range, setRange] = useState("30");
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [data, setData] = useState<Page | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [sel, setSel] = useState<string | null>(linkId);
  // Pengajuan dari tautan langsung tetap terbuka walau tidak ada di halaman daftar ini.
  const [pinned, setPinned] = useState<string | null>(linkId);

  useEffect(() => setDb(scope ?? ""), [scope]);
  useEffect(() => setPage(1), [tab, type, db, result, range]);

  // Tautan langsung: tab dipilih dari status pengajuan itu (dokumen 31 §4.3).
  useEffect(() => {
    if (!linkId) return;
    let live = true;
    request<{ data: Approval }>("GET", `${BASE}/${linkId}`)
      .then((r) => {
        if (!live) return;
        const a = r.data;
        setTab(a.status === "PENDING" && a.can_decide ? "TO_DECIDE" : a.maker.id === meId ? "MINE" : a.status === "PENDING" ? "TO_DECIDE" : "HISTORY");
      })
      .catch((e) => { if (live && !fail(e)) { setPinned(null); setSel(null); setToast({ text: approvalErr(e), err: true }); } });
    return () => { live = false; };
  }, [linkId, meId, fail, setToast]);

  useEffect(() => {
    let live = true;
    const u = new URLSearchParams({ tab, page: String(page), page_size: String(PAGE_SIZE) });
    if (type) u.set("action_type", type);
    if (db) u.set("database_id", db);
    if (tab === "HISTORY") {
      if (result) u.set("status", result);
      if (range) u.set("decided_from", daysAgo(Number(range)));
    }
    setError(null);
    request<Page>("GET", `${BASE}?${u}`)
      .then((r) => { if (live) setData(r); })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); });
    return () => { live = false; };
  }, [tab, type, db, result, range, page, reload, fail]);

  const rows = useMemo(() => data?.data ?? [], [data]);
  useEffect(() => {
    if (!data) return;
    setSel((s) => (s && (rows.some((r) => r.id === s) || s === pinned) ? s : rows[0]?.id ?? null));
  }, [data, rows, pinned]);

  // Alamat mengikuti pengajuan yang dibuka agar bisa dibagikan (AP-7).
  useEffect(() => {
    window.history.replaceState(null, "", sel ? `?id=${sel}` : window.location.pathname);
  }, [sel]);

  const changed = useCallback(() => {
    notifyApprovals();
    notifyReview();
    setPinned(null);
    setReload((n) => n + 1);
  }, []);

  function pickTab(t: Tab) {
    setTab(t);
    setPinned(null);
    setSel(null);
    setData(null);
  }

  const meta = data?.meta;
  const typeOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...Object.entries(TYPE).map(([k, v]) => [k, v] as Option<string>)], []);
  const dbOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...dbs.map((d) => [d.database_id, d.name] as Option<string>)], [dbs]);
  const hist = tab === "HISTORY";
  const mine = tab === "MINE";
  const filtered = !!type || !!db || (hist && (!!result || range !== "30"));

  const left = (
    <>
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Approval</h1>
          <p className="a-sm">Aksi sensitif yang menunggu persetujuan admin kedua. Data diperiksa ulang saat disetujui.</p>
        </div>
      </div>
      <div className="a-tabs" role="tablist" aria-label="Kelompok pengajuan">
        {TABS.map(([v, t]) => {
          const n = v === "TO_DECIDE" ? meta?.counts.TO_DECIDE : v === "MINE" ? meta?.counts.MINE_PENDING : undefined;
          return (
            <button key={v} type="button" role="tab" aria-selected={tab === v} onClick={() => pickTab(v)}>
              {t}{!!n && <span className="n">{num.format(n)}</span>}
            </button>
          );
        })}
      </div>
      <div className="a-filters mb12">
        {hist && <FilterSelect label="Hasil" value={result} options={RESULT} onChange={setResult} />}
        <FilterSelect label="Jenis" value={type} options={typeOpts} onChange={setType} />
        <FilterSelect label="Perusahaan" value={db} options={dbOpts} onChange={setDb} />
        {hist && <FilterSelect label="Diputuskan" value={range} options={RANGE} onChange={setRange} />}
      </div>
      {error ? (
        <EmptyCard icon="i-alert" title="Daftar pengajuan tidak bisa dimuat" text={error}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => setReload((n) => n + 1)}><Icon id="i-refresh" />Coba lagi</button></div>
        </EmptyCard>
      ) : data && rows.length === 0 ? (
        <div className="a-card m-tblcard" style={{ display: "grid", placeItems: "center" }}>
          <div className="a-empty">
            <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-bell" /></svg>
            {filtered ? (
              <><h3>Tidak ada pengajuan dengan filter ini</h3><p>Ubah jenis, perusahaan, atau rentang tanggal untuk melihat pengajuan lain.</p></>
            ) : tab === "TO_DECIDE" ? (
              <><h3>Tidak ada yang menunggu keputusan Anda</h3><p>Pengajuan baru yang bisa Anda setujui akan muncul di sini dan di badge menu Approval. Pengajuan yang sudah selesai ada di Riwayat.</p></>
            ) : mine ? (
              <><h3>Belum ada pengajuan dari Anda</h3><p>Aksi sensitif yang Anda ajukan dari layar lain muncul di sini sampai diputuskan.</p></>
            ) : (
              <><h3>Belum ada pengajuan yang selesai</h3><p>Pengajuan yang disetujui, ditolak, atau dibatalkan dalam rentang ini muncul di sini.</p></>
            )}
          </div>
        </div>
      ) : (
        <div className="a-card m-tblcard">
          <div className="a-tbl-wrap">
            <table className="a-tbl c-tbl m-tbl">
              <thead><tr>
                <th style={{ width: 132 }}>{hist ? "Diputuskan" : "Diajukan"}</th>
                <th style={{ width: hist ? 150 : 170 }}>Jenis</th>
                <th>Ringkasan · perusahaan</th>
                <th style={{ width: hist ? 170 : mine ? 150 : 130 }}>{hist ? "Hasil" : mine ? "Status" : "Pengaju"}</th>
              </tr></thead>
              <tbody>
                {!data && <SkeletonRows cols={4} label="Memuat pengajuan…" />}
                {rows.map((r) => {
                  const on = r.id === sel;
                  return (
                    <tr key={r.id} className={on ? "sel" : undefined} aria-selected={on} tabIndex={0}
                      onClick={() => setSel(r.id)} onKeyDown={(e) => e.key === "Enter" && setSel(r.id)}>
                      <td className="nw">{fdty(hist ? r.decided_at : r.created_at)}
                        {r.status === "PENDING" && <span className="sub c-zero">menunggu {fage(r.created_at)}</span>}</td>
                      <td>{typeLabel(r.action_type)}</td>
                      <td><b style={{ whiteSpace: "normal" }}>{r.summary}</b><span className="sub">{r.company?.name ?? <span className="c-zero">Semua perusahaan</span>}</span></td>
                      {hist || mine ? (
                        <td><span className="m-st"><StatusChip s={r.status} />{r.status !== "PENDING" && <span className="sub c-zero">{decidedBy(r)}{mine && r.decided_at ? ` · ${fdate(r.decided_at)}` : ""}</span>}</span></td>
                      ) : <td className="nw">{r.maker.name}</td>}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <div className="a-tbl-ft">
            <span>{meta ? `${num.format(meta.total)} pengajuan${hist && range ? ` · ${RANGE.find((x) => x[0] === range)![1].toLowerCase()}` : ""}` : ""}</span>
            <span className="a-sp" />
            <span>{hist ? "Urut: terbaru diputuskan" : mine ? "Urut: menunggu dulu, terbaru dulu" : "Urut: terlama dulu"}</span>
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

  if (!sel) return <div className="m-page">{left}</div>;
  return (
    <div className="m-split q-wide">
      <div className="m-left">{left}</div>
      <Panel key={sel} id={sel} meId={meId} onAuth={fail} setToast={setToast} onChanged={changed}
        onClose={() => { setPinned(null); setSel(null); }} />
    </div>
  );
}

// ---------- panel ----------

/** Penyebab gagal dijalankan dalam bahasa admin (dokumen 31 §3 keputusan 9). */
function approvalErr(e: unknown): string {
  if (!isApiError(e)) return errText(e);
  switch (e.code) {
    case "MAKER_CANNOT_APPROVE": return "Pengajuan Anda sendiri tidak bisa Anda setujui.";
    case "RULE_DATE_PASSED": return "tanggal berlakunya sudah lewat";
    case "RULE_AFTER_END": return "ada versi aturan yang berlaku setelah tanggal berakhir program";
    case "PROGRAM_OVERLAP": return "periode program bertumpuk dengan program lain";
    case "PROGRAM_NOT_READY": return "program belum siap diberlakukan";
    case "INSUFFICIENT_BALANCE": return trxErr(e).replace(/\.$/, "");
    case "STATE_CONFLICT": return e.reason ? trxErr(e).replace(/\.$/, "") : "datanya sudah berubah sejak diajukan";
    case "NOT_FOUND": return "Pengajuan tidak ditemukan atau di luar cakupan data Anda.";
  }
  return errText(e);
}

function Panel({ id, meId, onAuth, setToast, onChanged, onClose }: {
  id: string; meId: string; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void; onChanged: () => void; onClose: () => void;
}) {
  const [a, setA] = useState<Approval | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [tick, setTick] = useState(0);
  const [note, setNote] = useState("");
  const [running, setRunning] = useState(false);
  const [execErr, setExecErr] = useState<string | null>(null);
  const [blocked, setBlocked] = useState(false);
  const [dialog, setDialog] = useState<"reject" | "cancel" | null>(null);

  useEffect(() => {
    let live = true;
    request<{ data: Approval }>("GET", `${BASE}/${id}`)
      .then((r) => { if (live) { setA(r.data); setErr(null); } })
      .catch((e) => { if (live && !onAuth(e)) setErr(approvalErr(e)); });
    return () => { live = false; };
  }, [id, onAuth, tick]);

  const title = a ? typeLabel(a.action_type) : "Pengajuan";
  const head = (
    <div className="hd">
      <h2 className="a-h3">{title}</h2>
      {a && <StatusChip s={a.status} />}
      <button type="button" className="a-btn gho ico sm" aria-label="Salin tautan pengajuan"
        onClick={() => {
          navigator.clipboard?.writeText(window.location.origin + approvalHref(id))
            .then(() => setToast({ text: "Tautan pengajuan disalin." }), () => setToast({ text: "Tautan tidak bisa disalin.", err: true }));
        }}>
        <Icon id="i-copy" />
      </button>
      <button type="button" className="a-btn gho ico sm" aria-label="Tutup panel" onClick={onClose}><Icon id="i-x" /></button>
    </div>
  );

  if (!a) {
    return (
      <aside className="a-panel" aria-label="Pengajuan">
        {head}
        <div className="bd">{err ? <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{err}</span></div> : <SkeletonCard card={false} lines={4} label="Memuat detail…" />}</div>
      </aside>
    );
  }

  const pending = a.status === "PENDING";
  const own = a.maker.id === meId;
  const decide = pending && a.can_decide && !own;
  const due = pending ? deadline(a) : null;
  const ent = entityLink(a);
  const noteLen = note.trim().length;

  async function approve() {
    setRunning(true);
    setExecErr(null);
    try {
      await request("POST", `${BASE}/${id}/approve`, noteLen ? { note: note.trim() } : {});
      setToast({ text: `${title}: ${a!.summary} disetujui dan dijalankan.` });
      onChanged();
    } catch (e) {
      if (onAuth(e)) return;
      if (isApiError(e) && e.code === "STATE_CONFLICT" && typeof e.details?.status === "string" && e.details.status !== "PENDING") {
        setToast({ text: "Pengajuan ini sudah diputuskan admin lain." });
        onChanged();
        return;
      }
      const business = isApiError(e) && (e.status === 409 || e.status === 422) && e.code !== "VALIDATION_FAILED";
      setExecErr(business ? `Tidak bisa dijalankan: ${approvalErr(e)}.` : approvalErr(e));
      setBlocked(business);
      setTick((n) => n + 1); // perbandingan dihitung ulang dari data sekarang
    } finally {
      setRunning(false);
    }
  }

  let foot: React.ReactNode = null;
  if (decide) {
    foot = (
      <div className="ft q-ft">
        <div className="a-field m0">
          <label htmlFor="q-note">Catatan penyetuju <span className="c-zero fw4">(opsional)</span></label>
          <div className={"a-in area" + (noteLen > 500 ? " err" : "")}>
            <textarea id="q-note" value={note} maxLength={500} placeholder="Tulis catatan untuk pengaju dan audit log" onChange={(e) => setNote(e.target.value)} />
          </div>
          <span className="hint">Maksimal 500 karakter</span>
        </div>
        <div className="row">
          <button type="button" className="a-btn sec" disabled={running} onClick={() => setDialog("reject")}>Tolak…</button>
          <button type="button" className="a-btn pri" disabled={running || blocked} title={blocked ? "Data tidak lagi memenuhi syarat" : undefined} onClick={approve}>
            <Icon id="i-check" />{running ? "Menjalankan…" : "Setujui"}
          </button>
        </div>
      </div>
    );
  } else if (pending && own) {
    foot = <div className="ft"><button type="button" className="a-btn sec" onClick={() => setDialog("cancel")}>Batalkan pengajuan…</button></div>;
  }

  return (
    <aside className="a-panel" aria-label={`Pengajuan ${title}`}>
      {head}
      <div className="bd">
        {execErr && (
          <div className="a-note err" role="alert"><Icon id="i-alert" /><span><b>{execErr}</b>{blocked && " Pengajuan masih menunggu dan tidak ada yang berubah. Tolak pengajuan ini bila datanya tidak lagi sesuai."}</span></div>
        )}
        <div>
          <p className="q-sum">{a.summary}</p>
          <div className="q-co"><Icon id="i-building" />{a.company?.name ?? "Semua perusahaan"}</div>
        </div>
        {due && (
          <div className="a-note warn"><Icon id="i-clock" /><span><b>Batas persetujuan {fdate(due)} 23.59.</b> Setelah itu pengajuan batal otomatis dan harus diajukan ulang dengan tanggal baru.</span></div>
        )}
        {a.status === "CANCELLED" && a.cancelled_by === "SYSTEM" && (
          <div className="a-note warn"><Icon id="i-clock" /><span><b>Dibatalkan otomatis.</b> Belum disetujui sampai tanggal berlakunya lewat. Tidak ada yang berubah; ajukan ulang dengan tanggal baru bila masih diperlukan.</span></div>
        )}
        {pending && own && (
          <div className="a-note info"><Icon id="i-shield" /><span>Pengajuan Anda sendiri tidak bisa Anda setujui. Admin lain dengan izin persetujuan {title.toLowerCase()} akan memutuskannya.</span></div>
        )}
        {pending && !own && !a.can_decide && (
          <div className="a-note info"><Icon id="i-shield" /><span>Anda bisa melihat pengajuan ini, tetapi keputusannya butuh izin persetujuan {title.toLowerCase()}.</span></div>
        )}
        <Sec t={pending ? "Perubahan" : "Yang diajukan"}><DiffTable a={a} /></Sec>
        {pending && <Impact a={a} />}
        {pending && !own ? (
          <Sec t="Pengajuan">
            <dl className="a-kv">
              <dt>Diajukan</dt><dd>{a.maker.name} · {fdty(a.created_at)}</dd>
              {a.maker_note && <><dt>Alasan pengaju</dt><dd>{a.maker_note}</dd></>}
            </dl>
          </Sec>
        ) : (
          <Sec t="Jejak"><Trail a={a} own={own} /></Sec>
        )}
        {ent && (
          <Sec t="Objek">
            <div className="q-ent">
              <Icon id={ent.icon} />
              <span><b>{ent.title}</b><small>{a.company?.name ?? "Semua perusahaan"}</small></span>
              <Link href={ent.href} className="go">{ent.go}</Link>
            </div>
          </Sec>
        )}
      </div>
      {foot}
      {dialog === "reject" && (
        <RejectDialog a={a} title={title} initial={note} onAuth={onAuth} onClose={() => setDialog(null)}
          onDone={() => { setDialog(null); setToast({ text: `${title}: ${a.summary} ditolak.` }); onChanged(); }} />
      )}
      {dialog === "cancel" && (
        <CancelDialog a={a} title={title} onAuth={onAuth} onClose={() => setDialog(null)}
          onDone={() => { setDialog(null); setToast({ text: `Pengajuan ${title.toLowerCase()} dibatalkan.` }); onChanged(); }} />
      )}
    </aside>
  );
}

function Trail({ a, own }: { a: Approval; own: boolean }) {
  return (
    <ol className="q-tl">
      <li>
        <span className="dot"><Icon id="i-plus" /></span>
        <span><b>Diajukan {own ? "Anda" : a.maker.name}</b><small>{fdty(a.created_at)}</small>{a.maker_note && <q>{a.maker_note}</q>}</span>
      </li>
      {a.status === "PENDING" && (
        <li><span className="dot neu"><Icon id="i-hourglass" /></span><span><b>Menunggu keputusan</b><small>sejak {fage(a.created_at)}</small></span></li>
      )}
      {a.status === "EXECUTED" && (
        <li><span className="dot ok"><Icon id="i-check" /></span><span><b>Disetujui {a.checker?.name ?? ""}</b><small>{fdty(a.decided_at)} · dijalankan</small>{a.checker_note && <q>{a.checker_note}</q>}</span></li>
      )}
      {a.status === "REJECTED" && (
        <li><span className="dot err"><Icon id="i-x" /></span><span><b>Ditolak {a.checker?.name ?? ""}</b><small>{fdty(a.decided_at)}</small>{a.checker_note && <q>{a.checker_note}</q>}</span></li>
      )}
      {a.status === "CANCELLED" && (
        <li><span className="dot neu"><Icon id="i-x" /></span><span>
          <b>{a.cancelled_by === "SYSTEM" ? "Dibatalkan sistem" : own ? "Dibatalkan Anda" : "Dibatalkan pengaju"}</b>
          <small>{fdty(a.decided_at)}{a.cancelled_by === "SYSTEM" && a.cancel_reason ? ` · ${a.cancel_reason.toLowerCase()}` : ""}</small>
        </span></li>
      )}
    </ol>
  );
}

function RejectDialog({ a, title, initial, onAuth, onClose, onDone }: {
  a: Approval; title: string; initial: string; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void;
}) {
  const [note, setNote] = useState(initial);
  const [touched, setTouched] = useState(false);
  const s = useSubmit(`${BASE}/${a.id}/reject`, onAuth, "POST", approvalErr);
  const t = note.trim();
  const fe = s.fields.note ?? reasonErr(t, touched);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (t.length < 5 || t.length > 500) return;
    const r = await s.send({ note: t });
    if (r.ok) onDone();
  }
  return (
    <form onSubmit={submit}>
      <Frame title={`Tolak ${title.toLowerCase()}?`} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn pri" disabled={s.sending}>{s.sending ? "Menolak…" : "Tolak pengajuan"}</button>
      </>}>
        <p>{a.summary} · diajukan {a.maker.name}</p>
        <ul className="b-imp">
          <li><Icon id="i-shield" /><span>Tidak ada yang berubah. Pengajuan pindah ke Riwayat dengan status Ditolak.</span></li>
          <li><Icon id="i-user" /><span>{a.maker.name} melihat catatan Anda di tab Diajukan saya dan bisa mengajukan ulang bila perlu.</span></li>
        </ul>
        {s.error && !s.fields.note && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{s.error}</span></div>}
        <div className="a-field">
          <label htmlFor="rj-n">Alasan penolakan <span className="req">*</span></label>
          <div className={"a-in area" + (fe ? " err" : "")}>
            <textarea id="rj-n" value={note} maxLength={500} autoFocus onChange={(e) => setNote(e.target.value)} onBlur={() => setTouched(true)} />
          </div>
          <Hint code={fe} text="5–500 karakter · tercatat di audit log" />
        </div>
      </Frame>
    </form>
  );
}

function CancelDialog({ a, title, onAuth, onClose, onDone }: {
  a: Approval; title: string; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void;
}) {
  const s = useSubmit(`${BASE}/${a.id}/cancel`, onAuth, "POST", approvalErr);
  async function submit() {
    const r = await s.send({});
    if (r.ok) onDone();
  }
  return (
    <Frame title={`Batalkan pengajuan ${title.toLowerCase()}?`} width={480} onClose={onClose} foot={<>
      <button type="button" className="a-btn gho" onClick={onClose}>Kembali</button>
      <button type="button" className="a-btn pri" disabled={s.sending} onClick={submit}>{s.sending ? "Membatalkan…" : "Batalkan pengajuan"}</button>
    </>}>
      <p>{a.summary}</p>
      <ul className="b-imp">
        <li><Icon id="i-shield" /><span>Tidak ada yang berubah. Pengajuan pindah ke Riwayat dengan status Dibatalkan.</span></li>
      </ul>
      {s.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{s.error}</span></div>}
    </Frame>
  );
}
