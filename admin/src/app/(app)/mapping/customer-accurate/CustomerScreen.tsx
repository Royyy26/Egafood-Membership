"use client";

// A-11 Customer Accurate (dokumen 46): customer hasil sinkron per perusahaan dan member yang memegangnya.
// Data: GET /admin/accurate-customers/browse. HP ditampilkan tersamar. Mapping manual oleh admin menunggu
// keputusan aturannya (keputusan L-8).
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { FilterSelect, type Option } from "../../accurate/common";
import { STATUS } from "../verifikasi/common";
import { Empty, ErrorCard, type MemberRef, type PageMeta, PendingAction, pts, SearchBox, TableFoot, useDebounced, useFetch } from "../../_lengkap/shared";
import { SkeletonRows } from "@/components/ui";

type Row = {
  id: number; customer_no: string | null; name: string; category_name: string | null; phone_masked: string | null;
  branch_name: string | null; suspended: boolean;
  mapping: { id: string; status: keyof typeof STATUS; member: MemberRef } | null;
};
type Res = { data: Row[]; meta: PageMeta & { counts: Record<string, number> } };
const TABS: [string, string][] = [["", "Semua"], ["MAPPED", "Punya member"], ["UNMAPPED", "Belum punya member"]];

export function CustomerScreen({ canMembers }: { canMembers: boolean }) {
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [db, setDb] = useState("");
  const [tab, setTab] = useState("");
  const [typed, setTyped] = useState("");
  const q = useDebounced(typed);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  useEffect(() => { if (scope) setDb(scope); }, [scope]);
  useEffect(() => { if (!db && dbs.length > 0) setDb(dbs[0].database_id); }, [db, dbs]);
  useEffect(() => setPage(1), [db, tab, q]);

  const url = useMemo(() => {
    if (!db) return null;
    const u = new URLSearchParams({ database_id: db, page: String(page), page_size: "50" });
    if (tab) u.set("mapping", tab);
    if (q) u.set("q", q);
    return `/api/bff/accurate-customers/browse?${u}`;
  }, [db, tab, q, page]);
  const { data, error, busy } = useFetch<Res>(url, reload);
  const rows = data?.data ?? [];
  const counts = data?.meta.counts ?? {};
  const dbOpts = useMemo<Option<string>[]>(() => dbs.map((d) => [d.database_id, d.name] as Option<string>), [dbs]);

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Customer Accurate</h1>
          <p className="a-sm">Customer hasil sinkron dari Accurate per perusahaan, dan member yang sedang memegang atau mengajukan customer itu.</p>
        </div>
      </div>
      <div className="a-tabs lk-tabs" role="tablist" aria-label="Status customer">
        {TABS.map(([k, l]) => (
          <button key={k} type="button" role="tab" aria-selected={tab === k} onClick={() => setTab(k)}>
            {l}<span className="n">{pts.format(counts[k || "ALL"] ?? 0)}</span>
          </button>
        ))}
      </div>
      <div className="a-filters lk-bar">
        <FilterSelect label="Perusahaan" value={db} options={dbOpts} onChange={setDb} />
        <SearchBox value={typed} onChange={setTyped} placeholder="Cari nama customer atau No. Pelanggan" />
      </div>
      <PendingAction>Menghubungkan customer ke member langsung dari layar ini (mapping oleh admin) menunggu keputusan aturannya (dokumen 46 keputusan L-8). Saat ini mapping diajukan member dari aplikasi dan diverifikasi di Verifikasi mapping.</PendingAction>

      {!db ? <div className="a-card"><Empty icon="i-building" title="Belum ada perusahaan dalam cakupan Anda" /></div>
        : error ? <ErrorCard title="Customer tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
          <div className="a-card lk-card">
            <div className="a-tbl-wrap">
              <table className="a-tbl lk-tbl">
                <thead><tr><th>Customer</th><th>Kategori Accurate</th><th>HP</th><th>Member</th><th style={{ width: 200 }}>Status mapping</th></tr></thead>
                <tbody>
                  {!data && <SkeletonRows cols={5} label="Memuat customer…" />}
                  {rows.map((r) => {
                    const st = r.mapping ? STATUS[r.mapping.status] : null;
                    return (
                      <tr key={r.id}>
                        <td><b>{r.name}</b><span className="sub"><span className="a-mono">{r.customer_no ?? "—"}</span>{r.branch_name ? ` · ${r.branch_name}` : ""}{r.suspended ? " · ditangguhkan di Accurate" : ""}</span></td>
                        <td>{r.category_name ?? "—"}</td>
                        <td>{r.phone_masked ?? <span className="mu">Kosong</span>}</td>
                        <td>{r.mapping ? (canMembers ? <Link href={`/member/${r.mapping.member.id}`}>{r.mapping.member.name}</Link> : r.mapping.member.name) : <span className="mu">—</span>}
                          {r.mapping?.member.membership_number && <span className="sub a-mono">{r.mapping.member.membership_number}</span>}</td>
                        <td>{st && r.mapping ? (
                          <Link href={`/mapping/verifikasi/${r.mapping.id}`} className={`a-st ${st[0]}`}><Icon id={st[1]} />{st[2]}</Link>
                        ) : <span className="a-st neu">Belum punya member</span>}</td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
              {data && rows.length === 0 && <Empty icon="i-user" title={q ? `Tidak ada customer untuk "${q}"` : "Tidak ada customer dengan filter ini"} text="Customer muncul setelah sinkron Accurate perusahaan ini berjalan." />}
            </div>
            <TableFoot meta={data?.meta ?? null} shown={rows.length} busy={busy} onPage={setPage} unit="customer" />
          </div>
        )}
    </div>
  );
}
