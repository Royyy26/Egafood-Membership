"use client";

// A-31 Audit log: hanya baca (tidak ada endpoint ubah/hapus). Terbaru dulu, 50 per halaman dengan kursor.
// Data scope dari backend: baris tanpa database terlihat oleh semua pemegang izin, baris berdatabase hanya bila
// database itu dalam cakupan. Pilihan filter dari GET /admin/audit-logs/facets.
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { request } from "@/lib/client/api";
import { type AdminRef, type CompanyRef, Drawer, errText, fdt, FilterSelect, type Option, useAuthFail } from "../../accurate/common";
import { SkeletonCard } from "@/components/ui";

type Entry = {
  id: string; occurred_at: string; actor_type: "ADMIN" | "MEMBER" | "SYSTEM"; actor: AdminRef | null; action: string;
  entity_type: string; entity_id: string | null; company: CompanyRef | null; before: unknown; after: unknown; request_id: string | null;
};
type Facets = { actions: string[]; entity_types: string[]; actors: AdminRef[] };

const LIMIT = 50;

const ENTITY: Record<string, string> = {
  accurate_account: "Akun Accurate", accurate_database: "Database Accurate", admin: "Admin", admin_user: "Pengguna admin",
  approval: "Approval", approval_request: "Pengajuan approval", customer_mapping: "Mapping customer", delivery_order: "Faktur",
  mapping_evidence: "Bukti mapping", member: "Member", member_user: "Akun member", member_session: "Sesi member",
  provision: "Penyiapan sistem", redemption: "Penukaran", report: "Laporan", report_export: "Ekspor laporan", reward: "Reward",
  reward_category: "Kategori reward", role: "Role", sales_return: "Retur", setting: "Pengaturan", system_setting: "Pengaturan",
  sync_error: "Error sinkron", unclaimed: "Transaksi belum diklaim", unclaimed_export: "Ekspor belum diklaim",
  eligible_products: "Produk program", loyalty_program: "Program poin", sync_record_error: "Error sinkron", excluded_customer: "Customer dikecualikan", point_rule: "Aturan poin", program: "Program poin",
};
const VERB: Record<string, string> = {
  create: "dibuat", update: "diubah", change: "diubah", delete: "dihapus", approve: "disetujui", reject: "ditolak",
  cancel: "dibatalkan", submit: "diajukan", unlink: "diputus", execute: "dijalankan", login: "masuk", login_failed: "gagal masuk",
  login_blocked: "masuk diblokir", logout: "keluar", password_reset: "kata sandi direset", password_reset_issue: "tautan reset kata sandi dibuat", connect: "dihubungkan",
  reconnect: "dihubungkan ulang", disconnect: "diputus", connect_rejected: "koneksi ditolak", token_refresh: "token diperbarui",
  error: "error", activate: "diaktifkan", deactivate: "dinonaktifkan", discover: "ditemukan", sync: "disinkron",
  sync_all: "semua disinkron", resync_range: "sinkron ulang rentang tanggal", schedule: "jadwal sinkron diubah",
  session_reload: "sesi dimuat ulang", points_start: "perhitungan poin dimulai", payload_view: "data mentah dilihat",
  view: "dilihat", ignore: "diabaikan", restore: "dipulihkan", simulate: "disimulasikan", export: "diekspor",
  export_download: "file ekspor diunduh", register: "mendaftar", image_set: "gambar diganti", image_delete: "gambar dihapus",
  stock_adjust: "stok disesuaikan", reorder: "urutan diubah", link: "ditautkan", link_superseded: "tautan diganti",
  retry: "dicoba ulang", retry_result: "hasil coba ulang", invitation_accept: "undangan diterima",
  invitation_reissue: "undangan dibuat ulang", request_documents: "dokumen diminta", conflict_attempt: "percobaan klaim ganda",
  document_overdue: "dokumen lewat batas", end: "diakhiri", draft_set: "draf disimpan", version_create: "versi baru dibuat",
  process: "diproses", ship: "dikirim", complete: "selesai", first_admin: "admin pertama dibuat", roles: "role awal dibuat",
  session_reuse_detected: "pemakaian ulang sesi terdeteksi", reuse_detected: "pemakaian ulang sesi terdeteksi",
  deleted_in_source: "dihapus di Accurate",
};

// Aksi yang tidak pas dirangkai dari ENTITY + VERB (dokumen 49 AU-7).
const ACTION: Record<string, string> = {
  "member.account_delete": "Akun member dihapus", "member.category_change": "Kategori member diubah",
  "member.note_add": "Catatan member ditambah",
};

const entityLabel = (t: string) => ENTITY[t] ?? t;
function actionLabel(a: string): string {
  if (ACTION[a]) return ACTION[a];
  const i = a.indexOf(".");
  if (i < 0) return a;
  const e = ENTITY[a.slice(0, i)], v = VERB[a.slice(i + 1)];
  return e && v ? `${e} ${v}` : a;
}
const actorName = (e: Entry) => e.actor?.name ?? (e.actor_type === "MEMBER" ? "Member" : e.actor_type === "SYSTEM" ? "Sistem" : "Admin");

function fmt(v: unknown): string {
  if (v === undefined) return "—";
  if (v === null) return "kosong";
  if (typeof v === "string") return v;
  if (typeof v === "number" || typeof v === "boolean") return String(v);
  return JSON.stringify(v);
}

/** Baris perbandingan per kolom tingkat atas. Nilai bukan objek ditampilkan sebagai satu baris "nilai". */
function diffRows(before: unknown, after: unknown): { key: string; b: unknown; a: unknown; changed: boolean }[] {
  const obj = (x: unknown) => (x && typeof x === "object" && !Array.isArray(x) ? (x as Record<string, unknown>) : null);
  const ob = obj(before), oa = obj(after);
  if (!ob && !oa) return before == null && after == null ? [] : [{ key: "nilai", b: before ?? undefined, a: after ?? undefined, changed: true }];
  const keys = [...new Set([...Object.keys(ob ?? {}), ...Object.keys(oa ?? {})])];
  return keys.map((k) => {
    const b = ob ? ob[k] : undefined, a = oa ? oa[k] : undefined;
    return { key: k, b, a, changed: JSON.stringify(b) !== JSON.stringify(a) };
  });
}

function Detail({ e, onClose }: { e: Entry; onClose: () => void }) {
  const rows = diffRows(e.before, e.after);
  const both = e.before != null && e.after != null;
  return (
    <Drawer label="Detail audit log" title={actionLabel(e.action)} onClose={onClose} wide>
      <div className="a-sec mt0">
        <dl className="a-kv">
          <dt>Waktu</dt><dd>{fdt(e.occurred_at)}</dd>
          <dt>Pelaku</dt><dd>{actorName(e)}{e.actor_type !== "ADMIN" && <span className="au-sub"> · {e.actor_type === "MEMBER" ? "aplikasi member" : "otomatis"}</span>}</dd>
          <dt>Aksi</dt><dd><span className="a-mono">{e.action}</span></dd>
          <dt>Data</dt><dd>{entityLabel(e.entity_type)}{e.entity_id && <span className="a-mono au-id">{e.entity_id}</span>}</dd>
          <dt>Perusahaan</dt><dd>{e.company?.name ?? "Tidak terkait perusahaan"}</dd>
          {e.request_id && <><dt>ID permintaan</dt><dd><span className="a-mono au-id">{e.request_id}</span></dd></>}
        </dl>
      </div>
      <div className="a-sec">
        <span className="a-xs">{both ? "Perubahan" : e.after != null ? "Data dicatat" : e.before != null ? "Data sebelumnya" : "Isi"}</span>
        {rows.length === 0 ? <p className="a-sm au-none">Aksi ini tidak menyimpan data sebelum atau sesudah.</p> : (
          <div className="a-tbl-wrap au-diff"><table className="a-tbl compact">
            <thead><tr><th>Kolom</th>{e.before != null && <th>Sebelum</th>}{e.after != null && <th>Sesudah</th>}</tr></thead>
            <tbody>{rows.map((r) => (
              <tr key={r.key} className={both && r.changed ? "chg" : undefined}>
                <td className="a-mono">{r.key}</td>
                {e.before != null && <td><span className="au-v">{fmt(r.b)}</span></td>}
                {e.after != null && <td><span className="au-v">{fmt(r.a)}</span></td>}
              </tr>
            ))}</tbody>
          </table></div>
        )}
        {both && (rows.some((r) => r.changed) ? <p className="a-xs au-leg"><i />Kolom yang berubah ditandai.</p>
          : <p className="a-xs au-leg">Nilai sebelum dan sesudah sama.</p>)}
      </div>
    </Drawer>
  );
}

export function AuditScreen() {
  const fail = useAuthFail();
  const [facets, setFacets] = useState<Facets | null>(null);
  const [action, setAction] = useState("");
  const [type, setType] = useState("");
  const [actor, setActor] = useState("");
  const [idText, setIdText] = useState("");
  const [entityId, setEntityId] = useState("");
  // Kursor tiap halaman yang sudah dibuka; indeks 0 = halaman pertama (tanpa kursor).
  const [stack, setStack] = useState<(string | null)[]>([null]);
  const [rows, setRows] = useState<Entry[] | null>(null);
  const [next, setNext] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState<Entry | null>(null);
  const wrap = useRef<HTMLDivElement>(null);

  useEffect(() => {
    request<{ data: Facets }>("GET", "/api/bff/audit-logs/facets").then((r) => setFacets(r.data)).catch((e) => { if (!fail(e)) setFacets({ actions: [], entity_types: [], actors: [] }); });
  }, [fail]);

  const filterKey = `${action}|${type}|${actor}|${entityId}`;
  const [shownKey, setShownKey] = useState(filterKey);
  if (shownKey !== filterKey) { setShownKey(filterKey); setStack([null]); }
  const cursor = stack[stack.length - 1];

  const load = useCallback(() => {
    const u = new URLSearchParams({ limit: String(LIMIT) });
    if (action) u.set("action", action);
    if (type) u.set("entity_type", type);
    if (actor) u.set("actor_id", actor);
    if (entityId) u.set("entity_id", entityId);
    if (cursor) u.set("cursor", cursor);
    let live = true;
    setLoading(true);
    setError(null);
    request<{ data: Entry[]; meta: { next_cursor: string | null } }>("GET", `/api/bff/audit-logs?${u}`)
      .then((r) => { if (live) { setRows(r.data); setNext(r.meta.next_cursor); wrap.current?.scrollTo({ top: 0 }); } })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); })
      .finally(() => { if (live) setLoading(false); });
    return () => { live = false; };
  }, [action, type, actor, entityId, cursor, fail]);
  useEffect(load, [load]);

  const actionOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...(facets?.actions ?? []).map((a) => [a, actionLabel(a)] as Option<string>)
    .sort((x, y) => x[1].localeCompare(y[1], "id"))], [facets]);
  const typeOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...(facets?.entity_types ?? []).map((t) => [t, entityLabel(t)] as Option<string>)
    .sort((x, y) => x[1].localeCompare(y[1], "id"))], [facets]);
  const actorOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...(facets?.actors ?? []).map((a) => [a.id, a.name] as Option<string>)], [facets]);
  const filtered = !!(action || type || actor || entityId);
  const page = stack.length;

  return (
    <div className="au">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Audit log</h1>
          <p className="a-sm">Catatan perubahan data dan aksi penting, terbaru dulu. Hanya bisa dibaca: tidak ada yang bisa mengubah atau menghapusnya.</p>
        </div>
      </div>
      <div className="a-filters au-bar">
        <FilterSelect label="Aksi" value={action} options={actionOpts} onChange={setAction} />
        <FilterSelect label="Jenis data" value={type} options={typeOpts} onChange={setType} />
        <FilterSelect label="Pelaku" value={actor} options={actorOpts} onChange={setActor} />
        <form className="a-in au-id-in" onSubmit={(e) => { e.preventDefault(); setEntityId(idText.trim()); }}>
          <Icon id="i-search" />
          <input type="search" placeholder="ID data, mis. kunci pengaturan" aria-label="Cari ID data" value={idText}
            onChange={(e) => { setIdText(e.target.value); if (!e.target.value) setEntityId(""); }} />
        </form>
        {filtered && <button type="button" className="a-clear" onClick={() => { setAction(""); setType(""); setActor(""); setIdText(""); setEntityId(""); }}>Hapus filter</button>}
      </div>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{error}</span>
        <button type="button" className="o-link" onClick={load}><Icon id="i-refresh" />Coba lagi</button></div>}
      {!rows ? (!error && <SkeletonCard label="Memuat audit log…" />) : (
        <div className="a-card au-card" aria-busy={loading}>
          {rows.length === 0 ? (
            <div className="a-empty"><Icon id="i-history" /><h3>{filtered ? "Tidak ada catatan yang cocok" : "Belum ada catatan"}</h3>
              {filtered && <p>Ubah atau hapus filter untuk melihat catatan lain.</p>}</div>
          ) : (
            <>
              <div className="a-tbl-wrap au-wrap" ref={wrap}><table className="a-tbl au-tbl">
                <thead><tr><th>Waktu</th><th>Pelaku</th><th>Aksi</th><th>Data</th><th>Perusahaan</th></tr></thead>
                <tbody>{rows.map((e) => (
                  <tr key={e.id} aria-selected={open?.id === e.id} tabIndex={0} onClick={() => setOpen(e)}
                    onKeyDown={(k) => (k.key === "Enter" || k.key === " ") && (k.preventDefault(), setOpen(e))} aria-label={`${actionLabel(e.action)}, ${fdt(e.occurred_at)}`}>
                    <td className="au-t">{fdt(e.occurred_at)}</td>
                    <td><b className="au-who">{actorName(e)}</b>{e.actor_type !== "ADMIN" && <span className="au-sub">{e.actor_type === "MEMBER" ? "Aplikasi member" : "Otomatis"}</span>}</td>
                    <td><b className="au-act">{actionLabel(e.action)}</b><span className="au-sub a-mono">{e.action}</span></td>
                    <td>{entityLabel(e.entity_type)}{e.entity_id && <span className="au-sub a-mono au-trunc" title={e.entity_id}>{e.entity_id}</span>}</td>
                    <td>{e.company?.name ?? <span className="mu">—</span>}</td>
                  </tr>
                ))}</tbody>
              </table></div>
              <div className="a-tbl-ft">
                <span>Halaman {page} · {rows.length} catatan{filtered ? " sesuai filter" : ""}. Klik baris untuk melihat isi perubahan.</span>
                <span className="a-sp" />
                <nav className="a-pg" aria-label="Halaman audit log">
                  <button type="button" disabled={loading || page <= 1} aria-label="Halaman sebelumnya" onClick={() => setStack((s) => s.slice(0, -1))}><Icon id="i-chev-l" /></button>
                  <button type="button" aria-current="page" aria-label={`Halaman ${page}`}>{page}</button>
                  <button type="button" disabled={loading || !next} aria-label="Halaman berikutnya" onClick={() => next && setStack((s) => [...s, next])}><Icon id="i-chev-r" /></button>
                </nav>
              </div>
            </>
          )}
        </div>
      )}
      {open && <Detail e={open} onClose={() => setOpen(null)} />}
    </div>
  );
}
