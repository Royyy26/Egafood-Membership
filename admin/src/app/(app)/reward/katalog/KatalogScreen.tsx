"use client";

// A-22 Katalog reward (dokumen 39): daftar reward per status, pencarian, filter kategori, dan stok rendah
// (ambang reward.low_stock_threshold di Konfigurasi sistem). Kategori dikelola di laci kanan. Klik baris membuka
// A-23 Form reward.
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { request } from "@/lib/client/api";
import { Drawer, EmptyCard, fdate, FilterSelect, type Option, type Toast, useAuthFail, useToast } from "../../accurate/common";
import { CATEGORY, fpts } from "../../transaksi/common";
import { CAT_BASE, type Category, Hint, type ListPage, RW_BASE, type RewardStatus, rwErr, STATUS, Thumb } from "./common";

const PAGE_SIZE = 50;
const TABS: RewardStatus[] = ["ACTIVE", "DRAFT", "INACTIVE"];

export function periode(start: string | null, end: string | null): string {
  if (!start && !end) return "Tanpa batas";
  if (!end) return `Mulai ${fdate(start)}`;
  if (!start) return `Sampai ${fdate(end)}`;
  return `${fdate(start)} – ${fdate(end)}`;
}

export function KatalogScreen({ canEdit }: { canEdit: boolean }) {
  const fail = useAuthFail();
  const router = useRouter();
  const [toastEl, setToast] = useToast();
  const [tab, setTab] = useState<RewardStatus>("ACTIVE");
  const [typed, setTyped] = useState("");
  const [q, setQ] = useState("");
  const [cat, setCat] = useState("");
  const [low, setLow] = useState(false);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [data, setData] = useState<ListPage | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [cats, setCats] = useState<Category[]>([]);
  const [drawer, setDrawer] = useState(false);

  useEffect(() => {
    const t = setTimeout(() => setQ(typed.trim()), 300);
    return () => clearTimeout(t);
  }, [typed]);
  useEffect(() => setPage(1), [tab, q, cat, low]);

  const loadCats = useCallback(() => {
    request<{ data: Category[] }>("GET", CAT_BASE).then((r) => setCats(r.data)).catch((e) => fail(e));
  }, [fail]);
  useEffect(loadCats, [loadCats]);

  useEffect(() => {
    let live = true;
    const u = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE), status: tab });
    if (q) u.set("q", q);
    if (cat) u.set("category_id", cat);
    if (low) u.set("low_stock", "true");
    setError(null);
    request<ListPage>("GET", `${RW_BASE}?${u}`)
      .then((r) => { if (live) setData(r); })
      .catch((e) => { if (live && !fail(e)) setError(rwErr(e)); });
    return () => { live = false; };
  }, [tab, q, cat, low, page, reload, fail]);

  const rows = data?.data ?? [];
  const counts = data?.meta.counts_by_status;
  const threshold = data?.meta.low_stock_threshold ?? null;
  const catOpts: Option<string>[] = useMemo(
    () => [["", "Semua"], ...cats.map((c) => [c.id, c.active ? c.name : `${c.name} (nonaktif)`] as Option<string>)], [cats]);
  const filtered = !!q || !!cat || low;

  return (
    <div className="m-page">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Katalog reward</h1>
          <p className="a-sm">Reward yang bisa ditukar member dengan poin. Hanya reward aktif yang tampil di aplikasi.</p>
        </div>
        <div className="a-acts">
          <button type="button" className="a-btn sec" onClick={() => setDrawer(true)}>Kategori</button>
          {canEdit && <Link className="a-btn pri" href="/reward/katalog/baru"><Icon id="i-plus" />Reward baru</Link>}
        </div>
      </div>
      <div className="a-tabs" role="tablist" aria-label="Status reward">
        {TABS.map((v) => (
          <button key={v} type="button" role="tab" aria-selected={tab === v} onClick={() => setTab(v)}>
            {STATUS[v][2]}{counts && <span className="n">{fpts(counts[v] ?? 0)}</span>}
          </button>
        ))}
      </div>
      <div className="a-filters" style={{ marginBottom: 12 }}>
        <label className="a-in m-q" style={{ width: 260 }}>
          <Icon id="i-search" />
          <span className="sr-only">Cari nama reward</span>
          <input type="search" value={typed} maxLength={100} placeholder="Cari nama reward"
            onChange={(e) => setTyped(e.target.value)} onKeyDown={(e) => e.key === "Escape" && setTyped("")} />
          {typed && <button type="button" className="a-btn gho ico sm" aria-label="Hapus pencarian" onClick={() => setTyped("")}><Icon id="i-x" /></button>}
        </label>
        <FilterSelect label="Kategori" value={cat} options={catOpts} onChange={setCat} />
        {threshold != null ? (
          <button type="button" className={"a-fchip" + (low ? " on" : "")} aria-pressed={low} onClick={() => setLow(!low)}
            title={`Stok ${fpts(threshold)} atau kurang`}>
            <Icon id="i-box" />Stok rendah{data?.meta.low_stock_count != null && <b style={{ marginLeft: 2 }}>{fpts(data.meta.low_stock_count)}</b>}
          </button>
        ) : data && (
          <span className="a-sm" style={{ color: "var(--text-2)" }}>Ambang stok rendah belum diisi di Konfigurasi sistem.</span>
        )}
      </div>
      {error ? (
        <EmptyCard icon="i-alert" title="Katalog tidak bisa dimuat" text={error}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => setReload((n) => n + 1)}>Coba lagi</button></div>
        </EmptyCard>
      ) : data && rows.length === 0 ? (
        <div className="a-card m-tblcard" style={{ display: "grid", placeItems: "center" }}>
          <div className="a-empty">
            <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-gift" /></svg>
            {filtered ? (
              <><h3>Tidak ada reward dengan filter ini</h3><p>Ubah pencarian atau filter untuk melihat reward lain.</p></>
            ) : (
              <>
                <h3>Belum ada reward {STATUS[tab][2].toLowerCase()}</h3>
                <p>{tab === "ACTIVE" ? "Reward yang diaktifkan akan tampil di sini dan di aplikasi member." : "Reward pindah ke tab ini setelah statusnya diubah."}</p>
                {canEdit && tab !== "INACTIVE" && <div className="a-acts"><Link className="a-btn sec" href="/reward/katalog/baru">Buat reward</Link></div>}
              </>
            )}
          </div>
        </div>
      ) : (
        <div className="a-card m-tblcard">
          <div className="a-tbl-wrap">
            <table className="a-tbl c-tbl m-tbl">
              <thead>
                <tr><th>Reward</th><th className="n">Poin</th><th className="n">Stok</th><th>Untuk</th><th>Periode</th><th className="n">Ditukar</th></tr>
              </thead>
              <tbody>
                {!data && <tr className="m-loading"><td colSpan={6}>Memuat katalog…</td></tr>}
                {rows.map((r) => {
                  const go = () => router.push(`/reward/katalog/${r.id}`);
                  return (
                    <tr key={r.id} tabIndex={0} onClick={go} onKeyDown={(e) => e.key === "Enter" && go()} style={{ cursor: "pointer" }}>
                      <td>
                        <div style={{ display: "flex", gap: 10, alignItems: "center" }}>
                          <Thumb r={r} />
                          <div style={{ minWidth: 0 }}>
                            <b>{r.name}</b>
                            <span className="sub">{r.category ? r.category.name + (r.category.active ? "" : " (kategori nonaktif)") : "Tanpa kategori"}</span>
                          </div>
                        </div>
                      </td>
                      <td className="n"><b>{fpts(r.required_points)}</b></td>
                      <td className="n">
                        {r.low_stock
                          ? <span className="a-risk" title="Stok rendah"><Icon id="i-box" />{fpts(r.stock)}</span>
                          : fpts(r.stock)}
                      </td>
                      <td>{r.target_categories.length ? r.target_categories.map((c) => CATEGORY[c] ?? c).join(", ") : "Semua"}</td>
                      <td>{periode(r.start_at, r.end_at)}</td>
                      <td className="n">{fpts(r.redeemed_count)}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <div className="a-tbl-ft">
            <span>{data ? `${fpts(data.meta.total)} reward ${STATUS[tab][2].toLowerCase()}` : "Memuat…"}</span>
            <span className="a-sp" />
            <span>Urut: nama</span>
            {data && data.meta.total > data.meta.page_size && (
              <div className="a-pg">
                <button type="button" disabled={page <= 1} aria-label="Halaman sebelumnya" onClick={() => setPage(page - 1)}><Icon id="i-chev-l" /></button>
                <button type="button" disabled={page * data.meta.page_size >= data.meta.total} aria-label="Halaman berikutnya" onClick={() => setPage(page + 1)}><Icon id="i-chev-r" /></button>
              </div>
            )}
          </div>
        </div>
      )}
      {drawer && (
        <CategoryDrawer cats={cats} canEdit={canEdit} onAuth={fail} setToast={setToast}
          onChanged={(list) => { setCats(list); setReload((n) => n + 1); }} onClose={() => setDrawer(false)} />
      )}
      {toastEl}
    </div>
  );
}

// ---------- laci kategori ----------

function CategoryDrawer({ cats, canEdit, onAuth, setToast, onChanged, onClose }: {
  cats: Category[]; canEdit: boolean; onAuth: (e: unknown) => boolean; setToast: (t: Toast) => void;
  onChanged: (list: Category[]) => void; onClose: () => void;
}) {
  const [busy, setBusy] = useState(false);
  const [name, setName] = useState("");
  const [fe, setFe] = useState<string | undefined>();
  const [edit, setEdit] = useState<{ id: string; name: string; err?: string } | null>(null);

  async function run<T>(fn: () => Promise<T>, onField?: (code: string) => void): Promise<T | null> {
    setBusy(true);
    try {
      return await fn();
    } catch (e) {
      if (onAuth(e)) return null;
      const code = (e as { fields?: Record<string, string> })?.fields?.name;
      if (code && onField) onField(code);
      else setToast({ text: rwErr(e), err: true });
      return null;
    } finally {
      setBusy(false);
    }
  }
  const refetch = async () => (await request<{ data: Category[] }>("GET", CAT_BASE)).data;

  async function add() {
    setFe(undefined);
    const ok = await run(() => request("POST", CAT_BASE, { name: name.trim() }), setFe);
    if (ok !== null) {
      setName("");
      onChanged(await refetch());
      setToast({ text: "Kategori ditambahkan." });
    }
  }
  async function patch(c: Category, body: { name?: string; active?: boolean }) {
    const ok = await run(() => request("PATCH", `${CAT_BASE}/${c.id}`, body), (code) => setEdit((x) => x && { ...x, err: code }));
    if (ok !== null) {
      setEdit(null);
      onChanged(await refetch());
      setToast({ text: body.active === false ? "Kategori dinonaktifkan. Reward di dalamnya tidak tampil di aplikasi." : body.active ? "Kategori diaktifkan." : "Nama kategori diubah." });
    }
  }
  async function move(i: number, d: -1 | 1) {
    const ids = cats.map((c) => c.id);
    [ids[i], ids[i + d]] = [ids[i + d], ids[i]];
    const r = await run(() => request<{ data: Category[] }>("POST", `${CAT_BASE}/reorder`, { category_ids: ids }));
    if (r) onChanged(r.data);
  }

  return (
    <Drawer label="Kategori reward" title="Kategori reward" onClose={onClose}>
      <p className="a-sm" style={{ marginTop: 0 }}>Urutan ini dipakai di aplikasi member. Reward di kategori nonaktif tidak tampil di aplikasi.</p>
      {canEdit && (
        <div className="a-field">
          <label htmlFor="cat-new">Kategori baru</label>
          <div style={{ display: "flex", gap: 8 }}>
            <div className={"a-in" + (fe ? " err" : "")} style={{ flex: 1 }}>
              <input id="cat-new" value={name} maxLength={60} onChange={(e) => setName(e.target.value)}
                onKeyDown={(e) => e.key === "Enter" && name.trim().length >= 2 && !busy && add()} />
            </div>
            <button type="button" className="a-btn sec" disabled={busy || name.trim().length < 2} onClick={add}>Tambah</button>
          </div>
          <Hint code={fe} text="2–60 karakter" />
        </div>
      )}
      {cats.length === 0 ? (
        <p className="a-sm" style={{ color: "var(--text-2)" }}>Belum ada kategori.</p>
      ) : (
        <ul style={{ listStyle: "none", margin: "12px 0 0", padding: 0, display: "flex", flexDirection: "column", gap: 8 }}>
          {cats.map((c, i) => (
            <li key={c.id} className="v-prev" style={{ display: "flex", alignItems: "center", gap: 8 }}>
              {edit?.id === c.id ? (
                <div style={{ flex: 1 }}>
                  <div className={"a-in" + (edit.err ? " err" : "")}>
                    <input aria-label="Nama kategori" value={edit.name} maxLength={60} autoFocus
                      onChange={(e) => setEdit({ ...edit, name: e.target.value, err: undefined })}
                      onKeyDown={(e) => { if (e.key === "Enter") patch(c, { name: edit.name.trim() }); if (e.key === "Escape") setEdit(null); }} />
                  </div>
                  <Hint code={edit.err} />
                </div>
              ) : (
                <div style={{ flex: 1, minWidth: 0 }}>
                  <span style={{ fontWeight: 600, color: c.active ? undefined : "var(--text-2)" }}>{c.name}</span>
                  <span className="a-sm" style={{ display: "block", color: "var(--text-2)" }}>
                    {fpts(c.reward_count)} reward{c.active ? "" : " · nonaktif"}
                  </span>
                </div>
              )}
              {canEdit && (edit?.id === c.id ? (
                <>
                  <button type="button" className="a-btn gho sm" onClick={() => setEdit(null)}>Batal</button>
                  <button type="button" className="a-btn pri sm" disabled={busy || edit.name.trim().length < 2} onClick={() => patch(c, { name: edit.name.trim() })}>Simpan</button>
                </>
              ) : (
                <>
                  <button type="button" className="a-btn gho ico sm" aria-label={`Naikkan ${c.name}`} disabled={busy || i === 0} onClick={() => move(i, -1)}><Icon id="i-chev-u" /></button>
                  <button type="button" className="a-btn gho ico sm" aria-label={`Turunkan ${c.name}`} disabled={busy || i === cats.length - 1} onClick={() => move(i, 1)}><Icon id="i-chev-d" /></button>
                  <button type="button" className="a-btn gho sm" disabled={busy} onClick={() => setEdit({ id: c.id, name: c.name })}>Ubah</button>
                  <button type="button" className="a-btn gho sm" disabled={busy} onClick={() => patch(c, { active: !c.active })}>{c.active ? "Nonaktifkan" : "Aktifkan"}</button>
                </>
              ))}
            </li>
          ))}
        </ul>
      )}
    </Drawer>
  );
}
