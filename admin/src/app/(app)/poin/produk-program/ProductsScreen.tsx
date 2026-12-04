"use client";

// A-20 Produk program dan customer dikecualikan (dokumen 28 §A-20, dokumen 32). Item dan customer diambil dari
// Accurate dan tidak diubah di sini. Petunjuk "nama sama" berasal dari data produk program database lain dalam data
// scope admin (PP-6), tanpa kata kunci merek di kode; keputusan tetap di admin.
import Link from "next/link";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { request } from "@/lib/client/api";
import {
  Drawer, EmptyCard, errText, fdate, fdty, FilterSelect, Frame, Hint, num, type Option, reasonErr, type Toast, useAuthFail,
  useSubmit, useToast,
} from "../../accurate/common";
import {
  addDays, approvalHref, type Customer, type Excluded, type Item, lastDay, NoProgram, notifyApprovals, PendingNote, poinErr,
  PROG_BASE, type ProductRow, type Products, ProgramPicker, tomorrow, usePrograms,
} from "../common";
import { SkeletonRows, SkeletonCard } from "@/components/ui";

type Tab = "PRODUCTS" | "EXCLUDED" | "HISTORY";
type Can = { products: boolean; editProducts: boolean; excluded: boolean; editExcluded: boolean; approvals: boolean; programs: boolean };

const EX_BASE = "/api/bff/excluded-customers";

export function ProductsScreen({ initialDb, initialProgram, initialTab, can, pageTabs }: {
  initialDb: string | null; initialProgram: string | null; initialTab: Tab; can: Can; pageTabs?: React.ReactNode;
}) {
  const fail = useAuthFail();
  // Produk program milik satu program (bisa draf); customer dikecualikan dan riwayat hanya per database.
  const progs = usePrograms(fail, initialProgram);
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [toastEl, setToast] = useToast();
  const [db, setDb] = useState<string>(() => initialDb ?? "");
  const [tab, setTab] = useState<Tab>(initialTab === "PRODUCTS" && !can.products ? "EXCLUDED" : initialTab);
  const [counts, setCounts] = useState<{ products?: number; excluded?: number }>({});
  const [adding, setAdding] = useState(false);

  // Database bawaan: dari tautan (?database_id=), lalu cakupan top bar, lalu database pertama dalam data scope.
  useEffect(() => {
    setDb((cur) => (cur && dbs.some((d) => d.database_id === cur) ? cur : scope ?? dbs[0]?.database_id ?? ""));
  }, [scope, dbs]);
  useEffect(() => setCounts({}), [db]);
  const onProducts = useCallback((n: number) => setCounts((c) => (c.products === n ? c : { ...c, products: n })), []);
  const onExcluded = useCallback((n: number) => setCounts((c) => (c.excluded === n ? c : { ...c, excluded: n })), []);

  const dbOpts = useMemo<Option<string>[]>(() => dbs.map((d) => [d.database_id, d.name] as Option<string>), [dbs]);
  const dbName = dbs.find((d) => d.database_id === db)?.name ?? "";

  const tabs: [Tab, string, number | undefined][] = [
    ...(can.products ? [["PRODUCTS", "Produk program", counts.products] as [Tab, string, number | undefined]] : []),
    ...(can.excluded ? [["EXCLUDED", "Customer dikecualikan", counts.excluded] as [Tab, string, number | undefined]] : []),
    ...(can.approvals && can.products ? [["HISTORY", "Riwayat", undefined] as [Tab, string, number | undefined]] : []),
  ];

  const head = (acts?: React.ReactNode) => (
    <><div className="a-pagehd">
      <div className="t">
        <h1 className="a-h1">Program poin</h1>
        <p className="a-sm">Item Accurate yang menghasilkan poin, diatur per database karena kode item berbeda di setiap database.</p>
      </div>
      {acts && <div className="a-acts">{acts}</div>}
    </div>{pageTabs}</>
  );

  if (!dbs.length) {
    return <div className="m-page">{head()}<EmptyCard title="Belum ada database dalam cakupan Anda" text="Produk program diatur per database Accurate yang aktif. Database muncul di sini setelah diaktifkan dan masuk ke data scope Anda." /></div>;
  }

  return (
    <div className="m-page" style={{ display: "flex", flexDirection: "column" }}>
      {head(tab === "EXCLUDED" && can.editExcluded
        ? <button type="button" className="a-btn pri" onClick={() => setAdding(true)}><Icon id="i-plus" />Kecualikan customer</button>
        : undefined)}
      <div className="a-filters mb12">
        <FilterSelect label="Database" value={db} options={dbOpts} onChange={setDb} />
        {tab === "PRODUCTS" && progs.list && <ProgramPicker list={progs.list} value={progs.pick} onChange={progs.setPick} />}
      </div>
      <div className="a-tabs" role="tablist" aria-label="Bagian">
        {tabs.map(([v, t, n]) => (
          <button key={v} type="button" role="tab" aria-selected={tab === v} onClick={() => setTab(v)}>
            {t}{n != null && <span className="n">{num.format(n)}</span>}
          </button>
        ))}
      </div>
      {db && tab === "PRODUCTS" && (
        <ProductsTab key={`${db}:${progs.pick}`} db={db} dbName={dbName} can={can} progs={progs} onAuth={fail} setToast={setToast} onCount={onProducts} />
      )}
      {db && tab === "EXCLUDED" && (
        <ExcludedTab key={db} db={db} dbName={dbName} canEdit={can.editExcluded} adding={adding} onAdding={setAdding} onAuth={fail} setToast={setToast}
          onCount={onExcluded} />
      )}
      {db && tab === "HISTORY" && <HistoryTab key={db} db={db} onAuth={fail} />}
      {toastEl}
    </div>
  );
}

// ---------- produk program (A-20.1–A-20.3) ----------

function ProductsTab({ db, dbName, can, progs, onAuth, setToast, onCount }: {
  db: string; dbName: string; can: Can; progs: ReturnType<typeof usePrograms>; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void;
  onCount: (n: number) => void;
}) {
  const { program, error: perr, loading } = progs;
  const [data, setData] = useState<Products | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [tick, setTick] = useState(0);
  const [picking, setPicking] = useState<boolean | null>(null);

  useEffect(() => {
    if (!program) return;
    let live = true;
    request<{ data: Products }>("GET", `${PROG_BASE}/${program.id}/eligible-products?database_id=${db}`)
      .then((r) => { if (live) { setData(r.data); setErr(null); } })
      .catch((e) => { if (live && !onAuth(e)) setErr(errText(e)); });
    return () => { live = false; };
  }, [program, db, onAuth, tick]);

  const open = useMemo(() => (data?.items ?? []).filter((r) => !r.effective_to), [data]);
  useEffect(() => { if (data) onCount(open.length); }, [data, open.length, onCount]);

  const editable = can.editProducts && !!program && program.status !== "ENDED" && !data?.pending_change;
  // Pertama kali untuk database ini: daftar pilih langsung terbuka (A-20.1).
  useEffect(() => {
    if (data && picking === null) setPicking(editable && open.length === 0);
  }, [data, editable, open.length, picking]);

  if (perr && !program) return <EmptyCard icon="i-alert" title="Program tidak bisa dimuat" text={perr} />;
  if (loading) return <SkeletonCard lines={4} label="Memuat program…" />;
  if (!program) return <NoProgram canEdit={can.programs && can.editProducts} />;
  if (err) return <EmptyCard icon="i-alert" title="Produk program tidak bisa dimuat" text={err} />;
  if (!data) return <SkeletonCard lines={4} label="Memuat produk program…" />;

  const pending = data.pending_change;
  const rows = [...data.items].sort((a, b) => Number(!!a.effective_to) - Number(!!b.effective_to) || a.name.localeCompare(b.name));

  return (
    <div className="c-col" style={{ flex: 1, minHeight: 0 }}>
      <p className="a-sm m0">{program.name}{program.status === "DRAFT" ? " (draf)" : ""}</p>
      {pending && (
        <PendingNote p={pending} text={<><b>Perubahan produk program {dbName} menunggu persetujuan.</b> {pending.summary} · diajukan {pending.maker.name}, {fdty(pending.created_at)}.</>} />
      )}
      {!pending && open.length === 0 && data.first_configuration && (
        program.status === "DRAFT"
          ? <div className="a-note info"><Icon id="i-info" /><span><b>Belum ada produk program di {dbName} untuk program draf ini.</b> Produk program boleh disiapkan sekarang atau setelah program berlaku.</span></div>
          : <div className="a-note warn"><Icon id="i-hourglass" /><span><b>Belum ada produk program di {dbName}.</b> Poin database ini dijeda sampai produk programnya disetujui dan perhitungan poin dinyalakan di Database.</span></div>
      )}
      {!picking && !data.first_configuration && (
        <div className="a-note info"><Icon id="i-info" /><span>Perubahan berlaku untuk faktur mulai tanggal yang dipilih. Faktur sebelumnya tetap dihitung dengan produk program pada tanggal fakturnya.</span></div>
      )}
      {picking ? (
        <Picker db={db} dbName={dbName} data={data} open={open} programId={program.id} onAuth={onAuth}
          onCancel={open.length ? () => setPicking(false) : undefined}
          onDone={() => { setPicking(false); notifyApprovals(); setToast({ text: "Produk program diajukan. Berlaku setelah disetujui admin kedua." }); setTick((n) => n + 1); }} />
      ) : (
        <section className="a-card" style={{ overflow: "hidden" }}>
          <div className="a-tbl-ft" style={{ boxShadow: "none" }}>
            <span>{num.format(open.length)} produk program{rows.length > open.length ? ` · ${num.format(rows.length - open.length)} periode berakhir` : ""}</span>
            <span className="a-sp" />
            {can.editProducts && program.status !== "ENDED" && (
              <button type="button" className="a-btn sec sm" disabled={!editable} title={pending ? "Masih ada perubahan yang menunggu persetujuan" : undefined}
                onClick={() => setPicking(true)}>{open.length ? "Ubah produk program" : "Pilih produk program"}</button>
            )}
          </div>
          {rows.length === 0 ? (
            <div className="a-empty"><h3>Belum ada produk program</h3><p>Item yang dipilih dan disetujui untuk database ini tampil di sini, termasuk periode yang sudah berakhir.</p></div>
          ) : (
            <div className="a-tbl-wrap">
              <table className="a-tbl c-tbl">
                <thead><tr><th>Kode item</th><th>Nama item di Accurate</th><th>Berlaku untuk faktur bertanggal</th><th>Status</th></tr></thead>
                <tbody>{rows.map((r) => <ProductLine key={`${r.id}:${r.effective_from}`} r={r} />)}</tbody>
              </table>
            </div>
          )}
          {rows.length > 0 && <div className="a-tbl-ft"><span>Item yang dihentikan tetap tampil sebagai riwayat. Konfigurasi tidak pernah dihapus.</span></div>}
        </section>
      )}
    </div>
  );
}

function ProductLine({ r }: { r: ProductRow }) {
  const end = lastDay(r.effective_to);
  const flag = r.deleted_in_source ? "dihapus di Accurate" : r.suspended ? "ditangguhkan di Accurate" : null;
  return (
    <tr>
      <td><span className="a-mono">{r.item_no ?? "—"}</span></td>
      <td><b>{r.name}</b>{flag && <span className="sub c-zero">{flag}</span>}</td>
      <td className="nw">{end ? `${fdate(r.effective_from)} – ${fdate(end)}` : `Sejak ${fdate(r.effective_from)}`}</td>
      <td>
        {r.status === "ACTIVE" && <span className="a-st ok"><Icon id="i-check" />Berlaku</span>}
        {r.status === "SCHEDULED" && <span className="m-st"><span className="a-st neu"><Icon id="i-calendar" />Terjadwal</span>{r.created_by && <span className="sub c-zero">ditambah · {r.created_by.name}</span>}</span>}
        {r.status === "ENDED" && <span className="m-st"><span className="a-st neu"><Icon id="i-clock" />Berakhir</span>{r.ended_by && <span className="sub c-zero">dihentikan · {r.ended_by.name}</span>}</span>}
        {r.status === "ACTIVE" && r.effective_to && <span className="sub c-zero">berakhir {fdate(end)}</span>}
      </td>
    </tr>
  );
}

const SHOW: Option<"ALL" | "SEL">[] = [["ALL", "Semua item"], ["SEL", "Yang dipilih"]];
const SUSP: Option<"" | "1">[] = [["", "Disembunyikan"], ["1", "Ditampilkan"]];

function Picker({ db, dbName, data, open, programId, onAuth, onCancel, onDone }: {
  db: string; dbName: string; data: Products; open: ProductRow[]; programId: string; onAuth: (e: unknown) => boolean;
  onCancel?: () => void; onDone: () => void;
}) {
  const [q, setQ] = useState("");
  const [qd, setQd] = useState("");
  const [show, setShow] = useState<"ALL" | "SEL">("ALL");
  const [cat, setCat] = useState("");
  const [susp, setSusp] = useState<"" | "1">("");
  const [items, setItems] = useState<Item[] | null>(null);
  const [next, setNext] = useState<string | null>(null);
  const [total, setTotal] = useState(0);
  const [err, setErr] = useState<string | null>(null);
  const [more, setMore] = useState(false);
  const [checked, setChecked] = useState<Set<number>>(() => new Set(open.map((r) => r.id)));
  const [confirm, setConfirm] = useState(false);
  const [cats, setCats] = useState<string[]>([]);
  const seen = useRef(new Map<number, { item_no: string | null; name: string }>(open.map((r) => [r.id, { item_no: r.item_no, name: r.name }])));

  useEffect(() => { const t = setTimeout(() => setQd(q.trim()), 300); return () => clearTimeout(t); }, [q]);

  const url = useCallback((cursor?: string) => {
    const u = new URLSearchParams({ database_id: db, limit: "200" });
    if (qd) u.set("q", qd);
    if (cat) u.set("category", cat);
    if (susp) u.set("include_suspended", "true");
    if (cursor) u.set("cursor", cursor);
    return `/api/bff/accurate-items?${u}`;
  }, [db, qd, cat, susp]);

  useEffect(() => {
    let live = true;
    setItems(null);
    request<{ data: Item[]; meta: { next_cursor: string | null; total: number } }>("GET", url())
      .then((r) => {
        if (!live) return;
        setItems(r.data); setNext(r.meta.next_cursor); setTotal(r.meta.total); setErr(null);
        r.data.forEach((i) => seen.current.set(i.id, { item_no: i.item_no, name: i.name }));
        // Pilihan kategori dari item yang sudah dimuat (data Accurate), bukan daftar tetap.
        if (!cat) setCats((c) => Array.from(new Set([...c, ...r.data.map((i) => i.category_name).filter((x): x is string => !!x)])).sort());
      })
      .catch((e) => { if (live && !onAuth(e)) setErr(errText(e)); });
    return () => { live = false; };
  }, [url, cat, onAuth]);

  async function loadMore() {
    if (!next) return;
    setMore(true);
    try {
      const r = await request<{ data: Item[]; meta: { next_cursor: string | null; total: number } }>("GET", url(next));
      r.data.forEach((i) => seen.current.set(i.id, { item_no: i.item_no, name: i.name }));
      setItems((cur) => [...(cur ?? []), ...r.data]);
      setNext(r.meta.next_cursor);
    } catch (e) {
      if (!onAuth(e)) setErr(errText(e));
    } finally {
      setMore(false);
    }
  }

  const before = useMemo(() => new Set(open.map((r) => r.id)), [open]);
  const add = [...checked].filter((id) => !before.has(id));
  const remove = [...before].filter((id) => !checked.has(id));
  const visible = (items ?? []).filter((i) => show === "ALL" || checked.has(i.id));
  const allOn = visible.length > 0 && visible.every((i) => checked.has(i.id));
  const someOn = visible.some((i) => checked.has(i.id));
  const toggle = (id: number) => setChecked((s) => { const n = new Set(s); if (n.has(id)) n.delete(id); else n.add(id); return n; });
  const toggleAll = () => setChecked((s) => {
    const n = new Set(s);
    visible.forEach((i) => (allOn ? n.delete(i.id) : n.add(i.id)));
    return n;
  });
  const catOpts: Option<string>[] = [["", "Semua"], ...cats.map((c) => [c, c] as Option<string>)];

  return (
    <section className="a-card" style={{ flex: 1, minHeight: 320, display: "flex", flexDirection: "column" }}>
      <div style={{ padding: "12px 14px 0" }}>
        <div className="a-filters mb12">
          <div className="a-in" style={{ width: 240 }}>
            <Icon id="i-search" />
            <input value={q} placeholder="Cari kode atau nama item" aria-label="Cari kode atau nama item" onChange={(e) => setQ(e.target.value)} />
          </div>
          <FilterSelect label="Tampilkan" value={show} options={SHOW} onChange={setShow} />
          <FilterSelect label="Kategori item" value={cat} options={catOpts} onChange={setCat} />
          <FilterSelect label="Item ditangguhkan" value={susp} options={SUSP} onChange={setSusp} />
        </div>
      </div>
      {err && <div className="a-note err" role="alert" style={{ margin: "0 14px 12px" }}><Icon id="i-alert" /><span>{err}</span></div>}
      <div className="a-tbl-wrap" style={{ flex: 1, minHeight: 0 }}>
        <table className="a-tbl c-tbl">
          <thead><tr>
            <th style={{ width: 44 }}>
              <input type="checkbox" className="p-cbx" aria-label="Pilih semua yang tampil" checked={allOn}
                ref={(el) => { if (el) el.indeterminate = !allOn && someOn; }} onChange={toggleAll} disabled={!visible.length} />
            </th>
            <th>Kode item</th><th>Nama item di Accurate</th><th>Kategori item</th><th>Petunjuk</th>
          </tr></thead>
          <tbody>
            {!items && <SkeletonRows cols={5} label="Memuat item…" />}
            {items && visible.length === 0 && <tr><td colSpan={5} className="c-zero">{show === "SEL" ? "Belum ada item yang dipilih." : "Tidak ada item yang cocok."}</td></tr>}
            {visible.map((i) => {
              const on = checked.has(i.id);
              return (
                <tr key={i.id} className={on ? "sel" : undefined} onClick={() => toggle(i.id)} style={{ cursor: "pointer" }}>
                  <td><input type="checkbox" className="p-cbx" checked={on} aria-label={`Pilih ${i.name}`} onChange={() => toggle(i.id)} onClick={(e) => e.stopPropagation()} /></td>
                  <td><span className="a-mono">{i.item_no ?? "—"}</span></td>
                  <td><b>{i.name}</b>{(i.suspended || i.deleted_in_source) && <span className="sub c-zero">{i.deleted_in_source ? "dihapus di Accurate" : "ditangguhkan di Accurate"}</span>}</td>
                  <td>{i.category_name ?? <span className="c-zero">—</span>}</td>
                  <td>{i.same_name_program_databases > 0
                    ? <span className="p-hint"><Icon id="i-check" />Nama sama dengan produk program di {i.same_name_program_databases} database lain</span>
                    : <span className="c-zero">—</span>}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
        {next && show === "ALL" && (
          <div className="ctr p12">
            <button type="button" className="a-btn sec sm" disabled={more} onClick={loadMore}>{more ? "Memuat…" : "Muat lebih banyak"}</button>
          </div>
        )}
      </div>
      <div className="p-bar">
        <span className="t"><b>{num.format(checked.size)} item dipilih</b> dari {num.format(total)} item{susp ? "" : " aktif"} di database ini
          {(add.length > 0 || remove.length > 0) && ` · ${[add.length && `${add.length} ditambah`, remove.length && `${remove.length} dihentikan`].filter(Boolean).join(", ")}`}</span>
        {onCancel && <button type="button" className="a-btn gho" onClick={onCancel}>Batal</button>}
        <button type="button" className="a-btn pri" disabled={!add.length && !remove.length} onClick={() => setConfirm(true)}>Ajukan produk program</button>
      </div>
      {confirm && (
        <ConfirmDialog db={db} dbName={dbName} data={data} programId={programId} add={add} remove={remove} names={seen.current}
          onAuth={onAuth} onClose={() => setConfirm(false)} onDone={() => { setConfirm(false); onDone(); }} />
      )}
    </section>
  );
}

function ConfirmDialog({ db, dbName, data, programId, add, remove, names, onAuth, onClose, onDone }: {
  db: string; dbName: string; data: Products; programId: string; add: number[]; remove: number[];
  names: Map<number, { item_no: string | null; name: string }>; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void;
}) {
  const first = data.first_configuration;
  const min = first ? data.earliest_effective_from : tomorrow();
  const [from, setFrom] = useState(min);
  const [note, setNote] = useState("");
  const [touched, setTouched] = useState(false);
  const sub = useSubmit(`${PROG_BASE}/${programId}/eligible-products/changes`, onAuth, "POST", poinErr);
  const ne = sub.fields.note ?? reasonErr(note.trim(), touched);
  const fe = sub.fields.effective_from;
  const listErr = sub.fields.add ?? sub.fields.remove;

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (!from || note.trim().length < 5) return;
    const r = await sub.send({ database_id: db, add, remove, effective_from: from, note: note.trim() });
    if (r.ok) onDone();
  }
  const line = (id: number, sign: string) => {
    const n = names.get(id);
    return <li key={id}><span className="a-mono">{n?.item_no ?? id}</span><span className="f1">{n?.name ?? ""}</span><span className="c-zero">{sign}</span></li>;
  };

  return (
    <form onSubmit={submit}>
      <Frame title={`Ajukan produk program ${dbName}?`} width={580} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn pri" disabled={sub.sending}>{sub.sending ? "Mengajukan…" : "Ajukan"}</button>
      </>}>
        <ul className="p-list">
          {add.map((id) => line(id, "ditambah"))}
          {remove.map((id) => line(id, "dihentikan"))}
        </ul>
        {listErr && <Hint code={listErr} />}
        {sub.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{sub.error}</span></div>}
        <div className="a-field">
          <label htmlFor="pp-f">Berlaku untuk faktur bertanggal mulai <span className="req">*</span></label>
          <div className={"a-in" + (fe ? " err" : "")} style={{ width: 220 }}>
            <Icon id="i-calendar" /><input id="pp-f" type="date" value={from} min={min} onChange={(e) => setFrom(e.target.value)} />
          </div>
          <Hint code={fe} text={first
            ? `Pertama kali untuk database ini, jadi boleh mundur sampai tanggal mulai program (${fdate(data.earliest_effective_from)}).`
            : `Paling cepat besok (${fdate(tomorrow())}). Faktur sebelum tanggal ini tetap memakai produk program sebelumnya.`} />
        </div>
        <ul className="b-imp">
          {first && <li><Icon id="i-receipt" /><span>Setelah disetujui, langkah terakhir adalah <b>Aktifkan perhitungan poin</b> di Database. Saat itu faktur yang sudah masuk dihitung sekali.</span></li>}
          <li><Icon id="i-info" /><span>Item lain tidak menghasilkan poin. Item baru di Accurate tidak ikut otomatis.</span></li>
        </ul>
        <div className="a-field">
          <label htmlFor="pp-n">Catatan <span className="req">*</span></label>
          <div className={"a-in area" + (ne ? " err" : "")} style={{ minHeight: 52 }}>
            <textarea id="pp-n" value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} onBlur={() => setTouched(true)} />
          </div>
          <Hint code={ne} text="5–500 karakter · diteruskan ke approver kedua" />
        </div>
        <div className="a-note info"><Icon id="i-shield" /><span>Diteruskan ke admin lain dengan izin persetujuan produk program.</span></div>
      </Frame>
    </form>
  );
}

// ---------- customer dikecualikan (A-20.4) ----------

function ExcludedTab({ db, dbName, canEdit, adding, onAdding, onAuth, setToast, onCount }: {
  db: string; dbName: string; canEdit: boolean; adding: boolean; onAdding: (v: boolean) => void; onAuth: (e: unknown) => boolean;
  setToast: (t: Toast) => void; onCount: (n: number) => void;
}) {
  const [rows, setRows] = useState<Excluded[] | null>(null);
  const [total, setTotal] = useState(0);
  const [err, setErr] = useState<string | null>(null);
  const [tick, setTick] = useState(0);
  const [ending, setEnding] = useState<Excluded | null>(null);
  const [cancelling, setCancelling] = useState<Excluded | null>(null);

  useEffect(() => {
    let live = true;
    request<{ data: Excluded[]; meta: { total: number } }>("GET", `${EX_BASE}?database_id=${db}&page_size=100`)
      .then((r) => { if (live) { setRows(r.data); setTotal(r.meta.total); setErr(null); } })
      .catch((e) => { if (live && !onAuth(e)) setErr(errText(e)); });
    return () => { live = false; };
  }, [db, onAuth, tick]);
  useEffect(() => { if (rows) onCount(rows.filter((r) => r.status === "ACTIVE" || r.status === "SCHEDULED").length); }, [rows, onCount]);

  const changed = (text: string) => { setToast({ text }); setTick((n) => n + 1); };

  return (
    <>
      <p className="a-sm" style={{ margin: "0 0 12px" }}>Customer yang fakturnya tidak menghasilkan poin di {dbName}. Berlaku langsung dengan alasan dan audit, tanpa persetujuan kedua.</p>
      {err ? <EmptyCard icon="i-alert" title="Customer dikecualikan tidak bisa dimuat" text={err} /> : (
        <section className="a-card" style={{ overflow: "hidden" }}>
          {rows && rows.length === 0 ? (
            <div className="a-empty">
              <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-receipt" /></svg>
              <h3>Belum ada customer yang dikecualikan</h3>
              <p>Semua customer {dbName} bisa menghasilkan poin dari produk program.</p>
            </div>
          ) : (
            <div className="a-tbl-wrap">
              <table className="a-tbl c-tbl">
                <thead><tr><th>Customer</th><th>Berlaku untuk faktur</th><th>Alasan</th><th>Oleh</th><th>Status</th>{canEdit && <th />}</tr></thead>
                <tbody>
                  {!rows && <SkeletonRows cols={6} label="Memuat…" />}
                  {rows?.map((r) => {
                    const end = lastDay(r.effective_to);
                    const cancelled = r.status === "CANCELLED";
                    return (
                      <tr key={r.id}>
                        <td><b>{r.customer_name ?? "—"}</b><span className="sub"><span className="a-mono">{r.customer_no ?? r.accurate_customer_id}</span>{r.linked_member && ` · ${r.linked_member.name}`}</span></td>
                        <td className="nw">{cancelled ? <>Tidak pernah berlaku<span className="sub c-zero">dijadwalkan {fdate(r.effective_from)}</span></>
                          : end ? `${fdate(r.effective_from)} – ${fdate(end)}` : `Sejak ${fdate(r.effective_from)}`}</td>
                        <td><span style={{ display: "block", maxWidth: 220, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }} title={r.reason}>{r.reason}</span>
                          {r.end_reason && <span className="sub c-zero" style={{ maxWidth: 220, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }} title={r.end_reason}>{cancelled ? "dibatalkan" : "diakhiri"}: {r.end_reason}</span>}</td>
                        <td className="nw">{r.created_by?.name ?? "—"}{r.ended_by && <span className="sub c-zero">{cancelled ? "dibatalkan" : "diakhiri"} {r.ended_by.name}</span>}</td>
                        <td>{r.status === "ACTIVE" ? <span className="a-st ok"><Icon id="i-check" />Berlaku</span>
                          : r.status === "SCHEDULED" ? <span className="a-st neu"><Icon id="i-calendar" />Terjadwal</span>
                            : cancelled ? <span className="a-st neu"><Icon id="i-x" />Dibatalkan</span>
                              : <span className="a-st neu"><Icon id="i-clock" />Berakhir</span>}</td>
                        {canEdit && <td className="n nw"><span style={{ display: "inline-flex", gap: 4 }}>
                          {(r.status === "ACTIVE" || r.status === "SCHEDULED") && !r.effective_to &&
                            <button type="button" className="a-btn gho sm" onClick={() => setEnding(r)}>Akhiri…</button>}
                          {r.status === "SCHEDULED" &&
                            <button type="button" className="a-btn gho sm" onClick={() => setCancelling(r)}>Batalkan…</button>}
                        </span></td>}
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
          {rows && total > rows.length && <div className="a-tbl-ft"><span>Menampilkan {rows.length} dari {num.format(total)}</span></div>}
        </section>
      )}
      {adding && <ExcludeDrawer db={db} dbName={dbName} onAuth={onAuth} onClose={() => onAdding(false)}
        onDone={(name) => { onAdding(false); changed(`${name} dikecualikan dari poin di ${dbName}.`); }} />}
      {ending && <EndDialog r={ending} onAuth={onAuth} onClose={() => setEnding(null)}
        onDone={() => { const n = ending.customer_name ?? "Customer"; setEnding(null); changed(`Pengecualian ${n} diakhiri.`); }} />}
      {cancelling && <CancelExclusionDialog r={cancelling} onAuth={onAuth} onClose={() => setCancelling(null)}
        onDone={() => { const n = cancelling.customer_name ?? "Customer"; setCancelling(null); changed(`Pengecualian ${n} dibatalkan dan tidak akan berlaku.`); }} />}
    </>
  );
}

function ExcludeDrawer({ db, dbName, onAuth, onClose, onDone }: {
  db: string; dbName: string; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: (name: string) => void;
}) {
  const [q, setQ] = useState("");
  const [found, setFound] = useState<Customer[] | null>(null);
  const [ferr, setFerr] = useState<string | null>(null);
  const [pick, setPick] = useState<Customer | null>(null);
  const [from, setFrom] = useState(tomorrow());
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const sub = useSubmit(EX_BASE, onAuth, "POST", poinErr);

  useEffect(() => {
    const t = q.trim();
    if (t.length < 2) { setFound(null); return; }
    let live = true;
    const h = setTimeout(() => {
      request<{ data: Customer[] }>("GET", `/api/bff/accurate-customers?database_id=${db}&limit=20&q=${encodeURIComponent(t)}`)
        .then((r) => { if (live) { setFound(r.data); setFerr(null); } })
        .catch((e) => { if (live && !onAuth(e)) setFerr(errText(e)); });
    }, 300);
    return () => { live = false; clearTimeout(h); };
  }, [q, db, onAuth]);

  const re = sub.fields.reason ?? reasonErr(reason.trim(), touched);
  const ce = sub.fields.accurate_customer_id ?? (touched && !pick ? "REQUIRED" : undefined);

  async function submit() {
    setTouched(true);
    if (!pick || !from || reason.trim().length < 5) return;
    const r = await sub.send({ database_id: db, accurate_customer_id: pick.id, effective_from: from, reason: reason.trim() });
    if (r.ok) onDone(pick.name);
  }

  return (
    <Drawer label="Kecualikan customer" title="Kecualikan customer" onClose={onClose} foot={<>
      <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
      <button type="button" className="a-btn pri" disabled={sub.sending} onClick={submit}>{sub.sending ? "Menyimpan…" : "Kecualikan"}</button>
    </>}>
      {sub.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{sub.error}</span></div>}
      <div className="a-field">
        <label htmlFor="ex-q">Customer <span className="req">*</span></label>
        {pick ? (
          <div className="p-pick">
            <Icon id="i-user" />
            <span className="t">{pick.name}<small><span className="a-mono">{pick.customer_no ?? pick.id}</span>{pick.category_name ? ` · ${pick.category_name}` : ""}</small></span>
            <button type="button" className="a-btn gho sm" onClick={() => setPick(null)}>Ganti</button>
          </div>
        ) : (
          <>
            <div className={"a-in" + (ce ? " err" : "")}>
              <Icon id="i-search" />
              <input id="ex-q" value={q} autoFocus placeholder="Cari kode atau nama customer" onChange={(e) => setQ(e.target.value)} />
            </div>
            {ferr && <span className="hint err"><Icon id="i-alert" />{ferr}</span>}
            {found && (
              <ul className="p-res" role="listbox" aria-label="Hasil pencarian customer">
                {found.length === 0 && <li style={{ padding: "8px 10px" }} className="a-sm">Tidak ada customer yang cocok di {dbName}.</li>}
                {found.map((c) => (
                  <li key={c.id}>
                    <button type="button" disabled={c.excluded_now} onClick={() => setPick(c)}>
                      {c.name}<small><span className="a-mono">{c.customer_no ?? c.id}</span>{c.suspended ? " · ditangguhkan" : ""}{c.excluded_now ? " · sudah dikecualikan" : ""}</small>
                    </button>
                  </li>
                ))}
              </ul>
            )}
            <Hint code={ce} text={found ? undefined : "Ketik minimal 2 huruf."} />
          </>
        )}
      </div>
      <div className="a-field">
        <label htmlFor="ex-f">Berlaku untuk faktur bertanggal mulai <span className="req">*</span></label>
        <div className={"a-in" + (sub.fields.effective_from ? " err" : "")} style={{ width: 220 }}>
          <Icon id="i-calendar" /><input id="ex-f" type="date" value={from} min={tomorrow()} onChange={(e) => setFrom(e.target.value)} />
        </div>
        <Hint code={sub.fields.effective_from} text="Paling cepat besok. Faktur sebelum tanggal ini tetap menghasilkan poin." />
      </div>
      {pick && (
        <ul className="b-imp">
          <li><Icon id="i-receipt" /><span>Faktur {pick.name} di {dbName} mulai {fdate(from)} <b>tidak menghasilkan poin</b>.</span></li>
          <li><Icon id="i-wallet" /><span>Poin dari faktur sebelum tanggal itu tidak berubah.</span></li>
        </ul>
      )}
      <div className="a-field">
        <label htmlFor="ex-r">Alasan <span className="req">*</span></label>
        <div className={"a-in area" + (re ? " err" : "")} style={{ minHeight: 52 }}>
          <textarea id="ex-r" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} onBlur={() => setTouched(true)} />
        </div>
        <Hint code={re} text="5–500 karakter · tercatat di audit log" />
      </div>
    </Drawer>
  );
}

function EndDialog({ r, onAuth, onClose, onDone }: { r: Excluded; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void }) {
  // Server menolak tanggal akhir yang tidak setelah tanggal mulai (BEFORE_START), jadi minimumnya mulai + 1 hari.
  const afterStart = addDays(r.effective_from, 1);
  const min = afterStart > tomorrow() ? afterStart : tomorrow();
  const [to, setTo] = useState(min);
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const sub = useSubmit(`${EX_BASE}/${r.id}/end`, onAuth, "POST", poinErr);
  const re = sub.fields.reason ?? reasonErr(reason.trim(), touched);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (!to || reason.trim().length < 5) return;
    const x = await sub.send({ effective_to: to, reason: reason.trim() });
    if (x.ok) onDone();
  }
  return (
    <form onSubmit={submit}>
      <Frame title={`Akhiri pengecualian ${r.customer_name ?? ""}?`} width={520} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn pri" disabled={sub.sending}>{sub.sending ? "Menyimpan…" : "Akhiri pengecualian"}</button>
      </>}>
        {sub.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{sub.error}</span></div>}
        <div className="a-field">
          <label htmlFor="ee-t">Faktur menghasilkan poin lagi mulai tanggal <span className="req">*</span></label>
          <div className={"a-in" + (sub.fields.effective_to ? " err" : "")} style={{ width: 220 }}>
            <Icon id="i-calendar" /><input id="ee-t" type="date" value={to} min={min} onChange={(e) => setTo(e.target.value)} />
          </div>
          <Hint code={sub.fields.effective_to} text={min === tomorrow() ? "Paling cepat besok. Faktur sebelum tanggal ini tetap tidak menghasilkan poin." : "Paling cepat sehari setelah pengecualian mulai. Faktur sebelum tanggal ini tetap tidak menghasilkan poin."} />
        </div>
        <div className="a-field">
          <label htmlFor="ee-r">Alasan <span className="req">*</span></label>
          <div className={"a-in area" + (re ? " err" : "")}>
            <textarea id="ee-r" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} onBlur={() => setTouched(true)} />
          </div>
          <Hint code={re} text="5–500 karakter · tercatat di audit log" />
        </div>
      </Frame>
    </form>
  );
}

// ---------- riwayat pengajuan ----------

function CancelExclusionDialog({ r, onAuth, onClose, onDone }: { r: Excluded; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void }) {
  // I3b2-9: hanya pengecualian Terjadwal; tidak ada DO yang pernah dievaluasi dengan pengecualian ini.
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const sub = useSubmit(`${EX_BASE}/${r.id}/cancel`, onAuth, "POST", poinErr);
  const re = sub.fields.reason ?? reasonErr(reason.trim(), touched);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (reason.trim().length < 5) return;
    const x = await sub.send({ reason: reason.trim() });
    if (x.ok) onDone();
  }
  return (
    <form onSubmit={submit}>
      <Frame title={`Batalkan pengecualian ${r.customer_name ?? ""}?`} width={520} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Kembali</button>
        <button type="submit" className="a-btn dan" disabled={sub.sending}>{sub.sending ? "Menyimpan…" : "Batalkan pengecualian"}</button>
      </>}>
        {sub.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{sub.error}</span></div>}
        <p className="a-sm m0">Pengecualian yang dijadwalkan mulai {fdate(r.effective_from)} tidak akan pernah berlaku. Faktur customer ini tetap menghasilkan poin seperti biasa. Pembatalan tercatat di audit log dan tidak bisa diurungkan; bila perlu, kecualikan lagi customer ini.</p>
        <div className="a-field">
          <label htmlFor="ce-r">Alasan pembatalan <span className="req">*</span></label>
          <div className={"a-in area" + (re ? " err" : "")}>
            <textarea id="ce-r" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} onBlur={() => setTouched(true)} />
          </div>
          <Hint code={re} text="5–500 karakter · tercatat di audit log" />
        </div>
      </Frame>
    </form>
  );
}

type ApprovalRow = { id: string; status: string; summary: string; maker: { name: string }; checker: { name: string } | null; created_at: string; decided_at: string | null };
const HIST_ST: Record<string, [string, string, string]> = {
  PENDING: ["wait", "i-hourglass", "Menunggu"], EXECUTED: ["ok", "i-check", "Disetujui"], REJECTED: ["err", "i-x", "Ditolak"], CANCELLED: ["neu", "i-x", "Dibatalkan"],
};

function HistoryTab({ db, onAuth }: { db: string; onAuth: (e: unknown) => boolean }) {
  const [rows, setRows] = useState<ApprovalRow[] | null>(null);
  const [err, setErr] = useState<string | null>(null);
  useEffect(() => {
    let live = true;
    request<{ data: ApprovalRow[] }>("GET", `/api/bff/approvals?action_type=ELIGIBLE_PRODUCTS_CHANGE&database_id=${db}&page_size=50`)
      .then((r) => { if (live) setRows(r.data); })
      .catch((e) => { if (live && !onAuth(e)) setErr(errText(e)); });
    return () => { live = false; };
  }, [db, onAuth]);
  if (err) return <EmptyCard icon="i-alert" title="Riwayat tidak bisa dimuat" text={err} />;
  return (
    <section className="a-card" style={{ overflow: "hidden" }}>
      {rows && rows.length === 0 ? (
        <div className="a-empty"><h3>Belum ada pengajuan produk program</h3><p>Setiap pengajuan perubahan produk program database ini, beserta keputusannya, tercatat di sini.</p></div>
      ) : (
        <div className="a-tbl-wrap">
          <table className="a-tbl c-tbl">
            <thead><tr><th>Diajukan</th><th>Ringkasan</th><th>Pengaju</th><th>Hasil</th></tr></thead>
            <tbody>
              {!rows && <SkeletonRows cols={4} label="Memuat…" />}
              {rows?.map((r) => {
                const [c, i, t] = HIST_ST[r.status] ?? ["neu", "i-info", r.status];
                return (
                  <tr key={r.id}>
                    <td className="nw">{fdty(r.created_at)}</td>
                    <td><Link href={approvalHref(r.id)} className="inh"><b style={{ whiteSpace: "normal" }}>{r.summary}</b></Link></td>
                    <td className="nw">{r.maker.name}</td>
                    <td><span className="m-st"><span className={"a-st " + c}><Icon id={i} />{t}</span>
                      {r.decided_at && <span className="sub c-zero">{r.checker?.name ? `${r.checker.name} · ` : ""}{fdate(r.decided_at)}</span>}</span></td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
