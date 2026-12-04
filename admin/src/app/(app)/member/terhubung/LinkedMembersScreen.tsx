"use client";

// V3-5 Member terhubung (dokumen 48 §8). Data: GET /admin/members?linked=true — hanya member yang punya akun Accurate
// berstatus LINKED dalam data scope admin; linked_accounts dan first_linked_at juga dibatasi cakupan. Kategori
// ditetapkan admin (V3-4, Q4): POST /admin/members/{id}/category dengan alasan, tercatat di audit log.
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { SkeletonRows } from "@/components/ui";
import { type CompanyRef, fdate, FilterSelect, useAuthFail, useToast } from "../../accurate/common";
import { CategoryDialog, SOURCE, useCategoryNames, useCategoryOptions } from "../category";
import { Company, ErrorCard, Empty, type PageMeta, pts, SearchBox, TableFoot, useDebounced, useFetch } from "../../_lengkap/shared";

type Linked = { customer_name: string; company: CompanyRef };
type Row = {
  id: string; membership_number: string; name: string; phone_masked: string; category: string; category_source: string;
  company_name: string | null; available_points: number; linked_accounts: Linked[]; first_linked_at: string | null;
};
type Res = { data: Row[]; meta: PageMeta };

const PAGE_SIZE = 25;

export function LinkedMembersScreen({ canEdit }: { canEdit: boolean }) {
  const router = useRouter();
  const CATEGORY = useCategoryNames();
  const CAT = useCategoryOptions();
  const fail = useAuthFail();
  const [toast, setToast] = useToast();
  const [cat, setCat] = useState("");
  const [typed, setTyped] = useState("");
  const q = useDebounced(typed);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [edit, setEdit] = useState<Row | null>(null);
  useEffect(() => setPage(1), [cat, q]);

  const url = useMemo(() => {
    const u = new URLSearchParams({ linked: "true", page: String(page), page_size: String(PAGE_SIZE) });
    if (cat) u.set("category", cat);
    if (q) u.set("q", q);
    return `/api/bff/members?${u}`;
  }, [cat, q, page]);
  const { data, error, busy } = useFetch<Res>(url, reload);
  const rows = data?.data ?? [];
  const open = (r: Row) => router.push(`/member/${r.id}`);

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Member terhubung</h1>
          <p className="a-sm">Member yang sudah terhubung ke minimal satu customer Accurate. Kategori menentukan aturan poin untuk faktur berikutnya.</p>
        </div>
      </div>

      <div className="a-filters lk-bar">
        <SearchBox value={typed} onChange={setTyped} placeholder="Cari nama, No. Member, nama usaha, atau 4 digit HP" />
        <FilterSelect label="Kategori" value={cat} options={CAT} onChange={setCat} />
      </div>

      {error ? <ErrorCard title="Member terhubung tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
        <div className="a-card lk-card">
          <div className="a-tbl-wrap">
            <table className="a-tbl lk-tbl">
              <thead>
                <tr>
                  <th>Member</th><th>Customer Accurate</th><th style={{ width: 190 }}>Kategori</th>
                  <th className="n" style={{ width: 130 }}>Poin tersedia</th><th style={{ width: 130 }}>Terhubung sejak</th>
                  {canEdit && <th style={{ width: 140 }}><span className="sr-only">Aksi</span></th>}
                </tr>
              </thead>
              <tbody>
                {!data && <SkeletonRows cols={canEdit ? 6 : 5} label="Memuat member terhubung…" />}
                {rows.map((r) => (
                  <tr key={r.id} tabIndex={0} className="lk-row" onClick={() => open(r)}
                    onKeyDown={(e) => { if (e.key === "Enter" && e.target === e.currentTarget) open(r); }}>
                    <td>
                      <b>{r.name}</b>
                      <span className="sub"><span className="a-mono">{r.membership_number}</span> · {r.phone_masked}{r.company_name ? ` · ${r.company_name}` : ""}</span>
                    </td>
                    <td>
                      {r.linked_accounts.map((a, i) => (
                        <div key={i} className={i ? "mt4" : undefined}>
                          <b className="fw6">{a.customer_name}</b>
                          <span className="sub"><Company c={a.company} /></span>
                        </div>
                      ))}
                    </td>
                    <td>
                      {CATEGORY[r.category] ?? r.category}
                      {SOURCE[r.category_source] && <small className="lk-subst">{SOURCE[r.category_source]}</small>}
                    </td>
                    <td className="n"><b>{pts.format(r.available_points)}</b></td>
                    <td className="nw">{fdate(r.first_linked_at)}</td>
                    {canEdit && (
                      <td>
                        <button type="button" className="a-btn sec sm" onClick={(e) => { e.stopPropagation(); setEdit(r); }}>
                          Ubah kategori
                        </button>
                      </td>
                    )}
                  </tr>
                ))}
              </tbody>
            </table>
            {data && rows.length === 0 && (
              <Empty icon="i-link" title={q ? `Tidak ada member terhubung untuk "${q}"` : "Belum ada member terhubung dengan filter ini"}
                text="Member muncul di sini setelah akunnya terhubung ke customer Accurate." />
            )}
          </div>
          <TableFoot meta={data?.meta ?? null} shown={rows.length} busy={busy} onPage={setPage} unit="member" />
        </div>
      )}
      {edit && (
        <CategoryDialog row={edit} onAuth={fail} onClose={() => setEdit(null)}
          onDone={(c) => {
            setToast({ text: `Kategori ${edit.name} sekarang ${CATEGORY[c] ?? c}.` });
            setEdit(null);
            setReload((n) => n + 1);
          }} />
      )}
      {toast}
    </div>
  );
}
