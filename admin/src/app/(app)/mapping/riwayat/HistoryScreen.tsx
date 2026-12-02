"use client";

// A-12 Riwayat mapping (dokumen 46): setiap perubahan status mapping (append-only), siapa pelakunya, dan catatannya.
// Data: GET /admin/mapping-history.
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { type AdminRef, type CompanyRef, FilterSelect, type Option } from "../../accurate/common";
import { STATUS } from "../verifikasi/common";
import { ACTOR, Empty, ErrorCard, fwhen, type MemberRef, type PageMeta, SearchBox, TableFoot, useDebounced, useFetch } from "../../_lengkap/shared";
import { SkeletonRows } from "@/components/ui";

type Row = {
  created_at: string; mapping_id: string; member: MemberRef; company: CompanyRef; customer_no: string | null;
  from_status: keyof typeof STATUS | null; to_status: keyof typeof STATUS; actor_type: string; actor_admin: AdminRef | null; note: string | null;
};
const TO_OPTS: Option<string>[] = [["", "Semua"], ...Object.entries(STATUS).map(([k, v]) => [k, v[2]] as Option<string>)];
const ACTOR_OPTS: Option<string>[] = [["", "Semua"], ["ADMIN", "Admin"], ["MEMBER", "Member"], ["SYSTEM", "Sistem"]];

function St({ s }: { s: keyof typeof STATUS }) {
  const [cls, icon, label] = STATUS[s] ?? ["neu", "i-info", s];
  return <span className={`a-st ${cls}`}><Icon id={icon} />{label}</span>;
}

export function HistoryScreen({ canMembers }: { canMembers: boolean }) {
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [db, setDb] = useState("");
  const [to, setTo] = useState("");
  const [actor, setActor] = useState("");
  const [typed, setTyped] = useState("");
  const q = useDebounced(typed);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  useEffect(() => setDb(scope ?? ""), [scope]);
  useEffect(() => setPage(1), [db, to, actor, q]);
  const url = useMemo(() => {
    const u = new URLSearchParams({ page: String(page), page_size: "50" });
    if (db) u.set("database_id", db);
    if (to) u.set("to_status", to);
    if (actor) u.set("actor_type", actor);
    if (q) u.set("q", q);
    return `/api/bff/mapping-history?${u}`;
  }, [db, to, actor, q, page]);
  const { data, error, busy } = useFetch<{ data: Row[]; meta: PageMeta }>(url, reload);
  const rows = data?.data ?? [];
  const dbOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...dbs.map((d) => [d.database_id, d.name] as Option<string>)], [dbs]);

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Riwayat mapping</h1>
          <p className="a-sm">Setiap perubahan status mapping Customer ID: pengajuan, permintaan dokumen, persetujuan, penolakan, dan pencabutan. Riwayat tidak bisa diubah.</p>
        </div>
      </div>
      <div className="a-filters lk-bar">
        <SearchBox value={typed} onChange={setTyped} placeholder="Cari member, No. Member, atau No. Pelanggan" />
        <FilterSelect label="Perusahaan" value={db} options={dbOpts} onChange={setDb} />
        <FilterSelect label="Menjadi" value={to} options={TO_OPTS} onChange={setTo} />
        <FilterSelect label="Pelaku" value={actor} options={ACTOR_OPTS} onChange={setActor} />
      </div>
      {error ? <ErrorCard title="Riwayat tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
        <div className="a-card lk-card">
          <div className="a-tbl-wrap">
            <table className="a-tbl lk-tbl">
              <thead><tr><th style={{ width: 150 }}>Waktu</th><th>Member</th><th>Customer</th><th>Perubahan</th><th>Pelaku</th><th>Catatan</th><th /></tr></thead>
              <tbody>
                {!data && <SkeletonRows cols={7} label="Memuat riwayat…" />}
                {rows.map((r, i) => (
                  <tr key={r.mapping_id + r.created_at + i}>
                    <td className="nw">{fwhen(r.created_at)}</td>
                    <td>{canMembers ? <Link href={`/member/${r.member.id}`}>{r.member.name}</Link> : r.member.name}<span className="sub a-mono">{r.member.membership_number}</span></td>
                    <td><span className="a-mono">{r.customer_no ?? "—"}</span><span className="sub">{r.company.name}</span></td>
                    <td><span className="lk-chg">{r.from_status ? <St s={r.from_status} /> : <span className="mu">Baru</span>}<Icon id="i-chev-r" /><St s={r.to_status} /></span></td>
                    <td>{r.actor_admin?.name ?? ACTOR[r.actor_type] ?? r.actor_type}</td>
                    <td className="lk-noteCell">{r.note ?? <span className="mu">—</span>}</td>
                    <td className="n"><Link className="a-btn gho sm" href={`/mapping/verifikasi/${r.mapping_id}`}>Buka</Link></td>
                  </tr>
                ))}
              </tbody>
            </table>
            {data && rows.length === 0 && <Empty icon="i-history" title="Tidak ada riwayat dengan filter ini" />}
          </div>
          <TableFoot meta={data?.meta ?? null} shown={rows.length} busy={busy} onPage={setPage} unit="perubahan" />
        </div>
      )}
    </div>
  );
}
