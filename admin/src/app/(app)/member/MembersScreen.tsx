"use client";

// A-07 Daftar member dan A-09 Verifikasi member (dokumen 46). Data: GET /admin/members (data scope: admin terbatas
// hanya melihat member yang punya mapping di perusahaannya). Verifikasi member terjadi lewat verifikasi mapping
// (A-03): member berstatus "Menunggu verifikasi" menjadi Terverifikasi saat mapping pertamanya disetujui.
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { fdate, FilterSelect, type Option } from "../accurate/common";
import { CATEGORY } from "../transaksi/common";
import { AccountChip, ErrorCard, Empty, type PageMeta, pts, SearchBox, TableFoot, useDebounced, useFetch } from "../_lengkap/shared";

type Row = {
  id: string; membership_number: string; name: string; phone_masked: string; category: string; account_status: string;
  company_name: string | null; joined_at: string; verified_at: string | null; available_points: number;
  pending_points: number; linked_customers: number; pending_mappings: number;
};
type Res = { data: Row[]; meta: PageMeta & { status_counts: Record<string, number> } };

const TABS: [string, string][] = [
  ["", "Semua"], ["VERIFIED", "Terverifikasi"], ["PENDING_VERIFICATION", "Menunggu verifikasi"],
  ["REGISTERED", "Terdaftar"], ["SUSPENDED", "Ditangguhkan"], ["INACTIVE", "Nonaktif"],
];
const CAT: Option<string>[] = [["", "Semua"], ["DISTRIBUTOR", "Distributor"], ["AGENT", "Agen"], ["CUSTOMER", "Customer"]];
const PAGE_SIZE = 25;

export function MembersScreen({ verify = false, canMappings }: { verify?: boolean; canMappings: boolean }) {
  const router = useRouter();
  const [tab, setTab] = useState(verify ? "PENDING_VERIFICATION" : "");
  const [cat, setCat] = useState("");
  const [typed, setTyped] = useState("");
  const q = useDebounced(typed);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  useEffect(() => setPage(1), [tab, cat, q]);

  const url = useMemo(() => {
    const u = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE) });
    if (tab) u.set("status", tab);
    if (cat) u.set("category", cat);
    if (q) u.set("q", q);
    return `/api/bff/members?${u}`;
  }, [tab, cat, q, page]);
  const { data, error, busy } = useFetch<Res>(url, reload);
  const counts = data?.meta.status_counts ?? {};
  const all = Object.values(counts).reduce((a, b) => a + b, 0);
  const rows = data?.data ?? [];
  const open = (r: Row) => router.push(`/member/${r.id}`);

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">{verify ? "Verifikasi member" : "Daftar member"}</h1>
          <p className="a-sm">{verify
            ? "Member yang sudah mendaftar dan menunggu pengajuan Customer ID-nya diverifikasi. Member menjadi Terverifikasi saat mapping pertamanya disetujui di Verifikasi mapping."
            : "Semua member aplikasi beserta kategori, saldo poin, dan jumlah customer Accurate yang terhubung."}</p>
        </div>
        {verify && canMappings && (
          <div className="a-acts"><Link className="a-btn pri" href="/mapping/verifikasi"><Icon id="i-link" />Buka Verifikasi mapping</Link></div>
        )}
      </div>

      {!verify && (
        <div className="a-tabs lk-tabs" role="tablist" aria-label="Status member">
          {TABS.map(([k, l]) => (
            <button key={k} type="button" role="tab" aria-selected={tab === k} onClick={() => setTab(k)}>
              {l}<span className="n">{pts.format(k ? counts[k] ?? 0 : all)}</span>
            </button>
          ))}
        </div>
      )}

      <div className="a-filters lk-bar">
        <SearchBox value={typed} onChange={setTyped} placeholder="Cari nama, No. Member, nama usaha, atau 4 digit HP" />
        <FilterSelect label="Kategori" value={cat} options={CAT} onChange={setCat} />
      </div>

      {error ? <ErrorCard title="Daftar member tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
        <div className="a-card lk-card">
          <div className="a-tbl-wrap">
            <table className="a-tbl lk-tbl">
              <thead>
                <tr>
                  <th>Member</th><th style={{ width: 120 }}>Kategori</th><th style={{ width: 170 }}>Status</th>
                  <th className="n" style={{ width: 120 }}>Customer terhubung</th>
                  <th className="n" style={{ width: 130 }}>Poin tersedia</th><th className="n" style={{ width: 120 }}>Poin pending</th>
                  <th style={{ width: 120 }}>Bergabung</th>
                </tr>
              </thead>
              <tbody>
                {!data && <tr className="m-loading"><td colSpan={7}>Memuat member…</td></tr>}
                {rows.map((r) => (
                  <tr key={r.id} tabIndex={0} className="lk-row" onClick={() => open(r)}
                    onKeyDown={(e) => { if (e.key === "Enter") open(r); }}>
                    <td>
                      <b>{r.name}</b>
                      <span className="sub"><span className="a-mono">{r.membership_number}</span> · {r.phone_masked}{r.company_name ? ` · ${r.company_name}` : ""}</span>
                    </td>
                    <td>{CATEGORY[r.category] ?? r.category}</td>
                    <td>
                      <AccountChip status={r.account_status} />
                      {r.pending_mappings > 0 && <small className="lk-subst">{pts.format(r.pending_mappings)} pengajuan menunggu</small>}
                    </td>
                    <td className="n">{pts.format(r.linked_customers)}</td>
                    <td className="n"><b>{pts.format(r.available_points)}</b></td>
                    <td className="n">{pts.format(r.pending_points)}</td>
                    <td className="nw">{fdate(r.joined_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
            {data && rows.length === 0 && (
              verify
                ? <Empty title="Tidak ada member yang menunggu verifikasi" text="Member baru yang mengajukan Customer ID akan muncul di sini." />
                : <Empty icon="i-user" title={q ? `Tidak ada member untuk "${q}"` : "Belum ada member dengan filter ini"} />
            )}
          </div>
          <TableFoot meta={data?.meta ?? null} shown={rows.length} busy={busy} onPage={setPage} unit="member" />
        </div>
      )}
    </div>
  );
}
