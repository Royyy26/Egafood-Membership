"use client";

// A-21 Pengaturan poin (dokumen 28 §A-21, dokumen 32). Kolom keputusan bisnis tidak punya nilai bawaan (SK-3):
// aktivasi poin dan sumber nilai tampil tanpa pilihan, masa klaim kosong. Setelah program berlaku, kolom yang dibaca
// mesin setiap evaluasi terkunci (PP-8) dan yang lain diubah lewat pengajuan (PP-9).
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import {
  Card, Drawer, EmptyCard, fdate, fdty, Frame, Hint, num, reasonErr, type Toast, useAuthFail, useSubmit, useToast,
} from "../../accurate/common";
import {
  ACTIVATION_BASIS, EXPIRY, notifyApprovals, PendingNote, poinErr, PROG_BASE, type Program,
  ProgramChip, ProgramPicker, PROGRAM_FIELD, tomorrow, usePrograms, VALUE_SOURCE,
} from "../common";

const LOCK_T = "Terkunci sejak program berlaku, karena mengubahnya ikut mengubah DO yang sudah dihitung (PP-8).";
const SUB = "Aturan program poin: kapan poin aktif, masa berlaku, dan sumber nilai.";

type Form = {
  code: string; name: string; effective_from: string; effective_to: string; activation_basis: string;
  redemption_hold_days: string; claim_window_days: string; value_source: string; expiry_policy: string; expiry_months: string;
};
const EMPTY: Form = {
  code: "", name: "", effective_from: "", effective_to: "", activation_basis: "", redemption_hold_days: "0",
  claim_window_days: "", value_source: "", expiry_policy: "", expiry_months: "",
};
const s = (v: string | number | null | undefined) => (v == null ? "" : String(v));
const toForm = (p: Program): Form => ({
  code: p.code, name: p.name, effective_from: p.effective_from, effective_to: s(p.effective_to), activation_basis: s(p.activation_basis),
  redemption_hold_days: s(p.redemption_hold_days), claim_window_days: s(p.claim_window_days), value_source: s(p.value_source),
  expiry_policy: s(p.expiry_policy), expiry_months: s(p.expiry_months),
});
const n = (v: string) => (v.trim() === "" ? null : Number(v));
const orNull = (v: string) => (v.trim() === "" ? null : v.trim());
const toBody = (f: Form) => ({
  code: f.code.trim(), name: f.name.trim(), effective_from: f.effective_from, effective_to: orNull(f.effective_to),
  activation_basis: orNull(f.activation_basis), redemption_hold_days: n(f.redemption_hold_days) ?? 0,
  claim_window_days: n(f.claim_window_days), value_source: orNull(f.value_source), expiry_policy: orNull(f.expiry_policy),
  expiry_months: f.expiry_policy === "MONTHS_FROM_ACTIVATION" ? n(f.expiry_months) : null,
});

export function SettingsScreen({ canEdit, initialProgram }: { canEdit: boolean; initialProgram: string | null }) {
  const fail = useAuthFail();
  const [toastEl, setToast] = useToast();
  const { list, program, pick, setPick, reload, error, loading } = usePrograms(fail, initialProgram);
  const [creating, setCreating] = useState(false);
  const [editing, setEditing] = useState(false);

  const hasDraft = !!list?.some((p) => p.status === "DRAFT");
  const head = (acts?: React.ReactNode, chip?: React.ReactNode, name?: string) => (
    <div className="a-pagehd">
      <div className="t">
        <h1 className="a-h1">Pengaturan poin</h1>
        <p className="a-sm">{name ? <>{name} {chip && <span style={{ display: "inline-flex", verticalAlign: "middle", marginLeft: 6 }}>{chip}</span>}</> : SUB}</p>
      </div>
      {acts && <div className="a-acts">{acts}</div>}
    </div>
  );

  if (error && !program) {
    return <div className="m-page">{head()}<EmptyCard icon="i-alert" title="Pengaturan poin tidak bisa dimuat" text={error}>
      <div className="a-acts"><button type="button" className="a-btn sec" onClick={reload}>Coba lagi</button></div></EmptyCard></div>;
  }
  if (creating) {
    return (
      <div className="m-page">
        <DraftForm program={null} canEdit={canEdit} setToast={setToast} onAuth={fail} onCancel={() => setCreating(false)}
          onSaved={(id) => { setCreating(false); setPick(id); reload(); }} head={head} />
        {toastEl}
      </div>
    );
  }
  if (loading || !list) return <div className="m-page">{head()}<p className="a-sm">Memuat…</p></div>;
  if (!program) {
    return (
      <div className="m-page">
        {head(canEdit ? <button type="button" className="a-btn pri" onClick={() => setCreating(true)}><Icon id="i-plus" />Buat program</button> : undefined)}
        <section className="a-card" style={{ display: "grid", placeItems: "center", minHeight: 360 }}>
          <div className="a-empty">
            <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-receipt" /></svg>
            <h3>Belum ada program poin</h3>
            <p>Program dibuat sebagai draf dan diisi langsung tanpa persetujuan, karena belum menghitung poin. Setelah aturan poin versi pertama dibuat, program diajukan berlaku dan disetujui admin kedua.</p>
            {!canEdit && <p>Hubungi admin dengan izin ubah aturan poin untuk membuat program.</p>}
          </div>
        </section>
        {toastEl}
      </div>
    );
  }

  const picker = <ProgramPicker list={list} value={pick} onChange={setPick} />;
  const newBtn = canEdit && !hasDraft ? <button type="button" className="a-btn gho" onClick={() => setCreating(true)}><Icon id="i-plus" />Program baru</button> : null;

  if (program.status === "DRAFT") {
    return (
      <div className="m-page">
        <DraftForm key={program.id} program={program} canEdit={canEdit} setToast={setToast} onAuth={fail} picker={picker}
          onSaved={() => reload()} head={head} />
        {toastEl}
      </div>
    );
  }

  const pending = program.pending_change;
  return (
    <div className="m-page">
      {head(<>{newBtn}{canEdit && program.status === "ACTIVE" && (
        <button type="button" className="a-btn sec" disabled={!!pending} title={pending ? "Masih ada perubahan yang menunggu persetujuan" : undefined}
          onClick={() => setEditing(true)}>Ubah pengaturan</button>
      )}</>, <ProgramChip status={program.status} />, program.name)}
      {list.length > 1 && <div className="a-filters" style={{ marginBottom: 12 }}>{picker}</div>}
      <div className="c-col">
        {pending && <PendingNote p={pending} text={<><b>Perubahan pengaturan menunggu persetujuan.</b> Diajukan {pending.maker.name}, {fdty(pending.created_at)}.</>} />}
        <Cards p={program} />
      </div>
      {editing && (
        <EditDrawer p={program} onAuth={fail} onClose={() => setEditing(false)}
          onDone={() => { setEditing(false); notifyApprovals(); setToast({ text: "Perubahan pengaturan diajukan. Berlaku setelah disetujui admin kedua." }); reload(); }} />
      )}
      {toastEl}
    </div>
  );
}

// ---------- program berlaku (A-21.1) ----------

function setting(p: Program, k: string): number | null {
  const v = p.settings[k];
  return typeof v === "number" ? v : null;
}

function Lock({ p, field }: { p: Program; field: string }) {
  if (!p.locked_fields.some((l) => l.field === field)) return null;
  return <div className="p-lock"><Icon id="i-lock" /><span>{LOCK_T}</span></div>;
}

function Cards({ p }: { p: Program }) {
  const basis = p.activation_basis ? ACTIVATION_BASIS[p.activation_basis] : null;
  const reminder = setting(p, "points.expiry_reminder_days");
  const adjust = setting(p, "points.adjustment_approval_threshold_points");
  const high = setting(p, "redemption.high_value_threshold_points");
  return (
    <div className="p-cards">
      <Card title="Program">
        <dl className="a-kv">
          <dt>Kode</dt><dd><span className="a-mono">{p.code}</span></dd>
          <dt>Periode</dt><dd>{fdate(p.effective_from)} – {p.effective_to ? fdate(p.effective_to) : "belum ditentukan"}</dd>
          {p.activated_at && <><dt>Diberlakukan</dt><dd>{fdty(p.activated_at)}{p.activated_by && ` · disetujui ${p.activated_by.name}`}</dd></>}
        </dl>
      </Card>
      <Card title="Aktivasi poin" extra={<span className="a-xs">Tertunda → siap ditukar</span>}>
        <p className="p-val">{basis?.[0] ?? "Belum diisi"}<small>{basis?.[1] ?? ""} Masa tunggu {num.format(p.redemption_hold_days)} hari.</small></p>
        <Lock p={p} field="activation_basis" />
      </Card>
      <Card title="Masa berlaku poin">
        <p className="p-val">
          {p.expiry_policy === "MONTHS_FROM_ACTIVATION" ? `${p.expiry_months} bulan sejak siap ditukar` : p.expiry_policy ? EXPIRY[p.expiry_policy] : "Belum diisi"}
          <small>{p.expiry_policy === "MONTHS_FROM_ACTIVATION"
            ? reminder != null ? `Member diingatkan ${reminder} hari sebelum poin kedaluwarsa.` : "Pengingat kedaluwarsa ke member belum diisi di Konfigurasi sistem."
            : "Pengingat ke member hanya dipakai bila poin bisa kedaluwarsa."}</small>
        </p>
      </Card>
      <Card title="Klaim transaksi lama">
        <p className="p-val">{p.claim_window_days != null ? `${num.format(p.claim_window_days)} hari` : "Belum diisi"}
          <small>{p.claim_window_days != null ? `DO customer sampai ${num.format(p.claim_window_days)} hari sebelum customer terhubung ke member ikut diklaim.` : ""}</small></p>
        <Lock p={p} field="claim_window_days" />
      </Card>
      <Card title="Sumber nilai">
        <p className="p-val">{p.value_source ? VALUE_SOURCE[p.value_source] ?? p.value_source : "Belum diisi"}
          <small>Nilai dihitung dari baris DO. Nilai dari faktur belum didukung (menunggu verifikasi P-11).</small></p>
        <Lock p={p} field="value_source" />
      </Card>
      <Card title="Ambang persetujuan">
        <p className="c-tip">{adjust != null ? <>Adjustment poin di atas <b>{num.format(adjust)} poin</b> perlu persetujuan kedua.</> : "Ambang adjustment poin belum diisi."}</p>
        <p className="c-tip">{high != null ? <>Penukaran di atas <b>{num.format(high)} poin</b> ditandai bernilai tinggi.</> : "Ambang penukaran bernilai tinggi belum diisi."}</p>
        <p className="c-tip" style={{ marginTop: 10 }}><Link href="/sistem/konfigurasi" className="p-link">Ubah di Konfigurasi sistem</Link></p>
      </Card>
    </div>
  );
}

// ---------- ubah program berlaku (A-21.2) ----------

function EditDrawer({ p, onAuth, onClose, onDone }: { p: Program; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void }) {
  const [name, setName] = useState(p.name);
  const [to, setTo] = useState(p.effective_to ?? "");
  const [policy, setPolicy] = useState(p.expiry_policy ?? "");
  const [months, setMonths] = useState(p.expiry_months != null ? String(p.expiry_months) : "");
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const sub = useSubmit(`${PROG_BASE}/${p.id}`, onAuth, "PATCH", poinErr);
  const reminder = setting(p, "points.expiry_reminder_days");

  const changes: Record<string, unknown> = {};
  if (name.trim() !== p.name) changes.name = name.trim();
  if ((to || null) !== p.effective_to) changes.effective_to = to || null;
  if ((policy || null) !== p.expiry_policy) changes.expiry_policy = policy || null;
  const m = policy === "MONTHS_FROM_ACTIVATION" ? (months ? Number(months) : null) : null;
  if (m !== p.expiry_months && policy === "MONTHS_FROM_ACTIVATION") changes.expiry_months = m;
  const none = Object.keys(changes).length === 0;
  const re = sub.fields.reason ?? reasonErr(reason.trim(), touched);

  async function submit() {
    setTouched(true);
    if (none || reason.trim().length < 5) return;
    const r = await sub.send({ ...changes, reason: reason.trim() });
    if (r.ok) onDone();
  }

  return (
    <Drawer label="Ubah pengaturan program" title="Ubah pengaturan program" wide onClose={onClose} foot={<>
      <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
      <button type="button" className="a-btn pri" disabled={sub.sending || none} title={none ? "Belum ada yang diubah" : undefined} onClick={submit}>
        {sub.sending ? "Mengajukan…" : "Ajukan perubahan"}
      </button>
    </>}>
      {sub.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{sub.error}</span></div>}
      <div className="a-field">
        <label htmlFor="pe-n">Nama program <span className="req">*</span></label>
        <div className={"a-in" + (sub.fields.name ? " err" : "")}><input id="pe-n" value={name} maxLength={100} onChange={(e) => setName(e.target.value)} /></div>
        <Hint code={sub.fields.name} />
      </div>
      <div className="a-field">
        <label htmlFor="pe-t">Berlaku untuk DO sampai tanggal</label>
        <div className={"a-in" + (sub.fields.effective_to ? " err" : "")} style={{ width: 220 }}>
          <input id="pe-t" type="date" value={to} min={tomorrow()} onChange={(e) => setTo(e.target.value)} />
        </div>
        <Hint code={sub.fields.effective_to} text="Opsional, paling cepat besok. Kosongkan bila belum ditentukan." />
      </div>
      <div className="a-sec">
        <span className="a-xs">Masa berlaku poin</span>
        <div className="v-rad" role="radiogroup" aria-label="Masa berlaku poin">
          {Object.entries(EXPIRY).map(([k, t]) => (
            <label key={k} className={policy === k ? "on" : undefined}>
              <input type="radio" name="pe-exp" checked={policy === k} onChange={() => setPolicy(k)} />
              <span className="r" /><span style={{ flex: 1 }}>{k === "MONTHS_FROM_ACTIVATION" ? "Kedaluwarsa setelah sejumlah bulan sejak siap ditukar" : t}</span>
            </label>
          ))}
        </div>
        {policy === "MONTHS_FROM_ACTIVATION" && (
          <div className="p-num" style={{ marginTop: 8 }}>
            <div className={"a-in" + (sub.fields.expiry_months ? " err" : "")}>
              <input type="number" min={1} max={120} value={months} aria-label="Jumlah bulan" onChange={(e) => setMonths(e.target.value)} />
            </div>
            <span>bulan</span>
          </div>
        )}
        <Hint code={sub.fields.expiry_months ?? sub.fields.expiry_policy} />
        <p className="a-sm" style={{ margin: "8px 0 0", fontSize: 12 }}>Berlaku untuk poin yang menjadi siap ditukar <b>setelah disetujui</b>. Poin yang sudah siap ditukar tetap memakai masa berlaku saat itu.</p>
        {policy === "MONTHS_FROM_ACTIVATION" && reminder == null && (
          <div className="a-note warn" style={{ marginTop: 8 }}><Icon id="i-alert" /><span>Pengingat kedaluwarsa ke member belum diisi di Konfigurasi sistem. Tanpa itu member tidak diingatkan.</span></div>
        )}
      </div>
      <div className="a-field">
        <label htmlFor="pe-r">Alasan <span className="req">*</span></label>
        <div className={"a-in area" + (re ? " err" : "")} style={{ minHeight: 52 }}>
          <textarea id="pe-r" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} onBlur={() => setTouched(true)} />
        </div>
        <Hint code={re} text="5–500 karakter · tercatat di audit log" />
      </div>
      <div className="a-note info"><Icon id="i-shield" /><span>Diteruskan ke admin lain dengan izin persetujuan aturan poin.</span></div>
    </Drawer>
  );
}

// ---------- program draf (A-21.3) ----------

const STEP: Record<string, string> = { SETTINGS: "Lengkapi pengaturan", RULE_VERSION: "Aturan poin versi pertama", ELIGIBLE_PRODUCTS: "Produk program" };

function DraftForm({ program, canEdit, setToast, onAuth, onSaved, onCancel, head, picker }: {
  program: Program | null; canEdit: boolean; setToast: (t: Toast) => void; onAuth: (e: unknown) => boolean;
  onSaved: (id: string) => void; onCancel?: () => void; picker?: React.ReactNode;
  head: (acts?: React.ReactNode, chip?: React.ReactNode, name?: string) => React.ReactNode;
}) {
  const base = useMemo(() => (program ? toForm(program) : EMPTY), [program]);
  const [f, setF] = useState<Form>(base);
  const [activating, setActivating] = useState(false);
  useEffect(() => setF(base), [base]);
  const sub = useSubmit(program ? `${PROG_BASE}/${program.id}` : PROG_BASE, onAuth, program ? "PATCH" : "POST", poinErr);
  const dirty = JSON.stringify(f) !== JSON.stringify(base);
  const pending = program?.pending_change ?? null;
  const ro = !canEdit || !!pending;
  const set = <K extends keyof Form>(k: K) => (v: string) => setF((x) => ({ ...x, [k]: v }));
  const fe = sub.fields;

  async function save() {
    const r = await sub.send<{ id: string }>(toBody(f));
    if (r.ok) {
      setToast({ text: program ? "Draf program disimpan." : "Program draf dibuat. Lanjutkan dengan aturan poin versi pertama." });
      onSaved(r.data?.id ?? program?.id ?? "");
    }
  }

  const rd = program?.readiness;
  const left = rd ? rd.steps.filter((x) => x.blocking && !x.done).length : 0;
  const canActivate = !!rd?.ready && !dirty && !pending && canEdit;

  const text = (k: keyof Form, label: string, o: { req?: boolean; hint?: string; type?: string; min?: string; width?: number; max?: number } = {}) => (
    <div className="a-field">
      <label htmlFor={`pd-${k}`}>{label}{o.req && <> <span className="req">*</span></>}</label>
      <div className={"a-in" + (fe[k] ? " err" : "")} style={o.width ? { width: o.width } : undefined}>
        <input id={`pd-${k}`} type={o.type ?? "text"} value={f[k]} min={o.min} maxLength={o.max} disabled={ro} onChange={(e) => set(k)(e.target.value)} />
      </div>
      <Hint code={fe[k]} text={o.hint} />
    </div>
  );
  const radios = (k: keyof Form, label: string, opts: [string, string, string?][], row?: boolean) => (
    <>
      <div className="v-rad" role="radiogroup" aria-label={label} style={row ? { flexDirection: "row", gap: 8 } : undefined}>
        {opts.map(([v, t, dis]) => (
          <label key={v} className={(f[k] === v ? "on" : "") + (dis ? " dis" : "")} style={row ? { flex: 1 } : undefined}>
            <input type="radio" name={`pd-${k}`} checked={f[k] === v} disabled={ro || !!dis} onChange={() => set(k)(v)} />
            <span className="r" /><span>{t}{dis && <small>{dis}</small>}</span>
          </label>
        ))}
      </div>
      {fe[k] ? <Hint code={fe[k]} /> : !f[k] && <span className="hint" style={{ display: "block", marginTop: 6 }}>Belum dipilih · tidak ada pilihan bawaan</span>}
    </>
  );

  const acts = canEdit ? (
    <>
      {onCancel && <button type="button" className="a-btn gho" onClick={onCancel}>Batal</button>}
      <button type="button" className="a-btn pri" disabled={sub.sending || (!!program && !dirty) || !!pending}
        title={pending ? "Program sedang diajukan berlaku" : undefined} onClick={save}>
        {sub.sending ? "Menyimpan…" : program ? "Simpan draf" : "Buat draf"}
      </button>
    </>
  ) : undefined;

  return (
    <>
      {head(acts, <ProgramChip status="DRAFT" />, program?.name ?? "Program baru")}
      {picker && <div className="a-filters" style={{ marginBottom: 12 }}>{picker}</div>}
      {sub.error && <div className="a-note err" role="alert" style={{ marginBottom: 12 }}><Icon id="i-alert" /><span>{sub.error}</span></div>}
      {pending && (
        <div style={{ marginBottom: 12 }}>
          <PendingNote p={pending} text={<><b>Program diajukan berlaku dan menunggu persetujuan.</b> Diajukan {pending.maker.name}, {fdty(pending.created_at)}. Draf tidak diubah selama pengajuan menunggu.</>} />
        </div>
      )}
      <div className="c-grid" style={{ gridTemplateColumns: "minmax(0,1fr) 320px" }}>
        <div className="c-col">
          <Card title="Program">
            <div className="p-pin">
              {text("code", "Kode", { req: true, hint: "Huruf besar, angka, dan garis bawah", max: 40 })}
              {text("name", "Nama", { req: true, max: 100 })}
              {text("effective_from", "Mulai berlaku untuk DO bertanggal", { req: true, type: "date" })}
              {text("effective_to", "Berlaku sampai", { type: "date", hint: "Opsional", min: f.effective_from || undefined })}
            </div>
          </Card>
          <div className="p-cards">
            <Card title="Aktivasi poin">
              {radios("activation_basis", "Aktivasi poin", Object.entries(ACTIVATION_BASIS).map(([k, v]) => [k, v[0]]))}
              <div className="a-field" style={{ marginTop: 10 }}>
                <label htmlFor="pd-hold">Masa tunggu</label>
                <div className="p-num">
                  <div className={"a-in" + (fe.redemption_hold_days ? " err" : "")}>
                    <input id="pd-hold" type="number" min={0} max={365} value={f.redemption_hold_days} disabled={ro} onChange={(e) => set("redemption_hold_days")(e.target.value)} />
                  </div>
                  <span>hari setelah syarat aktivasi terpenuhi</span>
                </div>
                <Hint code={fe.redemption_hold_days} />
              </div>
            </Card>
            <Card title="Klaim dan masa berlaku">
              <div className="a-field">
                <label htmlFor="pd-claim">Klaim transaksi lama <span className="req">*</span></label>
                <div className="p-num">
                  <div className={"a-in" + (fe.claim_window_days ? " err" : "")}>
                    <input id="pd-claim" type="number" min={0} max={3650} value={f.claim_window_days} placeholder="—" disabled={ro} onChange={(e) => set("claim_window_days")(e.target.value)} />
                  </div>
                  <span>hari</span>
                </div>
                <Hint code={fe.claim_window_days} />
              </div>
              <div className="a-field" style={{ marginTop: 10 }}>
                <label>Masa berlaku poin <span className="req">*</span></label>
                {radios("expiry_policy", "Masa berlaku poin", Object.entries(EXPIRY))}
                {f.expiry_policy === "MONTHS_FROM_ACTIVATION" && (
                  <div className="p-num" style={{ marginTop: 8 }}>
                    <div className={"a-in" + (fe.expiry_months ? " err" : "")}>
                      <input type="number" min={1} max={120} value={f.expiry_months} aria-label="Jumlah bulan" disabled={ro} onChange={(e) => set("expiry_months")(e.target.value)} />
                    </div>
                    <span>bulan sejak siap ditukar</span>
                  </div>
                )}
                {f.expiry_policy === "MONTHS_FROM_ACTIVATION" && <Hint code={fe.expiry_months} />}
              </div>
            </Card>
          </div>
          <Card title="Sumber nilai">
            {radios("value_source", "Sumber nilai", [["DELIVERY_ORDER", VALUE_SOURCE.DELIVERY_ORDER], ["SALES_INVOICE", VALUE_SOURCE.SALES_INVOICE, "Belum didukung, menunggu P-11"]], true)}
          </Card>
        </div>
        <div className="c-col">
          <Card title="Kesiapan program">
            {!rd ? (
              <p className="a-sm" style={{ margin: 0 }}>Simpan draf dulu. Setelah itu aturan poin versi pertama dan produk program bisa disiapkan.</p>
            ) : (
              <>
                <ul className="b-steps">
                  {rd.steps.map((st) => (
                    <li key={st.code}>
                      <span className={"v-mk " + (st.done ? "ok" : st.blocking ? "err" : "neu")} role="img" aria-label={st.done ? "Selesai" : "Belum"}>
                        <Icon id={st.done ? "i-check" : st.blocking ? "i-x" : "i-info"} />
                      </span>
                      <span><b>{STEP[st.code] ?? st.code}</b><small>{stepText(st.code, st.done, st.detail)}</small>
                        {!st.done && st.code === "RULE_VERSION" && <Link className="a-btn sec sm" href={`/poin/aturan?program_id=${program?.id ?? ""}`}>Buat aturan</Link>}
                        {!st.done && st.code === "ELIGIBLE_PRODUCTS" && <Link className="a-btn sec sm" href={`/poin/produk-program?program_id=${program?.id ?? ""}`}>Pilih produk program</Link>}
                      </span>
                    </li>
                  ))}
                </ul>
                {canEdit && (
                  <>
                    <button type="button" className="a-btn pri" disabled={!canActivate} style={{ width: "100%", marginTop: 12 }}
                      title={dirty ? "Simpan draf dulu" : undefined} onClick={() => setActivating(true)}>Ajukan program berlaku</button>
                    <p className="a-sm" style={{ margin: "6px 0 0", fontSize: 12, textAlign: "center" }}>
                      {pending ? "Menunggu persetujuan" : dirty ? "Simpan draf dulu" : left ? `Lengkapi ${left} langkah lagi` : "Siap diajukan"}
                    </p>
                  </>
                )}
              </>
            )}
          </Card>
        </div>
      </div>
      {activating && program && (
        <ActivateDialog p={program} onAuth={onAuth} onClose={() => setActivating(false)}
          onDone={() => { setActivating(false); notifyApprovals(); setToast({ text: "Program diajukan berlaku. Berlaku setelah disetujui admin kedua." }); onSaved(program.id); }} />
      )}
    </>
  );
}

function stepText(code: string, done: boolean, detail?: Record<string, unknown>): string {
  if (code === "SETTINGS") {
    if (done) return "Semua pengaturan wajib sudah diisi";
    const miss = Array.isArray(detail?.missing) ? (detail!.missing as string[]).map((k) => PROGRAM_FIELD[k] ?? k) : [];
    return miss.length ? `${miss.join(", ")} belum diisi` : "Ada pengaturan yang belum diisi";
  }
  if (code === "RULE_VERSION") return done ? "Sudah dibuat" : "Belum ada";
  if (code === "ELIGIBLE_PRODUCTS") {
    const n = typeof detail?.databases === "number" ? detail.databases : 0;
    return done ? `Disetujui di ${n} database` : "Belum ada. Bisa diajukan selama program draf dan tidak menghalangi program diberlakukan";
  }
  return done ? "Selesai" : "Belum";
}

function ActivateDialog({ p, onAuth, onClose, onDone }: { p: Program; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void }) {
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const sub = useSubmit(`${PROG_BASE}/${p.id}/activate`, onAuth, "POST", poinErr);
  const re = sub.fields.reason ?? reasonErr(reason.trim(), touched);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (reason.trim().length < 5) return;
    const r = await sub.send({ reason: reason.trim() });
    if (r.ok) onDone();
  }
  return (
    <form onSubmit={submit}>
      <Frame title={`Ajukan ${p.name} berlaku?`} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn pri" disabled={sub.sending}>{sub.sending ? "Mengajukan…" : "Ajukan"}</button>
      </>}>
        <ul className="b-imp">
          <li><Icon id="i-receipt" /><span>Setelah disetujui, program berlaku untuk DO bertanggal mulai <b>{fdate(p.effective_from)}</b>{p.effective_to ? ` sampai ${fdate(p.effective_to)}` : ""}.</span></li>
          <li><Icon id="i-lock" /><span>Kode, tanggal mulai, aktivasi poin, masa tunggu, klaim transaksi lama, dan sumber nilai terkunci setelah berlaku.</span></li>
          <li><Icon id="i-server" /><span>Perhitungan poin tiap database tetap dinyalakan terpisah di Database setelah produk programnya disetujui.</span></li>
        </ul>
        {sub.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{sub.error}</span></div>}
        <div className="a-field">
          <label htmlFor="pa-r">Alasan <span className="req">*</span></label>
          <div className={"a-in area" + (re ? " err" : "")}>
            <textarea id="pa-r" value={reason} maxLength={500} autoFocus onChange={(e) => setReason(e.target.value)} onBlur={() => setTouched(true)} />
          </div>
          <Hint code={re} text="5–500 karakter · tercatat di audit log" />
        </div>
        <div className="a-note info"><Icon id="i-shield" /><span>Diteruskan ke admin lain dengan izin persetujuan aturan poin.</span></div>
      </Frame>
    </form>
  );
}
