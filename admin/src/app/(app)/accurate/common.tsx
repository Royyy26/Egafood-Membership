"use client";

// Bagian bersama layar Integrasi Accurate (A-02, A-26, A-27, A-28): tipe respons API, format waktu dan angka,
// label, pesan error, dialog, menu, dan toast. Semua nama perusahaan, jumlah database, dan nilai pengaturan
// berasal dari backend; tidak ada di kode.
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { isApiError, request, waitText } from "@/lib/client/api";

// ---------- tipe respons ----------

export type AdminRef = { id: string; name: string };
export type CompanyRef = { database_id: string; name: string };
export type Approval = { id: string; action_type: string; maker: { name: string }; created_at: string };

export type Account = {
  id: string;
  auth_type: "OAUTH" | "API_TOKEN";
  user_email: string | null;
  connection_status: "CONNECTED" | "AUTH_ERROR" | "SCOPE_ERROR" | "DISCONNECTED";
  last_connected_at: string | null;
  token_expires_at: string | null;
  scopes: string[];
  connected_by: AdminRef | null;
  last_error_at: string | null;
  last_error_code: string | null;
  database_count: { total: number; active: number; new: number };
  pending_approval: Approval | null;
};

export type Db = {
  id: string;
  name: string;
  accurate_db_id: number;
  display_status: "POINTS_RUNNING" | "POINTS_PAUSED" | "NOT_ACTIVE" | "PROBLEM" | "DEACTIVATED";
  discovery_status: "DISCOVERED" | "DISCOVERY_MISSING";
  integration_status: "INACTIVE" | "ACTIVE" | "DEACTIVATED";
  connection_status: "NOT_OPENED" | "CONNECTED" | "SESSION_ERROR" | "LICENSE_EXPIRED";
  point_processing_status: "RUNNING" | "PAUSED";
  point_processing_pause_reason: string | null;
  last_success_sync_at: string | null;
  last_failed_sync_at: string | null;
  failing_since: string | null;
  pending_points: number;
  pending_approval: Approval | null;
  customer_count: number;
  delivery_order_count: number;
};

export type RunStatus = "RUNNING" | "SUCCEEDED" | "PARTIAL" | "FAILED" | "CANCELLED";

export type Run = {
  id: string;
  entity: string;
  trigger_type: string;
  status: RunStatus;
  started_at: string | null;
  finished_at: string | null;
  fetched_count: number;
  failed_count: number;
};

export type Detail = Db & {
  sync_interval_minutes: number | null;
  backfill_from_date: string | null;
  license_end: string | null;
  eligible_products_count: number;
  cursors: { entity: string; watermark: string | null }[];
  recent_runs: Run[];
  last_error: { code: string; at: string; suggested_action: string } | null;
  // A-02.7 (dokumen 32): langkah sebelum perhitungan poin bisa dinyalakan.
  points_readiness: {
    ready: boolean; startable: boolean; unevaluated_delivery_orders: number;
    steps: { code: string; done: boolean; blocking: boolean }[];
  } | null;
};

export type SyncError = {
  id: string;
  company: CompanyRef;
  entity: string;
  accurate_id: number | null;
  document_number: string | null;
  error_code: string;
  message: string;
  status: "OPEN" | "RETRIED" | "IGNORED" | "RESOLVED";
  run_id: string;
  created_at: string;
  resolved_at: string | null;
  resolved_by: AdminRef | null;
  resolution_note: string | null;
  has_payload: boolean;
  can_retry: boolean;
};

export type SyncRunItem = {
  id: string;
  company: CompanyRef;
  entity: string;
  trigger_type: string;
  triggered_by: AdminRef | null;
  range_from: string | null;
  range_to: string | null;
  status: RunStatus;
  started_at: string;
  finished_at: string | null;
  fetched_count: number;
  created_count: number;
  updated_count: number;
  unchanged_count: number;
  failed_count: number;
  error_code: string | null;
  error_summary: string | null;
  errors?: SyncError[];
};

export const BASE = "/api/bff/integrations/accurate";

// ---------- format ----------

export const num = new Intl.NumberFormat("id-ID");
// Zona waktu mengikuti browser admin; tidak ada zona waktu di kode.
const dt = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
const dty = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });
export const tm = new Intl.DateTimeFormat("id-ID", { hour: "2-digit", minute: "2-digit" });
const tms = new Intl.DateTimeFormat("id-ID", { hour: "2-digit", minute: "2-digit", second: "2-digit" });
const dd = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" });
const dm = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short" });

const parts = (f: Intl.DateTimeFormat, s: string) => Object.fromEntries(f.formatToParts(new Date(s)).map((x) => [x.type, x.value]));
/** "23 Nov 10.40" */
export const fdt = (s: string | null) => {
  if (!s) return "—";
  const p = parts(dt, s);
  return `${p.day} ${p.month} ${p.hour}.${p.minute}`;
};
/** "23 Nov 2026 10.40" */
export const fdty = (s: string | null) => {
  if (!s) return "—";
  const p = parts(dty, s);
  return `${p.day} ${p.month} ${p.year} ${p.hour}.${p.minute}`;
};
export const ftm = (s: string) => {
  const p = parts(tm, s);
  return `${p.hour}.${p.minute}`;
};
export const ftms = (s: string) => {
  const p = parts(tms, s);
  return `${p.hour}.${p.minute}.${p.second}`;
};
const isToday = (s: string) => new Date(s).toDateString() === new Date().toDateString();
/** Waktu ringkas: jam saja bila hari ini (A-02 "Gagal sejak 09.12"). */
export const fsince = (s: string) => (isToday(s) ? ftm(s) : fdt(s));
const day = (s: string) => new Date(s.length === 10 ? s + "T00:00:00" : s);
export const fdate = (s: string | null) => (s ? dd.format(day(s)) : "—");
/** Rentang tanggal ringkas: "16–22 Nov", "1–31 Okt", atau "sejak 1 Nov". */
export function frange(from: string | null, to: string | null): string {
  if (!from) return "";
  if (!to) return `sejak ${dm.format(day(from))}`;
  const a = day(from), b = day(to);
  if (a.getMonth() === b.getMonth() && a.getFullYear() === b.getFullYear()) return `${a.getDate()}–${dm.format(b)}`;
  if (a.getFullYear() !== b.getFullYear()) return `${dd.format(a)}–${dd.format(b)}`;
  return `${dm.format(a)}–${dm.format(b)}`;
}
/** Lama run: "38 dtk", "2 mnt 3 dtk". */
export function fdur(from: string, to: string | null): string {
  const sec = Math.max(0, Math.round(((to ? Date.parse(to) : Date.now()) - Date.parse(from)) / 1000));
  if (sec < 60) return `${sec} dtk`;
  const m = Math.floor(sec / 60), r = sec % 60;
  if (m < 60) return r ? `${m} mnt ${r} dtk` : `${m} mnt`;
  return `${Math.floor(m / 60)} jam ${m % 60} mnt`;
}
export const today = () => {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
};

// ---------- label ----------

export const ENTITY: Record<string, string> = {
  CUSTOMER: "Customer", ITEM: "Item", DELIVERY_ORDER: "Pengiriman (lama)", SALES_INVOICE: "Faktur", SALES_RETURN: "Retur",
  RECONCILE_DELIVERY_ORDER: "Rekonsiliasi faktur",
};
/** Pemicu dalam kalimat (A-02: "10.40 · terjadwal · 12 diambil"). */
export const TRIGGER: Record<string, string> = {
  SCHEDULED: "terjadwal", MANUAL: "manual", WEBHOOK: "webhook", RECONCILE: "rekonsiliasi", BACKFILL: "ambil awal",
  RESYNC_RANGE: "sinkron ulang",
};
/** Pemicu sebagai label (A-27, A-28). */
export const TRIGGER_T: Record<string, string> = {
  SCHEDULED: "Terjadwal", MANUAL: "Manual", WEBHOOK: "Webhook", RECONCILE: "Rekonsiliasi", BACKFILL: "Ambil awal",
  RESYNC_RANGE: "Sinkron ulang",
};
export const RUN_STATUS: Record<RunStatus, [string, string]> = {
  RUNNING: ["", "berjalan"], SUCCEEDED: ["ok", "berhasil"], PARTIAL: ["warn", "sebagian gagal"],
  FAILED: ["err", "gagal"], CANCELLED: ["", "dibatalkan"],
};
export const ERROR_STATUS: Record<SyncError["status"], string> = {
  OPEN: "Terbuka", RETRIED: "Dicoba ulang", IGNORED: "Diabaikan", RESOLVED: "Selesai",
};
export const ACTION: Record<string, string> = {
  DATABASE_ACTIVATION: "Aktivasi", DATABASE_DEACTIVATION: "Penonaktifan", DATABASE_RESYNC_RANGE: "Sinkron ulang",
  ACCURATE_ACCOUNT_DISCONNECT: "Pemutusan akun",
};

/** Hasil run (hi-fi A-27/A-28): chip status, kode error di bawahnya. */
export function RunResult({ status, code }: { status: RunStatus; code?: string | null }) {
  if (status === "RUNNING") return <span className="b-run"><span className="sp" aria-hidden="true" />Berjalan</span>;
  const [c, i, t] = ({
    SUCCEEDED: ["ok", "i-check", "Berhasil"], PARTIAL: ["wait", "i-alert", "Sebagian"],
    FAILED: ["err", "i-x", "Gagal"], CANCELLED: ["neu", "i-clock", "Dibatalkan"],
  } as const)[status];
  return (
    <>
      <span className={"a-st " + c}><Icon id={i} />{t}</span>
      {code && <span className="sub"><span className="a-mono">{code}</span></span>}
    </>
  );
}

/** Nama dokumen: nomor bila tersimpan, ID Accurate bila gagal dibaca (dokumen 23 §3 butir 13). */
export function docLabel(e: SyncError): React.ReactNode {
  const ent = ENTITY[e.entity] ?? e.entity;
  if (e.document_number) return <>{ent} {e.document_number}</>;
  if (e.accurate_id != null) return <>{ent} <span className="a-mono">ID {e.accurate_id}</span></>;
  return ent;
}
export const docText = (e: SyncError) =>
  `${ENTITY[e.entity] ?? e.entity} ${e.document_number ?? (e.accurate_id != null ? `ID ${e.accurate_id}` : "")}`.trim();

// ---------- error ----------

/** Saran per suggested_action dari backend (A-02.4, A-27.3). */
export const SUGGEST: Record<string, string[]> = {
  RELOAD_SESSION: ["Muat ulang sesi.", "Pastikan akun integrasi masih punya akses ke database ini di Accurate.", "Buka log untuk pesan lengkap dari Accurate."],
  RECONNECT_ACCOUNT: ["Super Admin menghubungkan ulang akun Accurate.", "Pastikan izin akses yang diminta disetujui di halaman Accurate."],
  RENEW_LICENSE: ["Perpanjang lisensi database ini di Accurate.", "Setelah diperpanjang, muat ulang sesi."],
  RETRY: ["Sistem mencoba lagi otomatis pada jadwal berikutnya.", "Bila berulang, buka log untuk rinciannya."],
  CONTACT_SUPPORT: ["Buka log untuk rinciannya.", "Hubungi tim teknis bila error berulang."],
  CONFIGURE_SETTINGS: ["Super Admin mengisi pengaturan sinkron di Konfigurasi sistem.", "Sinkron berikutnya berjalan otomatis setelah pengaturan diisi."],
};
export const ERR_TITLE: Record<string, string> = {
  SESSION_ERROR: "Accurate menolak membuka sesi database ini.",
  LICENSE_EXPIRED: "Lisensi database ini di Accurate sudah habis.",
  ACCURATE_AUTH_ERROR: "Akun Accurate perlu dihubungkan ulang.",
  AUTH_ERROR: "Akun Accurate perlu dihubungkan ulang.",
  SCOPE_ERROR: "Izin akses akun Accurate tidak lengkap.",
  SETTING_REQUIRED: "Pengaturan sinkron di Konfigurasi sistem belum diisi.",
};


export function errText(e: unknown): string {
  if (!isApiError(e)) return "Terjadi kesalahan. Coba lagi.";
  switch (e.code) {
    case "NETWORK": return "Server tidak bisa dihubungi. Periksa koneksi lalu coba lagi.";
    case "ACCURATE_DISCONNECTED": return "Akun Accurate tidak terhubung. Hubungkan ulang akun dulu.";
    case "LICENSE_EXPIRED": return "Lisensi database ini di Accurate sudah habis.";
    case "APPROVAL_ALREADY_PENDING": return "Sudah ada pengajuan yang sama yang menunggu persetujuan.";
    case "STATE_CONFLICT": return "Datanya sudah berubah. Muat ulang lalu coba lagi.";
    case "ACCURATE_AUTH_ERROR": return "Accurate menolak akses akun. Akun perlu dihubungkan ulang.";
    case "ACCURATE_UNAVAILABLE": return "Accurate tidak bisa dihubungi saat ini. Coba beberapa saat lagi.";
    case "SETTING_REQUIRED": return "Pengaturan yang dibutuhkan belum diisi di Konfigurasi sistem.";
    case "FORBIDDEN": return "Anda tidak punya izin untuk aksi ini.";
    case "NOT_FOUND": return "Data tidak ditemukan atau di luar cakupan data Anda.";
    case "RATE_LIMITED": return `Terlalu banyak permintaan. Coba lagi dalam ${waitText(e.retryAfter)}.`;
    case "VALIDATION_FAILED": return "Periksa kembali isian yang ditandai.";
    default: return "Terjadi kesalahan di server. Coba lagi; bila berulang, hubungi tim teknis.";
  }
}

/** Sesi admin habis → kembali ke halaman masuk. Mengembalikan true bila sudah ditangani. */
export function useAuthFail() {
  const router = useRouter();
  return useCallback((e: unknown) => {
    if (isApiError(e) && e.status === 401) {
      router.replace("/masuk?berakhir=1");
      return true;
    }
    return false;
  }, [router]);
}

/** Memberi tahu sidebar bahwa jumlah error terbuka mungkin berubah. */
export const SYNC_ERRORS_EVENT = "eg:sync-errors";
export const notifySyncErrors = () => window.dispatchEvent(new Event(SYNC_ERRORS_EVENT));

// ---------- toast ----------

export type Toast = { text: string; err?: boolean };

export function useToast() {
  const [toast, setToast] = useState<Toast | null>(null);
  useEffect(() => {
    if (!toast) return;
    const t = setTimeout(() => setToast(null), 6000);
    return () => clearTimeout(t);
  }, [toast]);
  const el = toast && (
    <div className="a-toast-at">
      <div className="a-toast" role={toast.err ? "alert" : "status"}>
        <Icon id={toast.err ? "i-alert" : "i-check-circle"} />
        <span className="tx">{toast.text}</span>
        <button type="button" className="act" onClick={() => setToast(null)}>Tutup</button>
      </div>
    </div>
  );
  return [el, setToast] as const;
}

// ---------- formulir dan dialog ----------

/** Kirim formulir: satu Idempotency-Key per dialog sehingga klik ganda tidak membuat dua pengajuan atau job. */
export function useSubmit(url: string, onAuth: (e: unknown) => boolean, method = "POST", toText: (e: unknown) => string = errText) {
  const key = useRef<string>(crypto.randomUUID());
  const [sending, setSending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  async function send<T = unknown>(body: unknown): Promise<{ ok: true; data: T } | { ok: false }> {
    setSending(true);
    setError(null);
    setFields({});
    try {
      const r = await request<{ data: T }>(method, url, body, { "idempotency-key": key.current });
      return { ok: true, data: r?.data };
    } catch (e) {
      if (onAuth(e)) return { ok: false };
      if (isApiError(e) && e.fields) setFields(e.fields);
      setError(toText(e));
      return { ok: false };
    } finally {
      setSending(false);
    }
  }
  return { send, sending, error, fields };
}

export const FIELD_ERR: Record<string, string> = {
  REQUIRED: "Wajib diisi.", INVALID: "Tidak valid.", INVALID_FORMAT: "Format tidak valid.", IN_FUTURE: "Tidak boleh melewati hari ini.",
  BEFORE_FROM: "Harus sama atau setelah tanggal awal.", OUT_OF_RANGE: "Nilai di luar batas yang diizinkan.",
  TOO_SHORT: "Minimal 5 karakter.", MIN_3: "Minimal 3 karakter.", TOO_LONG: "Maksimal 500 karakter.", MISMATCH: "Tidak sama dengan email akun.",
  BELOW_MINIMUM: "Lebih pendek dari batas minimum di Konfigurasi sistem.",
  // Program poin (dokumen 32)
  MIN_TOMORROW: "Paling cepat besok.", MUST_BE_PROGRAM_START: "Versi pertama berlaku sejak tanggal mulai program.",
  NOT_AFTER_LATEST: "Harus setelah tanggal versi terakhir.", AFTER_PROGRAM_END: "Melewati tanggal berakhir program.",
  BEFORE_PROGRAM_START: "Sebelum tanggal mulai program.", BEFORE_START: "Harus setelah tanggal mulai.",
  NOT_EARLIER: "Harus lebih awal dari tanggal berakhir sekarang.", TAKEN: "Sudah dipakai program lain.",
  NOT_SUPPORTED: "Belum didukung.", INVALID_LENGTH: "Panjang tidak sesuai.", EMPTY: "Belum ada perubahan.",
  DUPLICATE_ITEM: "Item yang sama dipilih dua kali.", ITEM_NOT_FOUND: "Item tidak ada di database ini.",
  ALREADY_SELECTED: "Item sudah menjadi produk program.", NOT_SELECTED: "Item bukan produk program.",
  NOT_FOUND: "Tidak ditemukan di database ini.",
};

export function Hint({ code, text }: { code?: string; text?: string }) {
  if (code) return <span className="hint err"><Icon id="i-alert" />{FIELD_ERR[code] ?? "Tidak valid."}</span>;
  return text ? <span className="hint">{text}</span> : null;
}

/** Validasi alasan 5–500 karakter di sisi browser (backend tetap memeriksa). */
export function reasonErr(r: string, touched: boolean): string | undefined {
  if (!touched) return undefined;
  if (r.length === 0) return "REQUIRED";
  if (r.length < 5) return "TOO_SHORT";
  return undefined;
}

export function Frame({ title, alert, width = 560, children, foot, onClose }: {
  title: string; alert?: boolean; width?: number; children: React.ReactNode; foot: React.ReactNode; onClose: () => void;
}) {
  useEffect(() => {
    const prev = document.activeElement as HTMLElement | null;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("keydown", onKey);
      prev?.focus?.();
    };
  }, [onClose]);
  return (
    <div className="a-overlay fixed" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className="a-dlg" role={alert ? "alertdialog" : "dialog"} aria-modal="true" aria-labelledby="dlg-t" style={{ width }}>
        <div className="hd"><h2 className="a-h2" id="dlg-t">{title}</h2></div>
        <div className="bd">{children}</div>
        <div className="ft">{foot}</div>
      </div>
    </div>
  );
}

/** Laci kanan (A-02 panel, A-28.2, A-28.5). */
export function Drawer({ label, title, chip, children, foot, onClose, wide }: {
  label: string; title: React.ReactNode; chip?: React.ReactNode; children: React.ReactNode; foot?: React.ReactNode; onClose: () => void;
  wide?: boolean;
}) {
  const closeRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    const prev = document.activeElement as HTMLElement | null;
    closeRef.current?.focus();
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("keydown", onKey);
      prev?.focus?.();
    };
  }, [onClose]);
  return (
    <>
      <div className="a-dim" onClick={onClose} aria-hidden="true" />
      <aside className={"a-panel a-drawer" + (wide ? " wide" : "")} role="dialog" aria-modal="false" aria-label={label}>
        <div className="hd">
          <h2 className="a-h3">{title}</h2>
          {chip}
          <button ref={closeRef} type="button" className="a-btn gho ico sm" aria-label="Tutup panel" onClick={onClose}><Icon id="i-x" /></button>
        </div>
        <div className="bd">{children}</div>
        {foot && <div className="ft">{foot}</div>}
      </aside>
    </>
  );
}

/** Menu melayang di dekat tombol pemicu; tertutup dengan Escape atau klik di luar. */
export function PopMenu({ at, label, align = "right", width, onClose, children }: {
  at: DOMRect; label: string; align?: "left" | "right"; width?: number; onClose: () => void; children: React.ReactNode;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const [top, setTop] = useState(at.bottom + 4);
  useLayoutEffect(() => {
    const h = ref.current?.offsetHeight ?? 0;
    if (at.bottom + 4 + h > window.innerHeight - 8) setTop(Math.max(8, at.top - h - 4));
    ref.current?.querySelector<HTMLElement>("[role^=menuitem]")?.focus();
  }, [at]);
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    const onDown = (e: MouseEvent) => !ref.current?.contains(e.target as Node) && onClose();
    document.addEventListener("keydown", onKey);
    document.addEventListener("mousedown", onDown);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("mousedown", onDown);
    };
  }, [onClose]);
  const pos = align === "right" ? { right: window.innerWidth - at.right } : { left: at.left };
  return (
    <div ref={ref} className="a-menu fixed" role="menu" aria-label={label} style={{ top, ...pos, width }}>
      {children}
    </div>
  );
}

export type Option<T extends string> = [T, string];

/** Filter bentuk chip "Label: Nilai ▾" (hi-fi A-28.1). */
export function FilterSelect<T extends string>({ label, value, options, onChange }: {
  label: string; value: T; options: Option<T>[]; onChange: (v: T) => void;
}) {
  const [at, setAt] = useState<DOMRect | null>(null);
  const cur = options.find((o) => o[0] === value)?.[1] ?? options[0]?.[1];
  return (
    <>
      <button type="button" className={"a-fchip" + (value !== options[0]?.[0] ? " on" : "")} aria-haspopup="menu" aria-expanded={!!at}
        onClick={(e) => setAt(at ? null : (e.currentTarget as HTMLElement).getBoundingClientRect())}>
        {label}: <b className="fw6 ml4">{cur}</b><Icon id="i-chev-d" />
      </button>
      {at && (
        <PopMenu at={at} label={label} align="left" width={260} onClose={() => setAt(null)}>
          {options.map(([v, t]) => (
            <button key={v} type="button" className="mi" role="menuitemradio" aria-checked={v === value}
              onClick={() => { setAt(null); onChange(v); }}>
              <span className="tx">{t}</span>
              {v === value && <Icon id="i-check" className="ck" />}
            </button>
          ))}
        </PopMenu>
      )}
    </>
  );
}

/** Kartu dengan judul (hi-fi c-card). */
export function Card({ title, extra, children }: { title: string; extra?: React.ReactNode; children: React.ReactNode }) {
  return (
    <section className="a-card c-card">
      <div className="hd"><h2 className="a-h3">{title}</h2>{extra}</div>
      {children}
    </section>
  );
}

export function EmptyCard({ icon, title, text, children, height }: {
  icon?: string; title: string; text?: string; children?: React.ReactNode; height?: number;
}) {
  return (
    <div className="a-card" style={{ minHeight: height, display: height ? "grid" : undefined, placeItems: height ? "center" : undefined }}>
      <div className="a-empty">
        {icon ? <Icon id={icon} /> : <svg width="120" height="104" aria-hidden="true"><use href="#ill-server" /></svg>}
        <h3>{title}</h3>
        {text && <p>{text}</p>}
        {children}
      </div>
    </div>
  );
}
