"use client";

// V4-5 Info & Promosi (dokumen 48 §10). Data: GET /admin/promotions. BANNER tampil di karusel Beranda (wajib
// bergambar sebelum aktif), INFO di deretan kartu info. Member hanya melihat item Aktif dalam periode tayang.
import { useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { SkeletonRows } from "@/components/ui";
import { request } from "@/lib/client/api";
import { fdty, Frame, Hint, useAuthFail, useSubmit, useToast, type Toast } from "../accurate/common";
import { fromLocal, toLocal } from "../reward/katalog/common";
import { ErrorCard, Empty, useFetch } from "../_lengkap/shared";

type Kind = "BANNER" | "INFO";
type Status = "DRAFT" | "ACTIVE" | "INACTIVE";
type Promo = {
  id: string; kind: Kind; title: string; body: string | null; has_image: boolean; start_at: string | null;
  end_at: string | null; sort_order: number; status: Status; live: boolean; updated_at: string;
};

const BASE = "/api/bff/promotions";
const MAX_IMAGE = 5 << 20;
const TABS: [Kind, string, string][] = [
  ["BANNER", "Banner", "Gambar lebar di karusel Beranda. Wajib bergambar sebelum diaktifkan."],
  ["INFO", "Info", "Kartu info bergambar yang bisa digeser, dengan tautan Lihat semua."],
];
const STATUS_OPT: [Status, string][] = [["DRAFT", "Draf"], ["ACTIVE", "Aktif"], ["INACTIVE", "Nonaktif"]];
const imgSrc = (p: Pick<Promo, "id" | "updated_at">) => `/api/promotion-image/${p.id}?v=${encodeURIComponent(p.updated_at)}`;

/** Status tampil: Tayang, Terjadwal, Berakhir, Draf, atau Nonaktif. */
function showState(p: Promo): [cls: string, label: string] {
  if (p.status === "DRAFT") return ["wait", "Draf"];
  if (p.status === "INACTIVE") return ["neu", "Nonaktif"];
  if (p.live) return ["ok", "Tayang"];
  if (p.start_at && Date.parse(p.start_at) > Date.now()) return ["info", "Terjadwal"];
  return ["neu", "Berakhir"];
}

function period(p: Promo) {
  if (!p.start_at && !p.end_at) return "Tanpa batas";
  return `${p.start_at ? fdty(p.start_at) : "Sekarang"} – ${p.end_at ? fdty(p.end_at) : "tanpa batas"}`;
}

const errText = (e: unknown) => {
  const c = (e as { code?: string })?.code;
  if (c === "FORBIDDEN") return "Anda tidak punya izin untuk aksi ini.";
  if (c === "STATE_CONFLICT") return "Banner yang aktif wajib bergambar. Nonaktifkan dulu sebelum menghapus gambar.";
  return "Gagal menyimpan. Coba lagi.";
};

export function PromosiScreen({ canEdit }: { canEdit: boolean }) {
  const fail = useAuthFail();
  const [toast, setToast] = useToast();
  const [tab, setTab] = useState<Kind>("BANNER");
  const [reload, setReload] = useState(0);
  const [edit, setEdit] = useState<Promo | "new" | null>(null);
  const { data, error } = useFetch<{ data: Promo[] }>(`${BASE}?kind=${tab}`, reload);
  const rows = data?.data ?? [];
  const label = TABS.find((t) => t[0] === tab)!;

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Info & Promosi</h1>
          <p className="a-sm">Konten di Beranda aplikasi member. Member hanya melihat item berstatus Aktif dalam periode tayang.</p>
        </div>
        {canEdit && (
          <div className="a-acts">
            <button type="button" className="a-btn pri" onClick={() => setEdit("new")}><Icon id="i-plus" />Tambah {label[1].toLowerCase()}</button>
          </div>
        )}
      </div>

      <div className="a-tabs lk-tabs" role="tablist" aria-label="Jenis konten">
        {TABS.map(([k, l]) => (
          <button key={k} type="button" role="tab" aria-selected={tab === k} onClick={() => setTab(k)}>{l}</button>
        ))}
      </div>
      <p className="a-sm mb12">{label[2]}</p>

      {error ? <ErrorCard title="Info & Promosi tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
        <div className="a-card lk-card">
          <div className="a-tbl-wrap">
            <table className="a-tbl lk-tbl">
              <thead>
                <tr>
                  <th style={{ width: tab === "BANNER" ? 136 : 76 }}>Gambar</th><th>Judul</th><th style={{ width: 300 }}>Periode tayang</th>
                  <th style={{ width: 120 }}>Status</th><th className="n" style={{ width: 80 }}>Urutan</th>
                  {canEdit && <th style={{ width: 90 }}><span className="sr-only">Aksi</span></th>}
                </tr>
              </thead>
              <tbody>
                {!data && <SkeletonRows cols={canEdit ? 6 : 5} label="Memuat Info & Promosi…" />}
                {rows.map((p) => {
                  const [cls, st] = showState(p);
                  return (
                    <tr key={p.id}>
                      <td><Thumb p={p} /></td>
                      <td>
                        <b>{p.title}</b>
                        {p.body && <span className="sub" style={{ display: "-webkit-box", WebkitLineClamp: 2, WebkitBoxOrient: "vertical", overflow: "hidden" }}>{p.body}</span>}
                      </td>
                      <td className="nw">{period(p)}</td>
                      <td><span className={`a-st ${cls}`}>{st}</span></td>
                      <td className="n">{p.sort_order}</td>
                      {canEdit && <td><button type="button" className="a-btn sec sm" onClick={() => setEdit(p)}>Ubah</button></td>}
                    </tr>
                  );
                })}
              </tbody>
            </table>
            {data && rows.length === 0 && (
              <Empty icon="i-doc" title={`Belum ada ${label[1].toLowerCase()}`}
                text={canEdit ? `Tambah ${label[1].toLowerCase()} agar tampil di Beranda aplikasi member.` : undefined} />
            )}
          </div>
        </div>
      )}
      {edit && (
        <PromoDialog kind={tab} item={edit === "new" ? null : edit} onAuth={fail} setToast={setToast}
          onClose={() => { setEdit(null); setReload((n) => n + 1); }}
          onSaved={(p, created) => {
            setReload((n) => n + 1);
            setToast({ text: created ? `${p.title} dibuat sebagai ${STATUS_OPT.find((s) => s[0] === p.status)![1].toLowerCase()}.` : "Perubahan disimpan." });
            if (created && p.kind === "BANNER") setEdit(p); // lanjut unggah gambar
            else setEdit(null);
          }} />
      )}
      {toast}
    </div>
  );
}

function Thumb({ p }: { p: Promo }) {
  const w = p.kind === "BANNER" ? 112 : 52;
  const h = p.kind === "BANNER" ? 48 : 52;
  return (
    <span className="a-thumb" style={{ width: w, height: h, overflow: "hidden" }}>
      {p.has_image ? <img src={imgSrc(p)} alt="" loading="lazy" style={{ width: "100%", height: "100%", objectFit: "cover" }} /> : <Icon id="i-doc" />}
    </span>
  );
}

type Form = { title: string; body: string; start_at: string; end_at: string; sort_order: string; status: Status };

function PromoDialog({ kind, item, onAuth, setToast, onClose, onSaved }: {
  kind: Kind; item: Promo | null; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void;
  onClose: () => void; onSaved: (p: Promo, created: boolean) => void;
}) {
  const [cur, setCur] = useState<Promo | null>(item);
  const k = cur?.kind ?? kind;
  const [f, setF] = useState<Form>({
    title: item?.title ?? "", body: item?.body ?? "", start_at: toLocal(item?.start_at ?? null), end_at: toLocal(item?.end_at ?? null),
    sort_order: String(item?.sort_order ?? 0), status: item?.status ?? "DRAFT",
  });
  const set = <K extends keyof Form>(key: K) => (v: Form[K]) => setF((x) => ({ ...x, [key]: v }));
  const { send, sending, error, fields } = useSubmit(cur ? `${BASE}/${cur.id}` : BASE, onAuth, cur ? "PATCH" : "POST", errText);
  const needImage = k === "BANNER" && f.status === "ACTIVE" && !cur?.has_image;
  const titleErr = fields.title ?? (f.title.trim() === "" && sending ? "REQUIRED" : undefined);

  async function save() {
    const sort = Number(f.sort_order);
    const body = {
      ...(cur ? {} : { kind: k }), title: f.title.trim(), body: f.body.trim() || null,
      start_at: fromLocal(f.start_at), end_at: fromLocal(f.end_at), sort_order: Number.isInteger(sort) ? sort : -1, status: f.status,
    };
    const r = await send<Promo>(body);
    if (r.ok) onSaved(r.data, !cur);
  }

  const field = (key: keyof Form, label: string, o: { req?: boolean; type?: string; hint?: string; area?: boolean; max?: number } = {}) => (
    <div className="a-field">
      <label htmlFor={`pr-${key}`}>{label}{o.req && <> <span className="req">*</span></>}</label>
      <div className={"a-in" + (o.area ? " area" : "") + (fields[key] ? " err" : "")} style={o.area ? { minHeight: 88 } : undefined}>
        {o.area
          ? <textarea id={`pr-${key}`} value={f[key]} maxLength={o.max} onChange={(e) => set(key)(e.target.value as never)} />
          : <input id={`pr-${key}`} type={o.type ?? "text"} value={f[key]} maxLength={o.max} onChange={(e) => set(key)(e.target.value as never)} />}
      </div>
      <Hint code={key === "title" ? titleErr : fields[key] === "LENGTH" ? "TOO_LONG" : fields[key]} text={o.hint} />
    </div>
  );

  return (
    <Frame title={cur ? `Ubah ${k === "BANNER" ? "banner" : "info"}` : `Tambah ${k === "BANNER" ? "banner" : "info"}`} width={600} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>{cur && !item ? "Selesai" : "Batal"}</button>
        <button type="button" className="a-btn pri" onClick={save} disabled={sending || needImage}>
          {sending ? "Menyimpan…" : cur ? "Simpan perubahan" : k === "BANNER" ? "Simpan lalu unggah gambar" : "Simpan"}
        </button>
      </>}>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
      {cur && <ImageField p={cur} onAuth={onAuth} setToast={setToast} onChanged={setCur} />}
      {field("title", "Judul", { req: true, max: 120 })}
      {field("body", "Isi", { area: true, max: 2000, hint: "Opsional · tampil di layar detail aplikasi" })}
      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 12 }}>
        {field("start_at", "Mulai tayang", { type: "datetime-local", hint: "Kosong = langsung saat aktif" })}
        {field("end_at", "Berakhir", { type: "datetime-local", hint: "Kosong = tanpa batas" })}
      </div>
      {field("sort_order", "Urutan", { type: "number", hint: "Angka kecil tampil lebih dulu (0–10000)" })}
      <div className="a-field">
        <label id="pr-st">Status</label>
        <div className="v-rad" role="radiogroup" aria-labelledby="pr-st" style={{ flexDirection: "row" }}>
          {STATUS_OPT.map(([v, l]) => (
            <label key={v} className={f.status === v ? "on" : ""} style={{ flex: 1 }}>
              <input type="radio" name="pr-st" checked={f.status === v} onChange={() => set("status")(v)} /><span className="r" />{l}
            </label>
          ))}
        </div>
        <Hint code={fields.status === "IMAGE_REQUIRED" ? undefined : fields.status}
          text={needImage ? (cur ? "Unggah gambar dulu sebelum banner diaktifkan." : "Banner baru disimpan dulu, lalu unggah gambar sebelum diaktifkan.") : undefined} />
      </div>
    </Frame>
  );
}

function ImageField({ p, onAuth, setToast, onChanged }: {
  p: Promo; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void; onChanged: (p: Promo) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [code, setCode] = useState<string | undefined>();
  const banner = p.kind === "BANNER";

  async function upload(file: File) {
    setCode(undefined);
    if (file.size > MAX_IMAGE) { setCode("TOO_LARGE"); return; }
    setBusy(true);
    try {
      const csrf = document.cookie.match(/(?:^|;\s*)eg_csrf=([^;]+)/)?.[1] ?? "";
      const res = await fetch(`/api/promotion-image/${p.id}`, {
        method: "PUT", body: file, credentials: "same-origin",
        headers: { "content-type": file.type || "application/octet-stream", "x-csrf-token": decodeURIComponent(csrf) },
      });
      const json = await res.json().catch(() => null);
      if (!res.ok) {
        const e = json?.error ?? {};
        throw { status: res.status, code: e.code ?? "INTERNAL_ERROR", fields: e.details?.fields };
      }
      onChanged(json.data);
      setToast({ text: p.has_image ? "Gambar diganti." : "Gambar ditambahkan." });
    } catch (e) {
      if (onAuth(e)) return;
      const c = (e as { fields?: Record<string, string> })?.fields?.body;
      if (c) setCode(c);
      else setToast({ text: errText(e), err: true });
    } finally {
      setBusy(false);
      if (input.current) input.current.value = "";
    }
  }
  async function remove() {
    setBusy(true);
    try {
      const r = await request<{ data: Promo }>("DELETE", `${BASE}/${p.id}/image`);
      onChanged(r.data);
      setToast({ text: "Gambar dihapus." });
    } catch (e) {
      if (!onAuth(e)) setToast({ text: errText(e), err: true });
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="a-field">
      <label>Gambar{banner && <> <span className="req">*</span></>}</label>
      <div style={{ aspectRatio: banner ? "16 / 7" : "4 / 3", maxWidth: banner ? undefined : 240, borderRadius: 12, overflow: "hidden",
        background: "var(--bg)", display: "grid", placeItems: "center", boxShadow: "inset 0 0 0 1px var(--line)" }}>
        {p.has_image
          ? <img src={imgSrc(p)} alt={`Gambar ${p.title}`} style={{ width: "100%", height: "100%", objectFit: "cover" }} />
          : <span className="ctr mu"><Icon id="i-doc" /><span className="a-sm" style={{ display: "block", marginTop: 6 }}>Belum ada gambar</span></span>}
      </div>
      <Hint code={code} text={banner ? "JPG, PNG, atau WebP sampai 5 MB. Rasio sekitar 16:7, tampil selebar layar." : "JPG, PNG, atau WebP sampai 5 MB. Rasio sekitar 4:3."} />
      <div className="a-acts mt8">
        <input ref={input} type="file" accept="image/jpeg,image/png,image/webp" hidden onChange={(e) => e.target.files?.[0] && upload(e.target.files[0])} />
        <button type="button" className="a-btn sec sm" disabled={busy} onClick={() => input.current?.click()}>
          {busy ? "Mengunggah…" : p.has_image ? "Ganti gambar" : "Unggah gambar"}
        </button>
        {p.has_image && <button type="button" className="a-btn gho sm" disabled={busy} onClick={remove}>Hapus gambar</button>}
      </div>
    </div>
  );
}
