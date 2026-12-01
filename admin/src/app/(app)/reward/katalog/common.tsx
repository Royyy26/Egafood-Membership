"use client";

// Tipe, label, dan pesan A-22 Katalog reward dan A-23 Form reward (kontrak openapi.yaml /admin/rewards dan
// /admin/reward-categories, dokumen 39). Ambang stok rendah dan semua nilai lain berasal dari backend.
import { Icon } from "@/components/Icon";
import { isApiError } from "@/lib/client/api";
import { errText } from "../../accurate/common";

export const RW_BASE = "/api/bff/rewards";
export const CAT_BASE = "/api/bff/reward-categories";

export type RewardStatus = "DRAFT" | "ACTIVE" | "INACTIVE";
export type MemberCategory = "DISTRIBUTOR" | "AGENT" | "CUSTOMER";
export const MEMBER_CATEGORIES: MemberCategory[] = ["DISTRIBUTOR", "AGENT", "CUSTOMER"];

export type Category = { id: string; name: string; sort_order: number; active: boolean; reward_count: number };

export type Reward = {
  id: string;
  name: string;
  category: { id: string; name: string; active: boolean } | null;
  required_points: number;
  stock: number;
  low_stock: boolean;
  status: RewardStatus;
  start_at: string | null;
  end_at: string | null;
  target_categories: MemberCategory[];
  has_image: boolean;
  redeemed_count: number;
  updated_at: string;
};

export type Movement = {
  change: number; stock_after: number;
  reason: "INITIAL" | "MANUAL_ADJUST" | "REDEMPTION" | "REDEMPTION_CANCELLED" | "REDEMPTION_REJECTED_RESTOCK";
  redemption_number: string | null; admin_name: string | null; note: string | null; at: string;
};

export type RewardDetail = Reward & {
  description: string | null;
  terms: string | null;
  in_progress_count: number;
  can_delete: boolean;
  stock_movements: Movement[];
};

export type ListPage = {
  data: Reward[];
  meta: {
    page: number; page_size: number; total: number; counts_by_status: Record<string, number>;
    low_stock_count: number | null; low_stock_threshold: number | null;
  };
};

export const STATUS: Record<RewardStatus, [cls: string, icon: string, label: string]> = {
  ACTIVE: ["ok", "i-check-circle", "Aktif"],
  DRAFT: ["wait", "i-doc", "Draf"],
  INACTIVE: ["neu", "i-x", "Nonaktif"],
};

export const MOVE: Record<Movement["reason"], string> = {
  INITIAL: "Stok awal",
  MANUAL_ADJUST: "Penyesuaian manual",
  REDEMPTION: "Penukaran",
  REDEMPTION_CANCELLED: "Penukaran dibatalkan",
  REDEMPTION_REJECTED_RESTOCK: "Penukaran ditolak, stok kembali",
};

/** Gambar lewat proksi admin; updated_at dipakai agar gambar baru langsung tampil. */
export const imgSrc = (r: Pick<Reward, "id" | "updated_at">) => `/api/reward-image/${r.id}?v=${encodeURIComponent(r.updated_at)}`;

export function Thumb({ r, size = 40 }: { r: Pick<Reward, "id" | "updated_at" | "has_image" | "name">; size?: number }) {
  return (
    <span className="a-thumb" style={{ width: size, height: size, overflow: "hidden" }}>
      {r.has_image
        ? <img src={imgSrc(r)} alt="" loading="lazy" style={{ width: "100%", height: "100%", objectFit: "cover" }} />
        : <Icon id="i-gift" />}
    </span>
  );
}

const FIELD: Record<string, string> = {
  REQUIRED: "Wajib diisi.", INVALID: "Tidak valid.", OUT_OF_RANGE: "Nilai di luar batas yang diizinkan.",
  LENGTH: "Panjang tidak sesuai batas.", TOO_LONG: "Terlalu panjang.", BEFORE_START: "Harus setelah waktu mulai.",
  INACTIVE: "Kategori ini nonaktif. Pilih kategori aktif.", NOT_ALLOWED: "Role Anda hanya boleh mengubah nama, deskripsi, syarat, dan gambar.",
  DUPLICATE: "Nama sudah dipakai kategori lain.", INCOMPLETE: "Urutan harus berisi semua kategori.",
  NOT_AN_IMAGE: "Berkas bukan gambar JPG, PNG, atau WebP.", TOO_LARGE: "Ukuran berkas melebihi 5 MB.",
};

export function Hint({ code, text }: { code?: string; text?: string }) {
  if (code) return <span className="hint err"><Icon id="i-alert" />{FIELD[code] ?? "Tidak valid."}</span>;
  return text ? <span className="hint">{text}</span> : null;
}

export function rwErr(e: unknown): string {
  if (isApiError(e)) {
    if (e.code === "STATE_CONFLICT" && e.reason === "HAS_REDEMPTIONS") return "Reward ini sudah pernah ditukar, jadi tidak bisa dihapus. Nonaktifkan saja.";
    if (e.code === "STATE_CONFLICT") return "Reward sudah diubah admin lain. Muat ulang lalu ulangi perubahan Anda.";
    if (e.code === "NOT_FOUND") return "Reward tidak ditemukan atau sudah dihapus.";
    if (e.code === "FORBIDDEN" && e.fields) return "Role Anda hanya boleh mengubah nama, deskripsi, syarat, dan gambar.";
    if (e.status === 503) return "Penyimpanan gambar belum dikonfigurasi di server.";
  }
  return errText(e);
}

/** ISO → nilai <input type="datetime-local"> di zona waktu browser. */
export function toLocal(s: string | null): string {
  if (!s) return "";
  const d = new Date(s);
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`;
}

export const fromLocal = (v: string) => (v ? new Date(v).toISOString() : null);
