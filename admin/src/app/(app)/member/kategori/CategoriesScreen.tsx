"use client";

// Kategori member (dokumen 51 KM-3, Q-2, Q-3). Data: GET /admin/member-categories. Super Admin menambah, mengubah,
// menonaktifkan, dan menghapus lewat POST/PATCH/DELETE (member_categories:manage); semua tercatat di audit log.
// Kode tetap sesudah dibuat. Kategori yang masih dipakai member, aturan poin, atau reward hanya bisa dinonaktifkan.
// Tepat satu kategori menjadi bawaan member baru. Kategori baru memakai aturan poin umum sampai aturan khusus dibuat.
import Link from "next/link";
import { useState } from "react";
import { Icon } from "@/components/Icon";
import { SkeletonRows } from "@/components/ui";
import { isApiError } from "@/lib/client/api";
import { type MemberCategory, reloadCategories } from "@/lib/client/categories";
import { errText, Frame, Hint, useAuthFail, useSubmit, useToast } from "../../accurate/common";
import { ErrorCard, pts, useFetch } from "../../_lengkap/shared";

type Res = { data: MemberCategory[] };

const CAT_ERR: Record<string, string> = {
  REQUIRED: "Wajib diisi.", FORMAT: "Huruf besar, angka, atau garis bawah; diawali huruf; 2–30 karakter.",
  DUPLICATE: "Sudah dipakai kategori lain.", LENGTH: "Panjang tidak sesuai batas.", OUT_OF_RANGE: "Isi 0–999.",
  NOT_ALLOWED: "Kode tidak bisa diubah.", INACTIVE: "Kategori nonaktif tidak bisa menjadi bawaan.",
  DEFAULT_REQUIRED: "Jadikan kategori lain bawaan terlebih dahulu.",
};

function catErr(e: unknown): string {
  if (isApiError(e)) {
    if (e.code === "CATEGORY_IN_USE") return "Kategori masih dipakai member, aturan poin, atau reward. Nonaktifkan saja.";
    if (e.code === "DEFAULT_CATEGORY") return "Kategori bawaan member baru tidak bisa dinonaktifkan atau dihapus. Jadikan kategori lain bawaan dulu.";
  }
  return errText(e);
}

function Err({ code, text }: { code?: string; text?: string }) {
  if (code) return <span className="hint err"><Icon id="i-alert" />{CAT_ERR[code] ?? "Tidak valid."}</span>;
  return <Hint text={text} />;
}

export function CategoriesScreen({ canManage }: { canManage: boolean }) {
  const fail = useAuthFail();
  const [toastEl, setToast] = useToast();
  const [reload, setReload] = useState(0);
  const { data, error, busy } = useFetch<Res>("/api/bff/member-categories", reload);
  const [form, setForm] = useState<MemberCategory | "new" | null>(null);
  const [confirm, setConfirm] = useState<{ c: MemberCategory; kind: "off" | "on" | "default" | "delete" } | null>(null);
  const rows = data?.data ?? [];

  const changed = (text: string) => {
    setToast({ text });
    setForm(null);
    setConfirm(null);
    setReload((n) => n + 1);
    void reloadCategories();
  };

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Kategori member</h1>
          <p className="a-sm">Kategori menentukan aturan poin dan reward yang berlaku untuk member. Kategori tanpa aturan khusus memakai aturan poin umum.</p>
        </div>
        <div className="a-acts">
          <button type="button" className="a-btn gho ico" aria-label="Muat ulang" title="Muat ulang" disabled={busy}
            onClick={() => setReload((n) => n + 1)}><Icon id="i-refresh" /></button>
          {canManage && <button type="button" className="a-btn pri" onClick={() => setForm("new")}><Icon id="i-plus" />Tambah kategori</button>}
        </div>
      </div>

      {error ? <ErrorCard title="Kategori member tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
        <div className="a-card lk-card">
          <div className="a-tbl-wrap">
            <table className="a-tbl lk-tbl">
              <thead>
                <tr>
                  <th>Kategori</th><th style={{ width: 120 }}>Status</th>
                  <th className="n" style={{ width: 100 }}>Member</th><th className="n" style={{ width: 120 }}>Versi aturan</th>
                  <th className="n" style={{ width: 100 }}>Reward</th><th className="n" style={{ width: 80 }}>Urutan</th>
                  {canManage && <th style={{ width: 340 }}><span className="sr-only">Aksi</span></th>}
                </tr>
              </thead>
              <tbody>
                {!data && <SkeletonRows cols={canManage ? 7 : 6} label="Memuat kategori…" />}
                {rows.map((c) => (
                  <tr key={c.code}>
                    <td>
                      <b>{c.name}</b>{c.is_default && <span className="a-st info ml8">Bawaan member baru</span>}
                      <span className="sub"><span className="a-mono">{c.code}</span>{c.description ? ` · ${c.description}` : ""}</span>
                    </td>
                    <td>{c.is_active ? <span className="a-st ok">Aktif</span> : <span className="a-st neu">Nonaktif</span>}</td>
                    <td className="n">
                      {c.member_count > 0 ? <Link href={`/member?category=${encodeURIComponent(c.code)}`}>{pts.format(c.member_count)}</Link> : "0"}
                    </td>
                    <td className="n">{pts.format(c.rule_count)}</td>
                    <td className="n">{pts.format(c.reward_count)}</td>
                    <td className="n">{c.sort_order}</td>
                    {canManage && (
                      <td><div className="km-acts">
                        <button type="button" className="a-btn sec sm" onClick={() => setForm(c)}>Ubah</button>
                        {!c.is_default && c.is_active && (
                          <button type="button" className="a-btn gho sm" onClick={() => setConfirm({ c, kind: "default" })}>Jadikan bawaan</button>
                        )}
                        {!c.is_default && (c.is_active
                          ? <button type="button" className="a-btn gho sm" onClick={() => setConfirm({ c, kind: "off" })}>Nonaktifkan</button>
                          : <button type="button" className="a-btn gho sm" onClick={() => setConfirm({ c, kind: "on" })}>Aktifkan</button>)}
                        {!c.is_default && !c.in_use && (
                          <button type="button" className="a-btn gho sm km-del" onClick={() => setConfirm({ c, kind: "delete" })}>Hapus</button>
                        )}
                      </div></td>
                    )}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
      <p className="a-sm mt12">Kategori yang masih dipakai member, aturan poin, atau reward tidak bisa dihapus, hanya dinonaktifkan. Kategori nonaktif tidak bisa dipilih untuk member, aturan, atau reward baru; pemakai lama tetap.</p>

      {form && <CategoryForm cur={form === "new" ? null : form} onAuth={fail} onClose={() => setForm(null)}
        onDone={(c, created) => changed(created ? `Kategori ${c.name} ditambahkan.` : `Kategori ${c.name} disimpan.`)} />}
      {confirm && <ConfirmDialog {...confirm} onAuth={fail} onClose={() => setConfirm(null)} onDone={changed} />}
      {toastEl}
    </div>
  );
}

function CategoryForm({ cur, onAuth, onClose, onDone }: {
  cur: MemberCategory | null; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: (c: MemberCategory, created: boolean) => void;
}) {
  const [code, setCode] = useState("");
  const [name, setName] = useState(cur?.name ?? "");
  const [desc, setDesc] = useState(cur?.description ?? "");
  const [order, setOrder] = useState(cur ? String(cur.sort_order) : "");
  const [touched, setTouched] = useState(false);
  const url = cur ? `/api/bff/member-categories/${encodeURIComponent(cur.code)}` : "/api/bff/member-categories";
  const { send, sending, error, fields } = useSubmit(url, onAuth, cur ? "PATCH" : "POST", catErr);
  const codeV = code.trim().toUpperCase();
  const localCode = !cur && touched ? (!codeV ? "REQUIRED" : /^[A-Z][A-Z0-9_]{1,29}$/.test(codeV) ? undefined : "FORMAT") : undefined;
  const localName = touched && !name.trim() ? "REQUIRED" : undefined;
  const orderN = order.trim() === "" ? null : Number(order);
  const localOrder = orderN != null && (!Number.isInteger(orderN) || orderN < 0 || orderN > 999) ? "OUT_OF_RANGE" : undefined;

  async function submit() {
    setTouched(true);
    if ((!cur && !/^[A-Z][A-Z0-9_]{1,29}$/.test(codeV)) || !name.trim() || localOrder) return;
    const body: Record<string, unknown> = { name: name.trim(), description: desc.trim() };
    if (!cur) body.code = codeV;
    if (orderN != null) body.sort_order = orderN;
    const r = await send<MemberCategory>(body);
    if (r.ok) onDone(r.data, !cur);
  }

  return (
    <Frame title={cur ? `Ubah kategori ${cur.name}` : "Tambah kategori member"} width={520} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" onClick={submit} disabled={sending}>{sending ? "Menyimpan…" : "Simpan"}</button>
      </>}>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
      <div className="a-field">
        <label htmlFor="mc-c">Kode {!cur && <span className="req">*</span>}</label>
        {cur ? <div className="a-mono">{cur.code}</div> : (
          <div className={"a-in" + (fields.code ?? localCode ? " err" : "")} style={{ width: 240 }}>
            <input id="mc-c" value={code} maxLength={30} autoCapitalize="characters" spellCheck={false}
              onChange={(e) => setCode(e.target.value.toUpperCase())} onBlur={() => setTouched(true)} placeholder="mis. RESELLER" />
          </div>
        )}
        <Err code={fields.code ?? localCode} text={cur ? "Kode tidak bisa diubah." : "Dipakai sistem dan laporan. Tidak bisa diubah setelah disimpan."} />
      </div>
      <div className="a-field">
        <label htmlFor="mc-n">Nama tampilan <span className="req">*</span></label>
        <div className={"a-in" + (fields.name ?? localName ? " err" : "")}>
          <input id="mc-n" value={name} maxLength={60} onChange={(e) => setName(e.target.value)} onBlur={() => setTouched(true)} />
        </div>
        <Err code={fields.name ?? localName} text="Tampil di admin, laporan, dan aplikasi member." />
      </div>
      <div className="a-field">
        <label htmlFor="mc-d">Deskripsi</label>
        <div className={"a-in area" + (fields.description ? " err" : "")} style={{ minHeight: 64 }}>
          <textarea id="mc-d" value={desc} maxLength={200} onChange={(e) => setDesc(e.target.value)} />
        </div>
        <Err code={fields.description} text="Opsional, maksimal 200 karakter." />
      </div>
      <div className="a-field">
        <label htmlFor="mc-o">Urutan tampil</label>
        <div className={"a-in" + (fields.sort_order ?? localOrder ? " err" : "")} style={{ width: 120 }}>
          <input id="mc-o" inputMode="numeric" value={order} onChange={(e) => setOrder(e.target.value.replace(/[^\d]/g, ""))} placeholder={cur ? undefined : "otomatis"} />
        </div>
        <Err code={fields.sort_order ?? localOrder} text="Angka kecil tampil lebih dulu." />
      </div>
      {!cur && (
        <div className="a-note info"><Icon id="i-info" />
          <span>Kategori baru memakai aturan poin umum sampai Anda membuat versi aturan dengan nilai khusus untuknya di Program poin.</span>
        </div>
      )}
    </Frame>
  );
}

const CONFIRM = {
  off: { title: "Nonaktifkan kategori", btn: "Nonaktifkan", body: "Kategori tidak bisa dipilih lagi untuk member, aturan poin, atau reward baru. Member yang sudah memakai kategori ini tetap." },
  on: { title: "Aktifkan kategori", btn: "Aktifkan", body: "Kategori bisa dipilih lagi untuk member, aturan poin, dan reward." },
  default: { title: "Jadikan bawaan member baru", btn: "Jadikan bawaan", body: "Member yang mendaftar setelah ini otomatis masuk kategori ini. Member yang sudah ada tidak berubah." },
  delete: { title: "Hapus kategori", btn: "Hapus", body: "Kategori dihapus permanen. Tindakan ini tidak bisa dibatalkan, tetapi tercatat di audit log." },
} as const;

function ConfirmDialog({ c, kind, onAuth, onClose, onDone }: {
  c: MemberCategory; kind: keyof typeof CONFIRM; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: (text: string) => void;
}) {
  const url = `/api/bff/member-categories/${encodeURIComponent(c.code)}`;
  const { send, sending, error } = useSubmit(url, onAuth, kind === "delete" ? "DELETE" : "PATCH", catErr);
  const t = CONFIRM[kind];
  async function go() {
    const body = kind === "delete" ? undefined : kind === "default" ? { is_default: true } : { is_active: kind === "on" };
    const r = await send(body);
    if (!r.ok) return;
    onDone(kind === "delete" ? `Kategori ${c.name} dihapus.` : kind === "default" ? `${c.name} sekarang kategori bawaan member baru.`
      : kind === "on" ? `Kategori ${c.name} aktif lagi.` : `Kategori ${c.name} dinonaktifkan.`);
  }
  return (
    <Frame title={`${t.title} ${c.name}?`} alert width={480} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className={"a-btn " + (kind === "delete" || kind === "off" ? "dan" : "pri")} onClick={go} disabled={sending}>
          {sending ? "Memproses…" : t.btn}
        </button>
      </>}>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
      <p className="mt0">{t.body}</p>
      {kind === "off" && c.member_count > 0 && <p className="a-sm">{pts.format(c.member_count)} member memakai kategori ini.</p>}
    </Frame>
  );
}
