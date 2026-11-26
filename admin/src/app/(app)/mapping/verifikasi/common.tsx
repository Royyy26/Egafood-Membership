"use client";

// Tipe dan label A-03 Verifikasi mapping (kontrak AdminMappingSummary/AdminMappingDetail, dokumen 19).
import type { CompanyRef } from "../../accurate/common";

export const MAP_BASE = "/api/bff/customer-mappings";
export const MAPPINGS_EVENT = "eg:mappings";
export const notifyMappings = () => window.dispatchEvent(new Event(MAPPINGS_EVENT));

export type MappingStatus = "PENDING_VERIFICATION" | "WAITING_MEMBER_DOCUMENT" | "LINKED" | "REJECTED" | "SUSPENDED" | "UNLINKED";
export type CheckResult = "PASS" | "WARN" | "FAIL";

export type MappingSummary = {
  id: string;
  status: MappingStatus;
  member: { id: string; name: string; category: string };
  company: CompanyRef;
  customer_no: string | null;
  match_method: "AUTO_PHONE" | "MANUAL" | "ADMIN";
  submitted_at: string;
  no_response: boolean;
  document_due_at: string | null;
  has_conflict: boolean;
};

export type PendingApproval = {
  id: string; action_type: string; summary: string; maker: { id: string; name: string }; created_at: string; can_decide: boolean;
};

export type MappingDetail = MappingSummary & {
  member_data: { phone_masked: string; company_name: string | null; pic_name: string | null; address: string | null; note: string | null };
  accurate_data: {
    customer_no: string | null; name: string; phone_masked: string | null; address: string | null; category_name: string | null;
    suspended: boolean; data_as_of: string;
  } | null;
  evidence: { id: string; submission_round: number; uploaded_at: string }[];
  checks: { code: string; result: CheckResult }[];
  impact: {
    claimable_delivery_orders: number; claimable_points: number; outside_claim_window_delivery_orders: number;
    requires_second_approval: boolean;
  };
  conflict: { other_mapping_id: string; other_member_name: string } | null;
  blocking_reasons: string[];
  history: { from_status: string | null; to_status: string; actor_name: string | null; note: string | null; at: string }[];
  pending_approvals: PendingApproval[];
  document_request_message: string | null;
};

export type ListPage = { data: MappingSummary[]; meta: { page: number; page_size: number; total: number } };

export const STATUS: Record<MappingStatus, [cls: string, icon: string, label: string]> = {
  PENDING_VERIFICATION: ["wait", "i-hourglass", "Menunggu verifikasi"],
  WAITING_MEMBER_DOCUMENT: ["neu", "i-doc", "Menunggu dokumen member"],
  LINKED: ["ok", "i-link", "Terhubung"],
  REJECTED: ["err", "i-x", "Ditolak"],
  SUSPENDED: ["err", "i-lock", "Ditangguhkan"],
  UNLINKED: ["neu", "i-x", "Dicabut"],
};

// Jalur pengajuan (match_method). AUTO_PHONE di antrean berarti HP cocok tetapi tertahan pemeriksaan (TD-26).
export const METHOD: Record<string, string> = { AUTO_PHONE: "HP terverifikasi", MANUAL: "No. Pelanggan", ADMIN: "Oleh admin" };

type CheckText = { mark: "ok" | "wait" | "err" | "info"; title: string; sub?: string };
/** Teks pemeriksaan otomatis. Nama hanya informasi (A-03 §3 butir 3); angka batas tidak ditulis di sini. */
export function checkText(code: string, r: CheckResult): CheckText | null {
  switch (code) {
    case "PHONE_MATCH":
      if (r === "PASS") return { mark: "ok", title: "HP cocok dengan data Accurate" };
      if (r === "WARN") return { mark: "wait", title: "HP customer di Accurate kosong", sub: "Kepemilikan tidak bisa dibuktikan otomatis. Periksa bukti foto." };
      return { mark: "wait", title: "HP berbeda dengan data Accurate", sub: "Minta bukti atau hubungi member bila ragu." };
    case "NAME_SIMILARITY":
      return r === "PASS"
        ? { mark: "info", title: "Nama mirip", sub: "Hanya informasi. Nama tidak dipakai untuk keputusan." }
        : { mark: "info", title: "Nama tidak identik", sub: "Hanya informasi. Nama tidak dipakai untuk keputusan." };
    case "CUSTOMER_SUSPENDED":
      return r === "PASS" ? { mark: "ok", title: "Customer aktif, tidak disuspend" }
        : { mark: "wait", title: "Customer disuspend di Accurate", sub: "Periksa ke tim penjualan sebelum menyetujui." };
    case "CUSTOMER_ALREADY_CLAIMED":
      return r === "PASS" ? { mark: "ok", title: "Belum terhubung ke member lain" }
        : { mark: "err", title: "Sudah terhubung ke member lain" };
    case "SHARED_PHONE":
      return r === "PASS" ? { mark: "ok", title: "HP tidak dipakai banyak customer" }
        : { mark: "err", title: "HP dipakai banyak customer", sub: "Melewati batas di Konfigurasi sistem. HP yang cocok bukan bukti kepemilikan." };
    case "CUSTOMER_EXCLUDED":
      return r === "PASS" ? null
        : { mark: "err", title: "Customer dikecualikan dari program poin", sub: "Pengajuan tidak bisa disetujui selama customer dikecualikan." };
    case "DATA_STALE":
      return r === "PASS" ? null
        : { mark: "wait", title: "Data Accurate tidak terbaru", sub: "Sinkron perusahaan ini gagal setelah sinkron terakhir yang berhasil. Status suspend dan HP bisa sudah berubah." };
    default:
      return null;
  }
}

export const BLOCKING: Record<string, string> = {
  STATUS_NOT_PENDING: "Pengajuan tidak lagi menunggu verifikasi.",
  DATABASE_NOT_ACTIVE: "Database perusahaan ini tidak aktif.",
  CUSTOMER_EXCLUDED: "Customer dikecualikan dari program poin.",
  CUSTOMER_ALREADY_CLAIMED: "Customer sudah terhubung ke member lain.",
};

/** Lama menunggu sejak diajukan: "12 mnt", "5 jam", "1 hari 3 jam". */
export function fwait(from: string, now = Date.now()): string {
  const m = Math.max(0, Math.floor((now - Date.parse(from)) / 60_000));
  if (m < 60) return `${m} mnt`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h} jam${m % 60 ? ` ${m % 60} mnt` : ""}`;
  const d = Math.floor(h / 24);
  return `${d} hari${h % 24 ? ` ${h % 24} jam` : ""}`;
}

export function mapErr(e: unknown, fallback: (e: unknown) => string): string {
  const x = e as { code?: string; reason?: string };
  if (x?.code === "STATE_CONFLICT") {
    if (x.reason && BLOCKING[x.reason]) return BLOCKING[x.reason];
    return "Status pengajuan sudah berubah. Muat ulang halaman.";
  }
  if (x?.code === "APPROVAL_ALREADY_PENDING") return "Pengajuan ini sedang menunggu approver kedua.";
  return fallback(e);
}

// Pesan toast dibawa ke pengajuan berikutnya (A-03.7) lewat sessionStorage.
const TOAST_KEY = "eg:mapping-toast";
export const carryToast = (text: string) => sessionStorage.setItem(TOAST_KEY, text);
export function takeToast(): string | null {
  const t = sessionStorage.getItem(TOAST_KEY);
  if (t) sessionStorage.removeItem(TOAST_KEY);
  return t;
}
