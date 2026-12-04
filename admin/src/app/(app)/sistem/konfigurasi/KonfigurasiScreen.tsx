"use client";

// A-32 Konfigurasi sistem. Daftar kunci dan tipenya dari backend (GET /admin/settings); nilainya data bisnis yang
// diisi admin (SK-10). Kunci wajib yang kosong membuat fitur pemakainya menolak berjalan (SETTING_REQUIRED).
// Simpan = PUT /admin/settings/{key}, divalidasi backend dan tercatat di audit log.
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { request } from "@/lib/client/api";
import { type AdminRef, errText, fdt, Frame, num, useAuthFail, useSubmit, useToast } from "../../accurate/common";
import { SkeletonCard } from "@/components/ui";

type Setting = {
  key: string; value: unknown; is_set: boolean; required: boolean; description: string | null;
  type: "integer" | "boolean" | "string"; min?: number; max?: number; max_length?: number;
  updated_at: string | null; updated_by: AdminRef | null;
};

// Kelompok dari awalan kunci (namespace kunci adalah kemampuan sistem, bukan data bisnis).
const GROUPS: [string, string][] = [
  ["mapping", "Customer mapping"], ["membership", "Member"], ["otp", "OTP dan keamanan masuk member"],
  ["points", "Poin"], ["unclaimed", "Transaksi belum diklaim"], ["redemption", "Penukaran poin"], ["reward", "Reward"],
  ["sync", "Sinkron Accurate"], ["overview", "Overview"], ["reports", "Laporan"], ["uploads", "Unggahan berkas"], ["support", "Layanan member"],
];
const groupOf = (k: string) => k.split(".")[0];

const VALUE_ERR: Record<string, string> = {
  REQUIRED: "Wajib diisi.", MUST_BE_INTEGER: "Harus bilangan bulat.", OUT_OF_RANGE: "Di luar batas yang diizinkan.",
  MUST_BE_BOOLEAN: "Pilih Ya atau Tidak.", LENGTH: "Panjang teks tidak sesuai.", MUST_BE_STRING: "Harus berupa teks.",
  INVALID_FORMAT: "Format nomor tidak valid. Gunakan nomor HP Indonesia, mis. 0812xxxxxxxx.",
};

/** Deskripsi tanpa rujukan dokumen di akhir, mis. "(RM-3)" atau "(A §4.6)". */
function label(s: Setting): string {
  const d = s.description ?? s.key;
  return d.replace(/\s*\([^()]*(?:[A-Z]{1,4}-?\d|§)[^()]*\)\s*$/, "").replace(/;\s*hanya bila .*$/, "");
}
function show(s: Setting): React.ReactNode {
  if (!s.is_set || s.value == null) return <span className="mu">Belum diisi</span>;
  if (s.type === "boolean") return s.value ? "Ya" : "Tidak";
  if (s.type === "integer") {
    const d = durationText(s.key, Number(s.value));
    return <>{num.format(Number(s.value))}{d && <span className="mu"> ({d})</span>}</>;
  }
  return String(s.value);
}
/** Nilai waktu dalam detik/menit ditambah keterangan yang mudah dibaca, mis. 900 detik → "15 menit" (dokumen 49 AU-13). */
function durationText(key: string, v: number): string | null {
  const sec = key.endsWith("_seconds") ? v : key.endsWith("_minutes") ? v * 60 : null;
  if (sec == null || !Number.isFinite(sec) || sec <= 0) return null;
  if (sec % 86400 === 0) return `${num.format(sec / 86400)} hari`;
  if (sec % 3600 === 0) return `${num.format(sec / 3600)} jam`;
  if (sec % 60 === 0) return `${num.format(sec / 60)} menit`;
  return null;
}

function range(s: Setting): string | null {
  if (s.type === "integer" && s.min != null && s.max != null) return `Bilangan bulat ${num.format(s.min)} sampai ${num.format(s.max)}`;
  if (s.type === "string" && s.max_length) return `Teks, paling panjang ${s.max_length} karakter`;
  return null;
}

function EditDialog({ s, onClose, onSaved }: { s: Setting; onClose: () => void; onSaved: (x: Setting) => void }) {
  const fail = useAuthFail();
  const { send, sending, error, fields } = useSubmit(`/api/bff/settings/${s.key}`, fail, "PUT");
  const [v, setV] = useState<string>(s.value == null ? "" : String(s.value));
  const [local, setLocal] = useState<string | null>(null);
  const hint = range(s);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    let value: unknown = v.trim();
    if (s.type === "integer") {
      if (!/^-?\d+$/.test(v.trim())) return setLocal("MUST_BE_INTEGER");
      const n = Number(v.trim());
      if ((s.min != null && n < s.min) || (s.max != null && n > s.max)) return setLocal("OUT_OF_RANGE");
      value = n;
    } else if (s.type === "boolean") {
      if (v !== "true" && v !== "false") return setLocal("MUST_BE_BOOLEAN");
      value = v === "true";
    } else if (!String(value)) return setLocal("REQUIRED");
    setLocal(null);
    const r = await send<Setting>({ value });
    if (r.ok) onSaved(r.data);
  }
  const code = local ?? fields.value;
  return (
    <Frame title="Ubah pengaturan" onClose={onClose} width={520}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" form="cf-form" className="a-btn pri" disabled={sending}>{sending ? "Menyimpan…" : "Simpan"}</button>
      </>}>
      <form id="cf-form" onSubmit={submit} className="cf-form">
        <p className="cf-desc"><b>{label(s)}</b><span className="a-mono a-xs">{s.key}</span></p>
        <dl className="a-kv">
          <dt>Nilai sekarang</dt><dd>{show(s)}</dd>
          {s.updated_at && <><dt>Terakhir diubah</dt><dd>{fdt(s.updated_at)}{s.updated_by ? ` oleh ${s.updated_by.name}` : ""}</dd></>}
        </dl>
        {s.type === "boolean" ? (
          <fieldset className="cf-radio">
            <legend>Nilai baru <span className="req">*</span></legend>
            {[["true", "Ya"], ["false", "Tidak"]].map(([k, t]) => (
              <label key={k}><input type="radio" name="cf-v" value={k} checked={v === k} onChange={() => setV(k)} />{t}</label>
            ))}
            {code && <span className="hint err"><Icon id="i-alert" />{VALUE_ERR[code] ?? "Tidak valid."}</span>}
          </fieldset>
        ) : (
          <div className="a-field">
            <label htmlFor="cf-v">Nilai baru <span className="req">*</span></label>
            <div className={"a-in" + (code ? " err" : "")}>
              <input id="cf-v" autoFocus inputMode={s.type === "integer" ? "numeric" : undefined} value={v}
                maxLength={s.max_length} onChange={(e) => setV(e.target.value)} aria-invalid={!!code} />
            </div>
            {code ? <span className="hint err"><Icon id="i-alert" />{VALUE_ERR[code] ?? "Tidak valid."}</span>
              : hint && <span className="hint">{hint}</span>}
          </div>
        )}
        {error && !fields.value && <div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{error}</span></div>}
        <p className="a-xs cf-audit"><Icon id="i-shield" />Perubahan langsung berlaku dan tercatat di audit log beserta nilai sebelumnya.</p>
      </form>
    </Frame>
  );
}

export function KonfigurasiScreen({ canEdit }: { canEdit: boolean }) {
  const fail = useAuthFail();
  const [toastEl, toast] = useToast();
  const [items, setItems] = useState<Setting[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [only, setOnly] = useState<"ALL" | "EMPTY">("ALL");
  const [q, setQ] = useState("");
  const [edit, setEdit] = useState<Setting | null>(null);

  const load = useCallback(() => {
    request<{ data: Setting[] }>("GET", "/api/bff/settings")
      .then((r) => { setItems(r.data); setError(null); })
      .catch((e) => { if (!fail(e)) setError(errText(e)); });
  }, [fail]);
  useEffect(load, [load]);

  const empty = useMemo(() => items?.filter((s) => s.required && !s.is_set) ?? [], [items]);
  const shown = useMemo(() => {
    const t = q.trim().toLowerCase();
    return (items ?? []).filter((s) => (only === "ALL" || (s.required && !s.is_set))
      && (!t || label(s).toLowerCase().includes(t) || s.key.includes(t)));
  }, [items, only, q]);
  const groups = useMemo(() => {
    const known = new Set(GROUPS.map(([g]) => g));
    const out = GROUPS.map(([g, l]) => [l, shown.filter((s) => groupOf(s.key) === g)] as const);
    const rest = shown.filter((s) => !known.has(groupOf(s.key)));
    return [...out, ["Lainnya", rest] as const].filter(([, l]) => l.length > 0);
  }, [shown]);

  return (
    <div className="cf">
      {toastEl}
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Konfigurasi sistem</h1>
          <p className="a-sm">Nilai bisnis yang dipakai sistem. Tidak ada nilai bawaan: setiap angka diisi dan disetujui tim Egafood.</p>
        </div>
      </div>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{error}</span>
        <button type="button" className="o-link" onClick={load}><Icon id="i-refresh" />Coba lagi</button></div>}
      {!items ? (!error && <SkeletonCard label="Memuat pengaturan…" />) : (
        <>
          {empty.length > 0 && (
            <div className="a-note warn cf-warn"><Icon id="i-alert" />
              <span className="tx"><b>{empty.length} pengaturan wajib belum diisi.</b> Fitur yang memakainya menolak berjalan sampai nilainya diisi.</span>
              {only === "ALL" && <button type="button" className="o-link" onClick={() => setOnly("EMPTY")}>Tampilkan</button>}
            </div>
          )}
          <div className="a-filters cf-bar">
            <div className="a-tabs cf-tabs" role="tablist" aria-label="Saring pengaturan">
              <button type="button" role="tab" aria-selected={only === "ALL"} onClick={() => setOnly("ALL")}>Semua<span className="n">{num.format(items.length)}</span></button>
              <button type="button" role="tab" aria-selected={only === "EMPTY"} onClick={() => setOnly("EMPTY")}>Wajib, belum diisi<span className="n">{num.format(empty.length)}</span></button>
            </div>
            <span className="a-sp" />
            <label className="a-in cf-search"><Icon id="i-search" />
              <input type="search" placeholder="Cari pengaturan" aria-label="Cari pengaturan" value={q} onChange={(e) => setQ(e.target.value)} /></label>
          </div>
          {groups.length === 0 ? (
            <div className="a-card"><div className="a-empty"><Icon id="i-check-circle" /><h3>{only === "EMPTY" ? "Semua pengaturan wajib sudah diisi" : "Tidak ada pengaturan yang cocok"}</h3></div></div>
          ) : groups.map(([title, list]) => (
            <section key={title} className="a-card cf-card" aria-label={title}>
              <h2 className="a-h3">{title}</h2>
              <table className="a-tbl cf-tbl">
                <thead><tr><th>Pengaturan</th><th className="n">Nilai</th><th>Terakhir diubah</th>{canEdit && <th aria-label="Aksi" />}</tr></thead>
                <tbody>{list.map((s) => (
                  <tr key={s.key}>
                    <td>
                      <b className="cf-l">{label(s)}</b>
                      <span className="cf-k"><span className="a-mono">{s.key}</span>{!s.required && <span className="cf-opt">Opsional</span>}</span>
                    </td>
                    <td className="n cf-v">{!s.is_set && s.required
                      ? <span className="a-st wait"><Icon id="i-alert" />Belum diisi</span> : show(s)}</td>
                    <td className="cf-at">{s.updated_at ? <>{fdt(s.updated_at)}<small>{s.updated_by?.name ?? "Sistem"}</small></> : <span className="mu">—</span>}</td>
                    {canEdit && <td className="cf-act"><button type="button" className="a-btn sec sm" onClick={() => setEdit(s)}>{s.is_set ? "Ubah" : "Isi"}</button></td>}
                  </tr>
                ))}</tbody>
              </table>
            </section>
          ))}
          {!canEdit && <p className="a-xs cf-ro">Anda hanya bisa melihat. Mengubah pengaturan butuh izin Ubah konfigurasi.</p>}
        </>
      )}
      {edit && (
        <EditDialog s={edit} onClose={() => setEdit(null)} onSaved={(x) => {
          setItems((l) => l?.map((s) => (s.key === x.key ? x : s)) ?? l);
          setEdit(null);
          toast({ text: `${label(x)} disimpan.` });
        }} />
      )}
    </div>
  );
}
