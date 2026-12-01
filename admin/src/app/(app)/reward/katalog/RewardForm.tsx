"use client";

// A-23 Form reward (dokumen 39). rewards:edit mengubah semuanya; rewards:edit_content hanya nama, deskripsi, syarat,
// dan gambar (field lain terkunci, backend menolak dengan 403). Stok diubah lewat "Ubah stok" (reward_stock:edit)
// dan tercatat sebagai pergerakan stok. Perubahan memakai updated_at: bila reward diubah admin lain, simpan ditolak
// (409) dan admin diminta memuat ulang.
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { isApiError, request } from "@/lib/client/api";
import { Card, EmptyCard, fdty, Frame, type Toast, useAuthFail, useToast } from "../../accurate/common";
import { CATEGORY, fpts, fsigned } from "../../transaksi/common";
import {
  CAT_BASE, type Category, fromLocal, Hint, imgSrc, MEMBER_CATEGORIES, type MemberCategory, MOVE, type RewardDetail,
  type RewardStatus, RW_BASE, rwErr, STATUS, Thumb, toLocal,
} from "./common";

type Form = {
  name: string; category_id: string; description: string; terms: string; required_points: string; initial_stock: string;
  start_at: string; end_at: string; target_categories: MemberCategory[]; status: RewardStatus;
};

const EMPTY: Form = {
  name: "", category_id: "", description: "", terms: "", required_points: "", initial_stock: "", start_at: "", end_at: "",
  target_categories: [], status: "DRAFT",
};
const CONTENT: (keyof Form)[] = ["name", "description", "terms"];
const MAX_IMAGE = 5 << 20;

const toForm = (d: RewardDetail): Form => ({
  name: d.name, category_id: d.category?.id ?? "", description: d.description ?? "", terms: d.terms ?? "",
  required_points: String(d.required_points), initial_stock: "", start_at: toLocal(d.start_at), end_at: toLocal(d.end_at),
  target_categories: [...d.target_categories].sort(), status: d.status,
});

const intOrNaN = (s: string) => (/^-?\d+$/.test(s.trim()) ? Number(s.trim()) : NaN);

export function RewardForm({ id, canEdit, canContent, canStock }: { id: string | null; canEdit: boolean; canContent: boolean; canStock: boolean }) {
  const fail = useAuthFail();
  const router = useRouter();
  const [toastEl, setToast] = useToast();
  const [d, setD] = useState<RewardDetail | null>(null);
  const [loadErr, setLoadErr] = useState<string | null>(null);
  const [cats, setCats] = useState<Category[]>([]);
  const [f, setF] = useState<Form>(EMPTY);
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState<string | null>(null);
  const [conflict, setConflict] = useState(false);
  const [saving, setSaving] = useState(false);
  const [dialog, setDialog] = useState<"stock" | "delete" | null>(null);

  const load = useCallback(() => {
    if (!id) return;
    setLoadErr(null);
    request<{ data: RewardDetail }>("GET", `${RW_BASE}/${id}`)
      .then((r) => { setD(r.data); setF(toForm(r.data)); setConflict(false); setErr(null); setFe({}); })
      .catch((e) => { if (!fail(e)) setLoadErr(rwErr(e)); });
  }, [id, fail]);
  useEffect(load, [load]);
  useEffect(() => {
    request<{ data: Category[] }>("GET", CAT_BASE).then((r) => setCats(r.data)).catch((e) => fail(e));
  }, [fail]);

  const base = useMemo(() => (d ? toForm(d) : EMPTY), [d]);
  const dirty = JSON.stringify(f) !== JSON.stringify(base);
  const lockAll = !(canEdit || canContent);
  const ro = (k: keyof Form) => lockAll || (!canEdit && !CONTENT.includes(k));
  const set = <K extends keyof Form>(k: K) => (v: Form[K]) => setF((x) => ({ ...x, [k]: v }));

  async function save() {
    setSaving(true);
    setErr(null);
    setFe({});
    const body: Record<string, unknown> = {
      name: f.name.trim(), category_id: f.category_id || null, description: f.description.trim() || null,
      terms: f.terms.trim() || null, required_points: intOrNaN(f.required_points), start_at: fromLocal(f.start_at),
      end_at: fromLocal(f.end_at), target_categories: f.target_categories, status: f.status,
    };
    if (d) body.updated_at = d.updated_at;
    else body.initial_stock = intOrNaN(f.initial_stock);
    // Angka yang tidak valid ditandai di sini; backend tetap memeriksa semuanya.
    const local: Record<string, string> = {};
    if (f.name.trim().length < 2) local.name = f.name.trim() ? "LENGTH" : "REQUIRED";
    if (Number.isNaN(body.required_points)) local.required_points = f.required_points.trim() ? "INVALID" : "REQUIRED";
    if (!d && Number.isNaN(body.initial_stock)) local.initial_stock = f.initial_stock.trim() ? "INVALID" : "REQUIRED";
    if (Object.keys(local).length) {
      setFe(local);
      setErr("Periksa kembali isian yang ditandai.");
      setSaving(false);
      return;
    }
    try {
      const r = await request<{ data: RewardDetail }>(d ? "PATCH" : "POST", d ? `${RW_BASE}/${d.id}` : RW_BASE, body);
      if (!d) {
        router.replace(`/reward/katalog/${r.data.id}?baru=1`);
        return;
      }
      setD(r.data);
      setF(toForm(r.data));
      setToast({ text: "Reward disimpan." });
    } catch (e) {
      if (fail(e)) return;
      if (isApiError(e) && e.code === "STATE_CONFLICT" && e.reason === "MODIFIED") setConflict(true);
      else {
        if (isApiError(e) && e.fields) setFe(e.fields);
        setErr(rwErr(e));
      }
    } finally {
      setSaving(false);
    }
  }

  useEffect(() => {
    if (id && typeof window !== "undefined" && new URLSearchParams(window.location.search).get("baru") === "1") {
      setToast({ text: "Reward dibuat. Tambahkan gambar bila perlu." });
      window.history.replaceState(null, "", `/reward/katalog/${id}`);
    }
  }, [id, setToast]);

  if (id && loadErr) {
    return (
      <div className="m-page">
        <Head title="Reward" />
        <EmptyCard icon="i-alert" title="Reward tidak bisa dimuat" text={loadErr}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={load}>Coba lagi</button></div>
        </EmptyCard>
      </div>
    );
  }
  if (id && !d) return <div className="m-page"><Head title="Reward" /><p className="a-sm">Memuat reward…</p></div>;

  const catOpts = cats.filter((c) => c.active || c.id === d?.category?.id);
  const text = (k: keyof Form, label: string, o: { req?: boolean; hint?: string; type?: string; max?: number; area?: boolean; min?: string } = {}) => (
    <div className="a-field">
      <label htmlFor={`rw-${k}`}>{label}{o.req && <> <span className="req">*</span></>}</label>
      <div className={"a-in" + (o.area ? " area" : "") + (fe[k] ? " err" : "")}>
        {o.area ? (
          <textarea id={`rw-${k}`} rows={4} value={f[k] as string} maxLength={o.max} disabled={ro(k)} onChange={(e) => set(k)(e.target.value as never)} />
        ) : (
          <input id={`rw-${k}`} type={o.type ?? "text"} value={f[k] as string} maxLength={o.max} min={o.min} disabled={ro(k)}
            inputMode={o.type === "number" ? "numeric" : undefined} onChange={(e) => set(k)(e.target.value as never)} />
        )}
      </div>
      <Hint code={fe[k]} text={o.hint} />
    </div>
  );

  const acts = !lockAll && (
    <>
      <Link className="a-btn gho" href="/reward/katalog">{dirty ? "Batal" : "Kembali"}</Link>
      <button type="button" className="a-btn pri" disabled={saving || (!!d && !dirty) || conflict} onClick={save}>
        {saving ? "Menyimpan…" : d ? "Simpan perubahan" : "Buat reward"}
      </button>
    </>
  );

  return (
    <div className="m-page">
      <Head title={d ? d.name : "Reward baru"} chip={d && <span className={`a-st ${STATUS[d.status][0]}`}><Icon id={STATUS[d.status][1]} />{STATUS[d.status][2]}</span>}
        acts={acts || <Link className="a-btn sec" href="/reward/katalog">Kembali</Link>} />
      {conflict && (
        <div className="a-note warn" role="alert" style={{ marginBottom: 12 }}>
          <Icon id="i-alert" />
          <span><b>Reward sudah diubah admin lain.</b> Perubahan Anda belum disimpan. Muat ulang untuk melihat versi terbaru, lalu ulangi perubahan.</span>
          <span className="a-sp" />
          <button type="button" className="a-btn sec sm" onClick={load}>Muat ulang</button>
        </div>
      )}
      {err && <div className="a-note err" role="alert" style={{ marginBottom: 12 }}><Icon id="i-alert" /><span>{err}</span></div>}
      {!canEdit && canContent && (
        <div className="a-note info" style={{ marginBottom: 12 }}><Icon id="i-info" /><span>Role Anda bisa mengubah nama, deskripsi, syarat, dan gambar. Field lain hanya bisa dilihat.</span></div>
      )}
      <div className="c-grid">
        <div className="c-col">
          <Card title="Informasi reward">
            <div style={{ display: "grid", gap: 14 }}>
            {text("name", "Nama reward", { req: true, max: 120, hint: "2–120 karakter" })}
            <div className="a-field">
              <label htmlFor="rw-category_id">Kategori</label>
              <div className={"a-in" + (fe.category_id ? " err" : "")}>
                <select id="rw-category_id" value={f.category_id} disabled={ro("category_id")} onChange={(e) => set("category_id")(e.target.value)}>
                  <option value="">Tanpa kategori</option>
                  {catOpts.map((c) => <option key={c.id} value={c.id}>{c.name}{c.active ? "" : " (nonaktif)"}</option>)}
                </select>
              </div>
              <Hint code={fe.category_id} text={d?.category && !d.category.active ? "Kategori ini nonaktif, jadi reward tidak tampil di aplikasi." : undefined} />
            </div>
            {text("description", "Deskripsi", { area: true, max: 2000, hint: "Opsional, sampai 2.000 karakter" })}
            {text("terms", "Syarat dan ketentuan", { area: true, max: 2000, hint: "Opsional, sampai 2.000 karakter" })}
            </div>
          </Card>
          <Card title="Penukaran">
            <div className="p-pin">
              {text("required_points", "Poin dibutuhkan", { req: true, type: "number", min: "1" })}
              {!d && text("initial_stock", "Stok awal", { req: true, type: "number", min: "0", hint: "Dicatat sebagai pergerakan stok awal" })}
              {text("start_at", "Mulai tampil", { type: "datetime-local", hint: "Kosong = langsung saat aktif" })}
              {text("end_at", "Berakhir", { type: "datetime-local", hint: "Kosong = tanpa batas" })}
            </div>
            {d && d.in_progress_count > 0 && (
              <p className="a-sm" style={{ color: "var(--text-2)", marginBottom: 0 }}>
                Mengubah poin tidak memengaruhi {fpts(d.in_progress_count)} penukaran yang sedang berjalan.
              </p>
            )}
            <div className="a-field" style={{ marginTop: 12 }}>
              <label id="rw-tg">Untuk kategori member</label>
              <div role="group" aria-labelledby="rw-tg" style={{ display: "flex", gap: 16, flexWrap: "wrap", marginTop: 6 }}>
                {MEMBER_CATEGORIES.map((c) => {
                  const on = f.target_categories.includes(c);
                  return (
                    <label key={c} style={{ display: "inline-flex", gap: 6, alignItems: "center" }}>
                      <input type="checkbox" className="p-cbx" checked={on} disabled={ro("target_categories")}
                        onChange={() => set("target_categories")((on ? f.target_categories.filter((x) => x !== c) : [...f.target_categories, c]).sort())} />
                      {CATEGORY[c] ?? c}
                    </label>
                  );
                })}
              </div>
              <Hint code={fe.target_categories} text="Tidak ada yang dipilih = semua kategori member" />
            </div>
          </Card>
          <Card title="Status">
            <div className="v-rad" role="radiogroup" aria-label="Status reward" style={{ flexDirection: "row", gap: 8 }}>
              {(["DRAFT", "ACTIVE", "INACTIVE"] as RewardStatus[]).map((s) => (
                <label key={s} className={f.status === s ? "on" : ""} style={{ flex: 1 }}>
                  <input type="radio" name="rw-status" checked={f.status === s} disabled={ro("status")} onChange={() => set("status")(s)} />
                  <span className="r" />
                  <span>{STATUS[s][2]}<small>{s === "DRAFT" ? "Belum tampil di aplikasi" : s === "ACTIVE" ? "Tampil dan bisa ditukar" : "Disembunyikan dari aplikasi"}</small></span>
                </label>
              ))}
            </div>
            <Hint code={fe.status} />
          </Card>
        </div>
        <div className="c-col">
          {d ? <ImageCard d={d} canChange={canEdit || canContent} onAuth={fail} setToast={setToast} onChanged={setD} />
            : <Card title="Gambar"><p className="a-sm" style={{ margin: 0, color: "var(--text-2)" }}>Gambar bisa ditambahkan setelah reward dibuat.</p></Card>}
          {d && (
            <Card title="Stok" extra={canStock && <button type="button" className="a-btn sec sm" onClick={() => setDialog("stock")}>Ubah stok</button>}>
              <dl className="a-kv">
                <dt>Stok sekarang</dt>
                <dd><b>{fpts(d.stock)}</b>{d.low_stock && <span className="a-risk" style={{ marginLeft: 8 }}><Icon id="i-box" />Stok rendah</span>}</dd>
                <dt>Ditukar</dt><dd>{fpts(d.redeemed_count)}</dd>
                <dt>Sedang berjalan</dt><dd>{fpts(d.in_progress_count)}</dd>
              </dl>
              <h3 className="a-h3" style={{ margin: "14px 0 8px", fontSize: 13 }}>Pergerakan terakhir</h3>
              {d.stock_movements.length === 0 ? (
                <p className="a-sm" style={{ margin: 0, color: "var(--text-2)" }}>Belum ada pergerakan stok.</p>
              ) : (
                <ul className="a-tl">
                  {d.stock_movements.map((m, i) => (
                    <li key={i}>
                      <b>{fsigned(m.change)}</b> · {MOVE[m.reason]}{m.redemption_number && <> <span className="a-mono">{m.redemption_number}</span></>}
                      <small>{fdty(m.at)}{m.admin_name && ` · ${m.admin_name}`} · stok {fpts(m.stock_after)}</small>
                      {m.note && <small style={{ fontWeight: 400 }}>“{m.note}”</small>}
                    </li>
                  ))}
                </ul>
              )}
            </Card>
          )}
          {d && canEdit && (
            <Card title="Hapus reward">
              {d.can_delete ? (
                <>
                  <p className="a-sm" style={{ marginTop: 0 }}>Reward ini belum pernah ditukar, jadi bisa dihapus.</p>
                  <button type="button" className="a-btn dan sm" onClick={() => setDialog("delete")}>Hapus reward</button>
                </>
              ) : (
                <p className="a-sm" style={{ margin: 0, color: "var(--text-2)" }}>Reward yang sudah pernah ditukar tidak bisa dihapus. Ubah statusnya menjadi Nonaktif untuk menyembunyikannya.</p>
              )}
            </Card>
          )}
        </div>
      </div>
      {dialog === "stock" && d && <StockDialog d={d} onAuth={fail} onClose={() => setDialog(null)}
        onDone={(x) => { setD(x); setDialog(null); setToast({ text: "Stok diubah." }); }} />}
      {dialog === "delete" && d && <DeleteDialog d={d} onAuth={fail} onClose={() => setDialog(null)} onDone={() => router.replace("/reward/katalog")} />}
      {toastEl}
    </div>
  );
}

function Head({ title, chip, acts }: { title: string; chip?: React.ReactNode; acts?: React.ReactNode }) {
  return (
    <div className="a-pagehd">
      <div className="t">
        <p className="a-sm" style={{ margin: 0 }}><Link href="/reward/katalog">Katalog reward</Link></p>
        <h1 className="a-h1" style={{ display: "flex", gap: 10, alignItems: "center" }}>{title}{chip}</h1>
      </div>
      {acts && <div className="a-acts">{acts}</div>}
    </div>
  );
}

// ---------- gambar ----------

function ImageCard({ d, canChange, onAuth, setToast, onChanged }: {
  d: RewardDetail; canChange: boolean; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void; onChanged: (d: RewardDetail) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [code, setCode] = useState<string | undefined>();

  async function upload(file: File) {
    setCode(undefined);
    if (file.size > MAX_IMAGE) { setCode("TOO_LARGE"); return; }
    setBusy(true);
    try {
      const csrf = document.cookie.match(/(?:^|;\s*)eg_csrf=([^;]+)/)?.[1] ?? "";
      const res = await fetch(`/api/reward-image/${d.id}`, {
        method: "PUT", body: file, credentials: "same-origin",
        headers: { "content-type": file.type || "application/octet-stream", "x-csrf-token": decodeURIComponent(csrf) },
      });
      const json = await res.json().catch(() => null);
      if (!res.ok) {
        const e = json?.error ?? {};
        throw { status: res.status, code: e.code ?? "INTERNAL_ERROR", fields: e.details?.fields, details: e.details };
      }
      onChanged(json.data);
      setToast({ text: d.has_image ? "Gambar diganti." : "Gambar ditambahkan." });
    } catch (e) {
      if (onAuth(e)) return;
      const c = (e as { fields?: Record<string, string> })?.fields?.body;
      if (c) setCode(c);
      else setToast({ text: rwErr(e), err: true });
    } finally {
      setBusy(false);
      if (input.current) input.current.value = "";
    }
  }
  async function remove() {
    setBusy(true);
    try {
      const r = await request<{ data: RewardDetail }>("DELETE", `${RW_BASE}/${d.id}/image`);
      onChanged(r.data);
      setToast({ text: "Gambar dihapus." });
    } catch (e) {
      if (!onAuth(e)) setToast({ text: rwErr(e), err: true });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card title="Gambar">
      <div style={{ aspectRatio: "1 / 1", borderRadius: 8, overflow: "hidden", background: "var(--bg)", display: "grid", placeItems: "center" }}>
        {d.has_image
          ? <img src={imgSrc(d)} alt={`Gambar ${d.name}`} style={{ width: "100%", height: "100%", objectFit: "cover" }} />
          : <span style={{ textAlign: "center", color: "var(--text-2)" }}><Thumb r={d} size={56} /><span className="a-sm" style={{ display: "block", marginTop: 8 }}>Belum ada gambar</span></span>}
      </div>
      <Hint code={code} text="JPG, PNG, atau WebP sampai 5 MB. Tampil persegi di aplikasi." />
      {canChange && (
        <div className="a-acts" style={{ marginTop: 10 }}>
          <input ref={input} type="file" accept="image/jpeg,image/png,image/webp" hidden onChange={(e) => e.target.files?.[0] && upload(e.target.files[0])} />
          <button type="button" className="a-btn sec sm" disabled={busy} onClick={() => input.current?.click()}>
            {busy ? "Mengunggah…" : d.has_image ? "Ganti gambar" : "Unggah gambar"}
          </button>
          {d.has_image && <button type="button" className="a-btn gho sm" disabled={busy} onClick={remove}>Hapus gambar</button>}
        </div>
      )}
    </Card>
  );
}

// ---------- dialog ----------

function StockDialog({ d, onAuth, onClose, onDone }: {
  d: RewardDetail; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: (d: RewardDetail) => void;
}) {
  const [dir, setDir] = useState<1 | -1>(1);
  const [qty, setQty] = useState("");
  const [note, setNote] = useState("");
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const n = /^\d+$/.test(qty) ? Number(qty) : NaN;
  const after = Number.isNaN(n) ? null : d.stock + dir * n;
  const ok = !Number.isNaN(n) && n > 0 && after! >= 0 && note.trim().length >= 5;

  async function send() {
    setBusy(true);
    setErr(null);
    setFe({});
    try {
      const r = await request<{ data: RewardDetail }>("POST", `${RW_BASE}/${d.id}/stock-adjustments`, { change: dir * n, note: note.trim() });
      onDone(r.data);
    } catch (e) {
      if (onAuth(e)) return;
      if (isApiError(e) && e.fields) setFe(e.fields);
      setErr(rwErr(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Frame title="Ubah stok" onClose={onClose} foot={
      <>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" disabled={!ok || busy} onClick={send}>{busy ? "Menyimpan…" : "Simpan stok"}</button>
      </>
    }>
      {err && <div className="a-note err" role="alert" style={{ marginBottom: 12 }}><Icon id="i-alert" /><span>{err}</span></div>}
      <p className="a-sm" style={{ marginTop: 0 }}>{d.name} · stok sekarang <b>{fpts(d.stock)}</b></p>
      <div className="v-rad" role="radiogroup" aria-label="Arah perubahan" style={{ flexDirection: "row", gap: 8 }}>
        {([[1, "Tambah stok"], [-1, "Kurangi stok"]] as [1 | -1, string][]).map(([v, t]) => (
          <label key={v} className={dir === v ? "on" : ""} style={{ flex: 1 }}>
            <input type="radio" name="st-dir" checked={dir === v} onChange={() => setDir(v)} /><span className="r" /><span>{t}</span>
          </label>
        ))}
      </div>
      <div className="a-field" style={{ marginTop: 12 }}>
        <label htmlFor="st-qty">Jumlah <span className="req">*</span></label>
        <div className={"a-in" + (fe.change ? " err" : "")} style={{ width: 200 }}>
          <input id="st-qty" type="number" inputMode="numeric" min={1} value={qty} onChange={(e) => setQty(e.target.value)} />
        </div>
        <Hint code={fe.change ?? (after != null && after < 0 ? "OUT_OF_RANGE" : undefined)}
          text={after != null && n > 0 ? `Stok menjadi ${fpts(after)}` : undefined} />
      </div>
      <div className="a-field">
        <label htmlFor="st-note">Catatan <span className="req">*</span></label>
        <div className={"a-in area" + (fe.note ? " err" : "")}>
          <textarea id="st-note" rows={3} maxLength={200} value={note} onChange={(e) => setNote(e.target.value)} />
        </div>
        <Hint code={fe.note} text="5–200 karakter, mis. alasan penambahan atau barang rusak" />
      </div>
    </Frame>
  );
}

function DeleteDialog({ d, onAuth, onClose, onDone }: { d: RewardDetail; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void }) {
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  async function send() {
    setBusy(true);
    setErr(null);
    try {
      await request("DELETE", `${RW_BASE}/${d.id}`);
      onDone();
    } catch (e) {
      if (!onAuth(e)) setErr(rwErr(e));
      setBusy(false);
    }
  }
  return (
    <Frame title="Hapus reward?" alert width={480} onClose={onClose} foot={
      <>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn dan" disabled={busy} onClick={send}>{busy ? "Menghapus…" : "Hapus reward"}</button>
      </>
    }>
      {err && <div className="a-note err" role="alert" style={{ marginBottom: 12 }}><Icon id="i-alert" /><span>{err}</span></div>}
      <p style={{ margin: 0 }}><b>{d.name}</b> akan dihapus dari katalog beserta gambarnya. Riwayat pergerakan stok tetap tersimpan di audit.</p>
    </Frame>
  );
}
