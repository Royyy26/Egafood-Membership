"use client";

// A-03.1 Antrean verifikasi: pengajuan akun pelanggan yang tidak bisa terhubung otomatis, urut terlama dulu
// (RX-1). Tab kedua menampung pengajuan yang menunggu dokumen dari member (RM-3).
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { request } from "@/lib/client/api";
import { EmptyCard, errText, fdt, FilterSelect, type Option, useAuthFail } from "../../accurate/common";
import { fpts } from "../../transaksi/common";
import { useCategoryNames } from "@/lib/client/categories";
import { fwait, type ListPage, MAP_BASE, MAPPINGS_EVENT, METHOD } from "./common";
import { SkeletonRows } from "@/components/ui";

type Tab = "PENDING_VERIFICATION" | "WAITING_MEMBER_DOCUMENT";
const PAGE_SIZE = 50;
const TABS: [Tab, string][] = [["PENDING_VERIFICATION", "Menunggu verifikasi"], ["WAITING_MEMBER_DOCUMENT", "Menunggu dokumen member"]];

export function VerifyListScreen() {
  const CATEGORY = useCategoryNames();
  const router = useRouter();
  const fail = useAuthFail();
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [tab, setTab] = useState<Tab>("PENDING_VERIFICATION");
  const [db, setDb] = useState<string>("");
  const [typed, setTyped] = useState("");
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [data, setData] = useState<ListPage | null>(null);
  const [counts, setCounts] = useState<Record<Tab, number> | null>(null);
  const [error, setError] = useState<string | null>(null);

  // ?tab=WAITING_MEMBER_DOCUMENT dari tombol kembali di detail. Cakupan top bar menjadi filter perusahaan awal.
  useEffect(() => {
    const u = new URLSearchParams(window.location.search);
    if (u.get("tab") === "WAITING_MEMBER_DOCUMENT") setTab("WAITING_MEMBER_DOCUMENT");
    setDb(scope ?? "");
    if (u.toString()) router.replace("/mapping/verifikasi");
  }, [router, scope]);

  useEffect(() => {
    const t = setTimeout(() => setQ(typed.trim()), 300);
    return () => clearTimeout(t);
  }, [typed]);
  useEffect(() => setPage(1), [tab, db, q]);
  useEffect(() => {
    const onChange = () => setReload((n) => n + 1);
    window.addEventListener(MAPPINGS_EVENT, onChange);
    return () => window.removeEventListener(MAPPINGS_EVENT, onChange);
  }, []);

  const base = useMemo(() => {
    const u = new URLSearchParams({ sort: "OLDEST" });
    if (db) u.set("database_id", db);
    return u;
  }, [db]);

  // Angka tab mengikuti filter perusahaan, tanpa kata kunci.
  useEffect(() => {
    let live = true;
    const one = (st: Tab) => {
      const u = new URLSearchParams(base);
      u.set("status", st);
      u.set("page_size", "1");
      return request<ListPage>("GET", `${MAP_BASE}?${u}`).then((r) => r.meta.total);
    };
    Promise.all([one("PENDING_VERIFICATION"), one("WAITING_MEMBER_DOCUMENT")])
      .then(([a, b]) => { if (live) setCounts({ PENDING_VERIFICATION: a, WAITING_MEMBER_DOCUMENT: b }); })
      .catch(() => undefined);
    return () => { live = false; };
  }, [base, reload]);

  useEffect(() => {
    let live = true;
    const u = new URLSearchParams(base);
    u.set("status", tab);
    u.set("page", String(page));
    u.set("page_size", String(PAGE_SIZE));
    if (q) u.set("q", q);
    setError(null);
    request<ListPage>("GET", `${MAP_BASE}?${u}`)
      .then((r) => { if (live) setData(r); })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); });
    return () => { live = false; };
  }, [base, tab, q, page, reload, fail]);

  const dbOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...dbs.map((d) => [d.database_id, d.name] as Option<string>)], [dbs]);
  const rows = data?.data ?? [];
  const meta = data?.meta;
  const first = meta ? (meta.page - 1) * meta.page_size + 1 : 0;
  const last = meta ? first + rows.length - 1 : 0;
  const open = (id: string) => router.push(`/mapping/verifikasi/${id}`);
  const clear = () => { setTyped(""); setQ(""); };
  const waiting = tab === "WAITING_MEMBER_DOCUMENT";

  return (
    <div className="m-page">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Verifikasi mapping</h1>
          <p className="a-sm">Pengajuan akun pelanggan yang tidak bisa terhubung otomatis. Kunci pencocokan: perusahaan + ID customer Accurate, bukan nama.</p>
        </div>
        {!waiting && !q && page === 1 && rows.length > 0 && (
          <div className="a-acts">
            <button type="button" className="a-btn pri" onClick={() => open(rows[0].id)}><Icon id="i-chev-r" />Mulai dari yang terlama</button>
          </div>
        )}
      </div>

      <div className="a-tabs" role="tablist" aria-label="Status pengajuan">
        {TABS.map(([v, t]) => (
          <button key={v} type="button" role="tab" aria-selected={tab === v} onClick={() => setTab(v)}>
            {t}{counts && <span className="n">{fpts(counts[v])}</span>}
          </button>
        ))}
      </div>

      <div className="a-filters mb12">
        <label className="a-in m-q" style={{ width: 320 }}>
          <Icon id="i-search" />
          <span className="sr-only">Cari member, customer, atau No. Pelanggan</span>
          <input type="search" value={typed} maxLength={100} placeholder="Cari member atau No. Pelanggan"
            onChange={(e) => setTyped(e.target.value)} onKeyDown={(e) => e.key === "Escape" && clear()} />
          {typed && <button type="button" className="a-btn gho ico sm" aria-label="Hapus pencarian" onClick={clear}><Icon id="i-x" /></button>}
        </label>
        <FilterSelect label="Perusahaan" value={db} options={dbOpts} onChange={setDb} />
      </div>

      {error ? (
        <EmptyCard icon="i-alert" title="Antrean tidak bisa dimuat" text={error}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => setReload((n) => n + 1)}><Icon id="i-refresh" />Coba lagi</button></div>
        </EmptyCard>
      ) : data && rows.length === 0 ? (
        <div className="a-card m-tblcard" style={{ display: "grid", placeItems: "center" }}>
          <div className="a-empty">
            <svg width="120" height="104" aria-hidden="true"><use href="#ill-empty-bell" /></svg>
            {q ? (
              <>
                <h3>Tidak ada pengajuan yang cocok</h3>
                <p>Tidak ada pengajuan dengan member, customer, atau No. Pelanggan &quot;{q}&quot; di perusahaan yang bisa Anda lihat.</p>
                <div className="a-acts"><button type="button" className="a-btn sec" onClick={clear}>Hapus pencarian</button></div>
              </>
            ) : waiting ? (
              <>
                <h3>Tidak ada yang menunggu dokumen</h3>
                <p>Pengajuan yang dimintai dokumen tambahan muncul di sini sampai member mengirim dokumen atau batas waktunya lewat.</p>
              </>
            ) : (
              <>
                <h3>Semua pengajuan sudah diperiksa</h3>
                <p>Pengajuan baru muncul di sini. Sebagian besar member terhubung otomatis lewat HP yang cocok dan tidak masuk antrean ini.</p>
                {!!counts?.WAITING_MEMBER_DOCUMENT && (
                  <div className="a-acts">
                    <button type="button" className="a-btn sec" onClick={() => setTab("WAITING_MEMBER_DOCUMENT")}>
                      Lihat yang menunggu dokumen ({fpts(counts.WAITING_MEMBER_DOCUMENT)})
                    </button>
                  </div>
                )}
              </>
            )}
          </div>
        </div>
      ) : (
        <div className="a-card m-tblcard">
          <div className="a-tbl-wrap">
            <table className="a-tbl c-tbl m-tbl">
              <thead>
                <tr>
                  <th>Diajukan</th><th>Member</th><th>Akun pelanggan</th><th>Jalur</th><th>Penanda</th>
                  <th className="n">{waiting ? "Batas dokumen" : "Menunggu"}</th>
                </tr>
              </thead>
              <tbody>
                {!data && <SkeletonRows cols={6} label="Memuat antrean…" />}
                {rows.map((r) => (
                  <tr key={r.id} onClick={() => open(r.id)}>
                    <td className="nw">{fdt(r.submitted_at)}</td>
                    <td>
                      <b><Link className="no" href={`/mapping/verifikasi/${r.id}`} onClick={(e) => e.stopPropagation()}>{r.member.name}</Link></b>
                      <span className="sub">{CATEGORY[r.member.category] ?? r.member.category}</span>
                    </td>
                    <td>
                      {r.customer_no ? <span className="a-mono">{r.customer_no}</span> : <span className="c-zero">—</span>}
                      <span className="sub" style={{ display: "flex" }}>
                        <span className="a-co"><Icon id="i-building" /><span>{r.company.name}</span></span>
                      </span>
                    </td>
                    <td>{METHOD[r.match_method] ?? r.match_method}</td>
                    <td>
                      {r.has_conflict ? <span className="a-risk"><Icon id="i-link" />Konflik</span>
                        : r.no_response ? <span className="a-risk"><Icon id="i-clock" />Tidak ada balasan</span>
                        : <span className="a-sm">—</span>}
                    </td>
                    <td className="n nw">{waiting ? fdt(r.document_due_at) : fwait(r.submitted_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="a-tbl-ft">
            <span>{!meta ? "" : q
              ? `${fpts(meta.total)} pengajuan cocok dengan "${q}"`
              : `Menampilkan ${fpts(first)}–${fpts(last)} dari ${fpts(meta.total)} pengajuan`}</span>
            <span className="a-sp" />
            <span>Urut: terlama dulu</span>
            {meta && meta.total > meta.page_size && (
              <div className="a-pg ml12">
                <button type="button" disabled={page <= 1} aria-label="Halaman sebelumnya" onClick={() => setPage(page - 1)}><Icon id="i-chev-l" /></button>
                <button type="button" disabled={last >= meta.total} aria-label="Halaman berikutnya" onClick={() => setPage(page + 1)}><Icon id="i-chev-r" /></button>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
