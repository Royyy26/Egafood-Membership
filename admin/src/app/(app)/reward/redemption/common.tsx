"use client";

// Tipe dan label A-05 Redemption (kontrak openapi.yaml /admin/redemptions, hi-fi dokumen 12).
import { isApiError } from "@/lib/client/api";
import { errText } from "../../accurate/common";

export const RDM_BASE = "/api/bff/redemptions";
export const REDEMPTIONS_EVENT = "eg:redemptions";
export const notifyRedemptions = () => window.dispatchEvent(new Event(REDEMPTIONS_EVENT));

export type RedemptionStatus = "REQUESTED" | "APPROVED" | "PROCESSING" | "SHIPPED" | "COMPLETED" | "REJECTED" | "CANCELLED";
export type Risk = "HIGH_VALUE" | "LOW_STOCK" | "PENDING_CORRECTION" | "ACCOUNT_RECENTLY_LINKED";

export type Redemption = {
  id: string;
  redemption_number: string;
  member: { id: string; name: string; category: string };
  reward_name: string;
  points_used: number;
  status: RedemptionStatus;
  requested_at: string;
  risk_flags: Risk[];
};

export type Address = { recipient_name: string; phone_e164: string; address_line: string; notes?: string | null };

export type RedemptionDetail = Redemption & {
  reward_stock: number;
  member_available_points: number;
  member_point_debt: number;
  shipping_address: Address | null;
  courier: string | null;
  tracking_number: string | null;
  rejected_reason_label: string | null;
  rejected_restock: boolean | null;
  history: { from_status: string | null; to_status: RedemptionStatus; actor_name: string | null; note: string | null; at: string }[];
};

export type ListPage = { data: Redemption[]; meta: { page: number; page_size: number; total: number; counts_by_status: Record<string, number> } };

// Chip status (CL-5: ditolak admin merah, dibatalkan member netral).
export const STATUS: Record<RedemptionStatus, [cls: string, icon: string, label: string]> = {
  REQUESTED: ["wait", "i-hourglass", "Diajukan"],
  APPROVED: ["neu", "i-check", "Disetujui"],
  PROCESSING: ["neu", "i-box", "Diproses"],
  SHIPPED: ["neu", "i-truck", "Dikirim"],
  COMPLETED: ["ok", "i-check-circle", "Selesai"],
  REJECTED: ["err", "i-alert", "Ditolak"],
  CANCELLED: ["neu", "i-x", "Dibatalkan"],
};

export const RISK: Record<Risk, [icon: string, label: string]> = {
  HIGH_VALUE: ["i-flame", "Nilai tinggi"],
  LOW_STOCK: ["i-box", "Stok rendah"],
  PENDING_CORRECTION: ["i-history", "Koreksi tertunda"],
  ACCOUNT_RECENTLY_LINKED: ["i-link", "Baru terhubung"],
};

// Kalimat riwayat per status tujuan (hi-fi A-05.7–A-05.10).
export const HISTORY: Record<RedemptionStatus, string> = {
  REQUESTED: "Diajukan", APPROVED: "Disetujui", PROCESSING: "Diproses", SHIPPED: "Dikirim", COMPLETED: "Selesai",
  REJECTED: "Ditolak", CANCELLED: "Dibatalkan",
};

/** Nomor HP E.164 Indonesia untuk dibaca: +6281234564567 → 0812-3456-4567. */
export function fphone(p: string): string {
  if (!p.startsWith("+62")) return p;
  const d = "0" + p.slice(3);
  return [d.slice(0, 4), d.slice(4, 8), d.slice(8)].filter(Boolean).join("-");
}

export function rdmErr(e: unknown): string {
  if (isApiError(e)) {
    switch (e.code) {
      case "STATE_CONFLICT": return "Status penukaran sudah berubah. Muat ulang antrean.";
      case "SETTING_REQUIRED":
        return e.details?.key === "redemption.refund_grace_days"
          ? "Masa tenggang poin yang dikembalikan belum diisi di Konfigurasi sistem, jadi penolakan ini tidak bisa disimpan."
          : errText(e);
      case "NOT_FOUND": return "Penukaran tidak ditemukan.";
    }
  }
  return errText(e);
}
