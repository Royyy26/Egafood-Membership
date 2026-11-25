"use client";

// Bagian bersama layar Transaksi (A-13 Monitoring DO, A-04 Detail DO, A-15 Perlu ditinjau): tipe respons API,
// label status poin dan alasan mesin, format angka, dan pesan error. Nama perusahaan, angka, persentase, dan
// kode alasan berasal dari backend; tidak ada data bisnis di kode.
import { Icon } from "@/components/Icon";
import { isApiError } from "@/lib/client/api";
import { type AdminRef, type CompanyRef, errText } from "../accurate/common";

// ---------- tipe respons (backend/api/openapi.yaml) ----------

export type PointStatus =
  | "PENDING" | "AVAILABLE" | "UNCLAIMED" | "ON_HOLD" | "REVERSED" | "EXPIRED_UNCLAIMED"
  | "NO_POINTS" | "NOT_EVALUATED" | "NEEDS_REVIEW" | "IGNORED";

export type MemberRef = { id: string; name: string; membership_number: string; category: string };
export type StatusNote = { code: string; value?: string | null; line?: number } | null;

export type DOSummary = {
  id: string;
  do_number: string;
  trans_date: string;
  company: CompanyRef;
  customer_no: string | null;
  customer_name: string | null;
  member: MemberRef | null;
  accurate_status: string | null;
  eligible_amount: string | null;
  target_points: number | null;
  accrual_state: string | null;
  processing_status: "OK" | "NEEDS_REVIEW" | "IGNORED";
  point_status: PointStatus;
  point_status_note: StatusNote;
  review_reason: string | null;
  revision_no: number;
  last_evaluated_at: string | null;
  deleted_in_source: boolean;
  number_shared: boolean;
};

export type Check = { id: string; code: string; passed: boolean | null; detail?: string };
export type Issue = { code: string; line?: number; detail: string };

export type Calculation = {
  gross_amount: string;
  line_discount_amount: string;
  header_discount_alloc: string;
  tax_excluded_amount: string | null;
  eligible_before_returns: string;
  returned_amount: string | null;
  eligible_amount: string;
  percentage: string;
  target_points: number;
  rounding: string;
};

export type Line = {
  line_no: number;
  item_no: string | null;
  item_name: string;
  quantity: string;
  unit_name: string | null;
  unit_price: string | null;
  disc_percent: string | null;
  cash_discount: string | null;
  tax_amount: string | null;
  gross_amount: string | null;
  net_amount: string | null;
  header_disc_alloc: string | null;
  is_eligible: boolean;
  eligible_amount: string;
};

export type Revision = {
  revision_no: number;
  change_type: "CREATED" | "UPDATED" | "STATUS" | "DELETED";
  detected_at: string;
  accurate_status: string | null;
  approval_status: string | null;
  payload_hash: string;
  has_payload: boolean;
};

export type Accrual = {
  id: string;
  state: string;
  hold_reason: string | null;
  program: { code: string; name: string };
  activation_basis: "INVOICE_ISSUED" | "INVOICE_PAID" | "MANUAL";
  target_points: number;
  engine_posted_points: number;
  posted_pending: number;
  posted_available: number;
  posted_debt: number;
  manual_adjustment_points: number;
  delta_points: number;
  claim_deadline: string | null;
  activated_at: string | null;
};

export type LedgerRow = {
  id: string;
  entry_type: string;
  bucket: "PENDING" | "AVAILABLE" | "DEBT";
  points: number;
  bucket_balance_after: number;
  source_type: "ACCRUAL" | "MANUAL_ADJUSTMENT";
  reason: string | null;
  related_document_no: string | null;
  created_by_type: "SYSTEM" | "ADMIN" | "MEMBER";
  created_at: string;
};

export type RelatedDoc = {
  type: "SALES_INVOICE" | "SALES_RETURN";
  id?: string;
  number: string;
  trans_date: string | null;
  is_paid?: boolean | null;
  total_amount?: string | null;
  deleted_in_source: boolean;
  linked_by_admin?: boolean;
  review_status?: string;
};

export type PendingApproval = { id: string; action_type: string; summary?: string; maker: AdminRef; created_at: string };

export type DODetail = DOSummary & {
  lines: Line[];
  calculation: Calculation | null;
  checks: Check[];
  evaluation: {
    evaluated_at: string; outcome: string; revision_no: number; program?: string; value_source?: string;
    issues: Issue[]; returns: string[];
  } | null;
  revisions: Revision[];
  accrual: Accrual | null;
  ledger: LedgerRow[];
  related_documents: RelatedDoc[];
  review_since: string | null;
  ignored: { at: string; by: AdminRef | null; reason: string } | null;
  sync: { blocked_reason: "DATABASE_NOT_ACTIVE" | "ACCURATE_DISCONNECTED" | "SYNC_FAILING" | null; last_success_sync_at: string | null };
  adjustment_allowed: boolean;
  adjustment_blocked_reason: string | null;
  adjustment_bucket: "AVAILABLE" | null;
  member_available_points: number | null;
  pending_approvals: PendingApproval[];
};

export type Simulation = {
  outcome: "POSTED" | "NO_ACCRUAL" | "NEEDS_REVIEW" | "SKIPPED";
  state: string;
  target_points: number;
  engine_posted_points: number;
  delta_points: number;
  bucket: "PENDING" | "AVAILABLE" | null;
  calculation: Calculation | null;
  checks: Check[];
  issues: Issue[];
};

export type ReviewGroup = "DO_DATA" | "RETURN" | "PROGRAM" | "FAILED";
export type ReviewItem = {
  kind: "DELIVERY_ORDER" | "SALES_RETURN";
  id: string;
  document_number: string;
  trans_date: string;
  company: CompanyRef;
  reason_code: string;
  reason_detail: string | null;
  reason_line: number | null;
  group: ReviewGroup;
  status: "OPEN" | "RESOLVED" | "IGNORED";
  review_since: string | null;
  frozen_points: number;
  customer_no: string | null;
  customer_name: string | null;
  member: MemberRef | null;
  resolved_at: string | null;
  resolved_by: AdminRef | null;
  note: string | null;
  linked_delivery_order: { id: string; do_number: string } | null;
};

export type SalesReturn = {
  id: string;
  return_number: string;
  trans_date: string;
  company: CompanyRef;
  customer_no: string | null;
  customer_name: string | null;
  member: MemberRef | null;
  return_type: string | null;
  invoice_number: string | null;
  delivery_order_number: string | null;
  delivery_order: { id: string; do_number: string } | null;
  linked_delivery_order: { id: string; do_number: string } | null;
  review_status: "NOT_REQUIRED" | "PENDING_REVIEW" | "REVIEWED" | "IGNORED";
  review_since: string | null;
  reviewed_at: string | null;
  reviewed_by: AdminRef | null;
  review_note: string | null;
  deleted_in_source: boolean;
  lines: { line_no: number; item_no: string | null; item_name: string | null; quantity: string }[];
  pending_approvals: PendingApproval[];
};

export type Candidate = {
  delivery_order: DOSummary;
  items: { item_no: string | null; item_name: string | null; return_qty: string; do_qty: string; remaining_qty: string }[];
  covers_all: boolean;
  impact: {
    outcome: string;
    engine_posted_points: number;
    target_points_after: number;
    point_delta: number;
    bucket: "PENDING" | "AVAILABLE" | null;
    member_available_before: number | null;
    member_available_after: number | null;
  };
};

export const DO_BASE = "/api/bff/delivery-orders";
export const REVIEW_BASE = "/api/bff/review-items";
export const RETURN_BASE = "/api/bff/sales-returns";

// ---------- format ----------

const pts = new Intl.NumberFormat("id-ID");
const money2 = new Intl.NumberFormat("id-ID", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const money02 = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 });
const qtyFmt = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 4 });

/** Poin bulat: "453.888". */
export const fpts = (n: number) => pts.format(n);
/** Poin bertanda: "+453.888", "−15.000", "0". Minus memakai tanda minus tipografi seperti hi-fi. */
export const fsigned = (n: number) => (n > 0 ? "+" : n < 0 ? "−" : "") + pts.format(Math.abs(n));
/** Rupiah dua desimal (nilai dihitung, A-13, A-04): "4.538.888,89". */
export const fmoney = (s: string | null | undefined) => (s == null || s === "" ? "—" : money2.format(Number(s)));
/** Rupiah 0–2 desimal (kolom tabel perhitungan A-04.1): "10.000", "−211.111,11". */
export const fmoneyShort = (s: string | number) => {
  const n = typeof s === "number" ? s : Number(s);
  return (n < 0 ? "−" : "") + money02.format(Math.abs(n));
};
export const fqty = (s: string) => qtyFmt.format(Number(s));

const dm = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short" });
const dmy = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" });
const day = (s: string) => new Date(s.length === 10 ? s + "T00:00:00" : s);
/** "12 Nov" untuk tahun berjalan, "12 Nov 2025" untuk tahun lain. */
export const fday = (s: string) => (day(s).getFullYear() === new Date().getFullYear() ? dm.format(day(s)) : dmy.format(day(s)));

// ---------- status poin ----------

/** Satu status poin per DO (keputusan desain 3 dokumen 27). [kelas chip, ikon, label]. */
export const POINT_ST: Record<PointStatus, [string, string, string]> = {
  PENDING: ["wait", "i-hourglass", "Poin tertunda"],
  AVAILABLE: ["ok", "i-check", "Siap ditukar"],
  UNCLAIMED: ["neu", "i-user", "Belum diklaim"],
  ON_HOLD: ["neu", "i-lock", "Ditahan"],
  REVERSED: ["neu", "i-x", "Dibatalkan"],
  EXPIRED_UNCLAIMED: ["neu", "i-clock", "Lewat batas klaim"],
  NEEDS_REVIEW: ["wait", "i-alert", "Perlu ditinjau"],
  NOT_EVALUATED: ["neu", "i-hourglass", "Belum dihitung"],
  IGNORED: ["neu", "i-x", "Diabaikan"],
  NO_POINTS: ["", "", "Tanpa poin"],
};

export const BASIS_WAIT: Record<string, string> = {
  INVOICE_ISSUED: "menunggu faktur terbit", INVOICE_PAID: "menunggu faktur lunas", MANUAL: "menunggu validasi",
};
const HOLD: Record<string, string> = { DATABASE_DEACTIVATED: "database dinonaktifkan", MAPPING_CONFLICT: "mapping bermasalah" };
const ZERO: Record<string, string> = {
  DELETED_IN_SOURCE: "dihapus di Accurate", DO_STATUS: "status DO tidak berpoin", DO_APPROVAL: "DO belum disetujui",
  NO_PROGRAM: "di luar periode program", CUSTOMER_EXCLUDED: "customer dikecualikan", NO_PROGRAM_PRODUCT: "tanpa produk program",
};

/** Alasan singkat dari mesin (A-13 baris kedua status, A-15 kolom Masalah). */
export const REVIEW_REASON: Record<string, string> = {
  INCOMPLETE_DATA: "Data DO tidak lengkap",
  CURRENCY_NOT_IDR: "Mata uang bukan IDR",
  RETURN_EXCEEDS_DO: "Retur melebihi qty DO",
  RETURN_WITHOUT_DO: "Retur tanpa DO",
  MULTIPLE_PROGRAMS: "Lebih dari satu program",
  VALUE_SOURCE_UNSUPPORTED: "Sumber nilai belum didukung",
  RULE_MISSING: "Aturan poin belum ada",
  PROGRAM_CHANGED: "Program DO berubah",
  EVALUATION_FAILED: "Gagal diproses",
};

const FIELD: Record<string, string> = { unit_price: "harga satuan", tax_amount: "nilai pajak", inclusive_tax: "status pajak termasuk" };

/** Rincian masalah dalam bahasa admin: "harga satuan baris 1 kosong", "mata uang USD bukan IDR". */
export function issueText(code: string, detail: string | null | undefined, line?: number | null): string {
  if (code === "INCOMPLETE_DATA" && detail) {
    const f = FIELD[detail] ?? detail;
    return line ? `${f} baris ${line} kosong` : `${f} kosong`;
  }
  if (code === "RETURN_WITHOUT_DO") return "belum terhubung ke DO";
  return detail ?? "";
}

export function noteText(n: StatusNote): string | null {
  if (!n) return null;
  const v = n.value ?? "";
  switch (n.code) {
    case "POINTS_PAUSED": return "poin dijeda di database ini";
    case "QUEUED": return "menunggu dihitung";
    case "WAITING_ACTIVATION": return BASIS_WAIT[v] ?? null;
    case "ADJUSTED": return "dikoreksi";
    case "CLAIM_DEADLINE": return v ? `batas klaim ${dmy.format(day(v))}` : null;
    case "ON_HOLD": return HOLD[v] ?? null;
    case "ZERO": return ZERO[v] ?? null;
    case "IGNORED": return null;
    case "REVIEW": return v ? (REVIEW_REASON[v] ?? v).toLowerCase() : null;
  }
  if (n.code.startsWith("REVIEW_")) {
    const code = n.code.slice(7);
    return issueText(code, n.value, n.line) || (REVIEW_REASON[code] ?? code).toLowerCase();
  }
  return null;
}

/** Status poin dua baris (hi-fi m-st). */
export function PointStatusCell({ status, note }: { status: PointStatus; note?: StatusNote }) {
  const sub = noteText(note ?? null);
  if (status === "NO_POINTS") {
    return (
      <span className="m-st">
        <span className="c-zero" style={{ font: "500 13px/18px Inter, sans-serif" }}>Tanpa poin</span>
        {sub && <span className="sub c-zero">{sub}</span>}
      </span>
    );
  }
  const [cls, icon, label] = POINT_ST[status];
  return (
    <span className="m-st">
      <span className={"a-st " + cls}><Icon id={icon} />{label}</span>
      {sub && <span className="sub c-zero">{sub}</span>}
    </span>
  );
}

export function StatusChip({ status }: { status: PointStatus }) {
  if (status === "NO_POINTS") return <span className="a-st neu">Tanpa poin</span>;
  const [cls, icon, label] = POINT_ST[status];
  return <span className={"a-st " + cls}><Icon id={icon} />{label}</span>;
}

export const CATEGORY: Record<string, string> = { DISTRIBUTOR: "Distributor", AGENT: "Agen", CUSTOMER: "Customer" };

// ---------- error ----------

/** Pesan untuk aksi Transaksi; kode dan details.reason dari dokumen 19 §4 dan dokumen 30. */
export function trxErr(e: unknown): string {
  if (!isApiError(e)) return errText(e);
  switch (e.code) {
    case "DO_NEEDS_REVIEW": return "DO ini sedang Perlu ditinjau. Adjustment baru bisa diajukan setelah kasusnya selesai.";
    case "DO_NOT_IN_REVIEW": return "DO ini tidak sedang Perlu ditinjau. Muat ulang untuk melihat statusnya.";
    case "INSUFFICIENT_BALANCE": {
      const a = Number(e.details?.available_points);
      return Number.isFinite(a)
        ? `Saldo siap ditukar member tinggal ${fpts(a)} poin. Pengurangan tidak boleh melebihi saldo.`
        : "Saldo siap ditukar member tidak cukup untuk pengurangan ini.";
    }
    case "STATE_CONFLICT":
      switch (e.reason) {
        case "DO_IGNORED": return "DO ini diabaikan. Kembalikan dulu bila perlu dihitung lagi.";
        case "POINTS_PAUSED": return "Perhitungan poin database ini sedang dijeda, jadi DO belum bisa diproses ulang.";
        case "SYNC_FAILING": return "Sinkron perusahaan ini sedang gagal. Sinkron ulang DO tersedia lagi setelah koneksi pulih.";
        case "DATABASE_NOT_ACTIVE": return "Database ini tidak aktif, jadi DO tidak bisa disinkron ulang.";
        case "NO_MEMBER": return "DO ini belum diklaim member, jadi belum ada poin yang bisa dikoreksi.";
        case "POINTS_NOT_AVAILABLE": return "Adjustment hanya untuk poin yang sudah siap ditukar.";
        case "DO_NOT_IGNORED": return "DO ini tidak sedang diabaikan.";
        case "RETURN_NOT_IN_REVIEW": return "Retur ini sudah tidak menunggu tinjauan. Muat ulang untuk melihat statusnya.";
      }
  }
  return errText(e);
}

/** Alasan tombol Ajukan adjustment dinonaktifkan (A-04.9, RD-4). */
export const ADJUST_BLOCKED: Record<string, string> = {
  DO_NEEDS_REVIEW: "Selesaikan tinjauan DO dulu (RD-4)",
  DO_IGNORED: "DO ini diabaikan",
  APPROVAL_ALREADY_PENDING: "Sudah ada adjustment yang menunggu persetujuan",
  NO_MEMBER: "DO belum diklaim member",
  POINTS_NOT_AVAILABLE: "Hanya untuk poin yang sudah siap ditukar",
};

/** Memberi tahu sidebar bahwa jumlah Perlu ditinjau mungkin berubah. */
export const REVIEW_EVENT = "eg:review-items";
export const notifyReview = () => window.dispatchEvent(new Event(REVIEW_EVENT));
