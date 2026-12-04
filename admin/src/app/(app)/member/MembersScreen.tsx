"use client";

// A-07 Daftar member (dokumen 46). Data: GET /admin/members (data scope: admin terbatas hanya melihat member yang
// punya mapping di perusahaannya). Verifikasi member terjadi lewat verifikasi mapping (A-03): member "Menunggu
// verifikasi" menjadi Terverifikasi saat mapping pertamanya disetujui. Menu terpisah A-09 digabung ke tab
// "Menunggu verifikasi" di sini (F-5, dokumen 47). Dokumen 49 P-2: urutan, sumber kategori, dan penanda catatan admin.
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { fdate, FilterSelect, type Option } from "../accurate/common";
import { SOURCE, useCategoryNames, useCategoryOptions } from "./category";
import { AccountChip, ErrorCard, Empty, type PageMeta, pts, SearchBox, TableFoot, useDebounced, useFetch } from "../_lengkap/shared";
import { SkeletonRows } from "@/components/ui";

type Row = {
  id: string; membership_number: string; name: string; phone_masked: string; category: string; account_status: string;
  company_name: string | null; joined_at: string; verified_at: string | null; available_points: number;
  pending_points: number; linked_customers: number; pending_mappings: number; category_source: string; notes_count: number;
};
type Res = { data: Row[]; meta: PageMeta & { status_counts: Record<string, number> } };

const TABS: [string, string][] = [
  ["", "Semua"], ["VERIFIED", "Terverifikasi"], ["PENDING_VERIFICATION", "Menunggu verifikasi"],
  ["REGISTERED", "Terdaftar"], ["SUSPENDED", "Ditangguhkan"], ["INACTIVE", "Nonaktif"],
];
const SORT: Option<string>[] = [["joined_desc", "Terbaru bergabung"], ["joined_asc", "Terlama bergabung"], ["name", "Nama A–Z"],
  ["category", "Kategori"], ["points_desc", "Poin terbanyak"]];
const PAGE_SIZE = 25;

export function MembersScreen({ initialStatus = "", initialCategory = "", canMappings }: { initialStatus?: string; initialCategory?: string; canMappings: boolean }) {
  const router = useRouter();
  const CATEGORY = useCategoryNames();
  const CAT = useCategoryOptions();
  const [tab, setTab] = useState(TABS.some(([k]) => k === initialStatus) ? initialStatus : "");
  const verify = tab === "PENDING_VERIFICATION";
  const [cat, setCat] = useState(initialCategory);
  const [sort, setSort] = useState("joined_desc");
  const [typed, setTyped] = useState("");
  const q = useDebounced(typed);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  useEffect(() => setPage(1), [tab, cat, q, sort]);

  const url = useMemo(() => {
    const u = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE) });
    if (tab) u.set("status", tab);
    if (cat) u.set("category", cat);
    if (q) u.set("q", q);
    if (sort !== "joined_desc") u.set("sort", sort);
    return `/api/bff/members?${u}`;
  }, [tab, cat, q, page, sort]);
  const { data, error, busy } = useFetch<Res>(url, reload);
  const counts = data?.meta.status_counts ?? {};
  const all = Object.values(counts).reduce((a, b) => a + b, 0);
  const rows = data?.data ?? [];
  const open = (r: Row) => router.push(`/member/${r.id}`);

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Daftar member</h1>
          <p className="a-sm">Semua member aplikasi beserta kategori, saldo poin, dan jumlah customer Accurate yang terhubung.</p>
        </div>
      </div>

      <div className="a-tabs lk-tabs" role="tablist" aria-label="Status member">
        {TABS.map(([k, l]) => (
          <button key={k} type="button" role="tab" aria-selected={tab === k} onClick={() => setTab(k)}>
            {l}<span className="n">{pts.format(k ? counts[k] ?? 0 : all)}</span>
          </button>
        ))}
      </div>
      {verify && (
        <div className="a-note mb12">
          <Icon id="i-info" />
          <span className="tx">Member menjadi Terverifikasi saat pengajuan Customer ID pertamanya disetujui di Verifikasi mapping.</span>
          {canMappings && <Link className="a-btn sec sm" href="/mapping/verifikasi">Buka Verifikasi mapping</Link>}
        </div>
      )}

      <div className="a-filters lk-bar">
        <SearchBox value={typed} onChange={setTyped} placeholder="Cari nama, No. Member, nama usaha, atau 4 digit HP" />
        <FilterSelect label="Kategori" value={cat} options={CAT} onChange={setCat} />
        <FilterSelect label="Urutkan" value={sort} options={SORT} onChange={setSort} />
      </div>

      {error ? <ErrorCard title="Daftar member tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
        <div className="a-card lk-card">
          <div className="a-tbl-wrap">
            <table className="a-tbl lk-tbl">
              <thead>
                <tr>
                  <th>Member</th><th style={{ width: 170 }}>Kategori</th><th style={{ width: 170 }}>Status</th>
                  <th className="n" style={{ width: 120 }}>Customer terhubung</th>
                  <th className="n" style={{ width: 130 }}>Poin tersedia</th><th className="n" style={{ width: 120 }}>Poin tertunda</th>
                  <th style={{ width: 120 }}>Bergabung</th>
                </tr>
              </thead>
              <tbody>
                {!data && <SkeletonRows cols={7} label="Memuat member…" />}
                {rows.map((r) => (
                  <tr key={r.id} tabIndex={0} className="lk-row" onClick={() => open(r)}
                    onKeyDown={(e) => { if (e.key === "Enter") open(r); }}>
                    <td>
                      <b>{r.name}</b>
                      <span className="sub"><span className="a-mono">{r.membership_number}</span> · {r.phone_masked}{r.company_name ? ` · ${r.company_name}` : ""}</span>
                      {r.notes_count > 0 && <small className="lk-subst lk-hasnote"><Icon id="i-info" />{pts.format(r.notes_count)} catatan admin</small>}
                    </td>
                    <td>
                      {CATEGORY[r.category] ?? r.category}
                      {SOURCE[r.category_source] && <small className="lk-subst">{SOURCE[r.category_source]}</small>}
                    </td>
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
