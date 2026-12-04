"use client";

// Bersama untuk A-19 Aturan poin, A-20 Produk program, dan A-21 Pengaturan poin (design/hifi-admin-program-poin.html,
// disetujui 24 Nov 2026; dokumen 28 dan 32). Semua nilai program dibaca dari backend; tidak ada nilai bisnis di kode.
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { Icon } from "@/components/Icon";
import { isApiError, request } from "@/lib/client/api";
import { type AdminRef, type CompanyRef, errText, fdate, FilterSelect, type Option } from "../accurate/common";

export const PROG_BASE = "/api/bff/programs";

export type ProgramStatus = "DRAFT" | "ACTIVE" | "ENDED";

export type ProgramSummary = {
  id: string; code: string; name: string; status: ProgramStatus; effective_from: string; effective_to: string | null;
};

/** Pengajuan yang menunggu (ApprovalRequest kontrak, tanpa perbandingan). */
export type PendingRef = {
  id: string; action_type: string; status: string; summary: string; maker: AdminRef; maker_note: string | null;
  created_at: string; payload: Record<string, unknown>;
};

export type ReadyStep = { code: string; done: boolean; blocking: boolean; detail?: Record<string, unknown> };

export type Program = ProgramSummary & {
  activation_basis: string | null;
  redemption_hold_days: number;
  claim_window_days: number | null;
  value_source: string | null;
  expiry_policy: string | null;
  expiry_months: number | null;
  created_at: string;
  activated_at: string | null;
  activated_by: AdminRef | null;
  locked_fields: { field: string; reason: string }[];
  readiness: { ready: boolean; steps: ReadyStep[] } | null;
  pending_change: PendingRef | null;
  pending_rule_change: PendingRef | null;
  settings: Record<string, unknown>;
};

export type VersionStatus = "PENDING" | "SCHEDULED" | "ACTIVE" | "ENDED";
export type Version = {
  version_no: number; status: VersionStatus; effective_from: string; effective_to: string | null;
  general_rupiah_per_point: string | null; categories: Record<string, string | null>; reason: string | null;
  created_by: AdminRef | null; approved_by: AdminRef | null; approved_at: string | null; approval: PendingRef | null;
};

export type ProductRow = {
  id: number; item_no: string | null; name: string; category_name: string | null; suspended: boolean; deleted_in_source: boolean;
  effective_from: string; effective_to: string | null; status: "ACTIVE" | "SCHEDULED" | "ENDED";
  created_by: AdminRef | null; ended_by: AdminRef | null;
};
export type Products = {
  company: CompanyRef; items: ProductRow[]; pending_change: PendingRef | null; first_configuration: boolean;
  earliest_effective_from: string;
};

export type Item = {
  id: number; item_no: string | null; name: string; category_name: string | null; suspended: boolean; deleted_in_source: boolean;
  is_program_product: boolean; same_name_program_databases: number;
};

export type Customer = {
  id: number; customer_no: string | null; name: string; category_name: string | null; suspended: boolean; excluded_now: boolean;
};

export type Excluded = {
  id: string; company: CompanyRef; accurate_customer_id: number; customer_no: string | null; customer_name: string | null;
  reason: string; effective_from: string; effective_to: string | null; status: "ACTIVE" | "SCHEDULED" | "ENDED" | "CANCELLED";
  created_by: AdminRef | null; created_at: string; ended_by: AdminRef | null; end_reason: string | null;
  linked_member: { membership_number: string; name: string } | null;
};

// ---------- label (teks UI; nilai enum berasal dari backend) ----------

export const ACTIVATION_BASIS: Record<string, [string, string]> = {
  INVOICE_ISSUED: ["Saat faktur terbit", "Poin langsung siap ditukar begitu faktur tersinkron dari Accurate."],
  INVOICE_PAID: ["Saat faktur lunas", "Poin tertunda menjadi siap ditukar setelah faktur lunas."],
  MANUAL: ["Validasi manual oleh Finance", "Poin tertunda menjadi siap ditukar setelah divalidasi Finance."],
};
export const VALUE_SOURCE: Record<string, string> = { DELIVERY_ORDER: "Pengiriman (tidak didukung)", SALES_INVOICE: "Faktur penjualan" };
export const EXPIRY: Record<string, string> = { NONE: "Tidak kedaluwarsa", MONTHS_FROM_ACTIVATION: "Kedaluwarsa setelah sejumlah bulan" };
export const PROGRAM_FIELD: Record<string, string> = {
  code: "Kode program", name: "Nama program", effective_from: "Mulai berlaku", effective_to: "Berlaku sampai",
  activation_basis: "Aktivasi poin", redemption_hold_days: "Masa tunggu", claim_window_days: "Klaim transaksi lama",
  value_source: "Sumber nilai", expiry_policy: "Masa berlaku poin", expiry_months: "Bulan berlaku",
};

export function ProgramChip({ status }: { status: ProgramStatus }) {
  if (status === "ACTIVE") return <span className="a-st ok"><Icon id="i-check" />Berlaku</span>;
  if (status === "DRAFT") return <span className="a-st neu"><Icon id="i-doc" />Draf</span>;
  return <span className="a-st neu"><Icon id="i-clock" />Berakhir</span>;
}

// ---------- tanggal ----------

const iso = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
export function addDays(s: string, n: number): string {
  const d = new Date(s + "T00:00:00");
  d.setDate(d.getDate() + n);
  return iso(d);
}
/** Besok menurut jam browser admin. Backend tetap memeriksa dengan tanggal server. */
export const tomorrow = () => {
  const d = new Date();
  d.setDate(d.getDate() + 1);
  return iso(d);
};
/** effective_to eksklusif (aturan, produk, pengecualian) → hari terakhir berlaku. */
export const lastDay = (to: string | null) => (to ? addDays(to, -1) : null);

/** Rupiah per 1 poin (pola tabungan, V1-5 dokumen 48), mis. "5000000.00" → "Rp5.000.000". */
export const rpText = (v: string | null | undefined) =>
  v == null || v === "" ? null : `Rp${new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 }).format(Number(v))}`;

// ---------- error ----------

/** Pesan untuk aksi Poin; kode dari dokumen 32. Kesalahan per isian ditampilkan di bawah isiannya (FIELD_ERR). */
export function poinErr(e: unknown): string {
  if (!isApiError(e)) return errText(e);
  switch (e.code) {
    case "DRAFT_EXISTS": return "Sudah ada program draf. Lengkapi atau berlakukan program itu dulu.";
    case "PROGRAM_ENDED": return "Program ini sudah berakhir dan tidak bisa diubah.";
    case "FIELD_LOCKED": return "Sebagian isian terkunci karena program sudah berlaku.";
    case "PROGRAM_NOT_READY": return "Program belum siap diberlakukan. Lengkapi langkah di Kesiapan program.";
    case "PROGRAM_OVERLAP": return "Periode program ini bertumpuk dengan program lain yang berlaku atau sudah berakhir.";
    case "NO_CHANGES": return "Tidak ada yang berubah dari pengaturan sekarang.";
    case "EXCLUSION_OVERLAP": return "Customer ini sudah dikecualikan pada periode yang bertumpuk.";
    case "RULE_DATE_PASSED": return "Tanggal berlaku pengajuan ini sudah lewat. Ajukan ulang dengan tanggal baru.";
    case "RULE_AFTER_END": return "Ada versi aturan yang berlaku setelah tanggal berakhir program.";
    case "APPROVAL_ALREADY_PENDING": return "Masih ada pengajuan yang menunggu persetujuan. Tunggu sampai diputuskan atau batalkan dulu.";
    case "IDEMPOTENCY_KEY_REUSED": return "Pengajuan ini sudah terkirim. Muat ulang untuk melihat statusnya.";
    case "STATE_CONFLICT":
      if (e.reason === "ACTIVATION_PENDING") return "Draf ini sedang diajukan berlaku, jadi tidak bisa diubah sampai pengajuannya diputuskan atau dibatalkan.";
      if (e.reason === "CANCELLED") return "Pengecualian ini sudah dibatalkan. Muat ulang untuk melihat statusnya.";
      if (e.reason === "ACTIVE") return "Pengecualian ini sudah mulai berlaku, jadi tidak bisa dibatalkan lagi. Gunakan Akhiri.";
      if (e.reason === "ENDED") return "Pengecualian ini sudah berakhir.";
      break;
  }
  return errText(e);
}

export const approvalHref = (id: string) => `/sistem/approval?id=${id}`;

/** Memberi tahu sidebar bahwa jumlah Approval mungkin berubah. */
export const APPROVALS_EVENT = "eg:approvals";
export const notifyApprovals = () => window.dispatchEvent(new Event(APPROVALS_EVENT));

// ---------- program yang ditampilkan ----------

/**
 * Program untuk layar Poin: bawaan program berlaku, lalu draf, lalu yang terakhir berakhir (urutan dari backend).
 * Pilihan lain lewat chip Program bila ada lebih dari satu.
 */
// initial: program dari tautan (?program_id=), misalnya dari kesiapan program draf atau dari A-29. Bila tidak ada
// di daftar, dipakai program yang berlaku hari ini, lalu program pertama dari server.
export function usePrograms(onAuth: (e: unknown) => boolean, initial?: string | null) {
  const [list, setList] = useState<ProgramSummary[] | null>(null);
  const [pick, setPick] = useState<string>(initial ?? "");
  const [program, setProgram] = useState<Program | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [tick, setTick] = useState(0);

  useEffect(() => {
    let live = true;
    request<{ data: ProgramSummary[] }>("GET", PROG_BASE)
      .then((r) => {
        if (!live) return;
        setList(r.data);
        setPick((p) => {
          if (p && r.data.some((x) => x.id === p)) return p;
          // Bawaan: program berlaku yang periodenya mencakup hari ini (bisa ada program berlaku berikutnya yang
          // terjadwal), lalu urutan dari server. effective_to program inklusif.
          const today = iso(new Date());
          const now = r.data.find((x) => x.status === "ACTIVE" && x.effective_from <= today && (!x.effective_to || today <= x.effective_to));
          return now?.id ?? r.data[0]?.id ?? "";
        });
      })
      .catch((e) => { if (live && !onAuth(e)) setError(errText(e)); });
    return () => { live = false; };
  }, [onAuth, tick]);

  useEffect(() => {
    if (!pick) { setProgram(null); return; }
    let live = true;
    request<{ data: Program }>("GET", `${PROG_BASE}/${pick}`)
      .then((r) => { if (live) { setProgram(r.data); setError(null); } })
      .catch((e) => { if (live && !onAuth(e)) setError(errText(e)); });
    return () => { live = false; };
  }, [pick, onAuth, tick]);

  const reload = useCallback(() => setTick((n) => n + 1), []);
  return { list, program, pick, setPick, reload, error, loading: list === null || (!!pick && program?.id !== pick) };
}

export function ProgramPicker({ list, value, onChange }: { list: ProgramSummary[]; value: string; onChange: (v: string) => void }) {
  if (list.length < 2) return null;
  const today = iso(new Date());
  const tag = (p: ProgramSummary) =>
    p.status === "DRAFT" ? " (draf)" : p.status === "ENDED" ? " (berakhir)" : p.effective_from > today ? ` (mulai ${fdate(p.effective_from)})` : "";
  const opts: Option<string>[] = list.map((p) => [p.id, p.name + tag(p)]);
  return <FilterSelect label="Program" value={value} options={opts} onChange={onChange} />;
}

export function NoProgram({ canEdit }: { canEdit: boolean }) {
  return (
    <section className="a-card" style={{ display: "grid", placeItems: "center", minHeight: 360 }}>
      <div className="a-empty">
        <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-receipt" /></svg>
        <h3>Belum ada program poin</h3>
        <p>Program poin dibuat sebagai draf di Pengaturan poin, lalu diberlakukan setelah aturan poin versi pertama dibuat dan disetujui admin kedua.</p>
        {canEdit && <div className="a-acts"><Link className="a-btn pri" href="/poin/pengaturan"><Icon id="i-plus" />Buat program</Link></div>}
      </div>
    </section>
  );
}

/** Banner pengajuan yang menunggu, dengan tautan langsung ke A-29 (AP-7). */
export function PendingNote({ p, text }: { p: PendingRef; text: React.ReactNode }) {
  return (
    <div className="a-note info">
      <Icon id="i-hourglass" />
      <span className="f1">{text}</span>
      <Link href={approvalHref(p.id)} className="nlink nw ml12">Lihat pengajuan</Link>
    </div>
  );
}
