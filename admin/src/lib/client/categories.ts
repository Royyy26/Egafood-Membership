"use client";

// Kategori member dari backend (dokumen 51 KM-3/KM-4): daftar diatur Super Admin, bukan konstanta di kode.
// Satu salinan per tab browser, dimuat sekali dan dimuat ulang setelah tambah/ubah/hapus kategori.
import { useEffect, useMemo, useSyncExternalStore } from "react";
import { request } from "./api";

export type MemberCategory = {
  code: string; name: string; description: string | null; sort_order: number; is_active: boolean; is_default: boolean;
  member_count: number; rule_count: number; reward_count: number; in_use: boolean; updated_at: string;
};

const EMPTY: MemberCategory[] = [];
let cache: MemberCategory[] | null = null;
let loading: Promise<void> | null = null;
const subs = new Set<() => void>();

function load(force = false): Promise<void> {
  if (loading && !force) return loading;
  loading = request<{ data: MemberCategory[] }>("GET", "/api/bff/member-categories")
    .then((r) => {
      cache = r.data;
      subs.forEach((f) => f());
    })
    .catch(() => {
      loading = null; // dicoba lagi saat komponen berikutnya dipasang; label jatuh ke kode kategori
    });
  return loading;
}

/** Muat ulang daftar kategori (setelah CRUD di halaman Kategori member). */
export const reloadCategories = () => load(true);

function subscribe(f: () => void) {
  subs.add(f);
  return () => subs.delete(f);
}

/** Semua kategori (aktif dan nonaktif) dalam urutan tampil; [] selama memuat. */
export function useCategories(): MemberCategory[] {
  const list = useSyncExternalStore(subscribe, () => cache ?? EMPTY, () => EMPTY);
  useEffect(() => {
    if (!cache) void load();
  }, []);
  return list;
}

/** Peta kode → nama tampilan; kode yang belum dikenal ditampilkan apa adanya oleh pemanggil (`names[c] ?? c`). */
export function useCategoryNames(): Record<string, string> {
  const list = useCategories();
  return useMemo(() => Object.fromEntries(list.map((c) => [c.code, c.name])), [list]);
}
