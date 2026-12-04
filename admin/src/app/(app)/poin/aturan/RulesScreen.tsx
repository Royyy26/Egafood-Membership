"use client";

// A-19 Aturan poin (dokumen 28 §A-19, dokumen 32, V1-5 dokumen 48). Satu versi berisi Rupiah per 1 poin umum (wajib,
// dipakai faktur yang belum diklaim, MP-5) dan per kategori member, berlaku untuk faktur mulai tanggal tertentu. Poin
// dihitung dengan pola tabungan (V1-6). Tidak ada aturan per database (PP-3). Nilai dan tanggal selalu dari backend.
import Link from "next/link";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { request } from "@/lib/client/api";
import { Card, Drawer, EmptyCard, errText, fdate, fdty, Hint, num, reasonErr, type Toast, useAuthFail, useSubmit, useToast } from "../../accurate/common";
import { useCategories } from "@/lib/client/categories";
import {
  addDays, approvalHref, lastDay, NoProgram, notifyApprovals, PendingNote, rpText, poinErr, PROG_BASE, type Program,
  ProgramPicker, tomorrow, usePrograms, type Version,
} from "../common";
import { SkeletonRows, SkeletonCard } from "@/components/ui";

// Kategori dari backend (dokumen 51 KM-4): semua kategori untuk tabel versi, hanya yang aktif untuk versi baru.
// Kategori tanpa nilai memakai aturan umum.
function useCats() {
  const list = useCategories();
  return useMemo(() => ({
    CATEGORY: Object.fromEntries(list.map((c) => [c.code, c.name])) as Record<string, string>,
    CATS: list.map((c) => c.code),
    ACTIVE: list.filter((c) => c.is_active).map((c) => c.code),
  }), [list]);
}
const EXAMPLE = 12_000_000; // nilai contoh di teks bantuan, bukan data bisnis

const pctOf = (v: Version, c: string | null) => (c ? v.categories[c] ?? null : v.general_rupiah_per_point);
const effective = (v: Version, c: string) => v.categories[c] ?? v.general_rupiah_per_point;

export function RulesScreen({ canEdit, meId, initialProgram, tabs }: { canEdit: boolean; meId: string; initialProgram: string | null; tabs?: React.ReactNode }) {
  const { CATEGORY, CATS } = useCats();
  const fail = useAuthFail();
  const [toastEl, setToast] = useToast();
  const { list, program, pick, setPick, reload: reloadProgram, error, loading } = usePrograms(fail, initialProgram);
  const [versions, setVersions] = useState<Version[] | null>(null);
  const [verr, setVerr] = useState<string | null>(null);
  const [tick, setTick] = useState(0);
  const [sel, setSel] = useState<number | null>(null);
  const [creating, setCreating] = useState(false);

  useEffect(() => {
    if (!program) return;
    let live = true;
    request<{ data: Version[] }>("GET", `${PROG_BASE}/${program.id}/rule-versions`)
      .then((r) => { if (live) { setVersions(r.data); setVerr(null); } })
      .catch((e) => { if (live && !fail(e)) setVerr(errText(e)); });
    return () => { live = false; };
  }, [program, fail, tick]);

  const reload = useCallback(() => { reloadProgram(); setTick((n) => n + 1); }, [reloadProgram]);

  const head = (acts?: React.ReactNode) => (
    <><div className="a-pagehd">
      <div className="t">
        <h1 className="a-h1">Program poin</h1>
        <p className="a-sm">{program ? `${program.name} · ` : ""}Rupiah per 1 poin per kategori member, berversi menurut tanggal faktur.</p>
      </div>
      {acts && <div className="a-acts">{acts}</div>}
    </div>{tabs}</>
  );

  if (error && !program) return <div className="m-page">{head()}<EmptyCard icon="i-alert" title="Aturan poin tidak bisa dimuat" text={error} /></div>;
  if (loading || !list) return <div className="m-page">{head()}<SkeletonCard lines={4} label="Memuat aturan poin…" /></div>;
  if (!program) return <div className="m-page">{head()}<div className="c-col"><NoProgram canEdit={canEdit} /><How /></div></div>;

  const rows = versions ?? [];
  const pending = rows.find((v) => v.status === "PENDING") ?? null;
  const draft = program.status === "DRAFT";
  const ended = program.status === "ENDED";
  const canNew = canEdit && !ended && !pending;
  const cur = sel != null ? rows.find((v) => v.version_no === sel) ?? null : null;

  const acts = canEdit && !ended && (rows.length > 0 || !draft) ? (
    <button type="button" className="a-btn pri" disabled={!canNew} title={pending ? "Masih ada versi yang menunggu persetujuan" : undefined}
      onClick={() => setCreating(true)}><Icon id="i-plus" />{draft ? "Ubah versi pertama" : "Versi baru"}</button>
  ) : undefined;

  return (
    <div className="m-page">
      {head(acts)}
      {list.length > 1 && <div className="a-filters mb12"><ProgramPicker list={list} value={pick} onChange={(v) => { setPick(v); setVersions(null); setSel(null); }} /></div>}
      <div className="c-col">
        {pending?.approval && (
          <PendingNote p={pending.approval} text={<><b>Versi {pending.version_no} menunggu persetujuan.</b> Bila belum disetujui sebelum {fdate(pending.effective_from)}, pengajuan batal dan harus diajukan ulang dengan tanggal baru.</>} />
        )}
        {verr ? (
          <EmptyCard icon="i-alert" title="Versi aturan tidak bisa dimuat" text={verr} />
        ) : versions && rows.length === 0 ? (
          <section className="a-card" style={{ display: "grid", placeItems: "center", minHeight: 300 }}>
            <div className="a-empty">
              <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-receipt" /></svg>
              <h3>Belum ada aturan poin</h3>
              <p>{draft
                ? `Program ini masih draf. Versi pertama berlaku sejak tanggal mulai program (${fdate(program.effective_from)}) dan wajib ada sebelum program diberlakukan.`
                : "Program ini belum punya versi aturan."}</p>
              {canEdit && draft && <div className="a-acts"><button type="button" className="a-btn pri" onClick={() => setCreating(true)}><Icon id="i-plus" />Buat versi pertama</button></div>}
            </div>
          </section>
        ) : (
          <section className="a-card" style={{ overflow: "hidden" }}>
            <div className="a-tbl-wrap">
              <table className="a-tbl c-tbl">
                <thead><tr>
                  <th>Versi</th><th>Berlaku untuk faktur bertanggal</th><th className="n">Umum</th>
                  {CATS.map((c) => <th key={c} className="n">{CATEGORY[c]}</th>)}<th>Status</th>
                </tr></thead>
                <tbody>
                  {!versions && <SkeletonRows cols={CATS.length + 4} label="Memuat versi…" />}
                  {rows.map((v) => {
                    const prev = rows.find((x) => x.version_no === v.version_no - 1) ?? null;
                    const on = v.version_no === sel;
                    return (
                      <tr key={v.version_no} className={on ? "sel" : undefined} aria-selected={on} tabIndex={0} style={{ cursor: "pointer" }}
                        onClick={() => setSel(v.version_no)} onKeyDown={(e) => e.key === "Enter" && setSel(v.version_no)}>
                        <td><b>Versi {v.version_no}</b></td>
                        <td className="nw"><Period v={v} p={program} pending={pending} /></td>
                        <td className="n"><Rp v={v.general_rupiah_per_point} prev={prev?.general_rupiah_per_point} /></td>
                        {CATS.map((c) => (
                          <td key={c} className="n">
                            {v.categories[c] != null
                              ? <Rp v={v.categories[c]} prev={prev ? effective(prev, c) : undefined} />
                              : <Rp v={v.general_rupiah_per_point} sub="ikut umum" prev={prev ? effective(prev, c) : undefined} />}
                          </td>
                        ))}
                        <td><VersionStatus v={v} draft={draft} /></td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </section>
        )}
        {rows.length > 0 && (
          <p className="a-sm m0">
            &quot;Umum&quot; dipakai untuk faktur yang belum diklaim dan untuk kategori tanpa nilai sendiri.
            {pending && ` Tombol Versi baru aktif lagi setelah versi ${pending.version_no} disetujui, ditolak, atau dibatalkan.`}
          </p>
        )}
        <How />
      </div>
      {cur && (
        <DetailDrawer v={cur} prev={rows.find((x) => x.version_no === cur.version_no - 1) ?? null} program={program} meId={meId}
          onAuth={fail} setToast={setToast} onClose={() => setSel(null)} onChanged={() => { setSel(null); notifyApprovals(); reload(); }} />
      )}
      {creating && (
        <NewVersion program={program} base={rows.find((v) => v.status !== "PENDING") ?? null} next={(rows[0]?.version_no ?? 0) + (draft ? 0 : 1)}
          onAuth={fail} onClose={() => setCreating(false)}
          onDone={(queued) => {
            setCreating(false);
            if (queued) notifyApprovals();
            setToast({ text: queued ? "Versi baru diajukan. Berlaku setelah disetujui admin kedua." : "Versi pertama disimpan. Program bisa diajukan berlaku dari Pengaturan poin." });
            reload();
          }} />
      )}
      {toastEl}
    </div>
  );
}

function Rp({ v, prev, sub }: { v: string | null; prev?: string | null; sub?: string }) {
  const chg = prev !== undefined && prev !== null && v !== prev;
  return (
    <span className={"p-pct" + (chg ? " chg" : "")}>
      {rpText(v) ?? "—"}
      {chg ? <small>dari {rpText(prev)}</small> : sub ? <small>{sub}</small> : null}
    </span>
  );
}

function Period({ v, p, pending }: { v: Version; p: Program; pending: Version | null }) {
  // Versi yang terbuka sebelum versi yang menunggu berakhir sehari sebelumnya, tetapi baru setelah disetujui.
  if (pending && v !== pending && !v.effective_to && pending.version_no === v.version_no + 1) {
    return <>{fdate(v.effective_from)} – {fdate(addDays(pending.effective_from, -1))}<span className="sub c-zero">berakhir bila versi {pending.version_no} disetujui</span></>;
  }
  const end = lastDay(v.effective_to);
  return (
    <>
      {end ? `${fdate(v.effective_from)} – ${fdate(end)}` : `Sejak ${fdate(v.effective_from)}`}
      {v.version_no === 1 && v.effective_from === p.effective_from && <span className="sub c-zero">tanggal mulai program</span>}
    </>
  );
}

function VersionStatus({ v, draft }: { v: Version; draft: boolean }) {
  if (v.status === "PENDING") {
    const a = v.approval;
    return <span className="m-st"><span className="a-st wait"><Icon id="i-hourglass" />Menunggu persetujuan</span>
      {a && <span className="sub c-zero">diajukan {a.maker.name} · {fdate(a.created_at)}</span>}</span>;
  }
  if (draft) return <span className="m-st"><span className="a-st neu"><Icon id="i-doc" />Draf</span><span className="sub c-zero">berlaku saat program disetujui</span></span>;
  const by = v.approved_by ? <span className="sub c-zero">disetujui {v.approved_by.name}{v.approved_at ? ` · ${fdate(v.approved_at)}` : ""}</span> : null;
  if (v.status === "ACTIVE") return <span className="m-st"><span className="a-st ok"><Icon id="i-check" />Berlaku</span>{by}</span>;
  if (v.status === "SCHEDULED") return <span className="m-st"><span className="a-st neu"><Icon id="i-calendar" />Terjadwal</span>{by}</span>;
  return <span className="m-st"><span className="a-st neu"><Icon id="i-clock" />Berakhir</span>{by}</span>;
}

function How() {
  return (
    <Card title="Cara poin dihitung" extra={<span className="a-sm m0">
      <Link className="p-link" href="/poin/produk-program">Produk program</Link> <span className="c-zero">·</span> <Link className="p-link" href="/poin/produk-program?tab=customer">Customer dikecualikan</Link>
    </span>}>
      <div className="p-how">
        <p className="c-tip"><b>Nilai:</b> nilai baris produk program setelah diskon baris dan porsi diskon faktur, tanpa pajak.</p>
        <p className="c-tip"><b>Tabungan:</b> nilai faktur member dijumlahkan berurutan tanggal faktur. Setiap kelipatan Rupiah per poin menjadi 1 poin; sisanya disimpan untuk faktur berikutnya. Tidak bisa diubah.</p>
        <p className="c-tip"><b>Versi:</b> dipilih dari tanggal faktur dan dicatat saat faktur pertama dihitung. Versi baru tidak mengubah faktur yang sudah dihitung.</p>
        <p className="c-tip"><b>Kategori:</b> kategori member saat faktur pertama dihitung. Faktur yang belum diklaim memakai nilai umum, lalu dihitung ulang dengan kategori member saat diklaim.</p>
      </div>
    </Card>
  );
}

// ---------- detail versi (A-19.3) ----------

function DetailDrawer({ v, prev, program, meId, onAuth, setToast, onClose, onChanged }: {
  v: Version; prev: Version | null; program: Program; meId: string; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void;
  onClose: () => void; onChanged: () => void;
}) {
  const { CATEGORY, CATS } = useCats();
  const a = v.approval;
  const own = !!a && a.maker.id === meId;
  const cancel = useSubmit(a ? `/api/bff/approvals/${a.id}/cancel` : "", onAuth, "POST", poinErr);
  const pending = v.status === "PENDING";
  const rows: [string, string | null, string | null][] = [
    ["Umum · belum diklaim", prev?.general_rupiah_per_point ?? null, v.general_rupiah_per_point],
    ...CATS.map((c) => [CATEGORY[c], prev ? prev.categories[c] ?? null : null, v.categories[c] ?? null] as [string, string | null, string | null]),
  ];
  const label = (x: string | null, general: boolean) => (x == null ? (general ? "—" : "ikut umum") : rpText(x));

  async function doCancel() {
    const r = await cancel.send({});
    if (r.ok) { setToast({ text: `Pengajuan versi ${v.version_no} dibatalkan.` }); onChanged(); }
  }

  const chip = pending ? <span className="a-st wait"><Icon id="i-hourglass" />Menunggu persetujuan</span>
    : v.status === "ACTIVE" ? <span className="a-st ok"><Icon id="i-check" />Berlaku</span>
      : v.status === "SCHEDULED" ? <span className="a-st neu"><Icon id="i-calendar" />Terjadwal</span>
        : <span className="a-st neu"><Icon id="i-clock" />Berakhir</span>;

  return (
    <Drawer label={`Versi ${v.version_no}`} title={`Versi ${v.version_no}`} chip={program.status === "DRAFT" ? undefined : chip} onClose={onClose}
      foot={pending && a ? <>
        {own && <button type="button" className="a-btn sec" disabled={cancel.sending} onClick={doCancel}>{cancel.sending ? "Membatalkan…" : "Batalkan pengajuan"}</button>}
        <Link className="a-btn pri" href={approvalHref(a.id)}>Tinjau di Approval</Link>
      </> : undefined}>
      {cancel.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{cancel.error}</span></div>}
      <div className="a-sec">
        <span className="a-xs">{prev ? "Perubahan" : "Rupiah per poin"}</span>
        <table className="p-cmp">
          <thead><tr><th>Kategori</th>{prev && <th className="n">Versi {prev.version_no}</th>}<th className="n">Versi {v.version_no}</th></tr></thead>
          <tbody>
            {rows.map(([t, b, n], i) => (
              <tr key={t} className={prev && b !== n ? "chg" : undefined}>
                <td>{t}</td>{prev && <td className="n">{label(b, i === 0)}</td>}<td className="n">{label(n, i === 0)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="a-sec">
        <span className="a-xs">Berlaku</span>
        <dl className="a-kv">
          <dt>Untuk faktur</dt><dd>bertanggal mulai {fdate(v.effective_from)}{v.effective_to ? ` sampai ${fdate(lastDay(v.effective_to))}` : ""}</dd>
          {prev && pending && <><dt>Versi {prev.version_no}</dt><dd>berakhir {fdate(addDays(v.effective_from, -1))} bila disetujui</dd></>}
          <dt>Faktur yang sudah dihitung</dt><dd>tidak berubah</dd>
        </dl>
      </div>
      <div className="a-sec">
        <span className="a-xs">Pengajuan</span>
        <dl className="a-kv">
          {(a?.maker ?? v.created_by) && <><dt>Diajukan</dt><dd>{(a?.maker ?? v.created_by)!.name}{a ? ` · ${fdty(a.created_at)}` : ""}</dd></>}
          {v.approved_by && <><dt>Disetujui</dt><dd>{v.approved_by.name}{v.approved_at ? ` · ${fdty(v.approved_at)}` : ""}</dd></>}
          {(v.reason ?? a?.maker_note) && <><dt>Alasan</dt><dd>{v.reason ?? a?.maker_note}</dd></>}
        </dl>
      </div>
      {pending && (
        <div className="a-note warn"><Icon id="i-clock" /><span>Batal otomatis bila belum disetujui pada {fdate(addDays(v.effective_from, -1))} pukul 23.59.</span></div>
      )}
    </Drawer>
  );
}

// ---------- versi baru (A-19.2) ----------

// Format Indonesia: titik pemisah ribuan boleh, koma desimal maksimal 2 angka (mis. 5.000.000 atau 2500,50).
const RP_RE = /^([0-9]{1,3}(\.[0-9]{3})+|[0-9]{1,16})(,[0-9]{1,2})?$/;
const norm = (s: string) => s.trim().replace(/\./g, "").replace(",", ".");
const toInput = (v: string | null | undefined) =>
  v == null || v === "" ? "" : new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 }).format(Number(v));

function NewVersion({ program, base, next, onAuth, onClose, onDone }: {
  program: Program; base: Version | null; next: number; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: (queued: boolean) => void;
}) {
  const { CATEGORY, ACTIVE: CATS } = useCats();
  const draft = program.status === "DRAFT";
  const [from, setFrom] = useState(draft ? program.effective_from : "");
  const [general, setGeneral] = useState(toInput(base?.general_rupiah_per_point));
  const [edited, setCats] = useState<Record<string, string>>({});
  // Nilai awal dari versi dasar; kategori yang dimuat belakangan tetap mendapat nilainya.
  const cats = useMemo(() => Object.fromEntries(CATS.map((c) => [c, edited[c] ?? toInput(base?.categories[c])])) as Record<string, string>,
    [CATS, edited, base]);
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const sub = useSubmit(`${PROG_BASE}/${program.id}/rule-versions`, onAuth, "POST", poinErr);

  const localPct = (v: string, req: boolean) => (touched ? localPctNow(v, req) : undefined);
  const ge = sub.fields.general_rupiah_per_point ?? localPct(general, true);
  const re = sub.fields.reason ?? reasonErr(reason.trim(), touched);
  const fe = sub.fields.effective_from ?? (touched && !from ? "REQUIRED" : undefined);

  // Contoh dampak dihitung dari nilai yang diisi (A-19.2), pada kategori pertama yang berubah. Pola tabungan:
  // total faktur dibagi Rupiah per poin, sisanya ditabung.
  const example = useMemo(() => {
    const g = RP_RE.test(general.trim()) && Number(norm(general)) > 0 ? norm(general) : null;
    if (!g) return null;
    const pts = (r: string) => num.format(Math.floor(EXAMPLE / Number(r)));
    const money = `Rp${num.format(EXAMPLE)}`;
    if (!base) {
      const rest = EXAMPLE - Math.floor(EXAMPLE / Number(g)) * Number(g);
      return <>Contoh total faktur {money}: <b>{pts(g)} poin</b>{rest > 0 ? <>, sisa {rpText(String(rest))} ditabung untuk faktur berikutnya</> : null}.</>;
    }
    for (const c of CATS) {
      const nv = cats[c].trim() ? (RP_RE.test(cats[c].trim()) && Number(norm(cats[c])) > 0 ? norm(cats[c]) : null) : g;
      const ov = effective(base, c);
      if (nv && ov && Number(nv) !== Number(ov)) return <>Contoh total faktur {money} dari {CATEGORY[c]}: <b>{pts(ov)} → {pts(nv)} poin</b>.</>;
    }
    if (base.general_rupiah_per_point && Number(g) !== Number(base.general_rupiah_per_point)) {
      return <>Contoh total faktur {money} yang belum diklaim: <b>{pts(base.general_rupiah_per_point)} → {pts(g)} poin</b>.</>;
    }
    return null;
  }, [general, cats, base, CATS, CATEGORY]);

  async function submit() {
    setTouched(true);
    const bad = !from || !!localPctNow(general, true) || CATS.some((c) => !!localPctNow(cats[c], false)) || reason.trim().length < 5;
    if (bad) return;
    const body = {
      effective_from: from, general_rupiah_per_point: norm(general), reason: reason.trim(),
      categories: Object.fromEntries(CATS.map((c) => [c, cats[c].trim() ? norm(cats[c]) : null])),
    };
    const r = await sub.send(body);
    if (r.ok) onDone(!draft);
  }

  return (
    <Drawer label={draft ? "Versi pertama aturan poin" : "Versi baru aturan poin"} title={draft ? "Versi pertama aturan poin" : `Versi ${next} aturan poin`} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" disabled={sub.sending} onClick={submit}>{sub.sending ? "Mengirim…" : draft ? "Simpan versi" : "Ajukan versi"}</button>
      </>}>
      {sub.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{sub.error}</span></div>}
      <div className="a-field">
        <label htmlFor="rv-f">Berlaku untuk faktur bertanggal mulai <span className="req">*</span></label>
        <div className={"a-in" + (fe ? " err" : "")} style={{ width: 220 }}>
          <Icon id="i-calendar" />
          <input id="rv-f" type="date" value={from} min={draft ? undefined : tomorrow()} disabled={draft} onChange={(e) => setFrom(e.target.value)} />
        </div>
        <Hint code={fe} text={draft
          ? "Versi pertama selalu berlaku sejak tanggal mulai program, agar tidak ada faktur dalam periode program tanpa aturan."
          : `Paling cepat besok (${fdate(tomorrow())}).${base ? ` Faktur sebelum tanggal ini tetap memakai versi ${base.version_no}.` : ""}`} />
      </div>
      <div className="a-sec">
        <span className="a-xs">Rupiah per 1 poin</span>
        <div className="p-pin">
          <RpField id="rv-g" label={<>Umum <small>· belum diklaim</small></>} req value={general} onChange={setGeneral} err={ge} />
          {CATS.map((c) => (
            <RpField key={c} id={`rv-${c}`} label={CATEGORY[c]} value={cats[c]} onChange={(v) => setCats((x) => ({ ...x, [c]: v }))}
              err={sub.fields[`categories.${c}`] ?? localPct(cats[c], false)} />
          ))}
        </div>
        <p className="a-sm mt8 fs13">Kosongkan untuk memakai nilai umum. Contoh pengisian: 5.000.000.</p>
      </div>
      {example && <div className="a-note info"><Icon id="i-info" /><span>{example}</span></div>}
      <div className="a-field">
        <label htmlFor="rv-r">Alasan <span className="req">*</span></label>
        <div className={"a-in area" + (re ? " err" : "")} style={{ minHeight: 52 }}>
          <textarea id="rv-r" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} onBlur={() => setTouched(true)} />
        </div>
        <Hint code={re} text="5–500 karakter · tercatat di audit log" />
      </div>
      <div className="a-note info"><Icon id="i-shield" /><span>{draft
        ? "Disimpan langsung karena program masih draf. Persetujuan kedua terjadi saat program diajukan berlaku."
        : "Diteruskan ke admin lain dengan izin persetujuan aturan poin. Versi berlaku setelah disetujui."}</span></div>
    </Drawer>
  );
}

function localPctNow(v: string, req: boolean): string | undefined {
  if (!v.trim()) return req ? "REQUIRED" : undefined;
  if (!RP_RE.test(v.trim())) return "INVALID_FORMAT";
  return Number(norm(v)) <= 0 ? "OUT_OF_RANGE" : undefined;
}

function RpField({ id, label, value, onChange, err, req }: {
  id: string; label: React.ReactNode; value: string; onChange: (v: string) => void; err?: string; req?: boolean;
}) {
  return (
    <div className="a-field">
      <label htmlFor={id}>{label}{req && <> <span className="req">*</span></>}</label>
      <div className="p-num rp">
        <span>Rp</span>
        <div className={"a-in" + (err ? " err" : "")}>
          <input id={id} inputMode="decimal" value={value} placeholder={req ? "" : "ikut umum"} onChange={(e) => onChange(e.target.value)} />
        </div>
      </div>
      <Hint code={err} />
    </div>
  );
}
